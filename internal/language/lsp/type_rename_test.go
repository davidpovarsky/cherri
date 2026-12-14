package lsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

const nextTypeRenameMethod = "cherri/renameTypeSymbol"

func nextTypeRenameLSPRecord(t *testing.T, name string, data []byte) {
	t.Helper()
	root := os.Getenv("CHERRI_NEXT_TYPE_RENAME_LSP_EVIDENCE")
	if root == "" {
		return
	}
	dir := filepath.Join(root, strings.ReplaceAll(t.Name(), "/", "__"))
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func nextTypeRenameLSPJSON(t *testing.T, name string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	nextTypeRenameLSPRecord(t, name, append(data, '\n'))
}

func nextTypeRenameLSPExchange(t *testing.T, messages ...map[string]any) []map[string]any {
	t.Helper()
	var input, output bytes.Buffer
	input.Write(p15Frame(t, p15Request("init", "initialize", map[string]any{})))
	for _, message := range messages {
		input.Write(p15Frame(t, message))
	}
	nextTypeRenameLSPRecord(t, "request.original.bin", append([]byte(nil), input.Bytes()...))
	if err := NewServer(p15ByteReader{&input}, &output, schema.DefaultRegistry()).Run(); err != nil {
		t.Fatal(err)
	}
	nextTypeRenameLSPRecord(t, "response.original.bin", append([]byte(nil), output.Bytes()...))
	for _, message := range messages {
		if id, ok := message["id"].(json.Number); ok && !bytes.Contains(output.Bytes(), []byte("\"id\":"+id.String())) {
			t.Fatal("numeric request identity changed in actual response bytes", id)
		}
	}
	decoded := p15DecodeFrames(t, output.Bytes())
	nextTypeRenameLSPJSON(t, "response.original.json", decoded)
	return decoded
}

func nextTypeRenameLSPOpen(uri string, version int, code string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "method": "textDocument/didOpen", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": version, "languageId": "cherri", "text": code},
	}}
}

func nextTypeRenameLSPChange(uri string, version int, code string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "method": "textDocument/didChange", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": version}, "contentChanges": []any{map[string]any{"text": code}},
	}}
}

func nextTypeRenameLSPClose(uri string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "method": "textDocument/didClose", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri},
	}}
}

func nextTypeRenameLSPParams(uri string, version int, code string, offset int, newName string) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": uri, "version": version},
		"position": p15E06Position(code, offset), "newName": newName}
}

func nextTypeRenameLSPMarked(t *testing.T, marked string) (string, int) {
	t.Helper()
	if strings.Count(marked, "§") != 1 {
		t.Fatal("fixture needs one source cursor")
	}
	offset := strings.Index(marked, "§")
	return marked[:offset] + marked[offset+len("§"):], offset
}

func nextTypeRenameLSPError(t *testing.T, messages []map[string]any, id string, code int) {
	t.Helper()
	var found int
	for _, message := range messages {
		if message["id"] != id {
			continue
		}
		found++
		if _, exists := message["result"]; exists {
			t.Fatalf("refused request has a success/partial result: %#v", message)
		}
		value := p15Object(t, message["error"])
		if value["code"] != float64(code) || value["message"] == "" {
			t.Fatalf("wrong explicit refusal for %s: %#v", id, message)
		}
	}
	if found != 1 {
		t.Fatalf("response count for %s = %d", id, found)
	}
}

