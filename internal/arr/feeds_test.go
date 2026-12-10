package arr

import (
	"testing"

	"github.com/giusdp/cloubot/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFeeds(t *testing.T) {
	radarr := config.Arr{URL: "http://radarr:7878", APIKey: "radarr-key"}
	sonarr := config.Arr{URL: "http://sonarr:8989", APIKey: "sonarr-key"}
	movies := [2]string{"movies", "Movies"}
	shows := [2]string{"shows", "Shows"}
	anime := [2]string{"anime", "Anime"}

	tests := []struct {
		name           string
		radarr, sonarr config.Arr
		want           [][2]string
	}{
		{"radarr only", radarr, config.Arr{}, [][2]string{movies}},
		{"sonarr only", config.Arr{}, sonarr, [][2]string{shows, anime}},
		{"both", radarr, sonarr, [][2]string{movies, shows, anime}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feeds, err := NewFeeds(tt.radarr, tt.sonarr)

			require.NoError(t, err)
			var got [][2]string
			for _, f := range feeds {
				assert.NotNil(t, f.Source)
				got = append(got, [2]string{f.Name, f.Title})
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewFeedsRejectsBadURL(t *testing.T) {
	_, err := NewFeeds(config.Arr{URL: "://radarr", APIKey: "radarr-key"}, config.Arr{})

	require.ErrorContains(t, err, "radarr")
}
