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
	if err := writeCodexPresetSources(presetDir, name); err != nil {
		return err
	}
	if err := writeClaudePresetSources(presetDir, name); err != nil {
		return err
	}
	if err := writeOpenCodePresetSources(presetDir, name); err != nil {
		return err
	}
	if err := writeGeminiPresetSources(presetDir, name); err != nil {
		return err
	}
	if err := writeCopilotPresetSources(presetDir, name); err != nil {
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
		Version:     "0.4.0",
		Description: fmt.Sprintf("%s preset for AI coding agents", name),
		Targets: map[string]preset.Target{
			"codex": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    preset.StrategyMarkdownSection,
						},
						{
							Source:      "codex/config.toml",
							Destination: ".codex/config.toml",
							Strategy:    preset.StrategyTomlMerge,
						},
						{
							Source:      "codex/agents/reviewer.toml",
							Destination: ".codex/agents/reviewer.toml",
							Strategy:    preset.StrategyCopyFile,
						},
						{
							Source:      "skills/reviewer",
							Destination: ".agents/skills/reviewer",
							Strategy:    preset.StrategyCopyDir,
						},
					},
				},
			},
			"claude": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/CLAUDE.md",
							Destination: "CLAUDE.md",
							Strategy:    preset.StrategyMarkdownSection,
						},
						{
							Source:      "claude/settings.json",
							Destination: ".claude/settings.json",
							Strategy:    preset.StrategyJSONMerge,
						},
						{
							Source:      "claude/agents/reviewer.md",
							Destination: ".claude/agents/reviewer.md",
							Strategy:    preset.StrategyCopyFile,
						},
						{
							Source:      "skills/reviewer",
							Destination: ".claude/skills/reviewer",
							Strategy:    preset.StrategyCopyDir,
						},
					},
				},
			},
			"opencode": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    preset.StrategyMarkdownSection,
						},
						{
							Source:      "opencode/opencode.json",
							Destination: "opencode.json",
							Strategy:    preset.StrategyJSONMerge,
						},
						{
							Source:      "opencode/agents/reviewer.md",
							Destination: ".opencode/agents/reviewer.md",
							Strategy:    preset.StrategyCopyFile,
						},
						{
							Source:      "skills/reviewer",
							Destination: ".opencode/skills/reviewer",
							Strategy:    preset.StrategyCopyDir,
						},
					},
				},
			},
			"gemini": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/GEMINI.md",
							Destination: "GEMINI.md",
							Strategy:    preset.StrategyMarkdownSection,
						},
						{
							Source:      "gemini/settings.json",
							Destination: ".gemini/settings.json",
							Strategy:    preset.StrategyJSONMerge,
						},
						{
							Source:      "gemini/commands/review.toml",
							Destination: ".gemini/commands/review.toml",
							Strategy:    preset.StrategyCopyFile,
						},
						{
							Source:      "gemini/agents/reviewer.md",
							Destination: ".gemini/agents/reviewer.md",
							Strategy:    preset.StrategyCopyFile,
						},
					},
				},
			},
			"copilot": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    preset.StrategyMarkdownSection,
						},
						{
							Source:      "copilot/copilot-instructions.md",
							Destination: ".github/copilot-instructions.md",
							Strategy:    preset.StrategyMarkdownSection,
						},
						{
							Source:      "copilot/instructions/review.instructions.md",
							Destination: ".github/instructions/review.instructions.md",
							Strategy:    preset.StrategyCopyFile,
						},
						{
							Source:      "copilot/agents/reviewer.agent.md",
							Destination: ".github/agents/reviewer.agent.md",
							Strategy:    preset.StrategyCopyFile,
						},
					},
				},
			},
		},
	}
}

