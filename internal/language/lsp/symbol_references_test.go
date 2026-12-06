package lsp

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestFINALReferencesLSPBasic(t *testing.T) {
	const uri = "untitled:references"
	const code = "let value=1\nlet other=value\n"
	var frames = nextTypeRenameLSPExchange(t,
		nextTypeRenameLSPOpen(uri, 7, code),
		p15Request("refs", "cherri/findReferences", map[string]any{
			"textDocument": map[string]any{"uri": uri, "version": 7},
			"position":     map[string]any{"line": 0, "character": 5},
			"context":      map[string]any{"includeDeclaration": true},
		}))
	var count int
	for _, frame := range frames {
		if frame["id"] != "refs" {
			continue
		}
		count++
		if frame["error"] != nil {
			t.Fatalf("reference request failed: %v", frame)
		}
		var result = p15Object(t, frame["result"])
		if result["coverage"] != "authorized-import-closure" {
			t.Fatalf("missing explicit coverage: %v", result)
		}
		if len(p15Array(t, result["locations"])) != 2 {
			t.Fatalf("wrong references: %v", result)
		}
	}
	if count != 1 {
		t.Fatalf("responses=%d", count)
	}
}

func finalReferenceLSPParams(uri string, version int, code string, offset int, include bool) map[string]any {
	return map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": version},
		"position":     p15E06Position(code, offset),
		"context":      map[string]any{"includeDeclaration": include},
	}
}

func TestFINALReferencesLSPExactSnapshots(t *testing.T) {
	const uri = "untitled:references-unicode"
	const code = "/* 👩‍💻e\u0301 שלום */ let שם=\"שם\"\r\nlet result=שם\r\n"
	var position = strings.Index(code, "שם")
	var request = finalReferenceLSPParams(uri, 7, code, position, true)
	var frames = nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
		p15Request("refs", "cherri/findReferences", request),
		p15Request("repeat", "cherri/findReferences", request))
	var result = p15Object(t, p15Result(t, frames, "refs"))
	if !p15E06JSONEqual(result, p15Result(t, frames, "repeat")) {
		t.Fatal("request mutated live state")
	}
	if len(frames) != 4 {
		t.Fatalf("unexpected mutation/publication: %v", frames)
	}
	var locations = p15Array(t, result["locations"])
	if len(locations) != 2 {
		t.Fatalf("expected declaration plus use: %v", locations)
	}
	var expected = []int{strings.Index(code, "שם"), strings.LastIndex(code, "שם")}
	for i, value := range locations {
		var location = p15Object(t, value)
		var span = p15Object(t, location["range"])
		var start, err = p15E06ByteOffset(code, span["start"])
		if err != nil {
			t.Fatal(err)
		}
		var end, endErr = p15E06ByteOffset(code, span["end"])
		if endErr != nil {
			t.Fatal(endErr)
		}
		if location["uri"] != uri || start != expected[i] || code[start:end] != "שם" || location["declaration"] != (i == 0) {
			t.Fatalf("wrong exact range: %v", location)
		}
	}
	var documents = p15Array(t, result["documents"])
	if len(documents) != 1 {
		t.Fatal("missing source snapshot")
	}
	var document = p15Object(t, documents[0])
	if document["uri"] != uri || document["version"] != float64(7) || document["text"] != code ||
		document["sha256"] != fmt.Sprintf("%x", sha256.Sum256([]byte(code))) {
		t.Fatalf("wrong snapshot %v", document)
	}
}

