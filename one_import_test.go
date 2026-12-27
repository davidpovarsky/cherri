package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

func oneImportTree(path, code string) *s.Program {
	return a.Parse(source.NewFile(source.DocumentID(path), path, 1, code))
}
func oneImportFixture(t *testing.T, root map[string]any, fidelity string) *ImportResult {
	t.Helper()
	folder := t.TempDir()
	input := filepath.Join(folder, "sample.shortcut")
	data, err := plist.Marshal(root, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(input, data, 0600); err != nil {
		t.Fatal(err)
	}
	result, err := ExecuteImportPipeline(ImportOptions{Mode: "one", InputPath: input, Fidelity: fidelity})
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(result.OutputPath)
	if err != nil || string(text) != result.FinalSource {
		t.Fatalf("missing source %v", err)
	}
	data, _, issues := compileOne(oneImportTree(result.OutputPath, string(text)), BuildProfileRelease)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	actual, err := decodeShortcutRawMap(data)
	if err != nil || !plistValuesStrictlyEqual(actual, root) {
		t.Fatalf("tree mismatch %v: %#v", err, actual)
	}
	return result
}

func TestOneImportExactRowAndEdits(t *testing.T) {
	root := map[string]any{"PrivateHeader": []any{true, "x"}, "WFWorkflowActions": []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{"UUID": "first", "CustomOutputName": "greeting", "WFTextActionText": "Hi"}},
		map[string]any{"WFWorkflowActionIdentifier": "org.example.unknown", "Envelope": map[string]any{"extra": 2}, "WFWorkflowActionParameters": map[string]any{"UUID": "second", "CustomOutputName": "response", "payload": []any{map[string]any{"WFSerializationType": "VendorToken", "Value": map[string]any{"Type": "ActionOutput", "OutputUUID": "first", "OutputName": "greeting", "Aggrandizements": []any{map[string]any{"Type": "Opaque"}}}}, []byte{2, 3}, 1.0, true}}},
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.showresult", "WFWorkflowActionParameters": map[string]any{"Text": map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{"string": "🧭\ufffc", "attachmentsByRange": map[string]any{"{2, 1}": map[string]any{"Type": "ActionOutput", "OutputName": "response", "OutputUUID": "second"}}}}}},
	}}
	r := oneImportFixture(t, root, "")
	if strings.Count(r.FinalSource, "native.action(") != 1 || !strings.Contains(r.FinalSource, "native.ref(greeting)") || !strings.Contains(r.FinalSource, "native.plist(") || !strings.Contains(r.FinalSource, `show("🧭{response}")`) {
		t.Fatal(r.FinalSource)
	}
	edit := strings.NewReplacer("const greeting", "const welcome", "ref(greeting)", "ref(welcome)", `"Hi"`, `"Changed"`).Replace(r.FinalSource) + `comment("added")` + "\n"
	b, _, issues := compileOne(oneImportTree(r.OutputPath, edit), BuildProfileRelease)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	doc, err := DecodeNativeShortcutDocument(b)
	if err != nil || len(doc.Actions) != 4 || doc.Actions[0].Parameters["WFTextActionText"] != "Changed" || !plistValuesStrictlyEqual(doc.Actions[1].RawAction, root["WFWorkflowActions"].([]any)[1]) {
		t.Fatal("edit did not preserve links", err)
	}
	for _, bad := range []string{strings.Replace(edit, "ref(welcome)", "ref(response)", 1), strings.Replace(edit, "org.example.unknown", "org.example.other", 1), strings.Replace(edit, "native.ref(welcome)", `"first"`, 1)} {
		if _, _, issues := compileOne(oneImportTree(r.OutputPath, bad), BuildProfileRelease); len(issues) == 0 {
			t.Fatal("conflicting edit passed")
		}
	}
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(r.OutputPath), "cherri-import-*.plist"))
	if len(files) != 1 {
		t.Fatal(files)
	}
	if err = os.WriteFile(files[0], []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, issues := compileOne(oneImportTree(r.OutputPath, r.FinalSource), BuildProfileRelease); len(issues) == 0 {
		t.Fatal("changed sidecar accepted")
	}
	if archive := oneImportFixture(t, root, "lossless"); !strings.HasPrefix(archive.FinalSource, "native.workflow(") {
		t.Fatal("not a standalone archive")
	}
}

