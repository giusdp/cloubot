package web

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type QueueWatcher interface {
	Watch(ctx context.Context, key string) (<-chan []byte, error)
}

func queueStream(watcher QueueWatcher, key string, keepAlive time.Duration, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		updates, err := watcher.Watch(r.Context(), key)
		if err != nil {
			logger.Error("watch queue failed", "key", key, "err", err)
			http.Error(w, "queue unavailable", http.StatusInternalServerError)
			return
		}

		h := w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Accel-Buffering", "no")

		rc := http.NewResponseController(w)
		if _, err := io.WriteString(w, "retry: 5000\n\n"); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}

		// Proxies and tunnels drop idle connections; a comment line keeps the stream alive
		// while the queue doesn't change.
		ticker := time.NewTicker(keepAlive)
		defer ticker.Stop()
		for {
			var err error
			select {
			case data, ok := <-updates:
				if !ok {
					return
				}
				_, err = fmt.Fprintf(w, "data: %s\n\n", data)
			case <-ticker.C:
				_, err = io.WriteString(w, ": ping\n\n")
			}
			if err == nil {
				err = rc.Flush()
			}
			if err != nil {
				return
			}
		}
	}
}
