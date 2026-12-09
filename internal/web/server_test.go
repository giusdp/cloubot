package web

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestServer(addr string, watcher QueueWatcher) *Server {
	return NewServer(addr, fstest.MapFS{}, watcher, map[string]string{"test": testKey}, slog.New(slog.DiscardHandler))
}

func TestServerShutsDownOnContextCancel(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		watcher *fakeWatcher
	}{
		{"idle connection", "/healthz", &fakeWatcher{}},
		{"open stream", "/api/queue/test/stream", &fakeWatcher{stayOpen: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			s := newTestServer(ln.Addr().String(), tt.watcher)

			ctx, cancel := context.WithCancel(t.Context())
			errCh := make(chan error, 1)
			go func() { errCh <- s.serve(ctx, ln) }()

			resp, err := http.Get("http://" + ln.Addr().String() + tt.path)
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
