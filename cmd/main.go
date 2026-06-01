package main

import (
	"log"
	"os"

	"github.com/tsharkey/curator/src/bot"
	"github.com/tsharkey/curator/src/curator"
	"github.com/tsharkey/curator/src/news"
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
	}

	newsClient := news.NewNewsClient(os.Getenv("MINIFLUX_URL"), os.Getenv("MINIFLUX_API_KEY"))
	
	curatorClient, err := curator.NewCurator(os.Getenv("ANTHROPIC_API_KEY"))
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

	log.Println("Bot started. Press Ctrl+C to stop.")
	select {}

}