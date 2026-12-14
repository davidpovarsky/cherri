package lsp

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const documentHighlightMethod = "textDocument/documentHighlight"

// Marks are authored independently of the language service. The existing
// UTF-16 decoder checks the actual wire ranges against these original bytes.
func documentHighlightSource(t *testing.T, marked string) (string, [][2]int, int) {
	t.Helper()
	var output strings.Builder
	var spans [][2]int
	cursor := -1
	for len(marked) != 0 {
		if strings.HasPrefix(marked, "§") {
			if cursor >= 0 {
				t.Fatal("multiple cursors")
			}
			cursor = output.Len()
			marked = strings.TrimPrefix(marked, "§")
			continue
		}
		if strings.HasPrefix(marked, "«") {
			marked = strings.TrimPrefix(marked, "«")
			end := strings.Index(marked, "»")
			if end < 0 {
				t.Fatal("unclosed highlight")
			}
			token := marked[:end]
			if at := strings.Index(token, "§"); at >= 0 {
				if cursor >= 0 || strings.Count(token, "§") != 1 {
					t.Fatal("multiple cursors")
				}
				cursor = output.Len() + at
				token = strings.Replace(token, "§", "", 1)
			}
			start := output.Len()
			output.WriteString(token)
			spans = append(spans, [2]int{start, output.Len()})
			marked = marked[end+len("»"):]
			continue
		}
		output.WriteByte(marked[0])
		marked = marked[1:]
	}
	if cursor < 0 {
		t.Fatal("missing cursor")
	}
	return output.String(), spans, cursor
}

func documentHighlightParams(uri, code string, offset int) map[string]any {
	return map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"position":     p15E06Position(code, offset),
	}
}

func documentHighlightCheck(t *testing.T, result any, code string, expected [][2]int) {
	t.Helper()
	highlights := p15Array(t, result)
	if len(highlights) != len(expected) {
		t.Fatalf("highlight count=%d, expected=%d: %v", len(highlights), len(expected), result)
	}
	for i, value := range highlights {
		item := p15Object(t, value)
		// The shared reference index does not classify reads versus writes.
		// Omitted kind uses the protocol's generic Text default.
		if len(item) != 1 || item["range"] == nil {
			t.Fatalf("unexpected highlight authority/classification: %v", item)
		}
		span := p15Object(t, item["range"])
		start, startErr := p15E06ByteOffset(code, span["start"])
		end, endErr := p15E06ByteOffset(code, span["end"])
		if startErr != nil || endErr != nil || [2]int{start, end} != expected[i] {
			t.Errorf("wrong original UTF-16 range: %v, want %v (%v, %v)", span, expected[i], startErr, endErr)
		}
	}
}

func TestLSPDocumentHighlightsSemanticReferences(t *testing.T) {
	const uri = "untitled:semantic-highlights"
	for _, tc := range []struct{ name, marked string }{
		{"outer_shadow", "let «§value»=1\nfunction pick(value:Number)->Number{return value}\nlet other=«value»\nlet same=\"value\"\n// value\n"},
		{"parameter_labels", "function echo(«§_value»:Text)->Text{return «_value»}\nlet result=echo(«value»:\"value\")\n"},
		{"unicode_crlf", "/* 👩‍💻e\u0301 שלום */ let «§שם»=\"שם\"\r\nlet result=«שם»\r\n"},
		{"type_value_namespace", "type «§Label»=Text\nlet Label=\"Label\"\nlet value:«Label»=Label\n"},
		{"enum_member", "enum Mode{«§Ready»=\"wire\",Done=\"wire\"}\nfunction pick(value:Mode=.«Ready»)->Text{return value}\nlet result=pick(Mode.«Ready»)\nlet other:Mode=.Done\n"},
		{"assignment", "var «§value»=1\n«value»=2\nlet output=«value»\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, expected, offset := documentHighlightSource(t, tc.marked)
			references := finalReferenceLSPParams(uri, 7, code, offset, true)
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
				p15Request("before", "cherri/findReferences", references),
				p15Request("highlights", documentHighlightMethod, documentHighlightParams(uri, code, offset)),
				p15Request("after", "cherri/findReferences", references))
			capabilities := p15Object(t, p15Object(t, p15Result(t, frames, "init"))["capabilities"])
			if capabilities["documentHighlightProvider"] != true {
				t.Errorf("missing advertised highlight capability: %v", capabilities)
			}
			if !p15E06JSONEqual(p15Result(t, frames, "before"), p15Result(t, frames, "after")) {
				t.Fatal("highlight request changed original reference snapshots")
			}
			documentHighlightCheck(t, p15Result(t, frames, "highlights"), code, expected)
			if len(frames) != 5 {
				t.Fatalf("highlight request caused unexpected publication: %v", frames)
			}
		})
	}
}