// Apply actual wire ranges through the existing independent UTF-16 oracle.
// Expected text is authored separately; no Service/Rename output constructs it.
func nextTypeRenameLSPApply(t *testing.T, value any, uri string, version int, code, oldName, newName string, count int) string {
	t.Helper()
	result := p15Object(t, value)
	if len(result) != 2 {
		t.Fatalf("expected only versioned textDocument and edits, got %#v", result)
	}
	document := p15Object(t, result["textDocument"])
	if len(document) != 2 || document["uri"] != uri || document["version"] != float64(version) {
		t.Fatalf("wrong document/version identity: %#v", document)
	}
	edits := p15Array(t, result["edits"])
	if len(edits) != count {
		t.Fatalf("wrong edit count: %d, want %d", len(edits), count)
	}
	type decodedEdit struct {
		from, to int
		text     string
	}
	var decoded []decodedEdit
	lastEnd := -1
	for _, value := range edits {
		edit := p15Object(t, value)
		if len(edit) != 2 || edit["newText"] != newName {
			t.Fatalf("foreign field or replacement: %#v", edit)
		}
		rng := p15Object(t, edit["range"])
		if len(rng) != 2 {
			t.Fatal("malformed range", rng)
		}
		from, err := p15E06ByteOffset(code, rng["start"])
		if err != nil {
			t.Fatal(err)
		}
		to, err := p15E06ByteOffset(code, rng["end"])
		if err != nil || to < from || from < lastEnd || code[from:to] != oldName {
			t.Fatalf("invalid/overlapping/non-token edit: %+v error=%v", edit, err)
		}
		lastEnd = to
		decoded = append(decoded, decodedEdit{from, to, newName})
	}
	sort.Slice(decoded, func(i, j int) bool { return decoded[i].from > decoded[j].from })
	actual := code
	for _, edit := range decoded {
		actual = actual[:edit.from] + edit.text + actual[edit.to:]
	}
	return actual
}

func TestNEXTLSPTypeRenameExplicitProtocol(t *testing.T) {
	for _, tc := range []struct {
		name, marked, oldName, newName, expected string
		count                                    int
	}{
		{"alias_declaration", "type §Label=Text\nlet value:Label=\"Label\"\ntext(value)\n// Label\n", "Label", "Title",
			"type Title=Text\nlet value:Title=\"Label\"\ntext(value)\n// Label\n", 2},
		{"enum_qualifier", "enum Mode{Ready=\"Mode\",Done=\"done\"}\nlet selected:Mode=Mo§de.Ready\ntext(selected)\n", "Mode", "Choice",
			"enum Choice{Ready=\"Mode\",Done=\"done\"}\nlet selected:Choice=Choice.Ready\ntext(selected)\n", 3},
		{"alias_use_forward_chain", "type Label=Later\ntype Later=Text\ntype Box=List<Label>\nfunction echo(value:La§bel)->Label{return value}\nlet output:Label=echo(\"x\")\n", "Label", "Title",
			"type Title=Later\ntype Later=Text\ntype Box=List<Title>\nfunction echo(value:Title)->Title{return value}\nlet output:Title=echo(\"x\")\n", 5},
		{"hebrew_crlf_value_shadow", "// 🍒 שלום\r\ntype §כותרת=Text\r\nlet כותרת=\"literal כותרת\"\r\nlet result:כותרת=כותרת\r\n", "כותרת", "תווית",
			"// 🍒 שלום\r\ntype תווית=Text\r\nlet כותרת=\"literal כותרת\"\r\nlet result:תווית=כותרת\r\n", 2},
		{"emoji_combining_same_line", "/* 👩‍💻e\u0301 שלום */ type §כותרת=Text; let value:כותרת=\"כותרת\"", "כותרת", "שם",
			"/* 👩‍💻e\u0301 שלום */ type שם=Text; let value:שם=\"כותרת\"", 2},
		{"enum_contextual_member", "enum §Mode{Ready=\"yes\",Done=\"no\"}\nfunction pick(value:Mode=.Ready)->Text{return value}\nlet selected:Mode=pick(.Done)\n", "Mode", "Choice",
			"enum Choice{Ready=\"yes\",Done=\"no\"}\nfunction pick(value:Choice=.Ready)->Text{return value}\nlet selected:Choice=pick(.Done)\n", 3},
		{"enum_value_shadow", "enum §mode{text=\"wire\"}\nfunction f(mode:Text)->Text{return mode.text}\nlet selected:mode=mode.text\nlet shadow=f(\"literal\")\n", "mode", "Choice",
			"enum Choice{text=\"wire\"}\nfunction f(mode:Text)->Text{return mode.text}\nlet selected:Choice=Choice.text\nlet shadow=f(\"literal\")\n", 3},
		{"enum_spacing_no_eof_newline", "enum §mode{Ready=\"wire\"}\nlet selected:mode=mode /* mode */ . Ready", "mode", "Choice",
			"enum Choice{Ready=\"wire\"}\nlet selected:Choice=Choice /* mode */ . Ready", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, offset := nextTypeRenameLSPMarked(t, tc.marked)
			params := nextTypeRenameLSPParams(p15LSPURI, 7, code, offset, tc.newName)
			messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(p15LSPURI, 7, code),
				p15Request("rename", nextTypeRenameMethod, params), p15Request("repeat", nextTypeRenameMethod, params))
			result := p15Result(t, messages, "rename")
			actual := nextTypeRenameLSPApply(t, result, p15LSPURI, 7, code, tc.oldName, tc.newName, tc.count)
			nextTypeRenameLSPJSON(t, "source-and-edits.json", map[string]any{"source": code, "position": params["position"], "actual": actual, "expected": tc.expected, "result": result})
			if actual != tc.expected || !p15E06JSONEqual(result, p15Result(t, messages, "repeat")) {
				t.Fatalf("exact source splice changed or server mutated current source:\nactual=%q\nexpected=%q", actual, tc.expected)
			}
			if len(messages) != 4 {
				t.Fatalf("unexpected publication/apply request: %#v", messages)
			}
		})
	}
}

