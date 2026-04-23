package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewRootCommandHasExpectedSubcommands(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	cmd := NewRootCommand(out, errOut)

	got := make(map[string]struct{})
	for _, c := range cmd.Commands() {
		got[c.Name()] = struct{}{}
	}

	want := []string{"init", "new", "list", "show", "use", "status", "undo"}
	for _, name := range want {
		if _, ok := got[name]; !ok {
			t.Fatalf("root command missing %q subcommand", name)
		}
	}
}

func TestUseRejectsMissingToFlag(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	cmd := NewRootCommand(out, errOut)
	cmd.SetArgs([]string{"use", "senior-reviewer"})

	err := cmd.Execute()
	if err == nil {
		t.Fatalf("expected error when --to is missing")
	}
	if !strings.Contains(err.Error(), `required flag(s) "to" not set`) {
		t.Fatalf("expected required flag error, got: %v", err)
	}
}

func TestNewRequiresPresetName(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	cmd := NewRootCommand(out, errOut)
	cmd.SetArgs([]string{"new"})

	err := cmd.Execute()
	if err == nil {
		t.Fatalf("expected error when preset name is omitted")
	}
	if !strings.Contains(err.Error(), "accepts 1 arg(s), received 0") {
		t.Fatalf("expected arg validation error, got: %v", err)
	}
}

func TestUseDryRunOutput(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := executeCommand(t, "new", "senior-reviewer"); err != nil {
		t.Fatalf("new preset: %v", err)
	}
	t.Chdir(t.TempDir())

	out, err := executeCommand(t, "use", "senior-reviewer", "--to", "codex", "--dry-run")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "Use preset: senior-reviewer") {
		t.Fatalf("use output missing preset line: %q", out)
	}
	if !strings.Contains(out, "create  AGENTS.md") {
		t.Fatalf("use output missing planned operation: %q", out)
	}
	if !strings.Contains(out, "Dry run only: no files will be written.") {
		t.Fatalf("use dry-run output missing confirmation: %q", out)
	}
}

func TestPresetCommandsUseStore(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	out, err := executeCommand(t, "new", "starter")
	if err != nil {
		t.Fatalf("new preset: %v", err)
	}
	if !strings.Contains(out, "Created preset: starter") {
		t.Fatalf("new output mismatch: %q", out)
	}
	if _, err := os.Stat(filepath.Join(home, ".dotx", "presets", "starter", "preset.yaml")); err != nil {
		t.Fatalf("preset.yaml was not created: %v", err)
	}

	out, err = executeCommand(t, "list")
	if err != nil {
		t.Fatalf("list presets: %v", err)
	}
	if !strings.Contains(out, "starter") {
		t.Fatalf("list output missing preset: %q", out)
	}

	out, err = executeCommand(t, "show", "starter")
	if err != nil {
		t.Fatalf("show preset: %v", err)
	}
	for _, want := range []string{
		"Preset: starter",
		"Version: 0.4.0",
		"codex project files: 4",
		"claude project files: 4",
		"opencode project files: 4",
		"gemini project files: 4",
		"copilot project files: 4",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("show output missing %q: %q", want, out)
		}
	}
}

func TestUseGeminiWritesProjectFilesAndState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := executeCommand(t, "new", "gemini-reviewer"); err != nil {
		t.Fatalf("new preset: %v", err)
	}

	projectRoot := t.TempDir()
	t.Chdir(projectRoot)
	out, err := executeCommand(t, "use", "gemini-reviewer", "--to", "gemini", "--yes")
	if err != nil {
		t.Fatalf("use preset: %v\noutput:\n%s", err, out)
	}
	for _, path := range []string{
		"GEMINI.md",
		".gemini/settings.json",
		".gemini/commands/review.toml",
		".gemini/agents/reviewer.md",
	} {
		if _, err := os.Stat(filepath.Join(projectRoot, path)); err != nil {
			t.Fatalf("%s was not written: %v", path, err)
		}
	}
	statusOut, err := executeCommand(t, "status")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	for _, want := range []string{"Gemini    available", "gemini-reviewer -> gemini"} {
		if !strings.Contains(statusOut, want) {
			t.Fatalf("status output missing %q: %q", want, statusOut)
		}
	}
}

func TestUseCopilotWritesProjectFilesAndState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := executeCommand(t, "new", "copilot-reviewer"); err != nil {
		t.Fatalf("new preset: %v", err)
	}

	projectRoot := t.TempDir()
	t.Chdir(projectRoot)
	out, err := executeCommand(t, "use", "copilot-reviewer", "--to", "copilot", "--yes")
	if err != nil {
		t.Fatalf("use preset: %v\noutput:\n%s", err, out)
	}
	for _, path := range []string{
		"AGENTS.md",
		".github/copilot-instructions.md",
		".github/instructions/review.instructions.md",
		".github/agents/reviewer.agent.md",
	} {
		if _, err := os.Stat(filepath.Join(projectRoot, path)); err != nil {
			t.Fatalf("%s was not written: %v", path, err)
		}
	}
	statusOut, err := executeCommand(t, "status")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	for _, want := range []string{"Copilot   available", "copilot-reviewer -> copilot"} {
		if !strings.Contains(statusOut, want) {
			t.Fatalf("status output missing %q: %q", want, statusOut)
		}
	}
}

