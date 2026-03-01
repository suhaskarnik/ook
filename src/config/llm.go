package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

const defaultLLMConfigPath = "/app/config/llm.toml"

// LLMConfig holds the LLM provider configuration loaded at startup.
type LLMConfig struct {
	// Models is the ordered list of model names to try (primary first).
	Models []string `toml:"models"`
	// BudgetUSD is the maximum estimated spend per run in US dollars.
	BudgetUSD float64 `toml:"budget_usd"`
	// GeminiAPIKey is read from the GEMINI_API_KEY environment variable.
	GeminiAPIKey string `toml:"-"`
	// GroqAPIKey is read from the GROQ_API_KEY environment variable.
	GroqAPIKey string `toml:"-"`
}

// LoadLLMConfig loads LLM configuration from a TOML file and environment
// variables. The configPath argument overrides the default file location;
// pass an empty string to use the default.
//
// It returns a combined error listing all problems found so the caller can
// fail fast with a complete picture of what is missing.
func LoadLLMConfig(configPath string) (LLMConfig, error) {
	if configPath == "" {
		configPath = defaultLLMConfigPath
	}

	var errs []error
	var cfg LLMConfig

	// Load TOML file.
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		errs = append(errs, fmt.Errorf("LLM config file not found: %s", configPath))
	} else if err != nil {
		errs = append(errs, fmt.Errorf("checking LLM config file %s: %w", configPath, err))
	} else {
		if _, err := toml.DecodeFile(configPath, &cfg); err != nil {
			errs = append(errs, fmt.Errorf("parsing LLM config file %s: %w", configPath, err))
		} else if len(cfg.Models) == 0 {
			errs = append(errs, errors.New("LLM config: models list must not be empty"))
		}
	}

	// Load API keys from environment (using the project's Docker-secrets
	// convention so that _FILE variants are supported).
	geminiKey, err := resolveSecret("GEMINI_API_KEY")
	if err != nil {
		errs = append(errs, err)
	} else if geminiKey == "" {
		errs = append(errs, errors.New("GEMINI_API_KEY is required but not set"))
	} else {
		cfg.GeminiAPIKey = geminiKey
	}

	groqKey, err := resolveSecret("GROQ_API_KEY")
	if err != nil {
		errs = append(errs, err)
	} else if groqKey == "" {
		errs = append(errs, errors.New("GROQ_API_KEY is required but not set"))
	} else {
		cfg.GroqAPIKey = groqKey
	}

	if len(errs) > 0 {
		return LLMConfig{}, errors.Join(errs...)
	}

	return cfg, nil
}
