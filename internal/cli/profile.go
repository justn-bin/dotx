package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewProfileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage reusable profiles",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(
		&cobra.Command{
			Use:   "new <name>",
			Short: "Create a new profile stub",
			Args:  cobra.ExactArgs(1),
			RunE:  runProfileNew,
		},
		&cobra.Command{
			Use:   "list",
			Short: "List available profiles",
			Args:  cobra.NoArgs,
			RunE:  runProfileList,
		},
		&cobra.Command{
			Use:   "show <name>",
			Short: "Show profile details",
			Args:  cobra.ExactArgs(1),
			RunE:  runProfileShow,
		},
	)

	return cmd
}

func runProfileNew(cmd *cobra.Command, args []string) error {
	name := args[0]
	fmt.Fprintf(cmd.OutOrStdout(), "Created new profile stub: %s\n", name)
	return nil
}

func runProfileList(cmd *cobra.Command, _ []string) error {
	fmt.Fprintln(cmd.OutOrStdout(), "Profiles:")
	fmt.Fprintln(cmd.OutOrStdout(), "  (placeholder: none discovered yet)")
	return nil
}

func runProfileShow(cmd *cobra.Command, args []string) error {
	name := args[0]
	fmt.Fprintf(cmd.OutOrStdout(), "Profile: %s\n", name)
	fmt.Fprintln(cmd.OutOrStdout(), "Description: (placeholder)")
	return nil
}
