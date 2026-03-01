## ADDED Requirements

### Requirement: Agent fetches only untagged bookmarks
The tagging agent SHALL retrieve bookmarks from Linkwarden that have no tags assigned and skip bookmarks that already have one or more tags.

#### Scenario: Bookmarks without tags are fetched
- **WHEN** the agent runs and Linkwarden contains bookmarks with no tags
- **THEN** those bookmarks are included in the processing batch

#### Scenario: Already-tagged bookmarks are skipped
- **WHEN** a bookmark already has one or more tags
- **THEN** the agent does not submit it to the LLM and does not call UpdateBookmarkTags for it

### Requirement: Agent generates tags via the LLM provider
For each untagged bookmark the agent SHALL render the tagging prompt template with the bookmark's URL and title, call the LLM provider chain, and parse the response as a JSON array of lowercase tag strings.

#### Scenario: LLM returns valid tag array
- **WHEN** the LLM responds with a valid JSON array of strings (e.g. `["go","concurrency"]`)
- **THEN** those strings are used as the bookmark's new tags

#### Scenario: LLM response is not valid JSON
- **WHEN** the LLM response cannot be parsed as a JSON array
- **THEN** the bookmark is skipped, the error is logged, and processing continues with the next bookmark

#### Scenario: LLM call returns an error
- **WHEN** the provider chain returns an error (e.g. all providers exhausted)
- **THEN** the bookmark is skipped, the error is logged, and the agent attempts the next bookmark

### Requirement: Agent writes generated tags back to Linkwarden
The tagging agent SHALL call `UpdateBookmarkTags` on the Linkwarden client to persist generated tags for each successfully processed bookmark.

#### Scenario: Tags written successfully
- **WHEN** the LLM returns a valid tag array for a bookmark
- **THEN** `UpdateBookmarkTags` is called with the bookmark ID and the generated tags, and success is logged

#### Scenario: UpdateBookmarkTags returns an error
- **WHEN** the Linkwarden API returns an error for a tag update
- **THEN** the error is logged and the agent continues processing remaining bookmarks

### Requirement: Agent aborts if budget ceiling is reached
If the `BudgetGuard` signals that the cost ceiling has been exceeded, the tagging agent SHALL stop processing further bookmarks and log the total estimated spend for the run.

#### Scenario: Budget exhausted mid-run
- **WHEN** the BudgetGuard returns a budget-exceeded error during a run
- **THEN** the agent stops, logs the number of bookmarks processed and the estimated cost, and exits without error

### Requirement: Agent run is idempotent
Running the tagging agent multiple times SHALL produce the same outcome: bookmarks tagged in a previous run are skipped; only newly untagged bookmarks are processed.

#### Scenario: Re-run after partial completion
- **WHEN** the agent is invoked again after a previous run that tagged some bookmarks
- **THEN** previously tagged bookmarks are skipped and only remaining untagged bookmarks are processed
