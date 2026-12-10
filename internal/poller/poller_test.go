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

type sourceResult struct {
	queues map[string][]arr.QueueItem
	err    error
}

type fakeSource struct {
	feeds     []arr.Feed
	results   []sourceResult
	calls     chan struct{}
	refreshes chan struct{}
}

func newFakeSource(results ...sourceResult) *fakeSource {
	return &fakeSource{
		feeds:     []arr.Feed{{Name: "movies"}},
		results:   results,
		calls:     make(chan struct{}, 100),
		refreshes: make(chan struct{}, 100),
	}
}

func (f *fakeSource) Feeds() []arr.Feed { return f.feeds }

func (f *fakeSource) Queues(context.Context) (map[string][]arr.QueueItem, error) {
	r := f.results[0]
	if len(f.results) > 1 {
		f.results = f.results[1:]
	}
	f.calls <- struct{}{}
	return r.queues, r.err
}

func (f *fakeSource) Refresh(context.Context) error {
	f.refreshes <- struct{}{}
	return nil
}

type put struct {
	key   string
	value []byte
}

type fakePublisher struct {
	failNext int
	puts     chan put
}

func newFakePublisher() *fakePublisher {
	return &fakePublisher{puts: make(chan put, 100)}
}

func (f *fakePublisher) Put(_ context.Context, key string, value []byte) error {
	if f.failNext > 0 {
		f.failNext--
		return errors.New("broker down")
	}
	f.puts <- put{key, value}
	return nil
}

func startPoller(t *testing.T, src *fakeSource, pub *fakePublisher, interval time.Duration) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	p := New(src, pub, interval, slog.New(slog.DiscardHandler))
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

func movies(items []arr.QueueItem) sourceResult {
	return sourceResult{queues: map[string][]arr.QueueItem{"movies": items}}
}

func assertPublished(t *testing.T, pub *fakePublisher, wantKey string, want []arr.QueueItem) {
	t.Helper()
	p := receive(t, pub.puts)
	var items []arr.QueueItem
	require.NoError(t, json.Unmarshal(p.value, &items))
	assert.Equal(t, wantKey, p.key)
	assert.Equal(t, want, items)
}

var (
	queueA = []arr.QueueItem{{ID: "1", Title: "Movie A", Progress: 0.1}}
	queueB = []arr.QueueItem{{ID: "1", Title: "Movie A", Progress: 0.2}}
)

func TestPublishesImmediatelyOnStart(t *testing.T) {
	pub := newFakePublisher()
	startPoller(t, newFakeSource(movies(queueA)), pub, time.Hour)

	assertPublished(t, pub, "movies", queueA)
}

func TestPublishesWhenQueueChanges(t *testing.T) {
	pub := newFakePublisher()
	startPoller(t, newFakeSource(movies(queueA), movies(queueB)), pub, time.Millisecond)

	assertPublished(t, pub, "movies", queueA)
	assertPublished(t, pub, "movies", queueB)
}

func TestPublishesOnlyTheFeedsThatChanged(t *testing.T) {
	before := sourceResult{queues: map[string][]arr.QueueItem{"shows": queueA, "anime": queueA}}
	after := sourceResult{queues: map[string][]arr.QueueItem{"shows": queueA, "anime": queueB}}
	src := newFakeSource(before, after)
	src.feeds = []arr.Feed{{Name: "shows"}, {Name: "anime"}}
	pub := newFakePublisher()
	startPoller(t, src, pub, time.Millisecond)

	first, second := receive(t, pub.puts), receive(t, pub.puts)
	assert.ElementsMatch(t, []string{"shows", "anime"}, []string{first.key, second.key})
	assertPublished(t, pub, "anime", queueB)

	for range 3 {
		receive(t, src.calls)
	}
	assert.Empty(t, pub.puts)
}

func TestPublishesAnEmptyListForAFeedWithNothingQueued(t *testing.T) {
	pub := newFakePublisher()
	startPoller(t, newFakeSource(sourceResult{}), pub, time.Hour)

	p := receive(t, pub.puts)
	assert.Equal(t, "movies", p.key)
	assert.JSONEq(t, "[]", string(p.value))
}

func TestKeepsPollingAfterSourceError(t *testing.T) {
	pub := newFakePublisher()
	src := newFakeSource(sourceResult{err: errors.New("radarr down")}, movies(queueA))
	startPoller(t, src, pub, time.Millisecond)

	assertPublished(t, pub, "movies", queueA)
}

func TestRetriesAfterPublishError(t *testing.T) {
	pub := newFakePublisher()
	pub.failNext = 1
	startPoller(t, newFakeSource(movies(queueA)), pub, time.Millisecond)

	assertPublished(t, pub, "movies", queueA)
}

func TestRefreshesTheSourceWhileSomethingIsQueued(t *testing.T) {
	src := newFakeSource(movies(queueA))
	startPoller(t, src, newFakePublisher(), time.Hour)

	receive(t, src.refreshes)
}

func TestDoesNotRefreshTheSourceWhenNothingIsQueued(t *testing.T) {
	src := newFakeSource(sourceResult{queues: map[string][]arr.QueueItem{"movies": {}}})
	startPoller(t, src, newFakePublisher(), time.Millisecond)

	receive(t, src.calls)
	receive(t, src.calls)
	assert.Empty(t, src.refreshes)
}
