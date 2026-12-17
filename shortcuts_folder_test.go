package main

import (
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

func TestGetShortcutsFolderPreviewOrigin(t *testing.T) {
	for _, source := range []string{
		`getShortcuts("lumen")`,
		`getShortcuts("lumen", identifier: "00000000-0000-4000-8000-000000000001")`,
	} {
		preview, actions := rp41PreviewControlCompile(t, source, CompileOptions{})
		found := false
		for index, action := range actions {
			if action.WFWorkflowActionIdentifier != "is.workflow.actions.getmyworkflows" {
				continue
			}
			found = true
			edited, err := rp41ApplyPreviewEdit(t, source, preview, index, "Folder", `"תיקייה"`)
			if err != nil || edited != strings.Replace(source, "lumen", "תיקייה", 1) {
				t.Fatalf("folder origin: %q %v", edited, err)
			}
			if strings.Contains(source, "identifier:") {
				edited, err = rp41ApplyPreviewEdit(t, source, preview, index, "Folder.Identifier", `"00000000-0000-4000-8000-000000000002"`)
				if err != nil || edited != strings.Replace(source, "000001", "000002", 1) {
					t.Fatalf("identifier origin: %q %v", edited, err)
				}
				omitted, omissionErr := rp41ApplyPreviewEdit(t, source, preview, index, "Folder.Identifier", `""`)
				if omissionErr != nil || omitted != `getShortcuts("lumen", identifier: "")` {
					t.Fatalf("identifier omission: %q %v", omitted, omissionErr)
				}
			}
		}
		if !found {
			t.Fatal("missing getShortcuts action")
		}
	}
}

func TestGetShortcutsFolderRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, call string
		folder     any
	}{
		{"all", "getShortcuts()", nil},
		{"explicit-empty-container", "getShortcuts()", nil},
		{"english", `getShortcuts("lumen")`, map[string]any{"DisplayString": "lumen"}},
		{"hebrew", `getShortcuts("קיצורים שלי")`, map[string]any{"DisplayString": "קיצורים שלי"}},
		{"empty", `getShortcuts("")`, map[string]any{"DisplayString": ""}},
		{"identified", `getShortcuts("lumen", identifier: "00000000-0000-4000-8000-000000000001")`, map[string]any{"DisplayString": "lumen", "Identifier": "00000000-0000-4000-8000-000000000001"}},
		{"cleared-identifier", `getShortcuts("lumen", identifier: "")`, map[string]any{"DisplayString": "lumen"}},
		{"historical", "getShortcuts()", "lumen"},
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
			raw := tc.name == "historical" || tc.name == "opaque"
			if raw {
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
				if !raw && tc.name != "explicit-empty-container" && plan.Decisions[index].Classification != "NATURAL_VERIFIED" {
					t.Fatalf("expected named import: %+v", plan.Decisions[index])
				}
			}
		})
	}
}
