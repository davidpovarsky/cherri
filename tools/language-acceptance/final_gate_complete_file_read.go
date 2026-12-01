package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// The older generic provenance reader deliberately retains at most 4 MiB.
// Complete native acquisition has separately declared original-stream and
// bridge-result bounds. Preserve those exact bounds without changing the
// generic JSON gate or interpreting a truncated prefix as the original.
func completeNativeReadPinned(name string, pin finalProvenanceFile, limit int64) ([]byte, error) {
	if !filepath.IsAbs(name) || limit < 0 || limit > completeNativeMemberLimit ||
		pin.Bytes < 0 || pin.Bytes > limit || !finalProvenanceHex(pin.SHA256, 64) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PINNED_READ_BOUND")
	}
	before, err := os.Lstat(name)
	if err != nil || !before.Mode().IsRegular() || before.Mode()&os.ModeSymlink != 0 || before.Size() != pin.Bytes {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PINNED_READ_REGULAR")
	}
	file, err := os.Open(name)
	if err != nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PINNED_READ_OPEN")
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(before, opened) || before.Mode() != opened.Mode() ||
		before.Size() != opened.Size() || !before.ModTime().Equal(opened.ModTime()) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PINNED_READ_OPEN_IDENTITY")
	}
	body, err := io.ReadAll(io.LimitReader(file, pin.Bytes+1))
	closed, closedErr := file.Stat()
	after, afterErr := os.Lstat(name)
	if err != nil || closedErr != nil || afterErr != nil ||
		!os.SameFile(before, closed) || !os.SameFile(before, after) ||
		before.Mode() != closed.Mode() || before.Mode() != after.Mode() ||
		before.Size() != closed.Size() || before.Size() != after.Size() ||
		!before.ModTime().Equal(closed.ModTime()) || !before.ModTime().Equal(after.ModTime()) ||
		int64(len(body)) != pin.Bytes || finalProvenanceDigest(body) != pin.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PINNED_READ_ORIGINAL_CHANGED")
	}
	return body, nil
}
