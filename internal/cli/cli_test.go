package cli

import (
	"bytes"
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

	want := []string{"init", "profile", "apply", "status", "undo"}
	for _, name := range want {
		if _, ok := got[name]; !ok {
			t.Fatalf("root command missing %q subcommand", name)
		}
	}
}

func TestApplyRejectsMissingToFlag(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	cmd := NewRootCommand(out, errOut)
	cmd.SetArgs([]string{"apply", "senior-reviewer"})

	err := cmd.Execute()
	if err == nil {
		t.Fatalf("expected error when --to is missing")
	}
	if !strings.Contains(err.Error(), `required flag(s) "to" not set`) {
		t.Fatalf("expected required flag error, got: %v", err)
	}
}

func TestProfileNewRequiresProfileName(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	cmd := NewRootCommand(out, errOut)
	cmd.SetArgs([]string{"profile", "new"})

	err := cmd.Execute()
	if err == nil {
		t.Fatalf("expected error when profile name is omitted")
	}
	if !strings.Contains(err.Error(), "accepts 1 arg(s), received 0") {
		t.Fatalf("expected arg validation error, got: %v", err)
	}
}

func TestApplyDryRunOutput(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	cmd := NewRootCommand(out, errOut)
	cmd.SetArgs([]string{"apply", "senior-reviewer", "--to", "codex", "--dry-run"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "Apply profile: senior-reviewer") {
		t.Fatalf("apply output missing profile line: %q", out.String())
	}
	if !strings.Contains(out.String(), "Dry run only: no files will be written.") {
		t.Fatalf("apply dry-run output missing confirmation: %q", out.String())
	}
}
