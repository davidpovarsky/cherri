package lsp

import (
	"bytes"
	"strings"
	"testing"
)

func TestOneWire(t *testing.T) {
	const code = "const שם = \"Ada\"\r\nshow(\"🧭 {שם}\")\r\n"
	var input, output bytes.Buffer
	frame := func(m map[string]any) { input.Write(p15Frame(t, m)) }
	frame(p15Request("init", "initialize", map[string]any{}))
	open := func(version int, text string) {
		frame(map[string]any{"jsonrpc": "2.0", "method": "textDocument/didOpen", "params": map[string]any{"textDocument": map[string]any{"uri": p15LSPURI, "version": version, "text": text}}})
	}
	open(1, code)
	start := p15UTF16("show(\"🧭 {")
	for _, method := range []string{"hover", "definition", "rename", "documentSymbol", "formatting"} {
		params := p15PositionParams(1, start)
		params["newName"] = "אור"
		frame(p15Request(method, "textDocument/"+method, params))
	}
	open(2, `splitText("🧭", ",")`)
	params := p15PositionParams(0, 0)
	params["range"] = map[string]any{"start": map[string]int{"line": 0, "character": 0}, "end": map[string]int{"line": 0, "character": 20}}
	frame(p15Request("fix", "textDocument/codeAction", params))
	open(3, `formatDate(currentDate(), dateFormat: .sh`)
	for _, method := range []string{"signatureHelp", "completion"} {
		frame(p15Request(method, "textDocument/"+method, p15PositionParams(0, len(`formatDate(currentDate(), dateFormat: .sh`))))
	}
	server := NewServer(&input, &output, nil)
	server.ConfigureOne(true, nil)
	if err := server.Run(); err != nil {
		t.Fatal(err)
	}
	messages := p15DecodeFrames(t, output.Bytes())
	result := func(id string) any { return p15Result(t, messages, id) }
	obj := func(v any) map[string]any { return p15Object(t, v) }
	first := func(v any) map[string]any { return obj(p15Array(t, v)[0]) }
	p15AssertRange(t, obj(result("hover"))["range"], 1, start, 1, start+2)
	p15AssertRange(t, obj(result("definition"))["range"], 0, 6, 0, 8)
	edits := p15Array(t, obj(obj(result("rename"))["changes"])[p15LSPURI])
	if len(edits) != 2 || obj(edits[1])["newText"] != "אור" {
		t.Fatal(edits)
	}
	p15AssertRange(t, obj(edits[1])["range"], 1, start, 1, start+2)
	p15AssertRange(t, first(result("formatting"))["range"], 0, 0, 2, 0)
	if first(result("documentSymbol"))["name"] != "שם" {
		t.Fatal("symbol")
	}
	edit := first(obj(obj(first(result("fix"))["edit"])["changes"])[p15LSPURI])
	if edit["newText"] != "separator: " {
		t.Fatal(edit)
	}
	pos := p15UTF16(`splitText("🧭", `)
	p15AssertRange(t, edit["range"], 0, pos, 0, pos)
	if obj(result("signatureHelp"))["activeParameter"] != float64(1) {
		t.Fatal("signature")
	}
	if first(result("completion"))["label"] != ".short" {
		t.Fatal("completion")
	}
	if !strings.Contains(output.String(), "E_ONE_POSITION") {
		t.Fatal("missing diagnostic")
	}
}
