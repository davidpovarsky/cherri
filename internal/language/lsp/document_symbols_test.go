package lsp

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

const documentSymbolsMethod = "textDocument/documentSymbol"

type expectedDocumentSymbol struct {
	name string
	kind int
}

func documentSymbolsParams(uri string) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": uri}}
}

func documentSymbolsCheck(t *testing.T, result any, uri, code string, ranges [][2]int, expected []expectedDocumentSymbol) {
	t.Helper()
	items := p15Array(t, result)
	if len(items) != len(expected) || len(ranges) != len(expected) {
		t.Fatalf("document symbols=%v, expected=%v ranges=%v", items, expected, ranges)
	}
	for i, value := range items {
		item := p15Object(t, value)
		if len(item) != 3 || item["name"] != expected[i].name || item["kind"] != float64(expected[i].kind) {
			t.Errorf("wrong symbol kind/name or unexpected authority: %v; expected %+v", item, expected[i])
		}
		location := p15Object(t, item["location"])
		if len(location) != 2 || location["uri"] != uri {
			t.Errorf("nonlocal symbol location: %v", location)
		}
		span := p15Object(t, location["range"])
		start, a := p15E06ByteOffset(code, span["start"])
		end, b := p15E06ByteOffset(code, span["end"])
		if a != nil || b != nil || [2]int{start, end} != ranges[i] {
			t.Errorf("symbol %q has wrong original UTF-16 span: %v, want %v", expected[i].name, span, ranges[i])
		}
	}
}

func TestLSPDocumentSymbolsAuthoredDeclarations(t *testing.T) {
	const uri = "untitled:document-symbols"
	for _, tc := range []struct {
		name, marked string
		expected     []expectedDocumentSymbol
	}{
		{"bindings_shadow_unicode",
			"// 🍒 e\u0301\r\nlet «שם»=1\r\nvar «value»=2\r\nfunction «echo»(«input»:Text)->Text{let «value»=input;return value}\r\nif true {let «value»=3;show(value)}\r\nshow(שם)\r\n",
			[]expectedDocumentSymbol{{"שם", 14}, {"value", 13}, {"echo", 12}, {"input", 13}, {"value", 14}, {"value", 14}}},
		{"type_enum_setup_action",
			"type «Label»=Text\nenum «Mode»{«Ready»=\"wire\",«Done»=\"wire\"}\nsetup «User»:Text{prompt:\"Name\" default:\"guest\"}\naction \"is.workflow.actions.showresult\" «announce»(«text»:Text) -> Void\n",
			[]expectedDocumentSymbol{{"Label", 5}, {"Mode", 10}, {"Ready", 14}, {"Done", 14}, {"User", 13}, {"announce", 12}, {"text", 13}}},
		{"repeat_and_for_indices",
			"let «count»=3\nrepeat count as «count» {let «local»=count}\nfor («index», «item») in [1] {let «local»=item}\nrepeat «legacy» for count {show(legacy)}\n",
			[]expectedDocumentSymbol{{"count", 14}, {"count", 13}, {"local", 14}, {"index", 13}, {"item", 13}, {"local", 14}, {"legacy", 13}}},
		{"authored_macro_block_parameters",
			"let «result»=collect([1]) { «item»:Number in let «value»=item; value }\n",
			[]expectedDocumentSymbol{{"result", 14}, {"item", 13}, {"value", 14}}},
		{"copy_source_not_expansion",
			"copy «saved» {let «inside»=1;show(inside)}\npaste saved\npaste saved\nlet «after»=2\n",
			[]expectedDocumentSymbol{{"saved", 3}, {"inside", 14}, {"after", 14}}},
		{"nested_copy_source",
			"function «helper»()->Void{copy «saved» {let «inside»=1;show(inside)}\npaste saved}\nhelper()\n",
			[]expectedDocumentSymbol{{"helper", 12}, {"saved", 3}, {"inside", 14}}},
		{"literals_references_and_builtins_excluded",
			"let «value»=1\nshow(\"function hidden(x:Number){} let secret=2\")\n// type Hidden=Text\nshow(value)\n",
			[]expectedDocumentSymbol{{"value", 14}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, ranges, _ := documentHighlightSource(t, "§"+tc.marked)
			parser := syntax.NewParser(source.NewFile(uri, uri, 7, code))
			parser.ParseProgram()
			if len(parser.Errors()) != 0 {
				t.Fatalf("authored outline fixture must parse before route qualification: %v", parser.Errors())
			}
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
				p15Request("symbols", documentSymbolsMethod, documentSymbolsParams(uri)))
			capabilities := p15Object(t, p15Object(t, p15Result(t, frames, "init"))["capabilities"])
			if capabilities["documentSymbolProvider"] != true {
				t.Errorf("standard document symbols are not advertised: %v", capabilities)
			}
			documentSymbolsCheck(t, p15Result(t, frames, "symbols"), uri, code, ranges, tc.expected)
			if len(frames) != 3 {
				t.Fatalf("outline request published extra messages: %v", frames)
			}
		})
	}
}

