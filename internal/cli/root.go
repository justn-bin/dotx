package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/bssm-oss/dotx/internal/version"
	"github.com/spf13/cobra"
)

func NewRootCommand(out, errOut io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "dotx",
		Short:   "dotx manages reusable presets for AI coding agents.",
		Version: version.String(),
		Long: `dotx manages reusable presets for AI coding agents.

Current releases support project presets for Codex, Claude Code, OpenCode,
Gemini CLI, and GitHub Copilot, with backup, status, and undo workflows.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.SetOut(out)
	cmd.SetErr(errOut)
	cmd.SetVersionTemplate("{{ .Version }}\n")

	cmd.AddCommand(
		NewInitCommand(),
		NewNewCommand(),
		NewListCommand(),
		NewShowCommand(),
		NewUseCommand(),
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
