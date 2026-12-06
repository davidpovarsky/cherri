package lsp

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/language/service"
)

func TestNEXTTypeAliasWireKindAndUTF16(t *testing.T) {
	s := service.NewService(nil)
	code := "/* 🍒 שלום */ type Local=Text\n/* 🍒 */ let value:Local=\"x\"\n"
	uri := "file:///tmp/cherri-next-type-wire/main.cherri"
	s.OpenDocument(uri, 1, code)
	line := 2
	column := utf8.RuneCountInString("/* 🍒 */ let value:Lo") + 1
	items := s.Complete(uri, line, column)
	var selected map[string]any
	for _, item := range completionWireItems(items) {
		if item["label"] == "Local" {
			selected = item
		}
	}
	if selected == nil || selected["kind"] != 7 {
		t.Fatalf("alias must use Class wire kind with original service type kind: %+v", selected)
	}
	edit, ok := selected["textEdit"].(map[string]any)
	if !ok || edit["newText"] != "Local" {
		t.Fatalf("missing type edit: %+v", selected)
	}
	start := len(utf16.Encode([]rune("/* 🍒 */ let value:")))
	want := map[string]any{
		"start": map[string]int{"line": 1, "character": start},
		"end":   map[string]int{"line": 1, "character": start + 5},
	}
	if !reflect.DeepEqual(edit["range"], want) {
		t.Fatalf("UTF16 complete-token range=%v want=%v", edit["range"], want)
	}
	hover := s.Hover(uri, line, column)
	if hover == nil || !strings.Contains(hover.Contents, "type Local = Text") ||
		!reflect.DeepEqual(wireRange(hover.Span), want) {
		t.Fatalf("UTF16 hover mismatch: %+v", hover)
	}
	target := s.DefinitionLocation(uri, line, column)
	if target == nil || target.URI != uri {
		t.Fatalf("declaration URI mismatch: %+v", target)
	}
	declStart := len(utf16.Encode([]rune("/* 🍒 שלום */ type ")))
	declWant := map[string]any{
		"start": map[string]int{"line": 0, "character": declStart},
		"end":   map[string]int{"line": 0, "character": declStart + 5},
	}
	if !reflect.DeepEqual(wireRange(target.Span), declWant) {
		t.Fatalf("declaration UTF16 range=%v want=%v", wireRange(target.Span), declWant)
	}
}

func TestNEXTTypeAliasWireExistingOrdinals(t *testing.T) {
	cases := []struct {
		name          string
		kind          service.CompletionItemKind
		ordinal, wire int
	}{
		{"function", service.CompletionKindFunction, 0, 3},
		{"variable", service.CompletionKindVariable, 1, 6},
		{"parameter", service.CompletionKindParameter, 2, 5},
		{"enum", service.CompletionKindEnum, 3, 20},
		{"keyword", service.CompletionKindKeyword, 4, 14},
		{"snippet", service.CompletionKindSnippet, 5, 15},
		{"type", service.CompletionKindType, 6, 7},
		{"unknown", service.CompletionItemKind(91), 91, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if int(tc.kind) != tc.ordinal {
				t.Fatalf("service ordinal changed: %d", tc.kind)
			}
			got := completionWireItems([]service.CompletionItem{{Label: tc.name, Kind: tc.kind}})
			if len(got) != 1 || got[0]["kind"] != tc.wire {
				t.Fatalf("wire contract changed: %+v", got)
			}
		})
	}
}
