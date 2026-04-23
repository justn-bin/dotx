package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show detected targets and applied profile state",
		Long:  "Display current project scope and the available/active targets.",
		Args:  cobra.NoArgs,
		RunE:  runStatus,
	}
}

func runStatus(cmd *cobra.Command, _ []string) error {
	fmt.Fprintln(cmd.OutOrStdout(), "Project: dotx")
	fmt.Fprintln(cmd.OutOrStdout(), "")
	fmt.Fprintln(cmd.OutOrStdout(), "Detected targets:")
	fmt.Fprintln(cmd.OutOrStdout(), "  Codex     available")
	fmt.Fprintln(cmd.OutOrStdout(), "  Claude    not configured")
	fmt.Fprintln(cmd.OutOrStdout(), "  OpenCode  not configured")
	fmt.Fprintln(cmd.OutOrStdout(), "")
	fmt.Fprintln(cmd.OutOrStdout(), "Applied profiles:")
	fmt.Fprintln(cmd.OutOrStdout(), "  (placeholder)")
	return nil
}
