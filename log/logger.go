package log

import (
	"context"
	"log/slog"
	"os"
)

// Init настраивает глобальный логгер с кастомным handler на stderr.
func Init(level slog.Level) {
	handler := newCustomHandler(os.Stderr, level)
	logger := slog.New(handler)
	slog.SetDefault(logger)
}

// Error логирует сообщение на уровне ERROR.
func Error(msg string, args ...any) {
	slog.Default().Error(msg, args...)
}

// Warn логирует сообщение на уровне WARN.
func Warn(msg string, args ...any) {
	slog.Default().Warn(msg, args...)
}

// Info логирует сообщение на уровне INFO.
func Info(msg string, args ...any) {
	slog.Default().Info(msg, args...)
}

// Debug логирует сообщение на уровне DEBUG.
func Debug(msg string, args ...any) {
	slog.Default().Debug(msg, args...)
}

// Trace логирует сообщение на пользовательском уровне TRACE.
func Trace(msg string, args ...any) {
	slog.Default().Log(context.Background(), LevelTrace, msg, args...)
}

// IsTraceEnabled возвращает true, если текущий уровень логирования <= TRACE.
func IsTraceEnabled() bool {
	return slog.Default().Enabled(context.Background(), LevelTrace)
}

// IsDebugEnabled возвращает true, если текущий уровень логирования <= DEBUG.
func IsDebugEnabled() bool {
	return slog.Default().Enabled(context.Background(), slog.LevelDebug)
}
