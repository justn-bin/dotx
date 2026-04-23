package preset

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func samplePreset(name string) Preset {
	return Preset{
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
	presetPath := filepath.Join(root, "preset.yaml")
	p := samplePreset("senior-reviewer")

	if err := SaveFile(presetPath, p); err != nil {
		t.Fatalf("SaveFile() unexpected error: %v", err)
	}

	gotBytes, err := os.ReadFile(presetPath)
	if err != nil {
		t.Fatalf("read preset file: %v", err)
	}

	got := string(gotBytes)
	if !strings.HasPrefix(got, "name: senior-reviewer\nversion: 0.1.0\n") {
		t.Fatalf("unexpected yaml output format: %s", got)
	}
	if !strings.Contains(got, "strategy: markdown-section") {
		t.Fatalf("missing strategy in saved preset: %s", got)
	}

	loaded, err := LoadFile(presetPath)
	if err != nil {
		t.Fatalf("LoadFile() unexpected error: %v", err)
	}
	if !reflect.DeepEqual(p, loaded) {
		t.Fatalf("loaded preset doesn't match source: %#v != %#v", p, loaded)
	}
}

func TestLoadAndSaveDirectory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	p := samplePreset("team-reviewer")
	presetDir := filepath.Join(root, "presets", p.Name)

	if err := SaveToDirectory(presetDir, p); err != nil {
		t.Fatalf("SaveToDirectory() unexpected error: %v", err)
	}
	loaded, err := LoadFromDirectory(presetDir)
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
		preset  Preset
		wantErr bool
	}{
		{
			name:    "valid preset",
			preset:  samplePreset("senior-reviewer"),
			wantErr: false,
		},
		{
			name:    "empty name",
			preset:  func() Preset { p := samplePreset("senior-reviewer"); p.Name = ""; return p }(),
			wantErr: true,
		},
		{
			name: "missing strategy",
			preset: func() Preset {
				p := samplePreset("senior-reviewer")
				p.Targets["codex"].Project.Files[0].Strategy = "binary-copy"
				return p
			}(),
			wantErr: true,
		},
		{
			name: "invalid destination path",
			preset: func() Preset {
				p := samplePreset("senior-reviewer")
				p.Targets["codex"].Project.Files[0].Destination = "../AGENTS.md"
				return p
			}(),
			wantErr: true,
		},
		{
			name: "invalid source path",
			preset: func() Preset {
				p := samplePreset("senior-reviewer")
				p.Targets["codex"].Project.Files[0].Source = "/tmp/AGENTS.md"
				return p
			}(),
			wantErr: true,
		},
		{
			name:    "empty targets",
			preset:  func() Preset { p := samplePreset("senior-reviewer"); p.Targets = nil; return p }(),
			wantErr: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := Validate(tc.preset)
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
	presetPath := filepath.Join(root, "preset.yaml")
	p := samplePreset("bad name")

	if err := SaveFile(presetPath, p); err == nil {
		t.Fatal("expected SaveFile validation error")
	}
}

func TestSaveFileStableOutputAcrossWrites(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	presetPathA := filepath.Join(root, "a.yaml")
	presetPathB := filepath.Join(root, "b.yaml")
	p := samplePreset("senior-reviewer")

	if err := SaveFile(presetPathA, p); err != nil {
		t.Fatalf("first SaveFile() error: %v", err)
	}
	if err := SaveFile(presetPathB, p); err != nil {
		t.Fatalf("second SaveFile() error: %v", err)
	}

	first, err := os.ReadFile(presetPathA)
	if err != nil {
		t.Fatalf("read first file: %v", err)
	}
	second, err := os.ReadFile(presetPathB)
	if err != nil {
		t.Fatalf("read second file: %v", err)
	}

	if !bytes.Equal(first, second) {
		t.Fatalf("preset yaml output should be stable:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}
