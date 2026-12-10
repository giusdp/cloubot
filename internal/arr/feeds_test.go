package arr

import (
	"log/slog"
	"testing"

	"github.com/giusdp/cloubot/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSources(t *testing.T) {
	radarr := config.Arr{URL: "http://radarr:7878", APIKey: "radarr-key"}
	sonarr := config.Arr{URL: "http://sonarr:8989", APIKey: "sonarr-key"}
	movies, shows, anime := Feed{"movies", "Movies"}, Feed{"shows", "Shows"}, Feed{"anime", "Anime"}

	tests := []struct {
		name           string
		radarr, sonarr config.Arr
		want           []Feed
	}{
		{"radarr only", radarr, config.Arr{}, []Feed{movies}},
		{"sonarr only", config.Arr{}, sonarr, []Feed{shows, anime}},
		{"both", radarr, sonarr, []Feed{movies, shows, anime}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources, err := NewSources(tt.radarr, tt.sonarr, slog.New(slog.DiscardHandler))

			require.NoError(t, err)
			var got []Feed
			for _, src := range sources {
				got = append(got, src.Feeds()...)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewSourcesRejectsBadURL(t *testing.T) {
	_, err := NewSources(config.Arr{URL: "://radarr", APIKey: "radarr-key"}, config.Arr{}, slog.New(slog.DiscardHandler))

	require.ErrorContains(t, err, "radarr")
}
