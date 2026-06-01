package bot

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/tsharkey/curator/src/curator"
)

func (b *Bot) CuratorHandler() func(s *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		// Get the URL from the command options
		options := i.ApplicationCommandData().Options
		if len(options) == 0 || options[0].Name != "url" {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Please provide a URL to curate.",
				},
			})
			return
		}

		articleURL := options[0].StringValue()
		if articleURL == "" {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Please provide a valid URL to curate.",
				},
			})
			return
		}

		// Respond immediately to acknowledge the request
		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("🔄 **Curating article...**\n\nAnalyzing: %s\n\nThis may take a moment, I'll follow up with the results shortly.", articleURL),
			},
		})
		if err != nil {
			log.Printf("Error responding to interaction: %s", err)
			return
		}

		// Start curation in a goroutine with timeout
		go b.curateArticleAsync(s, i, articleURL)
	}
}

func (b *Bot) curateArticleAsync(s *discordgo.Session, i *discordgo.InteractionCreate, articleURL string) {
	// Create a context with timeout for the curation
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Channel to receive the result
	resultChan := make(chan struct {
		result curator.URLCurationResult
		err    error
	}, 1)

	// Start the curation in another goroutine
	go func() {
		result, err := b.Curator.CurateArticleFromURL(articleURL)
		resultChan <- struct {
			result curator.URLCurationResult
			err    error
		}{result, err}
	}()

	var followUpContent string

	// Wait for either completion or timeout
	select {
	case res := <-resultChan:
		if res.err != nil {
			log.Printf("Error curating article from URL '%s': %s", articleURL, res.err)
			followUpContent = fmt.Sprintf("❌ **Curation Failed**\n\nSorry, I couldn't curate that article: %s", res.err.Error())
		} else {
			// Format successful response
			followUpContent = fmt.Sprintf("✅ **Article Curation Complete**\n\n**[%s](%s)**\n%s **Recommendation:** %s\n💭 **Reasoning:** %s", 
				res.result.Title, res.result.URL, res.result.GetEmoji(), res.result.Recommendation, res.result.Reasoning)
		}
	case <-ctx.Done():
		log.Printf("Curation timeout for URL '%s'", articleURL)
		followUpContent = "⏰ **Curation Timeout**\n\nThe curation took too long to complete. Please try again with a different article or check if the URL is accessible."
	}

	// Send follow-up message
	_, err := s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
		Content: followUpContent,
	})
	if err != nil {
		log.Printf("Error sending follow-up message: %s", err)
		
		// Fallback: try to send a regular message to the channel
		if i.ChannelID != "" {
			_, err = s.ChannelMessageSend(i.ChannelID, followUpContent)
			if err != nil {
				log.Printf("Error sending fallback message: %s", err)
			}
		}
	}
}

