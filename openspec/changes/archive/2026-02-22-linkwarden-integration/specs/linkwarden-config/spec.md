## ADDED Requirements

### Requirement: Load Linkwarden URL from environment
The configuration loader SHALL read the Linkwarden base URL from the `LINKWARDEN_URL` environment variable.

#### Scenario: URL present in environment
- **WHEN** `LINKWARDEN_URL` is set to a valid HTTP/HTTPS URL
- **THEN** the loaded config contains that URL and no error is returned

#### Scenario: URL absent from environment
- **WHEN** `LINKWARDEN_URL` is not set
- **THEN** the configuration loader returns an error indicating the variable is required

#### Scenario: URL is not a valid HTTP/HTTPS URL
- **WHEN** `LINKWARDEN_URL` is set to a value that is not a valid HTTP or HTTPS URL
- **THEN** the configuration loader returns an error describing the invalid value

### Requirement: Load Linkwarden API key from environment
The configuration loader SHALL read the Linkwarden API key from the `LINKWARDEN_API_KEY` environment variable.

#### Scenario: API key present in environment
- **WHEN** `LINKWARDEN_API_KEY` is set to a non-empty string
- **THEN** the loaded config contains that API key and no error is returned

#### Scenario: API key absent from environment
- **WHEN** `LINKWARDEN_API_KEY` is not set or is empty
- **THEN** the configuration loader returns an error indicating the variable is required

### Requirement: Configuration validated at startup
The system SHALL validate all required Linkwarden configuration at startup, before any API calls are made, and fail fast if configuration is invalid.

#### Scenario: All required config present
- **WHEN** both `LINKWARDEN_URL` and `LINKWARDEN_API_KEY` are set with valid values
- **THEN** the configuration loads successfully and can be used to construct a client

#### Scenario: Partial config missing
- **WHEN** one or more required environment variables are missing
- **THEN** the system returns a combined error listing all missing variables and exits before making any API calls
