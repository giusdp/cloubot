package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	logLevelEnvKey   = "LOG_LEVEL"
	logLevelDefault  = "info"
	logFormatEnvKey  = "LOG_FORMAT"
	logFormatDefault = "json"
)

type logFormat string

const (
	logFormatJSON logFormat = "json"
	logFormatText logFormat = "text"
)

func parseLogFormat(s string) (logFormat, error) {
	switch f := logFormat(strings.ToLower(s)); f {
	case logFormatJSON, logFormatText:
		return f, nil
	default:
		return "", fmt.Errorf("unknown log format %q", s)
	}
}

func configureLogger() *slog.Logger {
	rawLevel := getEnv(logLevelEnvKey, logLevelDefault)
	rawFormat := getEnv(logFormatEnvKey, logFormatDefault)

	// Parse both first; warnings are logged once the logger exists.
	var warnings []string

	var level slog.Level
	if err := level.UnmarshalText([]byte(rawLevel)); err != nil {
		level = slog.LevelInfo
		warnings = append(warnings, fmt.Sprintf("invalid %s %q, using info", logLevelEnvKey, rawLevel))
	}

	format, err := parseLogFormat(rawFormat)
	if err != nil {
		format = logFormatJSON
		warnings = append(warnings, fmt.Sprintf("invalid %s %q, using json", logFormatEnvKey, rawFormat))
	}

	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	switch format {
	case logFormatText:
		handler = slog.NewTextHandler(os.Stdout, opts)
	default:
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)

	for _, w := range warnings {
		logger.Warn(w)
	}
	logger.Info("logger initialized", "format", string(format), "level", level.String())

	return logger
}

// loggingMiddleware logs one line per update, after its handler has run.
func loggingMiddleware(logger *slog.Logger) bot.Middleware {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {
			start := time.Now()

			next(ctx, b, update)

			attrs := []any{
				"update_id", update.ID,
				"duration_ms", time.Since(start).Milliseconds(),
			}
			if update.Message != nil {
				attrs = append(attrs, "chat_id", update.Message.Chat.ID)
			}
			logger.Info("update handled", attrs...)
		}
	}
}

// recoverMiddleware stops a panicking handler from crashing the bot.
// Register it first so it is the outermost middleware.
func recoverMiddleware(logger *slog.Logger) bot.Middleware {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("handler panicked",
						"update_id", update.ID,
						"panic", r,
						"stack", string(debug.Stack()),
					)
				}
			}()

			next(ctx, b, update)
		}
	}
}

// getEnv returns the env var, or fallback if it is unset or empty.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
