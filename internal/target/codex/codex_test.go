package codex

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/preset"
)

func TestDetect(t *testing.T) {
	t.Run("AGENTS.md", func(t *testing.T) {
		projectRoot := t.TempDir()
		if err := os.WriteFile(filepath.Join(projectRoot, "AGENTS.md"), []byte(""), 0o644); err != nil {
			t.Fatalf("write AGENTS.md: %v", err)
		}

		adapter := Adapter{}
		got := adapter.Detect(projectRoot)
		if !got.Available {
			t.Fatalf("expected available, got false: %s", got.Reason)
		}
		if !strings.Contains(got.Reason, "AGENTS.md") {
			t.Fatalf("unexpected reason: %s", got.Reason)
		}
	})

	t.Run("dotcodex_dir", func(t *testing.T) {
		projectRoot := t.TempDir()
		if err := os.Mkdir(filepath.Join(projectRoot, ".codex"), 0o755); err != nil {
			t.Fatalf("mkdir .codex: %v", err)
		}

		adapter := Adapter{}
		got := adapter.Detect(projectRoot)
		if !got.Available {
			t.Fatalf("expected available, got false: %s", got.Reason)
		}
		if !strings.Contains(got.Reason, ".codex") {
			t.Fatalf("unexpected reason: %s", got.Reason)
		}
	})

	t.Run("agents_skills_dir", func(t *testing.T) {
		projectRoot := t.TempDir()
		if err := os.MkdirAll(filepath.Join(projectRoot, ".agents", "skills"), 0o755); err != nil {
			t.Fatalf("mkdir .agents/skills: %v", err)
		}

		adapter := Adapter{}
		got := adapter.Detect(projectRoot)
		if !got.Available {
			t.Fatalf("expected available, got false: %s", got.Reason)
		}
		if !strings.Contains(got.Reason, ".agents/skills") {
			t.Fatalf("unexpected reason: %s", got.Reason)
		}
	})

	t.Run("no_matches", func(t *testing.T) {
		projectRoot := t.TempDir()
		adapter := Adapter{}
		got := adapter.Detect(projectRoot)
		if got.Available {
			t.Fatalf("expected unavailable, got true")
		}
		if !strings.Contains(got.Reason, "bootstrap") {
			t.Fatalf("unexpected reason: %s", got.Reason)
		}
	})
}

