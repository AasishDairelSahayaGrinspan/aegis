package commands

import (
	"runtime"

	"github.com/spf13/cobra"
)

// newVersionCmd prints build metadata injected at link time via -ldflags.
func newVersionCmd(version, commit, date string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version and build information",
		Run: func(cmd *cobra.Command, _ []string) {
			out := cmd.OutOrStdout()
			cmd.Printf("Aegis %s\n", version)
			cmd.Printf("  commit:    %s\n", commit)
			cmd.Printf("  built:     %s\n", date)
			cmd.Printf("  go:        %s\n", runtime.Version())
			cmd.Printf("  platform:  %s/%s\n", runtime.GOOS, runtime.GOARCH)
			_ = out
		},
	}
}
