package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

const oneURIForTest = "file:///tmp/one-test.cherri"

func oneService(t *testing.T, code string) *Service {
	t.Helper()
	svc := NewService(nil)
	svc.ConfigureOne(true, nil)
	svc.OpenDocument(oneURIForTest, 1, code)
	return svc
}

func TestOneEditIdentity(t *testing.T) {
	code := "const שם = \"Ada\"\r\nshow(\"🧭 שלום {שם} שם\") // שם\r\n"
	svc := oneService(t, code)
	if issues, _ := svc.Analyze(oneURIForTest); len(issues) > 0 {
		t.Fatal(issues)
	}
	offset := strings.Index(code, "{שם}") + 1
	f := source.NewFile(oneURIForTest, oneURIForTest, 1, code)
	pos := f.PositionFromByteOffset(offset)
	req := EditorRequest{URI: oneURIForTest, Version: 1, SHA256: editorSourceHash(code), Line: 1, Character: pos.LSPCharacterColumn()}
	for _, method := range []string{"definition", "hover", "rename"} {
		req.Method = method
		req.NewName = "אור"
		r, err := svc.EditorRequestUTF16(req)
		if err != nil {
			t.Fatal(err)
		}
		switch method {
		case "definition":
			if r.Definition == nil || r.Definition.Span.Start.ByteOffset != 6 {
				t.Fatal(r.Definition)
			}
		case "hover":
			if r.Hover == nil || r.Hover.Contents != "שם: Text" || r.Hover.Span.Start != pos {
				t.Fatal(r.Hover)
			}
		case "rename":
			if len(r.DocumentEdits) != 1 || r.DocumentEdits[0].Source != "const אור = \"Ada\"\r\nshow(\"🧭 שלום {אור} שם\") // שם\r\n" {
				t.Fatal(r.DocumentEdits)
			}
		}
	}
	if _, ok := svc.PositionFromLSP(oneURIForTest, 1, 7); ok {
		t.Fatal("accepted half a surrogate")
	}
	if _, _, err := svc.Rename(oneURIForTest, 1, 7, "if"); err == nil {
		t.Fatal("reserved name")
	}
	if syms, _ := svc.DocumentSymbols(oneURIForTest); len(syms) != 1 || syms[0].Name != "שם" {
		t.Fatal(syms)
	}
	edit, err := svc.FormatEdit(oneURIForTest)
	if err != nil || edit.Span.End.ByteOffset != len(code) || !strings.Contains(edit.NewText, "// שם") {
		t.Fatal(edit, err)
	}
}

func TestOneTyping(t *testing.T) {
	svc := NewService(nil)
	svc.ConfigureOne(true, func(*s.Program) []s.Diagnostic { t.Fatal("interactive request ran backend"); return nil })
	for i, tc := range []struct{ input, label, detail string }{
		{"spl", "splitText", "List<Text>"},
		{"const value = 1\nshow(val)", "value", "Number"},
		{"const שלום = \"hi\"\r\nshow(\"🧭 {של", "שלום", "Text"},
		{"splitText(\"a,b\", sep", "separator", "Text"},
		{"formatDate(currentDate(), dateFormat: .sh", ".short", "Text"},
		{"const user = {\"name\": \"Ada\", \"age\": 7}\nshow(user[\"n", "name", "Text"},
		{"const tags = splitText(\"a\")\nshow(ta", "tags", "List<Text>"},
		{"repeat i for 3 {\n show(i)\n}\nconst info = 2\nshow(inf", "info", "Number"},
		{"function greet(name: Text, times: Number) -> Text {return name}\nshow(greet(\"x\", t", "times", "Number"},
	} {
		svc.OpenDocument(oneURIForTest, i+1, tc.input)
		f := source.NewFile(oneURIForTest, oneURIForTest, i+1, tc.input)
		off := len(tc.input)
		if strings.HasSuffix(tc.input, "val)") {
			off--
		}
		pos := f.PositionFromByteOffset(off)
		r, err := svc.EditorRequestUTF16(EditorRequest{Method: "completion", URI: oneURIForTest, Version: i + 1, SHA256: editorSourceHash(tc.input), Line: pos.LSPLine(), Character: pos.LSPCharacterColumn()})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, c := range r.Completion {
			if c.Label == tc.label && strings.Contains(c.Detail, tc.detail) && c.TextEdit != nil {
				found = true
			}
		}
		if !found {
			t.Errorf("%s missing %s (%d candidates)", tc.input, tc.label, len(r.Completion))
		}
		if tc.label == ".short" {
			h := svc.SignatureHelp(oneURIForTest, pos.Line, pos.Column)
			if h == nil || h.ActiveParameter != 1 || !strings.Contains(h.Label, "Date") {
				t.Fatal(h)
			}
		}
	}
}

