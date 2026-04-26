package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bssm-oss/dotx/internal/status"
	"github.com/spf13/cobra"
)

func NewInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize dotx in the current project",
		Long: `Create the default project layout that dotx expects for preset workflows.

This creates the local .dotx state and backup directories.`,
		Args: cobra.NoArgs,
		RunE: runInit,
	}
}

func runInit(cmd *cobra.Command, _ []string) error {
	projectRoot, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(projectRoot, ".dotx", "backups"), 0o755); err != nil {
		return err
	}
	state, err := status.LoadOrNew(projectRoot)
	if err != nil {
		return err
	}
	state = status.RecordTargets(state, projectRoot, detectTargets(projectRoot))
	if err := status.Save(projectRoot, state); err != nil {
		return err
	}

	fmt.Fprintln(cmd.OutOrStdout(), "Initialized dotx project context.")
	printWelcome(cmd.OutOrStdout())
	fmt.Fprintln(cmd.OutOrStdout(), "Created .dotx/state.json and .dotx/backups.")
	return nil
}
