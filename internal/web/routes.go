package web

import (
	"io/fs"
	"net/http"
)

func newRouter(static fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("GET /", http.FileServerFS(static))
	return mux
}
