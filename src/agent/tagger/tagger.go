package tagger

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/suhaskarnik/ook/src/linkwarden"
	"github.com/suhaskarnik/ook/src/llm"
	"github.com/suhaskarnik/ook/src/prompt"
)

// taggingPromptData is the data passed to the tagging prompt template.
type taggingPromptData struct {
	URL   string
	Title string
}

// linkwardenClient is the subset of linkwarden.Client methods used by Tagger.
// Defining it as an interface enables testing with a mock.
type linkwardenClient interface {
	ListBookmarks(ctx context.Context) ([]linkwarden.Bookmark, error)
	UpdateBookmarkTags(ctx context.Context, id int64, tags []string) error
}

// Tagger orchestrates the daily tagging workflow: fetches untagged bookmarks
// from Linkwarden, generates tags via an LLM, and writes them back.
type Tagger struct {
	lw     linkwardenClient
	llm    llm.Provider
	prompt *prompt.Store
}

// New constructs a Tagger.
func New(lw linkwardenClient, provider llm.Provider, store *prompt.Store) *Tagger {
	return &Tagger{lw: lw, llm: provider, prompt: store}
}

// Run fetches all bookmarks, skips those that already have tags, and for each
// untagged bookmark requests tags from the LLM and writes them back.
//
// If the LLM provider signals budget exceeded, Run stops processing and logs
// the total processed so far. Other errors per bookmark are logged and
// processing continues.
func (t *Tagger) Run(ctx context.Context) error {
	bookmarks, err := t.lw.ListBookmarks(ctx)
	if err != nil {
		return err
	}

	processed := 0
	for _, b := range bookmarks {
		// Skip bookmarks that already have tags (idempotency).
		if len(b.Tags) > 0 {
			continue
		}

		// Render the tagging prompt.
		promptText, err := t.prompt.Render("tagging", taggingPromptData{
			URL:   b.URL,
			Title: b.Title,
		})
		if err != nil {
			slog.Error("tagger: rendering prompt", "bookmark_id", b.ID, "err", err)
			continue
		}

		// Call the LLM.
		rawResponse, err := t.llm.Complete(ctx, promptText)
		if err != nil {
			if errors.Is(err, llm.ErrBudgetExceeded) {
				slog.Info("tagger: budget ceiling reached", "processed", processed)
				return nil
			}
			slog.Error("tagger: LLM error", "bookmark_id", b.ID, "url", b.URL, "err", err)
			continue
		}

		// Parse JSON array response.
		var tags []string
		if err := json.Unmarshal([]byte(rawResponse), &tags); err != nil {
			slog.Error("tagger: invalid JSON from LLM",
				"bookmark_id", b.ID, "url", b.URL, "err", err, "response", rawResponse)
			continue
		}

		// Write tags back to Linkwarden.
		if err := t.lw.UpdateBookmarkTags(ctx, b.ID, tags); err != nil {
			slog.Error("tagger: updating tags", "bookmark_id", b.ID, "err", err)
			continue
		}

		slog.Info("tagger: tagged bookmark", "bookmark_id", b.ID, "url", b.URL, "tags", tags)
		processed++
	}

	slog.Info("tagger: run complete", "tagged", processed)
	return nil
}
