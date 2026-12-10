package web

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

const keepAliveInterval = 25 * time.Second

func newRouter(opts Options, logger *slog.Logger) http.Handler {
	auth := newAuthenticator(opts.BotToken, opts.Members, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	api := http.NewServeMux()
	for _, feed := range opts.Feeds {
		api.Handle("GET /api/queue/"+feed.Name+"/stream", queueStream(opts.Watcher, feed.Name, keepAliveInterval, logger))
	}
	feeds := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(opts.Feeds)
	})
	mux.Handle("POST /api/session", auth.signIn(feeds))
	mux.Handle("GET /api/", auth.require(api))
	mux.Handle("GET /", http.FileServerFS(opts.Static))
	return mux
}
