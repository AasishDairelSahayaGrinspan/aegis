// Package app is Aegis's composition root helper. It assembles the long-lived
// dependencies — configuration, logger, event bus, and the agent supervisor —
// into a single Application value that the CLI commands operate on.
//
// This is the one place permitted to know about many concrete implementations
// at once; everything it wires together communicates through interfaces. Keeping
// construction here means the rest of the codebase receives ready-made
// dependencies and never reaches for globals.
package app

import (
	"context"
	"fmt"

	"github.com/vengeance/aegis/internal/config"
	"github.com/vengeance/aegis/internal/core"
	"github.com/vengeance/aegis/internal/logger"
	"github.com/vengeance/aegis/pkg/event"
)

// Application holds the wired dependencies shared across commands. It is
// constructed once per process invocation by New.
type Application struct {
	Config     config.Config
	Log        logger.Logger
	Bus        *event.Bus
	Supervisor *core.Supervisor
}

// Options parameterizes construction of the Application.
type Options struct {
	// ConfigFile is an explicit config path; empty triggers path search.
	ConfigFile string
	// LogLevelOverride, when non-empty, overrides the configured log level
	// (used by a global --verbose/--log-level flag).
	LogLevelOverride string
}

// New loads configuration and constructs the core dependencies. It does not
// start any background agents; call Application.Start for that. The returned
// Application's Log is safe to use immediately.
func New(opts Options) (*Application, error) {
	cfg, err := config.Load(config.LoadOptions{File: opts.ConfigFile})
	if err != nil {
		return nil, err
	}

	logLevel := cfg.Logger.Level
	if opts.LogLevelOverride != "" {
		logLevel = opts.LogLevelOverride
	}

	log, err := logger.New(logger.Options{
		Level:       logLevel,
		Encoding:    cfg.Logger.Encoding,
		OutputPaths: cfg.Logger.Outputs,
		Development: cfg.App.Environment == "development",
	})
	if err != nil {
		return nil, fmt.Errorf("app: init logger: %w", err)
	}

	bus := event.New(256)
	sup := core.NewSupervisor(log, defaultGraceTimeout)

	log.Info("application initialized",
		logger.String("name", cfg.App.Name),
		logger.String("env", cfg.App.Environment),
		logger.String("provider", cfg.AI.Provider),
	)

	return &Application{
		Config:     cfg,
		Log:        log,
		Bus:        bus,
		Supervisor: sup,
	}, nil
}

// Start launches all registered background agents under the given context.
// Agents are registered by higher layers (later phases) before Start is called.
func (a *Application) Start(ctx context.Context) {
	a.Supervisor.Start(ctx)
}

// Shutdown initiates graceful teardown of background agents and flushes logs.
// It blocks until agents have stopped or the grace period elapses.
func (a *Application) Shutdown() {
	a.Supervisor.Shutdown()
	if err := a.Supervisor.Wait(); err != nil {
		a.Log.Warn("supervisor wait", logger.Err(err))
	}
	a.Bus.Close()
	// Sync errors on stderr/stdout are benign on some platforms; ignore.
	_ = a.Log.Sync()
}
