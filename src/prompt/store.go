package prompt

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

// Store loads and renders Go-templated prompt files from a directory.
// Each prompt is stored as a .md file; the name passed to Render is the
// filename without the .md extension.
type Store struct {
	dir string
}

// NewStore constructs a Store rooted at dir.
func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

// Render loads the named prompt file (<name>.md) from the store's directory,
// parses it as a Go text/template, and executes it with data.
// It returns a clear error when the file is missing, the template syntax is
// invalid, or execution fails.
func (s *Store) Render(name string, data any) (string, error) {
	path := filepath.Join(s.dir, name+".md")

	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("prompt: file not found: %s", path)
		}
		return "", fmt.Errorf("prompt: reading file %s: %w", path, err)
	}

	tmpl, err := template.New(name).Parse(string(content))
	if err != nil {
		return "", fmt.Errorf("prompt: parsing template %s: %w", name, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("prompt: executing template %s: %w", name, err)
	}

	return buf.String(), nil
}
