package commands

import (
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/vengeance/aegis/internal/app"
)

// newConfigCmd inspects the effective, fully-merged configuration. This is the
// first proof that the config layer works end to end: defaults + file + env.
func newConfigCmd(appOf func() *app.Application) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect the effective configuration",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "show",
		Short: "Print the merged configuration as YAML",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := appOf()
			enc := yaml.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent(2)
			defer enc.Close()
			return enc.Encode(a.Config)
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "path",
		Short: "Print key resolved paths",
		Run: func(cmd *cobra.Command, _ []string) {
			a := appOf()
			cmd.Printf("data_dir:   %s\n", a.Config.App.DataDir)
			cmd.Printf("memory.dsn: %s\n", a.Config.Memory.DSN)
			cmd.Printf("plugins:    %s\n", a.Config.Plugins.Dir)
		},
	})

	return cmd
}
