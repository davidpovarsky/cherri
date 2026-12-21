package service

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const nextEditorEnumModule = "/* 🙂 שלום */ enum Mode { Red=\"wire-red\", Empty=\"\", שלום=\"wire-שלום\", \"two words\"=\"two-wire\" }\n" +
	"function echo(value:Mode=.Red, other:Text=\"\")->Text{return value}\n" +
	"function plain(value:Text)->Text{return value}\n" +
	"action emit(value:Mode=.Red)->Text{\nidentifier:\"is.workflow.actions.gettext\"\nbindings:{value:{key:\"WFTextActionText\",codec:\"text\"}}\n}\n"

func nextEditorEnumFixture(t *testing.T, marked string) (*Service, string, string, string, int, int) {
	t.Helper()
	dir := t.TempDir()
	target := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "module café.cherri")}).String()
	p15ModuleWrite(t, target, nextEditorEnumModule)
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	code, line, col := p15EditorCursor(t, "import \"./module café.cherri\" as kit\n"+marked)
	s := NewService(nil)
	s.OpenDocument(uri, 1, code)
	if output := os.Getenv("CHERRI_NEXT_ENUM_SERVICE_EVIDENCE"); output != "" {
		path := filepath.Join(output, strings.ReplaceAll(t.Name(), "/", "__"))
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		for name, text := range map[string]string{"main.cherri": code, "module-cafe.cherri": nextEditorEnumModule} {
			if err := os.WriteFile(filepath.Join(path, name), []byte(text), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return s, uri, target, code, line, col
}

func nextEditorEnumItems(items []CompletionItem) []CompletionItem {
	var result []CompletionItem
	for _, item := range items {
		if item.Kind == CompletionKindEnum {
			result = append(result, item)
		}
	}
	return result
}

func TestNEXTModuleEnumEditorCompletions(t *testing.T) {
	for _, tc := range []struct {
		name, marked     string
		dotted, complete bool
	}{
		{"qualified", "show(kit.Mode.|)", true, true},
		{"qualified_mid_token", "show(kit.Mode.R|ed)", true, true},
		{"qualified_whitespace", "show(kit . Mode . |)", true, true},
		{"function_context", "kit.echo(|)", false, true},
		{"named_context", "kit.echo(other:\"text\", value:.|)", true, true},
		{"default_slot", "kit.echo(value:|)", false, true},
		{"action_context", "kit.emit(value:.|)", true, true},
		{"binding_context", "let value:kit.Mode=.|", true, true},
		{"function_incomplete", "kit.echo(value: .|", true, false},
		{"caller_same_name", "enum Mode { Caller=\"wire-caller\" }\nkit.echo(.|)", true, true},
		{"uppercase_alias", "import \"./module café.cherri\" as Kit\nshow(Kit.Mode.|)", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, _, code, line, col := nextEditorEnumFixture(t, tc.marked)
			items := nextEditorEnumItems(s.Complete(uri, line, col))
			want := []string{"Red", "Empty", "שלום"}
			if !tc.dotted {
				want = append(want, "two words")
			}
			if err := p15E01KindSetError(items, CompletionKindEnum, want); err != nil {
				t.Fatal(err)
			}
			for _, item := range items {
				if item.TextEdit == nil || item.InsertText == "" {
					t.Fatalf("exact source edit missing: %+v", item)
				}
				if err := p15EditorSpanError(code, uri, item.TextEdit.Span); err != nil {
					t.Fatal(err)
				}
				if item.TextEdit.NewText != item.InsertText {
					t.Fatalf("inconsistent insert/edit: %+v", item)
				}
				start, end := item.TextEdit.Span.Start.ByteOffset, item.TextEdit.Span.End.ByteOffset
				if tc.name == "qualified_mid_token" && code[start:end] != "Red" {
					t.Fatalf("must replace entire original member token: %q", code[start:end])
				}
				if tc.complete {
					s.ChangeDocument(uri, 2, code[:start]+item.TextEdit.NewText+code[end:])
					p15E03Healthy(t, s, uri)
				}
			}
		})
	}
}

func TestNEXTModuleEnumEditorNamespaceAndType(t *testing.T) {
	for _, tc := range []struct {
		name, marked string
		typ          bool
	}{
		{"namespace", "kit.|", false},
		{"namespace_mid_token", "kit.M|ode", false},
		{"type", "let value:kit.|=.Red", true},
		{"type_mid_token", "let value:kit.M|ode=.Red", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, _, code, line, col := nextEditorEnumFixture(t, tc.marked)
			items := s.Complete(uri, line, col)
			if err := p15E01KindSetError(items, CompletionKindEnum, []string{"Mode"}); err != nil {
				t.Fatal(err)
			}
			functions := []string{"echo", "emit", "plain"}
			if tc.typ {
				functions = nil
			}
			if err := p15E01KindSetError(items, CompletionKindFunction, functions); err != nil {
				t.Fatal(err)
			}
			for _, item := range items {
				if item.TextEdit == nil {
					t.Fatal("source edit absent", item)
				}
				if err := p15EditorSpanError(code, uri, item.TextEdit.Span); err != nil {
					t.Fatal(err)
				}
				if item.Kind == CompletionKindEnum && tc.typ {
					a, b := item.TextEdit.Span.Start.ByteOffset, item.TextEdit.Span.End.ByteOffset
					s.ChangeDocument(uri, 2, code[:a]+item.TextEdit.NewText+code[b:])
					p15E03Healthy(t, s, uri)
				}
			}
		})
	}
}

