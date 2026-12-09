package arr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type client struct {
	queueURL string
	apiKey   string
	http     *http.Client
}

func newClient(baseURL, apiKey string, query url.Values) (client, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return client{}, fmt.Errorf("queue url: %w", err)
	}
	u = u.JoinPath("api/v3/queue")
	query.Set("pageSize", "1000")
	u.RawQuery = query.Encode()

	return client{
		queueURL: u.String(),
		apiKey:   apiKey,
		http:     &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func fetchQueue[T any](ctx context.Context, c client) ([]T, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.queueURL, nil)
	if err != nil {
		return nil, fmt.Errorf("queue request: %w", err)
	}
	req.Header.Set("X-Api-Key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("queue: %w", err)
	}
	defer func() {
		// Reading to EOF lets the transport reuse the connection for the next poll.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("queue: unexpected status %s", resp.Status)
	}

	var page struct {
		Records []T `json:"records"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("queue: decode: %w", err)
	}
	return page.Records, nil
}
