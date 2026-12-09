package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigureLogger(t *testing.T) {
	jsonH, textH := &slog.JSONHandler{}, &slog.TextHandler{}

	tests := []struct {
		name        string
		level       string
		format      string
		wantHandler slog.Handler
		wantLevel   slog.Level
	}{
		{"defaults", "", "", jsonH, slog.LevelInfo},
		{"debug level", "debug", "", jsonH, slog.LevelDebug},
		{"level is case-insensitive", "WARN", "", jsonH, slog.LevelWarn},
		{"text format", "", "text", textH, slog.LevelInfo},
		{"format is case-insensitive", "", "TEXT", textH, slog.LevelInfo},
		{"invalid level falls back to info", "verbose", "", jsonH, slog.LevelInfo},
		{"invalid format falls back to json", "", "xml", jsonH, slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(logLevelEnvKey, tt.level)
			t.Setenv(logFormatEnvKey, tt.format)

			l := ConfigureLogger(io.Discard)

			assert.IsType(t, tt.wantHandler, l.Handler())
			assert.Equal(t, tt.wantLevel, minLevel(l))
		})
	}
}

func TestConfigureLoggerWarnings(t *testing.T) {
	tests := []struct {
		name      string
		level     string
		format    string
		wantWarns []string
	}{
		{"valid values", "debug", "json", nil},
		{"invalid level", "verbose", "", []string{`invalid LOG_LEVEL "verbose", using info`}},
		{"invalid format", "", "xml", []string{`invalid LOG_FORMAT "xml", using json`}},
		{"both invalid", "verbose", "xml", []string{
			`invalid LOG_LEVEL "verbose", using info`,
			`invalid LOG_FORMAT "xml", using json`,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(logLevelEnvKey, tt.level)
			t.Setenv(logFormatEnvKey, tt.format)
			var buf bytes.Buffer

			ConfigureLogger(&buf)

			assert.Equal(t, tt.wantWarns, warnMessages(t, &buf))
		})
	}
}

func warnMessages(t *testing.T, r io.Reader) []string {
	t.Helper()

	var msgs []string
	dec := json.NewDecoder(r)
	for dec.More() {
		var rec struct {
			Level string `json:"level"`
			Msg   string `json:"msg"`
		}
		require.NoError(t, dec.Decode(&rec))
		if rec.Level == slog.LevelWarn.String() {
			msgs = append(msgs, rec.Msg)
		}
	}
	return msgs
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

func minLevel(l *slog.Logger) slog.Level {
	for _, lvl := range []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError} {
		if l.Enabled(context.Background(), lvl) {
			return lvl
		}
	}
	return slog.LevelError + 1
}
