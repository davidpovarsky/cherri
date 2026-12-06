package service

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestNEXTTypeAliasIncompleteTypeEOF(t *testing.T) {
	cases := []struct{ name, marked, choose, token, finish string }{
		{"local_binding", "type Local=Text\nlet value:§", "Local", "", "=\"x\""},
		{"imported_binding", "let value:kit.§", "Label", "", "=\"x\""},
		{"local_rhs", "type First=Text\ntype Last=§", "First", "", "\n"},
		{"function_parameter", "function f(value:kit.§", "Label", "", ")->Text{return value}"},
		{"function_return", "function f()->kit.§", "Label", "", "{return \"x\"}"},
		{"generic_argument", "function f(value:List<kit.§", "Label", "", ">)->Text{return \"x\"}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, _, code, line, column := nextAliasFixture(t, tc.marked)
			items := s.Complete(uri, line, column)
			nextAliasRecord(t, items, "completion")
			var chosen *CompletionItem
			for _, item := range nextAliasItems(items) {
				if item.Label == tc.choose {
					copy := item
					chosen = &copy
				}
			}
			if chosen == nil || chosen.TextEdit == nil {
				t.Fatalf("original incomplete type annotation must offer %s: %+v", tc.choose, items)
			}
			a, b := chosen.TextEdit.Span.Start.ByteOffset, chosen.TextEdit.Span.End.ByteOffset
			if a < 0 || b > len(code) || a > b || code[a:b] != tc.token ||
				chosen.TextEdit.NewText != tc.choose {
				t.Fatalf("exact incomplete type insertion: %+v", chosen)
			}
			if err := p15EditorSpanError(code, uri, chosen.TextEdit.Span); err != nil {
				t.Fatal(err)
			}
			s.ChangeDocument(uri, 2, code[:a]+chosen.TextEdit.NewText+code[b:]+tc.finish)
			p15E03Healthy(t, s, uri)
		})
	}
}

func TestNEXTTypeAliasSameNameModuleIdentity(t *testing.T) {
	for _, tc := range []struct{ name, marked, resolved, file, definition string }{
		{"left", "let leftValue:left.Sa§me=\"text\"\nlet rightValue:right.Same=3\n", "Text", "left types.cherri", "/* 🍒 */ type Same=Text\n"},
		{"right", "let leftValue:left.Same=\"text\"\nlet rightValue:right.Sa§me=3\n", "Number", "right types.cherri", "/* שלום */ type Same=Number\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			left := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "left types.cherri")}).String()
			right := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "right types.cherri")}).String()
			p15ModuleWrite(t, left, "/* 🍒 */ type Same=Text\n")
			p15ModuleWrite(t, right, "/* שלום */ type Same=Number\n")
			uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
			code, line, column := nextAliasCursor(t, "import \"./left types.cherri\" as left\nimport \"./right types.cherri\" as right\ntype Same=Bool\n"+tc.marked)
			s := NewService(nil)
			s.OpenDocument(uri, 1, code)
			p15E03Healthy(t, s, uri)
			h, d := s.Hover(uri, line, column), s.DefinitionLocation(uri, line, column)
			items := nextAliasItems(s.Complete(uri, line, column))
			nextAliasRecord(t, map[string]any{"source": code, "left": "/* 🍒 */ type Same=Text\n", "right": "/* שלום */ type Same=Number\n", "hover": h, "definition": d, "completion": items}, "identity")
			if h == nil || !strings.Contains(h.Contents, "type "+tc.name+".Same = "+tc.resolved) {
				t.Fatalf("module alias identity lost: %+v", h)
			}
			target := (&url.URL{Scheme: "file", Path: filepath.Join(dir, tc.file)}).String()
			start := strings.Index(tc.definition, "Same")
			if d == nil || d.URI != target || d.Span.Start.ByteOffset != start || d.Span.End.ByteOffset != start+4 {
				t.Fatalf("declaration identity lost: %+v", d)
			}
			if err := p15EditorSpanError(tc.definition, target, d.Span); err != nil {
				t.Fatal(err)
			}
			if len(items) != 1 || items[0].Label != "Same" || !strings.Contains(items[0].Detail, tc.resolved) {
				t.Fatalf("completion crossed namespaces: %+v", items)
			}
		})
	}
}

func TestNEXTTypeAliasIncompleteValueEOF(t *testing.T) {
	for _, tc := range []struct{ name, marked string }{
		{"initializer", "type Local=Text\nlet value=§"},
		{"named_argument", "kit.echo(value:§"},
		{"argument_namespace", "kit.echo(value:kit.§"},
		{"return_value", "type Local=Text\nfunction f()->Local{return §"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, _, _, line, column := nextAliasFixture(t, tc.marked)
			items := s.Complete(uri, line, column)
			nextAliasRecord(t, items, "completion")
			if len(nextAliasItems(items)) != 0 {
				t.Fatalf("type aliases leaked into an incomplete value at EOF: %+v", items)
			}
		})
	}
}
