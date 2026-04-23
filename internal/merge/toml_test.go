package merge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestMergeTOMLDeepMergePreservesExistingKeysAndIsIdempotent(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	path := filepath.Join(root, "config.toml")
	existing := []byte(strings.Join([]string{
		"[tool]",
		"name = \"legacy\"",
		"enabled = true",
		"",
		"[agent]",
		"max_tokens = 256",
	}, "\n"))
	incoming := []byte(strings.Join([]string{
		"[tool]",
		"name = \"dotx\"",
		"[tool.flags]",
		"strict = true",
		"[agent]",
		"model = \"gpt-4.1\"",
	}, "\n"))
	if err := os.WriteFile(path, existing, 0o644); err != nil {
		t.Fatalf("write existing toml: %v", err)
	}

	merged, changed, err := MergeTOML(existing, incoming)
	if err != nil {
		t.Fatalf("merge first pass: %v", err)
	}
	if !changed {
		t.Fatal("expected first merge to change destination")
	}

	var tree map[string]interface{}
	err = toml.Unmarshal(merged, &tree)
	if err != nil {
		t.Fatalf("parse merged: %v", err)
	}
	tool, ok := tree["tool"].(map[string]interface{})
	if !ok {
		t.Fatalf("tool section missing")
	}
	agent, ok := tree["agent"].(map[string]interface{})
	if !ok {
		t.Fatalf("agent section missing")
	}
	if got := agent["model"]; got != "gpt-4.1" {
		t.Fatalf("agent.model = %v, want gpt-4.1", got)
	}
	flags, ok := tool["flags"].(map[string]interface{})
	if !ok {
		t.Fatalf("tool.flags section missing")
	}

	if got := tool["name"]; got != "dotx" {
		t.Fatalf("tool.name = %v, want dotx", got)
	}
	if got := tool["enabled"]; got != true {
		t.Fatalf("tool.enabled = %v, want true", got)
	}
	if got := flags["strict"]; got != true {
		t.Fatalf("tool.flags.strict = %v, want true", got)
	}
	if err := os.WriteFile(path, merged, 0o644); err != nil {
		t.Fatalf("write merged toml: %v", err)
	}

	repeat, changed, err := MergeTOML(merged, incoming)
	if err != nil {
		t.Fatalf("merge second pass: %v", err)
	}
	if changed {
		t.Fatal("expected second merge to be idempotent")
	}
	if string(repeat) != string(merged) {
		t.Fatalf("expected repeated merge output to be stable")
	}
}
