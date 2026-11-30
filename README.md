# oshi-log

Минималистичная библиотека логирования для Go, построенная на `log/slog`.  
Предоставляет лаконичный текстовый формат вывода и пользовательский уровень `TRACE`.

**Формат вывода:**
```
2026-11-30T20:05:17.770Z INFO hello. key: value
```

## Установка

```bash
go get github.com/olegshishkin/oshi-log
```

## Быстрый старт

```go
package main

import (
	"log/slog"

	log "github.com/olegshishkin/oshi-log/log"
)

func main() {
	// Инициализация с уровнем INFO
	log.Init(slog.LevelInfo)

	log.Error("something failed", "err", "connection refused")
	log.Warn("deprecated flag used")
	log.Info("server started", "port", 8080)
	log.Debug("request received")  // не выведется — уровень выше DEBUG
	log.Trace("trace details")     // не выведется
}
```

## API

### Инициализация

#### `Init(level slog.Level)`

Настраивает глобальный логгер с кастомным handler на stderr.

```go
log.Init(slog.LevelDebug)
```

### Логирование

| Функция | Описание |
|---------|----------|
| `Error(msg string, args ...any)` | Сообщение на уровне ERROR |
| `Warn(msg string, args ...any)` | Сообщение на уровне WARN |
| `Info(msg string, args ...any)` | Сообщение на уровне INFO |
| `Debug(msg string, args ...any)` | Сообщение на уровне DEBUG |
| `Trace(msg string, args ...any)` | Сообщение на уровне TRACE |

Все функции принимают опциональные structured-аргументы в формате `"key", value, ...`.

```go
log.Info("user login", "user_id", 42, "ip", "10.0.0.1")
// 2026-11-30T20:05:17.770Z INFO user login. user_id: 42, ip: 10.0.0.1
```

### Уровни логирования

#### `ParseLevel(s string) (slog.Level, error)`

Преобразует строку в `slog.Level`. Поддерживаются: `"error"`, `"warn"`, `"info"`, `"debug"`, `"trace"` (регистронезависимо, пробелы обрезаются).

```go
level, err := log.ParseLevel("debug")
if err != nil {
	panic(err)
}
log.Init(level)
```

#### `IsTraceEnabled() bool`

Возвращает `true`, если текущий уровень логирования <= TRACE.

```go
if log.IsTraceEnabled() {
	log.Trace("expensive computation", "result", heavyOp())
}
```

#### `IsDebugEnabled() bool`

Возвращает `true`, если текущий уровень логирования <= DEBUG.

```go
if log.IsDebugEnabled() {
	log.Debug("detailed state", "data", computeState())
}
```

## Structured logging

Аргументы передаются парами `"key", value`:

```go
log.Info("request completed",
	"method", "GET",
	"path", "/api/health",
	"status", 200,
	"duration_ms", 12,
)
// 2026-11-30T20:05:17.770Z INFO request completed. method: GET, path: /api/health, status: 200, duration_ms: 12
```

## Группы атрибутов

Используйте `WithGroup` на `slog.Logger` для именного группирования атрибутов — ключи автоматически получат префикс:

```go
log.Init(slog.LevelInfo)

reqLogger := slog.Default().WithGroup("request").With("id", "abc-123")
reqLogger.Info("handling", "method", "GET")
// 2026-11-30T20:05:17.770Z INFO handling. request.id: abc-123, request.method: GET
```

Вложенные группы образуют составной префикс:

```go
slog.Default().WithGroup("request").WithGroup("ctx").With("span", "s1").Info("msg", "key", "val")
// 2026-11-30T20:05:17.770Z INFO msg. request.ctx.span: s1, request.ctx.key: val
```

## Инициализация с парсингом уровня

```go
package main

import (
	"log/slog"
	"os"

	log "github.com/olegshishkin/oshi-log/log"
)

func main() {
	level, err := log.ParseLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		level = slog.LevelInfo // fallback
	}
	log.Init(level)

	log.Info("application started", "level", level)
}
```

## Лицензия

Apache 2.0
