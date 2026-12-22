package main

import (
	"path/filepath"
	"testing"
)

func TestMissingHomeNeverUsesTheWorkingDirectory(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if home := homeDirectory(); home != string(filepath.Separator) {
		t.Fatalf("homeDirectory() = %q without a home, want the root", home)
	}
}
