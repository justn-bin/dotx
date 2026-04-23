package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewUseCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "use <preset>",
		Short: "Use a preset with a target",
		Long: `Use activates the selected preset for a target and prints a planned set of changes.

The CLI is intentionally reversible and confirms before writing unless --yes is set.`,
		Args: cobra.ExactArgs(1),
		RunE: runUse,
	}

	cmd.Flags().String("to", "", "Target to use (required, e.g. --to codex)")
	cmd.Flags().Bool("dry-run", false, "Show the planned changes without writing files")
	cmd.Flags().Bool("yes", false, "Skip confirmation before writing")
	_ = cmd.MarkFlagRequired("to")

	return cmd
}

func runUse(cmd *cobra.Command, args []string) error {
	presetName := args[0]

	to, _ := cmd.Flags().GetString("to")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	yes, _ := cmd.Flags().GetBool("yes")

	fmt.Fprintln(cmd.OutOrStdout(), "Use preset:", presetName)
	fmt.Fprintln(cmd.OutOrStdout(), "Target:", to)
	fmt.Fprintln(cmd.OutOrStdout(), "Scope: project")
	fmt.Fprintln(cmd.OutOrStdout(), "")
	fmt.Fprintln(cmd.OutOrStdout(), "Plan:")
	fmt.Fprintln(cmd.OutOrStdout(), "  (placeholder)")
	fmt.Fprintln(cmd.OutOrStdout(), "")
	fmt.Fprintln(cmd.OutOrStdout(), "Backup:")
	fmt.Fprintln(cmd.OutOrStdout(), "  .dotx/backups/<timestamp>")

	if dryRun {
		fmt.Fprintln(cmd.OutOrStdout(), "")
		fmt.Fprintln(cmd.OutOrStdout(), "Dry run only: no files will be written.")
		return nil
	}

	fmt.Fprintln(cmd.OutOrStdout(), "")
	fmt.Fprintln(cmd.OutOrStdout(), "Use this preset? [y/N]")
	if yes {
		fmt.Fprintln(cmd.OutOrStdout(), "Auto-affirmed by --yes.")
	}

	return nil
}
