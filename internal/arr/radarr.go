package arr

import (
	"context"
	"fmt"
	"net/url"
)

type Radarr struct {
	client client
}

func newRadarr(baseURL, apiKey string) (*Radarr, error) {
	c, err := newClient(baseURL, apiKey, url.Values{"includeMovie": {"true"}})
	if err != nil {
		return nil, err
	}
	return &Radarr{client: c}, nil
}

var moviesFeed = Feed{"movies", "Movies"}

func (r *Radarr) Feeds() []Feed { return []Feed{moviesFeed} }

type radarrRecord struct {
	queueRecord
	Movie media `json:"movie"`
}

func (r *Radarr) Queues(ctx context.Context) (map[string][]QueueItem, error) {
	records, err := fetchQueue[radarrRecord](ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("radarr: %w", err)
	}

	items := make([]QueueItem, 0, len(records))
	for _, rec := range records {
		items = append(items, rec.item(rec.Movie))
	}
	return map[string][]QueueItem{moviesFeed.Name: items}, nil
}

func (r *Radarr) Refresh(ctx context.Context) error {
	if err := r.client.refreshDownloads(ctx); err != nil {
		return fmt.Errorf("radarr: %w", err)
	}
	return nil
}
