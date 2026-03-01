package llm

import (
	"context"
	"errors"
	"testing"
)

// mockProvider is a test double for Provider.
type mockProvider struct {
	text  string
	err   error
	calls int
	usage Usage
}

func (m *mockProvider) Complete(_ context.Context, _ string) (string, error) {
	m.calls++
	return m.text, m.err
}

func (m *mockProvider) LastUsage() Usage { return m.usage }

func TestChain_FirstSucceeds(t *testing.T) {
	p1 := &mockProvider{text: "hello"}
	p2 := &mockProvider{text: "world"}
	c := NewChain(p1, p2)

	got, err := c.Complete(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello" {
		t.Errorf("got %q, want %q", got, "hello")
	}
	if p2.calls != 0 {
		t.Error("second provider should not have been called")
	}
}

func TestChain_FirstFailsSecondSucceeds(t *testing.T) {
	sentinelErr := errors.New("quota exceeded")
	p1 := &mockProvider{err: sentinelErr}
	p2 := &mockProvider{text: "fallback"}
	c := NewChain(p1, p2)

	got, err := c.Complete(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "fallback" {
		t.Errorf("got %q, want %q", got, "fallback")
	}
}

func TestChain_AllFail(t *testing.T) {
	errA := errors.New("error a")
	errB := errors.New("error b")
	p1 := &mockProvider{err: errA}
	p2 := &mockProvider{err: errB}
	c := NewChain(p1, p2)

	_, err := c.Complete(context.Background(), "prompt")
	if err == nil {
		t.Fatal("expected an error when all providers fail")
	}
	if !errors.Is(err, errB) {
		t.Errorf("expected last error %v, got %v", errB, err)
	}
}

func TestChain_PropagatesUsage(t *testing.T) {
	want := Usage{InputTokens: 10, OutputTokens: 20, ModelName: "gemini-2.0-flash"}
	p1 := &mockProvider{err: errors.New("fail")}
	p2 := &mockProvider{text: "ok", usage: want}
	c := NewChain(p1, p2)

	_, _ = c.Complete(context.Background(), "prompt")
	if c.LastUsage() != want {
		t.Errorf("got usage %+v, want %+v", c.LastUsage(), want)
	}
}

func TestBudgetGuard_WithinBudget(t *testing.T) {
	p := &mockProvider{
		text:  "ok",
		usage: Usage{InputTokens: 100, OutputTokens: 50, ModelName: "gemini-2.0-flash"},
	}
	bg := NewBudgetGuard(p, 1.0)

	got, err := bg.Complete(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "ok" {
		t.Errorf("got %q, want %q", got, "ok")
	}
	if bg.Spent() == 0 {
		t.Error("expected non-zero spent after a successful call")
	}
}

func TestBudgetGuard_CeilingReached(t *testing.T) {
	p := &mockProvider{
		text:  "ok",
		usage: Usage{InputTokens: 100, OutputTokens: 50, ModelName: "gemini-2.0-flash"},
	}
	// Set ceiling so low it's already exceeded after initialization
	bg := NewBudgetGuard(p, 0.0)

	_, err := bg.Complete(context.Background(), "prompt")
	if err == nil {
		t.Fatal("expected budget exceeded error")
	}
	if !errors.Is(err, ErrBudgetExceeded) {
		t.Errorf("expected ErrBudgetExceeded, got %v", err)
	}
	if p.calls != 0 {
		t.Error("upstream provider should not have been called when budget is exhausted")
	}
}

func TestBudgetGuard_CostAccumulates(t *testing.T) {
	// Model: gemini-2.0-flash, input $0.075/1M, output $0.30/1M
	// 1M input tokens + 1M output tokens = $0.075 + $0.30 = $0.375
	// Budget $0.40 → first call succeeds, second should also succeed, etc.
	p := &mockProvider{
		text:  "ok",
		usage: Usage{InputTokens: 1_000_000, OutputTokens: 1_000_000, ModelName: "gemini-2.0-flash"},
	}
	bg := NewBudgetGuard(p, 0.40)

	// First call: cost $0.375, spent = $0.375, under $0.40 ceiling
	_, err := bg.Complete(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("first call unexpected error: %v", err)
	}

	// Second call: already spent $0.375, cost would add $0.375 more but
	// we check BEFORE calling, and spent ($0.375) < ceiling ($0.40)
	// so the call proceeds and then spent = $0.75.
	_, err = bg.Complete(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("second call unexpected error: %v", err)
	}

	// Third call: spent is $0.75, which exceeds $0.40 ceiling → blocked.
	_, err = bg.Complete(context.Background(), "prompt")
	if !errors.Is(err, ErrBudgetExceeded) {
		t.Errorf("expected ErrBudgetExceeded on third call, got %v", err)
	}
}
