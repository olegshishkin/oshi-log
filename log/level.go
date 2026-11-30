package log

import (
	"fmt"
	"log/slog"
	"strings"
)

// LevelTrace — пользовательский уровень трассировки, ниже DEBUG.
const LevelTrace = slog.Level(-8)

// ParseLevel преобразует строковое имя уровня логирования в соответствующее значение slog.Level.
// Поддерживаются: "error", "warn", "info", "debug", "trace" (регистронезависимо).
func ParseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "error":
		return slog.LevelError, nil
	case "warn":
		return slog.LevelWarn, nil
	case "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "trace":
		return LevelTrace, nil
	}
	return 0, fmt.Errorf("invalid log level %q: must be one of error, warn, info, debug, trace", s)
}
