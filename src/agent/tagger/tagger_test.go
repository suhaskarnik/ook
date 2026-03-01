package tagger

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/suhaskarnik/ook/src/linkwarden"
	"github.com/suhaskarnik/ook/src/llm"
	"github.com/suhaskarnik/ook/src/prompt"
)

// mockLW is a test double for linkwardenClient.
type mockLW struct {
	bookmarks []linkwarden.Bookmark
	listErr   error
	tagCalls  map[int64][]string
	tagErr    error
}

func newMockLW(bookmarks []linkwarden.Bookmark) *mockLW {
	return &mockLW{bookmarks: bookmarks, tagCalls: make(map[int64][]string)}
}

func (m *mockLW) ListBookmarks(_ context.Context) ([]linkwarden.Bookmark, error) {
	return m.bookmarks, m.listErr
}

func (m *mockLW) UpdateBookmarkTags(_ context.Context, id int64, tags []string) error {
	if m.tagErr != nil {
		return m.tagErr
	}
	m.tagCalls[id] = tags
	return nil
}

// mockProvider is a test double for llm.Provider that always returns the
// same response/error.
type mockProvider struct {
	response string
	err      error
	calls    int
}

func (m *mockProvider) Complete(_ context.Context, _ string) (string, error) {
	m.calls++
	return m.response, m.err
}

// funcProvider is a test double for llm.Provider backed by a function,
// allowing per-call responses.
type funcProvider struct {
	fn func() (string, error)
}

func (f *funcProvider) Complete(_ context.Context, _ string) (string, error) {
	return f.fn()
}

// newTestStore creates a temporary prompt store with a simple tagging prompt.
func newTestStore(t *testing.T) *prompt.Store {
	t.Helper()
	dir := t.TempDir()
	content := `Tag {{.URL}} titled {{.Title}}`
	if err := os.WriteFile(filepath.Join(dir, "tagging.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("writing tagging prompt: %v", err)
	}
	return prompt.NewStore(dir)
}

func TestTagger_NormalRun(t *testing.T) {
	bookmarks := []linkwarden.Bookmark{
		{ID: 1, URL: "https://a.com", Title: "A"},
		{ID: 2, URL: "https://b.com", Title: "B"},
	}
	lw := newMockLW(bookmarks)
	p := &mockProvider{response: `["go","testing"]`}
	store := newTestStore(t)

	tgr := New(lw, p, store)
	if err := tgr.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.calls != 2 {
		t.Errorf("expected 2 LLM calls, got %d", p.calls)
	}
	if len(lw.tagCalls) != 2 {
		t.Errorf("expected 2 tag updates, got %d", len(lw.tagCalls))
	}
}

func TestTagger_AlreadyTaggedSkipped(t *testing.T) {
	bookmarks := []linkwarden.Bookmark{
		{ID: 1, URL: "https://a.com", Title: "A", Tags: []string{"existing"}},
		{ID: 2, URL: "https://b.com", Title: "B"},
	}
	lw := newMockLW(bookmarks)
	p := &mockProvider{response: `["new"]`}
	store := newTestStore(t)

	tgr := New(lw, p, store)
	if err := tgr.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.calls != 1 {
		t.Errorf("expected 1 LLM call (tagged bookmark skipped), got %d", p.calls)
	}
	if _, ok := lw.tagCalls[1]; ok {
		t.Error("tagged bookmark should not have been updated")
	}
	if _, ok := lw.tagCalls[2]; !ok {
		t.Error("untagged bookmark should have been updated")
	}
}

func TestTagger_InvalidJSONFromLLM(t *testing.T) {
	bookmarks := []linkwarden.Bookmark{
		{ID: 1, URL: "https://a.com", Title: "A"},
	}
	lw := newMockLW(bookmarks)
	p := &mockProvider{response: "not valid json"}
	store := newTestStore(t)

	tgr := New(lw, p, store)
	// Should not return error — log and continue.
	if err := tgr.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lw.tagCalls) != 0 {
		t.Error("no tags should have been written for invalid JSON response")
	}
}

func TestTagger_ProviderError_ContinuesNext(t *testing.T) {
	bookmarks := []linkwarden.Bookmark{
		{ID: 1, URL: "https://a.com", Title: "A"},
		{ID: 2, URL: "https://b.com", Title: "B"},
	}
	lw := newMockLW(bookmarks)
	store := newTestStore(t)

	// First call fails, second succeeds.
	responses := []struct {
		text string
		err  error
	}{
		{err: errors.New("transient error")},
		{text: `["ok"]`},
	}
	idx := 0
	p := &funcProvider{fn: func() (string, error) {
		if idx >= len(responses) {
			return "", errors.New("too many calls")
		}
		r := responses[idx]
		idx++
		return r.text, r.err
	}}

	tgr := New(lw, p, store)
	if err := tgr.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Bookmark 1 failed → not tagged; bookmark 2 succeeded → tagged.
	if _, ok := lw.tagCalls[1]; ok {
		t.Error("bookmark 1 should not have been tagged (provider error)")
	}
	if _, ok := lw.tagCalls[2]; !ok {
		t.Error("bookmark 2 should have been tagged after bookmark 1 error")
	}
}

func TestTagger_BudgetAbort(t *testing.T) {
	bookmarks := []linkwarden.Bookmark{
		{ID: 1, URL: "https://a.com", Title: "A"},
		{ID: 2, URL: "https://b.com", Title: "B"},
	}
	lw := newMockLW(bookmarks)
	// Budget exceeded on first call.
	p := &mockProvider{err: fmt.Errorf("%w: $0.001 of $0.000", llm.ErrBudgetExceeded)}
	store := newTestStore(t)

	tgr := New(lw, p, store)
	// Budget abort should return nil (graceful stop).
	if err := tgr.Run(context.Background()); err != nil {
		t.Fatalf("expected nil error on budget abort, got: %v", err)
	}
	if len(lw.tagCalls) != 0 {
		t.Error("no tags should have been written when budget is exceeded on first call")
	}
}

func TestTagger_UpdateTagsError_ContinuesNext(t *testing.T) {
	bookmarks := []linkwarden.Bookmark{
		{ID: 1, URL: "https://a.com", Title: "A"},
		{ID: 2, URL: "https://b.com", Title: "B"},
	}
	lw := newMockLW(bookmarks)
	lw.tagErr = errors.New("API error")
	p := &mockProvider{response: `["tag"]`}
	store := newTestStore(t)

	tgr := New(lw, p, store)
	// UpdateBookmarkTags errors should not stop the run.
	if err := tgr.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// p.calls == 2 means we tried both bookmarks despite tag update errors.
	if p.calls != 2 {
		t.Errorf("expected 2 LLM calls, got %d", p.calls)
	}
}
