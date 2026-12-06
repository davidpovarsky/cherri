package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/ir"
	"github.com/electrikmilk/cherri/internal/language/lower"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

type nextModuleAliasRenameAPI interface {
	RenameModuleAlias(string, int, int, int, string) (string, []TextEdit, error)
}

const nextModuleAliasLibrary = "type Label=Text\n" +
	"enum Mode { Ready=\"kit-wire\", Done=\"done\" }\n" +
	"function echo(value:Label, count:Number=1)->Label{return value}\n" +
	"action emit(value:Mode=.Ready)->Text{identifier:\"is.workflow.actions.gettext\"\n" +
	"bindings:{value:{key:\"WFTextActionText\",codec:\"text\"}}}\n"

func nextModuleAliasAPI(t *testing.T, s *Service) nextModuleAliasRenameAPI {
	t.Helper()
	api, ok := any(s).(nextModuleAliasRenameAPI)
	if !ok {
		t.Fatal("explicit current-document module alias rename API is absent")
	}
	return api
}

func nextModuleAliasRecord(t *testing.T, name string, value any) {
	t.Helper()
	root := os.Getenv("CHERRI_NEXT_MODULE_ALIAS_EVIDENCE")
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
	if err := os.WriteFile(filepath.Join(dir, name+".json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func nextModuleAliasFixture(t *testing.T, marked string, files map[string]string) (*Service, string, string, int, int, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	if files == nil {
		files = map[string]string{"lib.cherri": nextModuleAliasLibrary}
	}
	originals := make(map[string]string)
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		originals[path] = text
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	code, line, column := nextTypeRenameCursor(t, marked)
	s := NewService(nil)
	s.OpenDocument(uri, 7, code)
	nextModuleAliasRecord(t, "input", map[string]any{"uri": uri, "version": 7, "source": code, "line": line, "runeColumn": column, "dependencies": originals})
	return s, uri, code, line, column, originals
}

// Drive the untouched original parser, analyzer, module graph and lowerer.
// Stable UUID allocation permits comparison of every NativeWorkflow field.
func nextModuleAliasWorkflow(t *testing.T, original *Service, uri, text string) *ir.NativeWorkflow {
	t.Helper()
	s := NewService(nil)
	for key, document := range original.documents {
		if key != uri && document.File != nil {
			s.OpenDocument(key, document.Version, document.File.Content)
		}
	}
	s.OpenDocument(uri, 7, text)
	nextTypeRenameHealthy(t, s, uri)
	doc := s.documents[uri]
	compiler := lower.NewLowerer(s.registry)
	compiler.SetExprTypes(doc.Analyzer.ExprTypes())
	compiler.SetTypeAnnotations(doc.Analyzer.TypeAnnotations())
	compiler.SetEnumValues(doc.Analyzer.EnumValues())
	compiler.SetModuleGraph(doc.ModuleGraph)
	compiler.SetModuleRegistries(doc.Analyzer.ModuleRegistries())
	ordinal := 0
	compiler.SetUUIDGenerator(func() string {
		ordinal++
		return fmt.Sprintf("00000000-0000-4000-8000-%012d", ordinal)
	})
	workflow, err := compiler.LowerProgram(doc.Program)
	if err != nil {
		t.Fatalf("original module lowerer rejected fixture: %v", err)
	}
	return workflow
}

type nextModuleAliasQualifiedPair struct {
	Service                       *Service
	URI, Source, Updated, NewName string
	Edits                         []TextEdit
	Before, After                 *ir.NativeWorkflow
	Deltas                        []*nextModuleAliasLabelDelta
}

func nextModuleAliasPositive(t *testing.T, marked, newName, expected string, count int, files map[string]string) *nextModuleAliasQualifiedPair {
	t.Helper()
	s, uri, code, line, column, originals := nextModuleAliasFixture(t, marked, files)
	nextTypeRenameHealthy(t, s, uri)
	beforeDocument := s.documents[uri]
	updated, edits, err := nextModuleAliasAPI(t, s).RenameModuleAlias(uri, 7, line, column, newName)
	nextModuleAliasRecord(t, "proposed", map[string]any{"newName": newName, "expected": expected, "updated": updated, "edits": edits, "error": fmt.Sprint(err)})
	if err != nil || updated != expected || len(edits) != count {
		t.Fatalf("source/edits: got=%q expected=%q edits=%+v error=%v", updated, expected, edits, err)
	}
	reconstructed := code
	for index := len(edits) - 1; index >= 0; index-- {
		edit := edits[index]
		if err := p15EditorSpanError(code, uri, edit.Span); err != nil {
			t.Fatal(err)
		}
		if edit.Span.Start == edit.Span.End {
			originalPathEnd := false
			for _, declaration := range beforeDocument.Program.Declarations {
				if imported, ok := declaration.(*syntax.ImportDecl); ok && imported.Span.End == edit.Span.Start {
					originalPathEnd = true
				}
			}
			if edit.NewText != " as "+newName || !originalPathEnd {
				t.Fatalf("insertion is not the exact original import path end: %+v", edit)
			}
		} else if edit.NewText != newName {
			t.Fatalf("non-identifier replacement: %+v", edit)
		}
		if index > 0 && edits[index-1].Span.End.ByteOffset > edit.Span.Start.ByteOffset {
			t.Fatalf("non-atomic overlapping edits: %+v", edits)
		}
		reconstructed = reconstructed[:edit.Span.Start.ByteOffset] + edit.NewText + reconstructed[edit.Span.End.ByteOffset:]
	}
	if reconstructed != expected || s.documents[uri] != beforeDocument || beforeDocument.File.Content != code || s.DocumentVersion(uri) != 7 {
		t.Fatal("rename changed the open document or edit reconstruction")
	}
	for path, text := range originals {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != text {
			t.Fatal("dependency bytes changed", path, err)
		}
	}
	before := nextModuleAliasWorkflow(t, s, uri, code)
	after := nextModuleAliasWorkflow(t, s, uri, updated)
	nextModuleAliasRecord(t, "before-workflow", before)
	nextModuleAliasRecord(t, "after-workflow", after)
	expectedWorkflow, deltas, proofError := nextModuleAliasExpectedWorkflow(s, uri, code, newName, edits, before, after)
	nextModuleAliasRecord(t, "generated-name-proof", map[string]any{"deltas": deltas, "error": fmt.Sprint(proofError)})
	if proofError != nil {
		t.Fatal("original allocator witness:", proofError)
	}
	nextModuleAliasRecord(t, "expected-complete-workflow", expectedWorkflow)
	if !reflect.DeepEqual(expectedWorkflow, after) {
		t.Fatal("complete original NativeWorkflow differs outside the authenticated generated-name delta")
	}
	if got, oldEdits, oldErr := s.Rename(uri, line, column, newName); oldErr == nil || got != "" || len(oldEdits) != 0 {
		t.Fatal("old Rename acquired the new module namespace route")
	}
	return &nextModuleAliasQualifiedPair{Service: s, URI: uri, Source: code, Updated: updated, NewName: newName, Edits: edits, Before: before, After: after, Deltas: deltas}
}

func TestNEXTModuleAliasRenameExplicit(t *testing.T) {
	for _, tc := range []struct {
		name, marked, next, expected string
		count                        int
	}{
		{"declaration", "import \"./lib.cherri\" as §kit\nlet result=kit.echo(\"x\")\n", "tools",
			"import \"./lib.cherri\" as tools\nlet result=tools.echo(\"x\")\n", 2},
		{"qualified_call", "import \"./lib.cherri\" as kit\nlet result=ki§t.echo(count:2,value:\"x\")\n", "tools",
			"import \"./lib.cherri\" as tools\nlet result=tools.echo(count:2,value:\"x\")\n", 2},
		{"uppercase_parser_form", "import \"./lib.cherri\" as §Kit\nlet result=Kit.echo(\"x\")\n", "tools",
			"import \"./lib.cherri\" as tools\nlet result=tools.echo(\"x\")\n", 2},
		{"lowercase_to_uppercase", "import \"./lib.cherri\" as §kit\nlet result=kit.echo(\"x\")\n", "Tools",
			"import \"./lib.cherri\" as Tools\nlet result=Tools.echo(\"x\")\n", 2},
		{"types_enums_action", "import \"./lib.cherri\" as §kit\ntype Local=kit.Label\nlet selected:kit.Mode=kit.Mode.Ready\nlet result:Local=kit.emit(selected)\n", "tools",
			"import \"./lib.cherri\" as tools\ntype Local=tools.Label\nlet selected:tools.Mode=tools.Mode.Ready\nlet result:Local=tools.emit(selected)\n", 5},
		{"type_selection", "import \"./lib.cherri\" as kit\nlet value:k§it.Label=\"kit.literal\"\ntext(value)\n", "tools",
			"import \"./lib.cherri\" as tools\nlet value:tools.Label=\"kit.literal\"\ntext(value)\n", 2},
		{"enum_selection", "import \"./lib.cherri\" as kit\nlet selected:kit.Mode=ki§t.Mode.Ready\n", "tools",
			"import \"./lib.cherri\" as tools\nlet selected:tools.Mode=tools.Mode.Ready\n", 3},
		{"unicode_crlf_comments", "/* 🍒 שלום */ import \"./lib.cherri\" /* kit */ as §כלים;\r\nlet result=כלים /* כלים */ . echo(\"כלים kit\")\r\n// כלים.echo\r\n", "ספריה",
			"/* 🍒 שלום */ import \"./lib.cherri\" /* kit */ as ספריה;\r\nlet result=ספריה /* כלים */ . echo(\"כלים kit\")\r\n// כלים.echo\r\n", 2},
		{"two_aliases_same_file", "import \"./lib.cherri\" as §kit\nimport \"./lib.cherri\" as other\nlet first=kit.echo(\"x\")\nlet second=other.echo(\"y\")\n", "tools",
			"import \"./lib.cherri\" as tools\nimport \"./lib.cherri\" as other\nlet first=tools.echo(\"x\")\nlet second=other.echo(\"y\")\n", 2},
		{"function_default_nested_interpolation", "import \"./lib.cherri\" as §kit\nfunction local(value:kit.Label=kit.echo(\"x\"))->kit.Label{if true {return kit.echo(value)};return value}\nshow(f\"🍒 {kit.echo(local())}\")\n", "tools",
			"import \"./lib.cherri\" as tools\nfunction local(value:tools.Label=tools.echo(\"x\"))->tools.Label{if true {return tools.echo(value)};return value}\nshow(f\"🍒 {tools.echo(local())}\")\n", 6},
		{"unused_explicit", "import \"./lib.cherri\" as §kit\ntext(\"kit\")", "tools",
			"import \"./lib.cherri\" as tools\ntext(\"kit\")", 1},
	} {
		t.Run(tc.name, func(t *testing.T) { nextModuleAliasPositive(t, tc.marked, tc.next, tc.expected, tc.count, nil) })
	}
}

func TestNEXTModuleAliasRenameShadows(t *testing.T) {
	for _, tc := range []struct {
		name, marked, expected string
		count                  int
	}{
		{"value_parameter", "import \"./lib.cherri\" as §kit\nfunction local(kit:Text)->Text{return kit.text}\nlet result=kit.echo(local(\"x\"))\n",
			"import \"./lib.cherri\" as tools\nfunction local(kit:Text)->Text{return kit.text}\nlet result=tools.echo(local(\"x\"))\n", 2},
		{"static_type_namespace", "import \"./lib.cherri\" as §kit\nfunction local(kit:Text,value:kit.Label)->kit.Label{return value}\nlet result=kit.echo(local(\"a\",value:\"b\"))\n",
			"import \"./lib.cherri\" as tools\nfunction local(kit:Text,value:tools.Label)->tools.Label{return value}\nlet result=tools.echo(local(\"a\",value:\"b\"))\n", 4},
		{"closed_block_and_loop", "import \"./lib.cherri\" as §kit\nif true {let kit=\"x\";text(kit)}\nfor kit in [\"y\"] {text(kit)}\nlet result=kit.echo(\"z\")\n",
			"import \"./lib.cherri\" as tools\nif true {let kit=\"x\";text(kit)}\nfor kit in [\"y\"] {text(kit)}\nlet result=tools.echo(\"z\")\n", 2},
	} {
		t.Run(tc.name, func(t *testing.T) { nextModuleAliasPositive(t, tc.marked, "tools", tc.expected, tc.count, nil) })
	}
}

func nextModuleAliasRefused(t *testing.T, s *Service, uri string, version, line, column int, name string) {
	t.Helper()
	original := s.documents[uri]
	updated, edits, err := nextModuleAliasAPI(t, s).RenameModuleAlias(uri, version, line, column, name)
	nextModuleAliasRecord(t, "refused", map[string]any{"updated": updated, "edits": edits, "error": fmt.Sprint(err)})
	if err == nil || updated != "" || len(edits) != 0 || s.documents[uri] != original {
		t.Fatalf("invalid alias rename did not fail atomically: %q %+v %v", updated, edits, err)
	}
}

func TestNEXTModuleAliasRenameBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, marked, next string }{
		{"implicit_path_readonly", "import \"./li§b.cherri\"\nlib.echo(\"x\")", "tools"},
		{"implicit_unused_no_target", "import \"./lib.cherri\"§\ntext(\"x\")", "tools"},
		{"implicit_shadow_member", "import \"./lib.cherri\"\nfunction local(lib:Text)->Text{return li§b.text}\n", "tools"},
		{"implicit_collision", "import \"./lib.cherri\"\nfunction local(tools:Text)->Text{return li§b.echo(tools)}\nlocal(\"x\")", "tools"},
		{"implicit_builtin", "import web\nwe§b.url(\"https://example.com\")", "tools"},
		{"member_readonly", "import \"./lib.cherri\" as kit\nkit.ec§ho(\"x\")", "tools"},
		{"type_member_readonly", "import \"./lib.cherri\" as kit\nlet v:kit.La§bel=\"x\"", "tools"},
		{"enum_member_readonly", "import \"./lib.cherri\" as kit\nlet v:kit.Mode=kit.Mode.Re§ady", "tools"},
		{"path_literal", "import \"./li§b.cherri\" as kit\nkit.echo(\"x\")", "tools"},
		{"comment", "import \"./lib.cherri\" as kit\n// ki§t.echo\nkit.echo(\"x\")", "tools"},
		{"string", "import \"./lib.cherri\" as kit\nkit.echo(\"ki§t.echo\")", "tools"},
		{"fstring_literal", "import \"./lib.cherri\" as kit\nshow(f\"ki§t.echo {kit.echo(\"x\")}\")", "tools"},
		{"record_key", "import \"./lib.cherri\" as kit\nlet record={\"ki§t\":1}\nkit.echo(\"x\")", "tools"},
		{"local_value", "import \"./lib.cherri\" as kit\nlet kit=\"x\"\ntext(ki§t)", "tools"},
		{"duplicate_root_value", "import \"./lib.cherri\" as §kit\nlet result=kit.echo(\"z\")\nlet kit=\"x\"\ntext(kit)\n", "tools"},
		{"shadow_member", "import \"./lib.cherri\" as kit\nfunction local(kit:Text)->Text{return ki§t.text}\n", "tools"},
		{"collision_import", "import \"./lib.cherri\" as §kit\nimport \"./lib.cherri\" as tools\nkit.echo(\"x\")", "tools"},
		{"collision_parameter", "import \"./lib.cherri\" as §kit\nfunction local(tools:Text)->Text{return kit.echo(tools)}\nlocal(\"x\")", "tools"},
		{"collision_local", "import \"./lib.cherri\" as §kit\nif true {let tools=\"x\";kit.echo(tools)}", "tools"},
		{"collision_type", "import \"./lib.cherri\" as §kit\ntype tools=Text\nkit.echo(\"x\")", "tools"},
		{"collision_enum", "import \"./lib.cherri\" as §kit\nenum tools{Ready=\"x\"}\nkit.echo(\"x\")", "tools"},
		{"collision_action", "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")", "show"},
		{"keyword", "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")", "copy"},
		{"invalid_identifier", "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")", "tools.other"},
		{"empty_name", "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")", ""},
		{"incomplete", "import \"./lib.cherri\" as §kit\nkit.echo(", "tools"},
		{"unresolved", "import \"./missing.cherri\" as §kit\nkit.echo(\"x\")", "tools"},
		{"duplicate_alias", "import \"./lib.cherri\" as §kit\nimport \"./lib.cherri\" as kit\nkit.echo(\"x\")", "tools"},
		{"transitive_not_exported", "import \"./lib.cherri\" as §kit\nkit.inner.echo(\"x\")", "tools"},
		{"unused_copy_call", "import \"./lib.cherri\" as §kit\ncopy snippet {kit.echo(\"x\")}\ntext(\"x\")", "tools"},
		{"unused_copy_type", "import \"./lib.cherri\" as §kit\ncopy snippet {let value:kit.Label=\"x\"}\ntext(\"x\")", "tools"},
		{"builtin_namespace", "import \"web\" as §net\ntext(\"x\")", "tools"},
		{"builtin_functions", "import \"stdfunc\" as §std\ntext(\"x\")", "tools"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, uri, _, line, column, _ := nextModuleAliasFixture(t, tc.marked, nil)
			if tc.name == "duplicate_root_value" {
				duplicate := false
				for _, diagnostic := range s.documents[uri].Analyzer.Diagnostics() {
					duplicate = duplicate || fmt.Sprint(diagnostic.Code) == "E_DUPLICATE_NAME"
				}
				if !duplicate {
					t.Fatal("original duplicate root binding diagnostic disappeared")
				}
			}
			nextModuleAliasRefused(t, s, uri, 7, line, column, tc.next)
		})
	}
}

