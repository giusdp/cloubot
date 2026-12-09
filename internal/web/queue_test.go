package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const testKey = "test.queue"

type fakeWatcher struct {
	values   [][]byte
	err      error
	stayOpen bool
	key      string
}

func (f *fakeWatcher) Watch(ctx context.Context, key string) (<-chan []byte, error) {
	f.key = key
	if f.err != nil {
		return nil, f.err
	}
	ch := make(chan []byte, len(f.values))
	for _, v := range f.values {
		ch <- v
	}
	if f.stayOpen {
		go func() {
			<-ctx.Done()
			close(ch)
		}()
	} else {
		close(ch)
	}
	return ch, nil
}

func TestQueueStream(t *testing.T) {
	watcher := &fakeWatcher{values: [][]byte{[]byte(`[{"id":1}]`), []byte(`[]`)}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/queue/test/stream", nil)

	queueStream(watcher, testKey, time.Hour, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/event-stream", rec.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
	assert.Equal(t, "no", rec.Header().Get("X-Accel-Buffering"))
	assert.Equal(t, "retry: 5000\n\ndata: [{\"id\":1}]\n\ndata: []\n\n", rec.Body.String())
	assert.Equal(t, testKey, watcher.key)
}

func TestQueueStreamKeepAlive(t *testing.T) {
	watcher := &fakeWatcher{stayOpen: true}
	ctx, cancel := context.WithCancel(t.Context())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/queue/test/stream", nil).WithContext(ctx)

	done := make(chan struct{})
	go func() {
		queueStream(watcher, testKey, time.Millisecond, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	<-done

	assert.Contains(t, rec.Body.String(), ": ping\n\n")
}

func TestQueueStreamWatchError(t *testing.T) {
	watcher := &fakeWatcher{err: errors.New("broker down")}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/queue/test/stream", nil)

	queueStream(watcher, testKey, time.Hour, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
