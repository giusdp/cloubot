package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouter(t *testing.T) {
	opts := testOptions()
	opts.Static = fstest.MapFS{
		"index.html":    {Data: []byte("<h1>cloubot</h1>")},
		"assets/app.js": {Data: []byte("console.log('hi')")},
	}

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"healthz", http.MethodGet, "/healthz", http.StatusOK, ""},
		{"healthz rejects POST", http.MethodPost, "/healthz", http.StatusMethodNotAllowed, ""},
		{"serves index at root", http.MethodGet, "/", http.StatusOK, "<h1>cloubot</h1>"},
		{"serves assets", http.MethodGet, "/assets/app.js", http.StatusOK, "console.log('hi')"},
		{"unknown path", http.MethodGet, "/nope", http.StatusNotFound, ""},
		{"api routes need a session", http.MethodGet, "/api/queue/unknown/stream", http.StatusUnauthorized, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)

			newRouter(opts, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantBody != "" {
				assert.Equal(t, tt.wantBody, rec.Body.String())
			}
		})
	}
}

func TestRouterStreamWatchesFeedName(t *testing.T) {
	watcher := &fakeWatcher{}
	opts := testOptions()
	opts.Watcher = watcher
	h := newRouter(opts, slog.New(slog.DiscardHandler))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/queue/movies/stream", nil)
	req.AddCookie(sessionFor(t, h, memberID))

	h.ServeHTTP(rec, req)

	assert.Equal(t, "movies", watcher.key)
}

func TestRouterSignInReturnsFeeds(t *testing.T) {
	opts := testOptions()
	opts.Feeds = []Feed{{Name: "movies", Title: "Movies"}, {Name: "anime", Title: "Anime"}}

	res := signIn(newRouter(opts, slog.New(slog.DiscardHandler)), memberID)

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "application/json", res.Header.Get("Content-Type"))
	assert.JSONEq(t, `[{"name":"movies","title":"Movies"},{"name":"anime","title":"Anime"}]`, string(body))
}
