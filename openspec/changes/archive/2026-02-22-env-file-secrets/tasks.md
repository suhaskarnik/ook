## 1. Core Helper

- [x] 1.1 Create `src/config/secrets.go` with unexported `resolveSecret(envName string) (string, error)`
- [x] 1.2 Implement: if `FOO_FILE` is set, read file with `os.ReadFile`, return error (including path) if unreadable
- [x] 1.3 Implement: trim leading/trailing whitespace from file-sourced value with `strings.TrimSpace`
- [x] 1.4 Implement: if `FOO` is set (and `FOO_FILE` is not), return its value directly
- [x] 1.5 Implement: if both `FOO` and `FOO_FILE` are set, return an error stating only one may be used
- [x] 1.6 Implement: if neither is set, return `("", nil)`

## 2. Linkwarden Config Update

- [x] 2.1 Replace `os.Getenv("LINKWARDEN_API_KEY")` in `LoadLinkwardenConfig` with `resolveSecret("LINKWARDEN_API_KEY")`
- [x] 2.2 Propagate the `resolveSecret` error (if any) into the collected errors slice

## 3. Tests for `resolveSecret`

- [x] 3.1 Test: `FOO_FILE` set to a temp file with value → returns trimmed file contents, no error
- [x] 3.2 Test: `FOO_FILE` set to a temp file ending with newline → returned value has no trailing newline
- [x] 3.3 Test: `FOO` set, `FOO_FILE` not set → returns env var value directly
- [x] 3.4 Test: neither set → returns `("", nil)`
- [x] 3.5 Test: both `FOO` and `FOO_FILE` set → returns non-nil error
- [x] 3.6 Test: `FOO_FILE` set to nonexistent path → returns non-nil error containing the path

## 4. Linkwarden Config Tests

- [x] 4.1 Add test: `LINKWARDEN_API_KEY_FILE` set to a valid temp file → `LoadLinkwardenConfig` succeeds with correct `APIKey`
- [x] 4.2 Add test: both `LINKWARDEN_API_KEY` and `LINKWARDEN_API_KEY_FILE` set → `LoadLinkwardenConfig` returns error
- [x] 4.3 Confirm existing tests (direct env var, missing key) still pass without modification

## 5. Verification

- [x] 5.1 Run `go build ./...` and confirm no compilation errors
- [x] 5.2 Run `go test ./...` and confirm all tests pass
- [x] 5.3 Run `go vet ./...` and confirm no issues
