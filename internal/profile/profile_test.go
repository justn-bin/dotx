package profile

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func sampleProfile(name string) Profile {
	return Profile{
		Name:        name,
		Version:     "0.1.0",
		Description: "Reviewer setup for AI coding agents",
		Targets: map[string]Target{
			"codex": {
				Project: &Scope{
					Files: []File{
						{
							Source:      "instructions/AGENTS.md",
							Destination: "AGENTS.md",
							Strategy:    StrategyMarkdownSection,
						},
						{
							Source:      "codex/config.toml",
							Destination: ".codex/config.toml",
							Strategy:    StrategyTomlMerge,
							Optional:    true,
						},
						{
							Source:      "skills/reviewer/",
							Destination: ".agents/skills/reviewer/",
							Strategy:    StrategyCopyDir,
						},
					},
				},
			},
		},
	}
}

func TestLoadAndSaveFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	profilePath := filepath.Join(root, "profile.yaml")
	p := sampleProfile("senior-reviewer")

	if err := SaveFile(profilePath, p); err != nil {
		t.Fatalf("SaveFile() unexpected error: %v", err)
	}

	gotBytes, err := os.ReadFile(profilePath)
	if err != nil {
		t.Fatalf("read profile file: %v", err)
	}

	got := string(gotBytes)
	if !strings.HasPrefix(got, "name: senior-reviewer\nversion: 0.1.0\n") {
		t.Fatalf("unexpected yaml output format: %s", got)
	}
	if !strings.Contains(got, "strategy: markdown-section") {
		t.Fatalf("missing strategy in saved profile: %s", got)
	}

	loaded, err := LoadFile(profilePath)
	if err != nil {
		t.Fatalf("LoadFile() unexpected error: %v", err)
	}
	if !reflect.DeepEqual(p, loaded) {
		t.Fatalf("loaded profile doesn't match source: %#v != %#v", p, loaded)
	}
}

func TestLoadAndSaveDirectory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	p := sampleProfile("team-reviewer")
	profileDir := filepath.Join(root, "profiles", p.Name)

	if err := SaveToDirectory(profileDir, p); err != nil {
		t.Fatalf("SaveToDirectory() unexpected error: %v", err)
	}
	loaded, err := LoadFromDirectory(profileDir)
	if err != nil {
		t.Fatalf("LoadFromDirectory() unexpected error: %v", err)
	}
	if loaded.Name != p.Name {
		t.Fatalf("name mismatch: got %q want %q", loaded.Name, p.Name)
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		profile Profile
		wantErr bool
	}{
		{
			name:    "valid profile",
			profile: sampleProfile("senior-reviewer"),
			wantErr: false,
		},
		{
			name:    "empty name",
			profile: func() Profile { p := sampleProfile("senior-reviewer"); p.Name = ""; return p }(),
			wantErr: true,
		},
		{
			name: "missing strategy",
			profile: func() Profile {
				p := sampleProfile("senior-reviewer")
				p.Targets["codex"].Project.Files[0].Strategy = "binary-copy"
				return p
			}(),
			wantErr: true,
		},
		{
			name: "invalid destination path",
			profile: func() Profile {
				p := sampleProfile("senior-reviewer")
				p.Targets["codex"].Project.Files[0].Destination = "../AGENTS.md"
				return p
			}(),
			wantErr: true,
		},
		{
			name: "invalid source path",
			profile: func() Profile {
				p := sampleProfile("senior-reviewer")
				p.Targets["codex"].Project.Files[0].Source = "/tmp/AGENTS.md"
				return p
			}(),
			wantErr: true,
		},
		{
			name:    "empty targets",
			profile: func() Profile { p := sampleProfile("senior-reviewer"); p.Targets = nil; return p }(),
			wantErr: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := Validate(tc.profile)
			if tc.wantErr && err == nil {
				t.Fatalf("expected validation error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}

func TestSaveValidation(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	profilePath := filepath.Join(root, "profile.yaml")
	p := sampleProfile("bad name")

	if err := SaveFile(profilePath, p); err == nil {
		t.Fatal("expected SaveFile validation error")
	}
}

func TestSaveFileStableOutputAcrossWrites(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	profilePathA := filepath.Join(root, "a.yaml")
	profilePathB := filepath.Join(root, "b.yaml")
	p := sampleProfile("senior-reviewer")

	if err := SaveFile(profilePathA, p); err != nil {
		t.Fatalf("first SaveFile() error: %v", err)
	}
	if err := SaveFile(profilePathB, p); err != nil {
		t.Fatalf("second SaveFile() error: %v", err)
	}

	first, err := os.ReadFile(profilePathA)
	if err != nil {
		t.Fatalf("read first file: %v", err)
	}
	second, err := os.ReadFile(profilePathB)
	if err != nil {
		t.Fatalf("read second file: %v", err)
	}

	if !bytes.Equal(first, second) {
		t.Fatalf("profile yaml output should be stable:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}
