<p align="center">
  <img src="assets/logo.png" alt="Ook logo" width="180" />
</p>

<h1 align="center">Ook</h1>

<p align="center">
  An LLM-powered personal knowledge management assistant for self-hosted <a href="https://linkwarden.app">Linkwarden</a>.
</p>

---

## What is Ook?


**The goal:** Linkwarden aggregates links from RSS feeds and manual saves. Over time, bookmarks pile up untagged and unsummarised. Ook runs as a scheduled agent that automatically:

1. **Tags** bookmarks — calls an LLM with the URL and title, parses a JSON array of tags, and writes them back to Linkwarden.
2. **Summarises** content — *(planned)* generates concise summaries, especially for arXiv papers.

API keys stay out of code. LLM calls prefer free-tier models (Gemini primary, Groq as fallback) with a configurable spend ceiling so nothing accidentally racks up a bill.

**The name:** comes from Terry Pratchett's Discworld series — *Ook* is the only word the Librarian of Unseen University speaks (he was turned into an orang-utan). It felt apt for a tool that quietly organises your library.

---

## Spec-Driven Development with OpenSpec

This project is being built using **OpenSpec**, a lightweight spec-driven development (SDD) workflow assisted by Claude Code.

SDD flips the usual order: before any code is written, a *change* is captured as a set of structured artifacts — a **proposal** (why this change exists), a **design** (decisions made and alternatives rejected), **component specs** (what each new package must do), and a **task list** (the implementation checklist). These live under `openspec/changes/` and are archived once complete.

The discipline matters for an LLM-assisted codebase. LLMs generate plausible code readily, but left unconstrained they meander — redundant abstractions, inconsistent patterns, decisions made by default rather than by intent. Capturing the *why* before the *what* keeps each change coherent and leaves a legible audit trail for anyone reading the repository later.

Completed changes are in `openspec/changes/archive/`. In-flight work is in `openspec/changes/`.

---

## Why Go?

Go is not the obvious choice for an LLM agent — Python has richer tooling and a larger ecosystem in that space. The choice here is deliberate:

- **Concurrency is a first-class primitive.** Goroutines and channels make it straightforward to fan out multiple LLM calls in parallel — useful when processing a backlog of bookmarks.
- **The type system constrains the solution space.** LLM-generated Go code has fewer valid shapes than LLM-generated Python. Strict typing, no implicit conversions, and explicit error handling mean the model is less likely to produce subtly wrong code that still runs.
- **Dependency hygiene.** Go's module system is conservative by default, which fits a project that intentionally avoids unnecessary third-party dependencies (the Groq provider, for example, uses only stdlib `net/http` rather than pulling in an OpenAI client library).
- **Single static binary.** The compiled output drops cleanly into a rootless Docker container with no runtime overhead.

---

## Current State

The project is early-stage. This is an honest summary of what exists today:

| Capability | Status |
|---|---|
| Linkwarden API client (list bookmarks, update tags) | Done |
| LLM provider abstraction (Gemini + Groq) with fallback chain | Done |
| Per-run spend ceiling (`BudgetGuard`) | Done |
| Prompt store (file-based, Go `text/template`) | Done |
| Tagging agent (`tagger`) | Done |
| Structured dual-output logging (`slog`) | Done |
| Docker + `docker-compose` deployment | Done |
| Summarisation agent | Not started |
| Scheduling / cron integration | Not started (external cron is the current approach) |
| Re-tagging already-tagged bookmarks | Not started |

---

## Running the Tagger

### Prerequisites

- Go 1.24+
- A running Linkwarden instance with an API key
- At least one of: a Gemini API key or a Groq API key

### Configuration

Copy `docs/llm_sample.toml` to `llm_conf.toml` and edit the model list and budget ceiling:

```toml
models = ["gemini-2.0-flash", "llama-3.3-70b-versatile"]
budget_usd = 0.00   # 0.00 = free-tier only
```

Create a `.env` file with your secrets:

```
LINKWARDEN_URL=https://your-linkwarden-host
LINKWARDEN_API_KEY=your_linkwarden_key
GEMINI_API_KEY=your_gemini_key
GROQ_API_KEY=your_groq_key
```

### Run locally

```bash
go run ./cmd/tagger/... -env .env -config llm_conf.toml
```

Or via the justfile:

```bash
just run-tagger
```

The `PROMPTS_DIR` environment variable controls where the agent looks for prompt templates (default: `/app/prompts` in the container, `prompts/` locally via `just run-tagger`).

### Run via Docker

```bash
# Create the log directory (once):
mkdir -p ./log && chown 1000:1000 ./log

# Run:
docker compose run --rm tagger
```

For production, trigger it from cron:

```cron
0 3 * * * cd /opt/ook && docker compose run --rm tagger >> /var/log/ook-tagger.log 2>&1
```

### Tests

Unit tests:

```bash
go test ./...
```

Integration tests against a live Linkwarden instance (requires `LINKWARDEN_URL` and `LINKWARDEN_API_KEY` in the environment or `.env`):

```bash
just test-integration
# or
go test -tags integration -v ./src/linkwarden/...
```

---

## Repository Layout

```
cmd/tagger/         # Entry point — wires config, Linkwarden client, LLM chain, agent
src/
  agent/tagger/     # Tagging agent orchestration
  config/           # Config loaders (Linkwarden, LLM, logging)
  linkwarden/       # Linkwarden HTTP client
  llm/              # Provider interface, Gemini, Groq, Chain, BudgetGuard
  logger/           # slog-based dual-output logger
  prompt/           # Prompt file loader and template renderer
prompts/            # Prompt templates (mounted into container at runtime)
docker/             # Dockerfiles
openspec/           # Design artifacts — proposals, specs, task lists, archives
docs/               # Sample config files and documentation
```
