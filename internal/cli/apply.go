package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewApplyCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply <profile>",
		Short: "Apply a profile to a target",
		Long: `Apply applies the selected profile and prints a planned set of changes.

The CLI is intentionally reversible and confirms before writing unless --yes is set.`,
		Args: cobra.ExactArgs(1),
		RunE: runApply,
	}

	cmd.Flags().String("to", "", "Target to apply to (required, e.g. --to codex)")
	cmd.Flags().Bool("dry-run", false, "Show the planned changes without writing files")
	cmd.Flags().Bool("yes", false, "Skip confirmation before applying")
	_ = cmd.MarkFlagRequired("to")

	return cmd
}

func runApply(cmd *cobra.Command, args []string) error {
	profileName := args[0]

	to, _ := cmd.Flags().GetString("to")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	yes, _ := cmd.Flags().GetBool("yes")

	fmt.Fprintln(cmd.OutOrStdout(), "Apply profile:", profileName)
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
	fmt.Fprintln(cmd.OutOrStdout(), "Apply changes? [y/N]")
	if yes {
		fmt.Fprintln(cmd.OutOrStdout(), "Auto-affirmed by --yes.")
	}

	return nil
}
