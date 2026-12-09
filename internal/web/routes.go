package web

import (
	"io/fs"
	"log/slog"
	"net/http"
	"time"
)

const keepAliveInterval = 25 * time.Second

func newRouter(static fs.FS, watcher QueueWatcher, streams map[string]string, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	for source, key := range streams {
		mux.HandleFunc("GET /api/queue/"+source+"/stream", queueStream(watcher, key, keepAliveInterval, logger))
	}
	mux.Handle("GET /", http.FileServerFS(static))
	return mux
}
