package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/ir"
	"github.com/electrikmilk/cherri/internal/language/lower"
)

type nextTypeRenameAPI interface {
	RenameTypeSymbol(string, int, int, int, string) (string, []TextEdit, error)
}

func nextTypeRenamer(t *testing.T, s *Service) nextTypeRenameAPI {
	t.Helper()
	var api, ok = any(s).(nextTypeRenameAPI)
	if !ok {
		t.Fatal("explicit current-document type/enum rename API is absent")
	}
	return api
}

func nextTypeRenameCursor(t *testing.T, marked string) (string, int, int) {
	t.Helper()
	if strings.Count(marked, "§") != 1 {
		t.Fatal("fixture requires one source cursor")
	}
	var offset = strings.Index(marked, "§")
	var prefix = marked[:offset]
	return prefix + marked[offset+len("§"):], strings.Count(prefix, "\n") + 1,
		utf8.RuneCountInString(prefix[strings.LastIndex(prefix, "\n")+1:]) + 1
}

func nextTypeRenameRecord(t *testing.T, name string, value any) {
	t.Helper()
	var root = os.Getenv("CHERRI_NEXT_TYPE_RENAME_EVIDENCE")
	if root == "" {
		return
	}
	var dir = filepath.Join(root, strings.ReplaceAll(t.Name(), "/", "__"))
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	var data, err = json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func nextTypeRenameHealthy(t *testing.T, s *Service, uri string) {
	t.Helper()
	var diagnostics, _ = s.Analyze(uri)
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == analysis.SeverityError {
			t.Fatalf("original production analysis rejected fixture: %+v", diagnostics)
		}
	}
}

func nextTypeRenameWorkflow(t *testing.T, source string) *ir.NativeWorkflow {
	t.Helper()
	var s = NewService(nil)
	var uri = "file:///type-rename-proof.cherri"
	s.OpenDocument(uri, 1, source)
	nextTypeRenameHealthy(t, s, uri)
	var doc = s.documents[uri]
	var compiler = lower.NewLowerer(s.registry)
	compiler.SetExprTypes(doc.Analyzer.ExprTypes())
	compiler.SetTypeAnnotations(doc.Analyzer.TypeAnnotations())
	compiler.SetEnumValues(doc.Analyzer.EnumValues())
	var ordinal int
	compiler.SetUUIDGenerator(func() string {
		ordinal++
		return fmt.Sprintf("00000000-0000-4000-8000-%012d", ordinal)
	})
	var workflow, err = compiler.LowerProgram(doc.Program)
	if err != nil {
		t.Fatalf("original production lowerer: %v", err)
	}
	return workflow
}

func nextTypeRenamePositive(t *testing.T, marked, newName, expected string, count int) {
	t.Helper()
	var source, line, column = nextTypeRenameCursor(t, marked)
	var s = NewService(nil)
	var uri = "file:///type-rename-current.cherri"
	s.OpenDocument(uri, 7, source)
	nextTypeRenameHealthy(t, s, uri)
	var original = s.documents[uri]
	nextTypeRenameRecord(t, "input", map[string]any{"source": source, "line": line, "runeColumn": column, "version": 7, "newName": newName, "expected": expected})
	var updated, edits, err = nextTypeRenamer(t, s).RenameTypeSymbol(uri, 7, line, column, newName)
	if err != nil {
		t.Fatal(err)
	}
	if updated != expected || len(edits) != count {
		t.Fatalf("exact source or occurrence mismatch:\nupdated=%q\nexpected=%q\nedits=%+v", updated, expected, edits)
	}
	var reconstructed = source
	for index := len(edits) - 1; index >= 0; index-- {
		var edit = edits[index]
		if err := p15EditorSpanError(source, uri, edit.Span); err != nil {
			t.Fatal(err)
		}
		if edit.NewText != newName || index > 0 && edits[index-1].Span.End.ByteOffset > edit.Span.Start.ByteOffset {
			t.Fatalf("invalid or overlapping original edits: %+v", edits)
		}
		reconstructed = reconstructed[:edit.Span.Start.ByteOffset] + edit.NewText + reconstructed[edit.Span.End.ByteOffset:]
	}
	if reconstructed != expected || s.documents[uri] != original || original.File.Content != source || s.DocumentVersion(uri) != 7 {
		t.Fatal("rename mutated current document or did not preserve the exact source splice")
	}
	var before = nextTypeRenameWorkflow(t, source)
	var after = nextTypeRenameWorkflow(t, updated)
	nextTypeRenameRecord(t, "result", map[string]any{"updated": updated, "edits": edits, "beforeWorkflow": before, "afterWorkflow": after})
	if !reflect.DeepEqual(before, after) {
		t.Fatal("full original lowered workflow changed after type-only rename")
	}
	if text, oldEdits, oldErr := s.Rename(uri, line, column, newName); oldErr == nil || text != "" || len(oldEdits) != 0 {
		t.Fatal("existing Rename unexpectedly acquired type/enum capability")
	}
}

