package apply

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const unmanagedDestinationConflict = "destination exists and is not dotx-managed"

// CopyConflictError describes when a destination exists and is not considered
// safe for overwrite by dotx.
type CopyConflictError struct {
	Path   string
	Reason string
}

func (e *CopyConflictError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, e.Reason)
}

// CopyFile copies a single file for copy-file strategy.
//
// If destination exists with different contents it returns a conflict and does
// not overwrite.
func CopyFile(source, destination string, dryRun bool) (Operation, error) {
	srcInfo, err := os.Stat(source)
	if err != nil {
		return Operation{}, err
	}
	if !srcInfo.Mode().IsRegular() {
		return Operation{}, fmt.Errorf("source is not a regular file: %s", source)
	}

	op := Operation{
		Source:      source,
		Destination: destination,
		Strategy:    string(CopyFileStrategy),
	}

	dstInfo, err := os.Stat(destination)
	if err != nil {
		if !os.IsNotExist(err) {
			return Operation{}, err
		}

		op.Kind = CreateOperation
		if dryRun {
			return op, nil
		}

		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return Operation{}, err
		}
		if err := copyFile(source, destination); err != nil {
			return Operation{}, err
		}
		return op, nil
	}

	if !dstInfo.Mode().IsRegular() {
		op.Kind = SkipOperation
		op.Preview = unmanagedDestinationConflict
		return op, &CopyConflictError{Path: destination, Reason: unmanagedDestinationConflict}
	}

	sourceMatches, err := hasSameContents(source, destination)
	if err != nil {
		return Operation{}, err
	}
	if sourceMatches {
		op.Kind = SkipOperation
		return op, nil
	}

	op.Kind = SkipOperation
	op.Preview = unmanagedDestinationConflict
	return op, &CopyConflictError{Path: destination, Reason: unmanagedDestinationConflict}
}

// CopyDirectory copies all files in a directory for copy-dir strategy.
//
// Existing destination files are only replaced when they exactly match source
// contents; other conflicts are returned as operation-level conflicts.
func CopyDirectory(source, destination string, dryRun bool) ([]Operation, error) {
	srcInfo, err := os.Stat(source)
	if err != nil {
		return nil, err
	}
	if !srcInfo.IsDir() {
		return nil, fmt.Errorf("source is not a directory: %s", source)
	}

	var operations []Operation

	walkFn := func(srcPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}

		relative, err := filepath.Rel(source, srcPath)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(destination, relative)

		op, err := CopyFile(srcPath, dstPath, dryRun)
		if err != nil {
			if _, ok := err.(*CopyConflictError); ok {
				operations = append(operations, op)
				return nil
			}
			return err
		}
		operations = append(operations, op)
		return nil
	}

	if err := filepath.WalkDir(source, walkFn); err != nil {
		return operations, err
	}
	return operations, nil
}

func hasSameContents(pathA, pathB string) (bool, error) {
	a, err := os.ReadFile(pathA)
	if err != nil {
		return false, err
	}
	b, err := os.ReadFile(pathB)
	if err != nil {
		return false, err
	}
	return bytes.Equal(a, b), nil
}

func copyFile(source, destination string) error {
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()

	stat, err := src.Stat()
	if err != nil {
		return err
	}

	dst, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, stat.Mode().Perm())
	if err != nil {
		return err
	}
	defer func() { _ = dst.Close() }()

	_, err = io.Copy(dst, src)
	return err
}
