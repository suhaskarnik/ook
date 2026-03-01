## ADDED Requirements

### Requirement: Authenticate with Linkwarden API
The client SHALL authenticate all requests to the Linkwarden REST API using a Bearer token sent in the `Authorization` HTTP header.

#### Scenario: Successful authenticated request
- **WHEN** the client sends any API request with a valid API key configured
- **THEN** the request includes an `Authorization: Bearer <key>` header

#### Scenario: Missing API key
- **WHEN** the client is constructed without an API key
- **THEN** construction returns an error and no client is created

### Requirement: List all bookmarks
The client SHALL retrieve all bookmarks from the Linkwarden instance, returning a slice of internal `Bookmark` domain structs.

#### Scenario: Successful bookmark listing
- **WHEN** `ListBookmarks` is called and the Linkwarden API responds with HTTP 200
- **THEN** the client returns a non-empty slice of `Bookmark` structs with URL, title, tags, collection name, and creation timestamp populated

#### Scenario: Empty bookmark list
- **WHEN** `ListBookmarks` is called and Linkwarden returns HTTP 200 with an empty list
- **THEN** the client returns an empty slice and no error

#### Scenario: API unavailable on list
- **WHEN** `ListBookmarks` is called and the Linkwarden API returns a non-2xx status or connection error
- **THEN** the client returns an error describing the failure and no bookmark data

### Requirement: Fetch single bookmark
The client SHALL retrieve a single bookmark by its Linkwarden ID, returning an internal `Bookmark` domain struct.

#### Scenario: Successful single bookmark fetch
- **WHEN** `GetBookmark` is called with a valid bookmark ID and Linkwarden responds HTTP 200
- **THEN** the client returns a populated `Bookmark` struct matching the requested ID

#### Scenario: Bookmark not found
- **WHEN** `GetBookmark` is called with an ID that does not exist and Linkwarden responds HTTP 404
- **THEN** the client returns an error indicating the bookmark was not found

### Requirement: Update bookmark tags
The client SHALL update the tags on an existing Linkwarden bookmark by its ID.

#### Scenario: Successful tag update
- **WHEN** `UpdateBookmarkTags` is called with a valid bookmark ID and a list of tag names
- **THEN** the client sends a request to Linkwarden and the bookmark's tags are replaced with the provided list

#### Scenario: Tag update on non-existent bookmark
- **WHEN** `UpdateBookmarkTags` is called with an ID that does not exist
- **THEN** the client returns an error indicating the bookmark was not found

#### Scenario: API unavailable on tag update
- **WHEN** `UpdateBookmarkTags` is called and Linkwarden returns a non-2xx status
- **THEN** the client returns an error and does not silently succeed

### Requirement: Paginate bookmark listing
The client SHALL support paginated retrieval of bookmarks so that large libraries do not cause a single oversized request.

#### Scenario: Fetch all bookmarks across pages
- **WHEN** `ListBookmarks` is called and Linkwarden returns paginated results
- **THEN** the client automatically fetches all pages and returns the combined bookmark list

### Requirement: Internal bookmark domain type
The client SHALL map Linkwarden API responses to an internal `Bookmark` struct, decoupling the rest of the codebase from the external API schema.

#### Scenario: Domain type fields populated
- **WHEN** a Linkwarden API link response is mapped to the domain type
- **THEN** the resulting `Bookmark` struct contains: ID, URL, title, description, tags (string slice), collection name, and creation timestamp
