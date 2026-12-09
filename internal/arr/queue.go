package arr

import (
	"fmt"
	"strings"
	"time"
)

type QueueItem struct {
	ID        int           `json:"id"`
	Title     string        `json:"title"`
	Year      int           `json:"year"`
	Status    string        `json:"status"`
	State     string        `json:"state"`
	Message   string        `json:"message,omitempty"`
	Size      int64         `json:"size"`
	SizeLeft  int64         `json:"sizeLeft"`
	Progress  float64       `json:"progress"`
	TimeLeft  time.Duration `json:"timeLeft"`
	PosterURL string        `json:"posterUrl,omitempty"`
}

const tmdbOriginal = "https://image.tmdb.org/t/p/original/"

// posterThumb swaps a full-size TMDB poster for a small one; the dashboard shows it at thumbnail size.
func posterThumb(url string) string {
	if path, ok := strings.CutPrefix(url, tmdbOriginal); ok {
		return "https://image.tmdb.org/t/p/w154/" + path
	}
	return url
}

func progress(size, sizeLeft int64) float64 {
	if size <= 0 {
		return 0
	}
	return float64(size-sizeLeft) / float64(size)
}

// parseTimeLeft parses the .NET TimeSpan format the *arr apps use ("hh:mm:ss" or "d.hh:mm:ss").
// Unknown or malformed values return 0.
func parseTimeLeft(s string) time.Duration {
	var d, h, m, sec int
	if _, err := fmt.Sscanf(s, "%d.%d:%d:%d", &d, &h, &m, &sec); err != nil {
		d = 0
		if _, err := fmt.Sscanf(s, "%d:%d:%d", &h, &m, &sec); err != nil {
			return 0
		}
	}
	return time.Duration(d)*24*time.Hour +
		time.Duration(h)*time.Hour +
		time.Duration(m)*time.Minute +
		time.Duration(sec)*time.Second
}