func TestNEXTLSPTypeRenameMalformedRequests(t *testing.T) {
	code := "/* 🍒 */ type Label=Text\nlet value:Label=\"x\"\n"
	offset := strings.Index(code, "Label")
	for _, name := range []string{
		"null_params", "array_params", "missing_document", "null_document", "missing_uri", "null_uri", "empty_uri", "numeric_uri", "unknown_uri",
		"missing_version", "null_version", "fractional_version", "decimal_version", "string_version", "boolean_version", "overflow_version", "above_lsp_integer", "below_lsp_integer",
		"missing_position", "null_position", "missing_line", "null_line", "fractional_line", "negative_line", "outside_line",
		"missing_character", "null_character", "fractional_character", "negative_character", "outside_character", "split_surrogate",
		"missing_name", "null_name", "numeric_name",
	} {
		t.Run(name, func(t *testing.T) {
			params := nextTypeRenameLSPParams(p15LSPURI, 7, code, offset, "Title")
			document := params["textDocument"].(map[string]any)
			position := params["position"].(map[string]int)
			var raw any = params
			switch name {
			case "null_params":
				raw = nil
			case "array_params":
				raw = []any{}
			case "missing_document":
				delete(params, "textDocument")
			case "null_document":
				params["textDocument"] = nil
			case "missing_uri":
				delete(document, "uri")
			case "null_uri":
				document["uri"] = nil
			case "empty_uri":
				document["uri"] = ""
			case "numeric_uri":
				document["uri"] = 4
			case "unknown_uri":
				document["uri"] = "file:///not-open.cherri"
			case "missing_version":
				delete(document, "version")
			case "null_version":
				document["version"] = nil
			case "fractional_version":
				document["version"] = 7.5
			case "decimal_version":
				document["version"] = json.Number("7.0")
			case "string_version":
				document["version"] = "7"
			case "boolean_version":
				document["version"] = true
			case "overflow_version":
				document["version"] = json.Number("9223372036854775808")
			case "above_lsp_integer":
				document["version"] = json.Number("2147483648")
			case "below_lsp_integer":
				document["version"] = json.Number("-2147483649")
			case "missing_position":
				delete(params, "position")
			case "null_position":
				params["position"] = nil
			case "missing_line":
				delete(position, "line")
			case "null_line":
				params["position"] = map[string]any{"line": nil, "character": position["character"]}
			case "fractional_line":
				params["position"] = map[string]any{"line": 0.5, "character": position["character"]}
			case "negative_line":
				position["line"] = -1
			case "outside_line":
				position["line"] = 100
			case "missing_character":
				delete(position, "character")
			case "null_character":
				params["position"] = map[string]any{"line": position["line"], "character": nil}
			case "fractional_character":
				params["position"] = map[string]any{"line": position["line"], "character": 1.5}
			case "negative_character":
				position["character"] = -1
			case "outside_character":
				position["character"] = 1000
			case "split_surrogate":
				position["line"], position["character"] = 0, 4
			case "missing_name":
				delete(params, "newName")
			case "null_name":
				params["newName"] = nil
			case "numeric_name":
				params["newName"] = 2
			}
			messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(p15LSPURI, 7, code),
				p15Request("bad", nextTypeRenameMethod, raw),
				p15Request("after", nextTypeRenameMethod, nextTypeRenameLSPParams(p15LSPURI, 7, code, offset, "Title")))
			nextTypeRenameLSPError(t, messages, "bad", -32602)
			if got := nextTypeRenameLSPApply(t, p15Result(t, messages, "after"), p15LSPURI, 7, code, "Label", "Title", 2); got != strings.ReplaceAll(code, "Label", "Title") {
				t.Fatal("malformed request damaged a later request", got)
			}
		})
	}
}

