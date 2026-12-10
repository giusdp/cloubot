package arr

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
)

type QueueItem struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	Year         int         `json:"year"`
	Season       string      `json:"season,omitempty"`
	EpisodeTitle string      `json:"episodeTitle,omitempty"`
	Status       string      `json:"status"`
	State        string      `json:"state"`
	Message      string      `json:"message,omitempty"`
	Size         int64       `json:"size"`
	SizeLeft     int64       `json:"sizeLeft"`
	Progress     float64     `json:"progress"`
	SecondsLeft  int64       `json:"secondsLeft"`
	PosterURL    string      `json:"posterUrl,omitempty"`
	StillURL     string      `json:"stillUrl,omitempty"`
	Episodes     int         `json:"episodes,omitempty"`
	Downloads    []QueueItem `json:"downloads,omitempty"`
}

type queueRecord struct {
	ID                   int             `json:"id"`
	Status               string          `json:"status"`
	TrackedDownloadState string          `json:"trackedDownloadState"`
	ErrorMessage         string          `json:"errorMessage"`
	StatusMessages       []statusMessage `json:"statusMessages"`
	Size                 float64         `json:"size"`
	SizeLeft             float64         `json:"sizeleft"`
	TimeLeft             string          `json:"timeleft"`
}

type statusMessage struct {
	Messages []string `json:"messages"`
}

func (r queueRecord) item(m media) QueueItem {
	size, sizeLeft := int64(r.Size), int64(r.SizeLeft)
	return QueueItem{
		ID:          strconv.Itoa(r.ID),
		Title:       m.Title,
		Year:        m.Year,
		PosterURL:   posterURL(m.Images),
		Status:      r.Status,
		State:       r.TrackedDownloadState,
		Message:     r.message(),
		Size:        size,
		SizeLeft:    sizeLeft,
		Progress:    progress(size, sizeLeft),
		SecondsLeft: int64(parseTimeLeft(r.TimeLeft).Seconds()),
	}
}

func (r queueRecord) message() string {
	message := r.ErrorMessage
	if message == "" {
		var messages []string
		for _, sm := range r.StatusMessages {
			messages = append(messages, sm.Messages...)
		}
		message = strings.Join(messages, "; ")
	}
	return hideDirectories(message)
}

func hideDirectories(message string) string {
	words := strings.Fields(message)
	for i, word := range words {
		if strings.HasPrefix(word, "/") || len(word) > 2 && word[1] == ':' && word[2] == '\\' {
			words[i] = path.Base(strings.ReplaceAll(word, `\`, "/"))
		}
	}
	return strings.Join(words, " ")
}

type media struct {
	Title  string  `json:"title"`
	Year   int     `json:"year"`
	Images []image `json:"images"`
}

type image struct {
	CoverType string `json:"coverType"`
	RemoteURL string `json:"remoteUrl"`
}

const (
	tmdbOriginal = "https://image.tmdb.org/t/p/original/"
	tvdbV4       = "https://artworks.thetvdb.com/banners/v4/"
)

// Full-size posters are hundreds of KB to megabytes; the dashboard only needs a thumbnail.
func posterURL(images []image) string {
	for _, img := range images {
		if img.CoverType != "poster" {
			continue
		}
		u := img.RemoteURL
		if rest, ok := strings.CutPrefix(u, tmdbOriginal); ok {
			return "https://image.tmdb.org/t/p/w154/" + rest
		}
		if strings.HasPrefix(u, tvdbV4) {
			ext := path.Ext(u)
			return strings.TrimSuffix(u, ext) + "_t" + ext
		}
		return u
	}
	return ""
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
