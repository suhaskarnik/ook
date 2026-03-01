package linkwarden

import "time"

// Bookmark is the internal domain type for a Linkwarden bookmark.
// It decouples the rest of the codebase from the Linkwarden API response shape.
type Bookmark struct {
	ID          int64
	URL         string
	Title       string
	Description string
	Tags        []string
	Collection  string
	CreatedAt   time.Time
}

// Tag is used within Bookmark to represent a single tag value.
type Tag struct {
	Name string
}
