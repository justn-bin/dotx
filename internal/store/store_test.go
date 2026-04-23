package store

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bssm-oss/dotx/internal/profile"
)

func makeProfile(name string) profile.Profile {
	return profile.Profile{
		Name:    name,
		Version: "0.1.0",
		Targets: map[string]profile.Target{
			"codex": {
				Project: &profile.Scope{
					Files: []profile.File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    profile.StrategyMarkdownSection,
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

	p := makeProfile("senior-reviewer")
	if err := s.Save("senior-reviewer", p); err != nil {
		t.Fatalf("Save() unexpected error: %v", err)
	}

	loaded, err := s.Load("senior-reviewer")
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if !reflect.DeepEqual(p, loaded) {
		t.Fatalf("loaded profile doesn't match saved profile")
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

	p := makeProfile("reviewer-a")
	if err := s.Save("reviewer-b", p); err == nil {
		t.Fatal("expected save name mismatch error")
	}
}

func TestStoreLoadMissingProfile(t *testing.T) {
	t.Parallel()

	s, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	if _, err := s.Load("unknown"); err == nil {
		t.Fatal("expected missing profile error")
	} else if err != ErrProfileNotFound {
		t.Fatalf("expected ErrProfileNotFound, got %T: %v", err, err)
	}
}

func TestStoreDefaultsToHomeProfiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	root, err := DefaultRoot()
	if err != nil {
		t.Fatalf("DefaultRoot() unexpected error: %v", err)
	}

	want := filepath.Join(home, ".dotx", "profiles")
	if root != want {
		t.Fatalf("default root mismatch: got %q, want %q", root, want)
	}
}

func TestProfilePath(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	s, err := New(root)
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	path, err := s.ProfilePath("alpha")
	if err != nil {
		t.Fatalf("ProfilePath() unexpected error: %v", err)
	}
	want := filepath.Join(root, "alpha", profile.ProfileFileName)
	if path != want {
		t.Fatalf("expected path %q, got %q", want, path)
	}
}