func TestOneQuickFixes(t *testing.T) {
	for _, tc := range []struct{ before, after string }{
		{`splitText("x", ",")`, `splitText("x", separator: ",")`},
		{`splitText("x", seperator: ",")`, `splitText("x", separator: ",")`},
		{`@x = 1`, `var x = 1`},
		{`let x = 1`, `const x = 1`},
		{`show(f"hi")`, `show("hi")`},
		{`shwo("hi")`, `show("hi")`},
		{"const שם = 1\nshow(שן)", "const שם = 1\nshow(שם)"},
	} {
		svc := oneService(t, tc.before)
		issues, _ := svc.Analyze(oneURIForTest)
		fixes := svc.QuickFixes(oneURIForTest)
		found := false
		for _, fix := range fixes {
			edit := fix.Edit
			got := tc.before[:edit.Span.Start.ByteOffset] + edit.NewText + tc.before[edit.Span.End.ByteOffset:]
			if got == tc.after {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: %v => %v", tc.before, issues, fixes)
		}
	}
}

func TestOneModulesAndScope(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("cherri.editions.json", `{"*":"one"}`)
	write("lib.cherri", `export function echoValue(x: Text) -> Text {return x}`)
	uri := "file://" + filepath.Join(dir, "main.cherri")
	code := "import 'lib.cherri' as ספר\nshow(ספר.echoValue('x'))"
	svc := NewService(nil)
	svc.OpenDocument(uri, 1, code)
	if issues, _ := svc.Analyze(uri); len(issues) > 0 {
		t.Fatal(issues)
	}
	if d := svc.DefinitionLocation(uri, 2, 12); d == nil || !strings.HasSuffix(d.URI, "/lib.cherri") {
		t.Fatal(d)
	}
	if updated, edits, err := svc.Rename(uri, 2, 6, "book"); err != nil || len(edits) != 2 || !strings.Contains(updated, "book.echo") {
		t.Fatal(updated, err)
	}
	write("lib.cherri", `export function hidden(x: Text) -> Text {return x}`)
	if d := svc.DefinitionLocation(uri, 2, 12); d != nil {
		t.Fatal("stale definition", d)
	}
	code = "if true {\n const a = 1\n show(a)\n} else {\n const a = 2\n show(a)\n}"
	svc.OpenDocument(uri, 2, code)
	if updated, edits, err := svc.Rename(uri, 3, 7, "שני"); err != nil || len(edits) != 2 || strings.Count(updated, "show(a)") != 1 {
		t.Fatal(updated, err)
	}
}

func TestOneRecovery(t *testing.T) {
	svc := oneService(t, "output()")
	issues, _ := svc.Analyze(oneURIForTest)
	if len(issues) == 0 {
		t.Fatal("output needs an argument")
	}
	svc.Complete(oneURIForTest, 1, 8)
	code := "function welcome(שם: Text) -> Text {\n    const local = 1\n    show(ש"
	svc.ChangeDocument(oneURIForTest, 2, code)
	for _, item := range svc.Complete(oneURIForTest, 3, 11) {
		if item.Label == "שם" && item.Detail == "Text" {
			return
		}
	}
	t.Fatal("lost function parameter while typing")
}

func TestOneTypedMembersAndReferences(t *testing.T) {
	for code, want := range map[string]string{
		"shortcut \"Low\" {\n trigger battery(level: 20, comparison: .fa": ".falls_below",
		"enum Shade {red = 'R'}\nconst c: Shade = .r":                     "red",
		"const temp = 1\nshow(pre":                                        "present",
	} {
		svc := oneService(t, code)
		line := strings.Split(code, "\n")
		found := false
		for _, item := range svc.Complete(oneURIForTest, len(line), len([]rune(line[len(line)-1]))+1) {
			if item.Label == want {
				found = true
			}
		}
		if !found {
			t.Errorf("missing %s in %s", want, code)
		}
	}
	svc := oneService(t, "const שם = 7\nshow(\"🧭 {שם} שם\")")
	refs, err := svc.FindSymbolReferencesUTF16(oneURIForTest, 1, 0, 6, true)
	if err != nil || len(refs.Locations) != 2 {
		t.Fatal(refs, err)
	}
}

func TestOneTypingPrefixes(t *testing.T) {
	const code = "function say(שם: Text) -> Text {\r\n    return \"🧭 {שם}\"\r\n}\r\nconst person = {\"name\": \"Ada\"}\r\nshow(say(person['name']))"
	svc := NewService(nil)
	svc.ConfigureOne(true, func(*s.Program) []s.Diagnostic { t.Fatal("backend during editing"); return nil })
	for i := range code {
		partial := code[:i]
		svc.OpenDocument(oneURIForTest, i+1, partial)
		pos := source.NewFile(oneURIForTest, oneURIForTest, i+1, partial).PositionFromByteOffset(i)
		for _, c := range svc.Complete(oneURIForTest, pos.Line, pos.Column) {
			if c.TextEdit == nil || c.TextEdit.Span.End.ByteOffset > i || c.TextEdit.Span.Start.ByteOffset < 0 {
				t.Fatalf("invalid edit at %q: %v", partial, c)
			}
		}
		svc.SignatureHelp(oneURIForTest, pos.Line, pos.Column)
		svc.DocumentSymbols(oneURIForTest)
	}
}

func TestOneRenameParameterLabels(t *testing.T) {
	const code = "function hello(name: Text, prefix: Text) -> Text {return \"{prefix} {name}\"}\nshow(hello('Ada', prefix: 'Hi'))"
	svc := oneService(t, code)
	updated, edits, err := svc.Rename(oneURIForTest, 2, 19, "פתיחה")
	if err != nil || len(edits) != 3 || updated != strings.ReplaceAll(code, "prefix", "פתיחה") {
		t.Fatal(updated, edits, err)
	}
	if _, _, err = svc.Rename(oneURIForTest, 2, 19, "name"); err == nil {
		t.Fatal("captured parameter")
	}
}
