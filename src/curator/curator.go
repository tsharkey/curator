package curator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"text/template"
	"time"

	"codeberg.org/readeck/go-readability/v2"
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/tsharkey/curator/src/storage"
	miniflux "miniflux.app/v2/client"
)

var (
	prompt = `
# Role
You are an article curator. You evaluate articles against a client's preferences profile and decide if they're worth reading.

# Task
Given a preferences profile and article content, return a JSON recommendation with a summary.

Think step by step:
1. Identify the article's core topic and tone
2. Compare it against the client's stated preferences
3. Decide: is this worth the client's time?
4. Write a concise summary of the key points

# Preferences Profile
{{.PreferencesProfile}}

# Article Content
{{.ArticleContent}}

# Response Format
Respond ONLY with valid JSON. No code fences, no extra text.

{
  "recommendation": "read" | "maybe" | "skip",
  "reasoning": "1-2 sentences explaining why. If 'maybe', briefly note what's uncertain.",
  "summary": "2-3 sentences summarizing the article's key points and main takeaways."
}
`

	preferencesProfile = `
 # Article Curator Preferences Profile

## Topics of Interest
- Software engineering
- Career growth
- Warhammer 40k
- Photography
- Finance, stocks, economics
- Politics
- Product
- Business strategy
- Homelabbing

## Tone & Style
- Written from real, specific experience — not generic advice that could apply to anyone
- Assumes baseline competence in the topic — no hand-holding or explaining obvious concepts
- Gets to the point quickly, no padding
- Non-obvious insights that go beyond surface-level observations
- First-person earned perspective is a plus but not required
- Clear upfront summary of what the article covers
- Visual aids and real-world examples are a plus

## What to Avoid
- Clickbait list format with recycled tips
- Could have been written by someone with no real experience in the topic
- Generic enough to apply to a complete beginner
- Padded to fill word count

## Depth vs. Recency by Topic

**Depth matters most** — skip surface-level pieces even if recent:
- Software engineering
- Career growth
- Business strategy
- Product

**Recency matters most** — lighter, data-driven pieces are fine here:
- Warhammer 40k
- Finance, stocks, economics
- Politics

**Either works depending on the piece:**
- Homelabbing
- Photography
`
	promptVersion = "v1.0"
)

type Curator struct {
	Prompt     string
	client     anthropic.Client
	db         *storage.DB
	httpClient *http.Client
}

type CurationInput struct {
	Title   string
	Source  string
	Content string
}

type CurationResult struct {
	Recommendation string `json:"recommendation"`
	Reasoning      string `json:"reasoning"`
	Summary        string `json:"summary"`
}

type URLCurationResult struct {
	CurationResult
	Title   string
	URL     string
	Content string
}

type MinifluxCurationResult struct {
	CurationResult
	Entry miniflux.Entry
}

type TemplateData struct {
	PreferencesProfile string
	ArticleContent     string
}

type AnthropicResponse struct {
	Recommendation string `json:"recommendation"`
	Reasoning      string `json:"reasoning"`
	Summary        string `json:"summary"`
}

