package web

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestServer(addr string, watcher QueueWatcher) *Server {
	opts := testOptions()
	opts.Addr = addr
	opts.Watcher = watcher
	return NewServer(opts, slog.New(slog.DiscardHandler))
}

func TestServerShutsDownOnContextCancel(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		watcher *fakeWatcher
	}{
		{"idle connection", "/healthz", &fakeWatcher{}},
		{"open stream", "/api/queue/movies/stream", &fakeWatcher{stayOpen: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			s := newTestServer(ln.Addr().String(), tt.watcher)

			ctx, cancel := context.WithCancel(t.Context())
			errCh := make(chan error, 1)
			go func() { errCh <- s.serve(ctx, ln) }()

			base := "http://" + ln.Addr().String()
			login, err := http.Post(base+"/api/session", "text/plain", strings.NewReader(signInitData(testBotToken, memberID, time.Now())))
			require.NoError(t, err)
			_, err = io.Copy(io.Discard, login.Body)
			require.NoError(t, err)
			require.NoError(t, login.Body.Close())
			require.Len(t, login.Cookies(), 1)

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+tt.path, nil)
			require.NoError(t, err)
			req.AddCookie(login.Cookies()[0])
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			t.Cleanup(func() { assert.NoError(t, resp.Body.Close()) })
			require.Equal(t, http.StatusOK, resp.StatusCode)

			cancel()

			select {
			case err := <-errCh:
				assert.NoError(t, err)
			case <-time.After(2 * time.Second):
				t.Fatal("server did not shut down")
			}
		})
	}
}

func TestServerRunFailsWhenAddressInUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, ln.Close()) })

	err = newTestServer(ln.Addr().String(), &fakeWatcher{}).Run(t.Context())

	require.Error(t, err)
}
