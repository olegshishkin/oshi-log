# Tasks

## 1. Создание модуля oshi-log

- [x] 1.1 Создать `go.mod` с `module github.com/olegshishkin/oshi-log` и `go 1.21`. Проверить: `go mod verify`
- [x] 1.2 Создать `log/logger.go` — копировать из `slimdo/internal/log/log.go` (переименовать файл). Проверить: `go build ./log/...`
- [x] 1.3 Создать `log/level.go` — копировать из `slimdo/internal/log/level.go`. Проверить: `go build ./log/...`
- [x] 1.4 Создать `log/handler.go` — копировать из `slimdo/internal/log/handler.go`. Проверить: `go build ./log/...`
- [x] 1.5 Создать `log/logger_test.go` — копировать из `slimdo/internal/log/log_test.go` (переименовать файл)
- [x] 1.6 Создать `log/handler_test.go` — копировать из `slimdo/internal/log/handler_test.go`
- [x] 1.7 Запустить `go test ./log/...` и убедиться, что все тесты проходят

## 2. Документация

- [x] 2.1 Обновить `README.md` с описанием библиотеки, примерами инициализации и использования API. Проверить: `README.md` содержит примеры для `Init`, `Error`, `Warn`, `Info`, `Debug`, `Trace`, `ParseLevel`, `IsTraceEnabled`, `IsDebugEnabled`

## Workflow follow-up

- Опубликовать `oshi-log` как Go-модуль (git tag `v0.1.0`)
