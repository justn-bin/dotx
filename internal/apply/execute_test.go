package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecutePlanWritesMarkdownSectionIdempotently(t *testing.T) {
	t.Parallel()

	projectRoot := t.TempDir()
	sourceRoot := t.TempDir()
	sourcePath := filepath.Join(sourceRoot, "instructions", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(sourcePath), 0o755); err != nil {
		t.Fatalf("mkdir source: %v", err)
	}
	if err := os.WriteFile(sourcePath, []byte("# Reviewer\n"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	plan := Plan{
		PresetName: "reviewer",
		TargetName: "codex",
		Operations: []Operation{
			{
				Kind:        CreateOperation,
				Source:      "instructions/AGENTS.md",
				Destination: "AGENTS.md",
				Strategy:    string(MarkdownSectionStrategy),
			},
		},
	}

	first, err := ExecutePlan(plan, ExecuteOptions{ProjectRoot: projectRoot, SourceRoot: sourceRoot})
	if err != nil {
		t.Fatalf("execute first: %v", err)
	}
	if len(first) != 1 || first[0].Kind != CreateOperation {
		t.Fatalf("first operations = %#v", first)
	}

	written, err := os.ReadFile(filepath.Join(projectRoot, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read destination: %v", err)
	}
	if !strings.Contains(string(written), "dotx:start preset=reviewer target=codex") {
		t.Fatalf("missing managed marker: %s", written)
	}

	second, err := ExecutePlan(plan, ExecuteOptions{ProjectRoot: projectRoot, SourceRoot: sourceRoot})
	if err != nil {
		t.Fatalf("execute second: %v", err)
	}
	if len(second) != 1 || second[0].Kind != CreateOperation {
		t.Fatalf("second operations should preserve managed destination, got %#v", second)
	}
	if second[0].Preview != "already up to date" {
		t.Fatalf("second preview = %q", second[0].Preview)
	}
}
