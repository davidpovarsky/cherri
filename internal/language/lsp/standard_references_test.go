package lsp

import (
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const standardReferencesMethod = "textDocument/references"

type expectedStandardReference struct {
	uri, code  string
	start, end int
}

func standardReferencesParams(uri, code string, offset int, include bool) map[string]any {
	return map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"position":     p15E06Position(code, offset),
		"context":      map[string]any{"includeDeclaration": include},
	}
}

func standardReferencesLocations(uri, code string, spans [][2]int) []expectedStandardReference {
	result := make([]expectedStandardReference, 0, len(spans))
	for _, span := range spans {
		result = append(result, expectedStandardReference{uri, code, span[0], span[1]})
	}
	return result
}

func standardReferencesCheck(t *testing.T, result any, expected []expectedStandardReference) {
	t.Helper()
	locations := p15Array(t, result)
	sort.Slice(expected, func(i, j int) bool {
		if expected[i].uri != expected[j].uri {
			return expected[i].uri < expected[j].uri
		}
		return expected[i].start < expected[j].start
	})
	if len(locations) != len(expected) {
		t.Fatalf("references=%v, expected=%+v", locations, expected)
	}
	for index, value := range locations {
		location := p15Object(t, value)
		if len(location) != 2 || location["uri"] != expected[index].uri {
			t.Fatalf("reference has nonstandard fields or wrong URI: %v, expected %s", location, expected[index].uri)
		}
		span := p15Object(t, location["range"])
		start, a := p15E06ByteOffset(expected[index].code, span["start"])
		end, b := p15E06ByteOffset(expected[index].code, span["end"])
		if a != nil || b != nil || start != expected[index].start || end != expected[index].end {
			t.Errorf("reference has wrong original UTF-16 range: %v, expected %+v (%v, %v)", location, expected[index], a, b)
		}
	}
}

func TestLSPStandardReferencesAuthoredSymbols(t *testing.T) {
	const uri = "untitled:standard-references"
	for _, tc := range []struct{ name, marked string }{
		{"outer_shadow", "let «§value»=1\nfunction pick(value:Number)->Number{return value}\nlet other=«value»\nlet same=\"value\"\n// value\n"},
		{"parameter_labels", "function echo(«§_value»:Text)->Text{return «_value»}\nlet result=echo(«value»:\"value\")\n"},
		{"unicode_crlf", "/* 👩‍💻e\u0301 שלום */ let «§שם»=\"שם\"\r\nlet result=«שם»\r\n"},
		{"type_namespace", "type «§Label»=Text\nlet Label=\"Label\"\nlet value:«Label»=Label\n"},
		{"enum_member", "enum Mode{«§Ready»=\"wire\",Done=\"wire\"}\nfunction pick(value:Mode=.«Ready»)->Text{return value}\nlet result=pick(Mode.«Ready»)\n"},
		{"assignment", "var «§value»=1\n«value»=2\nlet output=«value»\n"},
		{"repeat_index_shadow", "let count=3\nrepeat count as «§count» {show(«count»)}\nshow(count)\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, spans, offset := documentHighlightSource(t, tc.marked)
			original := finalReferenceLSPParams(uri, 7, code, offset, true)
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
				p15Request("before", "cherri/findReferences", original),
				p15Request("include", standardReferencesMethod, standardReferencesParams(uri, code, offset, true)),
				p15Request("exclude", standardReferencesMethod, standardReferencesParams(uri, code, offset, false)),
				p15Request("after", "cherri/findReferences", original))
			capabilities := p15Object(t, p15Object(t, p15Result(t, frames, "init"))["capabilities"])
			if capabilities["referencesProvider"] != true {
				t.Errorf("standard references are not advertised: %v", capabilities)
			}
			if !p15E06JSONEqual(p15Result(t, frames, "before"), p15Result(t, frames, "after")) {
				t.Fatal("standard references changed original source-bound snapshots")
			}
			standardReferencesCheck(t, p15Result(t, frames, "include"), standardReferencesLocations(uri, code, spans))
			standardReferencesCheck(t, p15Result(t, frames, "exclude"), standardReferencesLocations(uri, code, spans[1:]))
			if len(frames) != 6 {
				t.Fatalf("unexpected publication: %v", frames)
			}
		})
	}
}