func TestNEXTTypeRenameAlias(t *testing.T) {
	for _, tc := range []struct {
		name, marked, next, expected string
		count                        int
	}{
		{"declaration", "type §Label=Text\nlet value:Label=\"Label\"\ntext(value)\n// Label\n", "Title",
			"type Title=Text\nlet value:Title=\"Label\"\ntext(value)\n// Label\n", 2},
		{"use_and_forward_chain", "type Label=Later\ntype Later=Text\ntype Box=List<Label>\nfunction echo(value:La§bel)->Label{return value}\nlet output:Label=echo(\"x\")\n", "Title",
			"type Title=Later\ntype Later=Text\ntype Box=List<Title>\nfunction echo(value:Title)->Title{return value}\nlet output:Title=echo(\"x\")\n", 5},
		{"unicode_crlf_value_namespace", "// 🍒 שלום\r\ntype §כותרת=Text\r\nlet כותרת=\"literal כותרת\"\r\nlet result:כותרת=כותרת\r\n", "תווית",
			"// 🍒 שלום\r\ntype תווית=Text\r\nlet כותרת=\"literal כותרת\"\r\nlet result:תווית=כותרת\r\n", 2},
		{"setup", "type §Label=Text\nsetup label:Label {prompt:\"Label\", default:\"x\"}\ntext(label)", "Title",
			"type Title=Text\nsetup label:Title {prompt:\"Label\", default:\"x\"}\ntext(label)", 2},
	} {
		t.Run(tc.name, func(t *testing.T) { nextTypeRenamePositive(t, tc.marked, tc.next, tc.expected, tc.count) })
	}
}

func TestNEXTTypeRenameEnum(t *testing.T) {
	for _, tc := range []struct {
		name, marked, next, expected string
		count                        int
	}{
		{"declaration", "enum §Mode { Ready=\"Mode\", Done=\"done\" }\nlet selected:Mode=Mode.Ready\ntext(selected)\n", "Choice",
			"enum Choice { Ready=\"Mode\", Done=\"done\" }\nlet selected:Choice=Choice.Ready\ntext(selected)\n", 3},
		{"qualifier", "enum Mode { Ready=\"yes\", Done=\"no\" }\nlet selected:Mode=Mo§de.Ready\n", "Choice",
			"enum Choice { Ready=\"yes\", Done=\"no\" }\nlet selected:Choice=Choice.Ready\n", 3},
		{"contextual_members", "enum §Mode { Ready=\"yes\", Done=\"no\" }\nfunction pick(value:Mode=.Ready)->Text{return value}\nlet selected:Mode=pick(.Done)\n", "Choice",
			"enum Choice { Ready=\"yes\", Done=\"no\" }\nfunction pick(value:Choice=.Ready)->Text{return value}\nlet selected:Choice=pick(.Done)\n", 3},
		{"lowercase_to_uppercase", "enum §mode { Ready=\"ok\" }\nlet selected:mode=mode.Ready\n", "Mode",
			"enum Mode { Ready=\"ok\" }\nlet selected:Mode=Mode.Ready\n", 3},
	} {
		t.Run(tc.name, func(t *testing.T) { nextTypeRenamePositive(t, tc.marked, tc.next, tc.expected, tc.count) })
	}
}

func nextTypeRenameRefused(t *testing.T, s *Service, uri string, version, line, column int, name string) {
	t.Helper()
	var before = s.documents[uri]
	var updated, edits, err = nextTypeRenamer(t, s).RenameTypeSymbol(uri, version, line, column, name)
	nextTypeRenameRecord(t, "rejected", map[string]any{"updated": updated, "edits": edits, "error": fmt.Sprint(err)})
	if err == nil || updated != "" || len(edits) != 0 || s.documents[uri] != before {
		t.Fatalf("invalid rename was not atomic: %q %+v %v", updated, edits, err)
	}
}

func TestNEXTTypeRenameBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, marked, next string }{
		{"alias_collision", "type §Label=Text\ntype Title=Text\nlet value:Label=\"x\"", "Title"},
		{"enum_collision", "enum §Mode{One=\"one\"}\nenum Choice{One=\"one\"}\nlet v:Mode=.One", "Choice"},
		{"alias_to_enum", "type §Label=Text\nenum Choice{One=\"one\"}\nlet value:Label=\"x\"", "Choice"},
		{"enum_to_alias", "enum §Mode{One=\"one\"}\ntype Label=Text\nlet v:Mode=.One", "Label"},
		{"value_capture", "enum §Mode{One=\"one\"}\nfunction f(Choice:Text)->Text{return Choice}\nlet v:Mode=.One", "Choice"},
		{"function_collision", "type §Label=Text\nfunction Title()->Text{return \"x\"}\nlet value:Label=\"x\"", "Title"},
		{"primitive", "type §Label=Text\nlet value:Label=\"x\"", "Text"},
		{"generic", "type §Label=Text\nlet value:Label=\"x\"", "List"},
		{"action", "type §Label=Text\nlet value:Label=\"x\"", "show"},
		{"keyword", "type §Label=Text\nlet value:Label=\"x\"", "if"},
		{"parser_keyword", "type §Label=Text\nlet value:Label=\"x\"", "copy"},
		{"invalid_identifier", "type §Label=Text\nlet value:Label=\"x\"", "bad.name"},
		{"empty_identifier", "type §Label=Text\nlet value:Label=\"x\"", ""},
		{"member_readonly", "enum Mode{Re§ady=\"wire\"}\nlet v:Mode=.Ready", "Choice"},
		{"member_use_readonly", "enum Mode{Ready=\"wire\"}\nlet v:Mode=Mode.Re§ady", "Choice"},
		{"raw_value_readonly", "enum Mode{Ready=\"Mo§de\"}\nlet v:Mode=.Ready", "Choice"},
		{"literal_readonly", "type Label=Text\nlet value:Label=\"La§bel\"", "Title"},
		{"comment_readonly", "type Label=Text\n// La§bel\nlet value:Label=\"x\"", "Title"},
		{"value_name_readonly", "type Label=Text\nlet Label=\"x\"\ntext(La§bel)", "Title"},
		{"unresolved_type", "type §Label=Missing\nlet value:Label=\"x\"", "Title"},
		{"unresolved_other_type", "type §Label=Text\nfunction f(value:Missing)->Text{return \"x\"}\nlet value:Label=\"x\"", "Title"},
		{"parse_error", "type §Label=Text\nlet value:Label=", "Title"},
		{"duplicate_alias", "type §Label=Text\ntype Label=Text\nlet value:Label=\"x\"", "Title"},
		{"ambiguous_alias_enum", "type §Mode=Text\nenum Mode{One=\"one\"}\nlet value:Mode=\"one\"", "Choice"},
		{"unanalysed_copy_type", "type §Label=Text\ncopy snippet {let copied:Label=\"x\"}\ntext(\"x\")", "Title"},
		{"unanalysed_copy_enum", "enum §Mode{One=\"one\"}\ncopy snippet {text(Mode.One)}\ntext(\"x\")", "Choice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var code, line, column = nextTypeRenameCursor(t, tc.marked)
			var s = NewService(nil)
			var uri = "file:///type-rename-boundary.cherri"
			s.OpenDocument(uri, 3, code)
			nextTypeRenameRecord(t, "input", map[string]any{"source": code, "line": line, "runeColumn": column, "newName": tc.next})
			nextTypeRenameRefused(t, s, uri, 3, line, column, tc.next)
		})
	}
}

