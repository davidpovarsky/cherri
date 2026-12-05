package service

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func p15ModuleWrite(t *testing.T, uri, text string) {
	t.Helper()
	parsed, err := url.Parse(uri)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.FromSlash(parsed.Path), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestP15ModuleServicesDefinitionURIAndUnicode(t *testing.T) {
	svc, uri, target, _, _, _ := p15ModuleFixture(t, "kit", "kit.ec|ho(\"x\")")
	const module = "/* 🙂 שלום */ function ברך(_value: Text) -> Text { return _value }\n"
	p15ModuleWrite(t, target, module)
	code, line, col := p15EditorCursor(t, "import \"./module café.cherri\" as kit\nshow(f\"🙂 שלום {kit.בר|ך(\"x\")}\")\n")
	svc.ChangeDocument(uri, 2, code)
	p15E03Healthy(t, svc, uri)
	got := svc.DefinitionLocation(uri, line, col)
	start := strings.Index(module, "ברך")
	if got == nil || got.URI != target || got.Span.Start.ByteOffset != start || got.Span.End.ByteOffset != start+len("ברך") {
		t.Fatalf("definition must identify the original imported file/name: %+v expectedURI=%s offset=%d", got, target, start)
	}
	if err := p15EditorSpanError(module, target, got.Span); err != nil {
		t.Fatal(err)
	}
	if got.Span.Start.UTF16Column == got.Span.Start.Column {
		t.Fatal("emoji control did not distinguish UTF16 from rune coordinates")
	}
	if old := svc.Definition(uri, line, col); old != nil {
		t.Fatalf("old span-only API must not return foreign coordinates: %+v", old)
	}
	if updated, edits, err := svc.Rename(uri, line, col, "renamed"); err == nil || updated != "" || len(edits) != 0 {
		t.Fatalf("single-document rename must not fabricate a cross-file rename: %v %+v", err, edits)
	}
	hover := svc.Hover(uri, line, col)
	if hover == nil || !strings.Contains(hover.Contents, "function kit.ברך(_value: Text) -> Text") {
		t.Fatalf("interpolation function hover missing: %+v", hover)
	}
	if err := p15EditorSpanError(code, uri, hover.Span); err != nil {
		t.Fatal(err)
	}
}

func TestP15ModuleServicesOverlayLifecycle(t *testing.T) {
	svc, uri, target, _, line, col := p15ModuleFixture(t, "kit", "kit.ec|ho(\"x\")")
	initial := svc.documents[uri]
	expect := func(fragment string) {
		t.Helper()
		hover := svc.Hover(uri, line, col)
		if hover == nil || !strings.Contains(hover.Contents, fragment) {
			t.Fatalf("stale defining document: %+v want %s", hover, fragment)
		}
		if svc.documents[uri] != initial || svc.DocumentVersion(uri) != 1 {
			t.Fatal("request replaced caller document/version")
		}
	}
	expect("value: Text, count: Number")
	svc.OpenDocument(target, 10, "\nfunction echo(value: Number) -> Number { return value }\n")
	expect("value: Number")
	d := svc.DefinitionLocation(uri, line, col)
	if d == nil || d.Span.Start.Line != 2 || d.URI != target {
		t.Fatalf("overlay source span not retained: %+v", d)
	}
	svc.ChangeDocument(target, 9, "function echo(value: Boolean) -> Boolean { return value }\n")
	expect("value: Number")
	svc.CloseDocument(target)
	expect("value: Text, count: Number")
	svc.OpenDocument(target, 1, "function echo(value: Boolean) -> Boolean { return value }\n")
	expect("value: Boolean")
	svc.CloseDocument(target)
	p15ModuleWrite(t, target, "function echo(value: Number) -> Number { return value }\n")
	expect("value: Number")
	svc.CloseDocument(uri)
	if svc.Hover(uri, line, col) != nil || svc.DefinitionLocation(uri, line, col) != nil || len(svc.Complete(uri, line, col)) != 0 {
		t.Fatal("closed caller retained an editor response")
	}
}

func TestP15ModuleServicesAccessRevalidated(t *testing.T) {
	svc, uri, target, _, line, col := p15ModuleFixture(t, "kit", "kit.ec|ho(\"x\")")
	if svc.DefinitionLocation(uri, line, col) == nil {
		t.Fatal("initial authorized definition missing")
	}
	parsed, _ := url.Parse(target)
	outside := filepath.Join(t.TempDir(), "outside.cherri")
	if err := os.WriteFile(outside, []byte("function echo(value: Text) -> Text { return value }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(parsed.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, parsed.Path); err != nil {
		t.Fatal(err)
	}
	if got := svc.DefinitionLocation(uri, line, col); got != nil {
		t.Fatalf("replaced dependency escaped authorized root: %+v", got)
	}
	if got := svc.Hover(uri, line, col); got != nil {
		t.Fatalf("stale unauthorized hover survived replacement: %+v", got)
	}
	diagnostics, _ := svc.Analyze(uri)
	denied := false
	for _, diagnostic := range diagnostics {
		denied = denied || diagnostic.Code == "E_WORKSPACE_ACCESS"
	}
	if !denied {
		t.Fatal("original resolver did not report actual access denial", diagnostics)
	}
}

func TestP15ModuleServicesNamespaceControls(t *testing.T) {
	for _, tc := range []struct{ name, marked string }{
		{"parameter_shadow", "function test(kit: Text) -> Text { return kit.ec|ho(\"x\") }\n"},
		{"inner_binding_shadow", "if true { let kit = 1; kit.ec|ho(\"x\") }\n"},
		{"unknown_alias", "other.ec|ho(\"x\")\n"},
		{"unknown_export", "kit.miss|ing(\"x\")\n"},
		{"transitive_alias", "kit.inner.ec|ho(\"x\")\n"},
		{"quoted_literal", "show(\"kit.ec|ho\")\n"},
		{"line_comment", "// kit.ec|ho\nkit.echo(\"x\")\n"},
		{"fstring_literal", "show(f\"kit.ec|ho {1}\")\n"},
		{"type_annotation", "let value: kit.ec|ho = 1\n"},
		{"record_key", "let value = {\"kit.ec|ho\": 1}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, uri, _, _, line, col := p15ModuleFixture(t, "kit", tc.marked)
			if h := svc.Hover(uri, line, col); h != nil {
				t.Errorf("non-module-call acquired imported hover: %+v", h)
			}
			if d := svc.DefinitionLocation(uri, line, col); d != nil {
				t.Errorf("non-module-call acquired imported definition: %+v", d)
			}
			for _, item := range svc.Complete(uri, line, col) {
				if tc.name != "unknown_export" && strings.HasPrefix(item.Detail, "function kit.") {
					t.Errorf("non-expression acquired module completion: %+v", item)
				}
			}
		})
	}
	t.Run("shadow_does_not_escape_block", func(t *testing.T) {
		svc, uri, _, _, line, col := p15ModuleFixture(t, "kit", "if true { let kit = 1; show(kit) }\nkit.ec|ho(\"x\")\n")
		if svc.Hover(uri, line, col) == nil || svc.DefinitionLocation(uri, line, col) == nil {
			t.Fatal("closed lexical shadow hid import outside its block")
		}
	})
}

func TestP15ModuleServicesSignatureCannotBorrow(t *testing.T) {
	for _, marked := range []string{
		"function echo(value: Number) -> Number { return value }\nother.echo(1|)",
		"function echo(value: Number) -> Number { return value }\nif true { let kit = 1; kit.echo(1|) }",
		"kit.round(1|)",
		"kit.inner.echo(1|)",
	} {
		t.Run(marked, func(t *testing.T) {
			svc, uri, _, _, line, col := p15ModuleFixture(t, "kit", marked)
			if got := svc.SignatureHelp(uri, line, col); got != nil {
				t.Fatalf("unresolved qualified call borrowed another signature: %+v", got)
			}
		})
	}
}

func TestP15ModuleServicesMigrationsHaveNoFileDestination(t *testing.T) {
	svc, uri, target, _, line, col := p15ModuleFixture(t, "kit", "kit.ec|ho(\"x\")")
	const legacy = "function echo(text _value) {\n output(@_value)\n}\n"
	p15ModuleWrite(t, target, legacy)
	doc := svc.editorDocument(uri)
	var migrated bool
	if doc.ModuleGraph != nil {
		for _, module := range doc.ModuleGraph.Root.Imports {
			migrated = migrated || module.Migrated && module.File != nil && module.File.Content != legacy
		}
	}
	if !migrated {
		t.Fatal("actual Legacy module was not migrated by original resolver", doc.ModuleDiagnostics)
	}
	if svc.Hover(uri, line, col) == nil {
		t.Fatal("actual migrated callable semantic signature unavailable")
	}
	if got := svc.DefinitionLocation(uri, line, col); got != nil {
		t.Fatalf("transformed coordinates presented as original file: %+v", got)
	}
	code, l, c := p15EditorCursor(t, "import \"stdfunc\" as std\nstd.run|JS(\"1\")")
	svc.ChangeDocument(uri, 2, code)
	if got := svc.DefinitionLocation(uri, l, c); got != nil {
		t.Fatalf("builtin source fabricated a local file destination: %+v", got)
	}
}

func TestP15ModuleServicesLocalDefinitionCompatibility(t *testing.T) {
	svc, uri, _, code, line, col := p15ModuleFixture(t, "kit", "let local = 7\nshow(loc|al)\n")
	old := svc.Definition(uri, line, col)
	got := svc.DefinitionLocation(uri, line, col)
	if old == nil || got == nil || got.URI != uri || got.Span != *old {
		t.Fatalf("local API compatibility changed: old=%+v new=%+v", old, got)
	}
	if err := p15EditorSpanError(code, uri, got.Span); err != nil {
		t.Fatal(err)
	}
}
