package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bssm-oss/dotx/internal/backup"
	"github.com/bssm-oss/dotx/internal/status"
	"github.com/spf13/cobra"
)

func NewUndoCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "undo",
		Short: "Undo the last preset use",
		Long:  "Undo reverts to the most recent backup recorded by a use operation.",
		Args:  cobra.NoArgs,
		RunE:  runUndo,
	}
}

func runUndo(cmd *cobra.Command, _ []string) error {
	projectRoot, err := os.Getwd()
	if err != nil {
		return err
	}

	state, err := status.Load(projectRoot)
	if err != nil {
		if errors.Is(err, status.ErrNoState) {
			fmt.Fprintln(cmd.OutOrStdout(), "No undo history available yet.")
			return nil
		}
		return err
	}

	last, ok := status.LastBackup(state, projectRoot)
	if !ok {
		fmt.Fprintln(cmd.OutOrStdout(), "No undo history available yet.")
		return nil
	}

	manager := backup.NewManager(projectRoot, filepath.Join(projectRoot, ".dotx", "backups"))
	if err := manager.Restore(backup.Snapshot{ID: last.ID, Path: last.Path}, last.Files...); err != nil {
		return err
	}
	state = status.RecordUndo(state, projectRoot, last.ID)
	if err := status.Save(projectRoot, state); err != nil {
		return err
	}
	if err := os.RemoveAll(last.Path); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Restored backup: %s\n", last.ID)
	if last.Preset != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Undid preset: %s -> %s\n", last.Preset, last.Target)
	}
	return nil
}