func TestNEXTTypeRenameContainersAndShadows(t *testing.T) {
	t.Run("all_type_slots", func(t *testing.T) {
		nextTypeRenamePositive(t,
			"type §Label=Text\ntype Shape={Label:Label,list:List<Label>,map:Map<Label,Number>,choice:Label|Number,maybe:Label?}\nfunction visit(value:Shape)->Label {let nested:Label=\"x\";return nested}\ntext(\"Label\")\n",
			"Title",
			"type Title=Text\ntype Shape={Label:Title,list:List<Title>,map:Map<Title,Number>,choice:Title|Number,maybe:Title?}\nfunction visit(value:Shape)->Title {let nested:Title=\"x\";return nested}\ntext(\"Label\")\n", 8)
	})
	t.Run("enum_value_shadow", func(t *testing.T) {
		nextTypeRenamePositive(t,
			"enum §mode { text=\"wire\" }\nfunction f(mode:Text)->Text{return mode.text}\nlet selected:mode=mode.text\nlet shadow=f(\"literal\")\n",
			"Choice",
			"enum Choice { text=\"wire\" }\nfunction f(mode:Text)->Text{return mode.text}\nlet selected:Choice=Choice.text\nlet shadow=f(\"literal\")\n", 3)
	})
	t.Run("nested_controls", func(t *testing.T) {
		nextTypeRenamePositive(t,
			"type §Label=Text\nif true {let inner:Label=\"x\";text(inner)}\nrepeat 2 {let item:Label=\"y\";text(item)}\n",
			"Title",
			"type Title=Text\nif true {let inner:Title=\"x\";text(inner)}\nrepeat 2 {let item:Title=\"y\";text(item)}\n", 3)
	})
	t.Run("unicode_same_line", func(t *testing.T) {
		nextTypeRenamePositive(t,
			"/* 🍒 שלום */ type §כותרת=Text; let value:כותרת=\"כותרת\"",
			"שם",
			"/* 🍒 שלום */ type שם=Text; let value:שם=\"כותרת\"", 2)
	})
	t.Run("enum_spacing", func(t *testing.T) {
		nextTypeRenamePositive(t,
			"enum §mode { Ready=\"wire\" }\nlet selected:mode=mode /* mode */ . Ready",
			"Choice",
			"enum Choice { Ready=\"wire\" }\nlet selected:Choice=Choice /* mode */ . Ready", 3)
	})
}

func TestNEXTTypeRenameVersionAndPosition(t *testing.T) {
	var code, line, column = nextTypeRenameCursor(t, "type §Label=Text\nlet value:Label=\"x\"")
	var s = NewService(nil)
	var uri = "file:///type-rename-version.cherri"
	s.OpenDocument(uri, 7, code)
	for _, tc := range []struct {
		name                  string
		version, line, column int
	}{
		{"old_version", 6, line, column}, {"future_version", 8, line, column},
		{"zero_line", 7, 0, column}, {"zero_column", 7, line, 0},
		{"outside_line", 7, 100, column}, {"outside_column", 7, line, 100},
	} {
		t.Run(tc.name, func(t *testing.T) { nextTypeRenameRefused(t, s, uri, tc.version, tc.line, tc.column, "Title") })
	}
	s.ChangeDocument(uri, 8, code+"\n// newer")
	t.Run("changed_document", func(t *testing.T) { nextTypeRenameRefused(t, s, uri, 7, line, column, "Title") })
	t.Run("current_document", func(t *testing.T) {
		var updated, edits, err = nextTypeRenamer(t, s).RenameTypeSymbol(uri, 8, line, column, "Title")
		if err != nil || updated != "type Title=Text\nlet value:Title=\"x\"\n// newer" || len(edits) != 2 {
			t.Fatalf("%q %+v %v", updated, edits, err)
		}
	})
	s.CloseDocument(uri)
	t.Run("closed", func(t *testing.T) { nextTypeRenameRefused(t, s, uri, 8, line, column, "Title") })
	s.OpenDocument(uri, 9, code)
	t.Run("reopened_stale", func(t *testing.T) { nextTypeRenameRefused(t, s, uri, 8, line, column, "Title") })
	t.Run("same_name", func(t *testing.T) {
		var updated, edits, err = nextTypeRenamer(t, s).RenameTypeSymbol(uri, 9, line, column, "Label")
		if err != nil || updated != code || len(edits) != 0 {
			t.Fatalf("%q %+v %v", updated, edits, err)
		}
	})
}