func TestLSPDocumentHighlightsCurrentDocumentOnly(t *testing.T) {
	dir := t.TempDir()
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	code, expected, offset := documentHighlightSource(t,
		"import \"./lib.cherri\" as kit\nimport \"./second.cherri\" as other\nlet a=kit.«§echo»(\"a\")\nlet b=kit.«echo»(\"b\")\nlet c=other.wrap(\"c\")\n")
	files := map[string]string{
		"lib.cherri":       "function echo(value:Text)->Text{return value}\n",
		"second.cherri":    "import \"./lib.cherri\" as own\nfunction wrap(value:Text)->Text{return own.echo(value)}\n",
		"unrelated.cherri": "import \"./lib.cherri\" as kit\nlet result=kit.echo(\"outside closure\")\n",
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
		p15Request("refs", "cherri/findReferences", finalReferenceLSPParams(uri, 7, code, offset, true)),
		p15Request("highlights", documentHighlightMethod, documentHighlightParams(uri, code, offset)))
	refs := p15Object(t, p15Result(t, frames, "refs"))
	if len(p15Array(t, refs["locations"])) != 4 || len(p15Array(t, refs["documents"])) != 3 {
		t.Fatalf("fixture did not exercise defining and importing documents: %v", refs)
	}
	documentHighlightCheck(t, p15Result(t, frames, "highlights"), code, expected)
	for name, source := range files {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(data) != source {
			t.Fatalf("highlight request changed dependency %s: %v", name, err)
		}
	}
}

func TestLSPDocumentHighlightsNoAuthoredSymbol(t *testing.T) {
	const uri = "untitled:unproven-highlight"
	for _, tc := range []struct{ name, marked string }{
		{"comment", "let value=1\n// §value\n"},
		{"literal", "let value=\"§value\"\n"},
		{"builtin", "§text(\"x\")\n"},
		{"whitespace", "let value=1\n§\n"},
		{"incomplete", "let §value=\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, _, offset := documentHighlightSource(t, tc.marked)
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
				p15Request("highlights", documentHighlightMethod, documentHighlightParams(uri, code, offset)))
			if result := p15Result(t, frames, "highlights"); result != nil {
				t.Fatalf("unproven source acquired a highlight: %v", result)
			}
		})
	}
}

func TestLSPDocumentHighlightsDocumentChanges(t *testing.T) {
	const uri = "untitled:highlight-change"
	const original = "let value=1\nlet result=value\n"
	code, expected, offset := documentHighlightSource(t, "/* 🍒 שלום */ let «§value»=2\r\nlet other=«value»\r\n")
	for _, tc := range []struct {
		name    string
		version int
	}{
		{"new_version", 8},
		{"same_version_new_bytes", 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, original),
				fullSyncBatchChange(uri, tc.version, "let intermediate=0\n", code),
				fullSyncBatchChange(uri, 6, original, ""),
				p15Request("highlights", documentHighlightMethod, documentHighlightParams(uri, code, offset)),
				nextTypeRenameLSPClose(uri),
				p15Request("closed", documentHighlightMethod, documentHighlightParams(uri, code, offset)))
			documentHighlightCheck(t, p15Result(t, frames, "highlights"), code, expected)
			nextTypeRenameLSPError(t, frames, "closed", -32602)
		})
	}
}

func TestLSPDocumentHighlightsMalformedParams(t *testing.T) {
	const uri = "untitled:highlight-params"
	const code = "/* 🍒 */ let value=1\nlet result=value\n"
	for _, name := range []string{
		"missing_document", "null_document", "missing_uri", "empty_uri", "unknown_document",
		"missing_position", "null_line", "fraction_character", "negative_line", "negative_character",
		"outside_line", "split_surrogate",
	} {
		t.Run(name, func(t *testing.T) {
			params := documentHighlightParams(uri, code, strings.Index(code, "value"))
			document := params["textDocument"].(map[string]any)
			position := map[string]any{"line": 0, "character": 13}
			params["position"] = position
			switch name {
			case "missing_document":
				delete(params, "textDocument")
			case "null_document":
				params["textDocument"] = nil
			case "missing_uri":
				delete(document, "uri")
			case "empty_uri":
				document["uri"] = ""
			case "unknown_document":
				document["uri"] = "untitled:unknown"
			case "missing_position":
				delete(params, "position")
			case "null_line":
				position["line"] = nil
			case "fraction_character":
				position["character"] = 1.5
			case "negative_line":
				position["line"] = -1
			case "negative_character":
				position["character"] = -1
			case "outside_line":
				position["line"] = 99
			case "split_surrogate":
				position["character"] = 4
			}
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
				p15Request("highlights", documentHighlightMethod, params))
			nextTypeRenameLSPError(t, frames, "highlights", -32602)
		})
	}
}

func TestLSPDocumentHighlightsCharacterClamping(t *testing.T) {
	const uri = "untitled:highlight-line-end"
	for _, tc := range []struct {
		name, ending string
	}{
		{"lf", "\n"},
		{"crlf", "\r\n"},
		{"end_of_file", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := "/* 🍒 שלום */ let שם=\"name\"\nlet result=שם" + tc.ending
			first, last := strings.Index(code, "שם"), strings.LastIndex(code, "שם")
			end := last + len("שם")
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
				p15Request("line_end", documentHighlightMethod, documentHighlightParams(uri, code, end)),
				p15Request("clamped", documentHighlightMethod, map[string]any{
					"textDocument": map[string]any{"uri": uri},
					"position":     map[string]any{"line": 1, "character": 999},
				}))
			expected := [][2]int{{first, first + len("שם")}, {last, end}}
			documentHighlightCheck(t, p15Result(t, frames, "line_end"), code, expected)
			documentHighlightCheck(t, p15Result(t, frames, "clamped"), code, expected)
			if !p15E06JSONEqual(p15Result(t, frames, "line_end"), p15Result(t, frames, "clamped")) {
				t.Fatal("standard clamping changed the legal end-of-line highlight ranges")
			}
		})
	}
}
