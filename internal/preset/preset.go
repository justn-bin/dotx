package preset

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const PresetFileName = "preset.yaml"

const (
	StrategyMarkdownSection = "markdown-section"
	StrategyTomlMerge       = "toml-merge"
	StrategyJSONMerge       = "json-merge"
	StrategyCopyFile        = "copy-file"
	StrategyCopyDir         = "copy-dir"
)

func LoadFile(filePath string) (Preset, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return Preset{}, err
	}

	var p Preset
	if err := yaml.Unmarshal(data, &p); err != nil {
		return Preset{}, fmt.Errorf("parse preset yaml: %w", err)
	}

	if err := Validate(p); err != nil {
		return Preset{}, err
	}

	return p, nil
}

func SaveFile(filePath string, p Preset) error {
	if err := Validate(p); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return err
	}

	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)

	if err := enc.Encode(p); err != nil {
		_ = enc.Close()
		return fmt.Errorf("encode preset yaml: %w", err)
	}

	if err := enc.Close(); err != nil {
		return fmt.Errorf("finalize preset yaml encoder: %w", err)
	}

	if err := os.WriteFile(filePath, b.Bytes(), 0o644); err != nil {
		return err
	}

	return nil
}

// LoadFromDirectory loads preset.yaml from a preset directory.
func LoadFromDirectory(presetDir string) (Preset, error) {
	return LoadFile(filepath.Join(presetDir, PresetFileName))
}

// SaveToDirectory saves preset.yaml in a preset directory.
func SaveToDirectory(presetDir string, p Preset) error {
	return SaveFile(filepath.Join(presetDir, PresetFileName), p)
}
