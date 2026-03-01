## Context

OOK needs to pull bookmark data from a self-hosted Linkwarden instance to feed its LLM pipeline. Linkwarden exposes a REST API authenticated with an API key (Bearer token). The integration runs as a scheduled batch job — no continuous polling, no rate limiting concerns. The Linkwarden URL and API key are secrets injected at container runtime.

Currently there is no Linkwarden client code in the project. This design covers the HTTP client and configuration layers only; LLM agents and storage are out of scope for this change.

## Goals / Non-Goals

**Goals:**

- Implement an authenticated Go HTTP client for the Linkwarden REST API
- Support listing all bookmarks and fetching individual bookmark details
- Support updating bookmark tags on Linkwarden after agent processing
- Provide internal domain types (anti-corruption layer) decoupled from raw API shapes
- Load Linkwarden connection config (URL, API key) from environment variables at runtime

**Non-Goals:**

- LLM-based tagging, categorization, or summarization logic
- Database storage or markdown file output
- Scheduling / cron infrastructure
- Linkwarden collection or user management operations
- Retry logic or circuit breakers (exit early if API is down per requirements)

## Decisions

### Standard library HTTP client (no third-party HTTP framework)

`net/http` from the Go standard library is sufficient for REST calls against a single self-hosted API. Introducing an HTTP client library (e.g., resty, go-resty) adds a dependency with no material benefit given the simple, non-concurrent access pattern.

**Alternative considered**: `github.com/go-resty/resty` — rejected; adds dependency weight and its convenience features (chaining, automatic retries) are not needed here.

### Anti-corruption layer: separate API response types from domain types

The Linkwarden API response schema could change across versions. By defining internal `Bookmark` domain structs separate from `api.Link` (raw JSON structs), the rest of the codebase is insulated from upstream API changes. Mapping happens in the client layer.

**Alternative considered**: Use Linkwarden API structs directly — rejected; couples all downstream code to the external API shape.

### Environment variable configuration (12-factor)

Linkwarden URL and API key are loaded from environment variables (`LINKWARDEN_URL`, `LINKWARDEN_API_KEY`). This aligns with the project's requirement that all secrets be injected at runtime and never committed to code.

**Alternative considered**: Config file with secrets — rejected; env vars are simpler for containerized deployments and the project already mandates runtime secret injection.

### Fail-fast on Linkwarden unavailability

Per the requirements, if the Linkwarden API is down, the process exits early rather than queuing or retrying. The client returns an error immediately on non-2xx responses; callers are responsible for propagating this as a fatal condition.

**Alternative considered**: Retry with exponential backoff — rejected; the requirements explicitly state to exit early if LW is down.

## Risks / Trade-offs

- **Linkwarden API shape drift** → API response structs are kept isolated in a single file; changes require only updating the mapping layer.
- **No pagination handling initially** → If the bookmark count grows large, listing all at once could be slow. The client design should support pagination parameters even if not fully exploited in the first iteration.
- **API key in environment** → Standard container secret injection; no additional risk beyond what the deployment model already accepts.

## Open Questions

- Does Linkwarden's API paginate `/api/v1/links`? If so, what is the page size default? (Verify against local instance during implementation.)
- Should the client expose collection-filtered listing (fetch only from specific collections) or always fetch all? For now, fetch all and let agents filter.
