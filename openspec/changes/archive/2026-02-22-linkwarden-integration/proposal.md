## Why

OOK needs to fetch bookmarks and their content from a self-hosted Linkwarden instance in order to run LLM-based tagging, categorization, and summarization agents. Without a Linkwarden API client, no content can flow into the pipeline.

## What Changes

- New HTTP client for the Linkwarden REST API, authenticated via API key
- Ability to list and fetch bookmarks (with metadata: URL, title, tags, collection, dates)
- Ability to update bookmark tags on Linkwarden after agent processing
- Internal domain types for Linkwarden bookmarks mapped from API responses
- Configuration support for Linkwarden base URL and API key (injected at runtime)

## Capabilities

### New Capabilities

- `linkwarden-client`: HTTP client for authenticating with and querying the Linkwarden REST API (list bookmarks, fetch bookmark details, update tags)
- `linkwarden-config`: Runtime configuration for Linkwarden connection (base URL, API key), loaded from environment variables or config file

### Modified Capabilities

<!-- None - no existing specs yet -->

## Impact

- Introduces new Go packages under `src/` for Linkwarden API interaction
- Requires Linkwarden API key secret to be injected at container runtime
- No database schema changes in this change (storage is handled downstream)
- No LLM provider dependencies in this change