func writeCodexPresetSources(presetDir string, name string) error {
	files := map[string]string{
		filepath.Join("instructions", "AGENTS.md"):        defaultAgentsInstructions(name),
		filepath.Join("codex", "config.toml"):             defaultCodexConfig(name),
		filepath.Join("codex", "agents", "reviewer.toml"): defaultCodexAgent(name),
		filepath.Join("skills", "reviewer", "SKILL.md"):   defaultCodexSkill(name),
	}

	for relative, content := range files {
		path := filepath.Join(presetDir, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeClaudePresetSources(presetDir string, name string) error {
	files := map[string]string{
		filepath.Join("instructions", "CLAUDE.md"):       defaultClaudeInstructions(name),
		filepath.Join("claude", "settings.json"):         defaultClaudeSettings(),
		filepath.Join("claude", "agents", "reviewer.md"): defaultClaudeAgent(name),
	}

	for relative, content := range files {
		path := filepath.Join(presetDir, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeOpenCodePresetSources(presetDir string, name string) error {
	files := map[string]string{
		filepath.Join("opencode", "opencode.json"):         defaultOpenCodeConfig(),
		filepath.Join("opencode", "agents", "reviewer.md"): defaultOpenCodeAgent(name),
	}

	for relative, content := range files {
		path := filepath.Join(presetDir, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeGeminiPresetSources(presetDir string, name string) error {
	files := map[string]string{
		filepath.Join("instructions", "GEMINI.md"):         defaultGeminiInstructions(name),
		filepath.Join("gemini", "settings.json"):           defaultGeminiSettings(),
		filepath.Join("gemini", "commands", "review.toml"): defaultGeminiCommand(name),
		filepath.Join("gemini", "agents", "reviewer.md"):   defaultGeminiAgent(name),
	}

	for relative, content := range files {
		path := filepath.Join(presetDir, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeCopilotPresetSources(presetDir string, name string) error {
	files := map[string]string{
		filepath.Join("copilot", "copilot-instructions.md"):                defaultCopilotInstructions(name),
		filepath.Join("copilot", "instructions", "review.instructions.md"): defaultCopilotReviewInstructions(name),
		filepath.Join("copilot", "agents", "reviewer.agent.md"):            defaultCopilotAgent(name),
	}

	for relative, content := range files {
		path := filepath.Join(presetDir, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func defaultAgentsInstructions(name string) string {
	return fmt.Sprintf(`# %s

This project uses the %s dotx preset.
`, name, name)
}

func defaultCodexConfig(name string) string {
	return fmt.Sprintf(`# Generated by dotx for %s.
`, name)
}

func defaultCodexAgent(name string) string {
	return fmt.Sprintf(`# Generated by dotx for %s.
name = "reviewer"
description = "Default reviewer agent for the %s preset."
prompt = "Review the current change with concise, actionable feedback."
`, name, name)
}

func defaultCodexSkill(name string) string {
	return fmt.Sprintf(`# Reviewer

Use this skill when the %s preset needs focused code review feedback.
`, name)
}

func defaultClaudeInstructions(name string) string {
	return fmt.Sprintf(`# %s

This project uses the %s dotx preset for Claude Code.
`, name, name)
}

func defaultClaudeSettings() string {
	return `{
  "includeGitInstructions": true
}
`
}

func defaultClaudeAgent(name string) string {
	return fmt.Sprintf(`---
description: Reviews code changes for correctness, maintainability, and risk.
tools:
  bash: false
---

You are the reviewer agent for the %s preset.

Focus on bugs, regressions, missing tests, and risky assumptions.
`, name)
}

func defaultOpenCodeConfig() string {
	return `{
  "instructions": ["AGENTS.md"]
}
`
}

func defaultOpenCodeAgent(name string) string {
	return fmt.Sprintf(`# Reviewer

You are the reviewer agent for the %s preset.

Review code changes for correctness, maintainability, and test coverage.
`, name)
}

func defaultGeminiInstructions(name string) string {
	return fmt.Sprintf(`# %s

This project uses the %s dotx preset for Gemini CLI.
`, name, name)
}

func defaultGeminiSettings() string {
	return `{
  "telemetry": {
    "enabled": false
  }
}
`
}

func defaultGeminiCommand(name string) string {
	return fmt.Sprintf(`description = "Review the current project changes with the %s preset."
prompt = "Review the current change for correctness, maintainability, and missing tests."
`, name)
}

func defaultGeminiAgent(name string) string {
	return fmt.Sprintf(`# Reviewer

You are the reviewer agent for the %s preset.

Focus on concrete risks, regressions, and missing tests.
`, name)
}

func defaultCopilotInstructions(name string) string {
	return fmt.Sprintf(`# %s

This project uses the %s dotx preset for GitHub Copilot.
`, name, name)
}

func defaultCopilotReviewInstructions(name string) string {
	return fmt.Sprintf(`---
applyTo: "**/*"
---

# %s Review Instructions

Review changes for correctness, maintainability, and missing tests.
`, name)
}

func defaultCopilotAgent(name string) string {
	return fmt.Sprintf(`---
name: reviewer
description: Review changes for correctness, maintainability, and missing tests.
---

You are the reviewer agent for the %s preset.
`, name)
}