func TestOneImportOpaqueAction(t *testing.T) {
	code := `const message = text("Hi")
const result = native.action("org.example.unknown", parameters: {"data": [{"ref": native.ref(message)}]})
show("Received {result}")`
	tree := oneImportTree("sample.cherri", code)
	b, _, issues := compileOne(tree, BuildProfileRelease)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	doc, err := DecodeNativeShortcutDocument(b)
	if err != nil || len(doc.Actions) < 3 || len(doc.Actions[1].ReferencedUUIDs) != 1 || doc.Actions[1].ReferencedUUIDs[0] != doc.Actions[0].UUID {
		t.Fatal("lost nested reference", err)
	}
	report, err := shortcutdebug.Debug(shortcutdebug.Options{Plist: b, Catalog: newDebugCatalog(), Release: true})
	if err != nil || len(report.Runs) == 0 || len(report.Runs[0].Steps) < 2 || !strings.Contains(report.Runs[0].Steps[1].Note, "Unverified") {
		t.Fatal(err, report)
	}
	hidden, _ := plist.Marshal(map[string]any{"OutputUUID": "first"}, plist.BinaryFormat)
	for _, expr := range []string{`native.plist("` + base64.StdEncoding.EncodeToString(hidden) + `")`, `native.ref(missing)`, `native.ref("text")`, `none`, `{"key": 1,"key": 2}`, `native.plist("AAAA")`} {
		src := strings.Replace(code, "native.ref(message)", expr, 1)
		if _, _, issues := compileOne(oneImportTree("sample.cherri", src), BuildProfileRelease); len(issues) == 0 {
			t.Fatalf("accepted %s", expr)
		}
	}
}

func TestOneImportReadableControl(t *testing.T) {
	for _, code := range []string{
		`const n=number("2")
if n == 2 {show("yes")} else {show("no")}`,
		`repeat i for 2 { show("again") }`,
		`const names=["A","B"]
for entry in names {show("found")}`,
		`menu "choose" {item "a": show("ok"); item "b": show("no")}`,
		`show(uppercase("hello"))`,
	} {
		t.Run(strings.Fields(code)[0], func(t *testing.T) {
			b, _, issues := compileOne(oneImportTree("test.cherri", code), BuildProfileRelease)
			if len(issues) > 0 {
				t.Fatal(issues)
			}
			root, err := decodeShortcutRawMap(b)
			if err != nil {
				t.Fatal(err)
			}
			r := oneImportFixture(t, root, "semantic")
			if strings.Contains(r.FinalSource, "native.action(") || strings.Contains(code, "uppercase") && !strings.Contains(r.FinalSource, "show(uppercase(") {
				t.Fatal(r.FinalSource)
			}
		})
	}
}

func TestOneImportRejectsMissingProducerBeforeWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.cherri")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	_, fixture := semBuildDocFromActions(t, []any{map[string]any{"WFWorkflowActionIdentifier": "org.example.bad", "WFWorkflowActionParameters": map[string]any{"Value": map[string]any{"Type": "ActionOutput", "OutputUUID": "missing"}}}}, plist.XMLFormat)
	input := filepath.Join(filepath.Dir(path), "input.shortcut")
	if err := os.WriteFile(input, fixture, 0600); err != nil {
		t.Fatal(err)
	}
	_, err := ExecuteImportPipeline(ImportOptions{InputPath: input, OutputPath: path, Mode: "one", Fidelity: "semantic"})
	if err == nil || !strings.Contains(err.Error(), "org.example.bad") || !strings.Contains(err.Error(), "lossless") {
		t.Fatal(err)
	}
	if content, _ := os.ReadFile(path); string(content) != "keep" {
		t.Fatal("wrote unverified file")
	}
}

func TestOneImportDistinctLabelsOnSameProducer(t *testing.T) {
	link := func(label bool) map[string]any {
		value := map[string]any{"Type": "ActionOutput", "OutputUUID": "first"}
		if label {
			value["OutputName"] = ""
		}
		return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": value}
	}
	source := map[string]any{"WFWorkflowActions": []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{"UUID": "first", "WFTextActionText": "hello"}},
		map[string]any{"WFWorkflowActionIdentifier": "org.example.twoInputs", "WFWorkflowActionParameters": map[string]any{"first": link(false), "second": link(true)}},
	}}
	result := oneImportFixture(t, source, "semantic")
	if strings.Count(result.FinalSource, "native.ref(") != 2 {
		t.Fatal(result.FinalSource)
	}
}

func TestOneImportIntegralRealNumber(t *testing.T) {
	root := map[string]any{"WFWorkflowActions": []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.number", "WFWorkflowActionParameters": map[string]any{"WFNumberActionNumber": float64(4)}},
	}}
	r := oneImportFixture(t, root, "semantic")
	if !strings.Contains(r.FinalSource, `number("4")`) {
		t.Fatal(r.FinalSource)
	}
	changed := strings.Replace(r.FinalSource, `number("4")`, `number("7")`, 1)
	b, _, issues := compileOne(oneImportTree(r.OutputPath, changed), BuildProfileRelease)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	d, err := DecodeNativeShortcutDocument(b)
	if err != nil || len(d.Actions) != 1 || d.Actions[0].Parameters["WFNumberActionNumber"] != float64(7) {
		t.Fatal("changed integral real lost", err)
	}
}
