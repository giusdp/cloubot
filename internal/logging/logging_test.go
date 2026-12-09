package logging

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigureLogger(t *testing.T) {
	json, text := &slog.JSONHandler{}, &slog.TextHandler{}

	tests := []struct {
		name        string
		level       string
		format      string
		wantHandler slog.Handler
		wantLevel   slog.Level
	}{
		{"defaults", "", "", json, slog.LevelInfo},
		{"debug level", "debug", "", json, slog.LevelDebug},
		{"level is case-insensitive", "WARN", "", json, slog.LevelWarn},
		{"text format", "", "text", text, slog.LevelInfo},
		{"format is case-insensitive", "", "TEXT", text, slog.LevelInfo},
		{"invalid level falls back to info", "verbose", "", json, slog.LevelInfo},
		{"invalid format falls back to json", "", "xml", json, slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(logLevelEnvKey, tt.level)
			t.Setenv(logFormatEnvKey, tt.format)

			l := ConfigureLogger()

			assert.IsType(t, tt.wantHandler, l.Handler())
			assert.Equal(t, tt.wantLevel, minLevel(l))
		})
	}
}

func TestParseLogFormat(t *testing.T) {
	tests := []struct {
		in      string
		want    logFormat
		wantErr bool
	}{
		{"json", logFormatJSON, false},
		{"text", logFormatText, false},
		{"Json", logFormatJSON, false},
		{"xml", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := parseLogFormat(tt.in)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

// minLevel returns the lowest standard level the logger has enabled.
func minLevel(l *slog.Logger) slog.Level {
	for _, lvl := range []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError} {
		if l.Enabled(context.Background(), lvl) {
			return lvl
		}
	}
	return slog.LevelError + 1
}
