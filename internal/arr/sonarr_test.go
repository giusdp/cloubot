package arr

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fakeSonarr(t *testing.T, episodes http.HandlerFunc) (*Sonarr, *atomic.Int32) {
	queue, err := os.ReadFile("testdata/sonarr_queue.json")
	require.NoError(t, err)

	var episodeRequests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v3/episode" {
			episodeRequests.Add(1)
			episodes(w, r)
			return
		}
		assert.Equal(t, "/api/v3/queue", r.URL.Path)
		assert.Equal(t, "true", r.URL.Query().Get("includeSeries"))
		assert.Equal(t, "true", r.URL.Query().Get("includeEpisode"))
		_, err := w.Write(queue)
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)

	sonarr, err := newSonarr(srv.URL, "sonarr-key", slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	return sonarr, &episodeRequests
}

func serveEpisodes(t *testing.T) http.HandlerFunc {
	episodes, err := os.ReadFile("testdata/sonarr_episodes.json")
	require.NoError(t, err)

	return func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("includeImages"))
		assert.ElementsMatch(t, []string{"501", "502", "503"}, r.URL.Query()["episodeIds"])
		_, err := w.Write(episodes)
		assert.NoError(t, err)
	}
}

func TestSonarrQueues(t *testing.T) {
	sonarr, _ := fakeSonarr(t, serveEpisodes(t))

	got, err := sonarr.Queues(t.Context())

	require.NoError(t, err)
	assert.Equal(t, map[string][]QueueItem{
		"shows": {
			{
				ID:          "series-1-S01",
				Title:       "Fake Drama",
				Year:        2020,
				Season:      "S01",
				Status:      "downloading",
				State:       "downloading",
				Size:        2000000000,
				SizeLeft:    500000000,
				Progress:    0.75,
				SecondsLeft: 5 * 60,
				PosterURL:   "https://images.example.com/fake-drama-poster.jpg",
			},
			{
				ID:      "series-3-S2026",
				Title:   "Fake Late Show",
				Year:    2015,
				Season:  "S2026",
				Status:  "queued",
				State:   "importPending",
				Message: "No files found are eligible for import in Fake.Late.Show.S2026E01.iso; Sample",
			},
			{
				ID:          "series-4-S01",
				Title:       "Fake Pack Show",
				Year:        2023,
				Season:      "S01",
				Status:      "downloading",
				State:       "downloading",
				Size:        9000000000,
				SizeLeft:    6000000000,
				Progress:    1.0 / 3,
				SecondsLeft: 10 * 60,
				PosterURL:   "https://artworks.thetvdb.com/banners/v4/series/1/posters/fake-pack_t.jpg",
			},
			{
				ID:          "series-5-S03",
				Title:       "Fake Episode Show",
				Year:        2019,
				Season:      "S03",
				Status:      "queued",
				State:       "downloading",
				Message:     "S03E01: Not an upgrade for existing episode file(s)",
				Size:        3000000000,
				SizeLeft:    1500000000,
				Progress:    0.5,
				SecondsLeft: 8 * 60,
				PosterURL:   "https://images.example.com/fake-episode-show-poster.jpg",
				Episodes:    3,
				Downloads: []QueueItem{
					{
						ID:           "fake-episode-download-1",
						Title:        "Fake Episode Show",
						Year:         2019,
						Season:       "S03E01",
						EpisodeTitle: "Fake Episode 1",
						StillURL:     "https://images.example.com/fake-episode-show-s03e01.jpg",
						Status:       "completed",
						State:        "importBlocked",
						Message:      "Not an upgrade for existing episode file(s)",
						Size:         1000000000,
						Progress:     1,
						PosterURL:    "https://images.example.com/fake-episode-show-poster.jpg",
					},
					{
						ID:           "fake-episode-download-2",
						Title:        "Fake Episode Show",
						Year:         2019,
						Season:       "S03E02",
						EpisodeTitle: "Fake Episode 2",
						StillURL:     "https://images.example.com/fake-episode-show-s03e02.jpg",
						Status:       "downloading",
						State:        "downloading",
						Size:         1000000000,
						SizeLeft:     500000000,
						Progress:     0.5,
						SecondsLeft:  4 * 60,
						PosterURL:    "https://images.example.com/fake-episode-show-poster.jpg",
					},
					{
						ID:           "fake-episode-download-3",
						Title:        "Fake Episode Show",
						Year:         2019,
						Season:       "S03E03",
						EpisodeTitle: "Fake Episode 3",
						Status:       "queued",
						State:        "downloading",
						Size:         1000000000,
						SizeLeft:     1000000000,
						SecondsLeft:  8 * 60,
						PosterURL:    "https://images.example.com/fake-episode-show-poster.jpg",
					},
				},
			},
		},
		"anime": {
			{
				ID:          "series-2-S02",
				Title:       "Fake Anime",
				Year:        2018,
				Season:      "S02",
				Status:      "downloading",
				State:       "downloading",
				Size:        1000000000,
				SizeLeft:    1000000000,
				SecondsLeft: 26*3600 + 3*60 + 4,
				PosterURL:   "https://image.tmdb.org/t/p/w154/fake-anime-poster.jpg",
			},
		},
	}, got)
}

func episodeStills(queues map[string][]QueueItem) []string {
	var stills []string
	for _, item := range queues["shows"] {
		for _, d := range item.Downloads {
			stills = append(stills, d.StillURL)
		}
	}
	return stills
}

func TestSonarrKeepsEpisodeStills(t *testing.T) {
	sonarr, requests := fakeSonarr(t, serveEpisodes(t))

	_, err := sonarr.Queues(t.Context())
	require.NoError(t, err)
	got, err := sonarr.Queues(t.Context())

	require.NoError(t, err)
	assert.EqualValues(t, 1, requests.Load())
	assert.Equal(t, []string{
		"https://images.example.com/fake-episode-show-s03e01.jpg",
		"https://images.example.com/fake-episode-show-s03e02.jpg",
		"",
	}, episodeStills(got))
}

func TestSonarrQueuesWithoutEpisodeStills(t *testing.T) {
	sonarr, requests := fakeSonarr(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	_, err := sonarr.Queues(t.Context())
	require.NoError(t, err)
	got, err := sonarr.Queues(t.Context())

	require.NoError(t, err)
	assert.EqualValues(t, 2, requests.Load())
	assert.Equal(t, []string{"", "", ""}, episodeStills(got))
}

func TestSeasonRange(t *testing.T) {
	assert.Equal(t, "S01", seasonRange(1, 1))
	assert.Equal(t, "S01–S03", seasonRange(1, 3))
}
