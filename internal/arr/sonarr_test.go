package arr

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSonarrQueues(t *testing.T) {
	fixture, err := os.ReadFile("testdata/sonarr_queue.json")
	require.NoError(t, err)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("includeSeries"))
		assert.False(t, r.URL.Query().Has("includeEpisode"))
		_, err := w.Write(fixture)
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)

	sonarr, err := newSonarr(srv.URL, "sonarr-key")
	require.NoError(t, err)

	tests := []struct {
		name  string
		queue SeriesQueue
		want  []QueueItem
	}{
		{"shows exclude anime", sonarr.Shows(), []QueueItem{
			{
				ID:          201,
				Title:       "Fake Drama",
				Year:        2020,
				Season:      "S01",
				Status:      "downloading",
				State:       "downloading",
				Size:        2000000000,
				SizeLeft:    500000000,
				Progress:    0.75,
				SecondsLeft: 5 * 60,
				PosterURL:   "https://images.example.com/fake-drama-poster.jpg",
			},
			{
				ID:      203,
				Title:   "Fake Late Show",
				Year:    2015,
				Season:  "S2026",
				Status:  "queued",
				State:   "importPending",
				Message: "No files found are eligible for import",
			},
			{
				ID:          204,
				Title:       "Fake Pack Show",
				Year:        2023,
				Season:      "S01",
				Status:      "downloading",
				State:       "downloading",
				Size:        9000000000,
				SizeLeft:    6000000000,
				Progress:    1.0 / 3,
				SecondsLeft: 10 * 60,
				PosterURL:   "https://artworks.thetvdb.com/banners/v4/series/1/posters/fake-pack_t.jpg",
			},
		}},
		{"anime", sonarr.Anime(), []QueueItem{
			{
				ID:          202,
				Title:       "Fake Anime",
				Year:        2018,
				Season:      "S02",
				Status:      "downloading",
				State:       "downloading",
				Size:        1000000000,
				SizeLeft:    1000000000,
				SecondsLeft: 26*3600 + 3*60 + 4,
				PosterURL:   "https://image.tmdb.org/t/p/w154/fake-anime-poster.jpg",
			},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.queue.Queue(t.Context())

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSeasonRange(t *testing.T) {
	assert.Equal(t, "S01", seasonRange(1, 1))
	assert.Equal(t, "S01–S03", seasonRange(1, 3))
}
