package merge

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeMarkdownSectionAppendAndUpdateIdempotent(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	target := filepath.Join(root, "AGENTS.md")
	start := []byte("## project instructions\nExisting note.\n")
	if err := os.WriteFile(target, start, 0o644); err != nil {
		t.Fatalf("write target: %v", err)
	}

	source := []byte("## dotx\nsection from profile\n")
	current, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}

	merged, changed, err := MergeMarkdownSection(current, source, "senior-reviewer", "codex")
	if err != nil {
		t.Fatalf("merge first pass: %v", err)
	}
	if !changed {
		t.Fatal("expected first merge to change file")
	}
	if !strings.Contains(string(merged), "<!-- dotx:start profile=senior-reviewer target=codex -->") {
		t.Fatal("expected managed marker in merged markdown")
	}

	if err := os.WriteFile(target, merged, 0o644); err != nil {
		t.Fatalf("write merged markdown: %v", err)
	}

	roundTrip, changed, err := MergeMarkdownSection(merged, source, "senior-reviewer", "codex")
	if err != nil {
		t.Fatalf("merge second pass: %v", err)
	}
	if changed {
		t.Fatal("expected second merge to be idempotent")
	}
	if !bytes.Equal(merged, roundTrip) {
		t.Fatal("expected second merge output to match previous content")
	}
}

func TestMergeMarkdownSectionReplacesExistingSection(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	target := filepath.Join(root, "AGENTS.md")
	existing := []byte(strings.Join([]string{
		"README",
		"<!-- dotx:start profile=senior-reviewer target=codex -->",
		"old",
		"<!-- dotx:end -->",
		"",
	}, "\n"))
	if err := os.WriteFile(target, existing, 0o644); err != nil {
		t.Fatalf("write target: %v", err)
	}

	merged, _, err := MergeMarkdownSection(existing, []byte("new\ncontent"), "senior-reviewer", "codex")
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if !strings.Contains(string(merged), "new\ncontent") {
		t.Fatal("expected merged content to include incoming section")
	}
	if strings.Contains(string(merged), "old") {
		t.Fatal("expected old section content to be replaced")
	}
}
