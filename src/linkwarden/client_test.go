package linkwarden

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/suhaskarnik/ook/src/config"
)

func newTestClient(t *testing.T, baseURL string) *Client {
	t.Helper()
	cfg := config.LinkwardenConfig{BaseURL: baseURL, APIKey: "test-key"}
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// --- NewClient ---

func TestNewClient_EmptyAPIKey(t *testing.T) {
	cfg := config.LinkwardenConfig{BaseURL: "https://example.com", APIKey: ""}
	_, err := NewClient(cfg)
	if err == nil {
		t.Fatal("expected error for empty API key, got nil")
	}
}

// --- ListBookmarks ---

func TestListBookmarks_Success(t *testing.T) {
	createdAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		resp := APIListResponse{
			Response: []APILink{
				{
					ID: 1, URL: "https://a.com", Name: "A",
					Tags:       []APITag{{Name: "tag1"}},
					Collection: APICollection{Name: "Col"},
					CreatedAt:  createdAt,
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	bookmarks, err := c.ListBookmarks(context.Background())
	if err != nil {
		t.Fatalf("ListBookmarks: %v", err)
	}
	if len(bookmarks) != 1 {
		t.Fatalf("got %d bookmarks, want 1", len(bookmarks))
	}
	if bookmarks[0].URL != "https://a.com" {
		t.Errorf("URL = %q, want %q", bookmarks[0].URL, "https://a.com")
	}
}

func TestListBookmarks_Empty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(APIListResponse{Response: []APILink{}})
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	bookmarks, err := c.ListBookmarks(context.Background())
	if err != nil {
		t.Fatalf("ListBookmarks: %v", err)
	}
	if len(bookmarks) != 0 {
		t.Errorf("got %d bookmarks, want 0", len(bookmarks))
	}
}

func TestListBookmarks_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	_, err := c.ListBookmarks(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestListBookmarks_Pagination(t *testing.T) {
	// Serve 100 items on page 1 and 3 items on page 2 to verify merging.
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		page := r.URL.Query().Get("page")

		var links []APILink
		if page == "1" {
			links = make([]APILink, defaultPageSize)
			for i := range links {
				links[i] = APILink{ID: int64(i + 1), URL: fmt.Sprintf("https://example.com/%d", i+1)}
			}
		} else {
			links = []APILink{
				{ID: 101, URL: "https://example.com/101"},
				{ID: 102, URL: "https://example.com/102"},
				{ID: 103, URL: "https://example.com/103"},
			}
		}
		json.NewEncoder(w).Encode(APIListResponse{Response: links})
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	bookmarks, err := c.ListBookmarks(context.Background())
	if err != nil {
		t.Fatalf("ListBookmarks: %v", err)
	}
	if callCount != 2 {
		t.Errorf("expected 2 API calls for pagination, got %d", callCount)
	}
	if len(bookmarks) != defaultPageSize+3 {
		t.Errorf("got %d bookmarks, want %d", len(bookmarks), defaultPageSize+3)
	}
}

// --- GetBookmark ---

func TestGetBookmark_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := struct {
			Response APILink `json:"response"`
		}{Response: APILink{ID: 99, URL: "https://example.com/99", Name: "Ninety-nine"}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	bm, err := c.GetBookmark(context.Background(), 99)
	if err != nil {
		t.Fatalf("GetBookmark: %v", err)
	}
	if bm.ID != 99 {
		t.Errorf("ID = %d, want 99", bm.ID)
	}
}

func TestGetBookmark_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	_, err := c.GetBookmark(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestGetBookmark_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "server error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	_, err := c.GetBookmark(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// --- UpdateBookmarkTags ---

func TestUpdateBookmarkTags_Success(t *testing.T) {
	var receivedTags []APITag
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			Tags []APITag `json:"tags"`
		}
		json.NewDecoder(r.Body).Decode(&payload)
		receivedTags = payload.Tags
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(struct {
			Response APILink `json:"response"`
		}{})
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	err := c.UpdateBookmarkTags(context.Background(), 5, []string{"go", "llm"})
	if err != nil {
		t.Fatalf("UpdateBookmarkTags: %v", err)
	}
	if len(receivedTags) != 2 || receivedTags[0].Name != "go" || receivedTags[1].Name != "llm" {
		t.Errorf("received tags = %v, want [{go} {llm}]", receivedTags)
	}
}

func TestUpdateBookmarkTags_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	err := c.UpdateBookmarkTags(context.Background(), 9999, []string{"tag"})
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestUpdateBookmarkTags_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "server error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	err := c.UpdateBookmarkTags(context.Background(), 1, []string{"x"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
