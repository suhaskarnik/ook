//go:build integration

package linkwarden

import (
	"context"
	"os"
	"testing"

	"github.com/suhaskarnik/ook/src/config"
)

func integrationClient(t *testing.T) *Client {
	t.Helper()
	baseURL := os.Getenv("LINKWARDEN_URL")
	apiKey := os.Getenv("LINKWARDEN_API_KEY")
	if baseURL == "" || apiKey == "" {
		t.Skip("set LINKWARDEN_URL and LINKWARDEN_API_KEY to run integration tests")
	}
	cfg := config.LinkwardenConfig{BaseURL: baseURL, APIKey: apiKey}
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestIntegration_ListBookmarks(t *testing.T) {
	c := integrationClient(t)
	bookmarks, err := c.ListBookmarks(context.Background())
	if err != nil {
		t.Fatalf("ListBookmarks: %v", err)
	}
	t.Logf("fetched %d bookmarks", len(bookmarks))
	for _, b := range bookmarks {
		t.Logf("  [%d] %s — %s (tags: %v)", b.ID, b.Title, b.URL, b.Tags)
	}
}

func TestIntegration_GetBookmark(t *testing.T) {
	c := integrationClient(t)
	bookmarks, err := c.ListBookmarks(context.Background())
	if err != nil {
		t.Fatalf("ListBookmarks: %v", err)
	}
	if len(bookmarks) == 0 {
		t.Skip("no bookmarks in Linkwarden instance; skipping GetBookmark test")
	}
	first := bookmarks[0]
	bm, err := c.GetBookmark(context.Background(), first.ID)
	if err != nil {
		t.Fatalf("GetBookmark(%d): %v", first.ID, err)
	}
	if bm.ID != first.ID {
		t.Errorf("ID = %d, want %d", bm.ID, first.ID)
	}
	t.Logf("GetBookmark OK: [%d] %s — %s", bm.ID, bm.Title, bm.URL)
}