func TestNEXTLSPTypeRenameSemanticRefusals(t *testing.T) {
	for _, tc := range []struct{ name, marked, next string }{
		{"alias_collision", "type §Label=Text\ntype Title=Text\nlet value:Label=\"x\"", "Title"},
		{"enum_capture", "enum §Mode{One=\"one\"}\nfunction f(Choice:Text)->Text{return Choice}\nlet v:Mode=.One", "Choice"},
		{"primitive", "type §Label=Text\nlet value:Label=\"x\"", "Text"},
		{"reserved", "type §Label=Text\nlet value:Label=\"x\"", "if"},
		{"action", "type §Label=Text\nlet value:Label=\"x\"", "show"},
		{"invalid_name", "type §Label=Text\nlet value:Label=\"x\"", "bad.name"},
		{"empty_name", "type §Label=Text\nlet value:Label=\"x\"", ""},
		{"member", "enum Mode{Re§ady=\"wire\"}\nlet v:Mode=.Ready", "Choice"},
		{"member_use", "enum Mode{Ready=\"wire\"}\nlet v:Mode=Mode.Re§ady", "Choice"},
		{"raw_value", "enum Mode{Ready=\"Mo§de\"}\nlet v:Mode=.Ready", "Choice"},
		{"literal", "type Label=Text\nlet value:Label=\"La§bel\"", "Title"},
		{"comment", "type Label=Text\n// La§bel\nlet value:Label=\"x\"", "Title"},
		{"value_namespace", "type Label=Text\nlet Label=\"x\"\ntext(La§bel)", "Title"},
		{"unresolved", "type §Label=Missing\nlet value:Label=\"x\"", "Title"},
		{"incomplete", "type §Label=Text\nlet value:Label=", "Title"},
		{"ambiguous", "type §Mode=Text\nenum Mode{One=\"one\"}\nlet value:Mode=\"one\"", "Choice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, offset := nextTypeRenameLSPMarked(t, tc.marked)
			messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(p15LSPURI, 7, code),
				p15Request("refused", nextTypeRenameMethod, nextTypeRenameLSPParams(p15LSPURI, 7, code, offset, tc.next)))
			nextTypeRenameLSPError(t, messages, "refused", -32803)
			if len(messages) != 3 {
				t.Fatal("refusal sent a partial edit or unsolicited apply request")
			}
		})
	}
}

