package config

import (
	"fmt"
	"strings"
)

// knownLevels and knownEncodings mirror what the logger adapter accepts. They
// are duplicated here (rather than imported) to keep config dependency-free.
var (
	knownLevels    = map[string]bool{"debug": true, "info": true, "warn": true, "warning": true, "error": true}
	knownEncodings = map[string]bool{"console": true, "json": true}
	knownDrivers   = map[string]bool{"sqlite": true, "pgvector": true}
)

// Validate checks the configuration for internal consistency and returns a
// descriptive error on the first problem found. It is called automatically by
// Load but is exported so callers constructing a Config by hand can verify it.
func (c Config) Validate() error {
	if strings.TrimSpace(c.App.Name) == "" {
		return fmt.Errorf("app.name must not be empty")
	}
	if c.App.DataDir == "" {
		return fmt.Errorf("app.data_dir must not be empty")
	}

	if !knownLevels[strings.ToLower(c.Logger.Level)] {
		return fmt.Errorf("logger.level %q is not one of debug|info|warn|error", c.Logger.Level)
	}
	if !knownEncodings[strings.ToLower(c.Logger.Encoding)] {
		return fmt.Errorf("logger.encoding %q is not one of console|json", c.Logger.Encoding)
	}

	if c.AI.Provider == "" {
		return fmt.Errorf("ai.provider must be set")
	}
	if _, ok := c.AI.Providers[c.AI.Provider]; !ok {
		return fmt.Errorf("ai.provider %q has no entry under ai.providers", c.AI.Provider)
	}
	if c.AI.Temperature < 0 || c.AI.Temperature > 2 {
		return fmt.Errorf("ai.temperature %.2f out of range [0,2]", c.AI.Temperature)
	}
	if c.AI.MaxTokens <= 0 {
		return fmt.Errorf("ai.max_tokens must be positive, got %d", c.AI.MaxTokens)
	}

	if !knownDrivers[strings.ToLower(c.Memory.Driver)] {
		return fmt.Errorf("memory.driver %q is not one of sqlite|pgvector", c.Memory.Driver)
	}
	if c.Memory.DSN == "" {
		return fmt.Errorf("memory.dsn must not be empty")
	}

	if c.UI.RefreshInterval <= 0 {
		return fmt.Errorf("ui.refresh_interval must be positive")
	}

	return nil
}
