package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
)

// LinkwardenConfig holds the connection settings for the Linkwarden API.
type LinkwardenConfig struct {
	BaseURL string
	APIKey  string
}

// LoadLinkwardenConfig reads LINKWARDEN_URL and LINKWARDEN_API_KEY from the
// environment and validates them. It returns a combined error listing all
// missing or invalid variables so the caller can fail fast.
func LoadLinkwardenConfig() (LinkwardenConfig, error) {
	var errs []error

	baseURL := os.Getenv("LINKWARDEN_URL")
	if baseURL == "" {
		errs = append(errs, errors.New("LINKWARDEN_URL is required but not set"))
	} else {
		u, err := url.Parse(baseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs = append(errs, fmt.Errorf("LINKWARDEN_URL %q is not a valid HTTP/HTTPS URL", baseURL))
		}
	}

	apiKey, err := resolveSecret("LINKWARDEN_API_KEY")
	if err != nil {
		errs = append(errs, err)
	} else if apiKey == "" {
		errs = append(errs, errors.New("LINKWARDEN_API_KEY is required but not set"))
	}

	if len(errs) > 0 {
		return LinkwardenConfig{}, errors.Join(errs...)
	}

	return LinkwardenConfig{
		BaseURL: baseURL,
		APIKey:  apiKey,
	}, nil
}
