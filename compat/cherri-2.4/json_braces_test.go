package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJSONBraces(t *testing.T) {
	const src = `getDictionary("{\"model\":\"test\"}")
getDictionary("{}")
getDictionary("{ }")
getDictionary("\{\"a\":[{},\{\"b\":\"🍒שלום\"\}]\}")
getDictionary('{"key":"{Clipboard}"}')
@s = "ok"
show("🍒אב{}{@s} {\"a\":[{\"b\":\"{@s}\"}]} x{2,4}y{3}")
`
	var a = compiledActions(t, src)
	type dict = map[string]any
	for i, want := range []string{`{"model":"test"}`, "{}", "{ }", `{"a":[{},{"b":"🍒שלום"}]}`, `{"key":"{Clipboard}"}`} {
		var producer = a[2*i]["WFWorkflowActionParameters"].(dict)
		var ref = a[2*i+1]["WFWorkflowActionParameters"].(dict)["WFInput"].(dict)["Value"].(dict)
		if a[2*i+1]["WFWorkflowActionIdentifier"] != "is.workflow.actions.detect.dictionary" || producer["UUID"] == nil || ref["OutputUUID"] != producer["UUID"] {
			t.Fatal(a[2*i : 2*i+2])
		}
		var input = producer["WFTextActionText"]
		if token, ok := input.(dict); ok {
			var body = token["Value"].(dict)
			if refs, _ := body["attachmentsByRange"].(dict); len(refs) != 0 {
				t.Fatal(body)
			}
			input = body["string"]
		}
		if input != want {
			t.Fatalf("got %v, want %s", input, want)
		}
	}
	var body = a[12]["WFWorkflowActionParameters"].(dict)["Text"].(dict)["Value"].(dict)
	var refs = body["attachmentsByRange"].(dict)
	if body["string"] != "🍒אב{}\ufffc {\"a\":[{\"b\":\"\ufffc\"}]} x{2,4}y{3}" || len(refs) != 2 {
		t.Fatal(body)
	}
	for _, pos := range []string{"{6, 1}", "{20, 1}"} {
		if ref, ok := refs[pos].(dict); !ok || ref["VariableName"] != "s" || ref["Type"] != "Variable" {
			t.Fatal(refs)
		}
	}
}

func TestJSONBracesUnknownReference(t *testing.T) {
	var file = filepath.Join(t.TempDir(), "unknown.cherri")
	if err := os.WriteFile(file, []byte(`show("{\"x\":\"{missing}\"}")`+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if msg := compileInSubprocess(t, file); !strings.Contains(msg, "Undefined inline reference 'missing'") {
		t.Fatal(msg)
	}
}

func TestJSONBracesNumericNames(t *testing.T) {
	// Both compatibility grammars allow digits at the start of a name.
	var a = compiledActions(t, `const 2way = text("a")
@3 = "b"
const 4 = text("c")
show("{2way} {@3} {4} x{5}")
`)
	type dict = map[string]any
	var body = a[len(a)-1]["WFWorkflowActionParameters"].(dict)["Text"].(dict)["Value"].(dict)
	if body["string"] != "\ufffc \ufffc \ufffc x{5}" {
		t.Fatal(body)
	}
}

func TestJSONBracesLiteralMarker(t *testing.T) {
	var a = compiledActions(t, "@s = \"ok\"\nshow(\"🍒{}\ufffc{@s}\")\n")
	type dict = map[string]any
	var body = a[2]["WFWorkflowActionParameters"].(dict)["Text"].(dict)["Value"].(dict)
	var refs = body["attachmentsByRange"].(dict)
	if body["string"] != "🍒{}\ufffc\ufffc" || len(refs) != 1 || refs["{5, 1}"] == nil {
		t.Fatal(body)
	}
}

func TestJSONBracesEscapedClipboard(t *testing.T) {
	var a = compiledActions(t, `@s = "ok"
getDictionary("{\"key\":\"\{Clipboard\}🍒{@s}\"}")
`)
	type dict = map[string]any
	var body = a[2]["WFWorkflowActionParameters"].(dict)["WFTextActionText"].(dict)["Value"].(dict)
	var refs = body["attachmentsByRange"].(dict)
	if body["string"] != "{\"key\":\"{Clipboard}🍒\ufffc\"}" || len(refs) != 1 || refs["{21, 1}"] == nil {
		t.Fatal(body)
	}
}

func TestJSONBracesBeforeNumericBinding(t *testing.T) {
	var a = compiledActions(t, `show("x{4}y{5}")
const 4 = text("c")
@5 = "d"
show("{4}{@5}")
`)
	type dict = map[string]any
	var before = a[0]["WFWorkflowActionParameters"].(dict)["Text"].(dict)["Value"].(dict)
	var after = a[len(a)-1]["WFWorkflowActionParameters"].(dict)["Text"].(dict)["Value"].(dict)
	var refs = after["attachmentsByRange"].(dict)
	var uuid = a[1]["WFWorkflowActionParameters"].(dict)["UUID"]
	if before["string"] != "x{4}y{5}" || after["string"] != "\ufffc\ufffc" ||
		uuid == nil || refs["{0, 1}"].(dict)["OutputUUID"] != uuid || refs["{1, 1}"].(dict)["VariableName"] != "5" {
		t.Fatalf("before %v, after %v", before, after)
	}
}
