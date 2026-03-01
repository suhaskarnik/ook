package config

import (
	"fmt"
	"log/slog"

	"github.com/BurntSushi/toml"
)

// LogConfig holds the logging configuration loaded at startup.
type LogConfig struct {
	// FileLevel is the minimum log level written to the log file (DEBUG/INFO/WARN/ERROR).
	FileLevel string `toml:"file_level"`
	// StdioLevel is the minimum log level written to stdout (DEBUG/INFO/WARN/ERROR).
	StdioLevel string `toml:"stdio_level"`
}

// validLevels maps accepted string values to slog.Level.
var validLevels = map[string]slog.Level{
	"DEBUG": slog.LevelDebug,
	"INFO":  slog.LevelInfo,
	"WARN":  slog.LevelWarn,
	"ERROR": slog.LevelError,
}

// parseLevel converts a level string to slog.Level, returning an error for
// unrecognised values.
func parseLevel(s string) (slog.Level, error) {
	if lvl, ok := validLevels[s]; ok {
		return lvl, nil
	}
	return 0, fmt.Errorf("unknown log level %q: must be DEBUG, INFO, WARN, or ERROR", s)
}

// rawLoggingFile is used only for TOML decoding; it mirrors the [logging] table.
type rawLoggingFile struct {
	Logging LogConfig `toml:"logging"`
}

// LoadLogConfig parses the [logging] section from the TOML file at path and
// validates both level strings. If the [logging] section is absent the
// defaults (INFO / WARN) are returned.
func LoadLogConfig(path string) (LogConfig, error) {
	defaults := LogConfig{FileLevel: "INFO", StdioLevel: "WARN"}

	var raw rawLoggingFile
	raw.Logging = defaults // pre-fill so missing section keeps defaults

	if _, err := toml.DecodeFile(path, &raw); err != nil {
		return LogConfig{}, fmt.Errorf("parsing log config from %s: %w", path, err)
	}

	cfg := raw.Logging

	if _, err := parseLevel(cfg.FileLevel); err != nil {
		return LogConfig{}, fmt.Errorf("log config: file_level: %w", err)
	}
	if _, err := parseLevel(cfg.StdioLevel); err != nil {
		return LogConfig{}, fmt.Errorf("log config: stdio_level: %w", err)
	}

	return cfg, nil
}
