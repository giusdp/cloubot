package arr

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type Sonarr struct {
	client client
	logger *slog.Logger
	stills map[int]string
}

func newSonarr(baseURL, apiKey string, logger *slog.Logger) (*Sonarr, error) {
	c, err := newClient(baseURL, apiKey, url.Values{"includeSeries": {"true"}, "includeEpisode": {"true"}})
	if err != nil {
		return nil, err
	}
	return &Sonarr{client: c, logger: logger}, nil
}

var (
	showsFeed = Feed{"shows", "Shows"}
	animeFeed = Feed{"anime", "Anime"}
)

func (s *Sonarr) Feeds() []Feed { return []Feed{showsFeed, animeFeed} }

type sonarrRecord struct {
	queueRecord
	DownloadID   string `json:"downloadId"`
	SeriesID     int    `json:"seriesId"`
	EpisodeID    int    `json:"episodeId"`
	SeasonNumber int    `json:"seasonNumber"`
	Episode      struct {
		EpisodeNumber int    `json:"episodeNumber"`
		Title         string `json:"title"`
	} `json:"episode"`
	Series struct {
		media
		SeriesType string `json:"seriesType"`
	} `json:"series"`
}

func seasonRange(first, last int) string {
	if first == last {
		return fmt.Sprintf("S%02d", first)
	}
	return fmt.Sprintf("S%02d–S%02d", first, last)
}

type download struct {
	feed        string
	seriesID    int
	item        QueueItem
	first, last int
	episodes    int
	episode     int
	episodeID   int
	title       string
}

func (d *download) label() string {
	if d.episodes == 1 {
		return fmt.Sprintf("S%02dE%02d", d.first, d.episode)
	}
	return seasonRange(d.first, d.last)
}

func (s *Sonarr) Refresh(ctx context.Context) error {
	if err := s.client.refreshDownloads(ctx); err != nil {
		return fmt.Errorf("sonarr: %w", err)
	}
	return nil
}

func (d *download) showID() string {
	return fmt.Sprintf("series-%d-%s", d.seriesID, seasonRange(d.first, d.last))
}

type show []*download

// A season pack is one download that Sonarr lists once per episode, each with the pack's totals.
// Separate downloads of the same series and season are shown as one item that lists them.
func (s *Sonarr) Queues(ctx context.Context) (map[string][]QueueItem, error) {
	records, err := fetchQueue[sonarrRecord](ctx, s.client)
	if err != nil {
		return nil, fmt.Errorf("sonarr: %w", err)
	}

	var downloads []*download
	byID := make(map[string]*download)
	for _, rec := range records {
		if d, ok := byID[rec.DownloadID]; ok {
			d.first = min(d.first, rec.SeasonNumber)
			d.last = max(d.last, rec.SeasonNumber)
			d.episodes++
			continue
		}
		feed := showsFeed.Name
		if rec.Series.SeriesType == "anime" {
			feed = animeFeed.Name
		}
		d := &download{
			feed:      feed,
			seriesID:  rec.SeriesID,
			item:      rec.item(rec.Series.media),
			first:     rec.SeasonNumber,
			last:      rec.SeasonNumber,
			episodes:  1,
			episode:   rec.Episode.EpisodeNumber,
			episodeID: rec.EpisodeID,
			title:     rec.Episode.Title,
		}
		downloads = append(downloads, d)
		if rec.DownloadID != "" {
			d.item.ID = rec.DownloadID
			byID[rec.DownloadID] = d
		}
	}

	var shows []show
	index := make(map[string]int)
	for _, d := range downloads {
		key := d.showID()
		i, ok := index[key]
		if !ok {
			i = len(shows)
			index[key] = i
			shows = append(shows, nil)
		}
		shows[i] = append(shows[i], d)
	}

	s.loadStills(ctx, shows)
	queues := make(map[string][]QueueItem)
	for _, sh := range shows {
		queues[sh[0].feed] = append(queues[sh[0].feed], sh.item(s.stills))
	}
	return queues, nil
}

// The queue carries no episode images, so the stills of the episodes listed under a grouped item
// come from the episode endpoint and are kept for as long as those episodes stay queued.
func (s *Sonarr) loadStills(ctx context.Context, shows []show) {
	stills := make(map[int]string)
	var missing []int
	for _, sh := range shows {
		if len(sh) == 1 {
			continue
		}
		for _, d := range sh {
			if still, ok := s.stills[d.episodeID]; ok {
				stills[d.episodeID] = still
			} else if d.episodeID != 0 {
				missing = append(missing, d.episodeID)
			}
		}
	}
	s.stills = stills
	if len(missing) == 0 {
		return
	}

	query := url.Values{"includeImages": {"true"}}
	for _, id := range missing {
		query.Add("episodeIds", strconv.Itoa(id))
	}
	var episodes []struct {
		ID     int     `json:"id"`
		Images []image `json:"images"`
	}
	if err := s.client.getJSON(ctx, "api/v3/episode", query, &episodes); err != nil {
		s.logger.Warn("sonarr episode stills failed", "err", err)
		return
	}
	for _, id := range missing {
		stills[id] = ""
	}
	for _, ep := range episodes {
		for _, img := range ep.Images {
			if img.CoverType == "screenshot" {
				stills[ep.ID] = img.RemoteURL
				break
			}
		}
	}
}

func (sh show) item(stills map[int]string) QueueItem {
	item := sh[0].item
	item.ID = sh[0].showID()
	item.Season = seasonRange(sh[0].first, sh[0].last)
	if len(sh) == 1 {
		return item
	}

	slices.SortFunc(sh, func(a, b *download) int {
		return cmp.Or(cmp.Compare(a.first, b.first), cmp.Compare(a.last, b.last), cmp.Compare(a.episode, b.episode))
	})
	item.Size, item.SizeLeft, item.SecondsLeft = 0, 0, 0
	var behind QueueItem
	var messages []string
	for _, d := range sh {
		child := d.item
		child.Season = d.label()
		if d.episodes == 1 {
			child.EpisodeTitle = d.title
		}
		child.StillURL = stills[d.episodeID]
		item.Size += child.Size
		item.SizeLeft += child.SizeLeft
		item.SecondsLeft = max(item.SecondsLeft, child.SecondsLeft)
		item.Episodes += d.episodes
		item.Downloads = append(item.Downloads, child)
		if child.SizeLeft >= behind.SizeLeft {
			behind = child
		}
		if child.Message != "" {
			messages = append(messages, child.Season+": "+child.Message)
		}
	}
	item.Status, item.State = behind.Status, behind.State
	item.Message = strings.Join(messages, "; ")
	item.Progress = progress(item.Size, item.SizeLeft)
	return item
}
