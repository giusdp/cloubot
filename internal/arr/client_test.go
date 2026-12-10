package arr

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testRecord struct {
	ID int `json:"id"`
}

func TestFetchQueue(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v3/queue", r.URL.Path)
		assert.Equal(t, "test-key", r.Header.Get("X-Api-Key"))
		assert.Equal(t, "1000", r.URL.Query().Get("pageSize"))
		assert.Equal(t, "true", r.URL.Query().Get("includeThing"))
		_, err := w.Write([]byte(`{"records":[{"id":1},{"id":2}]}`))
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)

	c, err := newClient(srv.URL, "test-key", url.Values{"includeThing": {"true"}})
	require.NoError(t, err)

	got, err := fetchQueue[testRecord](t.Context(), c)

	require.NoError(t, err)
	assert.Equal(t, []testRecord{{ID: 1}, {ID: 2}}, got)
}

func TestFetchQueueTrailingSlashInURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v3/queue", r.URL.Path)
		_, err := w.Write([]byte(`{"records":[]}`))
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)

	c, err := newClient(srv.URL+"/", "test-key", url.Values{})
	require.NoError(t, err)

	got, err := fetchQueue[testRecord](t.Context(), c)

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestFetchQueueHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	c, err := newClient(srv.URL, "wrong-key", url.Values{})
	require.NoError(t, err)

	got, err := fetchQueue[testRecord](t.Context(), c)

	require.ErrorContains(t, err, "401")
	assert.Nil(t, got)
}

func TestNewClientRejectsInvalidURL(t *testing.T) {
	_, err := newClient("http://[::1", "test-key", url.Values{})

	require.Error(t, err)
}

func TestRefreshDownloads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/v3/command", r.URL.Path)
		assert.Equal(t, "test-key", r.Header.Get("X-Api-Key"))
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"name":"RefreshMonitoredDownloads"}`, string(body))
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(srv.Close)

	c, err := newClient(srv.URL, "test-key", url.Values{})
	require.NoError(t, err)

	require.NoError(t, c.refreshDownloads(t.Context()))
}

func TestRefreshDownloadsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)

	c, err := newClient(srv.URL, "test-key", url.Values{})
	require.NoError(t, err)

	require.ErrorContains(t, c.refreshDownloads(t.Context()), "403")
}
