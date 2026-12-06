package service

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"
)

type finalReferenceMark struct {
	start, end  int
	name        string
	declaration bool
}

func finalReferenceSource(t *testing.T, marked string) (string, []finalReferenceMark, int) {
	t.Helper()
	var output strings.Builder
	var expected []finalReferenceMark
	var cursor = -1
	for len(marked) > 0 {
		if strings.HasPrefix(marked, "§") {
			if cursor >= 0 {
				t.Fatal("multiple cursors")
			}
			cursor = output.Len()
			marked = strings.TrimPrefix(marked, "§")
			continue
		}
		var opening, closing string
		var declaration bool
		if strings.HasPrefix(marked, "«") {
			opening, closing = "«", "»"
		}
		if strings.HasPrefix(marked, "‹") {
			opening, closing, declaration = "‹", "›", true
		}
		if opening != "" {
			marked = strings.TrimPrefix(marked, opening)
			var end = strings.Index(marked, closing)
			if end < 0 {
				t.Fatal("unclosed reference mark")
			}
			var name = marked[:end]
			if at := strings.Index(name, "§"); at >= 0 {
				if cursor >= 0 {
					t.Fatal("multiple cursors")
				}
				cursor = output.Len() + at
				name = strings.ReplaceAll(name, "§", "")
			}
			var start = output.Len()
			output.WriteString(name)
			expected = append(expected, finalReferenceMark{start, output.Len(), name, declaration})
			marked = marked[end+len(closing):]
			continue
		}
		output.WriteByte(marked[0])
		marked = marked[1:]
	}
	return output.String(), expected, cursor
}

func finalReferencePosition(code string, offset int) (int, int) {
	var prefix = code[:offset]
	return strings.Count(prefix, "\n") + 1, utf8.RuneCountInString(prefix[strings.LastIndex(prefix, "\n")+1:]) + 1
}

func finalReferenceCheck(t *testing.T, result SymbolReferencesResult, expected map[string][]finalReferenceMark, sources map[string]string, versions map[string]int, include bool) {
	t.Helper()
	var want []string
	var actual []string
	var used = make(map[string]bool)
	for uri, marks := range expected {
		for _, mark := range marks {
			if !include && mark.declaration {
				continue
			}
			want = append(want, fmt.Sprintf("%s:%d:%d:%s:%t", uri, mark.start, mark.end, mark.name, mark.declaration))
			used[uri] = true
		}
	}
	for _, location := range result.Locations {
		var code, ok = sources[location.URI]
		if !ok {
			t.Fatalf("unauthorized source: %+v", location)
		}
		if err := p15EditorSpanError(code, location.URI, location.Span); err != nil {
			t.Fatal(err)
		}
		if code[location.Span.Start.ByteOffset:location.Span.End.ByteOffset] != location.Name {
			t.Fatal("wrong name slice")
		}
		actual = append(actual, fmt.Sprintf("%s:%d:%d:%s:%t", location.URI, location.Span.Start.ByteOffset, location.Span.End.ByteOffset, location.Name, location.Declaration))
	}
	sort.Strings(want)
	sort.Strings(actual)
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("references:\nactual=%v\nwant=%v", actual, want)
	}
	if result.Coverage != "authorized-import-closure" || result.Version != 7 {
		t.Fatalf("missing coverage/version: %+v", result)
	}
	if len(result.Documents) != len(used) {
		t.Fatalf("snapshot count: %d want %d", len(result.Documents), len(used))
	}
	var seen = make(map[string]bool)
	for _, document := range result.Documents {
		if seen[document.URI] || !used[document.URI] {
			t.Fatal("duplicate/unused snapshot")
		}
		seen[document.URI] = true
		var text = sources[document.URI]
		if document.Text != text || document.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(text))) {
			t.Fatal("snapshot differs from source")
		}
		if version, open := versions[document.URI]; open {
			if document.Version == nil || *document.Version != version {
				t.Fatal("missing exact overlay version")
			}
		} else if document.Version != nil {
			t.Fatal("disk snapshot has invented version")
		}
	}
}