func TestNEXTModuleAliasRenameVersionAndPosition(t *testing.T) {
	s, uri, code, line, column, _ := nextModuleAliasFixture(t, "/* 🍒 */ import \"./lib.cherri\" as §kit\nkit.echo(\"x\")", nil)
	for _, tc := range []struct {
		name                  string
		version, line, column int
	}{
		{"old", 6, line, column}, {"future", 8, line, column}, {"zero_line", 7, 0, column}, {"negative_line", 7, -1, column},
		{"outside_line", 7, 100, column}, {"zero_column", 7, line, 0}, {"outside_column", 7, line, 1000},
	} {
		t.Run(tc.name, func(t *testing.T) { nextModuleAliasRefused(t, s, uri, tc.version, tc.line, tc.column, "tools") })
	}
	s.ChangeDocument(uri, 8, code+"\n// edited")
	t.Run("stale_after_change", func(t *testing.T) { nextModuleAliasRefused(t, s, uri, 7, line, column, "tools") })
	t.Run("current", func(t *testing.T) {
		got, edits, err := nextModuleAliasAPI(t, s).RenameModuleAlias(uri, 8, line, column, "tools")
		if err != nil || got != "/* 🍒 */ import \"./lib.cherri\" as tools\ntools.echo(\"x\")\n// edited" || len(edits) != 2 {
			t.Fatalf("%q %+v %v", got, edits, err)
		}
	})
	s.CloseDocument(uri)
	t.Run("closed", func(t *testing.T) { nextModuleAliasRefused(t, s, uri, 8, line, column, "tools") })
	s.OpenDocument(uri, 9, code)
	t.Run("reopened_stale", func(t *testing.T) { nextModuleAliasRefused(t, s, uri, 8, line, column, "tools") })
	t.Run("no_op", func(t *testing.T) {
		got, edits, err := nextModuleAliasAPI(t, s).RenameModuleAlias(uri, 9, line, column, "kit")
		if err != nil || got != code || len(edits) != 0 {
			t.Fatalf("%q %+v %v", got, edits, err)
		}
	})
}

