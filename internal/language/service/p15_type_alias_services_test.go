package service

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"
)

const nextAliasModule = "/* 🍒 שלום */ type Label=Text\n" +
	"type Maybe=Text?\ntype Names=List<Text>\ntype Entries=Map<Text,Number>\n" +
	"type Record={name:Text,count:Number}\ntype Choice=Text|Number\n" +
	"type Forward=Later\ntype Later=Bool\ntype שלום=Text\n" +
	"enum Mode { Ok=\"ok\" }\nfunction echo(value:Label)->Label{return value}\n"

func nextAliasCursor(t *testing.T, marked string) (string, int, int) {
	t.Helper()
	if strings.Count(marked, "§") != 1 {
		t.Fatal("one independent cursor required")
	}
	offset := strings.Index(marked, "§")
	prefix := marked[:offset]
	return prefix + marked[offset+len("§"):], strings.Count(prefix, "\n") + 1,
		utf8.RuneCountInString(prefix[strings.LastIndex(prefix, "\n")+1:]) + 1
}

func nextAliasFixture(t *testing.T, marked string) (*Service, string, string, string, int, int) {
	t.Helper()
	dir := t.TempDir()
	target := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "types café.cherri")}).String()
	p15ModuleWrite(t, target, nextAliasModule)
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	code, line, column := nextAliasCursor(t, "import \"./types café.cherri\" as kit\n"+marked)
	s := NewService(nil)
	s.OpenDocument(uri, 1, code)
	nextAliasRecord(t, map[string]any{"main": code, "module": nextAliasModule}, "inputs")
	return s, uri, target, code, line, column
}

func nextAliasRecord(t *testing.T, value any, name string) {
	t.Helper()
	root := os.Getenv("CHERRI_NEXT_TYPE_ALIAS_EVIDENCE")
	if root == "" {
		return
	}
	dir := filepath.Join(root, strings.ReplaceAll(t.Name(), "/", "__"))
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".json"), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func nextAliasItems(items []CompletionItem) []CompletionItem {
	var out []CompletionItem
	for _, item := range items {
		// Existing service kinds 0..5 retain their exact numeric contract.
		if int(item.Kind) == 6 {
			out = append(out, item)
		}
	}
	return out
}