func finalReferenceFixture(t *testing.T, root string, dependencies map[string]string, include bool) {
	t.Helper()
	var directory = t.TempDir()
	var uri = (&url.URL{Scheme: "file", Path: filepath.Join(directory, "main.cherri")}).String()
	var code, marks, offset = finalReferenceSource(t, root)
	if offset < 0 {
		t.Fatal("missing root cursor")
	}
	var expected = map[string][]finalReferenceMark{uri: marks}
	var sources = map[string]string{uri: code}
	for name, marked := range dependencies {
		var text, marks, cursor = finalReferenceSource(t, marked)
		if cursor >= 0 {
			t.Fatal("dependency cursor not supported in fixture")
		}
		var path = filepath.Join(directory, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		var destination = (&url.URL{Scheme: "file", Path: path}).String()
		sources[destination], expected[destination] = text, marks
	}
	var service = NewService(nil)
	service.OpenDocument(uri, 7, code)
	nextTypeRenameHealthy(t, service, uri)
	var before = service.documents[uri]
	var line, column = finalReferencePosition(code, offset)
	var result, err = service.FindSymbolReferences(uri, 7, line, column, include)
	if err != nil {
		t.Fatal(err)
	}
	finalReferenceCheck(t, result, expected, sources, map[string]int{uri: 7}, include)
	if service.documents[uri] != before || service.DocumentVersion(uri) != 7 || before.File.Content != code {
		t.Fatal("references mutated document")
	}
	for destination, text := range sources {
		if destination == uri {
			continue
		}
		var parsed, _ = url.Parse(destination)
		var data, err = os.ReadFile(filepath.FromSlash(parsed.Path))
		if err != nil || string(data) != text {
			t.Fatal("references mutated disk")
		}
	}
}

func TestFINALReferencesLexical(t *testing.T) {
	for _, test := range []struct{ name, code string }{
		{"outer_shadow", "let ‹§value›=1\nfunction pick(value:Number)->Number{return value}\nlet other=«value»\nlet same=\"value\"\n// value\n"},
		{"parameter_labels", "function echo(‹§_value›:Text)->Text{return «_value»}\nlet result=echo(«value»:\"value\")\n"},
		{"function", "function ‹§echo›(value:Text)->Text{return value}\nlet result=«echo»(\"echo\")\n// echo\n"},
		{"initialization", "let ‹§value›=1\nif true {let value=«value»\nlet inside=value}\nlet outside=«value»\n"},
		{"assignment", "var ‹§value›=1\n«value»=2\nlet output=«value»\n"},
		{"unicode_crlf", "/* 👩‍💻e\u0301 שלום */ let ‹§שם›=\"שם\"\r\nlet result=«שם»\r\n"},
		{"type_value_namespace", "type ‹§Label›=Text\nlet Label=\"Label\"\nlet value:«Label»=Label\n"},
		{"type_chain", "type ‹§Label›=Text\ntype Box=List<«Label»>\nfunction echo(value:«Label»)->«Label»{return value}\n"},
		{"enum_domain", "enum ‹§Mode›{Ready=\"Mode\",Done=\"done\"}\nlet value:«Mode»=«Mode».Ready\n"},
		{"enum_member", "enum Mode{‹§Ready›=\"wire\",Done=\"wire\"}\nfunction pick(value:Mode=.«Ready»)->Text{return value}\nlet result=pick(Mode.«Ready»)\nlet other:Mode=.Done\n"},
		{"enum_shadow", "enum mode{‹§text›=\"wire\"}\nfunction pick(mode:Text)->Text{return mode.text}\nlet result:mode=mode.«text»\n"},
		{"enum_spacing", "enum mode{‹§Ready›=\"wire\"}\nlet result:mode=mode /* same Ready */ . «Ready»\n"},
		{"setup", "setup ‹§label›:Text{prompt:\"label\",default:\"x\"}\ntext(«label»)\n"},
		{"unused_without_declaration", "let ‹§value›=1\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			finalReferenceFixture(t, test.code, nil, test.name != "unused_without_declaration")
		})
	}
}

