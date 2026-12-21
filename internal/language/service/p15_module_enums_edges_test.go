package service

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNEXTModuleEnumEditorDefiningNativeDomain(t *testing.T) {
	s, uri, target, _, _, _ := nextEditorEnumFixture(t, "kit.echo(.R|ed)")
	p15ModuleWrite(t, target, "function choose(value:backgroundSound=.Ocean)->Text{return value}\n")
	code, line, col := p15EditorCursor(t, "import \"./module café.cherri\" as kit\nenum backgroundSound { Bogus=\"not-native\" }\nkit.choose(.|)")
	s.ChangeDocument(uri, 2, code)
	items := nextEditorEnumItems(s.Complete(uri, line, col))
	ocean, rain := false, false
	for _, item := range items {
		if item.Label == "Bogus" {
			t.Fatal("caller catalog replaced defining native domain")
		}
		ocean = ocean || item.Label == "Ocean"
		rain = rain || item.Label == "Rain"
		if item.TextEdit == nil {
			t.Fatal("native enum exact edit missing")
		}
		a, b := item.TextEdit.Span.Start.ByteOffset, item.TextEdit.Span.End.ByteOffset
		s.ChangeDocument(uri, 3, code[:a]+item.TextEdit.NewText+code[b:])
		p15E03Healthy(t, s, uri)
	}
	if !ocean || !rain {
		t.Fatalf("original native domain missing: %+v", items)
	}
	code, line, col = p15EditorCursor(t, "import \"./module café.cherri\" as kit\nenum backgroundSound { Bogus=\"not-native\" }\nkit.choose(.Oc|ean)")
	s.ChangeDocument(uri, 4, code)
	p15E03Healthy(t, s, uri)
	h := s.Hover(uri, line, col)
	if h == nil || !strings.Contains(h.Contents, "Ocean") {
		t.Fatal("native parameter enum hover missing", h)
	}
	if d := s.DefinitionLocation(uri, line, col); d != nil {
		t.Fatal("native registry enum invented a file definition", d)
	}
}

func TestNEXTModuleEnumEditorTransitiveContext(t *testing.T) {
	s, uri, target, _, _, _ := nextEditorEnumFixture(t, "kit.echo(.R|ed)")
	u, _ := url.Parse(target)
	innerPath := filepath.Join(filepath.Dir(u.Path), "inner.cherri")
	const inner = "/* 🙂 */ enum Inner { Only=\"inner-wire\" }\n"
	if err := os.WriteFile(innerPath, []byte(inner), 0600); err != nil {
		t.Fatal(err)
	}
	p15ModuleWrite(t, target, "import \"./inner.cherri\" as inner\nfunction echo(value:inner.Inner=.Only)->Text{return value}\n")
	code, line, col := p15EditorCursor(t, "import \"./module café.cherri\" as kit\nkit.echo(.|)")
	s.ChangeDocument(uri, 2, code)
	items := nextEditorEnumItems(s.Complete(uri, line, col))
	if err := p15E01KindSetError(items, CompletionKindEnum, []string{"Only"}); err != nil {
		t.Fatal(err)
	}
	code, line, col = p15EditorCursor(t, "import \"./module café.cherri\" as kit\nkit.echo(.On|ly)")
	s.ChangeDocument(uri, 3, code)
	p15E03Healthy(t, s, uri)
	d := s.DefinitionLocation(uri, line, col)
	expected := (&url.URL{Scheme: "file", Path: innerPath}).String()
	start := strings.Index(inner, "Only")
	if d == nil || d.URI != expected || d.Span.Start.ByteOffset != start || d.Span.End.ByteOffset != start+4 {
		t.Fatalf("actual transitive defining source not used: %+v", d)
	}
	if err := p15EditorSpanError(inner, expected, d.Span); err != nil {
		t.Fatal(err)
	}
	h := s.Hover(uri, line, col)
	if h == nil || !strings.Contains(h.Contents, "inner-wire") || strings.Contains(h.Contents, innerPath) {
		t.Fatal("transitive hover lost domain or exposed path", h)
	}
	code, line, col = p15EditorCursor(t, "import \"./module café.cherri\" as kit\nshow(kit.inner.Inner.|)")
	s.ChangeDocument(uri, 4, code)
	if items := nextEditorEnumItems(s.Complete(uri, line, col)); len(items) != 0 {
		t.Fatal("dependency alias was re-exported", items)
	}
}
