// Package commands defines Aegis's Cobra command tree. The root command builds
// the shared Application during PersistentPreRunE and exposes it to subcommands
// through a small context, keeping construction in one place and out of main.
package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/vengeance/aegis/internal/app"
)

// CLI bundles the root command with the Application it constructs, so main can
// wire signal handling and shutdown around Execute.
type CLI struct {
	root *cobra.Command
	app  *app.Application

	// flags
	cfgFile  string
	logLevel string
}

// NewCLI assembles the full command tree. The Application is not built until a
// command actually runs (in PersistentPreRunE), so `--help` and `version` stay
// fast and never require a valid environment.
func NewCLI(version, commit, date string) *CLI {
	c := &CLI{}

	c.root = &cobra.Command{
		Use:           "aegis",
		Short:         "Aegis — your terminal operating companion",
		Long:          banner,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// The version command and help do not need the Application.
			if cmd.Name() == "version" || cmd.Name() == "help" {
				return nil
			}
			a, err := app.New(app.Options{
				ConfigFile:       c.cfgFile,
				LogLevelOverride: c.logLevel,
			})
			if err != nil {
				return fmt.Errorf("startup failed: %w", err)
			}
			c.app = a
			return nil
		},
		PersistentPostRun: func(_ *cobra.Command, _ []string) {
			if c.app != nil {
				c.app.Shutdown()
			}
		},
	}

	pf := c.root.PersistentFlags()
	pf.StringVar(&c.cfgFile, "config", "", "path to config file (default: search ., ./configs, ~/.aegis)")
	pf.StringVar(&c.logLevel, "log-level", "", "override log level: debug|info|warn|error")

	// Subcommands. Each receives an accessor to the lazily-built Application.
	c.root.AddCommand(
		newVersionCmd(version, commit, date),
		newConfigCmd(c.application),
		newRunCmd(c.application),
		newChatCmd(c.application),
	)

	return c
}

// application returns the constructed Application. It is passed to subcommands
// as a func so they observe the value built in PersistentPreRunE rather than a
// nil captured at construction time.
func (c *CLI) application() *app.Application { return c.app }

// Execute runs the command tree against the given context and arguments.
func (c *CLI) Execute(ctx context.Context) error {
	return c.root.ExecuteContext(ctx)
}

const banner = `Aegis — a terminal operating companion.

Not a chatbot. A companion that remembers, learns, executes, and automates —
living inside your terminal. This is the Phase 1 foundation: configuration,
structured logging, lifecycle, and the command surface. AI, memory, dashboard,
tools, plugins, and agents arrive in later phases.`
