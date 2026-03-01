## Why

The current config system reads secrets (API keys, passwords) exclusively from plain environment variables. Docker rootless containers support a `*_FILE` convention — where `FOO_FILE` points to a file containing the secret value — enabling proper Docker secrets integration without exposing secrets as environment variable values.

## What Changes

- Add a generic `resolveSecret(envName string) (string, error)` helper that checks `FOO_FILE` first (reads value from the named file) and falls back to `FOO` directly
- Update all config loaders (starting with `LinkwardenConfig`) to use this helper for every secret field
- If both `FOO` and `FOO_FILE` are set, treat it as a configuration error and fail fast
- File-based secrets are trimmed of trailing whitespace/newlines before use

## Capabilities

### New Capabilities
- `env-file-secrets`: Generic mechanism for resolving secret values from either a `*_FILE` path or a direct environment variable, with conflict detection

### Modified Capabilities
<!-- No existing specs to modify -->

## Impact

- `src/config/` — new shared helper used by all config loaders
- `src/config/linkwarden.go` — updated to use the helper for `APIKey`
- Future config packages (LLM providers, database) should use the same helper
- No breaking change for callers: the `LinkwardenConfig` struct and `LoadLinkwardenConfig()` signature stay the same
