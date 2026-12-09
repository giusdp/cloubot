package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	TelegramToken string
	MiniAppURL    string
	RadarrURL     string
	RadarrAPIKey  string
	HTTPAddr      string
	LogLevel      string
	LogFormat     string
}

var (
	ErrMissingToken        = errors.New("TELEGRAM_TOKEN not set")
	ErrMissingMiniAppURL   = errors.New("MINIAPP_URL not set")
	ErrMissingRadarrURL    = errors.New("RADARR_URL not set")
	ErrMissingRadarrAPIKey = errors.New("RADARR_API_KEY not set")
)

func Load() (Config, error) {
	cfg := Config{
		TelegramToken: requiredEnv("TELEGRAM_TOKEN"),
		MiniAppURL:    requiredEnv("MINIAPP_URL"),
		RadarrURL:     requiredEnv("RADARR_URL"),
		RadarrAPIKey:  requiredEnv("RADARR_API_KEY"),
		HTTPAddr:      getEnv("HTTP_ADDR", ":8080"),
		LogLevel:      getEnv("LOG_LEVEL", "info"),
		LogFormat:     getEnv("LOG_FORMAT", "json"),
	}

	required := []struct {
		value string
		err   error
	}{
		{cfg.TelegramToken, ErrMissingToken},
		{cfg.MiniAppURL, ErrMissingMiniAppURL},
		{cfg.RadarrURL, ErrMissingRadarrURL},
		{cfg.RadarrAPIKey, ErrMissingRadarrAPIKey},
	}
	for _, r := range required {
		if r.value == "" {
			return Config{}, r.err
		}
	}

	return cfg, nil
}

func requiredEnv(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
