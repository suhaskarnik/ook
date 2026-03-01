package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/suhaskarnik/ook/src/agent/tagger"
	"github.com/suhaskarnik/ook/src/config"
	"github.com/suhaskarnik/ook/src/linkwarden"
	"github.com/suhaskarnik/ook/src/llm"
	logger "github.com/suhaskarnik/ook/src/logger"
	"github.com/suhaskarnik/ook/src/prompt"
)

func main() {
	envFile := flag.String("env", "", "path to .env file")
	configFile := flag.String("config", "", "path to LLM config TOML file")
	flag.Parse()

	ctx := context.Background()

	// Load env file if specified.
	if *envFile != "" {
		if err := godotenv.Load(*envFile); err != nil {
			slog.Error("tagger: loading env file", "path", *envFile, "err", err)
			os.Exit(1)
		}
	}

	// Load Linkwarden config.
	lwCfg, err := config.LoadLinkwardenConfig()
	if err != nil {
		slog.Error("tagger: loading Linkwarden config", "err", err)
		os.Exit(1)
	}

	// Load LLM config (TOML + env keys).
	llmCfg, err := config.LoadLLMConfig(*configFile)
	if err != nil {
		slog.Error("tagger: loading LLM config", "err", err)
		os.Exit(1)
	}

	// Load log config from the same TOML file and initialise the logger.
	// Config errors before this point go to Go's built-in default logger (stderr).
	if *configFile != "" {
		logCfg, err := config.LoadLogConfig(*configFile)
		if err != nil {
			slog.Error("tagger: loading log config", "err", err)
			os.Exit(1)
		}
		slogLevel := func(s string) slog.Level {
			m := map[string]slog.Level{
				"DEBUG": slog.LevelDebug,
				"INFO":  slog.LevelInfo,
				"WARN":  slog.LevelWarn,
				"ERROR": slog.LevelError,
			}
			return m[s]
		}
		closeLog, err := logger.Init(logger.Config{
			FileLevel:  slogLevel(logCfg.FileLevel),
			StdioLevel: slogLevel(logCfg.StdioLevel),
		})
		if err != nil {
			slog.Error("tagger: initialising logger", "err", err)
			os.Exit(1)
		}
		defer closeLog()
	}

	// Build Linkwarden client.
	lwClient, err := linkwarden.NewClient(lwCfg)
	if err != nil {
		slog.Error("tagger: creating Linkwarden client", "err", err)
		os.Exit(1)
	}

	// Build providers from the ordered model list.
	// Models whose names start with "gemini" use the Gemini SDK;
	// all others are assumed to be Groq models.
	var providers []llm.Provider
	for _, model := range llmCfg.Models {
		if isGeminiModel(model) {
			p, err := llm.NewGeminiProvider(ctx, model, llmCfg.GeminiAPIKey)
			if err != nil {
				slog.Error("tagger: creating Gemini provider", "model", model, "err", err)
				os.Exit(1)
			}
			providers = append(providers, p)
		} else {
			providers = append(providers, llm.NewGroqProvider(model, llmCfg.GroqAPIKey))
		}
	}

	if len(providers) == 0 {
		slog.Error("tagger: no providers configured")
		os.Exit(1)
	}

	// Wrap in Chain then BudgetGuard.
	chain := llm.NewChain(providers...)
	guard := llm.NewBudgetGuard(chain, llmCfg.BudgetUSD)

	// Build prompt store.
	promptsDir := "/app/prompts"
	if d := os.Getenv("PROMPTS_DIR"); d != "" {
		promptsDir = d
	}
	store := prompt.NewStore(promptsDir)

	// Construct and run the tagging agent.
	agent := tagger.New(lwClient, guard, store)
	if err := agent.Run(ctx); err != nil {
		slog.Error("tagger: run failed", "err", err)
		os.Exit(1)
	}
}

// isGeminiModel returns true when the model name indicates a Gemini model.
func isGeminiModel(model string) bool {
	if len(model) < 6 {
		return false
	}
	return model[:6] == "gemini"
}
