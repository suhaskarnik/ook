## ADDED Requirements

### Requirement: Provider interface exposes a single Complete method
The `llm.Provider` interface SHALL expose exactly one method: `Complete(ctx context.Context, prompt string) (string, error)`.

#### Scenario: Successful completion
- **WHEN** a provider implementation is called with a non-empty prompt and a live context
- **THEN** it returns the LLM's text response and a nil error

#### Scenario: Provider returns an error
- **WHEN** the upstream API returns an error (e.g. quota exceeded, network failure)
- **THEN** `Complete` returns an empty string and a non-nil error describing the failure

### Requirement: Gemini provider implements the Provider interface
A `GeminiProvider` type SHALL implement `Provider` using the `google.golang.org/genai` SDK, authenticating via the `GEMINI_API_KEY` environment variable.

#### Scenario: Successful Gemini call
- **WHEN** `Complete` is called with a valid prompt and `GEMINI_API_KEY` is set
- **THEN** the response text from the Gemini API is returned with a nil error

#### Scenario: Gemini quota exhausted
- **WHEN** the Gemini API returns a quota-exceeded error
- **THEN** `Complete` returns a non-nil error that the chain can detect and advance past

### Requirement: Groq provider implements the Provider interface
A `GroqProvider` type SHALL implement `Provider` using a raw `net/http` POST to the OpenAI-compatible `/v1/chat/completions` endpoint, authenticating via the `GROQ_API_KEY` environment variable.

#### Scenario: Successful Groq call
- **WHEN** `Complete` is called with a valid prompt and `GROQ_API_KEY` is set
- **THEN** the response text from `choices[0].message.content` is returned with a nil error

#### Scenario: Unexpected Groq response shape
- **WHEN** the Groq API returns a response body that cannot be decoded into the expected structure
- **THEN** `Complete` returns a non-nil error describing the decode failure

### Requirement: Chain provider tries providers in sequence
A `Chain` type SHALL hold an ordered slice of `Provider` values and attempt each in order, returning the first successful response. If all providers fail, it SHALL return the last error.

#### Scenario: First provider succeeds
- **WHEN** the chain contains two providers and the first returns successfully
- **THEN** the chain returns that response without calling the second provider

#### Scenario: First provider fails, second succeeds
- **WHEN** the first provider returns an error and the second succeeds
- **THEN** the chain returns the second provider's response with a nil error

#### Scenario: All providers fail
- **WHEN** every provider in the chain returns an error
- **THEN** the chain returns an empty string and the last provider's error

### Requirement: BudgetGuard enforces a per-run cost ceiling
A `BudgetGuard` type SHALL wrap a `Provider`, accumulate estimated USD cost from token counts reported by the API, and refuse further calls once the ceiling is reached.

#### Scenario: Call within budget
- **WHEN** cumulative estimated cost is below the configured ceiling before the call
- **THEN** the call is forwarded to the wrapped provider

#### Scenario: Budget ceiling reached
- **WHEN** cumulative estimated cost equals or exceeds the ceiling before the call
- **THEN** `Complete` returns a non-nil error without making any upstream API call

#### Scenario: Cost logged after each call
- **WHEN** a call completes successfully
- **THEN** the estimated cost of that call is logged and added to the running total
