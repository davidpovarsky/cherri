package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"howett.net/plist"
)

// A native CustomOutputName is a display label, not necessarily a legal V2
// expression identifier. Preserve the complete workflow and producer identity
// while reserving keywords only in the semantic V2 output-name allocator.
func TestSemanticImportV2OutputKeywordNames(t *testing.T) {
	for _, tc := range []struct {
		name, first, second string
	}{
		{"shortcut", "shortcut", "stableSecond"},
		{"type", "type", "stableSecond"},
		{"import", "import", "stableSecond"},
		{"collision", "shortcut", "shortcut_val"},
		{"ordinary", "stableFirst", "stableSecond"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := semanticKeywordTestCompile("const first = renameShortcut(ShortcutInput, \"shortcut type import literal <&>\")\nconst second = renameShortcut(ShortcutInput, \"shortcut_val\")\nchangeShortcutIcon(first)\nchangeShortcutIcon(second)\n", "legacy")
			if err != nil {
				t.Fatal(err)
			}
			actions := root["WFWorkflowActions"].([]any)
			if len(actions) != 4 {
				t.Fatalf("expected four original operations, got %d", len(actions))
			}
			labels := map[string]string{}
			for index, name := range []string{tc.first, tc.second} {
				params := actions[index].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
				labels[params["UUID"].(string)] = name
				params["CustomOutputName"] = name
			}
			var renameLabels func(any)
			renameLabels = func(value any) {
				switch v := value.(type) {
				case map[string]any:
					if v["Type"] == "ActionOutput" {
						if label, found := labels[v["OutputUUID"].(string)]; found {
							v["OutputName"] = label
						}
					}
					for _, child := range v {
						renameLabels(child)
					}
				case []any:
					for _, child := range v {
						renameLabels(child)
					}
				}
			}
			renameLabels(root)
			data, err := plist.Marshal(root, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			input := filepath.Join(dir, "native-labels.shortcut")
			if err := os.WriteFile(input, data, 0600); err != nil {
				t.Fatal(err)
			}
			// V2 first verifies that its context does not leak into the following
			// Legacy request in the same embedded process.
			for _, mode := range []string{"v2", "legacy"} {
				t.Run(mode, func(t *testing.T) {
					result, err := ExecuteImportPipeline(ImportOptions{
						InputPath: input, OutputPath: filepath.Join(dir, mode+".cherri"),
						Mode: mode, Fidelity: "semantic",
					})
					if err != nil {
						t.Fatal(err)
					}
					if semanticDecompileV2OutputIdentifiers {
						t.Fatal("semantic V2 identifier context leaked after import")
					}
					if !strings.Contains(result.FinalSource, "shortcut type import literal <&>") {
						t.Fatal("literal content was rewritten with the output label")
					}
					back, err := semanticKeywordTestCompile(result.FinalSource, mode)
					if err != nil {
						t.Fatalf("%v\n%s", err, result.FinalSource)
					}
					comparison := CompareShortcutDocsFullWorkflowSemantic(root, back)
					if !comparison.Equal {
						t.Fatalf("complete original workflow or producer links changed: %+v\n%s", comparison, result.FinalSource)
					}
					backActions := back["WFWorkflowActions"].([]any)
					first := backActions[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
					second := backActions[1].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
					if first["CustomOutputName"] == second["CustomOutputName"] {
						t.Fatal("output-name collision collapsed distinct producers")
					}
					if mode == "legacy" || tc.name == "ordinary" {
						if first["CustomOutputName"] != tc.first || second["CustomOutputName"] != tc.second {
							t.Fatal("unaffected Legacy or ordinary V2 output names changed")
						}
					}
				})
			}
		})
	}
}

func TestSemanticImportV2OutputKeywordContextRestoredOnError(t *testing.T) {
	resetCompilerStateFully()
	t.Cleanup(resetCompilerStateFully)
	if semanticDecompileV2OutputIdentifiers {
		t.Fatal("unexpected active import context before failure test")
	}
	if err := runSemanticDecompileSafely([]byte("not a shortcut plist"), true); err == nil {
		t.Fatal("invalid native source unexpectedly decompiled")
	}
	// The original error renderer ends with an ANSI reset, without a newline.
	// Close that line so the untouched go test2json reader sees the test terminator.
	fmt.Fprintln(os.Stdout)
	if semanticDecompileV2OutputIdentifiers {
		t.Fatal("semantic V2 identifier context leaked after failed decompilation")
	}
}

// Use the original complete compiler result, including every workflow header.
// compileHybridSource deliberately returns only an action graph for Legacy.
func semanticKeywordTestCompile(src, mode string) (map[string]any, error) {
	result := compileForMobileMode(src, "Semantic output names", mode, false)
	if !result.OK {
		return nil, fmt.Errorf("original full compiler: %s", result.Error)
	}
	data, err := base64.StdEncoding.DecodeString(result.PlistBase64)
	if err != nil {
		return nil, err
	}
	var root map[string]any
	if _, err := plist.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	return root, nil
}