func TestNEXTTypeAliasHoverAndDefinition(t *testing.T) {
	cases := []struct {
		name, marked, label, resolved, declaration string
		local                                      bool
	}{
		{"imported", "let value:kit.La§bel=\"x\"", "kit.Label", "Text", "Label", false},
		{"optional", "let value:kit.Ma§ybe=none", "kit.Maybe", "Text?", "Maybe", false},
		{"list", "function f(v:kit.Na§mes)->kit.Names{return v}", "kit.Names", "List<Text>", "Names", false},
		{"map", "function f(v:kit.Ent§ries)->kit.Entries{return v}", "kit.Entries", "Map<Text, Number>", "Entries", false},
		{"record", "function f(v:kit.Re§cord)->kit.Record{return v}", "kit.Record", "name: Text", "Record", false},
		{"union", "function f(v:kit.Ch§oice)->kit.Choice{return v}", "kit.Choice", "Number", "Choice", false},
		{"forward", "let value:kit.For§ward=true", "kit.Forward", "Bool", "Forward", false},
		{"unicode", "let value:kit.ש§לום=\"x\"", "kit.שלום", "Text", "שלום", false},
		{"alias_rhs", "type Local=kit.La§bel\nlet value:Local=\"x\"", "kit.Label", "Text", "Label", false},
		{"nested_generic", "function f(v:List<kit.La§bel>)->List<Text>{return v}", "kit.Label", "Text", "Label", false},
		{"nested_record", "function f(v:{name:kit.La§bel})->Text{return v.name}", "kit.Label", "Text", "Label", false},
		{"return_type", "function f(v:Text)->kit.La§bel{return v}", "kit.Label", "Text", "Label", false},
		{"local", "type Local=Text\nlet value:Lo§cal=\"x\"", "Local", "Text", "Local", true},
		{"local_forward", "type First=Second\ntype Second=Text\nlet value:Fi§rst=\"x\"", "First", "Text", "First", true},
		{"local_declaration", "/* 🍒 שלום */ type Lo§cal=Text\nlet value:Local=\"x\"", "Local", "Text", "Local", true},
		{"type_namespace_not_value_shadow", "function f(kit:Map, value:kit.La§bel)->Text{return value}", "kit.Label", "Text", "Label", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, target, code, line, column := nextAliasFixture(t, tc.marked)
			p15E03Healthy(t, s, uri)
			h, d := s.Hover(uri, line, column), s.DefinitionLocation(uri, line, column)
			nextAliasRecord(t, map[string]any{"hover": h, "definition": d}, "responses")
			if h == nil || !strings.Contains(h.Contents, "type "+tc.label+" = ") || !strings.Contains(h.Contents, tc.resolved) {
				t.Errorf("resolved original alias hover missing: %#v", h)
			} else if err := p15EditorSpanError(code, uri, h.Span); err != nil {
				t.Error(err)
			}
			original := nextAliasModule
			if tc.local {
				original, target = code, uri
			}
			start := strings.Index(original, "type "+tc.declaration+"=")
			if start < 0 {
				t.Fatal("independent declaration oracle absent")
			}
			start += len("type ")
			if d == nil || d.URI != target || d.Span.Start.ByteOffset != start || d.Span.End.ByteOffset != start+len(tc.declaration) {
				t.Errorf("definition must preserve declaring source: got=%+v want=%s/%d:%d", d, target, start, start+len(tc.declaration))
			} else if err := p15EditorSpanError(original, target, d.Span); err != nil {
				t.Error(err)
			}
			if !tc.local {
				if old := s.Definition(uri, line, column); old != nil {
					t.Errorf("span-only API acquired foreign location: %+v", old)
				}
			}
			if updated, edits, err := s.Rename(uri, line, column, "Changed"); err == nil || updated != "" || len(edits) != 0 {
				t.Errorf("alias service must not take over rename: %q/%+v/%v", updated, edits, err)
			}
		})
	}
}

func TestNEXTTypeAliasCompletionAndInsertion(t *testing.T) {
	cases := []struct {
		name, marked, choose, token string
		imported                    bool
	}{
		{"qualified_empty", "let value:kit.§=\"x\"", "Label", "", true},
		{"qualified_mid_token", "let value:kit.La§bel=\"x\"", "Label", "Label", true},
		{"local_empty", "type Local=Text\nlet value:§=\"x\"", "Local", "", false},
		{"local_mid_token", "type Local=Text\nlet value:Lo§cal=\"x\"", "Local", "Local", false},
		{"local_forward", "let value:Fi§rst=\"x\"\ntype First=Text", "First", "First", false},
		{"function_parameter", "function f(value:kit.La§bel)->Text{return value}", "Label", "Label", true},
		{"function_return", "function f(value:Text)->kit.La§bel{return value}", "Label", "Label", true},
		{"generic_argument", "function f(value:List<kit.La§bel>)->List<Text>{return value}", "Label", "Label", true},
		{"record_field_type", "function f(value:{name:kit.La§bel})->Text{return value.name}", "Label", "Label", true},
		{"rhs", "type Selected=kit.La§bel\nlet value:Selected=\"x\"", "Label", "Label", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, _, code, line, column := nextAliasFixture(t, tc.marked)
			items := s.Complete(uri, line, column)
			aliases := nextAliasItems(items)
			nextAliasRecord(t, items, "completion")
			want := []string{tc.choose}
			if tc.imported {
				want = []string{"Label", "Maybe", "Names", "Entries", "Record", "Choice", "Forward", "Later", "שלום"}
			}
			var got []string
			var chosen *CompletionItem
			for i := range aliases {
				item := &aliases[i]
				got = append(got, item.Label)
				if !strings.HasPrefix(item.Detail, "type ") || !strings.Contains(item.Detail, " = ") {
					t.Errorf("type detail absent: %+v", item)
				}
				if item.Label == tc.choose {
					if chosen != nil {
						t.Fatal("duplicate chosen alias")
					}
					chosen = item
				}
			}
			sort.Strings(got)
			sort.Strings(want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("actual type candidates=%v want=%v", got, want)
			}
			if chosen == nil {
				t.Fatal("typed insertion missing")
			}
			if chosen.TextEdit == nil || chosen.InsertText != tc.choose || chosen.TextEdit.NewText != tc.choose {
				t.Fatalf("exact edit absent: %+v", chosen)
			}
			if err := p15EditorSpanError(code, uri, chosen.TextEdit.Span); err != nil {
				t.Fatal(err)
			}
			a, b := chosen.TextEdit.Span.Start.ByteOffset, chosen.TextEdit.Span.End.ByteOffset
			if code[a:b] != tc.token {
				t.Fatalf("complete original token must be replaced: %q != %q", code[a:b], tc.token)
			}
			s.ChangeDocument(uri, 2, code[:a]+chosen.TextEdit.NewText+code[b:])
			p15E03Healthy(t, s, uri)
			if tc.imported {
				if err := p15E01KindSetError(items, CompletionKindEnum, []string{"Mode"}); err != nil {
					t.Fatal("existing exported enum contribution lost:", err)
				}
				if err := p15E01KindSetError(items, CompletionKindFunction, nil); err != nil {
					t.Fatal("value callable offered as type:", err)
				}
			}
		})
	}
}

func TestNEXTTypeAliasNonTypeBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, marked string }{
		{"expression", "show(kit.La§bel)"}, {"value_namespace", "show(kit.§)"},
		{"named_argument", "show(input:kit.La§bel)"}, {"dictionary", "let value={\"name\":kit.La§bel}"},
		{"literal", "show(\"kit.La§bel\")"}, {"comment", "// kit.La§bel\nshow(\"x\")"},
		{"record_key", "let value={\"kit.La§bel\":\"x\"}"},
		{"local_value_shadow", "type Local=Text\nlet Local=\"value\"\nshow(Lo§cal)"},
		{"parameter_value_shadow", "type Local=Text\nfunction f(Local:Text)->Text{return Lo§cal}"},
		{"foreign_alias", "let value:other.La§bel=\"x\""},
		{"transitive_namespace", "let value:kit.inner.La§bel=\"x\""},
		{"incomplete_value", "let value:kit.Label = §"},
		{"incomplete_named_value", "kit.echo(value:§)"},
		{"incomplete_named_namespace", "kit.echo(value:kit.§)"},
		{"missing_type_value", "let value:=§"},
		{"missing_qualified_type_value", "let value:kit.=§"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, _, _, line, column := nextAliasFixture(t, tc.marked)
			h, d, items := s.Hover(uri, line, column), s.DefinitionLocation(uri, line, column), s.Complete(uri, line, column)
			nextAliasRecord(t, map[string]any{"hover": h, "definition": d, "completion": items}, "responses")
			if h != nil && strings.Contains(h.Contents, "type ") {
				t.Fatalf("type hover borrowed non-type source: %+v", h)
			}
			if d != nil && strings.Contains(d.URI, "types%20caf") {
				t.Fatalf("foreign alias navigation borrowed non-type source: %+v", d)
			}
			if len(nextAliasItems(items)) != 0 {
				t.Fatalf("types leaked to value context: %+v", items)
			}
		})
	}
}

func TestNEXTTypeAliasInvalidDeclarations(t *testing.T) {
	for _, tc := range []struct{ name, marked string }{
		{"cycle", "type Loop=Loop?\nlet value:Lo§op=none"},
		{"mutual_cycle", "type Loop=Next?\ntype Next=Loop\nlet value:Lo§op=none"},
		{"duplicate", "type Same=Text\ntype Same=Number\nlet value:Sa§me=\"x\""},
		{"unknown", "type Invalid=Absent\nlet value:Inv§alid=\"x\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, _, _, line, column := nextAliasFixture(t, tc.marked)
			h, d := s.Hover(uri, line, column), s.DefinitionLocation(uri, line, column)
			if h != nil || d != nil {
				t.Fatalf("unproved alias must not acquire definition/type: %+v/%+v", h, d)
			}
			name := []string{"Loop", "Same", "Invalid"}
			for _, item := range nextAliasItems(s.Complete(uri, line, column)) {
				for _, bad := range name {
					if item.Label == bad {
						t.Fatalf("invalid alias offered: %+v", item)
					}
				}
			}
		})
	}
}

