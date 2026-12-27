package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"howett.net/plist"
)

// Apple's "has any value" is true for an empty text, so ?? also has to compare
// with one. An empty text cannot have the other types, which need no comparison.
func TestCoalesceChecksForEmptyText(t *testing.T) {
	for source, compares := range map[string]bool{
		`@v = ""`:                               true,
		`@v: text`:                              true,
		"@d = {\"k\": \"\"}\nconst v = @d['k']": true,
		`@v = 5`:                                false,
		`@v = {"k": ""}`:                        false,
	} {
		var name = "@v"
		if strings.Contains(source, "const v") {
			name = "@d['k']"
			source = strings.Split(source, "\n")[0]
		}
		var file = filepath.Join(t.TempDir(), "coalesce.cherri")
		if err := os.WriteFile(file, []byte(source+"\nconst r = "+name+" ?? \"fallback\"\nshow(\"{r}\")\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		var output = compileInSubprocess(t, file)
		var data, err = os.ReadFile(strings.TrimSuffix(file, ".cherri") + "_unsigned.shortcut")
		if err != nil {
			t.Fatal(err, output)
		}
		var workflow struct{ WFWorkflowActions []map[string]any }
		if _, err = plist.Unmarshal(data, &workflow); err != nil {
			t.Fatal(err)
		}
		var end = paramsOf(workflow.WFWorkflowActions[len(workflow.WFWorkflowActions)-2])
		if end["CustomOutputName"] != "r" || end["WFControlFlowMode"] != uint64(2) {
			t.Fatal(end)
		}
		requireLink(t, end, textRef(paramsOf(workflow.WFWorkflowActions[len(workflow.WFWorkflowActions)-1])["Text"], 0))
		var found bool
		for _, action := range workflow.WFWorkflowActions {
			var params, _ = action["WFWorkflowActionParameters"].(map[string]any)
			var table, _ = params["WFConditions"].(map[string]any)
			var value, _ = table["Value"].(map[string]any)
			var rows, _ = value["WFActionParameterFilterTemplates"].([]any)
			if len(rows) == 2 {
				var right, written = rows[1].(map[string]any)["WFConditionalActionString"]
				found = written && right == ""
			}
		}
		if found != compares {
			t.Errorf("%s: compares with an empty text: %t, want %t", source, found, compares)
		}
	}
}
