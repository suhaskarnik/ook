## Context

Config loaders (e.g., `LoadLinkwardenConfig`) currently read secrets from plain environment variables using `os.Getenv`. Docker rootless containers support injecting secrets as mounted files, exposed via the `*_FILE` convention (e.g., `LINKWARDEN_API_KEY_FILE=/run/secrets/lw_key`). Without this, users must pass secret values directly as env vars, which is less secure and incompatible with Docker secrets.

## Goals / Non-Goals

**Goals:**
- Add a `resolveSecret` helper that implements the `*_FILE` convention for any named env var
- Update `LoadLinkwardenConfig` to use it for `APIKey` (the only secret field currently)
- Treat simultaneous presence of `FOO` and `FOO_FILE` as a configuration error

**Non-Goals:**
- Dot-file (`.env`) parsing — plain env vars already cover this via `docker run --env-file`
- Encrypting or validating secret content
- Secret rotation or watching for file changes at runtime

## Decisions

### Single helper, internal to `config` package

`resolveSecret(envName string) (string, error)` lives in `src/config/secrets.go`. All config loaders in the same package call it directly; no need to export it until another package requires it.

*Alternative considered*: a standalone `pkg/secrets` package. Rejected — premature for a single helper; promote later if needed.

### Return `("", nil)` when neither variable is set

The helper does not enforce requiredness. Callers already collect and report missing-field errors (see `LoadLinkwardenConfig`). Mixing "not set" with "conflict" errors in the helper would muddy responsibility.

*Alternative considered*: return an error when neither is set. Rejected — the helper cannot know whether a field is optional.

### Error on conflict (`FOO` and `FOO_FILE` both set)

Silently preferring one over the other would hide misconfiguration. Failing fast surfaces the mistake immediately.

### Strip trailing whitespace from file contents

Files written by editors or Docker secrets tooling routinely end with `\n`. Trimming prevents subtle auth failures from invisible trailing characters.

### `LINKWARDEN_URL` is not a secret

URL values are not sensitive; `resolveSecret` is only applied to `APIKey`. Applying it to every field would over-engineer the solution.

## Risks / Trade-offs

- **Unreadable file** → `resolveSecret` returns a clear `os.ReadFile` error including the path; no secret value is logged.
- **Empty file** → resolves to `""`, which the caller's required-field check will catch with a standard "not set" error message.
- **Future config loaders** must remember to use `resolveSecret` for secret fields. Mitigation: document the pattern in the helper's godoc.

## Migration Plan

1. Add `src/config/secrets.go` with `resolveSecret`.
2. Update `LoadLinkwardenConfig` to call it for `APIKey`.
3. Update unit tests to cover both direct-env and `*_FILE` paths, and the conflict case.
4. No Docker or deployment changes required — existing `LINKWARDEN_API_KEY` env var keeps working unchanged.
