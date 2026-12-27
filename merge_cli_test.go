package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeRejectsLossyInput(t *testing.T) {
	for _, data := range []string{
		`{"WFWorkflowActions":[{"WFWorkflowActionIdentifier":"app.Intent"}],"WFWorkflowActions":[]}`,
		`{"WFWorkflowActions":[],"private":{"one":true,"one":false}}`,
		`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>WFWorkflowActions</key><array/><key>WFWorkflowActions</key><array/></dict></plist>`,
		"{\"WFWorkflowActions\":[],\"note\":\"\xff\"}",
		"bplist00",
		"not a plist",
	} {
		if _, err := loadMergeInput("input.shortcut", "v2", []byte(data)); err == nil {
			t.Errorf("accepted malformed %q", data)
		}
	}
}

// Run the real command in a child. A parser exit must not end the test process.
func TestMergeSourceDiagnostics(t *testing.T) {
	if dir := os.Getenv("CHERRI_MERGE_DIAGNOSTIC_TEST_DIR"); dir != "" {
		os.Args = []string{os.Args[0], "merge", "menu", "--check", "--json", "--edition", os.Getenv("CHERRI_MERGE_TEST_EDITION"), filepath.Join(dir, "First.cherri"), filepath.Join(dir, "Second.cherri")}
		main()
		return
	}
	for _, edition := range []string{"legacy", "v2"} {
		for _, item := range []struct {
			name, source, include string
			code                  int
		}{
			{"warn", "getFile(nil)", "documents", 0},
			{"reject", "deletePhotos(nil)", "photos", 1},
		} {
			t.Run(edition+"/"+item.name, func(t *testing.T) {
				dir := t.TempDir()
				program := item.source + "\n"
				if edition == "legacy" {
					program = "#include 'actions/" + item.include + "'\n" + program
				}
				for name, source := range map[string]string{"First": "show(\"ok\")\n", "Second": program} {
					if err := os.WriteFile(filepath.Join(dir, name+".cherri"), []byte(source), 0600); err != nil {
						t.Fatal(err)
					}
				}
				cmd := exec.Command(os.Args[0], "-test.run=^TestMergeSourceDiagnostics$")
				cmd.Env = append(os.Environ(), "CHERRI_MERGE_DIAGNOSTIC_TEST_DIR="+dir, "CHERRI_MERGE_TEST_EDITION="+edition)
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				output, err := cmd.Output()
				var report struct {
					Actions int
					Error   string
				}
				if cmd.ProcessState.ExitCode() != item.code || json.Unmarshal(output, &report) != nil {
					t.Fatalf("merge exit %v, stdout %q, stderr %q", err, output, stderr.String())
				}
				if item.code == 0 {
					if report.Actions == 0 || report.Error != "" || !strings.Contains(stderr.String(), "getFile: Missing required") {
						t.Fatalf("missing warning or actions: %+v, stderr %q", report, stderr.String())
					}
				} else if report.Error != "input 2: source compilation failed; check the edition and compile alone" || report.Actions != 0 {
					t.Fatalf("unexpected error report: %+v", report)
				}
			})
		}
	}
}
