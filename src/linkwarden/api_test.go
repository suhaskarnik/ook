package linkwarden

import (
	"testing"
	"time"
)

func TestMapAPILinkToBookmark(t *testing.T) {
	createdAt := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	link := APILink{
		ID:          42,
		URL:         "https://example.com/article",
		Name:        "Example Article",
		Description: "A great article",
		Tags: []APITag{
			{ID: 1, Name: "go"},
			{ID: 2, Name: "programming"},
		},
		Collection: APICollection{ID: 7, Name: "Tech"},
		CreatedAt:  createdAt,
	}

	bm := mapAPILinkToBookmark(link)

	if bm.ID != 42 {
		t.Errorf("ID = %d, want 42", bm.ID)
	}
	if bm.URL != "https://example.com/article" {
		t.Errorf("URL = %q, want %q", bm.URL, "https://example.com/article")
	}
	if bm.Title != "Example Article" {
		t.Errorf("Title = %q, want %q", bm.Title, "Example Article")
	}
	if bm.Description != "A great article" {
		t.Errorf("Description = %q, want %q", bm.Description, "A great article")
	}
	if len(bm.Tags) != 2 || bm.Tags[0] != "go" || bm.Tags[1] != "programming" {
		t.Errorf("Tags = %v, want [go programming]", bm.Tags)
	}
	if bm.Collection != "Tech" {
		t.Errorf("Collection = %q, want %q", bm.Collection, "Tech")
	}
	if !bm.CreatedAt.Equal(createdAt) {
		t.Errorf("CreatedAt = %v, want %v", bm.CreatedAt, createdAt)
	}
}
