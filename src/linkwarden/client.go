package linkwarden

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/suhaskarnik/ook/src/config"
)

const defaultPageSize = 100

// Client is an authenticated HTTP client for the Linkwarden REST API.
type Client struct {
	http    *http.Client
	baseURL string
	apiKey  string
}

// NewClient constructs a Client from the provided configuration.
// Returns an error if the API key is empty.
func NewClient(cfg config.LinkwardenConfig) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("linkwarden: API key must not be empty")
	}
	return &Client{
		http:    &http.Client{},
		baseURL: cfg.BaseURL,
		apiKey:  cfg.APIKey,
	}, nil
}

// doRequest executes an HTTP request, injecting the Bearer auth header.
// It returns an error for any non-2xx response, including the status code and
// an excerpt of the response body.
func (c *Client) doRequest(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("linkwarden: request failed: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("linkwarden: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	return resp, nil
}

// ListBookmarks fetches all bookmarks from Linkwarden, following pagination
// until all pages have been retrieved.
func (c *Client) ListBookmarks(ctx context.Context) ([]Bookmark, error) {
	var all []Bookmark
	page := 1

	for {
		params := url.Values{}
		params.Set("page", strconv.Itoa(page))
		params.Set("limit", strconv.Itoa(defaultPageSize))

		reqURL := fmt.Sprintf("%s/api/v1/links?%s", c.baseURL, params.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("linkwarden: building request: %w", err)
		}

		resp, err := c.doRequest(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		var apiResp APIListResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			return nil, fmt.Errorf("linkwarden: decoding response: %w", err)
		}

		for _, link := range apiResp.Response {
			all = append(all, mapAPILinkToBookmark(link))
		}

		if len(apiResp.Response) < defaultPageSize {
			break
		}
		page++
	}

	if all == nil {
		all = []Bookmark{}
	}
	return all, nil
}

// GetBookmark fetches a single bookmark by its Linkwarden ID.
func (c *Client) GetBookmark(ctx context.Context, id int64) (Bookmark, error) {
	reqURL := fmt.Sprintf("%s/api/v1/links/%d", c.baseURL, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return Bookmark{}, fmt.Errorf("linkwarden: building request: %w", err)
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return Bookmark{}, err
	}
	defer resp.Body.Close()

	var apiResp struct {
		Response APILink `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return Bookmark{}, fmt.Errorf("linkwarden: decoding response: %w", err)
	}

	return mapAPILinkToBookmark(apiResp.Response), nil
}

// UpdateBookmarkTags replaces the tags on a Linkwarden bookmark with the
// provided list of tag names.
func (c *Client) UpdateBookmarkTags(ctx context.Context, id int64, tags []string) error {
	apiTags := make([]APITag, len(tags))
	for i, name := range tags {
		apiTags[i] = APITag{Name: name}
	}

	payload := struct {
		Tags []APITag `json:"tags"`
	}{Tags: apiTags}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("linkwarden: marshaling request: %w", err)
	}

	reqURL := fmt.Sprintf("%s/api/v1/links/%d", c.baseURL, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, reqURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("linkwarden: building request: %w", err)
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
