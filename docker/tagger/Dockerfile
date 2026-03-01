# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /tagger ./cmd/tagger

# Runtime stage — minimal image, run as non-root
FROM alpine:3.21
RUN adduser -D -u 1000 tagger
USER tagger
WORKDIR /app
COPY --from=builder /tagger /usr/local/bin/tagger
# /app/config/ holds llm.toml (mounted at runtime)
# /app/prompts/ holds tagging.md (mounted at runtime)
VOLUME ["/app/config", "/app/prompts"]
CMD ["/usr/local/bin/tagger"]
