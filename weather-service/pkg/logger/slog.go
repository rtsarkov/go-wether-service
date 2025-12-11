package logger

import (
	"log/slog"
	"os"
	"strings"
)

type SlogLogger struct {
	logger *slog.Logger
}

func InitSlogLogger(c Config) {
	level := parseLevel(c.Level)

	var handler slog.Handler

	if c.PrettyConsole {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: level,
		})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: level,
		})
	}

	Log = &SlogLogger{
		logger: slog.New(handler),
	}
}

func (l *SlogLogger) Debug(msg string, attrs ...any) {
	l.logger.Debug(msg, attrs...)
}

func (l *SlogLogger) Info(msg string, attrs ...any) {
	l.logger.Info(msg, attrs...)
}

func (l *SlogLogger) Warn(msg string, attrs ...any) {
	l.logger.Warn(msg, attrs...)
}

func (l *SlogLogger) Error(msg string, attrs ...any) {
	l.logger.Error(msg, attrs...)
}

func parseLevel(levelStr string) slog.Level {
	switch strings.ToLower(levelStr) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelError
	}
}
