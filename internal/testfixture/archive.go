// Package testfixture reads immutable inputs for historical regression tests.
package testfixture

import (
	"fmt"
	"os"
	"os/exec"
)

// The original receipts and snapshots were removed in 34982cc0. Recreating
// them from today's output would defeat the tests' independent digest checks.
func Archived(path string) ([]byte, error) {
	const beforeRemoval = "3f1ab99d3e1291fb825bf3fabd53b12051ada921"
	var cmd = exec.Command("git", "--no-replace-objects", "cat-file", "blob", beforeRemoval+":"+path)
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1")
	var data, err = cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("read archived fixture %s at %s (requires Git history): %w", path, beforeRemoval, err)
	}
	return data, nil
}
