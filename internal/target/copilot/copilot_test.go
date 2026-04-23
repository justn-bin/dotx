package copilot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/preset"
)

func TestDetectCopilotProject(t *testing.T) {
	t.Parallel()

	projectRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(projectRoot, ".github", "instructions"), 0o755); err != nil {
		t.Fatalf("mkdir instructions: %v", err)
	}
	if !New().Detect(projectRoot).Available {
		t.Fatal("expected Copilot target to be available")
	}
}

func TestPlanCopilotProjectFiles(t *testing.T) {
	t.Parallel()

	plan, err := New().Plan(preset.Preset{
		Name: "reviewer",
		Targets: map[string]preset.Target{
			"copilot": {
				Project: &preset.Scope{
					Files: []preset.File{
						{Source: "instructions/AGENTS.md", Destination: "AGENTS.md", Strategy: preset.StrategyMarkdownSection},
						{Source: "copilot/copilot-instructions.md", Destination: ".github/copilot-instructions.md", Strategy: preset.StrategyMarkdownSection},
						{Source: "copilot/instructions/review.instructions.md", Destination: ".github/instructions/review.instructions.md", Strategy: preset.StrategyCopyFile},
						{Source: "copilot/agents/reviewer.agent.md", Destination: ".github/agents/reviewer.agent.md", Strategy: preset.StrategyCopyFile},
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
}
