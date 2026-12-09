package web

import (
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)

			newRouter(static).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantBody != "" {
				assert.Equal(t, tt.wantBody, rec.Body.String())
			}
		})
	}
}