func TestNEXTModuleEnumEditorHoverDefinition(t *testing.T) {
	for _, tc := range []struct{ name, marked, target, wire string }{
		{"qualified", "show(kit.Mode.R|ed)", "Red", "wire-red"},
		{"qualified_empty", "show(kit.Mode.Em|pty)", "Empty", ""},
		{"contextual", "kit.echo(.R|ed)", "Red", "wire-red"},
		{"named_action", "kit.emit(value:.R|ed)", "Red", "wire-red"},
		{"unicode", "show(kit.Mode.ש|לום)", "שלום", "wire-שלום"},
		{"type_annotation", "let value:kit.M|ode=.Red", "Mode", ""},
		{"value_type_token", "show(kit.M|ode.Red)", "Mode", ""},
		{"interpolation", "show(f\"🙂 {kit.Mode.R|ed}\")", "Red", "wire-red"},
		{"alias_type", "type Selected=kit.M|ode\nlet value:Selected=kit.Mode.Red", "Mode", ""},
		{"function_type", "function selected(value:kit.M|ode)->Text{return value}\nselected(kit.Mode.Red)", "Mode", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, target, code, line, col := nextEditorEnumFixture(t, tc.marked)
			p15E03Healthy(t, s, uri)
			hover := s.Hover(uri, line, col)
			if hover == nil || !strings.Contains(hover.Contents, "kit.Mode") || (tc.wire != "" && !strings.Contains(hover.Contents, tc.wire)) {
				t.Fatalf("actual imported enum hover absent: %+v", hover)
			}
			if err := p15EditorSpanError(code, uri, hover.Span); err != nil {
				t.Fatal(err)
			}
			d := s.DefinitionLocation(uri, line, col)
			needle := tc.target + "="
			if tc.target == "Mode" {
				needle = "Mode {"
			}
			start := strings.Index(nextEditorEnumModule, needle)
			if start < 0 {
				t.Fatal("independent expected declaration absent")
			}
			if d == nil || d.URI != target || d.Span.Start.ByteOffset != start || d.Span.End.ByteOffset != start+len(tc.target) {
				t.Fatalf("original defining source/member must be exact: got=%+v wantURI=%s bytes=%d:%d", d, target, start, start+len(tc.target))
			}
			if err := p15EditorSpanError(nextEditorEnumModule, target, d.Span); err != nil {
				t.Fatal(err)
			}
			if d.Span.Start.UTF16Column == d.Span.Start.Column {
				t.Fatal("emoji control did not distinguish UTF16 from rune position")
			}
			if old := s.Definition(uri, line, col); old != nil {
				t.Fatalf("span-only API returned imported coordinates: %+v", old)
			}
			if updated, edits, err := s.Rename(uri, line, col, "Changed"); err == nil || updated != "" || len(edits) != 0 {
				t.Fatalf("cross-file rename invented: %v %+v", err, edits)
			}
		})
	}
}

