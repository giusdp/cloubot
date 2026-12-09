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

type Radarr struct {
	queueURL string
	apiKey   string
	client   *http.Client
}

func NewRadarr(baseURL, apiKey string) (*Radarr, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("radarr url: %w", err)
	}
	u = u.JoinPath("api/v3/queue")
	u.RawQuery = url.Values{"includeMovie": {"true"}, "pageSize": {"1000"}}.Encode()

	return &Radarr{
		queueURL: u.String(),
		apiKey:   apiKey,
		client:   &http.Client{Timeout: 10 * time.Second},
	}, nil
}

type radarrQueuePage struct {
	Records []radarrQueueRecord `json:"records"`
}

type radarrQueueRecord struct {
	ID    int `json:"id"`
	Movie struct {
		Title  string `json:"title"`
		Year   int    `json:"year"`
		Images []struct {
			CoverType string `json:"coverType"`
			RemoteURL string `json:"remoteUrl"`
		} `json:"images"`
	} `json:"movie"`
	Status               string  `json:"status"`
	TrackedDownloadState string  `json:"trackedDownloadState"`
	ErrorMessage         string  `json:"errorMessage"`
	Size                 float64 `json:"size"`
	SizeLeft             float64 `json:"sizeleft"`
	TimeLeft             string  `json:"timeleft"`
}

func (r *Radarr) Queue(ctx context.Context) ([]QueueItem, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.queueURL, nil)
	if err != nil {
		return nil, fmt.Errorf("radarr queue request: %w", err)
	}
	req.Header.Set("X-Api-Key", r.apiKey)

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("radarr queue: %w", err)
	}
	defer func() {
		// Reading to EOF lets the transport reuse the connection for the next poll.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("radarr queue: unexpected status %s", resp.Status)
	}

	var page radarrQueuePage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("radarr queue: decode: %w", err)
	}

	items := make([]QueueItem, 0, len(page.Records))
	for _, rec := range page.Records {
		items = append(items, rec.toQueueItem())
	}
	return items, nil
}

func (rec radarrQueueRecord) toQueueItem() QueueItem {
	size, sizeLeft := int64(rec.Size), int64(rec.SizeLeft)

	var poster string
	for _, img := range rec.Movie.Images {
		if img.CoverType == "poster" {
			poster = posterThumb(img.RemoteURL)
			break
		}
	}

	return QueueItem{
		ID:        rec.ID,
		Title:     rec.Movie.Title,
		Year:      rec.Movie.Year,
		Status:    rec.Status,
		State:     rec.TrackedDownloadState,
		Message:   rec.ErrorMessage,
		Size:      size,
		SizeLeft:  sizeLeft,
		Progress:  progress(size, sizeLeft),
		TimeLeft:  parseTimeLeft(rec.TimeLeft),
		PosterURL: poster,
	}
}
