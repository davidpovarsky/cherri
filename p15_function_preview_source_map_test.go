package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type nextFunctionOwnerFields struct {
	Name             string `json:"name"`
	DeclarationStart int    `json:"declarationStart"`
	DeclarationEnd   int    `json:"declarationEnd"`
}

func nextFunctionPreviewRecord(t *testing.T, label string, value any) {
	t.Helper()
	if directory := os.Getenv("CHERRI_FUNCTION_MAP_EVIDENCE"); directory != "" {
		var path = filepath.Join(directory, strings.ReplaceAll(t.Name(), "/", "__"))
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
		var data, err = json.MarshalIndent(value, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		var name = filepath.Join(path, label+".json")
		for ordinal := 2; ; ordinal++ {
			if _, err := os.Stat(name); os.IsNotExist(err) {
				break
			}
			name = filepath.Join(path, fmt.Sprintf("%s-%d.json", label, ordinal))
		}
		if err := os.WriteFile(name, append(data, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func nextFunctionPreviewCompile(t *testing.T, source string, version int) mobileCompileResponse {
	t.Helper()
	var response = compileForMobileModeWithOptions(source, "FunctionOrigins", "v2", false,
		CompileOptions{DeriveUUIDs: true, PreviewSourceMapVersion: version})
	nextFunctionPreviewRecord(t, "version"+string(rune('0'+version)), response)
	return response
}

func nextFunctionPreviewOwner(t *testing.T, entry previewSourceEntry) *nextFunctionOwnerFields {
	t.Helper()
	var data, err = json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Function *nextFunctionOwnerFields `json:"function"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded.Function
}

func TestNextFunctionPreviewDirectBodies(t *testing.T) {
	var cases = []struct {
		name, source, declaration string
		calls                     []string
	}{
		{"void", "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\n",
			"function helper() -> Void { wait(11) }", []string{"wait(11)"}},
		{"named_default_twice", "function helper(label: Text = \"default\") -> Void { wait(12)\ntext(label) }\nhelper()\nhelper(label: \"second\")\nwait(9)\n",
			"function helper(label: Text = \"default\") -> Void { wait(12)\ntext(label) }", []string{"wait(12)"}},
		{"nested_unicode_crlf", "// שלום café 🍒\r\nfunction helper() -> Void {\r\n\tif true { wait(13) } else { wait(14) }\r\n}\r\nhelper()\r\nwait(9)",
			"function helper() -> Void {\r\n\tif true { wait(13) } else { wait(14) }\r\n}", []string{"wait(13)", "wait(14)"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			nextFunctionPreviewRecord(t, "input", test.source)
			var old = nextFunctionPreviewCompile(t, test.source, 2)
			nextNestedPreviewRequire(t, old, test.source, 2)
			for _, entry := range old.PreviewSourceMap.Entries {
				if test.source[entry.CallStart:entry.CallEnd] != "wait(9)" || nextFunctionPreviewOwner(t, entry) != nil {
					t.Fatalf("version2 function exclusion changed: %+v", entry)
				}
			}
			var result = nextFunctionPreviewCompile(t, test.source, 3)
			var actions = nextNestedPreviewRequire(t, result, test.source, 3)
			if old.PlistBase64 != result.PlistBase64 {
				t.Fatal("version3 provenance changed original deterministic full plist bytes")
			}
			var matched = make(map[string]previewSourceEntry)
			for _, entry := range result.PreviewSourceMap.Entries {
				var call = test.source[entry.CallStart:entry.CallEnd]
				if call == "wait(9)" {
					if nextFunctionPreviewOwner(t, entry) != nil {
						t.Fatal("top-level call acquired a function owner")
					}
					continue
				}
				if _, exists := matched[call]; exists {
					t.Fatalf("one authored function call emitted ambiguous editable entries: %q", call)
				}
				matched[call] = entry
				var owner = nextFunctionPreviewOwner(t, entry)
				if owner == nil || owner.Name != "helper" || owner.DeclarationStart < 0 ||
					owner.DeclarationEnd > len(test.source) ||
					test.source[owner.DeclarationStart:owner.DeclarationEnd] != test.declaration {
					t.Fatalf("function origin does not bind its actual declaration: %+v", owner)
				}
				if entry.ActionIdentifier != "is.workflow.actions.delay" ||
					actions[entry.ActionIndex].WFWorkflowActionIdentifier != entry.ActionIdentifier ||
					len(entry.Parameters) != 1 || entry.Parameters[0].WireKey != "WFDelayTime" {
					t.Fatalf("ordinary function action lost original writer provenance: %+v", entry)
				}
			}
			if len(matched) != len(test.calls) {
				t.Fatalf("function calls mapped=%d want=%d: %+v", len(matched), len(test.calls), matched)
			}
			for _, call := range test.calls {
				if _, found := matched[call]; !found {
					t.Fatalf("missing original function body call %q", call)
				}
			}
			var selected = matched[test.calls[0]]
			var argument = selected.Parameters[0]
			var request = nextNestedEditRequest(t, test.source, result, selected.ActionIndex, argument.WireKey, "23", 3)
			var okay, updated, message = nextNestedEdit(t, request)
			var expected = test.source[:argument.ArgumentStart] + "23" + test.source[argument.ArgumentEnd:]
			if !okay || updated != expected {
				t.Fatalf("exact function argument edit failed: %s\ngot=%q\nwant=%q", message, updated, expected)
			}
			nextFunctionPreviewRecord(t, "edited-source", updated)
			var rebuilt = nextFunctionPreviewCompile(t, updated, 3)
			var after = nextNestedPreviewRequire(t, rebuilt, updated, 3)
			var beforeBytes, _ = base64.StdEncoding.DecodeString(result.PlistBase64)
			var afterBytes, _ = base64.StdEncoding.DecodeString(rebuilt.PlistBase64)
			var beforeTree, beforeErr = decodeShortcutRawMap(beforeBytes)
			var afterTree, afterErr = decodeShortcutRawMap(afterBytes)
			if beforeErr != nil || afterErr != nil || len(actions) != len(after) {
				t.Fatal("cannot compare complete edited workflow")
			}
			var action = beforeTree["WFWorkflowActions"].([]any)[selected.ActionIndex].(map[string]any)
			action["WFWorkflowActionParameters"].(map[string]any)[argument.WireKey] = uint64(23)
			if !reflect.DeepEqual(beforeTree, afterTree) {
				t.Fatal("function edit changed the complete typed native graph beyond its one scalar")
			}
		})
	}
}
