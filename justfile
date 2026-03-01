set dotenv-load := true

# Run the tagger agent locally using .env and llm_conf.toml.
run-tagger:
    PROMPTS_DIR=prompts go run ./cmd/tagger/... -env .env -config llm_conf.toml

# Run Linkwarden integration tests against a real instance.
# Requires LINKWARDEN_URL and LINKWARDEN_API_KEY set in .env (or environment).
test-integration:
    go test -tags integration -v ./src/linkwarden/...
