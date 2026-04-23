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

func TestRecordTargetsAndUndo(t *testing.T) {
	root := t.TempDir()
	state := RecordTargets(State{Version: 1}, root, []Target{{Name: "codex", Detected: true}})
	state = RecordUse(state, UseRecord{
		ProjectRoot: root,
		PresetName:  "team",
		TargetName:  "codex",
		Scope:       apply.ProjectScope,
		BackupID:    "backup-1",
		Operations:  []apply.Operation{{Kind: apply.CreateOperation, Destination: "AGENTS.md"}},
	})

	project, ok := state.Project(root)
	if !ok {
		t.Fatal("project missing")
	}
	if len(project.Targets) != 1 || !project.Targets[0].Detected {
		t.Fatalf("targets = %#v", project.Targets)
	}
	if len(project.Presets) != 1 || len(project.Backups) != 1 {
		t.Fatalf("expected preset and backup before undo: %#v", project)
	}

	state = RecordUndo(state, root, "backup-1")
	project, ok = state.Project(root)
	if !ok {
		t.Fatal("project missing after undo")
	}
	if len(project.Presets) != 0 || len(project.Backups) != 0 {
		t.Fatalf("expected preset and backup to be removed after undo: %#v", project)
	}
	if len(project.Targets) != 1 {
		t.Fatalf("targets should be preserved: %#v", project.Targets)
	}
}

func TestRecordUndoRestoresPreviousPresetState(t *testing.T) {
	root := t.TempDir()
	state := RecordUse(State{Version: 1}, UseRecord{
		ProjectRoot: root,
		PresetName:  "team",
		TargetName:  "codex",
		Scope:       apply.ProjectScope,
		BackupID:    "backup-1",
		AppliedAt:   time.Date(2026, 4, 23, 12, 0, 0, 0, time.UTC),
		Operations:  []apply.Operation{{Kind: apply.CreateOperation, Destination: "AGENTS.md"}},
	})
	state = RecordUse(state, UseRecord{
		ProjectRoot: root,
		PresetName:  "team",
		TargetName:  "codex",
		Scope:       apply.ProjectScope,
		BackupID:    "backup-2",
		AppliedAt:   time.Date(2026, 4, 23, 12, 1, 0, 0, time.UTC),
		Operations:  []apply.Operation{{Kind: apply.MergeOperation, Destination: ".codex/config.toml"}},
	})

	state = RecordUndo(state, root, "backup-2")
	project, ok := state.Project(root)
	if !ok {
		t.Fatal("project missing")
	}
	if len(project.Backups) != 1 || project.Backups[0].ID != "backup-1" {
		t.Fatalf("backups = %#v", project.Backups)
	}
	if len(project.Presets) != 1 {
		t.Fatalf("presets = %#v", project.Presets)
	}
	preset := project.Presets[0]
	if preset.BackupID != "backup-1" || len(preset.Files) != 1 || preset.Files[0] != "AGENTS.md" {
		t.Fatalf("preset state = %#v", preset)
	}
}
