package bot

import (
	"log"
	"strings"
	"time"

	"github.com/tsharkey/curator/src/curator"
	"github.com/tsharkey/curator/src/news"
	miniflux "miniflux.app/v2/client"
)

type AutoCurator struct {
	news     *news.News
	curator  *curator.Curator
	interval time.Duration
	stopChan chan struct{}
}

func NewAutoCurator(newsClient *news.News, curatorClient *curator.Curator, interval time.Duration) *AutoCurator {
	return &AutoCurator{
		news:     newsClient,
		curator:  curatorClient,
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

func (ac *AutoCurator) Start() {
	log.Printf("Starting auto-curation service with interval: %v", ac.interval)
	
	ticker := time.NewTicker(ac.interval)
	defer ticker.Stop()

	// Run once immediately
	ac.curateNewArticles()

	for {
		select {
		case <-ticker.C:
			ac.curateNewArticles()
		case <-ac.stopChan:
			log.Println("Auto-curation service stopped")
			return
		}
	}
}

func (ac *AutoCurator) Stop() {
	close(ac.stopChan)
}

func (ac *AutoCurator) curateNewArticles() {
	log.Println("🔄 Starting auto-curation cycle...")

	totalProcessed := 0
	offset := 0
	limit := 50 // Process 50 articles per batch

	for {
		// Fetch unread articles from Miniflux with pagination
		entries, err := ac.news.Entries(&miniflux.Filter{
			Status:    "unread",
			Limit:     limit,
			Offset:    offset,
			Order:     "published_at",
			Direction: "desc",
		})
		if err != nil {
			log.Printf("❌ Error fetching unread articles (offset %d): %s", offset, err)
			return
		}

		// If no more articles, we're done
		if len(entries.Entries) == 0 {
			if totalProcessed == 0 {
				log.Println("📭 No unread articles found")
			} else {
				log.Printf("✅ Auto-curation cycle completed. Processed %d total articles", totalProcessed)
			}
			return
		}

		log.Printf("📰 Processing batch %d-%d (%d articles)", offset+1, offset+len(entries.Entries), len(entries.Entries))

		// Process this batch of articles
		batchProcessed := 0
		for i, entry := range entries.Entries {
			articleNum := offset + i + 1
			
			// Skip articles tagged with "videos" (YouTube videos that can't be curated)
			if ac.isVideoContent(*entry) {
				log.Printf("📹 Skipping video content (article %d): %s", articleNum, entry.Title)
				continue
			}
			
			log.Printf("🔍 Curating article %d: %s", articleNum, entry.Title)
			
			result, err := ac.curateEntry(*entry)
			if err != nil {
				log.Printf("❌ Error curating article '%s': %s", entry.Title, err)
				continue
			}

			// Log the curation result
			log.Printf("✅ CURATION RESULT:")
			log.Printf("   %s Recommendation: %s", result.GetEmoji(), result.Recommendation)
			log.Printf("   💭 Reasoning: %s", result.Reasoning)
			log.Printf("   📰 Title: %s", entry.Title)
			log.Printf("   🔗 URL: %s", entry.URL)
			log.Printf("   📅 Published: %s", entry.Date.Format("2006-01-02 15:04"))
			log.Printf("   📂 Feed: %s", entry.Feed.Title)
			log.Println("   " + strings.Repeat("-", 80))
			
			batchProcessed++
		}

		totalProcessed += batchProcessed
		
		// If we got fewer articles than the limit, we've reached the end
		if len(entries.Entries) < limit {
			log.Printf("✅ Auto-curation cycle completed. Processed %d total articles", totalProcessed)
			return
		}

		// Move to next batch
		offset += limit
		log.Printf("📄 Moving to next batch (offset: %d)", offset)
	}
}

func (ac *AutoCurator) curateEntry(entry miniflux.Entry) (curator.CurationResult, error) {
	// Check if the entry has sufficient content
	if ac.hasInsufficientContent(entry) {
		log.Printf("📄 Entry has insufficient content, using URL-based curation for: %s", entry.Title)
		
		// Use URL-based curation
		urlResult, err := ac.curator.CurateArticleFromURL(entry.URL)
		if err != nil {
			return curator.CurationResult{}, err
		}
		
		// Convert URLCurationResult to CurationResult
		return curator.CurationResult{
			Recommendation: urlResult.Recommendation,
			Reasoning:      urlResult.Reasoning,
		}, nil
	}

	// Use standard Miniflux entry curation
	minifluxResult, err := ac.curator.CurateArticle(entry)
	if err != nil {
		return curator.CurationResult{}, err
	}

	return curator.CurationResult{
		Recommendation: minifluxResult.Recommendation,
		Reasoning:      minifluxResult.Reasoning,
	}, nil
}

func (ac *AutoCurator) hasInsufficientContent(entry miniflux.Entry) bool {
	content := strings.TrimSpace(entry.Content)
	
	// Consider content insufficient if:
	// 1. It's empty or very short (less than 100 characters)
	// 2. It only contains HTML tags with minimal text
	// 3. It appears to be just a summary or excerpt
	
	if len(content) < 100 {
		return true
	}
	
	// Remove HTML tags and check actual text content
	// This is a simple check - could be enhanced with proper HTML parsing
	textContent := strings.ReplaceAll(content, "<", " <")
	textContent = strings.ReplaceAll(textContent, ">", "> ")
	
	// Count actual text vs HTML
	words := strings.Fields(textContent)
	textWords := 0
	for _, word := range words {
		if !strings.HasPrefix(word, "<") && !strings.HasSuffix(word, ">") {
			textWords++
		}
	}
	
	// If less than 50 actual words, consider it insufficient
	if textWords < 50 {
		return true
	}
	
	// Check for common indicators of incomplete content
	lowerContent := strings.ToLower(content)
	insufficientIndicators := []string{
		"read more",
		"continue reading",
		"full article",
		"click here",
		"view original",
		"read the full",
		"...",
	}
	
	for _, indicator := range insufficientIndicators {
		if strings.Contains(lowerContent, indicator) {
			return true
		}
	}
	
	return false
}

func (ac *AutoCurator) isVideoContent(entry miniflux.Entry) bool {
	// Check if the entry is tagged with "videos"
	for _, tag := range entry.Tags {
		if strings.ToLower(tag) == "videos" {
			return true
		}
	}
	
	// Additional checks for video content that might not be tagged
	lowerTitle := strings.ToLower(entry.Title)
	lowerURL := strings.ToLower(entry.URL)
	
	// Check for YouTube URLs
	if strings.Contains(lowerURL, "youtube.com") || strings.Contains(lowerURL, "youtu.be") {
		return true
	}
	
	// Check for other video platforms
	videoPlatforms := []string{
		"vimeo.com",
		"twitch.tv",
		"tiktok.com",
		"instagram.com/reel",
		"instagram.com/p", // Instagram posts that might be videos
	}
	
	for _, platform := range videoPlatforms {
		if strings.Contains(lowerURL, platform) {
			return true
		}
	}
	
	// Check for video-related keywords in title
	videoKeywords := []string{
		"[video]",
		"(video)",
		"watch:",
		"video:",
	}
	
	for _, keyword := range videoKeywords {
		if strings.Contains(lowerTitle, keyword) {
			return true
		}
	}
	
	return false
}