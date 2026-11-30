package log

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"sync"
	"time"
)

// timeFormat — формат времени ISO-8601 с миллисекундами и часовым поясом.
const timeFormat = "2006-01-02T15:04:05.000Z07:00"

// bufPool — пул переиспользуемых буферов для Handle().
var bufPool = sync.Pool{
	New: func() any {
		buf := new(bytes.Buffer)
		buf.Grow(256)
		return buf
	},
}

// customHandler — кастомный slog.Handler для лаконичного вывода логов.
type customHandler struct {
	level       slog.Leveler // Минимальный уровень логирования
	mu          *sync.Mutex  // Синхронизация записи в io.Writer
	w           io.Writer    // Поток вывода
	attrs       []byte       // Уже отформатированные атрибуты
	groupPrefix string       // кэшированный: "group.subgroup." или ""
}

// newCustomHandler создаёт handler с указанным потоком вывода и минимальным уровнем.
func newCustomHandler(w io.Writer, level slog.Leveler) *customHandler {
	return &customHandler{
		level: level,
		mu:    &sync.Mutex{},
		w:     w,
	}
}

// Enabled проверяет, нужно ли логировать сообщение указанного уровня.
func (h *customHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

// Handle форматирует и записывает одну запись лога.
func (h *customHandler) Handle(_ context.Context, r slog.Record) error {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufPool.Put(buf)

	buf.WriteString(r.Time.Format(timeFormat))
	buf.WriteByte(' ')
	buf.WriteString(formatLevel(r.Level))
	buf.WriteByte(' ')
	buf.WriteString(r.Message)

	markerLen := buf.Len()
	if len(h.attrs) > 0 || r.NumAttrs() > 0 {
		buf.WriteString(". ")
	}
	if len(h.attrs) > 0 {
		buf.Write(h.attrs)
	}
	if r.NumAttrs() > 0 {
		prefix := h.groupPrefix
		needsSep := len(h.attrs) > 0
		r.Attrs(func(a slog.Attr) bool {
			writeAttr(&needsSep, buf, prefix, a)
			return true
		})
	}
	// Убираем ". " если attrs оказались пустыми (например, только пустые группы).
	if buf.Len() == markerLen+2 {
		buf.Truncate(markerLen)
	}

	buf.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := h.w.Write(buf.Bytes())
	return err
}

// WithAttrs возвращает новый handler с добавленными атрибутами.
func (h *customHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}

	var buf bytes.Buffer
	buf.Write(h.attrs)
	prefix := h.groupPrefix
	needsSep := len(h.attrs) > 0
	for _, a := range attrs {
		writeAttr(&needsSep, &buf, prefix, a)
	}

	return &customHandler{
		level:       h.level,
		mu:          h.mu,
		w:           h.w,
		attrs:       bytes.Clone(buf.Bytes()),
		groupPrefix: h.groupPrefix,
	}
}

// WithGroup возвращает новый handler с добавленной группой в стек.
func (h *customHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &customHandler{
		level:       h.level,
		mu:          h.mu,
		w:           h.w,
		attrs:       h.attrs,
		groupPrefix: h.groupPrefix + name + ".",
	}
}

// formatLevel возвращает строковое представление уровня лога.
func formatLevel(l slog.Level) string {
	switch l {
	case slog.LevelError:
		return "ERROR"
	case slog.LevelWarn:
		return "WARN"
	case slog.LevelInfo:
		return "INFO"
	case slog.LevelDebug:
		return "DEBUG"
	case LevelTrace:
		return "TRACE"
	default:
		return fmt.Sprintf("LEVEL(%d)", l)
	}
}

// formatValue возвращает строковое представление значения атрибута.
func formatValue(v slog.Value) string {
	switch v.Kind() {
	case slog.KindString:
		return v.String()
	case slog.KindInt64:
		return strconv.FormatInt(v.Int64(), 10)
	case slog.KindUint64:
		return strconv.FormatUint(v.Uint64(), 10)
	case slog.KindFloat64:
		return strconv.FormatFloat(v.Float64(), 'f', -1, 64)
	case slog.KindBool:
		return strconv.FormatBool(v.Bool())
	case slog.KindTime:
		return v.Time().Format(time.RFC3339)
	case slog.KindDuration:
		return v.Duration().String()
	default:
		return fmt.Sprint(v.Any())
	}
}

// writeAttr записывает один атрибут в буфер с учётом префикса групп.
// Если значение атрибута — группа, рекурсивно разворачивает её.
// needsSep отслеживает, нужен ли разделитель ", " перед следующим атрибутом.
func writeAttr(needsSep *bool, buf *bytes.Buffer, prefix string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Value.Kind() == slog.KindGroup {
		childPrefix := prefix
		if a.Key != "" {
			childPrefix = prefix + a.Key + "."
		}
		for _, ga := range a.Value.Group() {
			writeAttr(needsSep, buf, childPrefix, ga)
		}
		return
	}
	if *needsSep {
		buf.WriteString(", ")
	}
	*needsSep = true
	buf.WriteString(prefix)
	buf.WriteString(a.Key)
	buf.WriteString(": ")
	buf.WriteString(formatValue(a.Value))
}
