## Why

The project currently uses the basic `log` package, which provides no log levels, no structured output, and no multi-destination support. Switching to `slog` provides structured logging with level filtering, enabling operators to control verbosity independently for file and console outputs — critical for a daemon that runs unattended on a schedule.

## What Changes

- Replace all `log` package imports with a shared `slog`-based logger
- Introduce a package-level logger (`src/logger`) that is instantiated once at startup
- Logger writes to two sinks simultaneously: a fixed file path and stdout/stderr
- File log level and stdio log level are independently configurable
- Log file path is fixed (e.g., `/var/log/ook/ook.log`) — the directory is mounted from the host; the host manages logrotate
- **BREAKING**: All existing `log.Print*`, `log.Fatal*`, `log.Panic*` call sites must be replaced with `slog`-compatible calls

## Capabilities

### New Capabilities

- `logger`: Structured dual-output logger built on `slog` — writes to a fixed log file and to stdio with independently configurable log levels, configured once at instantiation

### Modified Capabilities

_(none — no existing spec-level requirements are changing)_

## Impact

- **`src/logger/`**: New package implementing the logger
- **All existing source files** that import `log`: updated to use the shared logger
- **Configuration**: Log levels for file and stdio must be expressible in config (e.g., `llm_conf.toml`) or as startup arguments
- **Docker**: Log file directory (`/var/log/ook`) must be declared as a mount point in `docker-compose.yml`
- **No external dependencies** beyond the Go standard library (`log/slog`, `os`, `io`)
