package web

import (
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
		api.Handle("GET /api/queue/"+feed+"/stream", queueStream(opts.Watcher, feed, keepAliveInterval, logger))
	}
	mux.Handle("POST /api/session", auth.signIn())
	mux.Handle("GET /api/", auth.require(api))
	mux.Handle("GET /", http.FileServerFS(opts.Static))
	return mux
}
