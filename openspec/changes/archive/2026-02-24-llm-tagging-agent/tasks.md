## 1. Project Setup

- [x] 1.1 Add `github.com/BurntSushi/toml` (or `pelletier/go-toml`) to `go.mod` for TOML config parsing
- [x] 1.2 Add `google.golang.org/genai` to `go.mod` for Gemini SDK
- [x] 1.3 Create package directories: `src/llm/`, `src/prompt/`, `src/agent/tagger/`, `cmd/tagger/`

## 2. LLM Provider Interface and Fallback Chain

- [x] 2.1 Define `Provider` interface in `src/llm/provider.go` with `Complete(ctx context.Context, prompt string) (string, error)`
- [x] 2.2 Implement `Chain` type in `src/llm/provider.go` that tries providers in order and returns the last error if all fail
- [x] 2.3 Implement `BudgetGuard` in `src/llm/provider.go` wrapping a `Provider`, accumulating estimated USD cost per call, and returning an error without calling upstream when ceiling is reached
- [x] 2.4 Add token-to-USD rate constants for supported models (lookup table keyed by model name)
- [x] 2.5 Write unit tests for `Chain` (first succeeds, first fails second succeeds, all fail)
- [x] 2.6 Write unit tests for `BudgetGuard` (within budget, ceiling reached, cost logged)

## 3. Gemini Provider

- [x] 3.1 Implement `GeminiProvider` in `src/llm/gemini.go` using `google.golang.org/genai`, accepting model name and API key at construction
- [x] 3.2 Map Gemini API token usage fields to the cost accumulation interface expected by `BudgetGuard`
- [x] 3.3 Write unit tests for `GeminiProvider` using a recorded HTTP fixture or interface stub

## 4. Groq Provider

- [x] 4.1 Implement `GroqProvider` in `src/llm/groq.go` using stdlib `net/http` to POST to `https://api.groq.com/openai/v1/chat/completions`
- [x] 4.2 Accept model name and API key at construction; pass model name through to each request
- [x] 4.3 Parse `choices[0].message.content` from the response; return an error on unexpected response shape
- [x] 4.4 Map Groq response token usage fields to the cost accumulation interface expected by `BudgetGuard`
- [x] 4.5 Write unit tests for `GroqProvider` using an `httptest.Server` fixture

## 5. LLM Config

- [x] 5.1 Define `LLMConfig` struct in `src/config/llm.go` with `Models []string` and `BudgetUSD float64`
- [x] 5.2 Implement TOML file loading from a configurable path (default `/app/config/llm.toml`) using the TOML library
- [x] 5.3 Load `GEMINI_API_KEY` and `GROQ_API_KEY` from environment; return a combined error naming each missing variable
- [x] 5.4 Validate that `Models` is non-empty; return an error if the list is empty
- [x] 5.5 Write unit tests covering: valid config, missing file, malformed TOML, empty model list, missing env vars

## 6. Prompt Store

- [x] 6.1 Implement `Store` in `src/prompt/store.go` that holds a directory path and exposes `Render(name string, data any) (string, error)`
- [x] 6.2 Load the named `.md` file from the directory and parse it as a `text/template`
- [x] 6.3 Return a clear error when the file is not found, when the template syntax is invalid, or when execution fails
- [x] 6.4 Write unit tests using a temporary directory with fixture prompt files

## 7. Tagging Agent

- [x] 7.1 Define `Tagger` struct in `src/agent/tagger/tagger.go` accepting a Linkwarden client, `Provider`, and `prompt.Store`
- [x] 7.2 Implement `Run(ctx context.Context) error` that fetches all bookmarks and filters to those with no tags
- [x] 7.3 For each untagged bookmark: render the tagging prompt with URL and title, call `Provider.Complete`, parse JSON array response
- [x] 7.4 Call `UpdateBookmarkTags` for each bookmark with a valid tag array; log and continue on any error
- [x] 7.5 Detect budget-exceeded error from the provider and stop processing, logging total bookmarks processed and estimated cost
- [x] 7.6 Write unit tests with a mock provider and mock Linkwarden client covering: normal run, invalid JSON from LLM, provider error, budget abort, already-tagged bookmarks skipped

## 8. Entry Point and Wiring

- [x] 8.1 Create `cmd/tagger/main.go` that loads `LLMConfig` and Linkwarden config, constructs the Gemini and Groq providers, wraps them in `Chain` then `BudgetGuard`, constructs `prompt.Store` and `Tagger`, and calls `Run`
- [x] 8.2 Exit with a non-zero status code and log the error if any setup or run step fails
- [x] 8.3 Add a `tagging prompt template at `prompts/tagging.md` with `{{.URL}}` and `{{.Title}}` placeholders and instructions to respond with a JSON array of lowercase tags

## 9. Container Integration

- [x] 9.1 Add a `Dockerfile` (or update the existing one) for the tagger binary, mounting `/app/config/` and `/app/prompts/` as volumes
- [x] 9.2 Update `docker-compose` or cron configuration to run the tagger container daily, injecting `GEMINI_API_KEY`, `GROQ_API_KEY`, `LINKWARDEN_URL`, and `LINKWARDEN_API_KEY`
