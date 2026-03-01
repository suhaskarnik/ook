package linkwarden

import "time"

// APITag is the raw tag shape returned by the Linkwarden API.
type APITag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// APICollection is the raw collection shape returned by the Linkwarden API.
type APICollection struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// APILink is the raw bookmark/link shape returned by the Linkwarden API.
type APILink struct {
	ID          int64         `json:"id"`
	URL         string        `json:"url"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Tags        []APITag      `json:"tags"`
	Collection  APICollection `json:"collection"`
	CreatedAt   time.Time     `json:"createdAt"`
}

// APIListResponse is the paginated list response from GET /api/v1/links.
type APIListResponse struct {
	Response []APILink `json:"response"`
}

// mapAPILinkToBookmark converts a raw API link to the internal Bookmark domain type.
func mapAPILinkToBookmark(link APILink) Bookmark {
	tags := make([]string, len(link.Tags))
	for i, t := range link.Tags {
		tags[i] = t.Name
	}
	return Bookmark{
		ID:          link.ID,
		URL:         link.URL,
		Title:       link.Name,
		Description: link.Description,
		Tags:        tags,
		Collection:  link.Collection.Name,
		CreatedAt:   link.CreatedAt,
	}
}
