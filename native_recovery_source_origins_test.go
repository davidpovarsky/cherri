package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func recoveryStatement(t *testing.T, entry previewSourceEntry) *struct {
	Start int `json:"start"`
	End   int `json:"end"`
} {
	t.Helper()
	var data, err = json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Statement *struct {
			Start int `json:"start"`
			End   int `json:"end"`
		} `json:"statement"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	return wire.Statement
}

func TestNativeRecoveryAuthoredStructuralOrigins(t *testing.T) {
	for _, tc := range []struct{ name, source, call, statement string }{
		{"hebrew_no_eof", "show(\"שלום דוד\")", "show(\"שלום דוד\")", "show(\"שלום דוד\")"},
		{"hebrew_newline", "show(\"שלום דוד\")\n", "show(\"שלום דוד\")", "show(\"שלום דוד\")"},
		{"empty", "show(\"\")", "show(\"\")", "show(\"\")"},
		{"no_argument", "getClipboard()", "getClipboard()", "getClipboard()"},
		{"binding", "let message = text(\"שלום 👩‍💻\")\nshow(message)", "text(\"שלום 👩‍💻\")", "let message = text(\"שלום 👩‍💻\")"},
		{"reference", "let message = text(\"שלום\")\nshow(message)", "show(message)", "show(message)"},
		{"custom_builder", "containsText(\"haystack needle\", text: \"needle\")", "containsText(\"haystack needle\", text: \"needle\")", "containsText(\"haystack needle\", text: \"needle\")"},
		{"nested", "if true {\n  show(\"שלום\")\n}\n", "show(\"שלום\")", "show(\"שלום\")"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response = nextNestedPreviewRequest(t, tc.source, 3, "v2", nil)
			nextNestedPreviewRequire(t, response, tc.source, 3)
			var found = 0
			for _, entry := range response.PreviewSourceMap.Entries {
				if tc.source[entry.CallStart:entry.CallEnd] != tc.call {
					continue
				}
				found++
				var statement = recoveryStatement(t, entry)
				if statement == nil {
					t.Fatal("ordinary authored call has no statement provenance")
				}
				if statement.Start < 0 || statement.End > len(tc.source) || statement.Start >= statement.End ||
					tc.source[statement.Start:statement.End] != tc.statement {
					t.Fatalf("wrong statement range: %+v", statement)
				}
			}
			if found != 1 {
				t.Fatalf("ordinary authored call has %d source origins, want one", found)
			}
		})
	}
}

func TestNativeRecoveryEmptyTextRemainsEditable(t *testing.T) {
	const source = "show(\"\")"
	var response = nextNestedPreviewRequest(t, source, 3, "v2", nil)
	nextNestedPreviewRequire(t, response, source, 3)
	var index = -1
	for _, entry := range response.PreviewSourceMap.Entries {
		if entry.ActionIdentifier == "is.workflow.actions.showresult" {
			index = entry.ActionIndex
		}
	}
	if index < 0 {
		t.Fatal("clearing the text lost its original source map")
	}
	var ok, updated, failure = nextNestedEdit(t, nextNestedEditRequest(t, source, response, index, "Text", "\"שלום\"", 3))
	if !ok || updated != "show(\"שלום\")" {
		t.Fatalf("empty literal cannot be edited again: %v %s %q", ok, failure, updated)
	}
}

func TestNativeRecoveryGeneratedOriginsRemainUneditable(t *testing.T) {
	const source = "copy repeated { wait(2) }\npaste repeated\npaste repeated\nwait(7)\n"
	var response = nextNestedPreviewRequest(t, source, 3, "v2", nil)
	nextNestedPreviewRequire(t, response, source, 3)
	for _, entry := range response.PreviewSourceMap.Entries {
		if source[entry.CallStart:entry.CallEnd] != "wait(7)" {
			t.Fatalf("generated/copy action acquired source ownership: %+v", entry)
		}
	}
	if len(response.PreviewSourceMap.Entries) != 1 {
		t.Fatal("missing ordinary control origin")
	}
}

func TestNativeRecoveryStatementMetadataPreservesCompilerGraph(t *testing.T) {
	for _, source := range []string{"show(\"שלום דוד\")", "getClipboard()", "let message = text(\"Hello\")\nshow(message)\n", "if true { wait(2) }\n"} {
		var old = nextFunctionPreviewCompile(t, source, 1)
		var current = nextFunctionPreviewCompile(t, source, 3)
		if !old.OK || !current.OK {
			t.Fatalf("compiler fixture failed: %s / %s", old.Error, current.Error)
		}
		if old.PlistBase64 != current.PlistBase64 {
			t.Fatal("source metadata changed the compiled plist")
		}
		for _, entry := range old.PreviewSourceMap.Entries {
			if recoveryStatement(t, entry) != nil {
				t.Fatal("version-one contract acquired v3-only metadata")
			}
		}
	}
}

func TestNativeRecoveryStructuralOriginDoesNotGrantScalarInverse(t *testing.T) {
	const source = "containsText(\"haystack needle\", text: \"needle\")\nshow(\"valid\")\n"
	var response = nextNestedPreviewRequest(t, source, 3, "v2", nil)
	var actions = nextNestedPreviewRequire(t, response, source, 3)
	var index = -1
	for i, action := range actions {
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.text.match" {
			index = i
		}
	}
	if index < 0 {
		t.Fatal("missing transformed action")
	}
	var ok, updated, failure = nextNestedEdit(t, nextNestedEditRequest(t, source, response, index, "WFMatchTextPattern", "\"changed\"", 3))
	if ok || updated != source || !strings.Contains(failure, "read-only") {
		t.Fatalf("structural metadata authorized unknown scalar inverse: %v %s", ok, failure)
	}
}

// These original compiler fixtures also provide the wire evidence used by the
// Swift wrapper/atomic-statement proof. Their native graph must not change when
// the source sidecar version changes.
func TestNativeRecoveryCompilerGeneratedControlAndInputGraphs(t *testing.T) {
	for _, source := range []string{
		"for cherriRepeatItem in [\"Item\"] {\nwait(0)\n}\n",
		"show(text(\"שלום\"))",
		"show(123)",
		"number(123)",
	} {
		old := nextFunctionPreviewCompile(t, source, 1)
		current := nextFunctionPreviewCompile(t, source, 3)
		if !old.OK || !current.OK {
			t.Fatalf("original fixture failed: %s / %s", old.Error, current.Error)
		}
		if old.PlistBase64 != current.PlistBase64 {
			t.Fatal("statement metadata altered the original generated graph")
		}
		actions := nextNestedPreviewRequire(t, current, source, 3)
		wire, err := json.Marshal(actions)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("ORIGINAL_GRAPH source=%q actions=%s", source, wire)
	}
}
