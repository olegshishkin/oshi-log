# Proposal

## Why

Пакет `internal/log` в приложении slimdo реализует качественную систему структурированного логирования на базе `log/slog`: 5 уровней (ERROR, WARN, INFO, DEBUG, TRACE), кастомный handler с лаконичным форматом вывода, нулевые внешние зависимости. Этот код можно переиспользовать в других Go-проектах. Необходимо извлечь его в отдельную библиотеку `oshi-log`, чтобы сделать пакет публичным и независимо версионируемым.

## What Changes

- Создать новый Go-модуль `github.com/olegshishkin/oshi-log` с подпакетом `log`.
- Перенести 3 исходных файла из `slimdo/internal/log/` в `oshi-log/log/`: `logger.go` (API и инициализация), `level.go` (константа TRACE и парсинг уровней), `handler.go` (кастомный `slog.Handler`).
- Перенести 2 тестовых файла: `logger_test.go` и `handler_test.go`.
- Настроить `go.mod` с минимальной версией Go, совместимой с `log/slog` (Go 1.21+).
- Обновить `README.md` с описанием библиотеки и примерами использования.

## Capabilities

### New Capabilities

- `log`: Публичный API логирования — инициализация глобального логгера, функции логирования 5 уровней, парсинг уровней, кастомный `slog.Handler` с форматом вывода `<timestamp> <LEVEL> <message>. key: value`.

### Modified Capabilities

_(нет)_

## Non-goals

- Миграция потребителей — обновление импортов в slimdo или других приложениях остаётся ответственностью этих приложений.
- Миграция `LogConfig` из slimdo в библиотеку — конфигурация (YAML, env override) остаётся ответственностью приложения-потребителя.
- Добавление JSON-формата вывода, файлового вывода с ротацией — откладывается на будущее.
- Context propagation с correlation ID — откладывается.
- Изменение публичного API — API остаётся идентичным `internal/log` из slimdo для нулевой стоимости миграции.

## Impact

- **Новый репозиторий**: `oshi-log` получает Go-модуль с 3 исходными и 2 тестовыми файлами, `go.mod`, `README.md`.
- **Зависимости**: ноль внешних зависимостей, только стандартная библиотека Go (`log/slog`, `io`, `fmt`, `context`, `sync`, `time`, `bytes`, `strconv`).
- **API**: публичный API идентичен существующему — `log.Init()`, `log.Error()`, `log.Warn()`, `log.Info()`, `log.Debug()`, `log.Trace()`, `log.IsTraceEnabled()`, `log.IsDebugEnabled()`, `log.ParseLevel()`, `log.LevelTrace`.
