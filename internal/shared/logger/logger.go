package logger

import (
	"context"
	"log/slog"
	"os"
)

var (
	Log         *slog.Logger
	serviceName string
	hostname    string
)

func Init() *slog.Logger {
	opts := slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	handler := NewPrettyHandler(os.Stdout, opts)

	Log = slog.New(handler)
	slog.SetDefault(Log)

	return Log
}

func InitWithService(service string) *slog.Logger {
	serviceName = service
	hostname, _ = os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	handler := NewJSONHandler(os.Stdout, slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	Log = slog.New(handler)
	slog.SetDefault(Log)

	return Log
}

func Info(msg string, args ...any) {
	Log.Info(msg, args...)
}

func Error(msg string, args ...any) {
	Log.Error(msg, args...)
}

func Debug(msg string, args ...any) {
	Log.Debug(msg, args...)
}

func Warn(msg string, args ...any) {
	Log.Warn(msg, args...)
}

func WithContext(ctx context.Context) *slog.Logger {
	return slog.Default().With(slog.Any("ctx", ctx))
}