func TestNEXTLSPTypeRenameVersionLifecycle(t *testing.T) {
	code := "type Label=Text\nlet value:Label=\"x\"\n"
	updated := "// 🍒 current\r\n" + strings.ReplaceAll(code, "\n", "\r\n")
	request := func(id string, version int, source, name string) map[string]any {
		return p15Request(id, nextTypeRenameMethod, nextTypeRenameLSPParams(p15LSPURI, version, source, strings.Index(source, "Label"), name))
	}
	messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(p15LSPURI, 7, code),
		request("old", 6, code, "Title"), request("future", 8, code, "Title"), request("current", 7, code, "Title"),
		nextTypeRenameLSPChange(p15LSPURI, 6, "type Different=Text"),
		request("ignored_old_change", 7, code, "Title"),
		nextTypeRenameLSPChange(p15LSPURI, 8, updated),
		request("stale_after_change", 7, updated, "Title"), request("new_current", 8, updated, "Title"),
		nextTypeRenameLSPClose(p15LSPURI), request("closed", 8, updated, "Title"),
		nextTypeRenameLSPOpen(p15LSPURI, 9, code),
		request("stale_reopen", 8, code, "Title"), request("reopened", 9, code, "Title"), request("noop", 9, code, "Label"))
	for _, id := range []string{"old", "future", "stale_after_change", "stale_reopen"} {
		t.Run(id, func(t *testing.T) { nextTypeRenameLSPError(t, messages, id, -32803) })
	}
	t.Run("closed", func(t *testing.T) { nextTypeRenameLSPError(t, messages, "closed", -32602) })
	for _, tc := range []struct {
		id, code string
		version  int
	}{{"current", code, 7}, {"ignored_old_change", code, 7}, {"new_current", updated, 8}, {"reopened", code, 9}} {
		t.Run(tc.id, func(t *testing.T) {
			got := nextTypeRenameLSPApply(t, p15Result(t, messages, tc.id), p15LSPURI, tc.version, tc.code, "Label", "Title", 2)
			if got != strings.ReplaceAll(tc.code, "Label", "Title") {
				t.Fatal("stale source or wrong version", got)
			}
		})
	}
	t.Run("same_name_empty_array", func(t *testing.T) {
		if got := nextTypeRenameLSPApply(t, p15Result(t, messages, "noop"), p15LSPURI, 9, code, "Label", "Label", 0); got != code {
			t.Fatal("no-op changed source")
		}
	})
	for _, version := range []int{0, -1} {
		t.Run(fmt.Sprintf("explicit_signed_version_%d", version), func(t *testing.T) {
			messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(p15LSPURI, version, code), request("signed", version, code, "Title"))
			nextTypeRenameLSPApply(t, p15Result(t, messages, "signed"), p15LSPURI, version, code, "Label", "Title", 2)
		})
	}
}

func TestNEXTLSPTypeRenameDocumentIsolation(t *testing.T) {
	dir := t.TempDir()
	pathA, pathB := filepath.Join(dir, "a.cherri"), filepath.Join(dir, "b.cherri")
	uriA := (&url.URL{Scheme: "file", Path: pathA}).String()
	uriB := (&url.URL{Scheme: "file", Path: pathB}).String()
	codeA := "type Label=Text\nlet a:Label=\"a\""
	codeB := "// שלום 🍒\r\ntype Label=Number\r\nlet b:Label=1"
	for path, code := range map[string]string{pathA: codeA, pathB: codeB} {
		if err := os.WriteFile(path, []byte(code), 0600); err != nil {
			t.Fatal(err)
		}
	}
	messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uriA, 5, codeA), nextTypeRenameLSPOpen(uriB, 8, codeB),
		p15Request("a", nextTypeRenameMethod, nextTypeRenameLSPParams(uriA, 5, codeA, strings.Index(codeA, "Label"), "Title")),
		p15Request("b", nextTypeRenameMethod, nextTypeRenameLSPParams(uriB, 8, codeB, strings.Index(codeB, "Label"), "Count")),
		p15Request("wrong_version", nextTypeRenameMethod, nextTypeRenameLSPParams(uriA, 8, codeA, strings.Index(codeA, "Label"), "Title")))
	if got := nextTypeRenameLSPApply(t, p15Result(t, messages, "a"), uriA, 5, codeA, "Label", "Title", 2); got != strings.ReplaceAll(codeA, "Label", "Title") {
		t.Fatal(got)
	}
	if got := nextTypeRenameLSPApply(t, p15Result(t, messages, "b"), uriB, 8, codeB, "Label", "Count", 2); got != strings.ReplaceAll(codeB, "Label", "Count") {
		t.Fatal(got)
	}
	nextTypeRenameLSPError(t, messages, "wrong_version", -32803)
	for path, code := range map[string]string{pathA: codeA, pathB: codeB} {
		bytes, err := os.ReadFile(path)
		if err != nil || string(bytes) != code {
			t.Fatalf("server wrote a source file: %s %v", path, err)
		}
	}
}