func TestPlanMapsStrategiesAndConflicts(t *testing.T) {
	projectRoot := t.TempDir()
	presetRoot := t.TempDir()

	existing := filepath.Join(projectRoot, "AGENTS.md")
	if err := os.WriteFile(existing, []byte("# existing"), 0o644); err != nil {
		t.Fatalf("write AGENTS.md: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(projectRoot, ".codex", "agents"), 0o755); err != nil {
		t.Fatalf("mkdir .codex/agents: %v", err)
	}
	if err := os.WriteFile(filepath.Join(projectRoot, ".codex", "agents", "reviewer.toml"), []byte(""), 0o644); err != nil {
		t.Fatalf("write existing file: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(projectRoot, ".agents", "skills", "reviewer"), 0o755); err != nil {
		t.Fatalf("mkdir .agents/skills/reviewer: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(presetRoot, "codex", "agents"), 0o755); err != nil {
		t.Fatalf("mkdir preset src: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(presetRoot, "instructions"), 0o755); err != nil {
		t.Fatalf("mkdir preset instructions: %v", err)
	}
	if err := os.WriteFile(filepath.Join(presetRoot, "instructions", "AGENTS.md"), []byte("instructions"), 0o644); err != nil {
		t.Fatalf("write preset AGENTS source: %v", err)
	}
	if err := os.WriteFile(filepath.Join(presetRoot, "codex/config.toml"), []byte(""), 0o644); err != nil {
		t.Fatalf("write preset config source: %v", err)
	}
	if err := os.WriteFile(filepath.Join(presetRoot, "codex/agents/reviewer.toml"), []byte(""), 0o644); err != nil {
		t.Fatalf("write preset agent source: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(presetRoot, "skills/reviewer"), 0o755); err != nil {
		t.Fatalf("mkdir preset skills source: %v", err)
	}
	if err := os.WriteFile(filepath.Join(presetRoot, "skills/reviewer/SKILL.md"), []byte(""), 0o644); err != nil {
		t.Fatalf("write preset skill source: %v", err)
	}

	adapter := Adapter{}

	preset := preset.Preset{
		Name: "senior-reviewer",
		Targets: map[string]preset.Target{
			"codex": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    "markdown-section",
						},
						{
							Source:      "codex/config.toml",
							Destination: ".codex/config.toml",
							Strategy:    "toml-merge",
						},
						{
							Source:      "codex/agents/reviewer.toml",
							Destination: ".codex/agents/reviewer.toml",
							Strategy:    "copy-file",
						},
						{
							Source:      "skills/reviewer",
							Destination: ".agents/skills/reviewer",
							Strategy:    "copy-dir",
						},
					},
				},
			},
		},
	}

	plan, err := adapter.Plan(preset, apply.Options{
		ProjectRoot: projectRoot,
		Scope:       apply.ProjectScope,
		DryRun:      true,
	})
	if err != nil {
		t.Fatalf("Plan returned error: %v", err)
	}

	gotKinds := []apply.OperationKind{}
	for _, op := range plan.Operations {
		gotKinds = append(gotKinds, op.Kind)
	}
	wantKinds := []apply.OperationKind{
		apply.UpdateOperation,
		apply.MergeOperation,
		apply.SkipOperation,
		apply.SkipOperation,
	}
	if !slices.Equal(gotKinds, wantKinds) {
		t.Fatalf("unexpected operation kinds: got=%v want=%v", gotKinds, wantKinds)
	}

	if got := plan.Operations[0].Destination; got != "AGENTS.md" {
		t.Fatalf("operation 0 destination=%q", got)
	}
	if !strings.Contains(plan.Operations[2].Preview, "conflict") {
		t.Fatalf("operation 2 preview=%q", plan.Operations[2].Preview)
	}
}

func TestPlanMissingCodexTarget(t *testing.T) {
	adapter := Adapter{}
	projectRoot := t.TempDir()

	_, err := adapter.Plan(preset.Preset{Name: "empty"}, apply.Options{
		ProjectRoot: projectRoot,
		Scope:       apply.ProjectScope,
	})
	if err == nil {
		t.Fatalf("expected error for missing codex target")
	}
}

func TestPlanCreatesCopyOperationsWhenDestinationMissing(t *testing.T) {
	projectRoot := t.TempDir()
	adapter := Adapter{}

	preset := preset.Preset{
		Name: "starter",
		Targets: map[string]preset.Target{
			"codex": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    "markdown-section",
						},
						{
							Source:      "codex/config.toml",
							Destination: ".codex/config.toml",
							Strategy:    "toml-merge",
						},
						{
							Source:      "codex/agents/new.toml",
							Destination: ".codex/agents/new.toml",
							Strategy:    "copy-file",
						},
						{
							Source:      "skills/new/",
							Destination: ".agents/skills/new/",
							Strategy:    "copy-dir",
						},
					},
				},
			},
		},
	}

	plan, err := adapter.Plan(preset, apply.Options{
		ProjectRoot: projectRoot,
		Scope:       apply.ProjectScope,
	})
	if err != nil {
		t.Fatalf("Plan returned error: %v", err)
	}

	wantKinds := []apply.OperationKind{
		apply.CreateOperation,
		apply.MergeOperation,
		apply.CopyOperation,
		apply.CopyOperation,
	}

	if len(plan.Operations) != len(wantKinds) {
		t.Fatalf("expected %d operations, got %d", len(wantKinds), len(plan.Operations))
	}
	for i, want := range wantKinds {
		if got := plan.Operations[i].Kind; got != want {
			t.Fatalf("operation[%d] kind: got %s want %s", i, got, want)
		}
	}
}