func TestNEXTModuleAliasRenameOverlayAndAccess(t *testing.T) {
	s, uri, code, line, column, files := nextModuleAliasFixture(t, "import \"./lib.cherri\" as §kit\nlet value:kit.Label=kit.echo(\"x\")", nil)
	var dependency string
	for path := range files {
		dependency = path
	}
	target := (&url.URL{Scheme: "file", Path: dependency}).String()
	nextTypeRenameHealthy(t, s, uri)
	original := s.documents[uri]
	expect := func(t *testing.T) {
		got, edits, err := nextModuleAliasAPI(t, s).RenameModuleAlias(uri, 7, line, column, "tools")
		if err != nil || got != "import \"./lib.cherri\" as tools\nlet value:tools.Label=tools.echo(\"x\")" || len(edits) != 3 || s.documents[uri] != original {
			t.Fatalf("%q %+v %v", got, edits, err)
		}
	}
	t.Run("original", expect)
	s.OpenDocument(target, 10, "type Label=Number\nfunction echo(value:Number)->Number{return value}\n")
	t.Run("changed_overlay", func(t *testing.T) { nextModuleAliasRefused(t, s, uri, 7, line, column, "tools") })
	s.CloseDocument(target)
	t.Run("closed_overlay", expect)
	s.OpenDocument(target, 1, nextModuleAliasLibrary)
	t.Run("reopened_overlay", expect)
	s.CloseDocument(target)
	info, err := os.Stat(dependency)
	if err != nil {
		t.Fatal(err)
	}
	replaced := strings.ReplaceAll(nextModuleAliasLibrary, "Text", "Bool")
	if len(replaced) != len(nextModuleAliasLibrary) {
		t.Fatal("same-size disk control is invalid")
	}
	p15ModuleWrite(t, target, replaced)
	if err := os.Chtimes(dependency, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	t.Run("same_size_mtime_disk", func(t *testing.T) { nextModuleAliasRefused(t, s, uri, 7, line, column, "tools") })
	p15ModuleWrite(t, target, nextModuleAliasLibrary)
	t.Run("restored_disk", expect)
	outside := filepath.Join(t.TempDir(), "outside.cherri")
	if err := os.WriteFile(outside, []byte(nextModuleAliasLibrary), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dependency); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, dependency); err != nil {
		t.Fatal(err)
	}
	t.Run("symlink_access_denied", func(t *testing.T) { nextModuleAliasRefused(t, s, uri, 7, line, column, "tools") })
	s.OpenDocument(target, 2, nextModuleAliasLibrary)
	t.Run("authorized_in_root_overlay_precedes_disk", expect)
	s.CloseDocument(target)
	outsideURI := (&url.URL{Scheme: "file", Path: outside}).String()
	s.OpenDocument(outsideURI, 3, nextModuleAliasLibrary)
	t.Run("outside_overlay_does_not_grant_disk_access", func(t *testing.T) {
		s.mu.Lock()
		graph, issue := s.resolveDocumentModulesLocked(uri, code, original.Program)
		s.mu.Unlock()
		if graph != nil || issue == nil || issue.Code != "E_WORKSPACE_ACCESS" {
			t.Fatalf("original resolver did not deny the actual outside disk dependency: graph=%v issue=%v", graph, issue)
		}
		nextModuleAliasRefused(t, s, uri, 7, line, column, "tools")
	})
	if original.File.Content != code {
		t.Fatal("entry source mutated")
	}
}

func TestNEXTModuleAliasRenameTransitiveAndMigration(t *testing.T) {
	t.Run("transitive_bytes_unchanged", func(t *testing.T) {
		files := map[string]string{
			"leaf.cherri": "function echo(value:Text)->Text{return value}\n",
			"lib.cherri":  "import \"./leaf.cherri\" as inner\nfunction echo(value:Text)->Text{return inner.echo(value)}\n",
		}
		nextModuleAliasPositive(t, "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")", "tools", "import \"./lib.cherri\" as tools\ntools.echo(\"x\")", 2, files)
	})
	t.Run("migrated_module_refused", func(t *testing.T) {
		s, uri, _, line, column, _ := nextModuleAliasFixture(t, "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")", map[string]string{"lib.cherri": "function echo(text _value) {\n output(@_value)\n}\n"})
		doc := s.documents[uri]
		migrated := false
		if doc.ModuleGraph != nil {
			for _, m := range doc.ModuleGraph.Root.Imports {
				migrated = migrated || m.Migrated
			}
		}
		if !migrated {
			t.Fatal("original Legacy resolver did not actually migrate fixture")
		}
		nextModuleAliasRefused(t, s, uri, 7, line, column, "tools")
	})
	t.Run("cycle_refused", func(t *testing.T) {
		files := map[string]string{"lib.cherri": "import \"./cycle.cherri\" as cycle\nfunction echo(value:Text)->Text{return value}\n", "cycle.cherri": "import \"./lib.cherri\" as cycle\n"}
		s, uri, _, line, column, _ := nextModuleAliasFixture(t, "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")", files)
		nextModuleAliasRefused(t, s, uri, 7, line, column, "tools")
	})
}

func TestNEXTModuleAliasRenameManyUses(t *testing.T) {
	var marked, expected strings.Builder
	marked.WriteString("import \"./lib.cherri\" as §kit\n")
	expected.WriteString("import \"./lib.cherri\" as tools\n")
	for i := 0; i < 48; i++ {
		fmt.Fprintf(&marked, "let v%d:kit.Label=kit.echo(\"kit %d\")\n", i, i)
		fmt.Fprintf(&expected, "let v%d:tools.Label=tools.echo(\"kit %d\")\n", i, i)
	}
	start := time.Now()
	nextModuleAliasPositive(t, marked.String(), "tools", expected.String(), 97, nil)
	nextModuleAliasRecord(t, "timing", map[string]any{"elapsedNanoseconds": time.Since(start).Nanoseconds(), "scope": "new48-use feature fixture; not a project performance gate"})
}

func TestNEXTModuleAliasRenameImplicit(t *testing.T) {
	for _, tc := range []struct {
		name, marked, next, expected string
		count                        int
	}{
		{"qualified_call", "import \"./lib.cherri\"\nli§b.echo(\"x\")", "tools",
			"import \"./lib.cherri\" as tools\ntools.echo(\"x\")", 2},
		{"named_arguments", "import \"./lib.cherri\"\nlet result=li§b.echo(count:2,value:\"x\")\n", "a",
			"import \"./lib.cherri\" as a\nlet result=a.echo(count:2,value:\"x\")\n", 2},
		{"types_enums_action", "import \"./lib.cherri\"\ntype Local=li§b.Label\nlet selected:lib.Mode=lib.Mode.Ready\nlet result:Local=lib.emit(selected)\n", "tools",
			"import \"./lib.cherri\" as tools\ntype Local=tools.Label\nlet selected:tools.Mode=tools.Mode.Ready\nlet result:Local=tools.emit(selected)\n", 5},
		{"enum_selection", "import \"./lib.cherri\"\nlet selected:lib.Mode=li§b.Mode.Ready\n", "Tools",
			"import \"./lib.cherri\" as Tools\nlet selected:Tools.Mode=Tools.Mode.Ready\n", 3},
		{"unicode_crlf_semicolon", "/* 🍒 שלום */ import \"./lib.cherri\" /* lib */;\r\nlet result=li§b /* lib */ . echo(\"lib literal\")\r\n// lib.echo\r\n", "ספריה",
			"/* 🍒 שלום */ import \"./lib.cherri\" as ספריה /* lib */;\r\nlet result=ספריה /* lib */ . echo(\"lib literal\")\r\n// lib.echo\r\n", 2},
		{"two_aliases_same_file", "import \"./lib.cherri\"\nimport \"./lib.cherri\" as other\nlet first=li§b.echo(\"x\")\nlet second=other.echo(\"y\")\n", "tools",
			"import \"./lib.cherri\" as tools\nimport \"./lib.cherri\" as other\nlet first=tools.echo(\"x\")\nlet second=other.echo(\"y\")\n", 2},
		{"default_nested_interpolation", "import \"./lib.cherri\"\nfunction local(value:lib.Label=lib.echo(\"x\"))->lib.Label{if true {return lib.echo(value)};return value}\nshow(f\"🍒 {li§b.echo(local())}\")\n", "tools",
			"import \"./lib.cherri\" as tools\nfunction local(value:tools.Label=tools.echo(\"x\"))->tools.Label{if true {return tools.echo(value)};return value}\nshow(f\"🍒 {tools.echo(local())}\")\n", 6},
		{"value_parameter_shadow", "import \"./lib.cherri\"\nfunction local(lib:Text)->Text{return lib.text}\nlet result=li§b.echo(local(\"x\"))\n", "tools",
			"import \"./lib.cherri\" as tools\nfunction local(lib:Text)->Text{return lib.text}\nlet result=tools.echo(local(\"x\"))\n", 2},
		{"static_type_namespace", "import \"./lib.cherri\"\nfunction local(lib:Text,value:li§b.Label)->lib.Label{return value}\nlet result=lib.echo(local(\"a\",value:\"b\"))\n", "tools",
			"import \"./lib.cherri\" as tools\nfunction local(lib:Text,value:tools.Label)->tools.Label{return value}\nlet result=tools.echo(local(\"a\",value:\"b\"))\n", 4},
		{"closed_block_loop_shadow", "import \"./lib.cherri\"\nif true {let lib=\"x\";text(lib)}\nfor lib in [\"y\"] {text(lib)}\nlet result=li§b.echo(\"z\")\n", "tools",
			"import \"./lib.cherri\" as tools\nif true {let lib=\"x\";text(lib)}\nfor lib in [\"y\"] {text(lib)}\nlet result=tools.echo(\"z\")\n", 2},
		{"same_name_no_insertion", "import \"./lib.cherri\"; // keep\nlet result=li§b.echo(\"x\")", "lib",
			"import \"./lib.cherri\"; // keep\nlet result=lib.echo(\"x\")", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nextModuleAliasPositive(t, tc.marked, tc.next, tc.expected, tc.count, nil)
		})
	}
	t.Run("unicode_basename", func(t *testing.T) {
		nextModuleAliasPositive(t, "import \"./ספריה.cherri\"\nlet value=ספר§יה.echo(\"🧪\")", "כלים",
			"import \"./ספריה.cherri\" as כלים\nlet value=כלים.echo(\"🧪\")", 2,
			map[string]string{"ספריה.cherri": nextModuleAliasLibrary})
	})
}

