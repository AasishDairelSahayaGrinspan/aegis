// Package config defines Aegis's strongly-typed configuration and loads it from
// YAML files and environment variables via Viper.
//
// Design principles:
//   - Nothing is hardcoded elsewhere: every tunable lives here with a default.
//   - The config is a plain data structure with no behavior beyond validation,
//     so any package can depend on it without creating import cycles.
//   - Defaults() returns a fully-populated, valid Config; loading merely
//     overlays file and environment values on top of it.
package config

import "time"

// Config is the root configuration tree for Aegis. Each field maps to a YAML
// section and to a VIPER/env key (AEGIS_<SECTION>_<FIELD>).
type Config struct {
	App       AppConfig       `mapstructure:"app"       yaml:"app"`
	Logger    LoggerConfig    `mapstructure:"logger"    yaml:"logger"`
	AI        AIConfig        `mapstructure:"ai"        yaml:"ai"`
	Memory    MemoryConfig    `mapstructure:"memory"    yaml:"memory"`
	UI        UIConfig        `mapstructure:"ui"        yaml:"ui"`
	Scheduler SchedulerConfig `mapstructure:"scheduler" yaml:"scheduler"`
	Plugins   PluginsConfig   `mapstructure:"plugins"   yaml:"plugins"`
	Tools     ToolsConfig     `mapstructure:"tools"     yaml:"tools"`
}

// AppConfig holds top-level application settings.
type AppConfig struct {
	// Name is the assistant's display name.
	Name string `mapstructure:"name" yaml:"name"`
	// DataDir is the root directory for databases, logs, and plugin state.
	// Supports a leading "~" for the user's home directory.
	DataDir string `mapstructure:"data_dir" yaml:"data_dir"`
	// Environment is "development" or "production"; affects logging defaults.
	Environment string `mapstructure:"environment" yaml:"environment"`
}

// LoggerConfig configures structured logging. It mirrors logger.Options but is
// kept separate so the logger package never imports config.
type LoggerConfig struct {
	Level    string   `mapstructure:"level"    yaml:"level"`
	Encoding string   `mapstructure:"encoding" yaml:"encoding"`
	Outputs  []string `mapstructure:"outputs"  yaml:"outputs"`
}

// AIConfig selects the active LLM provider and holds per-provider settings.
// Provider implementations are added in later phases; the config surface is
// defined now so nothing downstream needs to change when they arrive.
type AIConfig struct {
	// Provider names the active provider key in Providers (e.g. "ollama").
	Provider string `mapstructure:"provider" yaml:"provider"`
	// Providers maps a provider key to its connection settings.
	Providers map[string]ProviderConfig `mapstructure:"providers" yaml:"providers"`
	// Temperature and MaxTokens are global generation defaults; a provider or
	// request may override them.
	Temperature float64 `mapstructure:"temperature" yaml:"temperature"`
	MaxTokens   int     `mapstructure:"max_tokens"  yaml:"max_tokens"`
}

// ProviderConfig holds the settings shared by every LLM provider. API keys
// should normally arrive via environment variables rather than the YAML file.
type ProviderConfig struct {
	// Model is the default model identifier for this provider.
	Model string `mapstructure:"model" yaml:"model"`
	// EmbedModel is the default embeddings model, when distinct from Model.
	EmbedModel string `mapstructure:"embed_model" yaml:"embed_model"`
	// BaseURL overrides the provider's default endpoint (required for
	// self-hosted providers like Ollama, LM Studio, and llama.cpp).
	BaseURL string `mapstructure:"base_url" yaml:"base_url"`
	// APIKey authenticates with the provider. Prefer env injection.
	APIKey string `mapstructure:"api_key" yaml:"api_key"`
	// Timeout bounds a single request to the provider.
	Timeout time.Duration `mapstructure:"timeout" yaml:"timeout"`
}

