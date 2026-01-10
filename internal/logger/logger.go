package logger

import (
	"context"
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
}

func New() *Logger {
	return &Logger{
		Logger: slog.New(
			slog.NewJSONHandler(
				os.Stdout,
				&slog.HandlerOptions{},
			)),
	}
}

func (l *Logger) Error(ctx context.Context, msg string, err error, args ...slog.Attr) {
	args = append(args, slog.Any("error", err))
	l.LogAttrs(ctx, slog.LevelError, msg, args...)
}

func (l *Logger) Info(ctx context.Context, msg string, args ...slog.Attr) {
	l.LogAttrs(ctx, slog.LevelInfo, msg, args...)
}

func (l *Logger) Debug(ctx context.Context, msg string, args ...slog.Attr) {
	l.LogAttrs(ctx, slog.LevelDebug, msg, args...)
}

func (l *Logger) With(args ...any) *Logger {
	return &Logger{
		l.Logger.With(args...),
	}
}