func TestNEXTModuleAliasRenameDependencyIdentity(t *testing.T) {
	for _, kind := range []string{"original_nil_file", "authenticated_optional_file", "foreign_program", "asymmetric_file", "wrong_root_content", "wrong_root_version", "changed_dependency_bytes", "changed_dependency_path", "changed_import_edge"} {
		t.Run(kind, func(t *testing.T) {
			s, uri, code, _, _, _ := nextModuleAliasFixture(t, "import \"./lib.cherri\" as §kit\nlet result=kit.echo(\"x\")", nil)
			s.mu.Lock()
			defer s.mu.Unlock()
			before, err := s.typeRenameSnapshotLocked(uri, 7, code)
			if err != nil {
				t.Fatal(err)
			}
			after, err := s.typeRenameSnapshotLocked(uri, 7, strings.ReplaceAll(code, "kit", "tools"))
			if err != nil {
				t.Fatal(err)
			}
			var selected *syntax.ImportDecl
			for _, declaration := range before.declarations {
				if imported, ok := declaration.(*syntax.ImportDecl); ok {
					selected = imported
				}
			}
			if selected == nil || before.ModuleGraph.Root.File != nil || after.ModuleGraph.Root.File != nil {
				t.Fatal("fixture no longer exercises the original resolver's nil root File contract")
			}
			var edits []TextEdit
			for offset := 0; offset < len(code); {
				index := strings.Index(code[offset:], "kit")
				if index < 0 {
					break
				}
				start := offset + index
				edits = append(edits, TextEdit{Span: before.File.SpanForOffsets(start, start+3), NewText: "tools"})
				offset = start + 3
			}
			switch kind {
			case "authenticated_optional_file":
				before.ModuleGraph.Root.File = before.File
				after.ModuleGraph.Root.File = after.File
			case "foreign_program":
				program := *after.Program
				after.ModuleGraph.Root.Program = &program
			case "asymmetric_file":
				after.ModuleGraph.Root.File = after.File
			case "wrong_root_content", "wrong_root_version":
				before.ModuleGraph.Root.File = before.File
				file := *after.File
				after.ModuleGraph.Root.File = &file
				if kind == "wrong_root_content" {
					file.Content += "\n// different"
				} else {
					file.Version++
				}
			case "changed_dependency_bytes", "changed_dependency_path":
				for _, dependency := range after.ModuleGraph.Root.Imports {
					if kind == "changed_dependency_bytes" {
						file := *dependency.File
						file.Content = strings.ReplaceAll(file.Content, "kit-wire", "new-wire")
						dependency.File = &file
					} else {
						dependency.Path += ".other"
					}
				}
			case "changed_import_edge":
				for declaration, dependency := range after.ModuleGraph.Root.Imports {
					other := *dependency
					other.Key += ".other"
					after.ModuleGraph.Root.Imports[declaration] = &other
				}
			}
			want := kind == "original_nil_file" || kind == "authenticated_optional_file"
			if got := moduleAliasDependenciesEqual(before, after, selected, "tools", edits); got != want {
				t.Fatalf("dependency source identity guard = %v, expected %v", got, want)
			}
		})
	}
}

type nextModuleAliasLabelWitness struct {
	Dispatch    string
	Scope       string
	OldName     string
	NewName     string
	Adapter     string
	Parameters  int
	Declaration source.Span
	Call        source.Span
	Selected    bool
}
type nextModuleAliasSourceLabels struct {
	Calls            map[string][]*nextModuleAliasLabelWitness
	Scopes           map[string]bool
	NativeReferences []source.Span
}
type nextModuleAliasLabelDelta struct {
	ActionIndex                   int
	OutputUUID                    string
	OldName                       string
	NewName                       string
	Dispatch                      string
	Scope                         string
	Adapter                       string
	Declaration                   source.Span
	SourceCall                    source.Span
	ReferencePaths                []string
	SerializedReferencesPermitted bool
	ExplicitNativeSourceSpans     []source.Span
}

// Use original AST pointers and the actual authorized defining module. A call's
// containing declaration is its original dispatcher scope; current-document
// calls never authenticate an equally spelled call in a dependency dispatcher.
func nextModuleAliasLabelWitnesses(s *Service, uri, code, newName string, edits []TextEdit) (*nextModuleAliasSourceLabels, error) {
	result := &nextModuleAliasSourceLabels{Calls: map[string][]*nextModuleAliasLabelWitness{}, Scopes: map[string]bool{}}
	oldName := ""
	for _, edit := range edits {
		if edit.Span.End.ByteOffset > edit.Span.Start.ByteOffset {
			name := code[edit.Span.Start.ByteOffset:edit.Span.End.ByteOffset]
			if oldName != "" && oldName != name {
				return nil, fmt.Errorf("different original qualifier spellings")
			}
			oldName = name
		}
	}
	if oldName == "" {
		return result, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	document := s.documents[uri]
	if document == nil {
		return nil, fmt.Errorf("missing original document")
	}
	snapshot, err := s.typeRenameSnapshotLocked(uri, document.Version, code)
	if err != nil {
		return nil, err
	}
	// Original lowerFString intentionally erases AttachmentToken.ExplicitNative
	// when constructing a serialized map. A native.ref can flow through bindings,
	// functions or imports before reaching that boundary. Without adding a new
	// taint analysis, any such original AST call disables every serialized-name
	// exception for this proof. Typed tokens and opaque/raw values stay exact.
	for _, module := range snapshot.ModuleGraph.Modules {
		nodes, err := typeRenameOriginalNodes(module.Program)
		if err != nil {
			return nil, err
		}
		for expression := range nodes.expressions {
			call, okay := expression.(*syntax.CallExpr)
			if !okay {
				continue
			}
			namespace, name, qualified := qualifiedModuleName(call.Callee)
			if qualified && namespace == "native" && name == "ref" {
				result.NativeReferences = append(result.NativeReferences, call.Span)
			}
		}
		for _, decl := range module.Program.Declarations {
			if function, okay := decl.(*syntax.FunctionDecl); okay {
				dispatch := function.Name
				if module != snapshot.ModuleGraph.Root {
					dispatch = "module:" + module.Key + "::" + function.Name
				}
				if result.Scopes[dispatch] {
					return nil, fmt.Errorf("ambiguous original dispatcher declaration")
				}
				result.Scopes[dispatch] = true
			}
		}
	}
	sort.Slice(result.NativeReferences, func(i, j int) bool {
		if result.NativeReferences[i].Document == result.NativeReferences[j].Document {
			return result.NativeReferences[i].Start.ByteOffset < result.NativeReferences[j].Start.ByteOffset
		}
		return result.NativeReferences[i].Document < result.NativeReferences[j].Document
	})
	for expression := range snapshot.expressions {
		call, okay := expression.(*syntax.CallExpr)
		if !okay {
			continue
		}
		value, analyzed := snapshot.Analyzer.ExprTypes()[call]
		alias, name, qualified := qualifiedModuleName(call.Callee)
		if !analyzed || !qualified {
			continue
		}
		function := importedFunction(snapshot.DocumentState, alias, name, call.Callee.NodeSpan().Start.ByteOffset)
		module, imported := importedModule(snapshot.DocumentState, alias, call.Callee.NodeSpan().Start.ByteOffset)
		if function == nil {
			continue
		} // Declared actions do not use this allocator.
		if !imported || module == nil || module.Program == nil || snapshot.Analyzer.ResolvedAction(call) != nil {
			return nil, fmt.Errorf("missing original function namespace")
		}
		owned := false
		for _, declaration := range module.Program.Declarations {
			owned = owned || declaration == function.function
		}
		if !owned {
			return nil, fmt.Errorf("function declaration does not belong to resolved source")
		}
		scope := "<root>"
		for _, declaration := range snapshot.declarations {
			span := declaration.NodeSpan()
			if span.Start.ByteOffset <= call.Span.Start.ByteOffset && call.Span.End.ByteOffset <= span.End.ByteOffset {
				local, okay := declaration.(*syntax.FunctionDecl)
				if !okay {
					return nil, fmt.Errorf("call belongs to a generated declaration template")
				}
				scope = local.Name
			}
		}
		adapter := "direct"
		if types.MayBeAbsent(value) {
			adapter = "optional"
		} else if annotation, okay := function.function.ReturnType.(*syntax.NamedTypeAnnotation); okay && (annotation.Name == "Number" || annotation.Name == "Int" || annotation.Name == "Float") {
			adapter = "number"
		}
		dispatch := "module:" + module.Key + "::" + function.function.Name
		selected := alias == oldName
		if selected {
			span, err := moduleAliasQualifierSpan(snapshot.File, call.Callee.NodeSpan(), alias)
			if err != nil {
				return nil, err
			}
			found := false
			for _, edit := range edits {
				found = found || edit.Span == span && edit.NewText == newName
			}
			if !found {
				return nil, fmt.Errorf("original function call has no exact selected qualifier edit")
			}
		}
		oldLabel, nextLabel := alias+"."+name+"Result", alias+"."+name+"Result"
		if selected {
			nextLabel = newName + "." + name + "Result"
		}
		witness := &nextModuleAliasLabelWitness{Dispatch: dispatch, Scope: scope, OldName: oldLabel, NewName: nextLabel, Adapter: adapter, Parameters: len(function.function.Parameters), Declaration: function.function.Span, Call: call.Span, Selected: selected}
		key := scope + "\x00" + dispatch
		result.Calls[key] = append(result.Calls[key], witness)
	}
	// The original function argument allocator evaluates authored arguments in
	// written order. End offsets give nested calls their original postorder.
	for _, calls := range result.Calls {
		sort.Slice(calls, func(i, j int) bool {
			if calls[i].Call.End.ByteOffset == calls[j].Call.End.ByteOffset {
				return calls[i].Call.Start.ByteOffset > calls[j].Call.Start.ByteOffset
			}
			return calls[i].Call.End.ByteOffset < calls[j].Call.End.ByteOffset
		})
	}
	return result, nil
}

func nextModuleAliasExactIf(node *ir.NativeActionNode, input *ir.AttachmentToken, code int, value any) bool {
	if node == nil || node.NodeID == "" || node.GroupingIdentifier == "" {
		return false
	}
	expected := &ir.NativeActionNode{NodeID: node.NodeID, AppleIdentifier: "is.workflow.actions.conditional", GroupingIdentifier: node.GroupingIdentifier,
		Parameters: backend.BuildIfStartTyped(node.GroupingIdentifier, input, code, value, nil, backend.OperandDefault, true)}
	return reflect.DeepEqual(node, expected)
}

// Recognize only the original function-dispatch envelope, using exact typed
// native nodes and existing backend parameter constructors. No alias is inferred
// from arbitrary text, raw actions or an unvalidated conditional branch.
func nextModuleAliasEmissionScopes(actions []*ir.NativeActionNode, source *nextModuleAliasSourceLabels) (map[int]string, error) {
	scopes := map[int]string{}
	if len(source.Calls) == 0 {
		return scopes, nil
	}
	main := -1
	for index, node := range actions {
		if nextModuleAliasExactIf(node, &ir.AttachmentToken{Type: "Variable", OutputName: "_cherri_is_fn"}, 4, "1") {
			if main != -1 {
				return nil, fmt.Errorf("ambiguous original dispatch root")
			}
			main = index
		}
	}
	if main < 0 || main+3 >= len(actions) {
		return nil, fmt.Errorf("missing original dispatch root")
	}
	root := actions[main]
	dict, name, args := actions[main+1], actions[main+2], actions[main+3]
	dictionary := &ir.NativeActionNode{NodeID: dict.NodeID, AppleIdentifier: "is.workflow.actions.detect.dictionary", OutputUUID: dict.NodeID,
		Parameters: map[string]any{"WFInput": &ir.AttachmentToken{Type: "ExtensionInput", OutputName: "ShortcutInput"}}}
	field := func(node *ir.NativeActionNode, key string) *ir.NativeActionNode {
		return &ir.NativeActionNode{NodeID: node.NodeID, AppleIdentifier: "is.workflow.actions.getvalueforkey", OutputUUID: node.NodeID,
			Parameters: map[string]any{"WFInput": &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: dict.OutputUUID}, "WFDictionaryKey": key, "WFGetDictionaryValueType": "Value"}}
	}
	if dict.NodeID == "" || name.NodeID == "" || args.NodeID == "" || !reflect.DeepEqual(dict, dictionary) || !reflect.DeepEqual(name, field(name, "function")) || !reflect.DeepEqual(args, field(args, "arguments")) {
		return nil, fmt.Errorf("unproved original dispatch source")
	}
	mainElse, mainEnd := -1, -1
	for index := main + 4; index < len(actions); index++ {
		node := actions[index]
		if node.GroupingIdentifier != root.GroupingIdentifier {
			continue
		}
		if node.ControlFlowMode == 1 && mainElse < 0 {
			mainElse = index
		} else if node.ControlFlowMode == 2 && mainElse >= 0 && mainEnd < 0 {
			mainEnd = index
		} else {
			return nil, fmt.Errorf("invalid original dispatch structure")
		}
	}
	if mainElse < 0 || mainEnd < 0 {
		return nil, fmt.Errorf("incomplete original dispatch structure")
	}
	expectedElse := &ir.NativeActionNode{NodeID: actions[mainElse].NodeID, AppleIdentifier: "is.workflow.actions.conditional", GroupingIdentifier: root.GroupingIdentifier, ControlFlowMode: 1, Parameters: backend.BuildIfElse(root.GroupingIdentifier)}
	expectedEnd := &ir.NativeActionNode{NodeID: actions[mainEnd].NodeID, AppleIdentifier: "is.workflow.actions.conditional", GroupingIdentifier: root.GroupingIdentifier, ControlFlowMode: 2, Parameters: backend.BuildIfEnd(root.GroupingIdentifier, "")}
	if !reflect.DeepEqual(actions[mainElse], expectedElse) || !reflect.DeepEqual(actions[mainEnd], expectedEnd) {
		return nil, fmt.Errorf("unproved original main branch")
	}
	seen := map[string]bool{}
	for index := main + 4; index < mainElse; {
		node := actions[index]
		if node.AppleIdentifier == "is.workflow.actions.exit" && index == mainElse-1 {
			index++
			continue
		}
		dispatch, okay := node.Parameters["WFConditionalActionString"].(string)
		if !okay || !source.Scopes[dispatch] || seen[dispatch] || !nextModuleAliasExactIf(node, &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: name.OutputUUID}, 4, dispatch) {
			return nil, fmt.Errorf("unproved original function branch")
		}
		last := -1
		for j := index + 1; j < mainElse; j++ {
			if actions[j].GroupingIdentifier == node.GroupingIdentifier {
				if actions[j].ControlFlowMode != 2 || last != -1 {
					return nil, fmt.Errorf("ambiguous original function branch end")
				}
				last = j
			}
		}
		if last < 0 {
			return nil, fmt.Errorf("missing original function branch end")
		}
		end := &ir.NativeActionNode{NodeID: actions[last].NodeID, AppleIdentifier: "is.workflow.actions.conditional", GroupingIdentifier: node.GroupingIdentifier, ControlFlowMode: 2, Parameters: backend.BuildIfEnd(node.GroupingIdentifier, "")}
		if !reflect.DeepEqual(actions[last], end) {
			return nil, fmt.Errorf("unproved original function end")
		}
		for j := index + 1; j < last; j++ {
			scopes[j] = dispatch
		}
		seen[dispatch] = true
		index = last + 1
	}
	if len(seen) != len(source.Scopes) {
		return nil, fmt.Errorf("original dispatcher declaration coverage differs")
	}
	for index := mainElse + 1; index < mainEnd; index++ {
		scopes[index] = "<root>"
	}
	return scopes, nil
}

