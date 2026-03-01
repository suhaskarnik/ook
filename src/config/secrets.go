package config

import (
	"fmt"
	"os"
	"strings"
)

// resolveSecret resolves a secret value using the *_FILE convention.
//
// It checks for the following environment variables (where envName is e.g. "FOO"):
//   - FOO_FILE: path to a file containing the secret value
//   - FOO: the secret value directly
//
// Priority and rules:
//   - If both FOO and FOO_FILE are set, an error is returned.
//   - If FOO_FILE is set, the file is read and its contents are trimmed of
//     leading/trailing whitespace (including newlines) before being returned.
//   - If FOO is set (and FOO_FILE is not), its value is returned directly.
//   - If neither is set, ("", nil) is returned; callers handle required-field checks.
func resolveSecret(envName string) (string, error) {
	fileEnv := envName + "_FILE"
	fileVal := os.Getenv(fileEnv)
	directVal := os.Getenv(envName)

	if fileVal != "" && directVal != "" {
		return "", fmt.Errorf("only one of %s or %s may be set, not both", envName, fileEnv)
	}

	if fileVal != "" {
		data, err := os.ReadFile(fileVal)
		if err != nil {
			return "", fmt.Errorf("reading secret file %s=%q: %w", fileEnv, fileVal, err)
		}
		return strings.TrimSpace(string(data)), nil
	}

	if directVal != "" {
		return directVal, nil
	}

	return "", nil
}
