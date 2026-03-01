package llm

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

// genaiModels is an interface over the subset of genai.Models that we use.
// It exists so tests can substitute a fake without hitting the real API.
type genaiModels interface {
	GenerateContent(ctx context.Context, model string, contents []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error)
}

// GeminiProvider implements Provider using the google.golang.org/genai SDK.
type GeminiProvider struct {
	model  string
	models genaiModels
	last   Usage
}

// NewGeminiProvider constructs a GeminiProvider. The apiKey is passed
// directly to the SDK; the model name selects which Gemini model to use.
func NewGeminiProvider(ctx context.Context, model, apiKey string) (*GeminiProvider, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("gemini: creating client: %w", err)
	}
	return &GeminiProvider{model: model, models: client.Models}, nil
}

// newGeminiProviderWithModels constructs a GeminiProvider with an injected
// genaiModels implementation, for use in tests.
func newGeminiProviderWithModels(model string, m genaiModels) *GeminiProvider {
	return &GeminiProvider{model: model, models: m}
}

// Complete sends prompt to the Gemini API and returns the generated text.
func (g *GeminiProvider) Complete(ctx context.Context, prompt string) (string, error) {
	contents := []*genai.Content{
		{Parts: []*genai.Part{{Text: prompt}}, Role: "user"},
	}
	resp, err := g.models.GenerateContent(ctx, g.model, contents, nil)
	if err != nil {
		return "", fmt.Errorf("gemini: generate content: %w", err)
	}

	text := resp.Text()
	if text == "" && len(resp.Candidates) == 0 {
		return "", fmt.Errorf("gemini: empty response from model %s", g.model)
	}

	// Map token usage from the API response.
	g.last = Usage{ModelName: g.model}
	if resp.UsageMetadata != nil {
		g.last.InputTokens = resp.UsageMetadata.PromptTokenCount
		g.last.OutputTokens = resp.UsageMetadata.CandidatesTokenCount
	}

	return text, nil
}

// LastUsage returns the token usage from the most recent Complete call.
func (g *GeminiProvider) LastUsage() Usage {
	return g.last
}
