package logger

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// bufHandler is a minimal slog.Handler that records Handle calls for inspection.
type bufHandler struct {
	minLvl  slog.Level
	records []slog.Record
}

func newBufHandler(minLvl slog.Level) *bufHandler {
	return &bufHandler{minLvl: minLvl}
}

func (h *bufHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.minLvl
}

func (h *bufHandler) Handle(_ context.Context, r slog.Record) error {
	h.records = append(h.records, r)
	return nil
}

func (h *bufHandler) WithAttrs(_ []slog.Attr) slog.Handler { return h }
func (h *bufHandler) WithGroup(_ string) slog.Handler      { return h }

func newRecord(level slog.Level, msg string) slog.Record {
	return slog.NewRecord(time.Now(), level, msg, 0)
}

// --- multiHandler tests ---

func TestMultiHandler_DualSinkRouting(t *testing.T) {
	fileH := newBufHandler(slog.LevelDebug)
	stdioH := newBufHandler(slog.LevelDebug)
	mh := &multiHandler{file: fileH, stdio: stdioH}

	if err := mh.Handle(context.Background(), newRecord(slog.LevelInfo, "hello")); err != nil {
		t.Fatalf("Handle error: %v", err)
	}
	if len(fileH.records) != 1 {
		t.Errorf("expected 1 record in file handler, got %d", len(fileH.records))
	}
	if len(stdioH.records) != 1 {
		t.Errorf("expected 1 record in stdio handler, got %d", len(stdioH.records))
	}
}

func TestMultiHandler_PerSinkLevelFiltering(t *testing.T) {
	fileH := newBufHandler(slog.LevelDebug)  // accepts everything
	stdioH := newBufHandler(slog.LevelError) // only ERROR+

	mh := &multiHandler{file: fileH, stdio: stdioH}
	ctx := context.Background()

	if err := mh.Handle(ctx, newRecord(slog.LevelInfo, "info msg")); err != nil {
		t.Fatalf("Handle error: %v", err)
	}
	if len(fileH.records) != 1 {
		t.Errorf("file handler: expected 1 record for INFO, got %d", len(fileH.records))
	}
	if len(stdioH.records) != 0 {
		t.Errorf("stdio handler: expected 0 records for INFO (threshold=ERROR), got %d", len(stdioH.records))
	}
}

func TestMultiHandler_RecordsFilteredFromBothSinks(t *testing.T) {
	fileH := newBufHandler(slog.LevelError)
	stdioH := newBufHandler(slog.LevelError)
	mh := &multiHandler{file: fileH, stdio: stdioH}

	if err := mh.Handle(context.Background(), newRecord(slog.LevelDebug, "debug msg")); err != nil {
		t.Fatalf("Handle error: %v", err)
	}
	if len(fileH.records) != 0 || len(stdioH.records) != 0 {
		t.Errorf("expected both sinks to filter DEBUG, file=%d stdio=%d",
			len(fileH.records), len(stdioH.records))
	}
}

func TestMultiHandler_Enabled(t *testing.T) {
	ctx := context.Background()

	// INFO: file accepts it, stdio does not → overall Enabled = true
	mh := &multiHandler{
		file:  newBufHandler(slog.LevelDebug),
		stdio: newBufHandler(slog.LevelError),
	}
	if !mh.Enabled(ctx, slog.LevelInfo) {
		t.Error("expected Enabled=true for INFO when file handler accepts it")
	}

	// Both set to ERROR → DEBUG should be rejected
	mh2 := &multiHandler{
		file:  newBufHandler(slog.LevelError),
		stdio: newBufHandler(slog.LevelError),
	}
	if mh2.Enabled(ctx, slog.LevelDebug) {
		t.Error("expected Enabled=false when both sinks reject DEBUG")
	}
}

// --- Init tests ---

func TestInit_DirectoryMissingReturnsError(t *testing.T) {
	_, err := initWithPath("/nonexistent/dir/ook.log", Config{
		FileLevel:  slog.LevelInfo,
		StdioLevel: slog.LevelWarn,
	})
	if err == nil {
		t.Fatal("expected error for missing directory")
	}
}

func TestInit_ValidConfigSetsDefault(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "ook.log")

	close, err := initWithPath(logPath, Config{
		FileLevel:  slog.LevelDebug,
		StdioLevel: slog.LevelWarn,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer close()

	// Confirm slog default was replaced — using it should not panic.
	slog.Info("test message from TestInit_ValidConfigSetsDefault")
}

func TestInit_CloseFuncClosesFile(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "ook.log")

	close, err := initWithPath(logPath, Config{
		FileLevel:  slog.LevelInfo,
		StdioLevel: slog.LevelError,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := close(); err != nil {
		t.Errorf("close func returned error: %v", err)
	}
	// Second close should fail because the file descriptor is already closed.
	if err := close(); err == nil {
		t.Error("expected error on second close")
	}
}

func TestInit_LogFileReceivesJSON(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "ook.log")

	close, err := initWithPath(logPath, Config{
		FileLevel:  slog.LevelDebug,
		StdioLevel: slog.LevelError, // suppress stdout noise in test output
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	slog.Info("structured info message")
	close()

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("reading log file: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "structured info message") {
		t.Errorf("log file missing expected message; content: %s", content)
	}
	if !strings.Contains(content, `"msg"`) {
		t.Errorf("log file does not look like JSON; content: %s", content)
	}
}
