package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultAPIURL(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.APIURL != "https://battlefaeries.com" {
		t.Fatalf("expected default APIURL https://battlefaeries.com, got %q", cfg.APIURL)
	}
	if cfg.APIKey != "" {
		t.Fatalf("expected empty APIKey, got %q", cfg.APIKey)
	}
}

func TestLoadBackfillsEmptyAPIURL(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	dir := filepath.Join(tmp, ".battlefaeries")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"api_key":"bf_live_abc"}`), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.APIURL != DefaultAPIURL {
		t.Fatalf("expected %q, got %q", DefaultAPIURL, cfg.APIURL)
	}
	if cfg.APIKey != "bf_live_abc" {
		t.Fatalf("expected api key bf_live_abc, got %q", cfg.APIKey)
	}
}
