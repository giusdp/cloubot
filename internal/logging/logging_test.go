package logging

import (
	"context"
	"log/slog"
	"testing"
)

func TestConfigure(t *testing.T) {
	tests := []struct {
		name       string
		level      string
		format     string
		wantFormat logFormat
		wantLevel  slog.Level
	}{
		{"defaults", "", "", logFormatJSON, slog.LevelInfo},
		{"debug level", "debug", "", logFormatJSON, slog.LevelDebug},
		{"warn level", "WARN", "", logFormatJSON, slog.LevelWarn},
		{"text format", "", "text", logFormatText, slog.LevelInfo},
		{"format is case-insensitive", "", "TEXT", logFormatText, slog.LevelInfo},
		{"invalid level falls back to info", "verbose", "", logFormatJSON, slog.LevelInfo},
		{"invalid format falls back to json", "", "xml", logFormatJSON, slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(logLevelEnvKey, tt.level)
			t.Setenv(logFormatEnvKey, tt.format)

			l := ConfigureLogger()

			if got := handlerFormat(t, l); got != tt.wantFormat {
				t.Errorf("format = %q, want %q", got, tt.wantFormat)
			}
			if got := minLevel(l); got != tt.wantLevel {
				t.Errorf("level = %v, want %v", got, tt.wantLevel)
			}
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
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseLogFormat(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("parseLogFormat(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func handlerFormat(t *testing.T, l *slog.Logger) logFormat {
	t.Helper()
	switch h := l.Handler().(type) {
	case *slog.JSONHandler:
		return logFormatJSON
	case *slog.TextHandler:
		return logFormatText
	default:
		t.Fatalf("unexpected handler type %T", h)
		return ""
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
