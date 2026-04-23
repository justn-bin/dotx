package status

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/bssm-oss/dotx/internal/apply"
)

func TestLoadOrNewCreatesEmptyStateWhenMissing(t *testing.T) {
	state, err := LoadOrNew(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if state.Version != 1 {
		t.Fatalf("Version = %d, want 1", state.Version)
	}
}

func TestLoadMissingReturnsErrNoState(t *testing.T) {
	_, err := Load(t.TempDir())
	if !errors.Is(err, ErrNoState) {
		t.Fatalf("Load err = %v, want ErrNoState", err)
	}
}

func TestSaveAndLoad(t *testing.T) {
	root := t.TempDir()
	state := State{Projects: []Project{{Root: root}}}

	if err := Save(root, state); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Projects) != 1 {
		t.Fatalf("Projects len = %d, want 1", len(loaded.Projects))
	}
	if loaded.Updated.IsZero() {
		t.Fatal("Updated was not set")
	}
}

func TestRecordUseUpsertsPresetAndRecordsBackup(t *testing.T) {
	root := t.TempDir()
	when := time.Date(2026, 4, 23, 12, 0, 0, 0, time.UTC)
	state := RecordUse(State{Version: 1}, UseRecord{
		ProjectRoot: root,
		PresetName:  "senior-reviewer",
		TargetName:  "codex",
		Scope:       apply.ProjectScope,
		BackupID:    "20260423T120000Z",
		BackupPath:  filepath.Join(root, ".dotx", "backups", "20260423T120000Z"),
		AppliedAt:   when,
		Operations: []apply.Operation{
			{Kind: apply.CreateOperation, Destination: "AGENTS.md"},
			{Kind: apply.MergeOperation, Destination: ".codex/config.toml"},
			{Kind: apply.SkipOperation, Destination: ".agents/skills/reviewer/SKILL.md"},
			{Kind: apply.CreateOperation, Destination: "AGENTS.md"},
		},
	})

	project, ok := state.Project(root)
	if !ok {
		t.Fatal("project missing")
	}
	if len(project.Presets) != 1 {
		t.Fatalf("Presets len = %d, want 1", len(project.Presets))
	}
	preset := project.Presets[0]
	if preset.Name != "senior-reviewer" || preset.Target != "codex" {
		t.Fatalf("preset = %#v", preset)
	}
	if len(preset.Files) != 2 {
		t.Fatalf("preset files = %#v, want 2 unique non-skipped files", preset.Files)
	}
	if len(project.Backups) != 1 {
		t.Fatalf("Backups len = %d, want 1", len(project.Backups))
	}

	last, ok := LastBackup(state, root)
	if !ok {
		t.Fatal("last backup missing")
	}
	if last.ID != "20260423T120000Z" {
		t.Fatalf("last backup ID = %q", last.ID)
	}
}

func TestRecordUseReplacesSamePresetTargetScope(t *testing.T) {
	root := t.TempDir()
	state := RecordUse(State{Version: 1}, UseRecord{
		ProjectRoot: root,
		PresetName:  "team",
		TargetName:  "codex",
		Scope:       apply.ProjectScope,
		Operations:  []apply.Operation{{Kind: apply.CreateOperation, Destination: "AGENTS.md"}},
	})
	state = RecordUse(state, UseRecord{
		ProjectRoot: root,
		PresetName:  "team",
		TargetName:  "codex",
		Scope:       apply.ProjectScope,
		Operations:  []apply.Operation{{Kind: apply.MergeOperation, Destination: ".codex/config.toml"}},
	})

	project, ok := state.Project(root)
	if !ok {
		t.Fatal("project missing")
	}
	if len(project.Presets) != 1 {
		t.Fatalf("Presets len = %d, want upserted 1", len(project.Presets))
	}
	if got := project.Presets[0].Files; len(got) != 1 || got[0] != ".codex/config.toml" {
		t.Fatalf("files = %#v", got)
	}
}