func TestFINALReferencesAuthorizedModules(t *testing.T) {
	for _, test := range []struct {
		name, root string
		files      map[string]string
	}{
		{"function_and_nested_dependency",
			"import \"./lib.cherri\" as kit\nimport \"./second.cherri\" as other\nlet a=kit.«§echo»(\"a\")\nlet b=other.wrap(\"b\")\n",
			map[string]string{
				"lib.cherri":       "function ‹echo›(value:Text)->Text{return value}\n",
				"second.cherri":    "import \"./lib.cherri\" as own\nfunction wrap(value:Text)->Text{return own.«echo»(value)}\n",
				"unrelated.cherri": "import \"./lib.cherri\" as kit\nlet value=kit.echo(\"not in closure\")\n",
			}},
		{"parameter_across_callers",
			"import \"./lib.cherri\" as kit\nlet result=kit.echo(«§value»:\"a\")\n",
			map[string]string{"lib.cherri": "function echo(‹_value›:Text)->Text{return «_value»}\n"}},
		{"type_with_value_shadow",
			"import \"./lib.cherri\" as kit\nfunction echo(kit:Text,value:kit.«§Label»)->kit.«Label»{return value}\n",
			map[string]string{"lib.cherri": "type ‹Label›=Text\nfunction echo(value:«Label»)->«Label»{return value}\n"}},
		{"same_named_enum_owners",
			"import \"./lib.cherri\" as kit\nenum Mode{Ready=\"local\"}\nlet local:Mode=.Ready\nlet foreign:kit.Mode=kit.Mode.«§Ready»\nlet output=kit.pick(.«Ready»)\n",
			map[string]string{"lib.cherri": "enum Mode{‹Ready›=\"foreign\",Done=\"other\"}\nfunction pick(value:Mode=.«Ready»)->Text{return value}\n"}},
		{"module_alias_not_members",
			"import \"./lib.cherri\" as ‹§kit›\nlet output:«kit».Label=«kit».echo(\"x\")\nlet selected:«kit».Mode=«kit».Mode.Ready\nfunction pick(kit:Text)->Text{return kit.text}\n",
			map[string]string{"lib.cherri": nextModuleAliasLibrary}},
		{"implicit_alias_has_no_declaration",
			"import \"./lib.cherri\"\nlet result=«§lib».echo(\"x\")\n",
			map[string]string{"lib.cherri": nextModuleAliasLibrary}},
		{"declared_action",
			"import \"./lib.cherri\" as kit\nlet result=kit.«§emit»(.Ready)\n",
			map[string]string{"lib.cherri": "enum Mode{Ready=\"wire\"}\naction ‹emit›(value:Mode=.Ready)->Text{identifier:\"is.workflow.actions.gettext\"\nbindings:{value:{key:\"WFTextActionText\",codec:\"text\"}}}\n"}},
	} {
		t.Run(test.name, func(t *testing.T) { finalReferenceFixture(t, test.root, test.files, true) })
	}
}

