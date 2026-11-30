package log

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestCustomHandlerFormat(t *testing.T) {
	var buf bytes.Buffer
	handler := newCustomHandler(&buf, slog.LevelDebug)
	logger := slog.New(handler)

	logger.Info("hello", "key", "value")

	got := buf.String()
	if !strings.Contains(got, "INFO hello. key: value\n") {
		t.Errorf("got %q; want to contain 'INFO hello. key: value\\n'", got)
	}

	parts := strings.SplitN(got, " ", 2)
	if len(parts) < 2 {
		t.Fatalf("unexpected format: %q", got)
	}
	if _, err := time.Parse(timeFormat, parts[0]); err != nil {
		t.Errorf("time format error: %v; time = %q", err, parts[0])
	}
}

func TestCustomHandlerLevelFiltering(t *testing.T) {
	t.Run("info_filters_debug_and_trace", func(t *testing.T) {
		var buf bytes.Buffer
		handler := newCustomHandler(&buf, slog.LevelInfo)

		if handler.Enabled(context.Background(), slog.LevelDebug) {
			t.Error("INFO handler should not enable DEBUG")
		}
		if handler.Enabled(context.Background(), LevelTrace) {
			t.Error("INFO handler should not enable TRACE")
		}
		if !handler.Enabled(context.Background(), slog.LevelInfo) {
			t.Error("INFO handler should enable INFO")
		}
		if !handler.Enabled(context.Background(), slog.LevelWarn) {
			t.Error("INFO handler should enable WARN")
		}
		if !handler.Enabled(context.Background(), slog.LevelError) {
			t.Error("INFO handler should enable ERROR")
		}
	})

	t.Run("trace_passes_all", func(t *testing.T) {
		var buf bytes.Buffer
		handler := newCustomHandler(&buf, LevelTrace)

		if !handler.Enabled(context.Background(), LevelTrace) {
			t.Error("TRACE handler should enable TRACE")
		}
		if !handler.Enabled(context.Background(), slog.LevelDebug) {
			t.Error("TRACE handler should enable DEBUG")
		}
		if !handler.Enabled(context.Background(), slog.LevelInfo) {
			t.Error("TRACE handler should enable INFO")
		}
	})
}

func TestCustomHandlerMultipleAttrs(t *testing.T) {
	var buf bytes.Buffer
	handler := newCustomHandler(&buf, slog.LevelInfo)
	logger := slog.New(handler)

	logger.Info("request", "method", "GET", "path", "/api", "status", 200)

	got := buf.String()
	want := "INFO request. method: GET, path: /api, status: 200\n"
	if !strings.Contains(got, want) {
		t.Errorf("got %q; want to contain %q", got, want)
	}
}

func TestCustomHandlerNoAttrs(t *testing.T) {
	var buf bytes.Buffer
	handler := newCustomHandler(&buf, slog.LevelInfo)
	logger := slog.New(handler)

	logger.Info("hello")

	got := buf.String()
	trimmed := strings.TrimSuffix(got, "\n")
	if !strings.HasSuffix(trimmed, "hello") {
		t.Errorf("got %q; want to end with 'hello' before newline", got)
	}
	if strings.Contains(got, ". ") {
		t.Errorf("got %q; should not contain '. ' when no attrs", got)
	}
}

