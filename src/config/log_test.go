package config

import (
	"strings"
	"testing"
)

func TestLoadLogConfig_ValidDefaults(t *testing.T) {
	path := writeTempTOML(t, `
models = ["gemini-2.0-flash"]
budget_usd = 0.00
`)
	cfg, err := LoadLogConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.FileLevel != "INFO" {
		t.Errorf("expected default FileLevel INFO, got %s", cfg.FileLevel)
	}
	if cfg.StdioLevel != "WARN" {
		t.Errorf("expected default StdioLevel WARN, got %s", cfg.StdioLevel)
	}
}

func TestLoadLogConfig_ValidExplicit(t *testing.T) {
	path := writeTempTOML(t, `
models = ["gemini-2.0-flash"]

[logging]
file_level  = "DEBUG"
stdio_level = "ERROR"
`)
	cfg, err := LoadLogConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.FileLevel != "DEBUG" {
		t.Errorf("expected FileLevel DEBUG, got %s", cfg.FileLevel)
	}
	if cfg.StdioLevel != "ERROR" {
		t.Errorf("expected StdioLevel ERROR, got %s", cfg.StdioLevel)
	}
}

func TestLoadLogConfig_AllValidLevels(t *testing.T) {
	for _, lvl := range []string{"DEBUG", "INFO", "WARN", "ERROR"} {
		path := writeTempTOML(t, `
[logging]
file_level  = "`+lvl+`"
stdio_level = "`+lvl+`"
`)
		_, err := LoadLogConfig(path)
		if err != nil {
			t.Errorf("level %s should be valid, got error: %v", lvl, err)
		}
	}
}

func TestLoadLogConfig_UnknownFileLevel(t *testing.T) {
	path := writeTempTOML(t, `
[logging]
file_level  = "VERBOSE"
stdio_level = "WARN"
`)
	_, err := LoadLogConfig(path)
	if err == nil {
		t.Fatal("expected error for unknown file_level")
	}
	if !strings.Contains(err.Error(), "file_level") {
		t.Errorf("error should mention file_level, got: %v", err)
	}
}

func TestLoadLogConfig_UnknownStdioLevel(t *testing.T) {
	path := writeTempTOML(t, `
[logging]
file_level  = "INFO"
stdio_level = "TRACE"
`)
	_, err := LoadLogConfig(path)
	if err == nil {
		t.Fatal("expected error for unknown stdio_level")
	}
	if !strings.Contains(err.Error(), "stdio_level") {
		t.Errorf("error should mention stdio_level, got: %v", err)
	}
}

func TestLoadLogConfig_MissingSection_UsesDefaults(t *testing.T) {
	// A file with no [logging] section should return defaults.
	path := writeTempTOML(t, `models = ["gemini-2.0-flash"]`)
	cfg, err := LoadLogConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.FileLevel != "INFO" || cfg.StdioLevel != "WARN" {
		t.Errorf("expected defaults INFO/WARN, got %s/%s", cfg.FileLevel, cfg.StdioLevel)
	}
}
