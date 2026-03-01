## 1. Project Structure

- [x] 1.1 Initialize Go module at repo root (`go mod init`) with appropriate module path
- [x] 1.2 Create `src/linkwarden/` package directory structure
- [x] 1.3 Create `src/config/` package directory for configuration loading

## 2. Configuration

- [x] 2.1 Define `LinkwardenConfig` struct with `BaseURL` and `APIKey` fields
- [x] 2.2 Implement `LoadLinkwardenConfig()` that reads `LINKWARDEN_URL` and `LINKWARDEN_API_KEY` from environment
- [x] 2.3 Validate that `LINKWARDEN_URL` is a non-empty valid HTTP/HTTPS URL on load
- [x] 2.4 Validate that `LINKWARDEN_API_KEY` is non-empty on load
- [x] 2.5 Return combined error listing all missing/invalid variables if validation fails
- [x] 2.6 Write unit tests for config loading (valid config, missing URL, missing key, invalid URL, both missing)

## 3. Domain Types

- [x] 3.1 Define internal `Bookmark` struct with fields: ID, URL, Title, Description, Tags ([]string), Collection, CreatedAt
- [x] 3.2 Define internal `Tag` struct used within `Bookmark`
- [x] 3.3 Define Linkwarden API response structs (`APILink`, `APITag`, `APICollection`, `APIListResponse`) in a separate `api.go` file
- [x] 3.4 Implement `mapAPILinkToBookmark()` mapping function from API response to domain type

## 4. HTTP Client

- [x] 4.1 Define `Client` struct holding `http.Client`, base URL, and API key
- [x] 4.2 Implement `NewClient(cfg LinkwardenConfig) (*Client, error)` — return error if API key is empty
- [x] 4.3 Implement internal `doRequest()` helper that sets `Authorization: Bearer` header on all requests
- [x] 4.4 Implement `ListBookmarks(ctx context.Context) ([]Bookmark, error)` — fetches all pages
- [x] 4.5 Implement pagination loop in `ListBookmarks` (increment page until response is empty or fewer than page size)
- [x] 4.6 Implement `GetBookmark(ctx context.Context, id int64) (Bookmark, error)`
- [x] 4.7 Implement `UpdateBookmarkTags(ctx context.Context, id int64, tags []string) error`
- [x] 4.8 Return descriptive errors on non-2xx HTTP responses (include status code and response body excerpt)

## 5. Tests

- [x] 5.1 Write unit tests for `mapAPILinkToBookmark()` covering all domain fields
- [x] 5.2 Write `Client` tests using `httptest.NewServer` for `ListBookmarks` — success, empty list, API error
- [x] 5.3 Write `Client` tests for `GetBookmark` — success, 404, API error
- [x] 5.4 Write `Client` tests for `UpdateBookmarkTags` — success, 404, API error
- [x] 5.5 Write `Client` test for pagination in `ListBookmarks` — verify multiple pages are fetched and merged
- [x] 5.6 Write test for `NewClient` with empty API key returns error

## 6. Verification

- [x] 6.1 Run `go build ./...` and confirm no compilation errors
- [x] 6.2 Run `go test ./...` and confirm all tests pass
- [x] 6.3 Run `go vet ./...` and confirm no issues
- [x] 6.4 Confirm no secrets or credentials appear in any committed file
