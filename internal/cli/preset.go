package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewNewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "new <name>",
		Short: "Create a new preset stub",
		Args:  cobra.ExactArgs(1),
		RunE:  runPresetNew,
	}
}

func NewListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List available presets",
		Args:  cobra.NoArgs,
		RunE:  runPresetList,
	}
}

func NewShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: "Show preset details",
		Args:  cobra.ExactArgs(1),
		RunE:  runPresetShow,
	}
}

func runPresetNew(cmd *cobra.Command, args []string) error {
	name := args[0]
	fmt.Fprintf(cmd.OutOrStdout(), "Created new preset stub: %s\n", name)
	return nil
}

func runPresetList(cmd *cobra.Command, _ []string) error {
	fmt.Fprintln(cmd.OutOrStdout(), "Presets:")
	fmt.Fprintln(cmd.OutOrStdout(), "  (placeholder: none discovered yet)")
	return nil
}

func runPresetShow(cmd *cobra.Command, args []string) error {
	name := args[0]
	fmt.Fprintf(cmd.OutOrStdout(), "Preset: %s\n", name)
	fmt.Fprintln(cmd.OutOrStdout(), "Description: (placeholder)")
	return nil
}
