## Context

Bookmarks accumulate in Linkwarden without categorization. The existing codebase has a Linkwarden client (`src/linkwarden`) and config loader (`src/config`). There is no LLM integration yet. The agent must run as a daily batch job in a Docker container, calling external LLM APIs with cost awareness.

Key constraints:
- Gemini free tier is primary; Grok is the fallback when Gemini quota is exhausted
- API keys must never appear in code or config files — injected via environment at runtime
- No persistent process; container starts, runs, exits

## Goals / Non-Goals

**Goals:**
- Introduce a minimal LLM provider abstraction usable by future agents (summarizer, etc.)
- Implement a daily tagging agent that auto-tags untagged Linkwarden bookmarks
- Track LLM spend per run and abort if a configurable budget ceiling is exceeded
- Keep the agent idempotent: skip bookmarks that already have tags

**Non-Goals:**
- Re-tagging already-tagged bookmarks (no `--force` flag in this change)
- Summarization (separate future agent)
- Annotation boundary enforcement (not needed for tag writes)
- Streaming LLM responses

## Decisions

### 1. LLM Provider Interface: Minimal `Complete` Method

The `Provider` interface exposes a single method:
```go
type Provider interface {
    Complete(ctx context.Context, prompt string) (string, error)
}
```

**Rationale**: Tagging (and future summarization) only needs prompt-in / text-out. A richer interface (streaming, token introspection) adds complexity with no current benefit.

**Alternative considered**: `GenerateContent` with structured request/response — rejected; each provider SDK has its own type system, making a unified struct impractical.

### 2. Fallback Chain as a Composite Provider

A `Chain` type holds an ordered slice of `Provider` values and tries each in sequence, advancing on error:
```go
type Chain struct { providers []Provider }
```
If all providers fail, it returns the last error.

**Rationale**: Quota exhaustion surfaces as an API error. The chain delegates retry-on-error responsibility to the consumer. No provider-specific retry logic is needed inside each implementation.

**Alternative considered**: Retry within a single provider — doesn't address quota exhaustion, which is a permanent failure for the billing period.

### 3. Gemini via Official Go SDK

Use `google.golang.org/genai` for Gemini calls.

**Rationale**: The official SDK handles auth, request encoding, and API versioning. Gemini's REST API shape changes between model generations; the SDK insulates us from that.

**Alternative considered**: Raw `net/http` — requires manual handling of auth headers and response schemas; fragile across model versions.

### 4. Groq via Raw HTTP (OpenAI-Compatible Endpoint)

Groq exposes an OpenAI-compatible `/v1/chat/completions` endpoint at `api.groq.com`. Implement with stdlib `net/http`.

**Rationale**: The request/response schema is trivial (`messages` array in, `choices[0].message.content` out). Adding `sashabaranov/go-openai` for this would be a large dependency for a small payoff. The user selects which Groq model(s) to use via `llm.toml`; the provider passes the model name through without hardcoding it.

**Alternative considered**: `go-openai` client library — rejected to minimize the dependency footprint.

### 5. Budget Ceiling: Per-Run Token Accumulation

Each provider implementation reports estimated token counts from the API response. A `BudgetGuard` wraps the chain and maintains a running cost total per process invocation. Before each LLM call it checks whether the ceiling would be exceeded; if so, it returns an error without making the call.

Token-to-dollar rates are hardcoded constants per model (simple table). Ceiling is read from config (see §6).

**Rationale**: Simple enough for a personal tool. No persistent state needed — a single run processes a bounded number of bookmarks.

**Alternative considered**: External rate-limiting service — overkill; this is a single-process batch job.

### 6. LLM Config: API Keys via Env, Model List via TOML File

- API keys: `GEMINI_API_KEY`, `GROQ_API_KEY` — loaded from environment (consistent with existing `src/config` pattern; can be sourced from Docker secrets via env-file)
- Model priority sequence and budget ceiling: a TOML file at a fixed path `/app/config/llm.toml`, mounted into the container

Example `llm.toml`:
```toml
models = ["gemini-2.0-flash", "llama-3.3-70b-versatile"]
budget_usd = 1.00
```

**Rationale**: The requirements specify a "config file listing models to be used in order". TOML is consistent with the project's existing config file format. It is more readable than a comma-separated env var for an ordered list, and lets operators change the sequence without touching the environment.

**Alternative considered**: All-env-var config — env vars are fine for scalar secrets but awkward for ordered lists.

### 7. Tag Response Format: JSON Array

The tagging prompt instructs the LLM to respond with a JSON array of lowercase strings only:
```json
["machine-learning", "arxiv", "transformers"]
```
The agent parses this with `encoding/json`. If parsing fails, the bookmark is skipped and the error is logged.

**Rationale**: JSON is unambiguous. Newline-separated tags are fragile if the model adds explanatory prose.

**Alternative considered**: Comma-separated string — ambiguous when tag names contain commas.

### 8. Prompt Store: Files + `text/template`

Prompts live as `.md` files under `/app/prompts/` (fixed container mount). `prompt.Store` loads a named file and renders it using `text/template` with a caller-provided data struct.

**Rationale**: Storing prompts as files lets operators tune prompt wording without rebuilding the binary. Go's `text/template` handles variable substitution without an additional dependency.

### 9. Package Layout

```
src/
  llm/
    provider.go     # Provider interface, Chain, BudgetGuard
    gemini.go       # Gemini implementation
    groq.go         # Groq implementation
  config/
    llm.go          # Load LLM YAML config + API key env vars
  prompt/
    store.go        # Prompt file loader + template renderer
  agent/
    tagger/
      tagger.go     # Tagging agent orchestration
cmd/
  tagger/
    main.go         # Entry point; wires config → client → provider chain → agent
```

## Risks / Trade-offs

- **LLM token cost estimates are approximate** → The budget ceiling is a soft guard, not a hard financial limit. Operators should also set API-level spend caps with each provider. Mitigation: log estimated cost after each call.
- **Grok API schema may drift** → If xAI changes the OpenAI-compatible endpoint, the raw HTTP implementation breaks silently. Mitigation: integration test against a recorded fixture; alert on unexpected response shape.
- **Tag quality depends on prompt** → Poor prompts produce useless tags. Mitigation: prompt is a mounted file — operators can iterate without rebuilding.
- **Gemini SDK version churn** → `google.golang.org/genai` is still maturing. Mitigation: pin the SDK version in `go.mod`; review on upgrade.
- **Idempotency assumes tags = "already processed"** → If Linkwarden pre-populates tags from the RSS feed metadata, those bookmarks will be skipped. This is acceptable for now; re-tagging can be added later.
