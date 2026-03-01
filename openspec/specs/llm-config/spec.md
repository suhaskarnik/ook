## ADDED Requirements

### Requirement: Load LLM API keys from environment
The LLM configuration loader SHALL read `GEMINI_API_KEY` and `GROQ_API_KEY` from environment variables.

#### Scenario: Both keys present
- **WHEN** both `GEMINI_API_KEY` and `GROQ_API_KEY` are set to non-empty strings
- **THEN** the loaded config contains both keys and no error is returned

#### Scenario: A key is absent
- **WHEN** one or both API key variables are not set or are empty
- **THEN** the loader returns an error naming each missing variable

### Requirement: Load model priority sequence and budget from TOML file
The LLM configuration loader SHALL parse a TOML file at a configurable path (defaulting to `/app/config/llm.toml`) to obtain the ordered model list and budget ceiling.

The TOML file format SHALL be:
```toml
models = ["gemini-2.0-flash", "llama-3.3-70b-versatile"]
budget_usd = 1.00
```

#### Scenario: Valid TOML file present
- **WHEN** the TOML file exists and contains a non-empty `models` array and a positive `budget_usd`
- **THEN** the loaded config contains the model list in the specified order and the budget ceiling

#### Scenario: TOML file not found
- **WHEN** no file exists at the configured path
- **THEN** the loader returns an error indicating the file is missing

#### Scenario: TOML file malformed
- **WHEN** the file exists but cannot be decoded as valid TOML
- **THEN** the loader returns an error describing the parse failure

#### Scenario: models list is empty
- **WHEN** the TOML file is valid but `models` is an empty array
- **THEN** the loader returns an error indicating at least one model must be specified

### Requirement: Config validated at startup
The system SHALL validate all LLM configuration before constructing any provider, and fail fast if validation fails.

#### Scenario: All config valid
- **WHEN** all required env vars are set and the TOML file is valid
- **THEN** the config loads successfully and can be used to build the provider chain

#### Scenario: Multiple validation errors
- **WHEN** both an env var is missing and the TOML file is absent
- **THEN** the loader returns a combined error listing all problems
