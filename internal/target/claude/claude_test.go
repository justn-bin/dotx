package claude

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/preset"
)

func TestDetectClaudeProject(t *testing.T) {
	t.Parallel()

	projectRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(projectRoot, "CLAUDE.md"), []byte(""), 0o644); err != nil {
		t.Fatalf("write CLAUDE.md: %v", err)
	}

	got := New().Detect(projectRoot)
	if !got.Available {
		t.Fatalf("expected Claude target to be available: %s", got.Reason)
	}
}

func TestPlanClaudeProjectFiles(t *testing.T) {
	t.Parallel()

	plan, err := New().Plan(preset.Preset{
		Name: "reviewer",
		Targets: map[string]preset.Target{
			"claude": {
				Project: &preset.Scope{
					Files: []preset.File{
						{Source: "instructions/CLAUDE.md", Destination: "CLAUDE.md", Strategy: preset.StrategyMarkdownSection},
						{Source: "claude/settings.json", Destination: ".claude/settings.json", Strategy: preset.StrategyJSONMerge},
						{Source: "claude/agents/reviewer.md", Destination: ".claude/agents/reviewer.md", Strategy: preset.StrategyCopyFile},
						{Source: "skills/reviewer", Destination: ".claude/skills/reviewer", Strategy: preset.StrategyCopyDir},
					},
				},
			},
		},
	}, apply.Options{ProjectRoot: t.TempDir(), Scope: apply.ProjectScope})
	if err != nil {
		t.Fatalf("Plan() error = %v", err)
	}
	if len(plan.Operations) != 4 {
		t.Fatalf("operations = %#v", plan.Operations)
	}
	if plan.Operations[1].Strategy != preset.StrategyJSONMerge {
		t.Fatalf("settings strategy = %q", plan.Operations[1].Strategy)
	}
}
