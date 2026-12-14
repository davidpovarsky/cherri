package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func navigationRequest(t *testing.T, source string, navigationVersion int) (mobileCompileResponse, map[string]any) {
	t.Helper()
	request := map[string]any{
		"source": source, "name": "Navigation Contract", "mode": "v2",
		"buildProfile": "debug", "signed": false, "deriveUUIDs": true,
		"previewSourceMapVersion": 3,
		"document":                map[string]any{"uri": "", "documentId": "11111111-2222-4333-8444-555555555555", "revision": 7, "assetRevision": 2},
	}
	if navigationVersion != 0 {
		request["previewNavigationMapVersion"] = navigationVersion
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	response := compileDocumentForMobile(string(encoded))
	raw, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	if directory := os.Getenv("CHERRI_NAVIGATION_EVIDENCE"); directory != "" {
		name := strings.ReplaceAll(t.Name(), "/", "__")
		path := filepath.Join(directory, name+"-"+string(rune('0'+navigationVersion))+".json")
		if err := os.WriteFile(path, append(raw, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return response, value
}

func TestPreviewNavigationPublicContract(t *testing.T) {
	cases := []struct{ name, source, call string }{
		{"literal_first", "function helper() -> Void { wait(31) }\nhelper()\nwait(5)\n", "wait(31)"},
		{"no_arguments_first", "function helper() -> Void { getClipboard()\nwait(17) }\nhelper()\n", "getClipboard()"},
		{"unicode_crlf", "// שלום café 🍒\r\nfunction helper() -> Void {\r\n // לפני\r\n getClipboard()\r\n wait(17)\r\n}\r\nhelper()\r\n", "getClipboard()"},
		{"ordinary_top_level", "getClipboard()\nwait(17)\n", ""},
		{"uninvoked_function", "function helper() -> Void { wait(31) }\nwait(17)\n", ""},
		{"authored_default", "function helper(label: Text = \"default\") -> Void { wait(31) }\nhelper()\n", ""},
		{"complex_first", "function helper() -> Void { if true { wait(31) }\nwait(17) }\nhelper()\n", ""},
		{"complex_argument", "function helper() -> Void { wait(1 + 2)\nwait(17) }\nhelper()\n", ""},
		{"first_binding", "function helper() -> Void { let x = 3\nwait(17) }\nhelper()\n", ""},
		{"first_macro", "function helper() -> Void { debugClearLogs()\nwait(17) }\nhelper()\n", ""},
		{"no_fallback_to_second_function", "function first() -> Void { if true { wait(31) } }\nfunction second() -> Void { wait(17) }\nsecond()\n", ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			original, old := navigationRequest(t, test.source, 0)
			if !original.OK {
				t.Fatal(original.Error)
			}
			if _, exists := old["previewNavigationMap"]; exists {
				t.Fatal("no opt-in published a navigation map")
			}
			result, current := navigationRequest(t, test.source, 1)
			if !result.OK {
				t.Fatal(result.Error)
			}
			nav, exists := current["previewNavigationMap"].(map[string]any)
			if !exists {
				t.Fatal("explicit navigation request has no independent sidecar")
			}
			delete(current, "previewNavigationMap")
			if !reflect.DeepEqual(old, current) {
				t.Fatal("navigation changed the original response, source map, symbols or complete plist")
			}
			sourceMap := result.PreviewSourceMap
			if nav["version"] != float64(1) || nav["mode"] != "v2" ||
				nav["name"] != result.Name || nav["buildProfile"] != "debug" ||
				nav["sourceSHA256"] != sourceMap.SourceSHA256 ||
				nav["plistSHA256"] != sourceMap.PlistSHA256 ||
				nav["actionCount"] != float64(sourceMap.ActionCount) ||
				!reflect.DeepEqual(nav["document"], old["document"]) {
				t.Fatalf("navigation envelope lost original source/plist/document identity: %+v", nav)
			}
			integrity, okay := nav["integritySHA256"].(string)
			if !okay || len(integrity) != 64 {
				t.Fatal("missing navigation integrity")
			}
			anchor, exists := nav["initialAction"].(map[string]any)
			if test.call == "" {
				if exists {
					t.Fatalf("unsupported prefix acquired a later navigation anchor: %+v", anchor)
				}
				return
			}
			if !exists {
				t.Fatal("proven first authored call has no navigation anchor")
			}
			start, end := int(anchor["callStart"].(float64)), int(anchor["callEnd"].(float64))
			index := int(anchor["actionIndex"].(float64))
			if start < 0 || end > len(test.source) || start >= end || test.source[start:end] != test.call ||
				index <= 0 || index >= sourceMap.ActionCount ||
				anchor["generatedPrefixEnd"] != float64(index) || anchor["reason"] != "function-dispatch" {
				t.Fatalf("navigation target does not bind the exact source call and exclusive generated prefix: %+v", anchor)
			}
			actions := nextNestedPreviewRequire(t, result, test.source, 3)
			if actions[index].WFWorkflowActionIdentifier != anchor["actionIdentifier"] {
				t.Fatal("navigation identifier disagrees with actual action")
			}
			owner, okay := anchor["function"].(map[string]any)
			if !okay || owner["name"] != "helper" || int(owner["declarationStart"].(float64)) > start || int(owner["declarationEnd"].(float64)) < end {
				t.Fatal("navigation lost canonical function ownership")
			}
			if test.call == "getClipboard()" {
				for _, entry := range sourceMap.Entries {
					if entry.ActionIndex == index {
						t.Fatal("navigation-only no-argument action acquired an editable entry")
					}
				}
				request := nextNestedEditRequest(t, test.source, result, index, "WFInput", "23", 3)
				okay, updated, _ := nextNestedEdit(t, request)
				if okay || updated != test.source {
					t.Fatal("navigation-only action granted scalar edit authority")
				}
			}
		})
	}
}
