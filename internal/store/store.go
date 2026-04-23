package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/bssm-oss/dotx/internal/profile"
)

var ErrProfileNotFound = errors.New("profile not found")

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
	return filepath.Join(home, ".dotx", "profiles"), nil
}

func (s *Store) ProfileDir(name string) (string, error) {
	if err := profile.ValidateName(name); err != nil {
		return "", err
	}
	return filepath.Join(s.root, name), nil
}

func (s *Store) ProfilePath(name string) (string, error) {
	dir, err := s.ProfileDir(name)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, profile.ProfileFileName), nil
}

func (s *Store) Load(name string) (profile.Profile, error) {
	if err := profile.ValidateName(name); err != nil {
		return profile.Profile{}, err
	}

	path, err := s.ProfilePath(name)
	if err != nil {
		return profile.Profile{}, err
	}
	p, err := profile.LoadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return profile.Profile{}, ErrProfileNotFound
		}
		return profile.Profile{}, err
	}
	return p, nil
}

func (s *Store) Save(name string, p profile.Profile) error {
	if err := profile.ValidateName(name); err != nil {
		return err
	}
	if err := profile.Validate(p); err != nil {
		return err
	}
	if p.Name != name {
		return fmt.Errorf("profile name mismatch: %q != %q", p.Name, name)
	}

	path, err := s.ProfilePath(name)
	if err != nil {
		return err
	}

	return profile.SaveFile(path, p)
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
		names = append(names, entry.Name())
	}

	sort.Strings(names)
	return names, nil
}
