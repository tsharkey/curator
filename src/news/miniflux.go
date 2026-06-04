package news

import (
	"fmt"
	"log"
	"strings"

	miniflux "miniflux.app/v2/client"
)

type News struct {
	MinifluxClient *miniflux.Client
}

func NewNewsClient(newsURL string, minifluxApiKey string) *News {
	mc := miniflux.NewClient(newsURL, minifluxApiKey)

	return &News{
		MinifluxClient: mc,
	}
}

func (n *News) Entries(filter *miniflux.Filter) (*miniflux.EntryResultSet, error) {
	return n.MinifluxClient.Entries(filter)
}

// GetAllUnreadEntries fetches all unread entries using pagination, excluding videos
func (n *News) GetAllUnreadEntries(batchSize int) ([]*miniflux.Entry, error) {
	var allEntries []*miniflux.Entry
	offset := 0

	for {
		filter := &miniflux.Filter{
			Status: miniflux.EntryStatusUnread,
			Limit:  batchSize,
			Offset: offset,
		}

		result, err := n.MinifluxClient.Entries(filter)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch entries at offset %d: %w", offset, err)
		}

		if len(result.Entries) == 0 {
			break // No more entries
		}

		// Filter out video entries
		for _, entry := range result.Entries {
			if !n.isVideoEntry(entry) {
				allEntries = append(allEntries, entry)
			}
		}

		log.Printf("Fetched %d entries (offset %d), %d non-video entries added", len(result.Entries), offset, len(result.Entries))

		// Check if we've reached the end
		if len(result.Entries) < batchSize {
			break
		}

		offset += batchSize
	}

	log.Printf("Total unread non-video entries fetched: %d", len(allEntries))
	return allEntries, nil
}

// isVideoEntry checks if an entry is tagged as a video
func (n *News) isVideoEntry(entry *miniflux.Entry) bool {
	// Check if the entry has a "videos" tag
	for _, tag := range entry.Tags {
		if strings.ToLower(tag) == "videos" {
			return true
		}
	}
	return false
}

// MarkEntryAsRead marks a specific entry as read in Miniflux
func (n *News) MarkEntryAsRead(entryID int64) error {
	err := n.MinifluxClient.UpdateEntries([]int64{entryID}, miniflux.EntryStatusRead)
	if err != nil {
		return fmt.Errorf("failed to mark entry %d as read: %w", entryID, err)
	}
	return nil
}

// MarkEntriesAsRead marks multiple entries as read in Miniflux
func (n *News) MarkEntriesAsRead(entryIDs []int64) error {
	if len(entryIDs) == 0 {
		return nil
	}

	err := n.MinifluxClient.UpdateEntries(entryIDs, miniflux.EntryStatusRead)
	if err != nil {
		return fmt.Errorf("failed to mark %d entries as read: %w", len(entryIDs), err)
	}
	return nil
}
