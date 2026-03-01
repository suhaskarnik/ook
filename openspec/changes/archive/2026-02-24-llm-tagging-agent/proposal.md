## Why

Linkwarden accumulates bookmarks from RSS feeds but provides no automatic organization. An LLM-powered tagging agent running daily will automatically categorize and tag incoming content, making the library browsable without manual effort.

## What Changes

- Introduce an LLM provider abstraction supporting Gemini (primary) and Groq (fallback) with a configurable model priority list and budget ceiling
- Add configuration loading for LLM API keys, model sequence, and cost limits
- Introduce a prompt store that loads and renders Go-templated prompts from markdown files in a dedicated directory
- Introduce a tagging agent that fetches untagged bookmarks from Linkwarden, calls the LLM to generate tags, and writes the tags back via the existing `UpdateBookmarkTags` client method
- Wire the tagging agent into a scheduled batch runner (daily execution via container cron)

## Capabilities

### New Capabilities

- `llm-provider`: LLM provider interface with Gemini and Groq implementations, configurable fallback chain, and budget ceiling enforcement
- `llm-config`: Configuration loading for LLM provider API keys, model priority sequence, and budget limit from environment variables
- `prompt-store`: Loads prompt templates from markdown files on disk and renders them with Go templating
- `tagging-agent`: Orchestrates the daily tagging workflow — fetches untagged bookmarks, invokes the LLM to suggest tags, applies them via the Linkwarden client

### Modified Capabilities

_(none — existing `linkwarden-client` and `linkwarden-config` specs are sufficient as-is)_

## Impact

- **New packages**: `llm` (provider + config), `prompt` (store), `agent/tagger`
- **Dependencies**: Gemini SDK (`google.golang.org/genai`) and Groq/OpenAI-compatible client
- **Existing code**: `linkwarden-client`'s `UpdateBookmarkTags` is called by the tagging agent; no changes required to the client
- **Configuration**: New environment variables for LLM API keys and model list; budget ceiling configurable
- **Prompts directory**: A `prompts/` directory mounted into the container holds the tagging prompt template(s)
- **Scheduling**: Agent runs as a container triggered by cron; no persistent process required
