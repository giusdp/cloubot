package broker

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestBroker(t *testing.T) *Broker {
	t.Helper()
	b, err := New(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, b.Close()) })
	return b
}

func receive(t *testing.T, ch <-chan []byte) []byte {
	t.Helper()
	select {
	case v, ok := <-ch:
		require.True(t, ok, "watch channel closed")
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for value")
		return nil
	}
}

func TestWatchStartsWithLatestValue(t *testing.T) {
	b := newTestBroker(t)
	require.NoError(t, b.Put(t.Context(), "radarr.queue", []byte("old")))
	require.NoError(t, b.Put(t.Context(), "radarr.queue", []byte("latest")))

	ch, err := b.Watch(t.Context(), "radarr.queue")
	require.NoError(t, err)

	assert.Equal(t, []byte("latest"), receive(t, ch))
}

func TestWatchReceivesUpdates(t *testing.T) {
	b := newTestBroker(t)
	ch, err := b.Watch(t.Context(), "radarr.queue")
	require.NoError(t, err)

	require.NoError(t, b.Put(t.Context(), "radarr.queue", []byte("first")))
	assert.Equal(t, []byte("first"), receive(t, ch))

	require.NoError(t, b.Put(t.Context(), "radarr.queue", []byte("second")))
	assert.Equal(t, []byte("second"), receive(t, ch))
}

func TestWatchIgnoresOtherKeys(t *testing.T) {
	b := newTestBroker(t)
	ch, err := b.Watch(t.Context(), "radarr.queue")
	require.NoError(t, err)

	require.NoError(t, b.Put(t.Context(), "sonarr.queue", []byte("sonarr")))
	require.NoError(t, b.Put(t.Context(), "radarr.queue", []byte("radarr")))

	assert.Equal(t, []byte("radarr"), receive(t, ch))
}

func TestWatchClosesWhenContextCancelled(t *testing.T) {
	b := newTestBroker(t)
	ctx, cancel := context.WithCancel(t.Context())
	ch, err := b.Watch(ctx, "radarr.queue")
	require.NoError(t, err)

	cancel()

	select {
	case _, ok := <-ch:
		assert.False(t, ok)
	case <-time.After(2 * time.Second):
		t.Fatal("watch channel not closed after cancel")
	}
}

func TestCloseRemovesStoreDir(t *testing.T) {
	b, err := New(t.Context())
	require.NoError(t, err)
	require.DirExists(t, b.storeDir)

	require.NoError(t, b.Close())

	_, err = os.Stat(b.storeDir)
	assert.ErrorIs(t, err, os.ErrNotExist)
}
