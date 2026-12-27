package service

import (
	"strings"
	"testing"
)

func TestOneJoinedCatalog(t *testing.T) {
	for _, tc := range []struct{ name, first, label string }{
		{"saveFile", "content", "to"}, {"matchText", "text", "pattern"}, {"sendMessage", "message", "to"}, {"appendToNote", "text", "to"}, {"selectFiles", "selectMultiple", ""}, {"getWhatsOnScreen", "", ""},
	} {
		docs, err := OneActionDocs(tc.name)
		if err != nil || tc.first != "" && !strings.Contains(docs, "primary "+tc.first+" (") || tc.label != "" && !strings.Contains(docs, tc.label+": ") {
			t.Errorf("%s %s %v", tc.name, docs, err)
		}
	}
	for _, tc := range []struct{ bad, want string }{
		{"output()", `output("output")`},
		{`Quick Look("x")`, `quickLook("x")`},
		{`Get Contents of URL("https://example.invalid")`, `getContentsOfURL("https://example.invalid")`},
		{"Get What's On Screen()", "getWhatsOnScreen()"},
		{`matchText("x", patern:"e")`, `matchText("x", pattern: "e")`},
	} {
		svc := oneService(t, tc.bad)
		issues, _ := svc.Analyze(oneURIForTest)
		found := false
		for _, fix := range svc.QuickFixes(oneURIForTest) {
			edit := fix.Edit
			if tc.bad[:edit.Span.Start.ByteOffset]+edit.NewText+tc.bad[edit.Span.End.ByteOffset:] == tc.want {
				found = true
			}
		}
		if len(issues) == 0 || !found {
			t.Errorf("%s %v %v", tc.bad, issues, svc.QuickFixes(oneURIForTest))
		}
	}
}

func TestOneCanonicalEditorSlots(t *testing.T) {
	for _, tc := range []struct{ code, label, want string }{
		{"matchText(\"abc\", ", "pattern", "matchText("},
		{"sendMessage(\"msg\", ", "to", "sendMessage("},
		{"appendToNote(\"msg\", ", "to", "appendNote("},
		{"adjustDate(currentDate(), ", "add", "adjustDate("},
	} {
		svc := oneService(t, tc.code)
		doc := svc.editorDocument(oneURIForTest).one.facts()
		site := doc.signature(len(tc.code))
		if site == nil || !strings.HasPrefix(site.Label, tc.want) {
			t.Errorf("%s %v", tc.code, site)
		}
		found := false
		for _, c := range doc.complete(len(tc.code)) {
			if c.Label == tc.label {
				found = true
			}
		}
		if !found {
			t.Errorf("no %s for %s", tc.label, tc.code)
		}
	}
	code := `sendMessage("x", recipients: "y")`
	svc := oneService(t, code)
	doc := svc.editorDocument(oneURIForTest).one.facts()
	h := doc.hover(strings.Index(code, "recipients"))
	if h == nil || !strings.HasPrefix(h.Contents, "to: ") {
		t.Fatal(h)
	}
	if edit, err := svc.FormatEdit(oneURIForTest); err != nil || !strings.Contains(edit.NewText, `sendMessage("x", to: "y")`) {
		t.Fatal(edit, err)
	}
}

func TestOneTitleAdviceCoordinates(t *testing.T) {
	code := "const שם = \"🧭\"\r\nshow(Get What's On Screen())"
	svc := oneService(t, code)
	issues, _ := svc.Analyze(oneURIForTest)
	if len(issues) == 0 || issues[0].Code != "E_ONE_TITLE" || issues[0].Span.Start.Line != 2 || issues[0].Span.Start.Column != 6 {
		t.Fatalf("%v", issues)
	}
	pos := issues[0].Span
	if code[pos.Start.ByteOffset:pos.End.ByteOffset] != "Get What's On Screen" {
		t.Fatal(pos)
	}
}

func TestOneDateSlots(t *testing.T) {
	const code = "adjustDate(currentDate(), add: 1, unit: ."
	x := oneService(t, code).editorDocument(oneURIForTest).one.facts()
	h := x.hover(strings.Index(code, "add"))
	if h == nil || !strings.Contains(h.Contents, "add: Number") {
		t.Fatal(h)
	}
	for _, c := range x.complete(len(code)) {
		if c.Label == ".days" {
			return
		}
	}
	t.Fatalf("no .days in %v", x.complete(len(code)))
}
