package arr

import (
	"context"
	"fmt"

	"github.com/giusdp/cloubot/internal/config"
)

type Source interface {
	Queue(ctx context.Context) ([]QueueItem, error)
}

type Feed struct {
	Name   string
	Title  string
	Source Source
}

func NewFeeds(radarr, sonarr config.Arr) ([]Feed, error) {
	var feeds []Feed
	if radarr.URL != "" {
		r, err := newRadarr(radarr.URL, radarr.APIKey)
		if err != nil {
			return nil, fmt.Errorf("create radarr client: %w", err)
		}
		feeds = append(feeds, Feed{"movies", "Movies", r})
	}
	if sonarr.URL != "" {
		s, err := newSonarr(sonarr.URL, sonarr.APIKey)
		if err != nil {
			return nil, fmt.Errorf("create sonarr client: %w", err)
		}
		feeds = append(feeds, Feed{"shows", "Shows", s.Shows()}, Feed{"anime", "Anime", s.Anime()})
	}
	return feeds, nil
}
