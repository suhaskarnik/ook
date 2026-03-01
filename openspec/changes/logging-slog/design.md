## Context

Three files currently import Go's `log` package: `cmd/tagger/main.go`, `src/llm/provider.go`, and `src/agent/tagger/tagger.go`. Usage is limited to `log.Printf` and `log.Fatalf`-style calls — no structured fields, no level filtering, and all output goes to stderr only.

The application runs as a scheduled daemon inside a rootless Docker container. Operators need persistent logs (survived across runs) and quiet console output during normal operation, with verbose output available for debugging without a container restart.

The existing config pattern is TOML-based structs loaded at startup (see `config.LLMConfig`). Log configuration will follow the same convention.

## Goals / Non-Goals

**Goals:**
- Replace `log` with `slog` across all three call sites
- Provide a `src/logger` package exposing `Init(cfg Config)` that sets Go's global `slog` default
- Dual output: JSON to `/var/log/ook/ook.log`, text to stdout
- File and stdio log levels independently configurable via `[logging]` section in the TOML config file
- No external dependencies — stdlib only (`log/slog`, `os`, `io`)

**Non-Goals:**
- Log rotation (host-side concern via logrotate)
- Dynamic level changes at runtime
- Per-package or per-component log levels
- Custom log formats beyond JSON (file) and text (stdio)

## Decisions

### Decision 1: Single `src/logger` package, sets global slog default

**Chosen**: `logger.Init(cfg)` calls `slog.SetDefault(...)` once at startup. All callers use the standard `slog.Info(...)`, `slog.Error(...)` etc. — no logger instance threading.

**Alternative considered**: Pass `*slog.Logger` through call chains. Rejected — the codebase is small, and injecting a logger into every struct adds boilerplate with no benefit at this scale.

---

### Decision 2: Fan-out via a custom `slog.Handler`

**Chosen**: Implement a `multiHandler` that holds two sub-handlers (file handler, stdio handler) each with its own `HandlerOptions.Level`. On each `Handle` call, delegate to whichever sub-handlers accept the record's level.

```
multiHandler
  ├── slog.NewJSONHandler(file, &slog.HandlerOptions{Level: cfg.FileLevel})
  └── slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.StdioLevel})
```

**Alternative considered**: `io.MultiWriter` with a single handler. Rejected — a single handler cannot apply two different level thresholds; both sinks would share the same minimum level.

---

### Decision 3: Log levels in `[logging]` TOML section

**Chosen**: Extend `llm_conf.toml` (path already passed via `-config` flag) with a `[logging]` table:

```toml
[logging]
file_level  = "INFO"   # DEBUG | INFO | WARN | ERROR
stdio_level = "WARN"
```

Parsed into a `config.LogConfig` struct alongside `LLMConfig`. Level strings are mapped to `slog.Level` at parse time; unknown strings cause a fatal startup error.

**Alternative considered**: CLI flags (`-log-file-level`, `-log-stdio-level`). Rejected — the project's established pattern is TOML config, and config-file-based settings are easier to document and version-control. The chicken-and-egg problem (can't log config errors via slog before slog is initialized) is resolved by the init order below.

---

### Decision 4: Initialization order

Logger cannot be initialized until config is parsed, but config parse errors should be logged. Resolution:

1. Parse flags and TOML (errors go to Go's built-in default logger → stderr).
2. Call `logger.Init(cfg.Logging)` — sets the slog default, opens the log file.
3. All subsequent application logs use structured slog.

This is acceptable: the window of unstructured output is limited to fatal startup errors, which are visible on stderr anyway.

---

### Decision 5: Log file opened with `O_APPEND | O_CREATE | O_WRONLY`

The file handle is acquired once in `logger.Init` and held open for the process lifetime. No explicit close is needed (process exit closes all handles). `O_APPEND` ensures safety if the host ever rotates the file without a process restart (post-rotation writes go to the new file after the kernel flushes).

**Risk**: If logrotate uses `copytruncate` rather than rename+signal, the file descriptor continues writing to the truncated original. Mitigation: configure the host to use rename+`SIGHUP` (or simply accept a brief gap for a daemon with low log volume).

## Risks / Trade-offs

| Risk | Mitigation |
|------|-----------|
| Log file directory missing at startup | `logger.Init` returns an error; `main` exits with a clear message to stderr |
| File descriptor leak if `Init` is called multiple times (e.g., in tests) | `Init` returns a `Close() error` function; callers (main + tests) call it on shutdown |
| `slog.SetDefault` is a global side-effect — affects all goroutines | Acceptable: this is intentional and consistent with how `log.SetOutput` was used before |
| TOML change required to tune log levels | Accepted trade-off; runtime flag support can be added later if operators need it |

## Migration Plan

1. Add `[logging]` section to `llm_conf.toml` and `docs/llm_sample.toml`.
2. Add `config.LogConfig` struct and parse it alongside `LLMConfig`.
3. Implement `src/logger` package (`Init`, `multiHandler`).
4. Update `cmd/tagger/main.go`: call `logger.Init` after config load; replace all `log.*` calls with `slog.*`.
5. Update `src/llm/provider.go` and `src/agent/tagger/tagger.go`: replace `log.*` with `slog.*`.
6. Add `docker-compose.yml` volume mount for `/var/log/ook`.

Rollback: revert the three source files and remove the `src/logger` package. No database or external state is affected.

## Open Questions

_(none — requirements are fully specified)_
