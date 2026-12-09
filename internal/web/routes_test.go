package web

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

func TestRouter(t *testing.T) {
	static := fstest.MapFS{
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
		{"queue stream for a source", http.MethodGet, "/api/queue/movies/stream", http.StatusOK, "retry: 5000\n\ndata: []\n\n"},
		{"queue stream for an unknown source", http.MethodGet, "/api/queue/unknown/stream", http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)

			watcher := &fakeWatcher{values: [][]byte{[]byte("[]")}}
			newRouter(static, watcher, []string{"movies"}, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantBody != "" {
				assert.Equal(t, tt.wantBody, rec.Body.String())
			}
		})
	}
}

func TestRouterStreamWatchesFeedName(t *testing.T) {
	watcher := &fakeWatcher{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/queue/movies/stream", nil)

	newRouter(fstest.MapFS{}, watcher, []string{"movies"}, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

	assert.Equal(t, "movies", watcher.key)
}
