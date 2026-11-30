package log

import (
	"log/slog"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    slog.Level
		wantErr bool
	}{
		// Валидные уровни (lowercase).
		{name: "error_lowercase", input: "error", want: slog.LevelError},
		{name: "warn_lowercase", input: "warn", want: slog.LevelWarn},
		{name: "info_lowercase", input: "info", want: slog.LevelInfo},
		{name: "debug_lowercase", input: "debug", want: slog.LevelDebug},
		{name: "trace_lowercase", input: "trace", want: LevelTrace},

		// Валидные уровни (UPPERCASE).
		{name: "error_uppercase", input: "ERROR", want: slog.LevelError},
		{name: "warn_uppercase", input: "WARN", want: slog.LevelWarn},
		{name: "info_uppercase", input: "INFO", want: slog.LevelInfo},
		{name: "debug_uppercase", input: "DEBUG", want: slog.LevelDebug},
		{name: "trace_uppercase", input: "TRACE", want: LevelTrace},

		// Валидные уровни (смешанный регистр).
		{name: "info_mixed_case", input: "Info", want: slog.LevelInfo},
		{name: "debug_mixed_case", input: "DeBuG", want: slog.LevelDebug},
		{name: "error_mixed_case", input: "Error", want: slog.LevelError},
		{name: "warn_mixed_case", input: "Warn", want: slog.LevelWarn},
		{name: "trace_mixed_case", input: "Trace", want: LevelTrace},

		// Валидные уровни с пробелами (TrimSpace).
		{name: "info_leading_space", input: "  info", want: slog.LevelInfo},
		{name: "info_trailing_space", input: "info  ", want: slog.LevelInfo},
		{name: "info_both_spaces", input: " info ", want: slog.LevelInfo},

		// Невалидные значения.
		{name: "invalid_string", input: "invalid", wantErr: true},
		{name: "verbose_string", input: "verbose", wantErr: true},
		{name: "empty_string", input: "", wantErr: true},
		{name: "numeric_string", input: "123", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLevel(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseLevel(%q) = %v, nil; want non-nil error", tt.input, got)
					return
				}
				if !strings.Contains(err.Error(), tt.input) {
					t.Errorf("ParseLevel(%q) error = %q; want error containing %q", tt.input, err.Error(), tt.input)
				}
				return
			}

			if err != nil {
				t.Errorf("ParseLevel(%q) returned unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.want {
				t.Errorf("ParseLevel(%q) = %v; want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestInit(t *testing.T) {
	tests := []struct {
		name  string
		level slog.Level
	}{
		{name: "level_info", level: slog.LevelInfo},
		{name: "level_debug", level: slog.LevelDebug},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify Init does not panic.
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Init(%v) panicked: %v", tt.level, r)
				}
			}()

			Init(tt.level)

			// Verify slog.Default() is not nil after Init.
			if slog.Default() == nil {
				t.Errorf("slog.Default() is nil after Init(%v)", tt.level)
			}
		})
	}
}

func TestLogFunctions(t *testing.T) {
	// Инициализируем логгер перед тестами.
	Init(slog.LevelDebug)

	t.Run("functions_do_not_panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("log function panicked: %v", r)
			}
		}()

		Error("msg")
		Warn("msg")
		Info("msg")
		Debug("msg")
		Trace("msg")
	})

	t.Run("functions_with_args_do_not_panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("log function with args panicked: %v", r)
			}
		}()

		Error("msg", "key", "value")
		Warn("msg", "key", "value")
		Info("msg", "key", "value")
		Debug("msg", "key", "value")
		Trace("msg", "key", "value")
	})
}

func TestLevelTrace(t *testing.T) {
	const expected = slog.Level(-8)
	if LevelTrace != expected {
		t.Errorf("LevelTrace = %v; want %v", LevelTrace, expected)
	}
}

func TestIsEnabled(t *testing.T) {
	tests := []struct {
		name       string
		level      slog.Level
		traceWant  bool
		debugWant  bool
	}{
		{name: "trace_level", level: LevelTrace, traceWant: true, debugWant: true},
		{name: "debug_level", level: slog.LevelDebug, traceWant: false, debugWant: true},
		{name: "info_level", level: slog.LevelInfo, traceWant: false, debugWant: false},
		{name: "warn_level", level: slog.LevelWarn, traceWant: false, debugWant: false},
		{name: "error_level", level: slog.LevelError, traceWant: false, debugWant: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Init(tt.level)

			if got := IsTraceEnabled(); got != tt.traceWant {
				t.Errorf("IsTraceEnabled() at level %v = %v; want %v", tt.level, got, tt.traceWant)
			}
			if got := IsDebugEnabled(); got != tt.debugWant {
				t.Errorf("IsDebugEnabled() at level %v = %v; want %v", tt.level, got, tt.debugWant)
			}
		})
	}
}
