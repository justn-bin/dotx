package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewUndoCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "undo",
		Short: "Undo the last profile application",
		Long:  "Undo reverts to the most recent backup recorded by an apply operation.",
		Args:  cobra.NoArgs,
		RunE:  runUndo,
	}
}

func runUndo(cmd *cobra.Command, _ []string) error {
	fmt.Fprintln(cmd.OutOrStdout(), "No undo history available yet.")
	return nil
}
