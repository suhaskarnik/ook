# Requirements

I already have Linkwarden (LW) in my homelab. I will start adding links to useful Blogs, RSS feeds and arXiv papers etc.

## Core Functionality

1. LW will automatically aggregate new stories from the RSS feeds. I will add more content as and when required
2. Some LLM based agent can run periodically (maybe daily) and automatically tag/categorise it
3. Another LLM based agent runs periodically (daily or whenever suitable) to summarize. Especially for arXiv papers
4. I should be able to annotate the notes. This can be done using a special H1 header at the end of the file. The agent should deterministically not modify anything below this header

## Design Decisions

### Annotation Boundary Protection

**Approach**: Use a sentinel value or HTML comment tag as boundary marker to protect user annotations
- If sentinel value is not found, all content is assumed to be LLM-generated and modifiable
- Apply deterministic check after LLM processing: if a boundary marker is found in LLM output, deterministically convert it to a benign string to prevent accidental boundary injection
- Pick one consistent format for the annotation boundary marker throughout the codebase
- Do not use checksums or content hashing for verification (keep it simple)

### LLM Provider Configuration

**Primary Strategy**: Gemini free tier → Grok model fallback chain
- Keep provider fallback sequence configurable via config file listing models to be used in order
- Support only Gemini and Grok providers (Grok has multiple models available)
- Implement budget ceiling feature to prevent unexpected costs
- Do not implement provider-specific retry strategies (keep it simple)

**Prompt Management**:
- Store prompts as markdown files in a dedicated directory
- Use Go templating where needed to inject parameterized content

### Linkwarden Integration

**API Characteristics**:
- Self-hosted Linkwarden instance (no rate limiting concerns)
- Run as scheduled batch job (no continuous polling)
- If Linkwarden API is down, exit early rather than queuing

**Execution Model**: Daily scheduled batch processing

### Data Storage & Output

**Database**: PostgreSQL
- PG server and empty database already available
- Database structures need to be created by the application
- User credentials with necessary privileges can be provided to the container

**LLM Output Format**: Markdown files
- Write LLM-generated content to markdown files in a directory mounted into the container
- Predefine the mount location in code

**Summarization Strategy**:
- One summary per content item
- Architecture should support multiple LLM perspectives (e.g., architectural implications summary, security perspective summary)

**Search**: Will be performed in Obsidian (not implemented in this application)

### Scheduling & Architecture

- Tagging and summarization agents run as scheduled batch jobs (daily)
- Execution via scheduled containers (cron or equivalent)
