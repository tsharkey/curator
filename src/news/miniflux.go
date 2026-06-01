package news

import (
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
