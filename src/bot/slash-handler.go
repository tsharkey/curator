package bot

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) SlashHandler() func(s *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.ApplicationCommandData().Name {
		case "ping":
			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Pong!",
				},
			})
			if err != nil {
				log.Printf("Error responding to interaction: %s", err)
			}
		case "curate":
			b.CuratorHandler()(s, i)
		case "auto-curate":
			b.AutoCurateHandler()(s, i)
		}
	}
}