func TestNEXTTypeRenameImportedReadOnly(t *testing.T) {
	for _, marked := range []string{
		"let value:kit.La§bel=\"x\"",
		"let value:kit.Mo§de=.Ready",
		"let value:kit.Mode=kit.Mo§de.Ready",
		"let value:kit.Mode=kit.Mode.Re§ady",
	} {
		t.Run(strings.ReplaceAll(marked, " ", "_"), func(t *testing.T) {
			var dir = t.TempDir()
			var moduleURI = (&url.URL{Scheme: "file", Path: filepath.Join(dir, "kit.cherri")}).String()
			var module = "type Label=Text\nenum Mode{Ready=\"wire\"}\n"
			p15ModuleWrite(t, moduleURI, module)
			var uri = (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
			var code, line, column = nextTypeRenameCursor(t, "import \"./kit.cherri\" as kit\n"+marked)
			var s = NewService(nil)
			s.OpenDocument(uri, 2, code)
			nextTypeRenameHealthy(t, s, uri)
			nextTypeRenameRefused(t, s, uri, 2, line, column, "Changed")
			var data, err = os.ReadFile(filepath.Join(dir, "kit.cherri"))
			if err != nil || string(data) != module {
				t.Fatal("imported file changed")
			}
		})
	}
}

func TestNEXTTypeRenameAuthorizedOverlay(t *testing.T) {
	var dir = t.TempDir()
	var moduleURI = (&url.URL{Scheme: "file", Path: filepath.Join(dir, "kit.cherri")}).String()
	p15ModuleWrite(t, moduleURI, "type Label=Text\n")
	var uri = (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	var code, line, column = nextTypeRenameCursor(t, "import \"./kit.cherri\" as kit\ntype §Local=kit.Label\nlet value:Local=\"text\"")
	var expected = "import \"./kit.cherri\" as kit\ntype Title=kit.Label\nlet value:Title=\"text\""
	var s = NewService(nil)
	s.OpenDocument(uri, 4, code)
	var original = s.documents[uri]
	t.Run("local_alias_of_import", func(t *testing.T) {
		var updated, edits, err = nextTypeRenamer(t, s).RenameTypeSymbol(uri, 4, line, column, "Title")
		if err != nil || updated != expected || len(edits) != 2 || s.documents[uri] != original {
			t.Fatalf("%q %+v %v", updated, edits, err)
		}
	})
	s.OpenDocument(moduleURI, 1, "type Label=Number\n")
	t.Run("changed_overlay", func(t *testing.T) { nextTypeRenameRefused(t, s, uri, 4, line, column, "Title") })
	s.CloseDocument(moduleURI)
	t.Run("closed_overlay_uses_disk", func(t *testing.T) {
		var updated, _, err = nextTypeRenamer(t, s).RenameTypeSymbol(uri, 4, line, column, "Title")
		if err != nil || updated != expected {
			t.Fatalf("%q %v", updated, err)
		}
	})
	p15ModuleWrite(t, moduleURI, "type Label=Number\n")
	t.Run("changed_disk", func(t *testing.T) { nextTypeRenameRefused(t, s, uri, 4, line, column, "Title") })
	p15ModuleWrite(t, moduleURI, "type Label=Text\n")
	t.Run("import_alias_collision", func(t *testing.T) { nextTypeRenameRefused(t, s, uri, 4, line, column, "kit") })
	var invalid = "import \"../private.cherri\" as private\ntype Label=Text\nlet value:Label=\"x\""
	s.ChangeDocument(uri, 5, invalid)
	t.Run("access_denied", func(t *testing.T) { nextTypeRenameRefused(t, s, uri, 5, 2, 7, "Title") })
}

func TestNEXTTypeRenameLargeDocument(t *testing.T) {
	var source, expected strings.Builder
	source.WriteString("// 🍒 Label\n type Label=Text\n")
	expected.WriteString("// 🍒 Label\n type Title=Text\n")
	for index := 0; index < 160; index++ {
		fmt.Fprintf(&source, "let value%d:Label=\"Label %d\"\n", index, index)
		fmt.Fprintf(&expected, "let value%d:Title=\"Label %d\"\n", index, index)
	}
	var s = NewService(nil)
	var uri = "file:///type-rename-large.cherri"
	s.OpenDocument(uri, 1, source.String())
	var start = time.Now()
	var updated, edits, err = nextTypeRenamer(t, s).RenameTypeSymbol(uri, 1, 2, 7, "Title")
	nextTypeRenameRecord(t, "result", map[string]any{"elapsedNanoseconds": time.Since(start).Nanoseconds(), "source": source.String(), "updated": updated, "edits": edits, "error": fmt.Sprint(err)})
	if err != nil || updated != expected.String() || len(edits) != 161 {
		t.Fatalf("large source: edits=%d err=%v", len(edits), err)
	}
}

func TestNEXTTypeRenameAuthoredCopyIdentity(t *testing.T) {
	nextTypeRenamePositive(t,
		"type §Label=Text\ncopy snippet {let copied:Label=\"x\"}\npaste snippet",
		"Title",
		"type Title=Text\ncopy snippet {let copied:Title=\"x\"}\npaste snippet", 2)
}

func TestNEXTTypeRenameDeclaredAction(t *testing.T) {
	nextTypeRenamePositive(t,
		"type §Label=Text\naction emitLabel(value:Label)->Label {identifier:\"is.workflow.actions.gettext\"\nbindings:{value:{key:\"WFTextActionText\",codec:\"text\"}}}\nlet output:Label=emitLabel(\"x\")",
		"Title",
		"type Title=Text\naction emitLabel(value:Title)->Title {identifier:\"is.workflow.actions.gettext\"\nbindings:{value:{key:\"WFTextActionText\",codec:\"text\"}}}\nlet output:Title=emitLabel(\"x\")", 4)
}