func nextModuleAliasCopyValue(value any) any {
	switch value := value.(type) {
	case *ir.AttachmentToken:
		if value == nil {
			return value
		}
		copy := *value
		return &copy
	case *ir.RawPlistValue:
		if value == nil {
			return value
		}
		return &ir.RawPlistValue{Data: nextModuleAliasCopyValue(value.Data)}
	case ir.RawPlistValue:
		return ir.RawPlistValue{Data: nextModuleAliasCopyValue(value.Data)}
	case map[string]any:
		if value == nil {
			return value
		}
		copy := make(map[string]any, len(value))
		for key, item := range value {
			copy[key] = nextModuleAliasCopyValue(item)
		}
		return copy
	case []any:
		if value == nil {
			return value
		}
		copy := make([]any, len(value))
		for i, item := range value {
			copy[i] = nextModuleAliasCopyValue(item)
		}
		return copy
	default:
		return value
	}
}

func nextModuleAliasCopyWorkflow(workflow *ir.NativeWorkflow) *ir.NativeWorkflow {
	copy := *workflow
	copy.Actions = make([]*ir.NativeActionNode, len(workflow.Actions))
	for i, action := range workflow.Actions {
		node := *action
		node.Parameters = nextModuleAliasCopyValue(action.Parameters).(map[string]any)
		node.ExactRawEnvelope = nextModuleAliasCopyValue(action.ExactRawEnvelope).(map[string]any)
		copy.Actions[i] = &node
	}
	return &copy
}

func nextModuleAliasIsRaw(action *ir.NativeActionNode) bool {
	return action.ExactRawEnvelope != nil || action.ExactRawParameters || action.HasExactRawParameters
}

func nextModuleAliasPayloadPair(actions []*ir.NativeActionNode, index int, witness *nextModuleAliasLabelWitness) bool {
	if index < 1 {
		return false
	}
	run, payload := actions[index], actions[index-1]
	if nextModuleAliasIsRaw(run) || nextModuleAliasIsRaw(payload) || run.NodeID == "" || run.OutputUUID != run.NodeID ||
		payload.NodeID == "" || payload.OutputUUID != payload.NodeID || payload.AppleIdentifier != "is.workflow.actions.dictionary" ||
		payload.OutputName != "FunctionPayload" || payload.GroupingIdentifier != "" || payload.ControlFlowMode != 0 || len(payload.Parameters) != 1 ||
		run.AppleIdentifier != "is.workflow.actions.runworkflow" || run.GroupingIdentifier != "" || run.ControlFlowMode != 0 {
		return false
	}
	items, okay := payload.Parameters["WFItems"].(map[string]any)
	if !okay || items["_cherri_magic"] != "__cherri_fn_envelope_v2__" || items["cherri_functions"] != "1" || items["function"] != witness.Dispatch ||
		!reflect.DeepEqual(items["_cherri_caller_input"], &ir.AttachmentToken{Type: "Variable", OutputName: "_cherri_caller_input"}) {
		return false
	}
	arguments, okay := items["arguments"].([]any)
	if !okay || len(arguments) != witness.Parameters {
		return false
	}
	allowed := map[string]bool{"_cherri_magic": true, "cherri_functions": true, "function": true, "_cherri_caller_input": true, "arguments": true}
	for i := 0; i < witness.Parameters; i++ {
		has, arg := fmt.Sprintf("has_arg_%d", i), fmt.Sprintf("arg_%d", i)
		allowed[has] = true
		allowed[arg] = true
		if items[has] != "0" && items[has] != "1" {
			return false
		}
	}
	for key := range items {
		if !allowed[key] {
			return false
		}
	}
	if !reflect.DeepEqual(run.Parameters["WFInput"], &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: payload.OutputUUID, OutputName: "FunctionPayload"}) {
		return false
	}
	workflow, okay := run.Parameters["WFWorkflow"].(map[string]any)
	if !okay || workflow["isSelf"] != true {
		return false
	}
	if len(run.Parameters) == 2 && len(workflow) == 1 {
		return true
	}
	name, okay := workflow["workflowName"].(string)
	return okay && len(workflow) == 2 && len(run.Parameters) == 3 && run.Parameters["WFWorkflowName"] == name
}

// Authenticate the exact adapter emitted immediately after the original call.
// No source grammar, lowerer, serializer or native provider is replaced.
func nextModuleAliasAdapter(actions []*ir.NativeActionNode, index int, witness *nextModuleAliasLabelWitness) (int, error) {
	run := actions[index]
	if witness.Adapter == "direct" {
		return -1, nil
	}
	if witness.Adapter == "number" {
		if index+1 >= len(actions) {
			return -1, fmt.Errorf("missing original number adapter")
		}
		node := actions[index+1]
		expected := &ir.NativeActionNode{NodeID: node.NodeID, AppleIdentifier: "is.workflow.actions.detect.number",
			OutputUUID: node.NodeID, OutputName: witness.OldName,
			Parameters: map[string]any{"WFInput": &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: run.OutputUUID}}}
		if node.NodeID == "" || !reflect.DeepEqual(node, expected) {
			return -1, fmt.Errorf("unproved original number adapter")
		}
		return index + 1, nil
	}
	if witness.Adapter != "optional" || index+6 >= len(actions) {
		return -1, fmt.Errorf("missing original optional adapter")
	}
	presence, start, value, otherwise, nothing, end := actions[index+1], actions[index+2], actions[index+3], actions[index+4], actions[index+5], actions[index+6]
	group := start.GroupingIdentifier
	field := func(node *ir.NativeActionNode, key string) *ir.NativeActionNode {
		return &ir.NativeActionNode{NodeID: node.NodeID, AppleIdentifier: "is.workflow.actions.getvalueforkey", OutputUUID: node.NodeID,
			Parameters: map[string]any{"WFInput": &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: run.OutputUUID}, "WFDictionaryKey": key, "WFGetDictionaryValueType": "Value"}}
	}
	expected := []*ir.NativeActionNode{
		field(presence, "has_value"),
		{NodeID: start.NodeID, AppleIdentifier: "is.workflow.actions.conditional", GroupingIdentifier: group,
			Parameters: backend.BuildIfStartTyped(group, &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: presence.OutputUUID}, 4, "1", nil, backend.OperandDefault, true)},
		field(value, "value"),
		{NodeID: otherwise.NodeID, AppleIdentifier: "is.workflow.actions.conditional", GroupingIdentifier: group, ControlFlowMode: 1, Parameters: backend.BuildIfElse(group)},
		{NodeID: nothing.NodeID, AppleIdentifier: "is.workflow.actions.nothing"},
		{NodeID: end.NodeID, AppleIdentifier: "is.workflow.actions.conditional", OutputUUID: end.NodeID, OutputName: witness.OldName, GroupingIdentifier: group, ControlFlowMode: 2, Parameters: backend.BuildIfEnd(group, end.NodeID)},
	}
	if group == "" {
		return -1, fmt.Errorf("optional adapter has no original group")
	}
	for offset, node := range actions[index+1 : index+7] {
		if node.NodeID == "" || !reflect.DeepEqual(node, expected[offset]) {
			return -1, fmt.Errorf("unproved original optional adapter at offset %d", offset)
		}
	}
	return index + 6, nil
}

