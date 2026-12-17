/*
 * Copyright (c) Cherri
 */

package main

import (
	"os"
	"path/filepath"
	"testing"

	"howett.net/plist"
)

func TestCLIImportRequiresWorkflowActions(t *testing.T) {
	const missingActions = "This property list does not contain an Apple Shortcuts workflow."
	var empty = baseTestHeader()
	empty["WFWorkflowActions"] = []any{}
	for _, format := range []struct {
		name  string
		value int
	}{
		{"xml", plist.XMLFormat},
		{"binary", plist.BinaryFormat},
	} {
		for _, fixture := range []struct {
			name  string
			data  map[string]any
			valid bool
		}{
			{"unrelated", map[string]any{"CFBundleIdentifier": "com.example.app"}, false},
			{"empty", empty, true},
		} {
			var data, err = plist.Marshal(fixture.data, format.value)
			if err != nil {
				t.Fatal(err)
			}
			for _, fidelity := range []string{"", "lossless", "hybrid", "semantic"} {
				var label = fidelity
				if label == "" {
					label = "default"
				}
				t.Run(format.name+"/"+fixture.name+"/"+label, func(t *testing.T) {
					var dir = t.TempDir()
					var input = filepath.Join(dir, "input.plist")
					var output = filepath.Join(dir, "output.cherri")
					if err := os.WriteFile(input, data, 0600); err != nil {
						t.Fatal(err)
					}
					var result, err = ExecuteImportPipeline(ImportOptions{
						InputPath: input, OutputPath: output, Fidelity: fidelity,
					})
					if fixture.valid {
						if err != nil || result == nil || result.FinalSource == "" {
							t.Fatalf("empty workflow import failed: %v", err)
						}
						if written, err := os.ReadFile(output); err != nil || string(written) != result.FinalSource {
							t.Fatalf("missing or inconsistent workflow output: %v", err)
						}
						return
					}
					if err == nil || err.Error() != missingActions || result != nil {
						t.Fatalf("expected nil result and %q, got result %v and error %v", missingActions, result, err)
					}
					if _, err := os.Stat(output); !os.IsNotExist(err) {
						t.Fatalf("rejected plist must leave no output: %v", err)
					}
				})
			}
		}
	}
}
