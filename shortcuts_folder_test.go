package main

import (
	"reflect"
	"testing"

	"howett.net/plist"
)

func TestGetShortcutsFolderRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, call string
		folder     any
	}{
		{"all", "getShortcuts()", nil},
		{"explicit-empty-container", "getShortcuts()", nil},
		{"english", `getShortcuts("My Shortcuts")`, "My Shortcuts"},
		{"hebrew", `getShortcuts("קיצורים שלי")`, "קיצורים שלי"},
		{"empty", `getShortcuts("")`, ""},
		// Synthetic preservation probe, not a claim about Apple's picker format.
		{"opaque", "getShortcuts()", map[string]any{"unknownRef": "fixture", "nested": map[string]any{"label": "תיקייה"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			workflow, err := compileHybridSource(tc.call+"\n", false)
			if err != nil {
				t.Fatal(err)
			}
			rows := workflow["WFWorkflowActions"].([]any)
			index := -1
			for i, row := range rows {
				if debugParamMap(row)["WFWorkflowActionIdentifier"] == "is.workflow.actions.getmyworkflows" {
					if index != -1 {
						t.Fatal("duplicate getShortcuts action")
					}
					index = i
				}
			}
			if index == -1 {
				t.Fatalf("missing getShortcuts action: %v", rows)
			}
			action := debugParamMap(rows[index])
			params := debugParamMap(action["WFWorkflowActionParameters"])
			if tc.name == "explicit-empty-container" {
				action["WFWorkflowActionParameters"] = map[string]any{}
			}
			if _, opaque := tc.folder.(map[string]any); opaque {
				params = map[string]any{"Folder": tc.folder}
				action["WFWorkflowActionParameters"] = params
			}
			if folder, exists := params["Folder"]; exists != (tc.folder != nil) || !reflect.DeepEqual(folder, tc.folder) {
				t.Fatalf("unexpected Folder: %v", params)
			}
			for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
				doc, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, workflow, format))
				if err != nil {
					t.Fatal(err)
				}
				plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "getShortcuts-"+tc.name, true)
				if err != nil {
					t.Fatal(err)
				}
				if _, opaque := tc.folder.(map[string]any); !opaque && tc.name != "explicit-empty-container" && plan.Decisions[index].Classification != "NATURAL_VERIFIED" {
					t.Fatalf("expected named import: %+v", plan.Decisions[index])
				}
			}
		})
	}
}
