package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultsAreValid(t *testing.T) {
	if err := Defaults().Validate(); err != nil {
		t.Fatalf("Defaults() must be valid, got: %v", err)
	}
}

func TestValidateRejectsBadValues(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{"empty name", func(c *Config) { c.App.Name = "" }},
		{"bad level", func(c *Config) { c.Logger.Level = "verbose" }},
		{"bad encoding", func(c *Config) { c.Logger.Encoding = "xml" }},
		{"unknown provider", func(c *Config) { c.AI.Provider = "nope" }},
		{"temp out of range", func(c *Config) { c.AI.Temperature = 5 }},
		{"zero max tokens", func(c *Config) { c.AI.MaxTokens = 0 }},
		{"bad driver", func(c *Config) { c.Memory.Driver = "mongo" }},
		{"zero refresh", func(c *Config) { c.UI.RefreshInterval = 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Defaults()
			tt.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected validation error for %s", tt.name)
			}
		})
	}
}

func TestLoadFromFileAndEnv(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "aegis.yaml")
	contents := `
app:
  name: TestBot
ai:
  provider: openai
logger:
  level: debug
`
	if err := os.WriteFile(file, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	// Env override should win over the file value.
	t.Setenv("AEGIS_AI_MAX_TOKENS", "4096")

	cfg, err := Load(LoadOptions{File: file})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.App.Name != "TestBot" {
		t.Errorf("app.name = %q, want TestBot", cfg.App.Name)
	}
	if cfg.AI.Provider != "openai" {
		t.Errorf("ai.provider = %q, want openai", cfg.AI.Provider)
	}
	if cfg.Logger.Level != "debug" {
		t.Errorf("logger.level = %q, want debug", cfg.Logger.Level)
	}
	if cfg.AI.MaxTokens != 4096 {
		t.Errorf("ai.max_tokens = %d, want 4096 (from env)", cfg.AI.MaxTokens)
	}
}

func TestLoadMissingFileUsesDefaults(t *testing.T) {
	cfg, err := Load(LoadOptions{SearchPaths: []string{t.TempDir()}})
	if err != nil {
		t.Fatalf("Load with no file should not error: %v", err)
	}
	if cfg.App.Name != "Aegis" {
		t.Errorf("expected default name Aegis, got %q", cfg.App.Name)
	}
}
