package profile

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const ProfileFileName = "profile.yaml"

const (
	StrategyMarkdownSection = "markdown-section"
	StrategyTomlMerge       = "toml-merge"
	StrategyCopyFile        = "copy-file"
	StrategyCopyDir         = "copy-dir"
)

func LoadFile(filePath string) (Profile, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return Profile{}, err
	}

	var p Profile
	if err := yaml.Unmarshal(data, &p); err != nil {
		return Profile{}, fmt.Errorf("parse profile yaml: %w", err)
	}

	if err := Validate(p); err != nil {
		return Profile{}, err
	}

	return p, nil
}

func SaveFile(filePath string, p Profile) error {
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
		return fmt.Errorf("encode profile yaml: %w", err)
	}

	if err := enc.Close(); err != nil {
		return fmt.Errorf("finalize profile yaml encoder: %w", err)
	}

	if err := os.WriteFile(filePath, b.Bytes(), 0o644); err != nil {
		return err
	}

	return nil
}

// LoadFromDirectory loads profile.yaml from a profile directory.
func LoadFromDirectory(profileDir string) (Profile, error) {
	return LoadFile(filepath.Join(profileDir, ProfileFileName))
}

// SaveToDirectory saves profile.yaml in a profile directory.
func SaveToDirectory(profileDir string, p Profile) error {
	return SaveFile(filepath.Join(profileDir, ProfileFileName), p)
}
