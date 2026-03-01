# OOK Design

Settled design decisions, derived from requirements exploration. See `REQUIREMENTS.md` for the original requirements and higher-level design decisions.

## Binary & Entry Point

- Single binary: `ook`
- Subcommands: `ook tag` and `ook summarize`
- Scheduled separately via two systemd timers, each invoking the same binary with a different subcommand
- Config file location: CLI flag `--config`, default `/etc/ook/config.toml`

## Configuration

Format: TOML.

```toml
[llm]
budget_ceiling_tokens = 100000

[[llm.providers]]
provider = "gemini"
model    = "gemini-2.0-flash"

[[llm.providers]]
provider = "groq"
model    = "llama-3.3-70b-versatile"

[[llm.providers]]
provider = "groq"
model    = "mixtral-8x7b-32768"

[linkwarden]
url = "https://linkwarden.example.com"

[db]
# connection string injected via DATABASE_URL env var

[logging]
file = "/var/log/ook/ook.log"
```

Secrets are never in the config file. All secrets are injected as environment variables at runtime:

| Secret | Env var |
|---|---|
| Gemini API key | `GEMINI_API_KEY` |
| Groq API key | `GROQ_API_KEY` |
| PostgreSQL connection string | `DATABASE_URL` |
| Linkwarden API token | `LINKWARDEN_API_TOKEN` |

## LLM Infrastructure

### Package Layout

```
internal/
├── llm/
│   ├── provider.go       ← Provider interface + Response type
│   ├── chain.go          ← fallback chain logic + budget ceiling
│   ├── gemini/
│   │   └── gemini.go     ← Gemini implementation (google/generative-ai-go)
│   └── groq/
│       └── groq.go       ← Groq implementation (openai-go, Groq base URL)
├── prompt/
│   └── prompt.go         ← load embedded markdown, render Go templates
├── config/
│   └── config.go         ← parse TOML config file
└── ...
```

### Provider Interface

```go
type Provider interface {
    Complete(ctx context.Context, prompt string) (Response, error)
}

type Response struct {
    Text         string
    InputTokens  int
    OutputTokens int
    Provider     string // "gemini", "groq"
    Model        string // e.g. "gemini-2.0-flash"
}
```

Both `gemini.Client` and `groq.Client` implement `Provider`. The chain itself also implements `Provider`, so callers treat it as a single provider.

Constructor shape:
```go
gemini.New(apiKey, model string) llm.Provider
groq.New(apiKey, model string)   llm.Provider
```

### Fallback Chain

Providers are tried in the order listed in config. On any error:

- **401 / 403 (auth failure)**: fail fast, log the error, do not fall back. A bad API key will not succeed on retry and masking it causes confusing failures.
- **Any other error**: log it, try the next provider in the chain.
- **All providers exhausted**: return error, abort the current run.

No provider-specific retry strategies. Keep it simple.

### Budget Ceiling

- Tracked per-run, in memory (no DB persistence needed).
- The chain accumulates `InputTokens + OutputTokens` across all calls in a run.
- When the ceiling is reached: finish the current item being processed, then stop. Do not start processing new items.
- Budget ceiling is a safety net against runaway bugs, not a billing control (all providers are free tier).

### Go SDKs

| Provider | SDK |
|---|---|
| Gemini | `google.golang.org/genai` (official Google SDK) |
| Groq | `github.com/openai/openai-go` pointed at `api.groq.com/openai/v1` |

## Prompt Management

- Prompts are markdown files with Go templating for parameterised content.
- Stored in a `prompts/` directory within the repo, embedded into the binary at build time using `//go:embed`.
- The `internal/prompt` package loads and renders templates, returning a plain `string` for the LLM layer.
- The LLM layer never handles prompt files directly.

## Logging

- All logging via `slog.Logger`.
- Log to a file: default `/var/log/ook/ook.log`, configurable in TOML.
- The log file's parent directory is mounted from the host into the container, so the host can monitor it.
- Key events to log: provider auth failures, provider fallback, budget ceiling reached, items processed/skipped, run start/end.

## Data Storage

### PostgreSQL

Connection string injected via `DATABASE_URL` env var. The database and user credentials are provided externally; the application creates its own schema.

Schema (single table):

```sql
CREATE TABLE IF NOT EXISTS processed_items (
    linkwarden_id  TEXT        NOT NULL,
    agent          TEXT        NOT NULL,  -- "tagger" or "summarizer"
    processed_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (linkwarden_id, agent)
);
```

Idempotency: before processing an item, check for an existing row. If found, skip. To reprocess an item, delete the row.

Schema creation runs as part of the `just deploy` recipe.

## Output Files

- LLM-generated content written to markdown files in `/output/` (fixed path, mounted from host).
- Filename: `{linkwarden_id}.md`
- If the file already exists, the LLM-generated section (above the annotation boundary) is replaced. Content below the boundary is never touched.

## Annotation Boundary

Sentinel value: `<!-- ook:annotations -->`

Rules:
1. Everything above the sentinel is LLM-generated and may be overwritten on subsequent runs.
2. Everything below (and including) the sentinel is user-written and must never be modified.
3. If the sentinel is absent, the entire file is treated as LLM-generated.
4. After LLM output is received, before writing: if the output contains the sentinel string, replace it with a benign string (e.g. `<!-- ook:annotations-escaped -->`) to prevent boundary injection.

## Scheduling & Deployment

### Systemd User Services

Scheduled as systemd user (non-root) services and timers. Two timer/service pairs: one for `ook tag`, one for `ook summarize`.

### Justfile `deploy` Recipe

The `just deploy` recipe handles the full deployment:

1. Build the Docker image
2. Write systemd user service and timer unit files to `~/.config/systemd/user/`
3. Run `systemctl --user daemon-reload`
4. Enable and start both timers
5. Run `CREATE TABLE IF NOT EXISTS` against the PostgreSQL database

### Docker

- Rootless Docker containers.
- Mounts:
  - `/output` — markdown output files (host directory)
  - `/var/log/ook` — log file (host directory)
- Secrets injected via `--env-file` or individual `-e` flags (never baked into the image).
- Config file injected via a bind mount or `-e`/`--env` for the config path.

## Next Steps

With design settled, the recommended build order is:

1. Go module init + project structure
2. `internal/config` — TOML parsing
3. `internal/llm` — Provider interface, chain, Gemini + Groq implementations
4. `internal/prompt` — Embedded prompt loader
5. Linkwarden API client
6. PostgreSQL setup + idempotency check
7. Tagger agent (`ook tag`)
8. Summarizer agent (`ook summarize`)
9. Justfile deploy recipe + systemd unit files
