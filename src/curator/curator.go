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
	miniflux "miniflux.app/v2/client"
)

var (
	prompt = `
# Role
You are an article curator. You evaluate articles against a client's preferences profile and decide if they're worth reading.

# Task
Given a preferences profile and article content, return a JSON recommendation.

Think step by step:
1. Identify the article's core topic and tone
2. Compare it against the client's stated preferences
3. Decide: is this worth the client's time?

# Preferences Profile
{{.PreferencesProfile}}

# Article Content
{{.ArticleContent}}

# Response Format
Respond ONLY with valid JSON. No code fences, no extra text.

{
  "recommendation": "read" | "maybe" | "skip",
  "reasoning": "1-2 sentences explaining why. If 'maybe', briefly note what's uncertain."
}
`

	preferencesProfile = `

`
)

type Curator struct {
	Prompt string
	client anthropic.Client
}

type CurationInput struct {
	Title   string
	Source  string
	Content string
}

type CurationResult struct {
	Recommendation string `json:"recommendation"`
	Reasoning      string `json:"reasoning"`
}

// IsRead returns true if the recommendation is "read"
func (cr CurationResult) IsRead() bool {
	return strings.ToLower(cr.Recommendation) == "read"
}

// IsMaybe returns true if the recommendation is "maybe"
func (cr CurationResult) IsMaybe() bool {
	return strings.ToLower(cr.Recommendation) == "maybe"
}

// IsSkip returns true if the recommendation is "skip"
func (cr CurationResult) IsSkip() bool {
	return strings.ToLower(cr.Recommendation) == "skip"
}

// GetEmoji returns an appropriate emoji for the recommendation
func (cr CurationResult) GetEmoji() string {
	switch strings.ToLower(cr.Recommendation) {
	case "read":
		return "✅"
	case "maybe":
		return "🤔"
	case "skip":
		return "❌"
	default:
		return "❓"
	}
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
}

func NewCurator(anthropicAPIKey string) (*Curator, error) {
	if anthropicAPIKey == "" {
		return nil, fmt.Errorf("anthropic API key is required")
	}

	client := anthropic.NewClient(option.WithAPIKey(anthropicAPIKey))

	return &Curator{
		Prompt: prompt,
		client: client,
	}, nil
}

// CurateContent curates any content directly
// Example usage:
//
//	result, err := curator.CurateContent(CurationInput{
//	  Title: "Article Title",
//	  Source: "example.com",
//	  Content: "Article content here...",
//	})
func (c *Curator) CurateContent(input CurationInput) (CurationResult, error) {
	// For now, we just use the content field, but this allows for future expansion
	// where we might use title and source in the prompt
	return c.curateContent(input.Content)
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
		MaxTokens: 150,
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
	}, nil
}

func (c *Curator) CurateArticleFromURL(urlStr string) (URLCurationResult, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return URLCurationResult{}, fmt.Errorf("failed to parse URL: %w", err)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(urlStr)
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
	if len(content) > 4000 { // Limit content length for API efficiency
		content = content[:4000] + "..."
	}

	// Use the common curation function
	result, err := c.curateContent(content)
	if err != nil {
		return URLCurationResult{}, err
	}

	return URLCurationResult{
		CurationResult: result,
		Title:          article.Title(),
		URL:            urlStr,
		Content:        content,
	}, nil
}

func (c *Curator) CurateArticle(entry miniflux.Entry) (MinifluxCurationResult, error) {
	// Use the common curation function
	result, err := c.curateContent(entry.Content)
	if err != nil {
		return MinifluxCurationResult{}, err
	}

	return MinifluxCurationResult{
		CurationResult: result,
		Entry:          entry,
	}, nil
}