func TestFINALReferencesLSPMalformedAndStale(t *testing.T) {
	const uri = "untitled:references-invalid"
	const code = "/* 🍒 */ let value=1\nlet other=value\n"
	var offset = strings.Index(code, "value")
	var cases = []struct {
		name   string
		change func(map[string]any)
		code   int
	}{
		{"missing_version", func(p map[string]any) { delete(p["textDocument"].(map[string]any), "version") }, -32602},
		{"null_version", func(p map[string]any) { p["textDocument"].(map[string]any)["version"] = nil }, -32602},
		{"fraction_version", func(p map[string]any) { p["textDocument"].(map[string]any)["version"] = 1.5 }, -32602},
		{"stale_version", func(p map[string]any) { p["textDocument"].(map[string]any)["version"] = 6 }, -32803},
		{"overflow_version", func(p map[string]any) { p["textDocument"].(map[string]any)["version"] = int64(1) << 35 }, -32602},
		{"missing_document", func(p map[string]any) { delete(p, "textDocument") }, -32602},
		{"unknown_document", func(p map[string]any) { p["textDocument"].(map[string]any)["uri"] = "untitled:unknown" }, -32602},
		{"empty_uri", func(p map[string]any) { p["textDocument"].(map[string]any)["uri"] = "" }, -32602},
		{"missing_position", func(p map[string]any) { delete(p, "position") }, -32602},
		{"negative_line", func(p map[string]any) { p["position"] = map[string]any{"line": -1, "character": 0} }, -32602},
		{"huge_line", func(p map[string]any) { p["position"] = map[string]any{"line": 99, "character": 0} }, -32602},
		{"huge_column", func(p map[string]any) { p["position"] = map[string]any{"line": 0, "character": 999} }, -32602},
		{"split_surrogate", func(p map[string]any) { p["position"] = map[string]any{"line": 0, "character": 4} }, -32602},
		{"missing_character", func(p map[string]any) { p["position"] = map[string]any{"line": 0} }, -32602},
		{"missing_context", func(p map[string]any) { delete(p, "context") }, -32602},
		{"null_context", func(p map[string]any) { p["context"] = nil }, -32602},
		{"missing_include", func(p map[string]any) { p["context"] = map[string]any{} }, -32602},
		{"null_include", func(p map[string]any) { p["context"] = map[string]any{"includeDeclaration": nil} }, -32602},
		{"nonboolean_include", func(p map[string]any) { p["context"] = map[string]any{"includeDeclaration": 1} }, -32602},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var params = finalReferenceLSPParams(uri, 7, code, offset, true)
			test.change(params)
			var frames = nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code), p15Request("refs", "cherri/findReferences", params))
			nextTypeRenameLSPError(t, frames, "refs", test.code)
		})
	}
}

func TestFINALReferencesLSPChangeAndClose(t *testing.T) {
	const uri = "untitled:references-changes"
	const code = "let value=1\nlet result=value\n"
	const updated = "// changed 🍒\nlet value=1\nlet result=value\n"
	var params = finalReferenceLSPParams(uri, 7, code, strings.Index(code, "value"), false)
	var next = finalReferenceLSPParams(uri, 8, updated, strings.Index(updated, "value"), false)
	var frames = nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 7, code),
		p15Request("before", "cherri/findReferences", params),
		map[string]any{"jsonrpc": "2.0", "method": "textDocument/didChange", "params": map[string]any{"textDocument": map[string]any{"uri": uri, "version": 8}, "contentChanges": []any{map[string]any{"text": updated}}}},
		p15Request("stale", "cherri/findReferences", params),
		p15Request("after", "cherri/findReferences", next),
		map[string]any{"jsonrpc": "2.0", "method": "textDocument/didClose", "params": map[string]any{"textDocument": map[string]any{"uri": uri}}},
		p15Request("closed", "cherri/findReferences", next))
	nextTypeRenameLSPError(t, frames, "stale", -32803)
	nextTypeRenameLSPError(t, frames, "closed", -32602)
	var before = p15Object(t, p15Result(t, frames, "before"))
	var after = p15Object(t, p15Result(t, frames, "after"))
	for _, result := range []map[string]any{before, after} {
		var locations = p15Array(t, result["locations"])
		if len(locations) != 1 || p15Object(t, locations[0])["declaration"] != false {
			t.Fatal("includeDeclaration false was ignored")
		}
	}
	var document = p15Object(t, p15Array(t, after["documents"])[0])
	if document["text"] != updated || document["version"] != float64(8) {
		t.Fatal("old source snapshot returned after change")
	}
}