func TestUseOpenCodeWritesProjectFilesAndState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := executeCommand(t, "new", "opencode-reviewer"); err != nil {
		t.Fatalf("new preset: %v", err)
	}

	projectRoot := t.TempDir()
	t.Chdir(projectRoot)
	out, err := executeCommand(t, "use", "opencode-reviewer", "--to", "opencode", "--yes")
	if err != nil {
		t.Fatalf("use preset: %v\noutput:\n%s", err, out)
	}
	if !strings.Contains(out, "Preset used successfully.") {
		t.Fatalf("use output missing success: %q", out)
	}
	for _, path := range []string{
		"AGENTS.md",
		"opencode.json",
		".opencode/agents/reviewer.md",
		".opencode/skills/reviewer/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(projectRoot, path)); err != nil {
			t.Fatalf("%s was not written: %v", path, err)
		}
	}
	statusOut, err := executeCommand(t, "status")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	for _, want := range []string{"OpenCode  available", "opencode-reviewer -> opencode"} {
		if !strings.Contains(statusOut, want) {
			t.Fatalf("status output missing %q: %q", want, statusOut)
		}
	}
}

func TestUseClaudeWritesProjectFilesAndState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := executeCommand(t, "new", "claude-reviewer"); err != nil {
		t.Fatalf("new preset: %v", err)
	}

	projectRoot := t.TempDir()
	t.Chdir(projectRoot)
	out, err := executeCommand(t, "use", "claude-reviewer", "--to", "claude", "--yes")
	if err != nil {
		t.Fatalf("use preset: %v\noutput:\n%s", err, out)
	}
	if !strings.Contains(out, "Preset used successfully.") {
		t.Fatalf("use output missing success: %q", out)
	}
	for _, path := range []string{
		"CLAUDE.md",
		".claude/settings.json",
		".claude/agents/reviewer.md",
		".claude/skills/reviewer/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(projectRoot, path)); err != nil {
			t.Fatalf("%s was not written: %v", path, err)
		}
	}
	statusOut, err := executeCommand(t, "status")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	for _, want := range []string{"Claude    available", "claude-reviewer -> claude"} {
		if !strings.Contains(statusOut, want) {
			t.Fatalf("status output missing %q: %q", want, statusOut)
		}
	}
}

func TestUseYesWritesProjectFilesAndState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := executeCommand(t, "new", "writer"); err != nil {
		t.Fatalf("new preset: %v", err)
	}

	projectRoot := t.TempDir()
	t.Chdir(projectRoot)
	out, err := executeCommand(t, "use", "writer", "--to", "codex", "--yes")
	if err != nil {
		t.Fatalf("use preset: %v\noutput:\n%s", err, out)
	}
	if !strings.Contains(out, "Preset used successfully.") {
		t.Fatalf("use output missing success: %q", out)
	}

	agents, err := os.ReadFile(filepath.Join(projectRoot, "AGENTS.md"))
	if err != nil {
		t.Fatalf("AGENTS.md was not written: %v", err)
	}
	if !strings.Contains(string(agents), "dotx:start preset=writer target=codex") {
		t.Fatalf("AGENTS.md missing dotx marker: %s", agents)
	}
	if _, err := os.Stat(filepath.Join(projectRoot, ".dotx", "state.json")); err != nil {
		t.Fatalf("state was not written: %v", err)
	}
	for _, path := range []string{
		".codex/config.toml",
		".codex/agents/reviewer.toml",
		".agents/skills/reviewer/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(projectRoot, path)); err != nil {
			t.Fatalf("%s was not written: %v", path, err)
		}
	}
}

func TestStatusAndUndoUseProjectState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := executeCommand(t, "new", "reversible"); err != nil {
		t.Fatalf("new preset: %v", err)
	}

	projectRoot := t.TempDir()
	t.Chdir(projectRoot)
	if _, err := executeCommand(t, "use", "reversible", "--to", "codex", "--yes"); err != nil {
		t.Fatalf("use preset: %v", err)
	}

	out, err := executeCommand(t, "status")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	for _, want := range []string{"Codex     available", "reversible -> codex", "files: 4", "backup: available"} {
		if !strings.Contains(out, want) {
			t.Fatalf("status output missing %q: %q", want, out)
		}
	}

	out, err = executeCommand(t, "undo")
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	if !strings.Contains(out, "Undid preset: reversible -> codex") {
		t.Fatalf("undo output mismatch: %q", out)
	}
	for _, path := range []string{
		"AGENTS.md",
		".codex/config.toml",
		".codex/agents/reviewer.toml",
		".agents/skills/reviewer",
	} {
		if _, err := os.Stat(filepath.Join(projectRoot, path)); !os.IsNotExist(err) {
			t.Fatalf("%s should be removed by undo, err=%v", path, err)
		}
	}

	out, err = executeCommand(t, "status")
	if err != nil {
		t.Fatalf("status after undo: %v", err)
	}
	if !strings.Contains(out, "Active presets:\n  none") {
		t.Fatalf("status after undo should have no active presets: %q", out)
	}
}

func executeCommand(t *testing.T, args ...string) (string, error) {
	t.Helper()
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	cmd := NewRootCommand(out, errOut)
	cmd.SetArgs(args)
	cmd.SetIn(strings.NewReader("y\n"))
	err := cmd.Execute()
	return out.String(), err
}
