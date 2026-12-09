package config

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var validEnv = map[string]string{
	"TELEGRAM_TOKEN": "test-token",
	"MINIAPP_URL":    "https://t.me/test_bot/app",
	"RADARR_URL":     "http://radarr:7878",
	"RADARR_API_KEY": "radarr-key",
	"HTTP_ADDR":      ":9000",
	"LOG_LEVEL":      "debug",
	"LOG_FORMAT":     "text",
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		override map[string]string
		want     Config
	}{
		{
			name: "all variables set",
			want: Config{
				TelegramToken: "test-token",
				MiniAppURL:    "https://t.me/test_bot/app",
				RadarrURL:     "http://radarr:7878",
				RadarrAPIKey:  "radarr-key",
				HTTPAddr:      ":9000",
				LogLevel:      "debug",
				LogFormat:     "text",
			},
		},
		{
			name:     "empty optional variables use defaults",
			override: map[string]string{"HTTP_ADDR": "", "LOG_LEVEL": "", "LOG_FORMAT": ""},
			want: Config{
				TelegramToken: "test-token",
				MiniAppURL:    "https://t.me/test_bot/app",
				RadarrURL:     "http://radarr:7878",
				RadarrAPIKey:  "radarr-key",
				HTTPAddr:      ":8080",
				LogLevel:      "info",
				LogFormat:     "json",
			},
		},
		{
			name:     "one default does not affect the others",
			override: map[string]string{"HTTP_ADDR": ""},
			want: Config{
				TelegramToken: "test-token",
				MiniAppURL:    "https://t.me/test_bot/app",
				RadarrURL:     "http://radarr:7878",
				RadarrAPIKey:  "radarr-key",
				HTTPAddr:      ":8080",
				LogLevel:      "debug",
				LogFormat:     "text",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.override)

			got, err := Load()

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name     string
		override map[string]string
		wantErr  error
	}{
		{
			name:     "empty token",
			override: map[string]string{"TELEGRAM_TOKEN": ""},
			wantErr:  ErrMissingToken,
		},
		{
			name:     "whitespace-only token",
			override: map[string]string{"TELEGRAM_TOKEN": "   "},
			wantErr:  ErrMissingToken,
		},
		{
			name:     "empty miniapp url",
			override: map[string]string{"MINIAPP_URL": ""},
			wantErr:  ErrMissingMiniAppURL,
		},
		{
			name:     "whitespace-only miniapp url",
			override: map[string]string{"MINIAPP_URL": "   "},
			wantErr:  ErrMissingMiniAppURL,
		},
		{
			name:     "empty radarr url",
			override: map[string]string{"RADARR_URL": ""},
			wantErr:  ErrMissingRadarrURL,
		},
		{
			name:     "whitespace-only radarr url",
			override: map[string]string{"RADARR_URL": "   "},
			wantErr:  ErrMissingRadarrURL,
		},
		{
			name:     "empty radarr api key",
			override: map[string]string{"RADARR_API_KEY": ""},
			wantErr:  ErrMissingRadarrAPIKey,
		},
		{
			name:     "whitespace-only radarr api key",
			override: map[string]string{"RADARR_API_KEY": "   "},
			wantErr:  ErrMissingRadarrAPIKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.override)

			got, err := Load()

			require.ErrorIs(t, err, tt.wantErr)
			assert.Zero(t, got)
		})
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
