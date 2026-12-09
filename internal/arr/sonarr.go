package arr

import (
	"context"
	"fmt"
	"net/url"
)

type Sonarr struct {
	client client
}

func NewSonarr(baseURL, apiKey string) (*Sonarr, error) {
	c, err := newClient(baseURL, apiKey, url.Values{"includeSeries": {"true"}, "includeEpisode": {"true"}})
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
	Series struct {
		media
		SeriesType string `json:"seriesType"`
	} `json:"series"`
	Episode struct {
		SeasonNumber  int `json:"seasonNumber"`
		EpisodeNumber int `json:"episodeNumber"`
	} `json:"episode"`
}

func (q SeriesQueue) Queue(ctx context.Context) ([]QueueItem, error) {
	records, err := fetchQueue[sonarrRecord](ctx, q.client)
	if err != nil {
		return nil, err
	}

	items := make([]QueueItem, 0, len(records))
	for _, rec := range records {
		if (rec.Series.SeriesType == "anime") != q.anime {
			continue
		}
		item := rec.item(rec.Series.media)
		item.Episode = fmt.Sprintf("S%02dE%02d", rec.Episode.SeasonNumber, rec.Episode.EpisodeNumber)
		items = append(items, item)
	}
	return items, nil
}
