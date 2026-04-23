package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

func NewRootCommand(out, errOut io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dotx",
		Short: "dotx manages reusable profiles for AI coding agents.",
		Long: `dotx manages reusable profiles for AI coding agents.

v0.1 currently focuses on profile operations and local Codex project projections.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.SetOut(out)
	cmd.SetErr(errOut)

	cmd.AddCommand(
		NewInitCommand(),
		NewProfileCommand(),
		NewApplyCommand(),
		NewStatusCommand(),
		NewUndoCommand(),
	)

	return cmd
}

func printWelcome(out io.Writer) {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(out, "Failed to determine current directory.")
		return
	}
	fmt.Fprintf(out, "dotx configured for %s\n", cwd)
}
