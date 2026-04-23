package backup

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Manager struct {
	ProjectRoot string
	BackupDir   string
	Now         func() time.Time
}

type Snapshot struct {
	ID   string
	Path string
}

type SnapshotOptions struct {
	Files []string
}

func NewManager(projectRoot, backupDir string) *Manager {
	return &Manager{
		ProjectRoot: projectRoot,
		BackupDir:   backupDir,
		Now:         time.Now,
	}
}

func (m *Manager) Snapshot(opts SnapshotOptions) (Snapshot, error) {
	if m.ProjectRoot == "" {
		return Snapshot{}, fmt.Errorf("project root is required")
	}
	if m.BackupDir == "" {
		return Snapshot{}, fmt.Errorf("backup dir is required")
	}

	snapshotID := m.Now().UTC().Format("2006-01-02T15-04-05")
	snapshotPath := filepath.Join(m.BackupDir, snapshotID)

	if err := os.MkdirAll(snapshotPath, 0o755); err != nil {
		return Snapshot{}, err
	}

	for _, rawPath := range opts.Files {
		relativePath, err := m.relativePath(rawPath)
		if err != nil {
			return Snapshot{}, err
		}
		sourcePath := filepath.Join(m.ProjectRoot, relativePath)

		sourceInfo, err := os.Stat(sourcePath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return Snapshot{}, err
		}

		destinationPath := filepath.Join(snapshotPath, relativePath)
		if sourceInfo.IsDir() {
			if err := copyDirectory(sourcePath, destinationPath); err != nil {
				return Snapshot{}, err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
			return Snapshot{}, err
		}
		if err := copyFile(sourcePath, destinationPath); err != nil {
			return Snapshot{}, err
		}
	}

	return Snapshot{ID: snapshotID, Path: snapshotPath}, nil
}

func (m *Manager) Restore(snapshot Snapshot, paths ...string) error {
	if _, err := os.Stat(snapshot.Path); err != nil {
		return err
	}

	include := map[string]struct{}{}
	for _, p := range paths {
		relative, err := m.relativePath(p)
		if err != nil {
			return err
		}
		relative = filepath.Clean(relative)
		include[relative] = struct{}{}
		if _, err := os.Stat(filepath.Join(snapshot.Path, relative)); err != nil {
			if os.IsNotExist(err) {
				destination := filepath.Join(m.ProjectRoot, relative)
				if err := os.RemoveAll(destination); err != nil {
					return err
				}
				_ = m.removeEmptyParents(filepath.Dir(destination))
				continue
			}
			return err
		}
	}

	return filepath.WalkDir(snapshot.Path, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}

		relative, err := filepath.Rel(snapshot.Path, path)
		if err != nil {
			return err
		}
		relative = filepath.Clean(relative)
		if len(include) > 0 {
			allowed := false
			for want := range include {
				if relative == want || strings.HasPrefix(relative, want+string(filepath.Separator)) {
					allowed = true
					break
				}
			}
			if !allowed {
				return nil
			}
		}

		destinationPath := filepath.Join(m.ProjectRoot, relative)
		if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
			return err
		}
		return copyFile(path, destinationPath)
	})
}

func (m *Manager) removeEmptyParents(path string) error {
	root := filepath.Clean(m.ProjectRoot)
	current := filepath.Clean(path)
	for current != root && strings.HasPrefix(current, root) {
		if err := os.Remove(current); err != nil {
			if os.IsNotExist(err) {
				current = filepath.Dir(current)
				continue
			}
			if os.IsPermission(err) {
				return err
			}
			return nil
		}
		current = filepath.Dir(current)
	}
	return nil
}

func (m *Manager) relativePath(input string) (string, error) {
	cleaned := filepath.Clean(input)
	if filepath.IsAbs(cleaned) {
		rel, err := filepath.Rel(m.ProjectRoot, cleaned)
		if err != nil {
			return "", err
		}
		if strings.HasPrefix(rel, "..") {
			return "", fmt.Errorf("path %q is outside project root", input)
		}
		return filepath.Clean(rel), nil
	}
	return filepath.Clean(cleaned), nil
}

func copyDirectory(source, destination string) error {
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}

	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return copyFile(path, target)
	})
}

func copyFile(source, destination string) error {
	sourceFile, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = sourceFile.Close() }()

	info, err := sourceFile.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("cannot copy non-regular file: %s", source)
	}

	destFile, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer func() { _ = destFile.Close() }()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return err
	}
	return nil
}
