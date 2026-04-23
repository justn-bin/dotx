package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/bssm-oss/dotx/internal/preset"
	"github.com/bssm-oss/dotx/internal/store"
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
	s, err := store.New("")
	if err != nil {
		return err
	}

	presetPath, err := s.PresetPath(name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(presetPath); err == nil {
		return fmt.Errorf("preset %q already exists", name)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	p := newCodexPreset(name)
	if err := s.Save(name, p); err != nil {
		return err
	}

	presetDir, err := s.PresetDir(name)
	if err != nil {
		return err
	}
	instructionsPath := filepath.Join(presetDir, "instructions", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(instructionsPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(instructionsPath, []byte(defaultAgentsInstructions(name)), 0o644); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Created preset: %s\n", name)
	fmt.Fprintf(cmd.OutOrStdout(), "Path: %s\n", presetDir)
	return nil
}

func runPresetList(cmd *cobra.Command, _ []string) error {
	s, err := store.New("")
	if err != nil {
		return err
	}
	names, err := s.List()
	if err != nil {
		return err
	}

	fmt.Fprintln(cmd.OutOrStdout(), "Presets:")
	if len(names) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "  none")
		return nil
	}
	for _, name := range names {
		fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", name)
	}
	return nil
}

func runPresetShow(cmd *cobra.Command, args []string) error {
	name := args[0]
	s, err := store.New("")
	if err != nil {
		return err
	}
	p, err := s.Load(name)
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Preset: %s\n", p.Name)
	fmt.Fprintf(cmd.OutOrStdout(), "Version: %s\n", p.Version)
	if p.Description != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Description: %s\n", p.Description)
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Targets:")
	for _, targetName := range sortedTargetNames(p.Targets) {
		target := p.Targets[targetName]
		if target.Project != nil {
			fmt.Fprintf(cmd.OutOrStdout(), "  %s project files: %d\n", targetName, len(target.Project.Files))
		}
		if target.Global != nil {
			fmt.Fprintf(cmd.OutOrStdout(), "  %s global files: %d\n", targetName, len(target.Global.Files))
		}
	}
	return nil
}

func sortedTargetNames(targets map[string]preset.Target) []string {
	names := make([]string, 0, len(targets))
	for name := range targets {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func newCodexPreset(name string) preset.Preset {
	return preset.Preset{
		Name:        name,
		Version:     "0.1.0",
		Description: fmt.Sprintf("%s preset for Codex", name),
		Targets: map[string]preset.Target{
			"codex": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    preset.StrategyMarkdownSection,
						},
					},
				},
			},
		},
	}
}

func defaultAgentsInstructions(name string) string {
	return fmt.Sprintf(`# %s

This project uses the %s dotx preset.
`, name, name)
}
