package arr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type client struct {
	queueURL   string
	commandURL string
	apiKey     string
	http       *http.Client
}

func newClient(baseURL, apiKey string, query url.Values) (client, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return client{}, fmt.Errorf("base url: %w", err)
	}
	queue := u.JoinPath("api/v3/queue")
	query.Set("pageSize", "1000")
	queue.RawQuery = query.Encode()

	return client{
		queueURL:   queue.String(),
		commandURL: u.JoinPath("api/v3/command").String(),
		apiKey:     apiKey,
		http:       &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (c client) do(ctx context.Context, method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.http.Do(req)
}

func drain(body io.ReadCloser) {
	// Reading to EOF lets the transport reuse the connection for the next poll.
	_, _ = io.Copy(io.Discard, io.LimitReader(body, 64<<10))
	_ = body.Close()
}

func fetchQueue[T any](ctx context.Context, c client) ([]T, error) {
	resp, err := c.do(ctx, http.MethodGet, c.queueURL, nil)
	if err != nil {
		return nil, fmt.Errorf("queue: %w", err)
	}
	defer drain(resp.Body)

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

func (c client) refreshDownloads(ctx context.Context) error {
	body := strings.NewReader(`{"name":"RefreshMonitoredDownloads"}`)
	resp, err := c.do(ctx, http.MethodPost, c.commandURL, body)
	if err != nil {
		return fmt.Errorf("refresh downloads: %w", err)
	}
	defer drain(resp.Body)

	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("refresh downloads: unexpected status %s", resp.Status)
	}
	return nil
}
