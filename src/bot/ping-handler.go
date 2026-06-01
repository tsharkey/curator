package bot

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) PingHandler() func(s *discordgo.Session, m *discordgo.MessageCreate) {
	return func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Content == "!ping" {
			_, err := s.ChannelMessageSend(m.ChannelID, "Pong!")
			if err != nil {
				log.Printf("Error sending message: %s", err)
			}
		}
	}
}
