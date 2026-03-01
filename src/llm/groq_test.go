package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newGroqTestServer(t *testing.T, statusCode int, body any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Errorf("encoding test response: %v", err)
		}
	}))
}

func TestGroqProvider_Complete_Success(t *testing.T) {
	srv := newGroqTestServer(t, 200, groqResponse{
		Choices: []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}{
			{Message: struct {
				Content string `json:"content"`
			}{Content: `["go","concurrency"]`}},
		},
		Usage: struct {
			PromptTokens     int32 `json:"prompt_tokens"`
			CompletionTokens int32 `json:"completion_tokens"`
		}{PromptTokens: 100, CompletionTokens: 20},
	})
	defer srv.Close()

	p := newGroqProviderWithEndpoint("llama-3.3-70b-versatile", "test-key", srv.URL)
	got, err := p.Complete(context.Background(), "tag this")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != `["go","concurrency"]` {
		t.Errorf("got %q, want %q", got, `["go","concurrency"]`)
	}
	u := p.LastUsage()
	if u.InputTokens != 100 || u.OutputTokens != 20 {
		t.Errorf("unexpected usage: %+v", u)
	}
	if u.ModelName != "llama-3.3-70b-versatile" {
		t.Errorf("unexpected model name: %s", u.ModelName)
	}
}

func TestGroqProvider_Complete_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		_, _ = w.Write([]byte(`{"error":"rate limited"}`))
	}))
	defer srv.Close()

	p := newGroqProviderWithEndpoint("llama-3.3-70b-versatile", "test-key", srv.URL)
	_, err := p.Complete(context.Background(), "prompt")
	if err == nil {
		t.Fatal("expected error for non-2xx status")
	}
}

func TestGroqProvider_Complete_EmptyChoices(t *testing.T) {
	srv := newGroqTestServer(t, 200, groqResponse{Choices: nil})
	defer srv.Close()

	p := newGroqProviderWithEndpoint("llama-3.3-70b-versatile", "test-key", srv.URL)
	_, err := p.Complete(context.Background(), "prompt")
	if err == nil {
		t.Fatal("expected error when choices is empty")
	}
}

func TestGroqProvider_Complete_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer srv.Close()

	p := newGroqProviderWithEndpoint("llama-3.3-70b-versatile", "test-key", srv.URL)
	_, err := p.Complete(context.Background(), "prompt")
	if err == nil {
		t.Fatal("expected error for invalid JSON response")
	}
}
