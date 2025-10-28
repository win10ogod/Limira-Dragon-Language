package commands

import (
	"github.com/spf13/cobra"
)

// NewRootCommand constructs the CLI root.
func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "retroterm",
		Short: "RetroTerm desktop client",
	}

	cmd.AddCommand(newKeyCommand())
	cmd.AddCommand(newChatCommand())

	return cmd
}
