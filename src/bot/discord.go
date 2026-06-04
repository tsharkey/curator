package bot

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	"github.com/tsharkey/curator/src/curator"
	"github.com/tsharkey/curator/src/news"
)

type Bot struct {
	Token       string
	News        *news.News
	Curator     *curator.Curator
	Session     *discordgo.Session
	AutoCurator *AutoCurator
}

func NewBot(token string, newsClient *news.News, curatorClient *curator.Curator) (*Bot, error) {
	sess, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}
	sess.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsDirectMessages

	b := &Bot{
		Token:   token,
		News:    newsClient,
		Curator: curatorClient,
		Session: sess,
	}

	err = b.RegisterHandlers()
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (b *Bot) Start() error {
	err := b.Session.Open()
	if err != nil {
		return err
	}

	err = b.RegisterCommands()
	if err != nil {
		return err
	}

	return nil
}

func (b *Bot) Stop() error {
	return b.Session.Close()
}

func (b *Bot) SetAutoCurator(ac *AutoCurator) {
	b.AutoCurator = ac
}

func (b *Bot) RegisterHandlers() error {
	b.Session.AddHandler(b.PingHandler())
	b.Session.AddHandler(b.SlashHandler())

	return nil
}

func (b *Bot) RegisterCommands() error {
	app, err := b.Session.Application("@me")
	if err != nil {
		return err
	}

	commands := []*discordgo.ApplicationCommand{
		{Name: "ping", Description: "Replies with Pong!"},
		{Name: "curate", Description: "Curate a specific article from a URL", Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "url",
				Description: "URL of the article to curate",
				Required:    true,
			},
		}},
		{Name: "auto-curate", Description: "Trigger auto-curation process manually"},
	}

	log.Println("Registering commands...")
	for _, cmd := range commands {
		log.Printf("Registering command: %s", cmd.Name)
		_, err = b.Session.ApplicationCommandCreate(app.ID, "", cmd)
		if err != nil {
			return fmt.Errorf("failed to create command %s: %w", cmd.Name, err)
		}
		log.Printf("Successfully registered command: %s", cmd.Name)
	}

	log.Println("All commands registered successfully")
	return nil
}
