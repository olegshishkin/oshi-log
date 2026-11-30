# AGENTS.md

## Commands

```bash
# Build
go build ./...

# Test all
go test ./...

# Test single package
go test ./log/

# Test specific function
go test ./log/ -run TestParseLevel

# Typecheck / vet
go vet ./...

# Coverage
go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out
```

No Makefile, no CI workflows, no linter configured.

## Project Structure

Single Go package library (`log/`). Zero external dependencies (stdlib only).

- `log/` — entire library: slog handler, levels, public API
- `openspec/` — spec-driven development config (not code)

Import path: `github.com/olegshishkin/oshi-log/log`

## Key Facts

- **Language**: Go 1.21+, README and comments in Russian
- **Zero dependencies**: no `go.sum` exists
- **Custom TRACE level**: `LevelTrace = slog.Level(-8)` (below DEBUG)
- **OpenSpec workflow**: run `openspec validate` before completing tasks
- **Documentation language**: Russian (per openspec/config.yaml)
- **Tests**: standard library `testing` package, table-driven, no fixtures

## Public API (log/logger.go)

- `Init(level slog.Level)` — configures global slog logger (writes to stderr)
- `Error()`, `Warn()`, `Info()`, `Debug()`, `Trace()` — log functions
- `ParseLevel(string)` — string-to-level parser
- `NewHandler(level)` — referenced in README but **not exported** in code (only `newCustomHandler` exists)
- `IsTraceEnabled()`, `IsDebugEnabled()` — level check helpers
- `LevelTrace` — exported constant

## Gotchas

- README references `log.NewHandler()` but it's not exported — examples won't compile
- LICENSE file is Apache 2.0, but README says MIT (contradiction)
- Buffer pool optimization in handler.go (sync.Pool, 256 byte initial size)
- Time format: ISO-8601 with milliseconds (`2006-01-02T15:04:05.000Z07:00`)