func TestNEXTModuleEnumEditorSafety(t *testing.T) {
	for _, tc := range []struct{ name, marked string }{
		{"parameter_shadow", "function f(kit:Map)->Text{return kit.Mode.R|ed}\n"},
		{"binding_shadow", "let kit={\"Mode\":{\"Red\":\"value\"}}\nshow(kit.Mode.R|ed)"},
		{"unknown_alias", "show(other.Mode.R|ed)"},
		{"unknown_enum", "show(kit.Unknown.R|ed)"},
		{"unknown_member", "show(kit.Mode.Miss|ing)"},
		{"transitive_alias", "show(kit.inner.Mode.R|ed)"},
		{"literal", "show(\"kit.Mode.R|ed\")"},
		{"fstring_literal", "show(f\"kit.Mode.R|ed {1}\")"},
		{"comment", "// kit.Mode.R|ed\nkit.echo()"},
		{"record_key", "let x={\"kit.Mode.R|ed\":\"x\"}"},
		{"non_enum_argument", "kit.echo(other:.|)"},
		{"invalid_domain", "enum Other { Red=\"wire-red\" }\nlet x:Other=kit.Mode.R|ed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, target, _, line, col := nextEditorEnumFixture(t, tc.marked)
			if h := s.Hover(uri, line, col); h != nil && strings.Contains(h.Contents, "enum kit.Mode") {
				t.Fatalf("unowned imported hover: %+v", h)
			}
			if d := s.DefinitionLocation(uri, line, col); d != nil && d.URI == target {
				t.Fatalf("unowned imported definition: %+v", d)
			}
			items := nextEditorEnumItems(s.Complete(uri, line, col))
			if tc.name == "unknown_member" {
				// An unresolved member must not navigate, but completion should
				// still offer valid exports from its actually bound enum.
				if err := p15E01KindSetError(items, CompletionKindEnum, []string{"Red", "Empty", "שלום"}); err != nil {
					t.Fatal(err)
				}
			} else if len(items) != 0 {
				t.Fatalf("imported members leaked into unrelated source: %+v", items)
			}
		})
	}
}

func TestNEXTModuleEnumEditorAliasIdentity(t *testing.T) {
	s, uri, target, _, _, _ := nextEditorEnumFixture(t, "show(kit.Mode.Red)|")
	dir := filepath.Dir(func() string { u, _ := url.Parse(target); return u.Path }())
	if err := os.WriteFile(filepath.Join(dir, "other.cherri"), []byte(nextEditorEnumModule), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, marked string
		want         bool
	}{
		{"same_source_alias", "import \"./module café.cherri\" as second\nlet x:kit.Mode=second.Mode.|", true},
		{"distinct_source_same_spelling", "import \"./other.cherri\" as second\nlet x:kit.Mode=second.Mode.|", false},
		{"same_source_space", "import \"./module café.cherri\" as second\nlet x:kit.Mode=second.Mode . |", true},
		{"distinct_source_space", "import \"./other.cherri\" as second\nlet x:kit.Mode=second.Mode . |", false},
		{"different_argument_domain", "import \"./other.cherri\" as second\nkit.echo(second.Mode.|)", false},
		{"previous_context_not_borrowed", "import \"./other.cherri\" as second\nlet x:kit.Mode=kit.Mode.Red\nshow(second.Mode.|)", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, line, col := p15EditorCursor(t, "import \"./module café.cherri\" as kit\n"+tc.marked)
			s.ChangeDocument(uri, 2, code)
			items := nextEditorEnumItems(s.Complete(uri, line, col))
			if tc.want {
				if err := p15E01KindSetError(items, CompletionKindEnum, []string{"Red", "Empty", "שלום"}); err != nil {
					t.Fatal(err)
				}
			} else if len(items) != 0 {
				t.Fatalf("same-named declaration identity conflated: %+v", items)
			}
		})
	}
}

