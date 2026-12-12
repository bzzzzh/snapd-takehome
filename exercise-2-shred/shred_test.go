package shred

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestShredRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "binary.dat")
	contents := []byte{0x00, 0xff, 0x41, 0x00, 0x80}
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Shred(path); err != nil {
		t.Fatalf("Shred returned an error: %v", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected path to be removed; Lstat error = %v", err)
	}
}

func TestShredEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Shred(path); err != nil {
		t.Fatalf("Shred returned an error for an empty file: %v", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected empty file to be removed; Lstat error = %v", err)
	}
}

func TestShredMissingPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing")
	if err := Shred(path); err == nil {
		t.Fatal("expected an error for a missing path")
	}
}

func TestShredDirectory(t *testing.T) {
	path := t.TempDir()
	if err := Shred(path); err == nil {
		t.Fatal("expected an error for a directory")
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatalf("directory should remain in place; stat error = %v", err)
	}
}

func TestShredSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")
	contents := []byte("keep the target intact")
	if err := os.WriteFile(target, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink creation is unavailable: %v", err)
	}

	if err := Shred(link); err == nil {
		t.Fatal("expected an error for a symlink")
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(contents) {
		t.Fatalf("symlink target changed: got %q", got)
	}
}
