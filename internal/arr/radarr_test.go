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

func TestRadarrQueue(t *testing.T) {
	fixture, err := os.ReadFile("testdata/radarr_queue.json")
	require.NoError(t, err)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v3/queue", r.URL.Path)
		assert.Equal(t, "radarr-key", r.Header.Get("X-Api-Key"))
		assert.Equal(t, "true", r.URL.Query().Get("includeMovie"))
		assert.Equal(t, "1000", r.URL.Query().Get("pageSize"))
		_, err := w.Write(fixture)
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)

	radarr, err := NewRadarr(srv.URL, "radarr-key")
	require.NoError(t, err)

	got, err := radarr.Queue(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []QueueItem{
		{
			ID:        101,
			Title:     "Stuck Movie",
			Year:      1999,
			Status:    "queued",
			State:     "downloading",
			Message:   "qBittorrent is downloading metadata",
			PosterURL: "https://images.example.com/stuck-poster.jpg",
		},
		{
			ID:        102,
			Title:     "Downloading Movie",
			Year:      2005,
			Status:    "downloading",
			State:     "downloading",
			Size:      4000000000,
			SizeLeft:  1000000000,
			Progress:  0.75,
			TimeLeft:  12*time.Minute + 34*time.Second,
			PosterURL: "https://image.tmdb.org/t/p/w154/fake-downloading-poster.jpg",
		},
	}, got)
}

func TestRadarrQueueTrailingSlashInURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v3/queue", r.URL.Path)
		_, err := w.Write([]byte(`{"records":[]}`))
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)

	radarr, err := NewRadarr(srv.URL+"/", "radarr-key")
	require.NoError(t, err)

	got, err := radarr.Queue(t.Context())

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestRadarrQueueHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	radarr, err := NewRadarr(srv.URL, "wrong-key")
	require.NoError(t, err)

	got, err := radarr.Queue(t.Context())

	require.ErrorContains(t, err, "401")
	assert.Nil(t, got)
}

func TestParseTimeLeft(t *testing.T) {
	tests := []struct {
		in   string
		want time.Duration
	}{
		{"00:12:34", 12*time.Minute + 34*time.Second},
		{"02:00:00", 2 * time.Hour},
		{"1.02:03:04", 26*time.Hour + 3*time.Minute + 4*time.Second},
		{"", 0},
		{"soon", 0},
		{"1:2", 0},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			assert.Equal(t, tt.want, parseTimeLeft(tt.in))
		})
	}
}

func TestNewRadarrRejectsInvalidURL(t *testing.T) {
	_, err := NewRadarr("http://[::1", "radarr-key")

	require.Error(t, err)
}