func TestNEXTLSPTypeRenameAuthorizedModules(t *testing.T) {
	dir := t.TempDir()
	modulePath := filepath.Join(dir, "kit.cherri")
	moduleURI := (&url.URL{Scheme: "file", Path: modulePath}).String()
	mainURI := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	module := "type Label=Text\nenum Mode{Ready=\"wire\"}\n"
	if err := os.WriteFile(modulePath, []byte(module), 0600); err != nil {
		t.Fatal(err)
	}
	for _, marked := range []string{
		"let value:kit.La§bel=\"x\"", "let value:kit.Mo§de=.Ready",
		"let value:kit.Mode=kit.Mo§de.Ready", "let value:kit.Mode=kit.Mode.Re§ady",
	} {
		t.Run(marked, func(t *testing.T) {
			code, offset := nextTypeRenameLSPMarked(t, "import \"./kit.cherri\" as kit\n"+marked)
			messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(mainURI, 2, code),
				p15Request("imported", nextTypeRenameMethod, nextTypeRenameLSPParams(mainURI, 2, code, offset, "Changed")))
			nextTypeRenameLSPError(t, messages, "imported", -32803)
		})
	}
	t.Run("current_overlay_and_access", func(t *testing.T) {
		code := "import \"./kit.cherri\" as kit\ntype Local=kit.Label\nlet value:Local=\"text\""
		params := nextTypeRenameLSPParams(mainURI, 4, code, strings.Index(code, "Local"), "Title")
		denied := "import \"../private.cherri\" as private\ntype Label=Text\nlet value:Label=\"x\""
		messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(mainURI, 4, code),
			p15Request("disk", nextTypeRenameMethod, params),
			nextTypeRenameLSPOpen(moduleURI, 1, "type Label=Number\n"),
			p15Request("overlay_changed", nextTypeRenameMethod, params),
			nextTypeRenameLSPClose(moduleURI), p15Request("disk_again", nextTypeRenameMethod, params),
			nextTypeRenameLSPOpen(moduleURI, 2, module), p15Request("overlay_reopened", nextTypeRenameMethod, params),
			p15Request("import_alias_collision", nextTypeRenameMethod, nextTypeRenameLSPParams(mainURI, 4, code, strings.Index(code, "Local"), "kit")),
			nextTypeRenameLSPChange(mainURI, 5, denied),
			p15Request("access_denied", nextTypeRenameMethod, nextTypeRenameLSPParams(mainURI, 5, denied, strings.Index(denied, "Label"), "Title")))
		for _, id := range []string{"disk", "disk_again", "overlay_reopened"} {
			got := nextTypeRenameLSPApply(t, p15Result(t, messages, id), mainURI, 4, code, "Local", "Title", 2)
			if got != strings.ReplaceAll(code, "Local", "Title") {
				t.Fatal("wrong authorized graph or source", got)
			}
		}
		for _, id := range []string{"overlay_changed", "import_alias_collision", "access_denied"} {
			nextTypeRenameLSPError(t, messages, id, -32803)
		}
	})
	bytes, err := os.ReadFile(modulePath)
	if err != nil || string(bytes) != module {
		t.Fatal("imported module was modified")
	}
}