func nextModuleAliasPatchReferences(value any, path string, owners map[string]*nextModuleAliasLabelDelta, allowSerialized bool, depth int) (any, error) {
	if depth > 128 {
		return nil, fmt.Errorf("reference walk depth")
	}
	patchSerialized := func(value any, path string) any {
		if !allowSerialized {
			return value
		}
		body, okay := value.(map[string]any)
		if !okay || body["Type"] != "ActionOutput" {
			return value
		}
		id, okay := body["OutputUUID"].(string)
		if !okay {
			return value
		}
		owner := owners[id]
		if owner == nil || body["OutputName"] != owner.OldName {
			return value
		}
		copy := nextModuleAliasCopyValue(body).(map[string]any)
		copy["OutputName"] = owner.NewName
		owner.ReferencePaths = append(owner.ReferencePaths, path+"/OutputName")
		return copy
	}
	switch value := value.(type) {
	case *ir.RawPlistValue, ir.RawPlistValue:
		return value, nil // Explicit opaque native values are not generated references.
	case *ir.AttachmentToken:
		if value == nil {
			return value, nil
		}
		copy := *value
		if owner := owners[value.OutputUUID]; owner != nil && value.Type == "ActionOutput" && value.OutputName == owner.OldName && !value.ExplicitNative {
			copy.OutputName = owner.NewName
			owner.ReferencePaths = append(owner.ReferencePaths, path+"/outputName")
		}
		return &copy, nil
	case []any:
		if value == nil {
			return value, nil
		}
		copy := make([]any, len(value))
		for i, item := range value {
			var err error
			copy[i], err = nextModuleAliasPatchReferences(item, fmt.Sprintf("%s/%d", path, i), owners, allowSerialized, depth+1)
			if err != nil {
				return nil, err
			}
		}
		return copy, nil
	case map[string]any:
		if value == nil {
			return value, nil
		}
		copy := make(map[string]any, len(value))
		for key, item := range value {
			var err error
			copy[key], err = nextModuleAliasPatchReferences(item, path+"/"+key, owners, allowSerialized, depth+1)
			if err != nil {
				return nil, err
			}
		}
		if len(value) == 2 && value["WFSerializationType"] == "WFTextTokenAttachment" {
			copy["Value"] = patchSerialized(copy["Value"], path+"/Value")
		} else if len(value) == 2 && value["WFSerializationType"] == "WFTextTokenString" {
			if body, okay := copy["Value"].(map[string]any); okay && len(body) == 2 {
				if _, text := body["string"].(string); text {
					if attachments, okay := body["attachmentsByRange"].(map[string]any); okay {
						for key, attachment := range attachments {
							attachments[key] = patchSerialized(attachment, path+"/Value/attachmentsByRange/"+key)
						}
					}
				}
			}
		}
		return copy, nil
	default:
		return value, nil
	}
}

// Qualification-only expected-delta construction. The production API performs
// no extra lowering. Every original field remains under complete typed graph
// comparison; only authenticated allocator-owned names and their typed UUID
// references gain an explicit expected delta.
func nextModuleAliasExpectedWorkflow(s *Service, uri, code, newName string, edits []TextEdit, before, after *ir.NativeWorkflow) (*ir.NativeWorkflow, []*nextModuleAliasLabelDelta, error) {
	if before == nil || after == nil || len(before.Actions) != len(after.Actions) {
		return nil, nil, fmt.Errorf("workflow shape changed")
	}
	// Exact original equality needs no allocator exception.
	if reflect.DeepEqual(before, after) {
		return nextModuleAliasCopyWorkflow(before), nil, nil
	}
	witnessSet, err := nextModuleAliasLabelWitnesses(s, uri, code, newName, edits)
	if err != nil {
		return nil, nil, err
	}
	scopes, err := nextModuleAliasEmissionScopes(before.Actions, witnessSet)
	if err != nil {
		return nil, nil, err
	}
	expected := nextModuleAliasCopyWorkflow(before)
	owners := map[string]*nextModuleAliasLabelDelta{}
	counts := map[string]int{}
	allUUIDs := map[string]int{}
	for _, node := range before.Actions {
		if node.OutputUUID != "" {
			allUUIDs[node.OutputUUID]++
		}
	}
	var deltas []*nextModuleAliasLabelDelta
	add := func(index int, witness *nextModuleAliasLabelWitness) error {
		node := before.Actions[index]
		if node.OutputUUID == "" || allUUIDs[node.OutputUUID] != 1 || owners[node.OutputUUID] != nil {
			return fmt.Errorf("ambiguous generated output identity")
		}
		change := &nextModuleAliasLabelDelta{ActionIndex: index, OutputUUID: node.OutputUUID, OldName: witness.OldName, NewName: witness.NewName, Dispatch: witness.Dispatch, Scope: witness.Scope, Adapter: witness.Adapter, Declaration: witness.Declaration, SourceCall: witness.Call, SerializedReferencesPermitted: len(witnessSet.NativeReferences) == 0, ExplicitNativeSourceSpans: append([]source.Span(nil), witnessSet.NativeReferences...)}
		owners[node.OutputUUID] = change
		deltas = append(deltas, change)
		expected.Actions[index].OutputName = witness.NewName
		return nil
	}
	for index, node := range before.Actions {
		if node.AppleIdentifier != "is.workflow.actions.runworkflow" || nextModuleAliasIsRaw(node) || index == 0 {
			continue
		}
		items, okay := before.Actions[index-1].Parameters["WFItems"].(map[string]any)
		if !okay {
			continue
		}
		dispatch, okay := items["function"].(string)
		if !okay {
			continue
		}
		scope, known := scopes[index]
		if !known {
			continue
		}
		key := scope + "\x00" + dispatch
		calls := witnessSet.Calls[key]
		if len(calls) == 0 {
			continue
		} // An unchanged dependency or local callable.
		ordinal := counts[key]
		if ordinal >= len(calls) {
			return nil, nil, fmt.Errorf("more generated calls than original source identities")
		}
		witness := calls[ordinal]
		if !nextModuleAliasPayloadPair(before.Actions, index, witness) {
			return nil, nil, fmt.Errorf("unproved original function payload")
		}
		counts[key]++
		if !witness.Selected || node.OutputName != witness.OldName {
			continue
		} // Authored result names remain exact.
		if err := add(index, witness); err != nil {
			return nil, nil, err
		}
		adapter, err := nextModuleAliasAdapter(before.Actions, index, witness)
		if err != nil {
			return nil, nil, err
		}
		if adapter >= 0 {
			if err := add(adapter, witness); err != nil {
				return nil, nil, err
			}
		}
	}
	for key, calls := range witnessSet.Calls {
		if counts[key] != len(calls) {
			return nil, nil, fmt.Errorf("original source call emission coverage differs")
		}
	}
	for index, node := range expected.Actions {
		if nextModuleAliasIsRaw(node) {
			continue
		}
		value, err := nextModuleAliasPatchReferences(node.Parameters, fmt.Sprintf("/actions/%d/parameters", index), owners, len(witnessSet.NativeReferences) == 0, 0)
		if err != nil {
			return nil, nil, err
		}
		node.Parameters = value.(map[string]any)
	}
	for _, delta := range deltas {
		sort.Strings(delta.ReferencePaths)
	}
	return expected, deltas, nil
}

const nextModuleAliasReturnLibrary = "type Maybe=Text?\n" +
	"function echo(value:Text)->Text{return value}\n" +
	"function count(value:Number)->Number{return value}\n" +
	"function maybe(value:Text?)->Text?{return value}\n" +
	"function maybeNumber(value:Number?)->Number?{return value}\n" +
	"function aliasMaybe(value:Text?)->Maybe{return value}\n"

func TestNEXTModuleAliasRenameGeneratedResultAdapters(t *testing.T) {
	for _, tc := range []struct {
		name, marked, expected, adapter string
		count, owners                   int
	}{
		{"number_explicit", "import \"./lib.cherri\" as §kit\nshow(f\"n:{kit.count(4)}\")\n", "import \"./lib.cherri\" as tools\nshow(f\"n:{tools.count(4)}\")\n", "number", 2, 2},
		{"number_implicit", "import \"./lib.cherri\"\nshow(f\"n:{li§b.count(4)}\")\n", "import \"./lib.cherri\" as tools\nshow(f\"n:{tools.count(4)}\")\n", "number", 2, 2},
		{"optional_text_explicit", "import \"./lib.cherri\" as §kit\ngetVariable(kit.maybe(\"x\"))\n", "import \"./lib.cherri\" as tools\ngetVariable(tools.maybe(\"x\"))\n", "optional", 2, 2},
		{"optional_number_implicit", "import \"./lib.cherri\"\ngetVariable(li§b.maybeNumber(4))\n", "import \"./lib.cherri\" as tools\ngetVariable(tools.maybeNumber(4))\n", "optional", 2, 2},
		{"optional_alias_explicit", "import \"./lib.cherri\" as §kit\ngetVariable(kit.aliasMaybe(\"x\"))\n", "import \"./lib.cherri\" as tools\ngetVariable(tools.aliasMaybe(\"x\"))\n", "optional", 2, 2},
		{"explicit_number_binding", "import \"./lib.cherri\" as §kit\nlet saved=kit.count(4)\nshow(saved)\n", "import \"./lib.cherri\" as tools\nlet saved=tools.count(4)\nshow(saved)\n", "", 2, 0},
		{"explicit_optional_binding", "import \"./lib.cherri\" as §kit\nlet saved=kit.maybe(\"x\")\ngetVariable(saved)\n", "import \"./lib.cherri\" as tools\nlet saved=tools.maybe(\"x\")\ngetVariable(saved)\n", "", 2, 0},
		{"mixed_bound_and_generated", "import \"./lib.cherri\" as §kit\nlet saved=kit.count(4)\nshow(kit.count(saved))\n", "import \"./lib.cherri\" as tools\nlet saved=tools.count(4)\nshow(tools.count(saved))\n", "number", 3, 2},
		{"nested_same_dispatch", "import \"./lib.cherri\" as §kit\nshow(f\"{kit.echo(kit.echo(\"x\"))}\")\n", "import \"./lib.cherri\" as tools\nshow(f\"{tools.echo(tools.echo(\"x\"))}\")\n", "direct", 3, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pair := nextModuleAliasPositive(t, tc.marked, "tools", tc.expected, tc.count, map[string]string{"lib.cherri": nextModuleAliasReturnLibrary})
			if len(pair.Deltas) != tc.owners {
				t.Fatalf("actual generated output owners: %d != %d", len(pair.Deltas), tc.owners)
			}
			for _, delta := range pair.Deltas {
				if delta.Adapter != tc.adapter || string(delta.SourceCall.Document) != pair.URI || delta.SourceCall.Start.ByteOffset >= delta.SourceCall.End.ByteOffset {
					t.Fatalf("unbound source/adapter witness: %+v", delta)
				}
			}
			if tc.owners == 0 && !reflect.DeepEqual(pair.Before, pair.After) {
				t.Fatal("explicit authored binding names were normalized")
			}
			if tc.name == "number_explicit" || tc.name == "optional_text_explicit" {
				nextModuleAliasRejectAdapterMutations(t, pair)
			}
		})
	}
}

