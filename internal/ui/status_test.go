package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/bssm-oss/dotx/internal/status"
)

func TestRenderStatus(t *testing.T) {
	var out bytes.Buffer
	err := RenderStatus(&out, StatusView{
		ProjectName: "dotx",
		Project: status.Project{
			Root: "/tmp/dotx",
			Targets: []status.Target{
				{Name: "codex", Detected: true},
				{Name: "claude"},
			},
			Profiles: []status.Profile{
				{Name: "senior-reviewer", Target: "codex", Files: []string{"AGENTS.md"}, BackupID: "backup-1"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := out.String()
	for _, want := range []string{
		"Project: dotx",
		"Codex     available",
		"Claude    not configured",
		"senior-reviewer -> codex",
		"files: 1",
		"backup: available",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output missing %q:\n%s", want, got)
		}
	}
}

func TestRenderStatusEmpty(t *testing.T) {
	var out bytes.Buffer
	err := RenderStatus(&out, StatusView{Project: status.Project{Root: "/tmp/dotx"}})
	if err != nil {
		t.Fatal(err)
	}

	got := out.String()
	for _, want := range []string{"Detected targets:\n  none recorded", "Applied profiles:\n  none"} {
		if !strings.Contains(got, want) {
			t.Fatalf("output missing %q:\n%s", want, got)
		}
	}
}
