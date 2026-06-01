package bot

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/tsharkey/curator/src/curator"
	"github.com/tsharkey/curator/src/news"
)

type Bot struct {
	Token       string
	News        *news.News
	Curator     *curator.Curator
	sess        *discordgo.Session
	autoCurator *AutoCurator
}

func NewBot(token string, newsClient *news.News, curatorClient *curator.Curator) (*Bot, error) {
	sess, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}
	sess.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsDirectMessages
	
	// Parse auto-curation interval from environment variable
	intervalStr := os.Getenv("AUTO_CURATION_INTERVAL")
	if intervalStr == "" {
		intervalStr = "30m" // Default to 30 minutes
	}
	
	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		log.Printf("Warning: Invalid AUTO_CURATION_INTERVAL '%s', using default 30m: %s", intervalStr, err)
		interval = 30 * time.Minute
	}
	
	// Create auto-curator
	autoCurator := NewAutoCurator(newsClient, curatorClient, interval)
	
	b := &Bot{
		Token:       token,
		News:        newsClient,
		Curator:     curatorClient,
		sess:        sess,
		autoCurator: autoCurator,
	}

	err = b.RegisterHandlers()
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (b *Bot) Start() error {
	err := b.sess.Open()
	if err != nil {
		return err
	}

	err = b.RegisterCommands()
	if err != nil {
		return err
	}

	// Start the auto-curator in a separate goroutine
	go b.autoCurator.Start()
	log.Println("Auto-curator started")

	return nil
}

func (b *Bot) Stop() error {
	// Stop the auto-curator
	b.autoCurator.Stop()
	log.Println("Auto-curator stopped")
	
	return b.sess.Close()
}

func (b *Bot) RegisterHandlers() error {
	b.sess.AddHandler(b.PingHandler())
	b.sess.AddHandler(b.SlashHandler())

	return nil
}

func (b *Bot) RegisterCommands() error {
	app, err := b.sess.Application("@me")
	if err != nil {
		return err
	}

	// Clear existing commands first to avoid conflicts
	log.Println("Clearing existing commands...")
	existingCommands, err := b.sess.ApplicationCommands(app.ID, "")
	if err != nil {
		log.Printf("Warning: Could not fetch existing commands: %s", err)
	} else {
		for _, cmd := range existingCommands {
			log.Printf("Deleting existing command: %s", cmd.Name)
			err := b.sess.ApplicationCommandDelete(app.ID, "", cmd.ID)
			if err != nil {
				log.Printf("Warning: Could not delete command %s: %s", cmd.Name, err)
			}
		}
	}

	commands := []*discordgo.ApplicationCommand{
		{Name: "ping", Description: "Replies with Pong!"},
		{Name: "news", Description: "Get the 5 most recent articles"},
		{Name: "curate", Description: "Curate a specific article from a URL", Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "url",
				Description: "URL of the article to curate",
				Required:    true,
			},
		}},
	}

	log.Println("Registering commands...")
	for _, cmd := range commands {
		log.Printf("Registering command: %s", cmd.Name)
		_, err = b.sess.ApplicationCommandCreate(app.ID, "", cmd)
		if err != nil {
			return fmt.Errorf("failed to create command %s: %w", cmd.Name, err)
		}
		log.Printf("Successfully registered command: %s", cmd.Name)
	}
	
	log.Println("All commands registered successfully")
	return nil
}

func (b *Bot) SendMessage(channelID, content string) error {
	_, err := b.sess.ChannelMessageSend(channelID, content)
	if err != nil {
		log.Printf("Error sending message: %s", err)
	}
	return err
}
