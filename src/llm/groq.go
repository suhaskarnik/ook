package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const groqChatEndpoint = "https://api.groq.com/openai/v1/chat/completions"

// groqRequest is the JSON body sent to the Groq chat completions endpoint.
type groqRequest struct {
	Model    string        `json:"model"`
	Messages []groqMessage `json:"messages"`
}

type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// groqResponse is the JSON response from the Groq chat completions endpoint.
type groqResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int32 `json:"prompt_tokens"`
		CompletionTokens int32 `json:"completion_tokens"`
	} `json:"usage"`
}

// GroqProvider implements Provider using the Groq OpenAI-compatible endpoint.
type GroqProvider struct {
	model    string
	apiKey   string
	endpoint string
	http     *http.Client
	last     Usage
}

// NewGroqProvider constructs a GroqProvider. The model name is passed through
// to each request; apiKey is sent as a Bearer token.
func NewGroqProvider(model, apiKey string) *GroqProvider {
	return &GroqProvider{
		model:    model,
		apiKey:   apiKey,
		endpoint: groqChatEndpoint,
		http:     &http.Client{},
	}
}

// newGroqProviderWithEndpoint constructs a GroqProvider pointed at a custom
// URL, for use in tests.
func newGroqProviderWithEndpoint(model, apiKey, endpoint string) *GroqProvider {
	return &GroqProvider{
		model:    model,
		apiKey:   apiKey,
		endpoint: endpoint,
		http:     &http.Client{},
	}
}

// Complete sends prompt to the Groq chat completions API and returns the
// generated text from choices[0].message.content.
func (g *GroqProvider) Complete(ctx context.Context, prompt string) (string, error) {
	reqBody := groqRequest{
		Model: g.model,
		Messages: []groqMessage{
			{Role: "user", Content: prompt},
		},
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("groq: marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("groq: building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("groq: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("groq: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var groqResp groqResponse
	if err := json.NewDecoder(resp.Body).Decode(&groqResp); err != nil {
		return "", fmt.Errorf("groq: decoding response: %w", err)
	}

	if len(groqResp.Choices) == 0 {
		return "", fmt.Errorf("groq: response contains no choices")
	}

	text := groqResp.Choices[0].Message.Content
	if text == "" {
		return "", fmt.Errorf("groq: empty content in choices[0].message.content")
	}

	// Map token usage fields to the cost accumulation interface.
	g.last = Usage{
		InputTokens:  groqResp.Usage.PromptTokens,
		OutputTokens: groqResp.Usage.CompletionTokens,
		ModelName:    g.model,
	}

	return text, nil
}

// LastUsage returns the token usage from the most recent Complete call.
func (g *GroqProvider) LastUsage() Usage {
	return g.last
}