// MemoryConfig configures persistent memory storage.
type MemoryConfig struct {
	// Driver selects the storage backend: "sqlite" now, "pgvector" later.
	Driver string `mapstructure:"driver" yaml:"driver"`
	// DSN is the data source name / connection string. For SQLite this is a
	// file path (relative paths resolve under AppConfig.DataDir).
	DSN string `mapstructure:"dsn" yaml:"dsn"`
	// MaxConversations caps how many recent conversations are kept hot.
	MaxConversations int `mapstructure:"max_conversations" yaml:"max_conversations"`
}

// UIConfig configures the Bubble Tea terminal experience.
type UIConfig struct {
	// Theme names the active color theme.
	Theme string `mapstructure:"theme" yaml:"theme"`
	// Mouse enables mouse support in the TUI.
	Mouse bool `mapstructure:"mouse" yaml:"mouse"`
	// Animations toggles the "alive" visual effects (spinners, transitions).
	Animations bool `mapstructure:"animations" yaml:"animations"`
	// RefreshInterval controls how often live dashboard widgets repaint.
	RefreshInterval time.Duration `mapstructure:"refresh_interval" yaml:"refresh_interval"`
}

// SchedulerConfig configures background cron-style jobs.
type SchedulerConfig struct {
	// Enabled turns the scheduler agent on or off.
	Enabled bool `mapstructure:"enabled" yaml:"enabled"`
	// Timezone is the IANA tz name used to interpret cron expressions.
	Timezone string `mapstructure:"timezone" yaml:"timezone"`
}

// PluginsConfig configures plugin discovery and sandboxing.
type PluginsConfig struct {
	// Enabled turns the plugin manager on or off.
	Enabled bool `mapstructure:"enabled" yaml:"enabled"`
	// Dir is the directory scanned for plugin manifests.
	Dir string `mapstructure:"dir" yaml:"dir"`
}

// ToolsConfig configures tool calling and its security posture.
type ToolsConfig struct {
	// Enabled turns tool calling on or off.
	Enabled bool `mapstructure:"enabled" yaml:"enabled"`
	// ConfirmDangerous requires explicit user confirmation before running
	// destructive operations (shell, filesystem mutation, process control).
	ConfirmDangerous bool `mapstructure:"confirm_dangerous" yaml:"confirm_dangerous"`
	// Allowlist optionally restricts which tools may run; empty means all
	// registered tools are permitted (subject to ConfirmDangerous).
	Allowlist []string `mapstructure:"allowlist" yaml:"allowlist"`
}

// Defaults returns a complete, valid Config. Loading overlays file and
// environment values on top of this, so a missing config file is never fatal.
func Defaults() Config {
	return Config{
		App: AppConfig{
			Name:        "Aegis",
			DataDir:     "~/.aegis",
			Environment: "development",
		},
		Logger: LoggerConfig{
			Level:    "info",
			Encoding: "console",
			Outputs:  []string{"stderr"},
		},
		AI: AIConfig{
			Provider:    "ollama",
			Temperature: 0.7,
			MaxTokens:   2048,
			Providers: map[string]ProviderConfig{
				"ollama": {
					Model:      "llama3.1",
					EmbedModel: "nomic-embed-text",
					BaseURL:    "http://localhost:11434",
					Timeout:    120 * time.Second,
				},
				"openai": {
					Model:      "gpt-4o",
					EmbedModel: "text-embedding-3-small",
					Timeout:    60 * time.Second,
				},
			},
		},
		Memory: MemoryConfig{
			Driver:           "sqlite",
			DSN:              "memory.db",
			MaxConversations: 100,
		},
		UI: UIConfig{
			Theme:           "aegis-dark",
			Mouse:           true,
			Animations:      true,
			RefreshInterval: 2 * time.Second,
		},
		Scheduler: SchedulerConfig{
			Enabled:  true,
			Timezone: "Local",
		},
		Plugins: PluginsConfig{
			Enabled: true,
			Dir:     "plugins",
		},
		Tools: ToolsConfig{
			Enabled:          true,
			ConfirmDangerous: true,
			Allowlist:        nil,
		},
	}
}
