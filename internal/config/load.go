package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// LoadOptions controls how configuration is discovered and merged.
type LoadOptions struct {
	// File, when non-empty, is an explicit config file path. If set, it must
	// exist and parse; a missing explicit file is an error.
	File string
	// SearchPaths are directories scanned for "aegis.yaml" when File is empty.
	// A not-found result is not an error: defaults are used.
	SearchPaths []string
	// EnvPrefix is the prefix for environment overrides (default "AEGIS").
	EnvPrefix string
}

// DefaultSearchPaths returns the conventional locations for aegis.yaml:
// the current directory, ./configs, and ~/.aegis.
func DefaultSearchPaths() []string {
	paths := []string{".", "configs"}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".aegis"))
	}
	return paths
}

// Load builds a Config by overlaying file and environment values onto Defaults.
//
// Precedence (lowest to highest): Defaults() < config file < environment.
// Environment keys use the prefix and underscore-delimited paths, e.g.
// AEGIS_AI_PROVIDER, AEGIS_LOGGER_LEVEL.
func Load(opts LoadOptions) (Config, error) {
	if opts.EnvPrefix == "" {
		opts.EnvPrefix = "AEGIS"
	}
	if len(opts.SearchPaths) == 0 {
		opts.SearchPaths = DefaultSearchPaths()
	}

	v := viper.New()
	v.SetConfigType("yaml")

	// Seed Viper with defaults so unset keys fall back deterministically and
	// env binding works for keys absent from the file.
	if err := seedDefaults(v, Defaults()); err != nil {
		return Config{}, fmt.Errorf("config: seed defaults: %w", err)
	}

	// Environment overrides. AutomaticEnv plus a key replacer maps nested keys
	// like "ai.provider" to AEGIS_AI_PROVIDER.
	v.SetEnvPrefix(opts.EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if opts.File != "" {
		v.SetConfigFile(opts.File)
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("config: read %q: %w", opts.File, err)
		}
	} else {
		v.SetConfigName("aegis")
		for _, p := range opts.SearchPaths {
			v.AddConfigPath(p)
		}
		if err := v.ReadInConfig(); err != nil {
			var notFound viper.ConfigFileNotFoundError
			if !errors.As(err, &notFound) {
				return Config{}, fmt.Errorf("config: read: %w", err)
			}
			// No file found: defaults + env only. Not an error.
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: unmarshal: %w", err)
	}

	cfg.normalize()

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("config: invalid: %w", err)
	}
	return cfg, nil
}

// seedDefaults pushes every default value into Viper as a default so that env
// binding and precedence behave correctly even without a config file. It does
// so by round-tripping the defaults through Viper's own merge.
func seedDefaults(v *viper.Viper, def Config) error {
	v.SetDefault("app.name", def.App.Name)
	v.SetDefault("app.data_dir", def.App.DataDir)
	v.SetDefault("app.environment", def.App.Environment)

	v.SetDefault("logger.level", def.Logger.Level)
	v.SetDefault("logger.encoding", def.Logger.Encoding)
	v.SetDefault("logger.outputs", def.Logger.Outputs)

	v.SetDefault("ai.provider", def.AI.Provider)
	v.SetDefault("ai.temperature", def.AI.Temperature)
	v.SetDefault("ai.max_tokens", def.AI.MaxTokens)
	v.SetDefault("ai.providers", def.AI.Providers)

	v.SetDefault("memory.driver", def.Memory.Driver)
	v.SetDefault("memory.dsn", def.Memory.DSN)
	v.SetDefault("memory.max_conversations", def.Memory.MaxConversations)

	v.SetDefault("ui.theme", def.UI.Theme)
	v.SetDefault("ui.mouse", def.UI.Mouse)
	v.SetDefault("ui.animations", def.UI.Animations)
	v.SetDefault("ui.refresh_interval", def.UI.RefreshInterval)

	v.SetDefault("scheduler.enabled", def.Scheduler.Enabled)
	v.SetDefault("scheduler.timezone", def.Scheduler.Timezone)

	v.SetDefault("plugins.enabled", def.Plugins.Enabled)
	v.SetDefault("plugins.dir", def.Plugins.Dir)

	v.SetDefault("tools.enabled", def.Tools.Enabled)
	v.SetDefault("tools.confirm_dangerous", def.Tools.ConfirmDangerous)
	v.SetDefault("tools.allowlist", def.Tools.Allowlist)
	return nil
}

// normalize resolves filesystem paths and applies cross-field conventions after
// unmarshalling. It expands "~" in DataDir and resolves relative storage paths
// underneath it.
func (c *Config) normalize() {
	c.App.DataDir = expandHome(c.App.DataDir)

	if c.Memory.DSN != "" && !filepath.IsAbs(c.Memory.DSN) {
		c.Memory.DSN = filepath.Join(c.App.DataDir, c.Memory.DSN)
	}
	if c.Plugins.Dir != "" && !filepath.IsAbs(c.Plugins.Dir) {
		c.Plugins.Dir = filepath.Join(c.App.DataDir, c.Plugins.Dir)
	}
}

// expandHome replaces a leading "~" with the current user's home directory.
func expandHome(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			if path == "~" {
				return home
			}
			return filepath.Join(home, path[2:])
		}
	}
	return path
}
