package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutcompare"
	"howett.net/plist"
)

func TestScopedDateParity(t *testing.T) {
	bin, err := ensureCompilerBinary()
	if err != nil {
		t.Fatal(err)
	}
	root, dir := findRepoRoot(), t.TempDir()
	base := "debug-scoped-currentdate"
	path := filepath.Join(root, "tests", base+".cherri")
	result := testFixture(bin, path, dir, root)
	if !result.Equal {
		t.Errorf("scoped date: %s (%d differences)", result.Status, len(result.Differences))
	}
	leftPath := filepath.Join(dir, base+"_legacy.shortcut")
	rightPath := filepath.Join(dir, base+"_v2.shortcut")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	migrated, err := os.ReadFile(filepath.Join(dir, base+"_v2.cherri"))
	if err != nil {
		t.Fatal(err)
	}
	if scopedDateParity(string(source)+"\nrawAction()", string(migrated), leftPath, rightPath) ||
		scopedDateParity(string(source), string(migrated)+"\nrawAction()", leftPath, rightPath) {
		t.Fatal("accepted altered source")
	}
	for _, fault := range []string{"late_start", "coerced_start", "unbound_start", "moved_nothing", "wrong_label",
		"blank_repeat_group", "blank_condition_group", "malformed_uuid"} {
		t.Run(fault, func(t *testing.T) {
			right, err := shortcutcompare.LoadShortcutDocument(rightPath)
			if err != nil {
				t.Fatal(err)
			}
			actions := right["WFWorkflowActions"].([]any)
			params := func(i int) map[string]any {
				return actions[i].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
			}
			value := func(i int, key string) map[string]any {
				return params(i)[key].(map[string]any)["Value"].(map[string]any)
			}
			switch fault {
			case "late_start":
				actions[14], actions[163] = actions[163], actions[14]
			case "coerced_start":
				value(14, "WFInput")["Aggrandizements"] = []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"}}
			case "unbound_start":
				value(17, "WFTimeUntilFromDate")["attachmentsByRange"].(map[string]any)["{0, 1}"].(map[string]any)["VariableName"] = "CurrentDate"
			case "moved_nothing":
				actions[163], actions[164] = actions[164], actions[163]
			case "wrong_label":
				value(28, "WFInput")["OutputName"] = "unrelated"
			case "blank_repeat_group", "blank_condition_group":
				group := params(149)["GroupingIdentifier"]
				if fault == "blank_condition_group" {
					group = params(152)["GroupingIdentifier"]
				}
				cleared := 0
				for i := range actions {
					if p, _ := actions[i].(map[string]any)["WFWorkflowActionParameters"].(map[string]any); group != nil && p["GroupingIdentifier"] == group {
						p["GroupingIdentifier"] = ""
						cleared++
					}
				}
				if cleared < 2 {
					t.Fatal("expected a complete control-flow group")
				}
			}
			raw, err := plist.Marshal(right, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			if fault == "malformed_uuid" {
				raw = bytes.ReplaceAll(raw, []byte(params(16)["UUID"].(string)), []byte("invalid"))
			}
			bad := filepath.Join(dir, fault+".shortcut")
			if err := os.WriteFile(bad, raw, 0600); err != nil {
				t.Fatal(err)
			}
			if scopedDateParity(string(source), string(migrated), leftPath, bad) {
				t.Fatal("accepted damaged timer graph")
			}
		})
	}
	for _, tc := range []struct {
		index int
		key   string
		value any
	}{
		{16, "WFVariable", nil}, {26, "WFVariable", nil}, {26, "Aggrandizements", true}, {34, "WFVariable", nil},
		{34, "WFVariable", "redirect"}, {146, "WFVariableName", "authored"}, {158, "WFVariableName", "wrong"}, {5, "WFNumberActionNumber", 42},
	} {
		left, err := shortcutcompare.LoadShortcutDocument(leftPath)
		if err != nil {
			t.Fatal(err)
		}
		right, err := shortcutcompare.LoadShortcutDocument(rightPath)
		if err != nil {
			t.Fatal(err)
		}
		if tc.value == "redirect" {
			actions := right["WFWorkflowActions"].([]any)
			params := func(i int) map[string]any {
				return actions[i].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
			}
			ref := params(34)["WFVariable"].(map[string]any)
			ref["Value"].(map[string]any)["OutputUUID"] = params(17)["UUID"]
			tc.value = ref
		}
		right["WFWorkflowActions"].([]any)[tc.index].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)[tc.key] = tc.value
		if scopedDateGraph(left, true) && scopedDateGraph(right, false) && shortcutcompare.CompareDocumentsNormalized(left, right).Equal {
			t.Errorf("accepted mutation at %d.%s", tc.index, tc.key)
		}
	}
}
