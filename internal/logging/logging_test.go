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
		{"info json", "info", "json", jsonH, slog.LevelInfo},
		{"debug level", "debug", "json", jsonH, slog.LevelDebug},
		{"level is case-insensitive", "WARN", "json", jsonH, slog.LevelWarn},
		{"text format", "info", "text", textH, slog.LevelInfo},
		{"format is case-insensitive", "info", "TEXT", textH, slog.LevelInfo},
		{"invalid level falls back to info", "verbose", "json", jsonH, slog.LevelInfo},
		{"invalid format falls back to json", "info", "xml", jsonH, slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := ConfigureLogger(io.Discard, tt.level, tt.format)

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
		{"invalid level", "verbose", "json", []string{`invalid log level "verbose", using info`}},
		{"invalid format", "info", "xml", []string{`invalid log format "xml", using json`}},
		{"both invalid", "verbose", "xml", []string{
			`invalid log level "verbose", using info`,
			`invalid log format "xml", using json`,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			ConfigureLogger(&buf, tt.level, tt.format)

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
