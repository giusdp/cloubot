package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	TelegramToken string
	MiniAppURL    string
	HTTPAddr      string
	LogLevel      string
	LogFormat     string
}

var (
	ErrMissingToken      = errors.New("TELEGRAM_TOKEN not set")
	ErrMissingMiniAppURL = errors.New("MINIAPP_URL not set")
)

func Load() (Config, error) {
	cfg := Config{
		TelegramToken: strings.TrimSpace(os.Getenv("TELEGRAM_TOKEN")),
		MiniAppURL:    strings.TrimSpace(os.Getenv("MINIAPP_URL")),
		HTTPAddr:      getEnv("HTTP_ADDR", ":8080"),
		LogLevel:      getEnv("LOG_LEVEL", "info"),
		LogFormat:     getEnv("LOG_FORMAT", "json"),
	}
	if cfg.TelegramToken == "" {
		return Config{}, ErrMissingToken
	}
	if cfg.MiniAppURL == "" {
		return Config{}, ErrMissingMiniAppURL
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