func TestLSPStandardReferencesAuthorizedImportClosure(t *testing.T) {
	dir := t.TempDir()
	fileURI := func(name string) string { return (&url.URL{Scheme: "file", Path: filepath.Join(dir, name)}).String() }
	uri := fileURI("main.cherri")
	code, spans, offset := documentHighlightSource(t,
		"import \"./lib.cherri\" as kit\nimport \"./second.cherri\" as other\nlet a=kit.«§echo»(\"a\")\nlet b=kit.«echo»(\"b\")\nlet c=other.wrap(\"c\")\n")
	lib, libSpans, _ := documentHighlightSource(t, "function «§echo»(value:Text)->Text{return value}\n")
	second, secondSpans, _ := documentHighlightSource(t, "import \"./lib.cherri\" as own\nfunction wrap(value:Text)->Text{return own.«§echo»(value)}\n")
	unrelated := "import \"./lib.cherri\" as kit\nlet outside=kit.echo(\"not an authorized importer search\")\n"
	files := map[string]string{"lib.cherri": lib, "second.cherri": second, "unrelated.cherri": unrelated}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	request := finalReferenceLSPParams(uri, 7, code, offset, true)
	frames := nextTypeRenameLSPExchange(t,
		nextTypeRenameLSPOpen(fileURI("unrelated.cherri"), 9, unrelated),
		nextTypeRenameLSPOpen(uri, 7, code),
		p15Request("before", "cherri/findReferences", request),
		p15Request("include", standardReferencesMethod, standardReferencesParams(uri, code, offset, true)),
		p15Request("exclude", standardReferencesMethod, standardReferencesParams(uri, code, offset, false)),
		p15Request("after", "cherri/findReferences", request))
	before := p15Object(t, p15Result(t, frames, "before"))
	if before["coverage"] != "authorized-import-closure" || len(p15Array(t, before["locations"])) != 4 {
		t.Fatalf("original fixture did not establish the intended closure: %v", before)
	}
	if !p15E06JSONEqual(before, p15Result(t, frames, "after")) {
		t.Fatal("standard adapter changed the existing snapshot")
	}
	uses := append(standardReferencesLocations(uri, code, spans), standardReferencesLocations(fileURI("second.cherri"), second, secondSpans)...)
	including := append(standardReferencesLocations(fileURI("lib.cherri"), lib, libSpans), uses...)
	standardReferencesCheck(t, p15Result(t, frames, "include"), including)
	standardReferencesCheck(t, p15Result(t, frames, "exclude"), uses)
	for name, source := range files {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != source {
			t.Fatalf("dependency changed: %s, %v", name, err)
		}
	}
}

func TestLSPStandardReferencesCurrentDocumentLifecycle(t *testing.T) {
	const uri = "untitled:standard-references-lifecycle"
	const original = "let before=1\nshow(before)\n"
	code, spans, offset := documentHighlightSource(t, "/* 🍒 שלום */ let «§שם»=2\r\nshow(«שם»)\r\n")
	for _, version := range []int{7, 8} {
		name := "same_version_new_bytes"
		if version == 8 {
			name = "next_version"
		}
		t.Run(name, func(t *testing.T) {
			frames := nextTypeRenameLSPExchange(t,
				nextTypeRenameLSPOpen(uri, 7, original),
				fullSyncBatchChange(uri, version, "let intermediate=0\n", code),
				fullSyncBatchChange(uri, 6, original),
				p15Request("current", standardReferencesMethod, standardReferencesParams(uri, code, offset, true)),
				nextTypeRenameLSPClose(uri),
				p15Request("closed", standardReferencesMethod, standardReferencesParams(uri, code, offset, true)),
				nextTypeRenameLSPOpen(uri, 1, original),
				p15Request("reopened", standardReferencesMethod, standardReferencesParams(uri, original, strings.Index(original, "before"), false)))
			standardReferencesCheck(t, p15Result(t, frames, "current"), standardReferencesLocations(uri, code, spans))
			nextTypeRenameLSPError(t, frames, "closed", -32602)
			use := strings.LastIndex(original, "before")
			standardReferencesCheck(t, p15Result(t, frames, "reopened"), []expectedStandardReference{{uri, original, use, use + len("before")}})
		})
	}
}