// TODO: this could probably benefit from an Opts param, would allow for flexible usage
// for the prompt and user preferences
func NewCurator(anthropicAPIKey string, db *storage.DB) (*Curator, error) {
	if anthropicAPIKey == "" {
		return nil, fmt.Errorf("anthropic API key is required")
	}

	client := anthropic.NewClient(option.WithAPIKey(anthropicAPIKey))

	return &Curator{
		Prompt: prompt,
		client: client,
		db:     db,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

func (c *Curator) CurateArticleFromURL(urlStr string) (URLCurationResult, error) {
	if c.db == nil {
		return URLCurationResult{}, fmt.Errorf("database connection is required for URL curation to prevent duplicate processing")
	}

	audit, err := c.db.GetCurationAuditByURL(urlStr)
	if err != nil {
		return URLCurationResult{}, fmt.Errorf("failed to check for existing audit: %w", err)
	}

	if audit != nil {
		fmt.Printf("Skipping already curated URL: %s - %s (cached)\n", urlStr, audit.Recommendation)
		return URLCurationResult{
			CurationResult: CurationResult{
				Recommendation: audit.Recommendation,
				Reasoning:      audit.Reasoning,
				Summary:        audit.Summary,
			},
			URL:     urlStr,
			Content: "",
			Title:   "",
		}, nil
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return URLCurationResult{}, fmt.Errorf("failed to parse URL: %w", err)
	}

	resp, err := c.httpClient.Get(urlStr)
	if err != nil {
		return URLCurationResult{}, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return URLCurationResult{}, fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
	}

	// Extract readable content using go-readability
	article, err := readability.FromReader(resp.Body, parsedURL)
	if err != nil {
		return URLCurationResult{}, fmt.Errorf("failed to extract article content: %w", err)
	}

	// Extract text content
	var textBuf bytes.Buffer
	if err := article.RenderText(&textBuf); err != nil {
		return URLCurationResult{}, fmt.Errorf("failed to render article text: %w", err)
	}

	// Clean up the content - remove extra whitespace and limit length
	content := strings.TrimSpace(textBuf.String())

	// Use the common curation function
	result, err := c.curateContent(content)
	if err != nil {
		return URLCurationResult{}, err
	}

	urlResult := URLCurationResult{
		CurationResult: result,
		Title:          article.Title(),
		URL:            urlStr,
		Content:        content,
	}

	// Log curation activity
	fmt.Printf("Curated article: %s - %s\n", urlResult.Title, result.Recommendation)

	// Save audit record if database is available
	if c.db != nil {
		audit := storage.CurationAudit{
			ArticleURL:     urlStr,
			Recommendation: result.Recommendation,
			Reasoning:      result.Reasoning,
			Summary:        result.Summary,
			CuratedAt:      time.Now(),
			PromptVersion:  promptVersion,
			ModelName:      string(anthropic.ModelClaudeHaiku4_5_20251001),
			ArticleTitle:   &urlResult.Title,
			ArticleContent: &content,
		}

		if err := c.db.SaveCurationAudit(audit); err != nil {
			fmt.Printf("Warning: failed to save curation audit: %v\n", err)
			fmt.Printf("Audit details: URL=%s, Recommendation=%s, Reasoning=%s\n", urlStr, result.Recommendation, result.Reasoning)
		}
	}

	return urlResult, nil
}

func (c *Curator) IsEntryAlreadyAudited(entryID int64) (bool, error) {
	if c.db == nil {
		return false, nil // No database means no audit tracking
	}

	audit, err := c.db.GetCurationAuditByMinifluxID(entryID)
	if err != nil {
		return false, fmt.Errorf("failed to check audit status: %w", err)
	}

	return audit != nil, nil
}

func (c *Curator) CurateMinifluxEntry(entry miniflux.Entry) (MinifluxCurationResult, error) {
	if c.db == nil {
		return MinifluxCurationResult{}, fmt.Errorf("database connection is required for Miniflux curation to prevent duplicate processing")
	}

	audit, err := c.db.GetCurationAuditByMinifluxID(entry.ID)
	if err != nil {
		fmt.Printf("Warning: failed to get existing audit: %v\n", err)
	}

	if audit != nil {
		fmt.Printf("Skipping already curated article: %s - %s (cached)\n", entry.Title, audit.Recommendation)
		return MinifluxCurationResult{
			CurationResult: CurationResult{
				Recommendation: audit.Recommendation,
				Reasoning:      audit.Reasoning,
				Summary:        audit.Summary,
			},
			Entry: entry,
		}, nil
	}

	// Use the common curation function
	result, err := c.curateContent(entry.Content)
	if err != nil {
		return MinifluxCurationResult{}, err
	}

	minifluxResult := MinifluxCurationResult{
		CurationResult: result,
		Entry:          entry,
	}

	// Log curation activity
	fmt.Printf("Curated article: %s - %s\n", entry.Title, result.Recommendation)

	// Save audit record if database is available
	if c.db != nil {
		entryID := entry.ID
		audit := storage.CurationAudit{
			ArticleURL:      entry.URL,
			Recommendation:  result.Recommendation,
			Reasoning:       result.Reasoning,
			Summary:         result.Summary,
			CuratedAt:       time.Now(),
			PromptVersion:   promptVersion,
			ModelName:       string(anthropic.ModelClaudeHaiku4_5_20251001),
			MinifluxEntryID: &entryID,
			ArticleTitle:    &entry.Title,
			ArticleContent:  &entry.Content,
		}

		if err := c.db.SaveCurationAudit(audit); err != nil {
			fmt.Printf("Warning: failed to save curation audit: %v\n", err)
			fmt.Printf("Audit details: MinifluxID=%d, URL=%s, Recommendation=%s, Reasoning=%s\n", entry.ID, entry.URL, result.Recommendation, result.Reasoning)
		}
	}

	return minifluxResult, nil
}

// curateContent is the core curation function that handles any content
func (c *Curator) curateContent(content string) (CurationResult, error) {
	// Parse the template
	tmpl, err := template.New("curation").Parse(c.Prompt)
	if err != nil {
		return CurationResult{}, fmt.Errorf("failed to parse template: %w", err)
	}

	// Prepare template data
	data := TemplateData{
		PreferencesProfile: preferencesProfile,
		ArticleContent:     content,
	}

	// Execute template
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return CurationResult{}, fmt.Errorf("failed to execute template: %w", err)
	}

	// Call Anthropic API
	message, err := c.client.Messages.New(context.TODO(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeHaiku4_5_20251001,
		MaxTokens: 250,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(buf.String())),
		},
	})
	if err != nil {
		return CurationResult{}, fmt.Errorf("failed to call Anthropic API: %w", err)
	}

	// Parse response
	if len(message.Content) == 0 {
		return CurationResult{}, fmt.Errorf("empty response from Anthropic API")
	}

	textBlock := message.Content[0].Text
	if textBlock == "" {
		return CurationResult{}, fmt.Errorf("unexpected response format from Anthropic API")
	}

	// Clean the response - remove markdown code fences if present
	cleanedResponse := strings.TrimSpace(textBlock)
	if strings.HasPrefix(cleanedResponse, "```json") {
		cleanedResponse = strings.TrimPrefix(cleanedResponse, "```json")
		cleanedResponse = strings.TrimSuffix(cleanedResponse, "```")
	} else if strings.HasPrefix(cleanedResponse, "```") {
		cleanedResponse = strings.TrimPrefix(cleanedResponse, "```")
		cleanedResponse = strings.TrimSuffix(cleanedResponse, "```")
	}
	cleanedResponse = strings.TrimSpace(cleanedResponse)

	var response AnthropicResponse
	if err := json.Unmarshal([]byte(cleanedResponse), &response); err != nil {
		return CurationResult{}, fmt.Errorf("failed to parse Anthropic response: %w (response was: %s)", err, cleanedResponse)
	}

	// Validate the recommendation
	validRecommendations := []string{"read", "maybe", "skip"}
	isValid := false
	for _, valid := range validRecommendations {
		if strings.ToLower(response.Recommendation) == valid {
			isValid = true
			break
		}
	}
	if !isValid {
		return CurationResult{}, fmt.Errorf("invalid recommendation '%s', expected one of: %v", response.Recommendation, validRecommendations)
	}

	return CurationResult{
		Recommendation: response.Recommendation,
		Reasoning:      response.Reasoning,
		Summary:        response.Summary,
	}, nil
}
