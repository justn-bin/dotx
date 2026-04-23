package store

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bssm-oss/dotx/internal/preset"
)

func makePreset(name string) preset.Preset {
	return preset.Preset{
		Name:    name,
		Version: "0.1.0",
		Targets: map[string]preset.Target{
			"codex": {
				Project: &preset.Scope{
					Files: []preset.File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    preset.StrategyMarkdownSection,
						},
					},
				},
			},
		},
	}
}

func TestStoreLoadSaveList(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	s, err := New(root)
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	p := makePreset("senior-reviewer")
	if err := s.Save("senior-reviewer", p); err != nil {
		t.Fatalf("Save() unexpected error: %v", err)
	}

	loaded, err := s.Load("senior-reviewer")
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if !reflect.DeepEqual(p, loaded) {
		t.Fatalf("loaded preset doesn't match saved preset")
	}

	paths, err := s.List()
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if len(paths) != 1 || paths[0] != "senior-reviewer" {
		t.Fatalf("unexpected list result: %#v", paths)
	}
}

func TestStoreSaveRejectsNameMismatch(t *testing.T) {
	t.Parallel()

	s, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	p := makePreset("reviewer-a")
	if err := s.Save("reviewer-b", p); err == nil {
		t.Fatal("expected save name mismatch error")
	}
}

func TestStoreLoadMissingPreset(t *testing.T) {
	t.Parallel()

	s, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	if _, err := s.Load("unknown"); err == nil {
		t.Fatal("expected missing preset error")
	} else if err != ErrPresetNotFound {
		t.Fatalf("expected ErrPresetNotFound, got %T: %v", err, err)
	}
}

func TestStoreDefaultsToHomePresets(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	root, err := DefaultRoot()
	if err != nil {
		t.Fatalf("DefaultRoot() unexpected error: %v", err)
	}

	want := filepath.Join(home, ".dotx", "presets")
	if root != want {
		t.Fatalf("default root mismatch: got %q, want %q", root, want)
	}
}

func TestPresetPath(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	s, err := New(root)
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	path, err := s.PresetPath("alpha")
	if err != nil {
		t.Fatalf("PresetPath() unexpected error: %v", err)
	}
	want := filepath.Join(root, "alpha", preset.PresetFileName)
	if path != want {
		t.Fatalf("expected path %q, got %q", want, path)
	}
}