func TestNEXTLSPTypeRenameStandardRouteUnchanged(t *testing.T) {
	code := "type Label=Text\nlet value:Label=\"Label\"\ntext(value)\n"
	offset := strings.Index(code, "Label")
	oldParams := map[string]any{"textDocument": map[string]any{"uri": p15LSPURI}, "position": p15E06Position(code, offset), "newName": "Title"}
	valueOffset := strings.Index(code, "value")
	valueParams := map[string]any{"textDocument": map[string]any{"uri": p15LSPURI}, "position": p15E06Position(code, valueOffset), "newName": "renamed"}
	messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(p15LSPURI, 7, code),
		p15Request("old_alias_before", "textDocument/rename", oldParams),
		p15Request("new_alias", nextTypeRenameMethod, nextTypeRenameLSPParams(p15LSPURI, 7, code, offset, "Title")),
		p15Request("old_alias_after", "textDocument/rename", oldParams),
		p15Request("old_value", "textDocument/rename", valueParams),
		p15Request("unknown", nextTypeRenameMethod+"Other", map[string]any{}))
	if p15Result(t, messages, "old_alias_before") != nil || p15Result(t, messages, "old_alias_after") != nil {
		t.Fatal("standard Rename acquired the explicit type capability")
	}
	nextTypeRenameLSPApply(t, p15Result(t, messages, "new_alias"), p15LSPURI, 7, code, "Label", "Title", 2)
	value := p15Object(t, p15Result(t, messages, "old_value"))
	changes := p15Object(t, value["changes"])
	if len(value) != 1 || len(changes) != 1 {
		t.Fatal("old WorkspaceEdit response shape changed")
	}
	want := []any{
		map[string]any{"range": p15E06Range(code, valueOffset, len("value")), "newText": "renamed"},
		map[string]any{"range": p15E06Range(code, strings.LastIndex(code, "value"), len("value")), "newText": "renamed"},
	}
	if !p15E06JSONEqual(changes[p15LSPURI], want) {
		t.Fatal("old value Rename changed", changes)
	}
	caps := p15Object(t, p15Object(t, p15Result(t, messages, "init"))["capabilities"])
	// Document highlighting adds one navigation capability; the standard
	// rename contract and the exact capability count remain checked.
	if len(caps) != 11 || caps["referencesProvider"] != true || caps["documentSymbolProvider"] != true || caps["documentHighlightProvider"] != true || caps["positionEncoding"] != "utf-16" || caps["renameProvider"] != true {
		t.Fatal("original initialize capability contract changed", caps)
	}
	nextTypeRenameLSPError(t, messages, "unknown", -32601)
}

func TestNEXTLSPTypeRenameNotificationsAndShutdown(t *testing.T) {
	code := "type Label=Text\nlet value:Label=\"x\""
	params := nextTypeRenameLSPParams(p15LSPURI, 7, code, strings.Index(code, "Label"), "Title")
	messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(p15LSPURI, 7, code),
		map[string]any{"jsonrpc": "2.0", "method": nextTypeRenameMethod, "params": params},
		map[string]any{"jsonrpc": "2.0", "id": json.Number("9007199254740993"), "method": nextTypeRenameMethod, "params": params},
		p15Request("rename", nextTypeRenameMethod, params),
		p15Request("shutdown", "shutdown", nil), p15Request("after_shutdown", nextTypeRenameMethod, params),
		map[string]any{"jsonrpc": "2.0", "method": "exit"})
	if len(messages) != 6 {
		t.Fatalf("unexpected response to notification or lost request: %#v", messages)
	}
	nextTypeRenameLSPApply(t, p15Result(t, messages, "rename"), p15LSPURI, 7, code, "Label", "Title", 2)
	if p15Result(t, messages, "shutdown") != nil {
		t.Fatal("shutdown result changed")
	}
	nextTypeRenameLSPError(t, messages, "after_shutdown", -32600)
}

func TestNEXTLSPTypeRenameClampedPositionCannotSelectSymbol(t *testing.T) {
	code := "type Label=Text"
	params := nextTypeRenameLSPParams(p15LSPURI, 7, code, strings.Index(code, "Label")+1, "Title")
	// The original coordinate adapter clamps this to the real declaration.
	// A refactoring request must reject it instead of editing another line.
	params["position"].(map[string]int)["line"] = 100
	messages := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(p15LSPURI, 7, code),
		p15Request("clamped", nextTypeRenameMethod, params))
	nextTypeRenameLSPError(t, messages, "clamped", -32602)
}
