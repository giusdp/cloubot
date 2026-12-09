package arr

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSonarrQueues(t *testing.T) {
	fixture, err := os.ReadFile("testdata/sonarr_queue.json")
	require.NoError(t, err)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("includeSeries"))
		assert.Equal(t, "true", r.URL.Query().Get("includeEpisode"))
		_, err := w.Write(fixture)
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)

	sonarr, err := NewSonarr(srv.URL, "sonarr-key")
	require.NoError(t, err)

	tests := []struct {
		name  string
		queue SeriesQueue
		want  []QueueItem
	}{
		{"shows exclude anime", sonarr.Shows(), []QueueItem{
			{
				ID:        201,
				Title:     "Fake Drama",
				Year:      2020,
				Episode:   "S01E02",
				Status:    "downloading",
				State:     "downloading",
				Size:      2000000000,
				SizeLeft:  500000000,
				Progress:  0.75,
				TimeLeft:  5 * time.Minute,
				PosterURL: "https://images.example.com/fake-drama-poster.jpg",
			},
			{
				ID:      203,
				Title:   "Fake Late Show",
				Year:    2015,
				Episode: "S2026E12",
				Status:  "queued",
				State:   "importPending",
				Message: "No files found are eligible for import",
			},
		}},
		{"anime", sonarr.Anime(), []QueueItem{
			{
				ID:        202,
				Title:     "Fake Anime",
				Year:      2018,
				Episode:   "S02E05",
				Status:    "downloading",
				State:     "downloading",
				Size:      1000000000,
				SizeLeft:  1000000000,
				TimeLeft:  26*time.Hour + 3*time.Minute + 4*time.Second,
				PosterURL: "https://image.tmdb.org/t/p/w154/fake-anime-poster.jpg",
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
