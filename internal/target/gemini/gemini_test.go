package gemini

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/preset"
)

func TestDetectGeminiProject(t *testing.T) {
	t.Parallel()

	projectRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(projectRoot, "GEMINI.md"), []byte(""), 0o644); err != nil {
		t.Fatalf("write GEMINI.md: %v", err)
	}
	if !New().Detect(projectRoot).Available {
		t.Fatal("expected Gemini target to be available")
	}
}

func TestPlanGeminiProjectFiles(t *testing.T) {
	t.Parallel()

	plan, err := New().Plan(preset.Preset{
		Name: "reviewer",
		Targets: map[string]preset.Target{
			"gemini": {
				Project: &preset.Scope{
					Files: []preset.File{
						{Source: "instructions/GEMINI.md", Destination: "GEMINI.md", Strategy: preset.StrategyMarkdownSection},
						{Source: "gemini/settings.json", Destination: ".gemini/settings.json", Strategy: preset.StrategyJSONMerge},
						{Source: "gemini/commands/review.toml", Destination: ".gemini/commands/review.toml", Strategy: preset.StrategyCopyFile},
						{Source: "gemini/agents/reviewer.md", Destination: ".gemini/agents/reviewer.md", Strategy: preset.StrategyCopyFile},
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
