package bot

import (
	"log"
	"os"
	"strconv"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) AutoCurateHandler() func(s *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		// Respond immediately to acknowledge the command
		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "🤖 Starting manual auto-curation process...",
			},
		})
		if err != nil {
			log.Printf("Error responding to auto-curate interaction: %s", err)
			return
		}

		// Get configuration
		channelID := os.Getenv("AUTO_CURATOR_CHANNEL_ID")
		if channelID == "" {
			channelID = i.ChannelID // Use current channel if not configured
		}

		batchSizeStr := os.Getenv("AUTO_CURATOR_BATCH_SIZE")
		batchSize := 50 // default
		if batchSizeStr != "" {
			if parsed, err := strconv.Atoi(batchSizeStr); err == nil && parsed > 0 {
				batchSize = parsed
			}
		}

		markSkippedAsRead := os.Getenv("AUTO_CURATOR_MARK_SKIPPED_AS_READ") == "true"

		// Create and run auto-curator
		var autoCurator *AutoCurator
		if b.AutoCurator != nil {
			// Use existing AutoCurator if available
			autoCurator = b.AutoCurator
		} else {
			// Create temporary AutoCurator for manual run
			autoCurator = NewAutoCurator(b, b.News, b.Curator, channelID, batchSize, markSkippedAsRead)
		}

		// Run in goroutine to avoid blocking
		go func() {
			log.Printf("Manual auto-curation triggered by user %s", i.Member.User.Username)
			autoCurator.RunCuration()
		}()
	}
}
