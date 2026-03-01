## 1. Config

- [x] 1.1 Add `config.LogConfig` struct with `FileLevel` and `StdioLevel` string fields and TOML tags `file_level` / `stdio_level`
- [x] 1.2 Add `LoadLogConfig(path string) (LogConfig, error)` that parses `[logging]` from the TOML file and validates both level strings (DEBUG/INFO/WARN/ERROR only)
- [x] 1.3 Add `[logging]` section to `llm_conf.toml` with defaults `file_level = "INFO"` and `stdio_level = "WARN"`
- [x] 1.4 Add `[logging]` section to `docs/llm_sample.toml` with the same defaults and explanatory comments
- [x] 1.5 Write unit tests for `LoadLogConfig`: valid levels, unknown level string returns error, missing section uses defaults

## 2. Logger Package

- [x] 2.1 Create `src/logger/logger.go` — define `Config` struct (FileLevel, StdioLevel `slog.Level`) and `multiHandler` type that holds two `slog.Handler` values
- [x] 2.2 Implement `multiHandler.Enabled` — returns true if either sub-handler is enabled for the given level
- [x] 2.3 Implement `multiHandler.Handle` — delegates to each sub-handler whose `Enabled` returns true for the record's level
- [x] 2.4 Implement `multiHandler.WithAttrs` and `multiHandler.WithGroup` — return a new `multiHandler` wrapping the result of calling the same method on each sub-handler
- [x] 2.5 Implement `Init(cfg Config) (close func() error, err error)` — opens `/var/log/ook/ook.log` with `O_APPEND|O_CREATE|O_WRONLY 0644`, constructs `slog.NewJSONHandler` (file) and `slog.NewTextHandler` (stdout), wraps in `multiHandler`, calls `slog.SetDefault`, returns a close func that closes the file handle
- [x] 2.6 Write unit tests for `multiHandler`: dual-sink routing, per-sink level filtering, records filtered from both sinks
- [x] 2.7 Write unit tests for `Init`: directory missing returns error, valid config sets slog default, close func closes file

## 3. Call-site Migration

- [x] 3.1 Update `cmd/tagger/main.go`: load `LogConfig` after TOML parse, call `logger.Init`, defer the close func, replace all `log.Printf`/`log.Fatalf` with `slog.Info`/`slog.Error` + `os.Exit(1)`
- [x] 3.2 Update `src/llm/provider.go`: replace `"log"` import with `"log/slog"`, replace all `log.*` calls with equivalent `slog.*` calls
- [x] 3.3 Update `src/agent/tagger/tagger.go`: replace `"log"` import with `"log/slog"`, replace all `log.*` calls with equivalent `slog.*` calls
- [x] 3.4 Verify no remaining imports of `"log"` in `src/` or `cmd/` (other than stdlib packages that use it internally)

## 4. Docker

- [x] 4.1 Add a named volume or bind-mount for `/var/log/ook` in `docker-compose.yml` so the log directory exists inside the container and is persisted on the host
- [x] 4.2 Confirm the container user has write permission to the mounted directory (rootless Docker consideration)

## 5. Verification

- [x] 5.1 Run `go build ./...` — no compilation errors
- [x] 5.2 Run `go test ./src/logger/... ./src/config/...` — all tests pass
- [x] 5.3 Run `go vet ./...` — no issues
- [x] 5.4 Smoke-test locally: start tagger with a missing `/var/log/ook` directory and confirm it exits with a clear error message to stderr
- [x] 5.5 Smoke-test locally: start tagger with the directory present and confirm JSON lines appear in the log file and text lines appear on stdout at the configured levels
