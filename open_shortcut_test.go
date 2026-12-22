package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestOpenShortcutOffMacOSExitsClearly(t *testing.T) {
	if darwin {
		t.Skip("opens the Shortcut on macOS")
	}
	if os.Getenv("CHERRI_OPEN_CHILD") != "" {
		openShortcut()
		return
	}
	var command = exec.Command(os.Args[0], "-test.run=^TestOpenShortcutOffMacOSExitsClearly$")
	command.Env = append(os.Environ(), "CHERRI_OPEN_CHILD=1")
	var output, err = command.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "only supported on macOS") {
		t.Fatalf("err=%v output=%s", err, output)
	}
}
