package llm

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// ErrBudgetExceeded is returned by BudgetGuard when the cost ceiling is reached.
var ErrBudgetExceeded = errors.New("llm: budget ceiling reached")

// Provider is the minimal LLM abstraction: prompt in, text out.
type Provider interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// Usage holds token counts reported by the most recent Complete call.
type Usage struct {
	InputTokens  int32
	OutputTokens int32
	ModelName    string
}

// UsageReporter is optionally implemented by Provider types to report token
// usage from the most recent Complete call. BudgetGuard uses this to
// accumulate estimated cost.
type UsageReporter interface {
	LastUsage() Usage
}

// tokenRates maps model name substrings to per-token USD rates.
// Rates are approximate and sourced from provider pricing pages.
var tokenRates = map[string][2]float64{
	// Gemini models – input/output per token
	"gemini-2.0-flash":       {0.075 / 1e6, 0.30 / 1e6},
	"gemini-2.0-flash-lite":  {0.075 / 1e6, 0.30 / 1e6},
	"gemini-1.5-flash":       {0.075 / 1e6, 0.30 / 1e6},
	"gemini-1.5-pro":         {1.25 / 1e6, 5.00 / 1e6},
	// Groq models – input/output per token (Groq pricing, May 2025)
	"llama-3.3-70b-versatile": {0.59 / 1e6, 0.79 / 1e6},
	"llama-3.1-8b-instant":    {0.05 / 1e6, 0.08 / 1e6},
	"mixtral-8x7b-32768":      {0.24 / 1e6, 0.24 / 1e6},
}

// defaultRate is used when the model name is not found in the table.
// Uses a conservative estimate to avoid under-counting cost.
var defaultRate = [2]float64{1.00 / 1e6, 2.00 / 1e6}

// estimateCost returns the estimated USD cost for the given token usage.
func estimateCost(u Usage) float64 {
	rates, ok := tokenRates[u.ModelName]
	if !ok {
		rates = defaultRate
	}
	return float64(u.InputTokens)*rates[0] + float64(u.OutputTokens)*rates[1]
}

// Chain tries providers in order, returning the first successful response.
// If all providers fail, it returns the last error.
// Chain implements UsageReporter by delegating to the last successful provider.
type Chain struct {
	providers []Provider
	lastUsage Usage
}

// NewChain constructs a Chain from an ordered list of providers.
func NewChain(providers ...Provider) *Chain {
	return &Chain{providers: providers}
}

// Complete tries each provider in order. It returns the first successful
// response. If all providers fail, it returns the last error.
func (c *Chain) Complete(ctx context.Context, prompt string) (string, error) {
	var lastErr error
	for _, p := range c.providers {
		text, err := p.Complete(ctx, prompt)
		if err != nil {
			lastErr = err
			continue
		}
		if ur, ok := p.(UsageReporter); ok {
			c.lastUsage = ur.LastUsage()
		}
		return text, nil
	}
	return "", lastErr
}

// LastUsage returns the token usage from the most recent successful Complete call.
func (c *Chain) LastUsage() Usage {
	return c.lastUsage
}

// BudgetGuard wraps a Provider and enforces a per-run USD spend ceiling.
// Before each call it checks whether adding the new call's cost would
// exceed the ceiling; if so it returns ErrBudgetExceeded without calling
// the upstream provider.
type BudgetGuard struct {
	inner   Provider
	ceiling float64
	spent   float64
}

// NewBudgetGuard wraps inner with a USD ceiling.
func NewBudgetGuard(inner Provider, ceilingUSD float64) *BudgetGuard {
	return &BudgetGuard{inner: inner, ceiling: ceilingUSD}
}

// Complete checks the budget, delegates to the inner provider, then
// accumulates the cost from the call.
func (b *BudgetGuard) Complete(ctx context.Context, prompt string) (string, error) {
	if b.spent >= b.ceiling {
		return "", fmt.Errorf("%w: spent $%.6f of $%.6f ceiling", ErrBudgetExceeded, b.spent, b.ceiling)
	}

	text, err := b.inner.Complete(ctx, prompt)
	if err != nil {
		return "", err
	}

	if ur, ok := b.inner.(UsageReporter); ok {
		u := ur.LastUsage()
		cost := estimateCost(u)
		b.spent += cost
		slog.Info("llm: call cost",
			"cost_usd", cost,
			"input_tokens", u.InputTokens,
			"output_tokens", u.OutputTokens,
			"model", u.ModelName,
			"total_usd", b.spent,
		)
	}

	return text, nil
}

// Spent returns the cumulative estimated USD spend for this guard instance.
func (b *BudgetGuard) Spent() float64 {
	return b.spent
}