func TestNEXTModuleAliasRenameUnrelatedGeneratedSpelling(t *testing.T) {
	t.Run("raw_text_and_authored_name", func(t *testing.T) {
		before := "import \"./lib.cherri\" as §kit\nlet ordinary=\"kit.echoResult\"\nnative.action(\"is.workflow.actions.gettext\", parameters: native.plist({\"UUID\":\"11111111-1111-4111-8111-111111111111\",\"CustomOutputName\":\"kit.echoResult\",\"WFTextActionText\":\"kit.echoResult\"}))\nshow(f\"{kit.echo(ordinary)}\")\n"
		after := "import \"./lib.cherri\" as tools\nlet ordinary=\"kit.echoResult\"\nnative.action(\"is.workflow.actions.gettext\", parameters: native.plist({\"UUID\":\"11111111-1111-4111-8111-111111111111\",\"CustomOutputName\":\"kit.echoResult\",\"WFTextActionText\":\"kit.echoResult\"}))\nshow(f\"{tools.echo(ordinary)}\")\n"
		pair := nextModuleAliasPositive(t, before, "tools", after, 2, map[string]string{"lib.cherri": nextModuleAliasReturnLibrary})
		if len(pair.Deltas) != 1 {
			t.Fatalf("expected one genuine source-owned result, got %+v", pair.Deltas)
		}
		raw, literal := false, false
		for index, node := range pair.Before.Actions {
			if nextModuleAliasIsRaw(node) {
				raw = true
				if !reflect.DeepEqual(node, pair.After.Actions[index]) {
					t.Fatal("opaque native action changed")
				}
			}
			if node.AppleIdentifier == "is.workflow.actions.gettext" && node.Parameters["WFTextActionText"] == "kit.echoResult" {
				literal = true
				if !reflect.DeepEqual(node, pair.After.Actions[index]) {
					t.Fatal("equal-spelled authored literal changed")
				}
			}
		}
		if !raw || !literal {
			t.Fatal("fixture did not retain real raw action and authored literal")
		}
	})
	t.Run("dependency_call_same_alias_and_dispatch", func(t *testing.T) {
		files := map[string]string{"lib.cherri": nextModuleAliasReturnLibrary, "other.cherri": "import \"./lib.cherri\" as kit\nfunction relay(value:Text)->Text{return kit.echo(value)}\n"}
		pair := nextModuleAliasPositive(t,
			"import \"./lib.cherri\" as §kit\nimport \"./other.cherri\" as other\nshow(f\"{kit.echo(other.relay(\"x\"))}\")\n",
			"tools", "import \"./lib.cherri\" as tools\nimport \"./other.cherri\" as other\nshow(f\"{tools.echo(other.relay(\"x\"))}\")\n", 2, files)
		changed, unchanged := 0, 0
		for index, node := range pair.Before.Actions {
			if node.AppleIdentifier == "is.workflow.actions.runworkflow" && node.OutputName == "kit.echoResult" {
				if pair.After.Actions[index].OutputName == "tools.echoResult" {
					changed++
				} else if reflect.DeepEqual(node, pair.After.Actions[index]) {
					unchanged++
				} else {
					t.Fatal("unproved dependency result change")
				}
			}
		}
		if changed != 1 || unchanged != 1 {
			t.Fatalf("source/dependency allocator identities: %d/%d", changed, unchanged)
		}
		if len(pair.Deltas) != 1 || pair.Deltas[0].Scope != "<root>" {
			t.Fatal("dependency call authenticated by root source")
		}
	})
}

func nextModuleAliasCheckMutatedPair(t *testing.T, pair *nextModuleAliasQualifiedPair, before, after *ir.NativeWorkflow) {
	t.Helper()
	expected, deltas, err := nextModuleAliasExpectedWorkflow(pair.Service, pair.URI, pair.Source, pair.NewName, pair.Edits, before, after)
	nextModuleAliasRecord(t, "mutated-proof", map[string]any{"error": fmt.Sprint(err), "deltas": deltas, "equal": err == nil && reflect.DeepEqual(expected, after)})
	if err == nil && reflect.DeepEqual(expected, after) {
		t.Fatal("qualification proof accepted unrelated/malformed full graph delta")
	}
}

func TestNEXTModuleAliasRenameGeneratedNameProofRejectsMutations(t *testing.T) {
	pair := nextModuleAliasPositive(t, "import \"./lib.cherri\" as §kit\ntext(\"kit.echoResult\")\nshow(f\"{kit.echo(\"x\")}\")\n",
		"tools", "import \"./lib.cherri\" as tools\ntext(\"kit.echoResult\")\nshow(f\"{tools.echo(\"x\")}\")\n", 2, map[string]string{"lib.cherri": nextModuleAliasReturnLibrary})
	if len(pair.Deltas) != 1 {
		t.Fatal("missing original generated owner")
	}
	index := pair.Deltas[0].ActionIndex
	findText := func(w *ir.NativeWorkflow) int {
		for i, n := range w.Actions {
			if n.AppleIdentifier == "is.workflow.actions.gettext" && n.Parameters["WFTextActionText"] == "kit.echoResult" {
				return i
			}
		}
		t.Fatal("original equal-spelled literal missing")
		return -1
	}
	for _, tc := range []struct {
		name   string
		mutate func(*ir.NativeWorkflow, *ir.NativeWorkflow)
	}{
		{"wrong_generated_name", func(_, a *ir.NativeWorkflow) { a.Actions[index].OutputName = "unrelated" }},
		{"wrong_owner_uuid", func(_, a *ir.NativeWorkflow) { a.Actions[index].OutputUUID = "22222222-2222-4222-8222-222222222222" }},
		{"wrong_node_identity", func(_, a *ir.NativeWorkflow) { a.Actions[index].NodeID = "22222222-2222-4222-8222-222222222222" }},
		{"forged_payload_marker_both", func(b, a *ir.NativeWorkflow) {
			for _, w := range []*ir.NativeWorkflow{b, a} {
				w.Actions[index-1].Parameters["WFItems"].(map[string]any)["_cherri_magic"] = "not-the-original-envelope"
			}
		}},
		{"forged_dispatch_both", func(b, a *ir.NativeWorkflow) {
			for _, w := range []*ir.NativeWorkflow{b, a} {
				w.Actions[index-1].Parameters["WFItems"].(map[string]any)["function"] = "module:unrelated.cherri::echo"
			}
		}},
		{"duplicate_owner_uuid_both", func(b, a *ir.NativeWorkflow) {
			for _, w := range []*ir.NativeWorkflow{b, a} {
				w.Actions[findText(w)].OutputUUID = w.Actions[index].OutputUUID
			}
		}},
		{"unrelated_equal_spelled_literal", func(_, a *ir.NativeWorkflow) {
			a.Actions[findText(a)].Parameters["WFTextActionText"] = "tools.echoResult"
		}},
		{"unrelated_authored_output_name", func(b, a *ir.NativeWorkflow) {
			b.Actions[findText(b)].OutputName = "kit.echoResult"
			a.Actions[findText(a)].OutputName = "tools.echoResult"
		}},
		{"opaque_equal_spelled_payload", func(b, a *ir.NativeWorkflow) {
			b.Actions[findText(b)].Parameters["Opaque"] = &ir.RawPlistValue{Data: map[string]any{"OutputName": "kit.echoResult", "OutputUUID": b.Actions[index].OutputUUID, "Type": "ActionOutput"}}
			a.Actions[findText(a)].Parameters["Opaque"] = &ir.RawPlistValue{Data: map[string]any{"OutputName": "tools.echoResult", "OutputUUID": a.Actions[index].OutputUUID, "Type": "ActionOutput"}}
		}},
		{"explicit_native_reference", func(b, a *ir.NativeWorkflow) {
			b.Actions[findText(b)].Parameters["Explicit"] = &ir.AttachmentToken{ExplicitNative: true, Type: "ActionOutput", OutputUUID: b.Actions[index].OutputUUID, OutputName: "kit.echoResult"}
			a.Actions[findText(a)].Parameters["Explicit"] = &ir.AttachmentToken{ExplicitNative: true, Type: "ActionOutput", OutputUUID: a.Actions[index].OutputUUID, OutputName: "tools.echoResult"}
		}},
		{"unknown_reference_uuid", func(b, a *ir.NativeWorkflow) {
			b.Actions[findText(b)].Parameters["Ref"] = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: "unknown", OutputName: "kit.echoResult"}
			a.Actions[findText(a)].Parameters["Ref"] = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: "unknown", OutputName: "tools.echoResult"}
		}},
		{"incorrect_reference_old_name", func(b, a *ir.NativeWorkflow) {
			b.Actions[findText(b)].Parameters["Ref"] = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: b.Actions[index].OutputUUID, OutputName: "authored"}
			a.Actions[findText(a)].Parameters["Ref"] = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: a.Actions[index].OutputUUID, OutputName: "tools.echoResult"}
		}},
		{"unrelated_workflow_header", func(_, a *ir.NativeWorkflow) { a.Name = "unexpected" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := nextModuleAliasCopyWorkflow(pair.Before), nextModuleAliasCopyWorkflow(pair.After)
			tc.mutate(before, after)
			nextModuleAliasCheckMutatedPair(t, pair, before, after)
		})
	}
}