func TestLSPDocumentSymbolsLocalImportAndSnapshots(t *testing.T) {
	dir := t.TempDir()
	dependency := filepath.Join(dir, "library.cherri")
	original := "function imported()->Number{return 7}\n"
	if err := os.WriteFile(dependency, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	code, ranges, _ := documentHighlightSource(t, "§import \"./library.cherri\" as «tools»\nlet «value»=tools.imported()\nshow(value)\n")
	references := finalReferenceLSPParams(uri, 7, code, ranges[1][0], true)
	frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen("untitled:unrelated", 9, "let secret=1\n"),
		nextTypeRenameLSPOpen(uri, 7, code),
		p15Request("before", "cherri/findReferences", references),
		p15Request("symbols", documentSymbolsMethod, documentSymbolsParams(uri)),
		p15Request("after", "cherri/findReferences", references))
	documentSymbolsCheck(t, p15Result(t, frames, "symbols"), uri, code, ranges,
		[]expectedDocumentSymbol{{"tools", 2}, {"value", 14}})
	if !p15E06JSONEqual(p15Result(t, frames, "before"), p15Result(t, frames, "after")) {
		t.Fatal("outline changed source-bound reference snapshots")
	}
	retained, err := os.ReadFile(dependency)
	if err != nil || string(retained) != original {
		t.Fatal("outline changed dependency source")
	}
}

func TestLSPDocumentSymbolsLifecycle(t *testing.T) {
	const uri = "untitled:outline-lifecycle"
	codeA, rangesA, _ := documentHighlightSource(t, "§let «before»=1\n")
	codeB, rangesB, _ := documentHighlightSource(t, "§var «אחרי»=2\r\n")
	codeC, rangesC, _ := documentHighlightSource(t, "§function «reopened»()->Void{}\n")
	change := nextTypeRenameLSPChange(uri, 8, codeB)
	change["params"].(map[string]any)["contentChanges"] = []any{
		map[string]any{"text": "let intermediate=0\n"}, map[string]any{"text": codeB},
	}
	frames := nextTypeRenameLSPExchange(t,
		nextTypeRenameLSPOpen(uri, 7, codeA),
		p15Request("before", documentSymbolsMethod, documentSymbolsParams(uri)), change,
		p15Request("after", documentSymbolsMethod, documentSymbolsParams(uri)),
		nextTypeRenameLSPChange(uri, 6, "let stale=0\n"),
		p15Request("stale", documentSymbolsMethod, documentSymbolsParams(uri)),
		nextTypeRenameLSPClose(uri),
		p15Request("closed", documentSymbolsMethod, documentSymbolsParams(uri)),
		nextTypeRenameLSPOpen(uri, 1, codeC),
		p15Request("reopened", documentSymbolsMethod, documentSymbolsParams(uri)))
	documentSymbolsCheck(t, p15Result(t, frames, "before"), uri, codeA, rangesA, []expectedDocumentSymbol{{"before", 14}})
	documentSymbolsCheck(t, p15Result(t, frames, "after"), uri, codeB, rangesB, []expectedDocumentSymbol{{"אחרי", 13}})
	documentSymbolsCheck(t, p15Result(t, frames, "stale"), uri, codeB, rangesB, []expectedDocumentSymbol{{"אחרי", 13}})
	nextTypeRenameLSPError(t, frames, "closed", -32602)
	documentSymbolsCheck(t, p15Result(t, frames, "reopened"), uri, codeC, rangesC, []expectedDocumentSymbol{{"reopened", 12}})
}

func TestLSPDocumentSymbolsEmptyAndIncomplete(t *testing.T) {
	for _, code := range []string{"", "// function hidden(){}\n", "function incomplete("} {
		frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen("untitled:empty", 1, code),
			p15Request("symbols", documentSymbolsMethod, documentSymbolsParams("untitled:empty")))
		if got := p15Array(t, p15Result(t, frames, "symbols")); len(got) != 0 {
			t.Fatalf("empty or unparsed source acquired symbols: %v", got)
		}
	}
}

func TestLSPDocumentSymbolsInvalidParams(t *testing.T) {
	for _, params := range []any{nil, []any{}, map[string]any{}, map[string]any{"textDocument": nil},
		map[string]any{"textDocument": map[string]any{"uri": 1}},
		map[string]any{"textDocument": map[string]any{"uri": ""}},
		documentSymbolsParams("untitled:closed")} {
		frames := nextTypeRenameLSPExchange(t, p15Request("invalid", documentSymbolsMethod, params))
		nextTypeRenameLSPError(t, frames, "invalid", -32602)
	}
}
