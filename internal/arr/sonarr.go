package arr

import (
	"context"
	"fmt"
	"net/url"
)

type Sonarr struct {
	client client
}

func newSonarr(baseURL, apiKey string) (*Sonarr, error) {
	c, err := newClient(baseURL, apiKey, url.Values{"includeSeries": {"true"}})
	if err != nil {
		return nil, err
	}
	return &Sonarr{client: c}, nil
}

var (
	showsFeed = Feed{"shows", "Shows"}
	animeFeed = Feed{"anime", "Anime"}
)

func (s *Sonarr) Feeds() []Feed { return []Feed{showsFeed, animeFeed} }

type sonarrRecord struct {
	queueRecord
	DownloadID   string `json:"downloadId"`
	SeasonNumber int    `json:"seasonNumber"`
	Series       struct {
		media
		SeriesType string `json:"seriesType"`
	} `json:"series"`
}

func seasonRange(first, last int) string {
	if first == last {
		return fmt.Sprintf("S%02d", first)
	}
	return fmt.Sprintf("S%02d–S%02d", first, last)
}

type download struct {
	feed        string
	item        QueueItem
	first, last int
}

// A season pack is one download that Sonarr lists once per episode, each with the pack's totals.
func (s *Sonarr) Queues(ctx context.Context) (map[string][]QueueItem, error) {
	records, err := fetchQueue[sonarrRecord](ctx, s.client)
	if err != nil {
		return nil, fmt.Errorf("sonarr: %w", err)
	}

	var downloads []*download
	byID := make(map[string]*download)
	for _, rec := range records {
		if d, ok := byID[rec.DownloadID]; ok {
			d.item.ID = min(d.item.ID, rec.ID)
			d.first = min(d.first, rec.SeasonNumber)
			d.last = max(d.last, rec.SeasonNumber)
			continue
		}
		feed := showsFeed.Name
		if rec.Series.SeriesType == "anime" {
			feed = animeFeed.Name
		}
		d := &download{feed: feed, item: rec.item(rec.Series.media), first: rec.SeasonNumber, last: rec.SeasonNumber}
		downloads = append(downloads, d)
		if rec.DownloadID != "" {
			byID[rec.DownloadID] = d
		}
	}

	queues := make(map[string][]QueueItem)
	for _, d := range downloads {
		d.item.Season = seasonRange(d.first, d.last)
		queues[d.feed] = append(queues[d.feed], d.item)
	}
	return queues, nil
}
