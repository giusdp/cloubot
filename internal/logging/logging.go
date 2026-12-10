package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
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

func ConfigureLogger(w io.Writer, rawLevel, rawFormat string) *slog.Logger {
	// Parse both first; warnings are logged once the logger exists.
	var warnings []string

	var level slog.Level
	if err := level.UnmarshalText([]byte(rawLevel)); err != nil {
		level = slog.LevelInfo
		warnings = append(warnings, fmt.Sprintf("invalid log level %q, using info", rawLevel))
	}

	format, err := parseLogFormat(rawFormat)
	if err != nil {
		format = logFormatJSON
		warnings = append(warnings, fmt.Sprintf("invalid log format %q, using json", rawFormat))
	}

	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	switch format {
	case logFormatText:
		handler = slog.NewTextHandler(w, opts)
	default:
		handler = slog.NewJSONHandler(w, opts)
	}

	logger := slog.New(handler)

	for _, w := range warnings {
		logger.Warn(w)
	}
	logger.Info("logger initialized", "format", string(format), "level", level.String())

	return logger
}

func LoggingMiddleware(logger *slog.Logger) bot.Middleware {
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

func RecoverMiddleware(logger *slog.Logger) bot.Middleware {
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

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func HTTPMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rec, r)

			level := slog.LevelInfo
			if r.URL.Path == "/healthz" {
				level = slog.LevelDebug
			}
			logger.Log(r.Context(), level, "request handled",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		})
	}
}
