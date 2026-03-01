package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempTOML(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "llm-*.toml")
	if err != nil {
		t.Fatalf("creating temp file: %v", err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("writing temp file: %v", err)
	}
	f.Close()
	return f.Name()
}

func setEnv(t *testing.T, key, val string) {
	t.Helper()
	t.Setenv(key, val)
}

func TestLoadLLMConfig_Valid(t *testing.T) {
	path := writeTempTOML(t, `
models = ["gemini-2.0-flash", "llama-3.3-70b-versatile"]
budget_usd = 1.00
`)
	setEnv(t, "GEMINI_API_KEY", "gkey")
	setEnv(t, "GROQ_API_KEY", "grkey")

	cfg, err := LoadLLMConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Models) != 2 {
		t.Errorf("expected 2 models, got %d", len(cfg.Models))
	}
	if cfg.Models[0] != "gemini-2.0-flash" {
		t.Errorf("unexpected first model: %s", cfg.Models[0])
	}
	if cfg.BudgetUSD != 1.00 {
		t.Errorf("unexpected budget: %f", cfg.BudgetUSD)
	}
	if cfg.GeminiAPIKey != "gkey" {
		t.Errorf("unexpected Gemini key: %s", cfg.GeminiAPIKey)
	}
	if cfg.GroqAPIKey != "grkey" {
		t.Errorf("unexpected Groq key: %s", cfg.GroqAPIKey)
	}
}

func TestLoadLLMConfig_MissingFile(t *testing.T) {
	setEnv(t, "GEMINI_API_KEY", "gkey")
	setEnv(t, "GROQ_API_KEY", "grkey")

	_, err := LoadLLMConfig(filepath.Join(t.TempDir(), "nonexistent.toml"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention 'not found', got: %v", err)
	}
}

func TestLoadLLMConfig_MalformedTOML(t *testing.T) {
	path := writeTempTOML(t, `this is not valid toml :::`)
	setEnv(t, "GEMINI_API_KEY", "gkey")
	setEnv(t, "GROQ_API_KEY", "grkey")

	_, err := LoadLLMConfig(path)
	if err == nil {
		t.Fatal("expected error for malformed TOML")
	}
}

func TestLoadLLMConfig_EmptyModelList(t *testing.T) {
	path := writeTempTOML(t, `
models = []
budget_usd = 1.00
`)
	setEnv(t, "GEMINI_API_KEY", "gkey")
	setEnv(t, "GROQ_API_KEY", "grkey")

	_, err := LoadLLMConfig(path)
	if err == nil {
		t.Fatal("expected error for empty models list")
	}
	if !strings.Contains(err.Error(), "models list") {
		t.Errorf("error should mention 'models list', got: %v", err)
	}
}

func TestLoadLLMConfig_MissingEnvVars(t *testing.T) {
	path := writeTempTOML(t, `
models = ["gemini-2.0-flash"]
budget_usd = 0.50
`)
	// Unset both API keys
	os.Unsetenv("GEMINI_API_KEY")
	os.Unsetenv("GEMINI_API_KEY_FILE")
	os.Unsetenv("GROQ_API_KEY")
	os.Unsetenv("GROQ_API_KEY_FILE")

	_, err := LoadLLMConfig(path)
	if err == nil {
		t.Fatal("expected error for missing API keys")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "GEMINI_API_KEY") {
		t.Errorf("error should mention GEMINI_API_KEY, got: %v", err)
	}
	if !strings.Contains(errStr, "GROQ_API_KEY") {
		t.Errorf("error should mention GROQ_API_KEY, got: %v", err)
	}
}

func TestLoadLLMConfig_CombinedErrors(t *testing.T) {
	// Both file missing and env vars missing → combined error
	os.Unsetenv("GEMINI_API_KEY")
	os.Unsetenv("GEMINI_API_KEY_FILE")
	os.Unsetenv("GROQ_API_KEY")
	os.Unsetenv("GROQ_API_KEY_FILE")

	_, err := LoadLLMConfig(filepath.Join(t.TempDir(), "nope.toml"))
	if err == nil {
		t.Fatal("expected combined error")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "not found") {
		t.Errorf("expected file-not-found in error, got: %v", err)
	}
	if !strings.Contains(errStr, "GEMINI_API_KEY") {
		t.Errorf("expected GEMINI_API_KEY in error, got: %v", err)
	}
}