// Reuse the already produced actual Number/Optional pair above. These controls
// mutate only in-memory qualification copies; no fixture is compiled twice.
func nextModuleAliasRejectAdapterMutations(t *testing.T, pair *nextModuleAliasQualifiedPair) {
	t.Helper()
	if len(pair.Deltas) != 2 {
		t.Fatal("missing original run and adapter outputs")
	}
	run, output := pair.Deltas[0].ActionIndex, pair.Deltas[1].ActionIndex
	for _, tc := range []struct {
		name   string
		mutate func(*ir.NativeWorkflow)
	}{
		{"wrong_adapter_uuid", func(w *ir.NativeWorkflow) { w.Actions[output].OutputUUID = "wrong" }},
		{"extra_adapter_parameter", func(w *ir.NativeWorkflow) { w.Actions[output].Parameters["unexpected"] = true }},
		{"wrong_original_result_name", func(w *ir.NativeWorkflow) { w.Actions[output].OutputName = "authored-name" }},
		{"wrong_carrier_input", func(w *ir.NativeWorkflow) {
			w.Actions[run+1].Parameters["WFInput"] = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: "wrong"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := nextModuleAliasCopyWorkflow(pair.Before), nextModuleAliasCopyWorkflow(pair.After)
			tc.mutate(before)
			tc.mutate(after)
			nextModuleAliasCheckMutatedPair(t, pair, before, after)
		})
	}
}

// This fixture helper deliberately does not accept an expected graph exception.
// It retains the actual original before/after results so the conservative
// ambiguity controls below can require the qualification proof to refuse them.
func nextModuleAliasCarrierPair(t *testing.T, marked, expected string, files map[string]string) *nextModuleAliasQualifiedPair {
	t.Helper()
	s, uri, code, line, column, originals := nextModuleAliasFixture(t, marked, files)
	nextTypeRenameHealthy(t, s, uri)
	document := s.documents[uri]
	updated, edits, err := nextModuleAliasAPI(t, s).RenameModuleAlias(uri, 7, line, column, "tools")
	if err != nil || updated != expected || len(edits) < 2 || s.documents[uri] != document || document.File.Content != code || s.DocumentVersion(uri) != 7 {
		t.Fatalf("source proposal changed or failed: %q %+v %v", updated, edits, err)
	}
	reconstructed := code
	for i := len(edits) - 1; i >= 0; i-- {
		if err := p15EditorSpanError(code, uri, edits[i].Span); err != nil {
			t.Fatal(err)
		}
		reconstructed = reconstructed[:edits[i].Span.Start.ByteOffset] + edits[i].NewText + reconstructed[edits[i].Span.End.ByteOffset:]
	}
	if reconstructed != expected {
		t.Fatal("source edit reconstruction differs")
	}
	for path, text := range originals {
		b, err := os.ReadFile(path)
		if err != nil || string(b) != text {
			t.Fatal("dependency changed", path, err)
		}
	}
	before, after := nextModuleAliasWorkflow(t, s, uri, code), nextModuleAliasWorkflow(t, s, uri, updated)
	nextModuleAliasRecord(t, "proposed", map[string]any{"newName": "tools", "updated": updated, "expected": expected, "edits": edits})
	nextModuleAliasRecord(t, "before-workflow", before)
	nextModuleAliasRecord(t, "after-workflow", after)
	return &nextModuleAliasQualifiedPair{Service: s, URI: uri, Source: code, Updated: updated, NewName: "tools", Edits: edits, Before: before, After: after}
}

func nextModuleAliasSerializedOutput(t *testing.T, workflow *ir.NativeWorkflow, uuid, name string) map[string]any {
	t.Helper()
	var found []map[string]any
	var visit func(any)
	visit = func(value any) {
		switch value := value.(type) {
		case map[string]any:
			if value["Type"] == "ActionOutput" && value["OutputUUID"] == uuid && value["OutputName"] == name {
				found = append(found, value)
			}
			for _, child := range value {
				visit(child)
			}
		case []any:
			for _, child := range value {
				visit(child)
			}
		}
	}
	for _, node := range workflow.Actions {
		visit(node.Parameters)
	}
	if len(found) != 1 {
		t.Fatalf("expected one original serialized native reference, got %d", len(found))
	}
	return found[0]
}

func TestNEXTModuleAliasRenameExplicitSerializedOrigin(t *testing.T) {
	files := map[string]string{"lib.cherri": "function echo(value:Text)->Text{return value}\n"}
	// One original prefix probe supplies the actual generated owner UUID. The
	// final complete source pair below must independently retain that owner.
	s, uri, prefix, _, _, _ := nextModuleAliasFixture(t, "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")\n", files)
	nextModuleAliasRecord(t, "allocator-prefix-input", map[string]any{"uri": uri, "source": prefix, "dependencies": files, "scope": "Original lowerer UUID prefix probe; not a renamed workflow pair."})
	probe := nextModuleAliasWorkflow(t, s, uri, prefix)
	nextModuleAliasRecord(t, "allocator-prefix-original", probe)
	uuid := ""
	for _, node := range probe.Actions {
		if node.AppleIdentifier == "is.workflow.actions.runworkflow" && node.OutputName == "kit.echoResult" {
			if uuid != "" {
				t.Fatal("ambiguous prefix owner")
			}
			uuid = node.OutputUUID
		}
	}
	if uuid == "" {
		t.Fatal("original prefix produced no generated owner")
	}
	reference := fmt.Sprintf("native.ref(\"ActionOutput\", uuid:%q, outputName:\"kit.echoResult\")", uuid)
	marked := "import \"./lib.cherri\" as §kit\nkit.echo(\"x\")\nshow(f\"{" + reference + "}\")\n"
	expected := "import \"./lib.cherri\" as tools\ntools.echo(\"x\")\nshow(f\"{" + reference + "}\")\n"
	pair := nextModuleAliasPositive(t, marked, "tools", expected, 2, files)
	if len(pair.Deltas) != 1 || pair.Deltas[0].OutputUUID != uuid || pair.Deltas[0].SerializedReferencesPermitted || len(pair.Deltas[0].ExplicitNativeSourceSpans) != 1 {
		t.Fatalf("native origin did not disable serialized exceptions: %+v", pair.Deltas)
	}
	beforeRef := nextModuleAliasSerializedOutput(t, pair.Before, uuid, "kit.echoResult")
	afterRef := nextModuleAliasSerializedOutput(t, pair.After, uuid, "kit.echoResult")
	if !reflect.DeepEqual(beforeRef, afterRef) {
		t.Fatal("authored native f-string reference changed")
	}
	nextModuleAliasRecord(t, "explicit-serialized-reference", map[string]any{"uuid": uuid, "before": beforeRef, "after": afterRef, "source": reference})
	for _, tc := range []struct {
		name   string
		mutate func(*ir.NativeWorkflow, map[string]any)
	}{
		{"forged_serialized_name", func(_ *ir.NativeWorkflow, ref map[string]any) { ref["OutputName"] = "tools.echoResult" }},
		{"forged_serialized_uuid", func(_ *ir.NativeWorkflow, ref map[string]any) {
			ref["OutputUUID"] = "22222222-2222-4222-8222-222222222222"
		}},
		{"forged_serialized_type", func(_ *ir.NativeWorkflow, ref map[string]any) { ref["Type"] = "Variable" }},
		{"forged_workflow_header", func(w *ir.NativeWorkflow, _ map[string]any) { w.Name = "changed" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after := nextModuleAliasCopyWorkflow(pair.After)
			ref := nextModuleAliasSerializedOutput(t, after, uuid, "kit.echoResult")
			tc.mutate(after, ref)
			nextModuleAliasCheckMutatedPair(t, pair, nextModuleAliasCopyWorkflow(pair.Before), after)
		})
	}
}

func TestNEXTModuleAliasRenameSerializedAmbiguityRefusal(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		files      map[string]string
		dependency bool
	}{
		{"indirect_binding", "let explicit=native.ref(\"ActionOutput\", uuid:\"33333333-3333-4333-8333-333333333333\", outputName:\"authored\")\nshow(f\"{explicit}\")\nshow(f\"{kit.echo(\"x\")}\")\n",
			map[string]string{"lib.cherri": "function echo(value:Text)->Text{return value}\n"}, false},
		{"resolved_dependency", "show(f\"{kit.echo(\"x\")}\")\n",
			map[string]string{"lib.cherri": "function echo(value:Text)->Text{return value}\nfunction untouched()->Text{return f\"{native.ref(\"ActionOutput\", uuid:\"33333333-3333-4333-8333-333333333333\", outputName:\"authored\")}\"}\n"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			marked := "import \"./lib.cherri\" as §kit\n" + tc.body
			expected := "import \"./lib.cherri\" as tools\n" + strings.ReplaceAll(tc.body, "kit.echo(", "tools.echo(")
			pair := nextModuleAliasCarrierPair(t, marked, expected, tc.files)
			witness, err := nextModuleAliasLabelWitnesses(pair.Service, pair.URI, pair.Source, pair.NewName, pair.Edits)
			if err != nil || len(witness.NativeReferences) != 1 {
				t.Fatalf("missing original explicit reference source: %+v %v", witness, err)
			}
			if tc.dependency == (string(witness.NativeReferences[0].Document) == pair.URI) {
				t.Fatal("incorrect root/dependency reference origin")
			}
			graph, deltas, err := nextModuleAliasExpectedWorkflow(pair.Service, pair.URI, pair.Source, pair.NewName, pair.Edits, pair.Before, pair.After)
			nextModuleAliasRecord(t, "conservative-serialized-refusal", map[string]any{"explicitSource": witness.NativeReferences, "deltas": deltas, "error": fmt.Sprint(err), "fullGraphAccepted": err == nil && reflect.DeepEqual(graph, pair.After), "scope": "Oracle refuses ambiguous serialized exceptions; product API source proposal remains unchanged."})
			if err != nil {
				t.Fatal("unexpected structural proof error:", err)
			}
			if len(deltas) != 1 || deltas[0].SerializedReferencesPermitted || reflect.DeepEqual(graph, pair.After) {
				t.Fatal("ambiguous serialized generated/native carrier was normalized")
			}
		})
	}
}
