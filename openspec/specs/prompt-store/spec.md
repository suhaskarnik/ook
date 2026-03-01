## ADDED Requirements

### Requirement: Store loads named prompt templates from disk
A `prompt.Store` type SHALL load `.md` files from a configurable directory (defaulting to `/app/prompts/`) by name, where the name corresponds to the filename without extension.

#### Scenario: Named prompt exists
- **WHEN** `Store.Render("tagging", data)` is called and `tagging.md` exists in the prompts directory
- **THEN** the file is read and processed as a Go `text/template`

#### Scenario: Named prompt not found
- **WHEN** the requested prompt file does not exist in the prompts directory
- **THEN** `Render` returns a non-nil error indicating the missing file

### Requirement: Store renders templates with caller-provided data
`Store.Render` SHALL execute the loaded template with the provided data struct, returning the rendered string.

#### Scenario: Template renders successfully
- **WHEN** the prompt file contains valid `text/template` syntax and the data struct provides all referenced fields
- **THEN** `Render` returns the fully substituted prompt string and a nil error

#### Scenario: Template references a missing field
- **WHEN** the template references a field not present in the data struct
- **THEN** `Render` returns a non-nil error describing the template execution failure

#### Scenario: Template syntax is invalid
- **WHEN** the prompt file contains malformed `text/template` syntax
- **THEN** `Render` returns a non-nil error at parse time, before execution
