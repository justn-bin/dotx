package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupSnapshotAndRestoreRoundTrip(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	backupDir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(project, "cfg"), 0o755); err != nil {
		t.Fatalf("mkdir project cfg: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "cfg", "a.toml"), []byte("legacy = true"), 0o644); err != nil {
		t.Fatalf("write cfg/a.toml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "note.md"), []byte("before"), 0o644); err != nil {
		t.Fatalf("write note.md: %v", err)
	}

	manager := NewManager(project, backupDir)
	snapshot, err := manager.Snapshot(SnapshotOptions{
		Files: []string{"cfg", "note.md"},
	})
	if err != nil {
		t.Fatalf("create snapshot: %v", err)
	}

	if err := os.WriteFile(filepath.Join(project, "cfg", "a.toml"), []byte("legacy = false"), 0o644); err != nil {
		t.Fatalf("modify cfg/a.toml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "note.md"), []byte("after"), 0o644); err != nil {
		t.Fatalf("modify note.md: %v", err)
	}

	if err := manager.Restore(snapshot); err != nil {
		t.Fatalf("restore snapshot: %v", err)
	}

	cfg, err := os.ReadFile(filepath.Join(project, "cfg", "a.toml"))
	if err != nil {
		t.Fatalf("read restored cfg/a.toml: %v", err)
	}
	if string(cfg) != "legacy = true" {
		t.Fatalf("restored cfg/a.toml = %q, want %q", string(cfg), "legacy = true")
	}
	note, err := os.ReadFile(filepath.Join(project, "note.md"))
	if err != nil {
		t.Fatalf("read restored note.md: %v", err)
	}
	if string(note) != "before" {
		t.Fatalf("restored note.md = %q, want %q", string(note), "before")
	}
}

func TestRestoreRemovesIncludedPathMissingFromSnapshot(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	backupDir := t.TempDir()

	manager := NewManager(project, backupDir)
	snapshot, err := manager.Snapshot(SnapshotOptions{
		Files: []string{"created.md"},
	})
	if err != nil {
		t.Fatalf("create snapshot: %v", err)
	}

	created := filepath.Join(project, "created.md")
	if err := os.WriteFile(created, []byte("new"), 0o644); err != nil {
		t.Fatalf("write created file: %v", err)
	}

	if err := manager.Restore(snapshot, "created.md"); err != nil {
		t.Fatalf("restore snapshot: %v", err)
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Fatalf("created file still exists after restore: %v", err)
	}
}

func TestRestoreRemovesEmptyParentsForCreatedNestedPath(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	backupDir := t.TempDir()
	manager := NewManager(project, backupDir)
	snapshot, err := manager.Snapshot(SnapshotOptions{
		Files: []string{filepath.Join(".codex", "agents", "reviewer.toml")},
	})
	if err != nil {
		t.Fatalf("create snapshot: %v", err)
	}

	created := filepath.Join(project, ".codex", "agents", "reviewer.toml")
	if err := os.MkdirAll(filepath.Dir(created), 0o755); err != nil {
		t.Fatalf("mkdir created parent: %v", err)
	}
	if err := os.WriteFile(created, []byte("new"), 0o644); err != nil {
		t.Fatalf("write created file: %v", err)
	}

	if err := manager.Restore(snapshot, filepath.Join(".codex", "agents", "reviewer.toml")); err != nil {
		t.Fatalf("restore snapshot: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".codex")); !os.IsNotExist(err) {
		t.Fatalf(".codex directory should be removed when empty, err=%v", err)
	}
}
