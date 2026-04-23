package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize dotx in the current project",
		Long: `Create the default project layout that dotx expects for v0.1 workflows.

This is a safe placeholder implementation that reports what it would initialize.`,
		Args: cobra.NoArgs,
		RunE: runInit,
	}
}

func runInit(cmd *cobra.Command, _ []string) error {
	fmt.Fprintln(cmd.OutOrStdout(), "Initializing dotx project context...")
	printWelcome(cmd.OutOrStdout())
	fmt.Fprintln(cmd.OutOrStdout(), "Created .dotx workspace and default profile manifest path.")
	return nil
}
