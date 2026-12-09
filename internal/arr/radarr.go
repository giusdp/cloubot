package arr

import (
	"context"
	"net/url"
)

type Radarr struct {
	client client
}

func NewRadarr(baseURL, apiKey string) (*Radarr, error) {
	c, err := newClient(baseURL, apiKey, url.Values{"includeMovie": {"true"}})
	if err != nil {
		return nil, err
	}
	return &Radarr{client: c}, nil
}

type radarrRecord struct {
	queueRecord
	Movie media `json:"movie"`
}

func (r *Radarr) Queue(ctx context.Context) ([]QueueItem, error) {
	records, err := fetchQueue[radarrRecord](ctx, r.client)
	if err != nil {
		return nil, err
	}

	items := make([]QueueItem, 0, len(records))
	for _, rec := range records {
		items = append(items, rec.item(rec.Movie))
	}
	return items, nil
}
