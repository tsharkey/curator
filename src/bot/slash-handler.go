package bot

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) SlashHandler() func(s *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		log.Printf("Received interaction: %s", i.ApplicationCommandData().Name)
		if i.ApplicationCommandData().Name == "ping" {
			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Pong!",
				},
			})
			if err != nil {
				log.Printf("Error responding to interaction: %s", err)
			}
		} else if i.ApplicationCommandData().Name == "news" {
			b.NewsHandler()(s, i)
		} else if i.ApplicationCommandData().Name == "curate" {
			b.CuratorHandler()(s, i)
		}
	}
}
