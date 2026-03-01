// Package logger initialises a dual-output slog logger that writes JSON to a
// fixed log file and text to stdout, each with an independently configurable
// minimum level.
package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

const logFilePath = "/var/log/ook/ook.log"

// Config holds the resolved log levels for file and stdio sinks.
type Config struct {
	FileLevel  slog.Level
	StdioLevel slog.Level
}

// multiHandler fans out log records to two sub-handlers, each with its own
// minimum level. It implements slog.Handler.
type multiHandler struct {
	file  slog.Handler
	stdio slog.Handler
}

// Enabled returns true if at least one sub-handler accepts the given level.
func (m *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return m.file.Enabled(ctx, level) || m.stdio.Enabled(ctx, level)
}

// Handle delegates the record to each sub-handler that accepts its level.
func (m *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	var lastErr error
	if m.file.Enabled(ctx, r.Level) {
		if err := m.file.Handle(ctx, r); err != nil {
			lastErr = err
		}
	}
	if m.stdio.Enabled(ctx, r.Level) {
		if err := m.stdio.Handle(ctx, r); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// WithAttrs returns a new multiHandler whose sub-handlers have the given
// attributes pre-applied.
func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &multiHandler{
		file:  m.file.WithAttrs(attrs),
		stdio: m.stdio.WithAttrs(attrs),
	}
}

// WithGroup returns a new multiHandler whose sub-handlers scope subsequent
// keys under the given group name.
func (m *multiHandler) WithGroup(name string) slog.Handler {
	return &multiHandler{
		file:  m.file.WithGroup(name),
		stdio: m.stdio.WithGroup(name),
	}
}

// Init opens the log file at the fixed path, builds the dual-sink slog
// handler, and installs it as the global default logger via slog.SetDefault.
//
// It returns a close function that must be called when the process exits to
// flush and close the underlying file handle. If the log directory does not
// exist Init returns an error immediately.
func Init(cfg Config) (func() error, error) {
	return initWithPath(logFilePath, cfg)
}

// initWithPath is the testable core of Init; it accepts an explicit log file
// path so tests can redirect output to a temporary directory.
func initWithPath(path string, cfg Config) (func() error, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("logger: opening log file %s: %w", path, err)
	}

	fileHandler := slog.NewJSONHandler(f, &slog.HandlerOptions{Level: cfg.FileLevel})
	stdioHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.StdioLevel})

	slog.SetDefault(slog.New(&multiHandler{file: fileHandler, stdio: stdioHandler}))

	return f.Close, nil
}
