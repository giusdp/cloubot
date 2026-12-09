package config

import (
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	TelegramToken string `env:"TELEGRAM_TOKEN,required,notEmpty"`
	MiniAppURL    string `env:"MINIAPP_URL,required,notEmpty"`
	RadarrURL     string `env:"RADARR_URL,required,notEmpty"`
	RadarrAPIKey  string `env:"RADARR_API_KEY,required,notEmpty"`
	HTTPAddr      string `env:"HTTP_ADDR" envDefault:":8080"`
	LogLevel      string `env:"LOG_LEVEL" envDefault:"info"`
	LogFormat     string `env:"LOG_FORMAT" envDefault:"json"`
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
	return cfg, nil
}
