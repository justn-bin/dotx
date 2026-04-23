package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/bssm-oss/dotx/internal/preset"
)

var ErrPresetNotFound = errors.New("preset not found")

type Store struct {
	root string
}

func New(root string) (*Store, error) {
	if root == "" {
		defaultRoot, err := DefaultRoot()
		if err != nil {
			return nil, err
		}
		root = defaultRoot
	}

	return &Store{
		root: filepath.Clean(root),
	}, nil
}

func DefaultRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".dotx", "presets"), nil
}

func (s *Store) PresetDir(name string) (string, error) {
	if err := preset.ValidateName(name); err != nil {
		return "", err
	}
	return filepath.Join(s.root, name), nil
}

func (s *Store) PresetPath(name string) (string, error) {
	dir, err := s.PresetDir(name)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, preset.PresetFileName), nil
}

func (s *Store) Load(name string) (preset.Preset, error) {
	if err := preset.ValidateName(name); err != nil {
		return preset.Preset{}, err
	}

	path, err := s.PresetPath(name)
	if err != nil {
		return preset.Preset{}, err
	}
	p, err := preset.LoadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return preset.Preset{}, ErrPresetNotFound
		}
		return preset.Preset{}, err
	}
	return p, nil
}

func (s *Store) Save(name string, p preset.Preset) error {
	if err := preset.ValidateName(name); err != nil {
		return err
	}
	if err := preset.Validate(p); err != nil {
		return err
	}
	if p.Name != name {
		return fmt.Errorf("preset name mismatch: %q != %q", p.Name, name)
	}

	path, err := s.PresetPath(name)
	if err != nil {
		return err
	}

	return preset.SaveFile(path, p)
}

func (s *Store) List() ([]string, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []string{}, nil
		}
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(s.root, entry.Name(), preset.PresetFileName)); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		names = append(names, entry.Name())
	}

	sort.Strings(names)
	return names, nil
}