func TestLSPStandardReferencesMalformedParams(t *testing.T) {
	const uri = "untitled:standard-reference-params"
	const code = "/* 🍒 */ let value=1\nshow(value)\n"
	for _, name := range []string{
		"missing_document", "null_document", "missing_uri", "unknown_uri", "missing_position", "missing_line",
		"fraction_character", "overflow_character", "negative_line", "negative_character", "outside_line", "split_surrogate",
		"missing_context", "null_context", "missing_include", "null_include", "nonboolean_include",
	} {
		t.Run(name, func(t *testing.T) {
			params := standardReferencesParams(uri, code, strings.Index(code, "value"), true)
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
			case "unknown_uri":
				document["uri"] = "untitled:unknown"
			case "missing_position":
				delete(params, "position")
			case "missing_line":
				delete(position, "line")
			case "fraction_character":
				position["character"] = 1.5
			case "overflow_character":
				position["character"] = int64(1) << 35
			case "negative_line":
				position["line"] = -1
			case "negative_character":
				position["character"] = -1
			case "outside_line":
				position["line"] = 99
			case "split_surrogate":
				position["character"] = 4
			case "missing_context":
				delete(params, "context")
			case "null_context":
				params["context"] = nil
			case "missing_include":
				params["context"] = map[string]any{}
			case "null_include":
				params["context"] = map[string]any{"includeDeclaration": nil}
			case "nonboolean_include":
				params["context"] = map[string]any{"includeDeclaration": 1}
			}
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code), p15Request("refs", standardReferencesMethod, params))
			nextTypeRenameLSPError(t, frames, "refs", -32602)
		})
	}
}

func TestLSPStandardReferencesUnprovenSymbol(t *testing.T) {
	for _, marked := range []string{
		"let value=1\n// §value\n", "let value=\"§value\"\n", "§text(\"x\")\n", "let value=1\n§\n", "let §value=\n",
	} {
		code, _, offset := documentHighlightSource(t, marked)
		frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen("untitled:unproven-refs", 7, code),
			p15Request("refs", standardReferencesMethod, standardReferencesParams("untitled:unproven-refs", code, offset, true)))
		if result := p15Result(t, frames, "refs"); result != nil {
			t.Fatalf("unproven source acquired references: %v", result)
		}
	}
}

func TestLSPStandardReferencesCharacterClampingPreservesStrictExtension(t *testing.T) {
	const uri = "untitled:reference-line-end"
	for _, ending := range []struct{ name, text string }{{"lf", "\n"}, {"crlf", "\r\n"}, {"eof", ""}} {
		t.Run(ending.name, func(t *testing.T) {
			code := "/* 🍒 */ let שם=\"name\"\nlet result=שם" + ending.text
			first, last := strings.Index(code, "שם"), strings.LastIndex(code, "שם")
			end := last + len("שם")
			normal := standardReferencesParams(uri, code, end, true)
			clamped := standardReferencesParams(uri, code, end, true)
			clamped["position"] = map[string]any{"line": 1, "character": 999}
			strict := finalReferenceLSPParams(uri, 7, code, end, true)
			strict["position"] = map[string]any{"line": 1, "character": 999}
			stale := finalReferenceLSPParams(uri, 6, code, end, true)
			frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
				p15Request("normal", standardReferencesMethod, normal),
				p15Request("clamped", standardReferencesMethod, clamped),
				p15Request("strict", "cherri/findReferences", strict),
				p15Request("stale", "cherri/findReferences", stale))
			expected := []expectedStandardReference{{uri, code, first, first + len("שם")}, {uri, code, last, end}}
			standardReferencesCheck(t, p15Result(t, frames, "normal"), expected)
			standardReferencesCheck(t, p15Result(t, frames, "clamped"), expected)
			if !p15E06JSONEqual(p15Result(t, frames, "normal"), p15Result(t, frames, "clamped")) {
				t.Fatal("clamping changed legal line-end references")
			}
			nextTypeRenameLSPError(t, frames, "strict", -32602)
			nextTypeRenameLSPError(t, frames, "stale", -32803)
		})
	}
}
