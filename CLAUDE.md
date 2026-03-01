# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

OOK is an LLM-powered personal knowledge management app that integrates with Linkwarden to automatically categorize, tag, and summarize content from RSS feeds, blogs, and arXiv papers.

### Core Requirements
- Linkwarden aggregates new stories from RSS feeds
- LLM agents run periodically (daily) to automatically tag/categorize content
- LLM agents summarize content, especially arXiv papers
- User annotations are added via a special H1 header at the end of files - agents must not modify anything below this header

## Language & Technology Stack

### Primary Language: Go
- Go is the primary development language
- Leverage goroutines where applicable for concurrent operations
- Python may be used for specific tooling (e.g., web scraping) but is not mandatory
- Avoid replacing `go foo` commands with `just foo` - use justfiles only for Docker automation and similar tasks

### LLM Strategy
- **Cost minimization**: Primary use of Gemini free tier
- **Fallback chain**: Free Grok models when Gemini credits run out
- Design agents to handle LLM provider fallback gracefully

### Deployment
- Docker rootless containers
- All secrets must be injected at runtime (never committed to code)

## Project Principles

1. **Testability**: Everything should be testable
2. **Security**: No secrets in code - all secrets must be injected
3. **Cost Efficiency**: Prioritize free-tier LLM usage with fallback chains

## Architecture Notes

### Agent Design
When building LLM agents for this project:
- Agents should run on a schedule (typically daily)
- Agents must respect the annotation boundary (H1 header) - never modify user annotations
- Design for idempotency - agents may re-process the same content
- Handle rate limits and quota exhaustion gracefully with provider fallback

### Integration Points
- Linkwarden API for content retrieval
- LLM providers (Gemini primary, Grok fallback)
- Content storage and annotation system

## Development Workflow

**Note**: As of project initialization, the codebase structure is still being established. Common development commands will be added here as the project matures.

Expected structure:
- `/src` - Go source code
- `/docker` - Docker configuration files
- `/docs` - Documentation including REQUIREMENTS.md

Refer to `/docs/REQUIREMENTS.md` for detailed feature requirements.
