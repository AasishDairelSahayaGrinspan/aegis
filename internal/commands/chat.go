package commands

import (
	"github.com/spf13/cobra"

	"github.com/vengeance/aegis/internal/app"
)

// newChatCmd is a placeholder for the interactive AI experience delivered in
// Phase 2 (AI chat, streaming, conversation, memory). It is wired now so the
// command surface is stable and discoverable from the start.
func newChatCmd(appOf func() *app.Application) *cobra.Command {
	return &cobra.Command{
		Use:   "chat",
		Short: "Talk to Aegis (interactive AI — arrives in Phase 2)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := appOf()
			cmd.Printf("%s is awake, but the conversation engine lands in Phase 2.\n",
				a.Config.App.Name)
			cmd.Printf("Active provider configured: %s\n", a.Config.AI.Provider)
			cmd.Println("Next phase wires the LLM interface, streaming, and memory.")
			return nil
		},
	}
}
