// Package shred provides a best-effort file overwrite-and-delete helper.
package shred

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

const overwritePasses = 3

// Shred overwrites a regular file with random bytes, then removes its path.
// This is best-effort logical overwriting, not a guarantee of physical erasure.
func Shred(path string) error {
	if path == "" {
		return fmt.Errorf("shred: path is empty")
	}

	pathInfo, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("shred: inspect %q: %w", path, err)
	}
	if !pathInfo.Mode().IsRegular() {
		return fmt.Errorf("shred: %q is not a regular file", path)
	}

	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("shred: open %q: %w", path, err)
	}
	closed := false
	defer func() {
		if !closed {
			file.Close()
		}
	}()

	openedInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("shred: inspect opened file %q: %w", path, err)
	}
	if !os.SameFile(pathInfo, openedInfo) {
		return fmt.Errorf("shred: %q changed while it was being opened", path)
	}
	fileSize := openedInfo.Size()

	// Overwrite the same number of bytes on each pass.
	for pass := 0; pass < overwritePasses; pass++ {
		if _, err := file.Seek(0, io.SeekStart); err != nil { // return to beginning
			return fmt.Errorf("shred: seek to start: %w", err)
		}
		if _, err := io.CopyN(file, rand.Reader, fileSize); err != nil { // overwrite bytes
			return fmt.Errorf("shred: overwrite file: %w", err)
		}
		if err := file.Sync(); err != nil {
			return fmt.Errorf("shred: sync file: %w", err)
		}

		currentInfo, err := file.Stat() // read the current file size
		if err != nil {
			return fmt.Errorf("shred: check file size: %w", err)
		}
		if currentInfo.Size() != fileSize { // check size if same as before
			return fmt.Errorf("shred: %q changed size during overwriting", path)
		}
	}

	// Do not remove a replacement file at the same path.
	currentPathInfo, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("shred: recheck %q before removal: %w", path, err)
	}
	if !os.SameFile(openedInfo, currentPathInfo) {
		return fmt.Errorf("shred: %q was replaced during overwriting", path)
	}

	err = file.Close()
	closed = true
	if err != nil {
		return fmt.Errorf("shred: close %q: %w", path, err)
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("shred: remove %q: %w", path, err)
	}
	return nil
}
