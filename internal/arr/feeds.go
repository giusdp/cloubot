package arr

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/giusdp/cloubot/internal/config"
)

type Feed struct {
	Name  string
	Title string
}

type Source interface {
	Feeds() []Feed
	Queues(ctx context.Context) (map[string][]QueueItem, error)
	// Refresh asks the backend to check its download clients now instead of on its own
	// one-minute schedule; the result shows up in a later Queues call.
	Refresh(ctx context.Context) error
}

func NewSources(radarr, sonarr config.Arr, logger *slog.Logger) ([]Source, error) {
	var sources []Source
	if radarr.URL != "" {
		r, err := newRadarr(radarr.URL, radarr.APIKey)
		if err != nil {
			return nil, fmt.Errorf("create radarr client: %w", err)
		}
		sources = append(sources, r)
	}
	if sonarr.URL != "" {
		s, err := newSonarr(sonarr.URL, sonarr.APIKey, logger)
		if err != nil {
			return nil, fmt.Errorf("create sonarr client: %w", err)
		}
		sources = append(sources, s)
	}
	return sources, nil
}
