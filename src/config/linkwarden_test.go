package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadLinkwardenConfig(t *testing.T) {
	tests := []struct {
		name    string
		envURL  string
		envKey  string
		wantErr bool
		wantURL string
		wantKey string
	}{
		{
			name:    "valid config",
			envURL:  "https://linkwarden.example.com",
			envKey:  "mysecretkey",
			wantErr: false,
			wantURL: "https://linkwarden.example.com",
			wantKey: "mysecretkey",
		},
		{
			name:    "missing URL",
			envURL:  "",
			envKey:  "mysecretkey",
			wantErr: true,
		},
		{
			name:    "missing API key",
			envURL:  "https://linkwarden.example.com",
			envKey:  "",
			wantErr: true,
		},
		{
			name:    "invalid URL scheme",
			envURL:  "ftp://linkwarden.example.com",
			envKey:  "mysecretkey",
			wantErr: true,
		},
		{
			name:    "both missing",
			envURL:  "",
			envKey:  "",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LINKWARDEN_URL", tc.envURL)
			t.Setenv("LINKWARDEN_API_KEY", tc.envKey)

			cfg, err := LoadLinkwardenConfig()
			if (err != nil) != tc.wantErr {
				t.Fatalf("LoadLinkwardenConfig() error = %v, wantErr = %v", err, tc.wantErr)
			}
			if !tc.wantErr {
				if cfg.BaseURL != tc.wantURL {
					t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, tc.wantURL)
				}
				if cfg.APIKey != tc.wantKey {
					t.Errorf("APIKey = %q, want %q", cfg.APIKey, tc.wantKey)
				}
			}
		})
	}
}

func TestLoadLinkwardenConfig_APIKeyFile(t *testing.T) {
	t.Run("LINKWARDEN_API_KEY_FILE set to valid file succeeds with correct APIKey", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "apikey")
		if err := os.WriteFile(path, []byte("fileapikey\n"), 0600); err != nil {
			t.Fatalf("writing temp file: %v", err)
		}
		t.Setenv("LINKWARDEN_URL", "https://linkwarden.example.com")
		t.Setenv("LINKWARDEN_API_KEY_FILE", path)

		cfg, err := LoadLinkwardenConfig()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.APIKey != "fileapikey" {
			t.Errorf("APIKey = %q, want %q", cfg.APIKey, "fileapikey")
		}
	})

	t.Run("both LINKWARDEN_API_KEY and LINKWARDEN_API_KEY_FILE set returns error", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "apikey")
		if err := os.WriteFile(path, []byte("fileapikey"), 0600); err != nil {
			t.Fatalf("writing temp file: %v", err)
		}
		t.Setenv("LINKWARDEN_URL", "https://linkwarden.example.com")
		t.Setenv("LINKWARDEN_API_KEY", "directkey")
		t.Setenv("LINKWARDEN_API_KEY_FILE", path)

		_, err := LoadLinkwardenConfig()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}