func TestFINALReferencesSnapshotInvalidation(t *testing.T) {
	var directory = t.TempDir()
	var path = filepath.Join(directory, "lib.cherri")
	var uri = (&url.URL{Scheme: "file", Path: filepath.Join(directory, "main.cherri")}).String()
	var dependency = (&url.URL{Scheme: "file", Path: path}).String()
	var original = "function echo(value:Text)->Text{return value}\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	var code = "import \"./lib.cherri\" as kit\nlet result=kit.echo(\"x\")\n"
	var service = NewService(nil)
	service.OpenDocument(uri, 7, code)
	var line, column = finalReferencePosition(code, strings.Index(code, "echo"))
	var initial, err = service.FindSymbolReferences(uri, 7, line, column, true)
	if err != nil || len(initial.Locations) != 2 {
		t.Fatalf("initial %v %+v", err, initial)
	}
	var overlay = "// overlay 🍒\n" + original
	service.OpenDocument(dependency, 13, overlay)
	changed, err := service.FindSymbolReferences(uri, 7, line, column, true)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, document := range changed.Documents {
		if document.URI == dependency {
			found = true
			if document.Version == nil || *document.Version != 13 || document.Text != overlay {
				t.Fatal("ignored live overlay")
			}
		}
	}
	if !found {
		t.Fatal("missing overlay snapshot")
	}
	for _, location := range changed.Locations {
		if location.URI == dependency && location.Span.Start.Line != 2 {
			t.Fatal("stale overlay range")
		}
	}
	service.CloseDocument(dependency)
	var disk = "// changed disk\n// exact source\n" + original
	if err := os.WriteFile(path, []byte(disk), 0600); err != nil {
		t.Fatal(err)
	}
	refreshed, err := service.FindSymbolReferences(uri, 7, line, column, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, location := range refreshed.Locations {
		if location.URI == dependency && location.Span.Start.Line != 3 {
			t.Fatal("stale disk range")
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if result, err := service.FindSymbolReferences(uri, 7, line, column, true); err == nil || len(result.Locations) != 0 {
		t.Fatal("deleted dependency revived cached refs")
	}
	if initial.Documents[0].Text == disk {
		t.Fatal("old immutable result changed")
	}
}

func TestFINALReferencesRefusals(t *testing.T) {
	for _, test := range []struct{ name, code string }{
		{"comment", "let value=1\n// §value\n"},
		{"literal", "let value=\"§value\"\n"},
		{"builtin", "§text(\"hello\")\n"},
		{"primitive", "let value:§Text=\"x\"\n"},
		{"record_property", "let record={value:\"x\"}\nlet output=record.§value\n"},
		{"unknown", "let value=§missing\n"},
		{"parse_error", "let §value=\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var code, line, column = nextTypeRenameCursor(t, test.code)
			var service = NewService(nil)
			const uri = "untitled:references"
			service.OpenDocument(uri, 7, code)
			if result, err := service.FindSymbolReferences(uri, 7, line, column, true); err == nil || len(result.Locations) != 0 {
				t.Fatalf("unsafe partial success %+v error=%v", result, err)
			}
		})
	}
	var service = NewService(nil)
	const uri = "untitled:references"
	service.OpenDocument(uri, 7, "let value=1\n")
	for _, input := range [][3]int{{6, 1, 5}, {7, 0, 5}, {7, 99, 1}, {7, 1, 99}, {7, 1, 0}} {
		if result, err := service.FindSymbolReferences(uri, input[0], input[1], input[2], true); err == nil || len(result.Locations) != 0 {
			t.Fatalf("invalid position/version accepted %+v", input)
		}
	}
	service.CloseDocument(uri)
	if _, err := service.FindSymbolReferences(uri, 7, 1, 5, true); err == nil {
		t.Fatal("closed document accepted")
	}
}

func TestFINALReferencesActionParameters(t *testing.T) {
	finalReferenceFixture(t,
		"import \"./lib.cherri\" as kit\nlet result=kit.emit(«§value»:.Ready)\n",
		map[string]string{"lib.cherri": "enum Mode{Ready=\"wire\"}\naction emit(‹value›:Mode=.Ready)->Text{identifier:\"is.workflow.actions.gettext\"\nbindings:{value:{key:\"WFTextActionText\",codec:\"text\"}}}\n"}, true)
}

func TestFINALReferencesOriginalSourceAuthorization(t *testing.T) {
	t.Run("migrated_not_original", func(t *testing.T) {
		var service, uri, _, line, column, _ = nextModuleAliasFixture(t,
			"import \"./lib.cherri\" as kit\nkit.§echo(\"x\")",
			map[string]string{"lib.cherri": "function echo(text _value) {\n output(@_value)\n}\n"})
		var migrated bool
		for _, module := range service.documents[uri].ModuleGraph.Modules {
			migrated = migrated || module.Migrated
		}
		if !migrated {
			t.Fatal("fixture was not actually migrated")
		}
		if result, err := service.FindSymbolReferences(uri, 7, line, column, true); err == nil || len(result.Locations) != 0 {
			t.Fatal("migrated coordinates claimed as original source")
		}
	})
	t.Run("symlink_and_outside_overlay", func(t *testing.T) {
		var directory = t.TempDir()
		var outside = filepath.Join(t.TempDir(), "outside.cherri")
		var dependency = filepath.Join(directory, "lib.cherri")
		const library = "function echo(value:Text)->Text{return value}\n"
		if err := os.WriteFile(outside, []byte(library), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, dependency); err != nil {
			t.Fatal(err)
		}
		var uri = (&url.URL{Scheme: "file", Path: filepath.Join(directory, "main.cherri")}).String()
		const code = "import \"./lib.cherri\" as kit\nlet result=kit.echo(\"x\")\n"
		var service = NewService(nil)
		service.OpenDocument(uri, 7, code)
		var line, column = finalReferencePosition(code, strings.Index(code, "echo"))
		if result, err := service.FindSymbolReferences(uri, 7, line, column, true); err == nil || len(result.Locations) != 0 {
			t.Fatal("outside symlink authorized references")
		}
		service.OpenDocument((&url.URL{Scheme: "file", Path: outside}).String(), 3, library)
		if result, err := service.FindSymbolReferences(uri, 7, line, column, true); err == nil || len(result.Locations) != 0 {
			t.Fatal("unrelated overlay conferred source authority")
		}
		var insideURI = (&url.URL{Scheme: "file", Path: dependency}).String()
		service.OpenDocument(insideURI, 4, library)
		var result, err = service.FindSymbolReferences(uri, 7, line, column, true)
		if err != nil || len(result.Locations) != 2 {
			t.Fatalf("authorized in-root overlay should precede disk: %v", err)
		}
	})
	for _, test := range []struct{ name, marked string }{
		{"builtin_member", "import web\nweb.§url(\"https://example.com\")"},
		{"builtin_alias", "import web as net\n§net.url(\"https://example.com\")"},
		{"unused_copy", "copy snippet {let value=\"x\"\ntext(§value)}\ntext(\"x\")"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var code, line, column = nextTypeRenameCursor(t, test.marked)
			var service = NewService(nil)
			const uri = "untitled:reference-original"
			service.OpenDocument(uri, 7, code)
			if result, err := service.FindSymbolReferences(uri, 7, line, column, true); err == nil || len(result.Locations) != 0 {
				t.Fatalf("unproven/builtin reference accepted: %+v", result)
			}
		})
	}
}
