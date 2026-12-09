package poller

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/giusdp/cloubot/internal/arr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testKey = "radarr.queue"

type sourceResult struct {
	items []arr.QueueItem
	err   error
}

type fakeSource struct {
	results []sourceResult
	calls   chan struct{}
}

func newFakeSource(results ...sourceResult) *fakeSource {
	return &fakeSource{results: results, calls: make(chan struct{}, 100)}
}

func (f *fakeSource) Queue(context.Context) ([]arr.QueueItem, error) {
	r := f.results[0]
	if len(f.results) > 1 {
		f.results = f.results[1:]
	}
	f.calls <- struct{}{}
	return r.items, r.err
}

type fakePublisher struct {
	t        *testing.T
	failNext int
	puts     chan []byte
}

func newFakePublisher(t *testing.T) *fakePublisher {
	return &fakePublisher{t: t, puts: make(chan []byte, 100)}
}

func (f *fakePublisher) Put(_ context.Context, key string, value []byte) error {
	assert.Equal(f.t, testKey, key)
	if f.failNext > 0 {
		f.failNext--
		return errors.New("broker down")
	}
	f.puts <- value
	return nil
}

func startPoller(t *testing.T, src *fakeSource, pub *fakePublisher, interval time.Duration) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	p := New(src, pub, testKey, interval, slog.New(slog.DiscardHandler))
	go func() { done <- p.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			assert.NoError(t, err)
		case <-time.After(2 * time.Second):
			t.Error("poller did not stop")
		}
	})
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("timed out")
		var zero T
		return zero
	}
}

func published(t *testing.T, pub *fakePublisher) []arr.QueueItem {
	t.Helper()
	var items []arr.QueueItem
	require.NoError(t, json.Unmarshal(receive(t, pub.puts), &items))
	return items
}

var (
	queueA = []arr.QueueItem{{ID: 1, Title: "Movie A", Progress: 0.1}}
	queueB = []arr.QueueItem{{ID: 1, Title: "Movie A", Progress: 0.2}}
)

func TestPublishesImmediatelyOnStart(t *testing.T) {
	pub := newFakePublisher(t)
	startPoller(t, newFakeSource(sourceResult{items: queueA}), pub, time.Hour)

	assert.Equal(t, queueA, published(t, pub))
}

func TestPublishesWhenQueueChanges(t *testing.T) {
	pub := newFakePublisher(t)
	startPoller(t, newFakeSource(sourceResult{items: queueA}, sourceResult{items: queueB}), pub, time.Millisecond)

	assert.Equal(t, queueA, published(t, pub))
	assert.Equal(t, queueB, published(t, pub))
}

func TestSkipsUnchangedQueue(t *testing.T) {
	src := newFakeSource(sourceResult{items: queueA})
	pub := newFakePublisher(t)
	startPoller(t, src, pub, time.Millisecond)

	for range 3 {
		receive(t, src.calls)
	}

	assert.Len(t, pub.puts, 1)
}

func TestKeepsPollingAfterSourceError(t *testing.T) {
	pub := newFakePublisher(t)
	src := newFakeSource(sourceResult{err: errors.New("radarr down")}, sourceResult{items: queueA})
	startPoller(t, src, pub, time.Millisecond)

	assert.Equal(t, queueA, published(t, pub))
}

func TestRetriesAfterPublishError(t *testing.T) {
	pub := newFakePublisher(t)
	pub.failNext = 1
	startPoller(t, newFakeSource(sourceResult{items: queueA}), pub, time.Millisecond)

	assert.Equal(t, queueA, published(t, pub))
}