func TestNEXTModuleEnumEditorOverlayAndDisk(t *testing.T) {
	s, uri, target, _, line, col := nextEditorEnumFixture(t, "kit.echo(.R|ed)")
	caller := s.documents[uri]
	expect := func(wire string) {
		t.Helper()
		h := s.Hover(uri, line, col)
		if h == nil || !strings.Contains(h.Contents, wire) {
			t.Fatalf("stale enum domain: %+v expected=%q", h, wire)
		}
		if s.documents[uri] != caller || s.DocumentVersion(uri) != 1 {
			t.Fatal("query changed caller identity/version")
		}
	}
	expect("wire-red")
	overlay := strings.Replace(nextEditorEnumModule, "wire-red", "EDIT-red", 1)
	s.OpenDocument(target, 10, "\n"+overlay)
	expect("EDIT-red")
	d := s.DefinitionLocation(uri, line, col)
	if d == nil || d.Span.Start.Line != 2 {
		t.Fatal("actual overlay declaration line not used", d)
	}
	s.ChangeDocument(target, 9, strings.Replace(nextEditorEnumModule, "wire-red", "OLD-red!", 1))
	expect("EDIT-red")
	s.CloseDocument(target)
	expect("wire-red")
	s.OpenDocument(target, 1, strings.Replace(nextEditorEnumModule, "wire-red", "NEW-red!", 1))
	expect("NEW-red!")
	s.CloseDocument(target)
	parsed, _ := url.Parse(target)
	before, err := os.Stat(parsed.Path)
	if err != nil {
		t.Fatal(err)
	}
	disk := strings.Replace(nextEditorEnumModule, "wire-red", "disk-red", 1)
	p15ModuleWrite(t, target, disk)
	if err := os.Chtimes(parsed.Path, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(parsed.Path)
	if err != nil {
		t.Fatal(err)
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("same size/time control invalid")
	}
	expect("disk-red")
	s.CloseDocument(uri)
	if s.Hover(uri, line, col) != nil || s.DefinitionLocation(uri, line, col) != nil || len(s.Complete(uri, line, col)) != 0 {
		t.Fatal("closed caller response survived")
	}
}

func TestNEXTModuleEnumEditorAccessDenied(t *testing.T) {
	s, uri, target, _, line, col := nextEditorEnumFixture(t, "show(kit.Mode.R|ed)")
	if s.DefinitionLocation(uri, line, col) == nil {
		t.Fatal("initial actual enum definition missing")
	}
	u, _ := url.Parse(target)
	outside := filepath.Join(t.TempDir(), "outside.cherri")
	if err := os.WriteFile(outside, []byte(nextEditorEnumModule), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(u.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, u.Path); err != nil {
		t.Fatal(err)
	}
	if h := s.Hover(uri, line, col); h != nil {
		t.Fatal("unauthorized cached hover", h)
	}
	if d := s.DefinitionLocation(uri, line, col); d != nil {
		t.Fatal("unauthorized cached definition", d)
	}
	if items := nextEditorEnumItems(s.Complete(uri, line, col)); len(items) != 0 {
		t.Fatal("unauthorized cached completion", items)
	}
	ds, _ := s.Analyze(uri)
	found := false
	for _, d := range ds {
		found = found || d.Code == "E_WORKSPACE_ACCESS"
	}
	if !found {
		t.Fatal("original authorized resolver denial missing", ds)
	}
}

func TestNEXTModuleEnumEditorReadonlyDomains(t *testing.T) {
	s, uri, _, _, line, col := nextEditorEnumFixture(t, "kit.echo(.R|ed)")
	p15E03Healthy(t, s, uri)
	doc := s.editorDocument(uri)
	before, err := json.Marshal(doc.ModuleGraph.Root.Program)
	if err != nil {
		t.Fatal(err)
	}
	var programs [][]byte
	for _, m := range doc.ModuleGraph.Modules {
		b, err := json.Marshal(m.Program)
		if err != nil {
			t.Fatal(err)
		}
		programs = append(programs, b)
	}
	domain, ok := doc.Analyzer.EnumDomainForName("kit.Mode")
	if !ok || !domain.Imported || domain.Declaration == nil || len(domain.Members) != 4 {
		t.Fatal("actual readonly source enum domain absent", domain, ok)
	}
	first := domain.Members[0]
	domain.Members[0].Name = "changed"
	again, ok := doc.Analyzer.EnumDomainForName("kit.Mode")
	if !ok || again.Members[0] != first || again.Declaration != domain.Declaration {
		t.Fatal("snapshot mutation changed analyzed catalog")
	}
	fn := importedFunction(doc, "kit", "echo", len(doc.File.Content)-1)
	if fn == nil {
		t.Fatal("actual imported function missing")
	}
	param, ok := doc.Analyzer.FunctionParameterEnumDomain(fn.function, 0)
	if !ok || param.Declaration != domain.Declaration || !reflect.DeepEqual(param.Members, again.Members) {
		t.Fatal("foreign parameter not owned by defining enum", param)
	}
	if _, ok := doc.Analyzer.FunctionParameterEnumDomain(fn.function, 1); ok {
		t.Fatal("plain Text parameter inferred enum")
	}
	for i := 0; i < 3; i++ {
		s.Complete(uri, line, col)
		s.Hover(uri, line, col)
		s.DefinitionLocation(uri, line, col)
	}
	after, _ := json.Marshal(doc.ModuleGraph.Root.Program)
	if !bytes.Equal(before, after) {
		t.Fatal("editor changed actual caller AST")
	}
	for i, m := range doc.ModuleGraph.Modules {
		after, _ := json.Marshal(m.Program)
		if !bytes.Equal(programs[i], after) {
			t.Fatal("editor changed actual defining AST", m.Path)
		}
	}
	if current := s.editorDocument(uri); current != doc {
		t.Fatal("unchanged graph did not reuse original immutable analysis")
	}
}
