package bot

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/tsharkey/curator/src/curator"
	"github.com/tsharkey/curator/src/news"
)

type AutoCurator struct {
	bot               *Bot
	newsClient        *news.News
	curatorClient     *curator.Curator
	channelID         string
	batchSize         int
	markSkippedAsRead bool
	ticker            *time.Ticker
	stopChan          chan bool
}

func NewAutoCurator(bot *Bot, newsClient *news.News, curatorClient *curator.Curator, channelID string, batchSize int, markSkippedAsRead bool) *AutoCurator {
	return &AutoCurator{
		bot:               bot,
		newsClient:        newsClient,
		curatorClient:     curatorClient,
		channelID:         channelID,
		batchSize:         batchSize,
		markSkippedAsRead: markSkippedAsRead,
		stopChan:          make(chan bool),
	}
}

func (ac *AutoCurator) Start() {
	// Calculate time until next 6 AM
	now := time.Now()
	next6AM := time.Date(now.Year(), now.Month(), now.Day(), 6, 0, 0, 0, now.Location())
	if now.After(next6AM) {
		next6AM = next6AM.Add(24 * time.Hour)
	}

	log.Printf("Auto-curator will start at %v", next6AM)

	// Wait until 6 AM, then start the ticker
	go func() {
		time.Sleep(time.Until(next6AM))

		// Run immediately at 6 AM
		ac.RunCuration()

		// Then run every 24 hours
		ac.ticker = time.NewTicker(24 * time.Hour)
		defer ac.ticker.Stop()

		for {
			select {
			case <-ac.ticker.C:
				ac.RunCuration()
			case <-ac.stopChan:
				log.Println("Auto-curator stopped")
				return
			}
		}
	}()
}

func (ac *AutoCurator) Stop() {
	if ac.ticker != nil {
		ac.ticker.Stop()
	}
	close(ac.stopChan)
}

func (ac *AutoCurator) RunCuration() {
	log.Println("Starting auto-curation process...")
	startTime := time.Now()

	entries, err := ac.newsClient.GetAllUnreadEntries(ac.batchSize)
	if err != nil {
		log.Printf("Error fetching unread entries: %v", err)
		ac.sendErrorNotification(fmt.Sprintf("Failed to fetch articles: %v", err))
		return
	}

	if len(entries) == 0 {
		log.Println("No unread entries to curate")
		return
	}

	log.Printf("Processing %d unread entries", len(entries))

	var readCount, skipCount, maybeCount, skippedCount int
	var entriesToMarkRead []int64
	reportBuilder := NewReportBuilder()

	for i, entry := range entries {
		log.Printf("Processing entry %d/%d: %s", i+1, len(entries), entry.Title)

		// Check if entry is already audited
		alreadyAudited, err := ac.curatorClient.IsEntryAlreadyAudited(entry.ID)
		if err != nil {
			log.Printf("Error checking audit status for entry %d (%s): %v", entry.ID, entry.Title, err)
			continue
		}

		if alreadyAudited {
			log.Printf("Skipping already audited entry %d (%s)", entry.ID, entry.Title)
			skippedCount++
			continue
		}

		result, err := ac.curatorClient.CurateMinifluxEntry(*entry)
		if err != nil {
			log.Printf("Error curating entry %d (%s): %v", entry.ID, entry.Title, err)
			continue
		}

		switch result.Recommendation {
		case "read":
			readCount++
			reportBuilder.AddArticle(result)
		case "maybe":
			maybeCount++
			// Do nothing - leave in feed
		case "skip":
			skipCount++
			if ac.markSkippedAsRead {
				entriesToMarkRead = append(entriesToMarkRead, entry.ID)
			}
		}

		// Small delay to avoid overwhelming APIs
		time.Sleep(100 * time.Millisecond)
	}

	// Mark skipped entries as read if enabled
	if ac.markSkippedAsRead && len(entriesToMarkRead) > 0 {
		log.Printf("Marking %d skipped entries as read", len(entriesToMarkRead))
		err := ac.newsClient.MarkEntriesAsRead(entriesToMarkRead)
		if err != nil {
			log.Printf("Error marking entries as read: %v", err)
		}
	} else if len(entriesToMarkRead) > 0 {
		log.Printf("Would mark %d skipped entries as read (disabled by configuration)", len(entriesToMarkRead))
	}

	duration := time.Since(startTime)
	log.Printf("Auto-curation completed in %v. Read: %d, Maybe: %d, Skip: %d, Already Audited: %d",
		duration, readCount, maybeCount, skipCount, skippedCount)

	// Send HTML report if there are recommended articles
	if reportBuilder.HasArticles() {
		ac.sendHTMLReport(reportBuilder)
	}

	ac.sendSummaryNotification(readCount, maybeCount, skipCount, skippedCount, duration)
}

func (ac *AutoCurator) sendHTMLReport(reportBuilder *ReportBuilder) {
	htmlContent, err := reportBuilder.GenerateHTML()
	if err != nil {
		log.Printf("Error generating HTML report: %v", err)
		return
	}

	// Create a simple embed with the HTML report
	embed := &discordgo.MessageEmbed{
		Title:       "📖 Daily Curation Report",
		Description: fmt.Sprintf("Found %d recommended articles", reportBuilder.GetArticleCount()),
		Color:       0x28a745, // Green
		Timestamp:   time.Now().Format(time.RFC3339),
	}

	// Send the embed first
	_, err = ac.bot.Session.ChannelMessageSendEmbed(ac.channelID, embed)
	if err != nil {
		log.Printf("Error sending HTML report embed: %v", err)
		return
	}

	// Send the HTML content as a file attachment
	file := &discordgo.File{
		Name:        fmt.Sprintf("curation-report-%s.html", time.Now().Format("2006-01-02")),
		ContentType: "text/html",
		Reader:      strings.NewReader(htmlContent),
	}

	_, err = ac.bot.Session.ChannelFileSend(ac.channelID, file.Name, file.Reader)
	if err != nil {
		log.Printf("Error sending HTML report file: %v", err)
	}
}

func (ac *AutoCurator) sendSummaryNotification(readCount, maybeCount, skipCount, skippedCount int, duration time.Duration) {
	embed := &discordgo.MessageEmbed{
		Title: "🤖 Auto-Curation Summary",
		Color: 0x0099ff, // Blue
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:   "📖 Recommended",
				Value:  fmt.Sprintf("%d articles", readCount),
				Inline: true,
			},
			{
				Name:   "🤔 Maybe",
				Value:  fmt.Sprintf("%d articles", maybeCount),
				Inline: true,
			},
			{
				Name:   "❌ Skipped",
				Value:  fmt.Sprintf("%d articles", skipCount),
				Inline: true,
			},
			{
				Name:   "🔄 Already Audited",
				Value:  fmt.Sprintf("%d articles", skippedCount),
				Inline: true,
			},
			{
				Name:   "⏱️ Duration",
				Value:  duration.Round(time.Second).String(),
				Inline: true,
			},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	_, err := ac.bot.Session.ChannelMessageSendEmbed(ac.channelID, embed)
	if err != nil {
		log.Printf("Error sending summary notification: %v", err)
	}
}

func (ac *AutoCurator) sendErrorNotification(errorMsg string) {
	embed := &discordgo.MessageEmbed{
		Title:       "❌ Auto-Curation Error",
		Description: errorMsg,
		Color:       0xff0000, // Red
		Timestamp:   time.Now().Format(time.RFC3339),
	}

	_, err := ac.bot.Session.ChannelMessageSendEmbed(ac.channelID, embed)
	if err != nil {
		log.Printf("Error sending error notification: %v", err)
	}
}
