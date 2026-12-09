package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	TelegramToken string        `env:"TELEGRAM_TOKEN,notEmpty"`
	MiniAppURL    string        `env:"MINIAPP_URL,notEmpty"`
	GroupChatID   int64         `env:"GROUP_CHAT_ID,notEmpty"`
	RadarrURL     string        `env:"RADARR_URL,notEmpty"`
	RadarrAPIKey  string        `env:"RADARR_API_KEY,notEmpty"`
	SonarrURL     string        `env:"SONARR_URL,notEmpty"`
	SonarrAPIKey  string        `env:"SONARR_API_KEY,notEmpty"`
	HTTPAddr      string        `env:"HTTP_ADDR" envDefault:":8080"`
	LogLevel      string        `env:"LOG_LEVEL" envDefault:"info"`
	LogFormat     string        `env:"LOG_FORMAT" envDefault:"json"`
	PollInterval  time.Duration `env:"POLL_INTERVAL" envDefault:"5s"`
}

func Load() (Config, error) {
	environ := env.ToMap(os.Environ())
	for k, v := range environ {
		environ[k] = strings.TrimSpace(v)
	}

	cfg, err := env.ParseAsWithOptions[Config](env.Options{Environment: environ})
	if err != nil {
		return Config{}, err
	}
	if cfg.PollInterval <= 0 {
		return Config{}, fmt.Errorf("POLL_INTERVAL must be positive, got %s", cfg.PollInterval)
	}
	return cfg, nil
}
