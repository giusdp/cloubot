package arr

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMessageHidesDirectories(t *testing.T) {
	tests := map[string]struct {
		in   string
		want string
	}{
		"file":           {"No files found in /srv/incoming/Fake.Movie.2001.iso", "No files found in Fake.Movie.2001.iso"},
		"folder":         {"Not accessible: /srv/incoming/Fake.Movie.2001/ Ensure it exists", "Not accessible: Fake.Movie.2001/ Ensure it exists"},
		"windows":        {`Destination exists: D:\Media\Movies\fake.mkv`, "Destination exists: fake.mkv"},
		"whole message":  {"/srv/incoming/Fake.Show.S01E01.mkv", "Fake.Show.S01E01.mkv"},
		"url":            {"Unable to reach http://torrent.example.internal:8080/api", "Unable to reach http://torrent.example.internal:8080/api"},
		"slash in words": {"Check the file/folder permissions", "Check the file/folder permissions"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, queueRecord{ErrorMessage: tt.in}.message())
		})
	}
}
