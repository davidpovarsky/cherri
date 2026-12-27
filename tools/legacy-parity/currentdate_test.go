package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutcompare"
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
