# log Specification

## Purpose

Публичная библиотека структурированного логирования на базе `log/slog` с 5 уровнями (ERROR, WARN, INFO, DEBUG, TRACE), кастомным handler для лаконичного текстового вывода и нулевыми внешними зависимостями.

## Requirements

### Requirement: Уровни логирования

Библиотека SHALL поддерживать 5 уровней логирования: ERROR, WARN, INFO, DEBUG, TRACE. Каждый уровень имеет числовое значение в терминах `slog.Level`: ERROR=8, WARN=4, INFO=0, DEBUG=-4, TRACE=-8. Уровень определяет минимальный порог вывода: сообщение логируется только если его уровень >= текущего порога.

#### Scenario: Уровень ERROR
- **WHEN** текущий порог установлен в ERROR
- **THEN** выводятся только сообщения с уровнем ERROR

#### Scenario: Уровень WARN
- **WHEN** текущий порог установлен в WARN
- **THEN** выводятся сообщения с уровнями WARN и ERROR

#### Scenario: Уровень INFO
- **WHEN** текущий порог установлен в INFO
- **THEN** выводятся сообщения с уровнями INFO, WARN и ERROR

#### Scenario: Уровень DEBUG
- **WHEN** текущий порог установлен в DEBUG
- **THEN** выводятся сообщения с уровнями DEBUG, INFO, WARN и ERROR

#### Scenario: Уровень TRACE
- **WHEN** текущий порог установлен в TRACE
- **THEN** выводятся все сообщения: TRACE, DEBUG, INFO, WARN и ERROR

### Requirement: Инициализация логгера

Библиотека SHALL предоставлять функцию `Init(level slog.Level)` для настройки глобального логгера. Функция SHALL создавать кастомный `slog.Handler` и устанавливать его как `slog.Default()`. Вывод SHALL направляться в `stderr`.

#### Scenario: Инициализация с уровнем INFO
- **WHEN** вызвана `Init(slog.LevelInfo)`
- **THEN** глобальный логгер выводит сообщения с уровнями INFO, WARN и ERROR, но не DEBUG и TRACE

#### Scenario: Инициализация с уровнем DEBUG
- **WHEN** вызвана `Init(slog.LevelDebug)`
- **THEN** глобальный логгер выводит сообщения с уровнями DEBUG, INFO, WARN и ERROR

### Requirement: API логгера

Библиотека SHALL предоставлять функции `Error()`, `Warn()`, `Info()`, `Debug()` и `Trace()` для логирования сообщений соответствующих уровней. Каждая функция принимает строку сообщения и опциональные key-value пары (structured logging). Формат вызова: `log.Error("msg", "key1", value1, "key2", value2)`.

#### Scenario: Логирование с аргументами
- **WHEN** вызван `log.Error("connection failed", "server", "filesystem", "error", err)`
- **THEN** в stderr выводится структурированное сообщение с уровнем ERROR, msg и парами key-value

#### Scenario: Логирование без аргументов
- **WHEN** вызван `log.Info("server started")`
- **THEN** в stderr выводится сообщение с уровнем INFO и msg

### Requirement: Формат вывода

Кастомный `slog.Handler` SHALL форматировать вывод в текстовом human-readable формате. Формат строки: `<ISO-8601 timestamp> <LEVEL> <message>. <key>: <value>, <key>: <value>`. Когда атрибуты отсутствуют, точка и пробел после сообщения SHALL отсутствовать.

#### Scenario: Текстовый формат с атрибутами
- **WHEN** выводится сообщение `log.Info("hello", "key", "value")`
- **THEN** в stderr появляется строка вида `2026-01-01T00:00:00.000Z INFO hello. key: value`

#### Scenario: Формат без атрибутов
- **WHEN** выводится сообщение `log.Info("hello")`
- **THEN** в stderr появляется строка вида `2026-01-01T00:00:00.000Z INFO hello` (без точки)

#### Scenario: Вывод в stderr
- **WHEN** приложение логирует сообщение
- **THEN** сообщение направляется в stderr, а не в stdout

### Requirement: Парсинг уровней

Библиотека SHALL предоставлять функцию `ParseLevel(s string) (slog.Level, error)` для преобразования строкового имени уровня в значение `slog.Level`. Поддерживаются: "error", "warn", "info", "debug", "trace" (регистронезависимо, с trim пробелов). Невалидное значение SHALL возвращать ошибку.

#### Scenario: Валидное значение
- **WHEN** вызвана `ParseLevel("debug")`
- **THEN** возвращается `slog.LevelDebug` без ошибки

#### Scenario: Невалидное значение
- **WHEN** вызвана `ParseLevel("verbose")`
- **THEN** возвращается ошибка, содержащая "verbose" в сообщении

#### Scenario: Регистронезависимость
- **WHEN** вызвана `ParseLevel("INFO")`
- **THEN** возвращается `slog.LevelInfo` без ошибки

### Requirement: Проверка активности уровней

Библиотека SHALL предоставлять функции `IsTraceEnabled()` и `IsDebugEnabled()`, возвращающие `true` если текущий уровень логирования <= TRACE или <= DEBUG соответственно.

#### Scenario: TRACE включён
- **WHEN** уровень логирования TRACE и вызвана `IsTraceEnabled()`
- **THEN** возвращается `true`

#### Scenario: TRACE выключен
- **WHEN** уровень логирования INFO и вызвана `IsTraceEnabled()`
- **THEN** возвращается `false`

### Requirement: Нулевые внешние зависимости

Библиотека SHALL зависеть только от стандартной библиотеки Go. Никакие внешние модули не допускаются.

#### Scenario: Зависимости go.mod
- **WHEN** выполняется `go list -m all` в модуле oshi-log
- **THEN** вывод не содержит внешних модулей (только стандартная библиотека)
