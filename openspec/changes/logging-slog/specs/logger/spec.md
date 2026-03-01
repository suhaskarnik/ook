## ADDED Requirements

### Requirement: Dual-sink output
The logger SHALL write every log record to both a file sink and a stdio sink simultaneously. Neither sink being active SHALL prevent the other from receiving records.

#### Scenario: Record appears in both sinks
- **WHEN** a log record is emitted at a level that satisfies both sinks' level thresholds
- **THEN** the record is written to the log file AND to stdio

#### Scenario: Record filtered from one sink but not the other
- **WHEN** a log record is emitted at a level that satisfies the file sink threshold but not the stdio threshold
- **THEN** the record is written to the log file and NOT written to stdio

#### Scenario: Record filtered from both sinks
- **WHEN** a log record is emitted at a level below both sinks' thresholds
- **THEN** the record is written to neither sink

---

### Requirement: Fixed log file path
The logger SHALL write to `/var/log/ook/ook.log`. The logger SHALL NOT create the parent directory; the directory MUST already exist (host-mounted). The host is solely responsible for log rotation.

#### Scenario: Log directory exists
- **WHEN** the logger is instantiated and `/var/log/ook/` exists
- **THEN** the logger opens or creates `/var/log/ook/ook.log` and begins writing

#### Scenario: Log directory missing
- **WHEN** the logger is instantiated and `/var/log/ook/` does not exist
- **THEN** the logger returns an error and does not start

---

### Requirement: Independent log levels at instantiation
The logger SHALL accept a separate log level for the file sink and for the stdio sink. These levels are provided at construction time and cannot be changed after instantiation. The logger SHALL support the standard `slog` levels: DEBUG, INFO, WARN, ERROR.

#### Scenario: Distinct levels configured
- **WHEN** the logger is constructed with file level INFO and stdio level WARN
- **THEN** INFO records appear in the file but not in stdio; WARN and above appear in both

#### Scenario: Both sinks set to same level
- **WHEN** both sinks are configured with the same log level
- **THEN** records at or above that level appear in both sinks

#### Scenario: Invalid level value
- **WHEN** an unrecognised level string is provided for either sink
- **THEN** the constructor returns an error

---

### Requirement: Structured log format
The logger SHALL write structured records. The file sink SHALL use JSON format. The stdio sink SHALL use a human-readable text format (key=value).

#### Scenario: File output is valid JSON
- **WHEN** a record is written to the file sink
- **THEN** each line in the log file is a valid JSON object containing at minimum `time`, `level`, and `msg` fields

#### Scenario: Stdio output is human-readable
- **WHEN** a record is written to the stdio sink
- **THEN** the line is formatted as `time=<timestamp> level=<LEVEL> msg=<message> [key=value ...]`

---

### Requirement: Package-level default logger
The package SHALL expose a package-level `slog.Logger` instance initialised during startup so callers can use standard `slog` functions (`slog.Info`, `slog.Error`, etc.) without passing a logger explicitly.

#### Scenario: Default logger used after init
- **WHEN** `logger.Init(cfg)` has been called once
- **THEN** subsequent calls to `slog.Info(...)` or `slog.Error(...)` route through the dual-sink handler

#### Scenario: Init called before default logger use
- **WHEN** a caller uses `slog.Info(...)` before `logger.Init` has been called
- **THEN** the call routes to Go's built-in default logger (safe fallback, no panic)
