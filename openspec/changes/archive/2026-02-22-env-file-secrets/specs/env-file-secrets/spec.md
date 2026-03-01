## ADDED Requirements

### Requirement: Resolve secret from file path
When an environment variable `FOO_FILE` is set, the system SHALL read the secret value from the file at that path rather than from `FOO` directly.

#### Scenario: Secret read from file
- **WHEN** `FOO_FILE` is set to a readable file path and `FOO` is not set
- **THEN** the resolved secret value equals the trimmed contents of that file

#### Scenario: Direct env var used when no file var present
- **WHEN** `FOO` is set and `FOO_FILE` is not set
- **THEN** the resolved secret value equals the value of `FOO`

#### Scenario: Neither variable set
- **WHEN** neither `FOO` nor `FOO_FILE` is set
- **THEN** the resolved secret value is empty string and no error is returned

### Requirement: Reject conflicting secret sources
The system SHALL return an error if both `FOO` and `FOO_FILE` are set simultaneously for the same secret.

#### Scenario: Both direct and file variables set
- **WHEN** both `FOO` and `FOO_FILE` are set
- **THEN** secret resolution returns an error indicating that only one of `FOO` or `FOO_FILE` may be set

### Requirement: Strip whitespace from file-sourced secrets
The system SHALL strip leading and trailing whitespace (including newlines) from secret values read from files.

#### Scenario: File with trailing newline
- **WHEN** the secret file contains the value followed by a newline character
- **THEN** the resolved secret value does not include the trailing newline

### Requirement: Report unreadable secret file
The system SHALL return an error if `FOO_FILE` is set but the file cannot be read.

#### Scenario: File path does not exist
- **WHEN** `FOO_FILE` is set to a path that does not exist
- **THEN** secret resolution returns an error that includes the file path

#### Scenario: File path is not readable
- **WHEN** `FOO_FILE` is set to a path with insufficient read permissions
- **THEN** secret resolution returns an error that includes the file path

### Requirement: Apply file-secret resolution to Linkwarden API key
The Linkwarden configuration loader SHALL resolve `LINKWARDEN_API_KEY` using the `*_FILE` convention, accepting either `LINKWARDEN_API_KEY` or `LINKWARDEN_API_KEY_FILE`.

#### Scenario: API key provided via file
- **WHEN** `LINKWARDEN_API_KEY_FILE` is set to a readable file and `LINKWARDEN_API_KEY` is not set
- **THEN** `LoadLinkwardenConfig` succeeds and `APIKey` equals the trimmed file contents

#### Scenario: API key provided via direct variable
- **WHEN** `LINKWARDEN_API_KEY` is set and `LINKWARDEN_API_KEY_FILE` is not set
- **THEN** `LoadLinkwardenConfig` behaves identically to before this change

#### Scenario: API key missing entirely
- **WHEN** neither `LINKWARDEN_API_KEY` nor `LINKWARDEN_API_KEY_FILE` is set
- **THEN** `LoadLinkwardenConfig` returns an error indicating the key is required
