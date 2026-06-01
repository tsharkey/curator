package bot

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	miniflux "miniflux.app/v2/client"
)

func (b *Bot) NewsHandler() func(s *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		entries, err := b.News.Entries(&miniflux.Filter{
			Limit:     5,
			Order:     "published_at",
			Direction: "desc",
		})
		if err != nil {
			log.Printf("Error fetching articles: %s", err)
			return
		}

		msg := "**Latest Articles:**\n"
		for i, e := range entries.Entries {
			msg += fmt.Sprintf("%d. [%s](%s)\n", i+1, e.Title, e.URL)
		}

		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: msg,
			},
		})
	}
}
