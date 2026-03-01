package llm

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/genai"
)

// fakeModels implements genaiModels for testing.
type fakeModels struct {
	resp *genai.GenerateContentResponse
	err  error
}

func (f *fakeModels) GenerateContent(_ context.Context, _ string, _ []*genai.Content, _ *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
	return f.resp, f.err
}

func makeTextResponse(text string, inputTokens, outputTokens int32) *genai.GenerateContentResponse {
	return &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{
			{Content: &genai.Content{Parts: []*genai.Part{{Text: text}}}},
		},
		UsageMetadata: &genai.GenerateContentResponseUsageMetadata{
			PromptTokenCount:     inputTokens,
			CandidatesTokenCount: outputTokens,
		},
	}
}

func TestGeminiProvider_Complete_Success(t *testing.T) {
	fake := &fakeModels{
		resp: makeTextResponse("tag1, tag2", 50, 10),
	}
	p := newGeminiProviderWithModels("gemini-2.0-flash", fake)

	got, err := p.Complete(context.Background(), "tag this")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "tag1, tag2" {
		t.Errorf("got %q, want %q", got, "tag1, tag2")
	}
	u := p.LastUsage()
	if u.InputTokens != 50 || u.OutputTokens != 10 {
		t.Errorf("unexpected usage: %+v", u)
	}
	if u.ModelName != "gemini-2.0-flash" {
		t.Errorf("unexpected model name: %s", u.ModelName)
	}
}

func TestGeminiProvider_Complete_APIError(t *testing.T) {
	apiErr := errors.New("quota exceeded")
	fake := &fakeModels{err: apiErr}
	p := newGeminiProviderWithModels("gemini-2.0-flash", fake)

	_, err := p.Complete(context.Background(), "prompt")
	if err == nil {
		t.Fatal("expected error from API failure")
	}
	if !errors.Is(err, apiErr) {
		t.Errorf("expected wrapped api error, got %v", err)
	}
}

func TestGeminiProvider_Complete_EmptyResponse(t *testing.T) {
	fake := &fakeModels{
		resp: &genai.GenerateContentResponse{},
	}
	p := newGeminiProviderWithModels("gemini-2.0-flash", fake)

	_, err := p.Complete(context.Background(), "prompt")
	if err == nil {
		t.Fatal("expected error for empty response")
	}
}
