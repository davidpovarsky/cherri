package lsp

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func p15ModuleWireOpen(uri, code string, version int) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "method": "textDocument/didOpen", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": version, "languageId": "cherri", "text": code}}}
}
func p15ModuleWireChange(uri, code string, version int) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "method": "textDocument/didChange", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": version}, "contentChanges": []any{map[string]any{"text": code}}}}
}
func p15ModuleWireClose(uri string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "method": "textDocument/didClose", "params": map[string]any{"textDocument": map[string]any{"uri": uri}}}
}
func p15ModuleWirePosition(uri, code string, offset int) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": uri}, "position": p15E06Position(code, offset)}
}
func p15ModuleWireExchange(t *testing.T, messages ...map[string]any) []map[string]any {
	t.Helper()
	var input, output bytes.Buffer
	input.Write(p15Frame(t, p15Request("init", "initialize", map[string]any{"capabilities": map[string]any{"general": map[string]any{"positionEncodings": []string{"utf-16"}}}})))
	for _, message := range messages {
		input.Write(p15Frame(t, message))
	}
	if err := NewServer(p15ByteReader{&input}, &output, schema.DefaultRegistry()).Run(); err != nil {
		t.Fatal(err)
	}
	return p15DecodeFrames(t, output.Bytes())
}

func TestP15ModuleLSPOriginalDefiningURI(t *testing.T) {
	dir := t.TempDir()
	module := "/* 🙂 מקור */ function echo(value: Text, count: Number = 1) -> Text { return value }\nfunction extra(value: Text) -> Text { return value }\n"
	modulePath := filepath.Join(dir, "lib café.cherri")
	if err := os.WriteFile(modulePath, []byte(module), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	target := (&url.URL{Scheme: "file", Path: modulePath}).String()
	code := "import \"./lib café.cherri\" as Kit\nshow(f\"🙂שלום {Kit.echo(\"x\")}\")\nKit.echo(value: \"x\", count: 2)\n"
	member := strings.Index(code, "Kit.echo") + 4
	argument := strings.Index(code, "count: 2") + len("count: 2")
	incomplete := "import \"./lib café.cherri\" as Kit\nKit.ec"
	messages := p15ModuleWireExchange(t,
		p15ModuleWireOpen(uri, code, 1),
		p15Request("definition", "textDocument/definition", p15ModuleWirePosition(uri, code, member+1)),
		p15Request("hover", "textDocument/hover", p15ModuleWirePosition(uri, code, member+1)),
		p15Request("signature", "textDocument/signatureHelp", p15ModuleWirePosition(uri, code, argument)),
		p15ModuleWireChange(uri, incomplete, 2),
		p15Request("completion", "textDocument/completion", p15ModuleWirePosition(uri, incomplete, len(incomplete))),
	)
	definition := p15Result(t, messages, "definition")
	want := map[string]any{"uri": target, "range": p15E06Range(module, strings.Index(module, "echo"), 4)}
	if !p15E06JSONEqual(definition, want) {
		t.Fatalf("foreign coordinates mislabeled or wrong UTF16 definition: got=%#v want=%#v", definition, want)
	}
	hover := p15Object(t, p15Result(t, messages, "hover"))
	if !p15E06JSONEqual(hover["range"], p15E06Range(code, member, 4)) {
		t.Fatal("hover must retain caller's exact UTF16 member range", hover)
	}
	contents := p15Object(t, hover["contents"])
	if !strings.Contains(contents["value"].(string), "function Kit.echo(value: Text, count: Number) -> Text") {
		t.Fatal("wrong imported function signature", hover)
	}
	signature := p15Object(t, p15Result(t, messages, "signature"))
	if signature["activeParameter"] != float64(1) {
		t.Fatal("named argument ownership lost", signature)
	}
	signatures := p15Array(t, signature["signatures"])
	if p15Object(t, signatures[0])["label"] != "function Kit.echo(value: Text, count: Number) -> Text" {
		t.Fatal("wrong defining annotations", signature)
	}
	completion := p15Array(t, p15Result(t, messages, "completion"))
	if len(completion) != 2 {
		t.Fatal("module namespace completion leaked or missing", completion)
	}
	for i, label := range []string{"echo", "extra"} {
		item := p15Object(t, completion[i])
		edit := p15Object(t, item["textEdit"])
		if item["label"] != label || edit["newText"] != label || !p15E06JSONEqual(edit["range"], p15E06Range(incomplete, len(incomplete)-2, 2)) {
			t.Fatalf("completion changed authored alias or wrong member: %#v", item)
		}
	}
}

func TestP15ModuleLSPOverlayChangeCloseReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lib.cherri")
	disk := "function echo(value: Text) -> Text { return value }\n"
	if err := os.WriteFile(path, []byte(disk), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	target := (&url.URL{Scheme: "file", Path: path}).String()
	code := "import \"./lib.cherri\" as lib\nlib.echo(\"x\")"
	overlay := "\n\n/* 🙂 */ function echo(value: Number) -> Number { return value }\n"
	reopened := "\nfunction echo(value: Boolean) -> Boolean { return value }\n"
	params := p15ModuleWirePosition(uri, code, strings.Index(code, "lib.echo")+5)
	messages := p15ModuleWireExchange(t,
		p15ModuleWireOpen(uri, code, 1),
		p15Request("disk", "textDocument/definition", params),
		p15ModuleWireOpen(target, overlay, 10),
		p15Request("overlay", "textDocument/definition", params),
		p15ModuleWireChange(target, disk, 9),
		p15Request("stale", "textDocument/definition", params),
		p15ModuleWireClose(target),
		p15Request("closed", "textDocument/definition", params),
		p15ModuleWireOpen(target, reopened, 1),
		p15Request("reopened", "textDocument/definition", params),
	)
	for _, tc := range []struct{ id, text string }{{"disk", disk}, {"overlay", overlay}, {"stale", overlay}, {"closed", disk}, {"reopened", reopened}} {
		t.Run(tc.id, func(t *testing.T) {
			want := map[string]any{"uri": target, "range": p15E06Range(tc.text, strings.Index(tc.text, "echo"), 4)}
			if got := p15Result(t, messages, tc.id); !p15E06JSONEqual(got, want) {
				t.Fatalf("stale/closed overlay selected wrong actual file coordinates: got=%#v want=%#v", got, want)
			}
		})
	}
}
