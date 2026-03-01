package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempSecret(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "secret")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("writing temp secret: %v", err)
	}
	return path
}

func TestResolveSecret(t *testing.T) {
	t.Run("FOO_FILE set to valid file returns trimmed contents", func(t *testing.T) {
		path := writeTempSecret(t, "  mysecret  ")
		t.Setenv("FOO_FILE", path)
		got, err := resolveSecret("FOO")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "mysecret" {
			t.Errorf("got %q, want %q", got, "mysecret")
		}
	})

	t.Run("FOO_FILE set to file with trailing newline returns no newline", func(t *testing.T) {
		path := writeTempSecret(t, "mysecret\n")
		t.Setenv("FOO_FILE", path)
		got, err := resolveSecret("FOO")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "mysecret" {
			t.Errorf("got %q, want %q", got, "mysecret")
		}
	})

	t.Run("FOO set and FOO_FILE not set returns env var value", func(t *testing.T) {
		t.Setenv("FOO", "directvalue")
		got, err := resolveSecret("FOO")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "directvalue" {
			t.Errorf("got %q, want %q", got, "directvalue")
		}
	})

	t.Run("neither set returns empty string no error", func(t *testing.T) {
		got, err := resolveSecret("FOO")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "" {
			t.Errorf("got %q, want empty string", got)
		}
	})

	t.Run("both FOO and FOO_FILE set returns error", func(t *testing.T) {
		path := writeTempSecret(t, "filevalue")
		t.Setenv("FOO_FILE", path)
		t.Setenv("FOO", "direct")
		_, err := resolveSecret("FOO")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "only one of") {
			t.Errorf("error %q does not contain %q", err.Error(), "only one of")
		}
	})

	t.Run("FOO_FILE set to nonexistent path returns error with path", func(t *testing.T) {
		const badPath = "/nonexistent/path/to/secret"
		t.Setenv("FOO_FILE", badPath)
		_, err := resolveSecret("FOO")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), badPath) {
			t.Errorf("error %q does not contain path %q", err.Error(), badPath)
		}
	})
}
