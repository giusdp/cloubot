package config

import (
	"maps"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var validEnv = map[string]string{
	"TELEGRAM_TOKEN": "test-token",
	"MINIAPP_URL":    "https://t.me/test_bot/app",
	"GROUP_CHAT_ID":  "-100123",
	"RADARR_URL":     "http://radarr:7878",
	"RADARR_API_KEY": "radarr-key",
	"SONARR_URL":     "http://sonarr:8989",
	"SONARR_API_KEY": "sonarr-key",
	"HTTP_ADDR":      ":9000",
	"LOG_LEVEL":      "debug",
	"LOG_FORMAT":     "text",
	"POLL_INTERVAL":  "10s",
}

var (
	noRadarr = map[string]string{"RADARR_URL": "", "RADARR_API_KEY": ""}
	noSonarr = map[string]string{"SONARR_URL": "", "SONARR_API_KEY": ""}
)

var validConfig = Config{
	TelegramToken: "test-token",
	MiniAppURL:    "https://t.me/test_bot/app",
	GroupChatID:   -100123,
	Radarr:        Arr{URL: "http://radarr:7878", APIKey: "radarr-key"},
	Sonarr:        Arr{URL: "http://sonarr:8989", APIKey: "sonarr-key"},
	HTTPAddr:      ":9000",
	LogLevel:      "debug",
	LogFormat:     "text",
	PollInterval:  10 * time.Second,
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		override map[string]string
		want     func(c *Config)
	}{
		{
			name: "all variables set",
			want: func(c *Config) {},
		},
		{
			name:     "defaults for optional variables",
			override: map[string]string{"HTTP_ADDR": "", "LOG_LEVEL": "", "LOG_FORMAT": "", "POLL_INTERVAL": ""},
			want: func(c *Config) {
				c.HTTPAddr, c.LogLevel, c.LogFormat = ":8080", "info", "json"
				c.PollInterval = 5 * time.Second
			},
		},
		{
			name:     "radarr only",
			override: noSonarr,
			want:     func(c *Config) { c.Sonarr = Arr{} },
		},
		{
			name:     "sonarr only",
			override: noRadarr,
			want:     func(c *Config) { c.Radarr = Arr{} },
		},
		{
			name:     "values are trimmed",
			override: map[string]string{"TELEGRAM_TOKEN": "  test-token\n"},
			want:     func(c *Config) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.override)
			want := validConfig
			tt.want(&want)

			got, err := Load()

			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestLoadRequired(t *testing.T) {
	for _, key := range []string{"TELEGRAM_TOKEN", "MINIAPP_URL", "GROUP_CHAT_ID"} {
		for _, value := range []string{"", "   "} {
			t.Run(key+"="+value, func(t *testing.T) {
				requireLoadError(t, map[string]string{key: value}, key)
			})
		}
	}
}

func setEnv(t *testing.T, override map[string]string) {
	t.Helper()

	env := maps.Clone(validEnv)
	maps.Copy(env, override)

	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestLoadRejectsNonPositivePollInterval(t *testing.T) {
	for _, value := range []string{"0s", "-5s"} {
		t.Run(value, func(t *testing.T) {
			requireLoadError(t, map[string]string{"POLL_INTERVAL": value}, "POLL_INTERVAL")
		})
	}
}

func TestLoadRejectsHalfConfiguredArr(t *testing.T) {
	for _, unset := range []string{"RADARR_URL", "RADARR_API_KEY", "SONARR_URL", "SONARR_API_KEY"} {
		t.Run(unset, func(t *testing.T) {
			requireLoadError(t, map[string]string{unset: ""}, unset)
		})
	}
}

func TestLoadRequiresRadarrOrSonarr(t *testing.T) {
	neither := maps.Clone(noRadarr)
	maps.Copy(neither, noSonarr)

	requireLoadError(t, neither, "RADARR_URL", "SONARR_URL")
}

func requireLoadError(t *testing.T, override map[string]string, want ...string) {
	t.Helper()
	setEnv(t, override)

	got, err := Load()

	for _, w := range want {
		require.ErrorContains(t, err, w)
	}
	assert.Zero(t, got)
}