func TestFormatLevel(t *testing.T) {
	tests := []struct {
		level slog.Level
		want  string
	}{
		{slog.LevelError, "ERROR"},
		{slog.LevelWarn, "WARN"},
		{slog.LevelInfo, "INFO"},
		{slog.LevelDebug, "DEBUG"},
		{LevelTrace, "TRACE"},
		{slog.Level(42), "LEVEL(42)"},
		{slog.Level(-100), "LEVEL(-100)"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := formatLevel(tt.level)
			if got != tt.want {
				t.Errorf("formatLevel(%v) = %q; want %q", tt.level, got, tt.want)
			}
		})
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		name  string
		value slog.Value
		want  string
	}{
		{"string", slog.StringValue("hello"), "hello"},
		{"int64", slog.Int64Value(42), "42"},
		{"uint64", slog.Uint64Value(100), "100"},
		{"float64", slog.Float64Value(3.14), "3.14"},
		{"bool_true", slog.BoolValue(true), "true"},
		{"bool_false", slog.BoolValue(false), "false"},
		{"time_utc", slog.TimeValue(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)), "2026-01-01T00:00:00Z"},
		{"duration", slog.DurationValue(5 * time.Second), "5s"},
		{"any", slog.AnyValue(struct{ X int }{X: 1}), "{1}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatValue(tt.value)
			if got != tt.want {
				t.Errorf("formatValue(%v) = %q; want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestCustomHandlerWithAttrs(t *testing.T) {
	var buf bytes.Buffer
	handler := newCustomHandler(&buf, slog.LevelInfo)
	handler2 := handler.WithAttrs([]slog.Attr{
		slog.String("model", "hy4-flash-free"),
		slog.Int("tools", 12),
	})
	logger := slog.New(handler2)

	logger.Info("Agent initialized", "skills", 1)

	got := buf.String()
	want := "INFO Agent initialized. model: hy4-flash-free, tools: 12, skills: 1\n"
	if !strings.Contains(got, want) {
		t.Errorf("got %q; want to contain %q", got, want)
	}
}

func TestCustomHandlerWithAttrsEmpty(t *testing.T) {
	handler := newCustomHandler(&bytes.Buffer{}, slog.LevelInfo)
	got := handler.WithAttrs(nil)
	if got != handler {
		t.Error("WithAttrs(nil) should return the same handler")
	}
}

func TestWithGroupBasic(t *testing.T) {
	handler := newCustomHandler(&bytes.Buffer{}, slog.LevelInfo)
	got := handler.WithGroup("request")
	if got == handler {
		t.Error("WithGroup should return a new handler, not the same")
	}
}

func TestWithGroupEmptyName(t *testing.T) {
	handler := newCustomHandler(&bytes.Buffer{}, slog.LevelInfo)
	got := handler.WithGroup("")
	if got != handler {
		t.Error("WithGroup(\"\") should return the same handler")
	}
}

func TestWithGroupAttrs(t *testing.T) {
	var buf bytes.Buffer
	handler := newCustomHandler(&buf, slog.LevelInfo)
	logger := slog.New(handler)

	reqLogger := logger.WithGroup("request").With("id", "abc-123")
	reqLogger.Info("handling", "method", "GET")

	got := buf.String()
	want := "INFO handling. request.id: abc-123, request.method: GET\n"
	if !strings.Contains(got, want) {
		t.Errorf("got %q; want to contain %q", got, want)
	}
}

func TestWithGroupNested(t *testing.T) {
	var buf bytes.Buffer
	handler := newCustomHandler(&buf, slog.LevelInfo)
	logger := slog.New(handler)

	nested := logger.WithGroup("request").WithGroup("ctx").With("span", "s1")
	nested.Info("nested msg", "key", "val")

	got := buf.String()
	want := "INFO nested msg. request.ctx.span: s1, request.ctx.key: val\n"
	if !strings.Contains(got, want) {
		t.Errorf("got %q; want to contain %q", got, want)
	}
}

func TestConcurrentHandle(t *testing.T) {
	var buf bytes.Buffer
	handler := newCustomHandler(&buf, slog.LevelDebug)
	logger := slog.New(handler)

	const goroutines = 10
	const iterations = 100

	t.Parallel()

	done := make(chan struct{}, goroutines)
	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer func() { done <- struct{}{} }()
			for j := 0; j < iterations; j++ {
				logger.Info("concurrent message", "goroutine", id, "iter", j)
			}
		}(i)
	}

	for i := 0; i < goroutines; i++ {
		<-done
	}
}
