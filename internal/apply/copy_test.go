package apply

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyFileCopiesAndSkipsWhenUnchanged(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	source := filepath.Join(root, "source.txt")
	destination := filepath.Join(root, "dest.txt")

	if err := os.WriteFile(source, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	op, err := CopyFile(source, destination, false)
	if err != nil {
		t.Fatalf("copy create: %v", err)
	}
	if op.Kind != CreateOperation {
		t.Fatalf("want create operation, got %s", op.Kind)
	}
	if _, err := os.ReadFile(destination); err != nil {
		t.Fatalf("destination should exist: %v", err)
	}

	sameOp, err := CopyFile(source, destination, false)
	if err != nil {
		t.Fatalf("copy existing same: %v", err)
	}
	if sameOp.Kind != SkipOperation {
		t.Fatalf("expected skip for unchanged destination, got %s", sameOp.Kind)
	}
}

func TestCopyFileReportsConflictForUnmanagedDestination(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	source := filepath.Join(root, "source.txt")
	destination := filepath.Join(root, "dest.txt")

	if err := os.WriteFile(source, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	if err := os.WriteFile(destination, []byte("local override"), 0o644); err != nil {
		t.Fatalf("write destination: %v", err)
	}

	op, err := CopyFile(source, destination, false)
	if err == nil {
		t.Fatal("expected conflict error")
	}
	if op.Kind != SkipOperation {
		t.Fatalf("expected skip operation on conflict, got %s", op.Kind)
	}
	if op.Preview != unmanagedDestinationConflict {
		t.Fatalf("expected conflict preview, got %q", op.Preview)
	}
}

func TestCopyDirectorySkipsUnmanagedConflicts(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	source := filepath.Join(root, "source")
	destination := filepath.Join(root, "destination")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatalf("mkdir source: %v", err)
	}
	if err := os.WriteFile(filepath.Join(source, "managed.txt"), []byte("managed"), 0o644); err != nil {
		t.Fatalf("write managed source: %v", err)
	}
	if err := os.WriteFile(filepath.Join(source, "conflict.txt"), []byte("from source"), 0o644); err != nil {
		t.Fatalf("write conflict source: %v", err)
	}

	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatalf("mkdir destination: %v", err)
	}
	if err := os.WriteFile(filepath.Join(destination, "managed.txt"), []byte("managed"), 0o644); err != nil {
		t.Fatalf("write managed destination: %v", err)
	}
	if err := os.WriteFile(filepath.Join(destination, "conflict.txt"), []byte("local"), 0o644); err != nil {
		t.Fatalf("write conflict destination: %v", err)
	}

	ops, err := CopyDirectory(source, destination, false)
	if err != nil {
		t.Fatalf("copy directory: %v", err)
	}
	if len(ops) != 2 {
		t.Fatalf("expected 2 operations, got %d", len(ops))
	}
	for _, op := range ops {
		if op.Source == filepath.Join(source, "managed.txt") {
			if op.Kind != SkipOperation {
				t.Fatalf("expected managed file to skip as already matching")
			}
		}
		if op.Source == filepath.Join(source, "conflict.txt") {
			if op.Kind != SkipOperation || op.Preview != unmanagedDestinationConflict {
				t.Fatalf("expected conflict to be reported as unmanaged destination")
			}
		}
	}
}