func TestNEXTTypeAliasOverlayCacheAndReadOnly(t *testing.T) {
	s, uri, target, _, line, column := nextAliasFixture(t, "let value:kit.La§bel=\"x\"")
	caller := s.documents[uri]
	check := func(want string) {
		t.Helper()
		h := s.Hover(uri, line, column)
		if h == nil || !strings.Contains(h.Contents, "type kit.Label = "+want) {
			t.Fatalf("stale semantic alias: %+v want=%s", h, want)
		}
		if s.documents[uri] != caller || s.DocumentVersion(uri) != 1 {
			t.Fatal("query changed caller snapshot")
		}
	}
	check("Text")
	doc := s.editorDocument(uri)
	snapshot := func() []byte {
		t.Helper()
		var originals []json.RawMessage
		for _, module := range doc.ModuleGraph.Modules {
			text := ""
			if module.File != nil {
				text = module.File.Content
			}
			raw, err := json.Marshal(struct {
				Key, Text string
				HasFile   bool
				Program   any
			}{module.Key, text, module.File != nil, module.Program})
			if err != nil {
				t.Fatal(err)
			}
			originals = append(originals, raw)
		}
		raw, err := json.Marshal(originals)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	before := snapshot()
	for i := 0; i < 3; i++ {
		s.Complete(uri, line, column)
		s.Hover(uri, line, column)
		s.DefinitionLocation(uri, line, column)
	}
	after := snapshot()
	if !bytes.Equal(before, after) || s.editorDocument(uri) != doc {
		t.Fatal("readonly query changed original graph or bypassed immutable analysis cache")
	}
	s.OpenDocument(target, 10, "\n"+strings.Replace(nextAliasModule, "Label=Text", "Label=Bool", 1))
	check("Bool")
	if d := s.DefinitionLocation(uri, line, column); d == nil || d.Span.Start.Line != 2 {
		t.Fatal("overlay definition coordinates stale", d)
	}
	s.ChangeDocument(target, 9, nextAliasModule)
	check("Bool")
	s.CloseDocument(target)
	check("Text")
	s.OpenDocument(target, 1, strings.Replace(nextAliasModule, "Label=Text", "Label=Bool", 1))
	check("Bool")
	s.CloseDocument(target)
	check("Text")
	u, _ := url.Parse(target)
	stat, err := os.Stat(u.Path)
	if err != nil {
		t.Fatal(err)
	}
	p15ModuleWrite(t, target, strings.Replace(nextAliasModule, "Label=Text", "Label=Bool", 1))
	if err := os.Chtimes(u.Path, stat.ModTime(), stat.ModTime()); err != nil {
		t.Fatal(err)
	}
	current, err := os.Stat(u.Path)
	if err != nil || current.Size() != stat.Size() || !current.ModTime().Equal(stat.ModTime()) {
		t.Fatal("same-size/time disk control invalid", err)
	}
	check("Bool")
}

func TestNEXTTypeAliasAccessDenied(t *testing.T) {
	s, uri, target, _, line, column := nextAliasFixture(t, "let value:kit.La§bel=\"x\"")
	if s.DefinitionLocation(uri, line, column) == nil {
		t.Fatal("initial actual alias navigation absent")
	}
	u, _ := url.Parse(target)
	outside := filepath.Join(t.TempDir(), "outside.cherri")
	if err := os.WriteFile(outside, []byte(nextAliasModule), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(u.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, u.Path); err != nil {
		t.Fatal(err)
	}
	if h := s.Hover(uri, line, column); h != nil {
		t.Fatal("cached unauthorized alias hover", h)
	}
	if d := s.DefinitionLocation(uri, line, column); d != nil {
		t.Fatal("cached unauthorized alias definition", d)
	}
	if items := nextAliasItems(s.Complete(uri, line, column)); len(items) != 0 {
		t.Fatal("cached unauthorized alias completion", items)
	}
	diagnostics, _ := s.Analyze(uri)
	found := false
	for _, d := range diagnostics {
		found = found || d.Code == "E_WORKSPACE_ACCESS"
	}
	if !found {
		t.Fatal("original access denial missing", diagnostics)
	}
}
