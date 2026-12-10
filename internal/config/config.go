package config

import (
	"errors"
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
	Radarr        Arr           `envPrefix:"RADARR_"`
	Sonarr        Arr           `envPrefix:"SONARR_"`
	HTTPAddr      string        `env:"HTTP_ADDR" envDefault:":8080"`
	LogLevel      string        `env:"LOG_LEVEL" envDefault:"info"`
	LogFormat     string        `env:"LOG_FORMAT" envDefault:"json"`
	PollInterval  time.Duration `env:"POLL_INTERVAL" envDefault:"5s"`
}

type Arr struct {
	URL    string `env:"URL"`
	APIKey string `env:"API_KEY"`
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
	if (cfg.Radarr.URL == "") != (cfg.Radarr.APIKey == "") {
		return Config{}, errors.New("RADARR_URL and RADARR_API_KEY must be set together")
	}
	if (cfg.Sonarr.URL == "") != (cfg.Sonarr.APIKey == "") {
		return Config{}, errors.New("SONARR_URL and SONARR_API_KEY must be set together")
	}
	if cfg.Radarr.URL == "" && cfg.Sonarr.URL == "" {
		return Config{}, errors.New("set RADARR_URL or SONARR_URL (with its API key)")
	}
	if cfg.PollInterval <= 0 {
		return Config{}, fmt.Errorf("POLL_INTERVAL must be positive, got %s", cfg.PollInterval)
	}
	return cfg, nil
}
