package main

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/tsharkey/curator/src/bot"
	"github.com/tsharkey/curator/src/curator"
	"github.com/tsharkey/curator/src/news"
	"github.com/tsharkey/curator/src/storage"
)

func main() {
	log.Println("Starting bot...")

	log.Println("Loading environment variables...")
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "DEBUG" {
		log.Printf("MINIFLUX_URL: %s", os.Getenv("MINIFLUX_URL"))
		log.Printf("MINIFLUX_API_KEY: %s", os.Getenv("MINIFLUX_API_KEY"))
		log.Printf("DISCORD_TOKEN: %s", os.Getenv("DISCORD_TOKEN"))
		log.Printf("ANTHROPIC_API_KEY: %s", os.Getenv("ANTHROPIC_API_KEY"))
		log.Printf("DATABASE_URL: %s", os.Getenv("DATABASE_URL"))
	}

	// Initialize database connection
	var db *storage.DB
	var err error
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL != "" {
		log.Println("Connecting to database...")
		db, err = storage.NewDB(databaseURL)
		if err != nil {
			log.Fatalf("Error connecting to database: %s", err)
		}
		defer db.Close()
		log.Println("Database connected successfully")
	} else {
		log.Println("No DATABASE_URL provided, running without audit storage")
	}

	newsClient := news.NewNewsClient(os.Getenv("MINIFLUX_URL"), os.Getenv("MINIFLUX_API_KEY"))

	curatorClient, err := curator.NewCurator(os.Getenv("ANTHROPIC_API_KEY"), db)
	if err != nil {
		log.Fatalf("Error creating curator: %s", err)
	}

	b, err := bot.NewBot(os.Getenv("DISCORD_TOKEN"), newsClient, curatorClient)
	if err != nil {
		log.Fatalf("Error creating bot: %s", err)
	}

	err = b.Start()
	if err != nil {
		log.Fatalf("Error starting bot: %s", err)
	}

	// Initialize AutoCurator if enabled
	var autoCurator *bot.AutoCurator
	autoCuratorEnabled := os.Getenv("AUTO_CURATOR_ENABLED")
	if autoCuratorEnabled == "true" {
		channelID := os.Getenv("AUTO_CURATOR_CHANNEL_ID")
		if channelID == "" {
			log.Fatalf("AUTO_CURATOR_CHANNEL_ID is required when AUTO_CURATOR_ENABLED=true")
		}

		batchSize := 50 // default
		if batchSizeStr := os.Getenv("AUTO_CURATOR_BATCH_SIZE"); batchSizeStr != "" {
			if parsed, err := strconv.Atoi(batchSizeStr); err == nil && parsed > 0 {
				batchSize = parsed
			}
		}

		markSkippedAsRead := os.Getenv("AUTO_CURATOR_MARK_SKIPPED_AS_READ") == "true"

		log.Printf("Starting AutoCurator with channel ID: %s, batch size: %d, mark skipped as read: %t", channelID, batchSize, markSkippedAsRead)
		autoCurator = bot.NewAutoCurator(b, newsClient, curatorClient, channelID, batchSize, markSkippedAsRead)
		b.SetAutoCurator(autoCurator)
		autoCurator.Start()
	} else {
		log.Println("AutoCurator disabled (set AUTO_CURATOR_ENABLED=true to enable)")
	}

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Println("Bot started. Press Ctrl+C to stop.")
	<-sigChan

	log.Println("Shutting down...")
	if autoCurator != nil {
		autoCurator.Stop()
	}
	b.Stop()
	log.Println("Shutdown complete")
}
