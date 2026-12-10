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

type SeriesQueue struct {
	client client
	anime  bool
}

func (s *Sonarr) Shows() SeriesQueue { return SeriesQueue{client: s.client} }

func (s *Sonarr) Anime() SeriesQueue { return SeriesQueue{client: s.client, anime: true} }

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
	item        QueueItem
	first, last int
}

// A season pack is one download that Sonarr lists once per episode, each with the pack's totals.
func (q SeriesQueue) Queue(ctx context.Context) ([]QueueItem, error) {
	records, err := fetchQueue[sonarrRecord](ctx, q.client)
	if err != nil {
		return nil, err
	}

	var downloads []*download
	byID := make(map[string]*download)
	for _, rec := range records {
		if (rec.Series.SeriesType == "anime") != q.anime {
			continue
		}
		if d, ok := byID[rec.DownloadID]; ok {
			d.item.ID = min(d.item.ID, rec.ID)
			d.first = min(d.first, rec.SeasonNumber)
			d.last = max(d.last, rec.SeasonNumber)
			continue
		}
		d := &download{item: rec.item(rec.Series.media), first: rec.SeasonNumber, last: rec.SeasonNumber}
		downloads = append(downloads, d)
		if rec.DownloadID != "" {
			byID[rec.DownloadID] = d
		}
	}

	items := make([]QueueItem, 0, len(downloads))
	for _, d := range downloads {
		d.item.Season = seasonRange(d.first, d.last)
		items = append(items, d.item)
	}
	return items, nil
}
