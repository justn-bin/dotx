package opencode

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/preset"
)

func TestDetectOpenCodeProject(t *testing.T) {
	t.Parallel()

	projectRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(projectRoot, "opencode.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write opencode.json: %v", err)
	}

	got := New().Detect(projectRoot)
	if !got.Available {
		t.Fatalf("expected OpenCode target to be available: %s", got.Reason)
	}
}

func TestPlanOpenCodeProjectFiles(t *testing.T) {
	t.Parallel()

	plan, err := New().Plan(preset.Preset{
		Name: "reviewer",
		Targets: map[string]preset.Target{
			"opencode": {
				Project: &preset.Scope{
					Files: []preset.File{
						{Source: "instructions/AGENTS.md", Destination: "AGENTS.md", Strategy: preset.StrategyMarkdownSection},
						{Source: "opencode/opencode.json", Destination: "opencode.json", Strategy: preset.StrategyJSONMerge},
						{Source: "opencode/agents/reviewer.md", Destination: ".opencode/agents/reviewer.md", Strategy: preset.StrategyCopyFile},
						{Source: "skills/reviewer", Destination: ".opencode/skills/reviewer", Strategy: preset.StrategyCopyDir},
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
		t.Fatalf("opencode config strategy = %q", plan.Operations[1].Strategy)
	}
}
