package service

import (
	"testing"
)

// Every marked occurrence belongs to the one authored declaration. Count
// expressions and loop-index declarations can spell the same name while
// retaining different lexical owners.
func TestRepeatIndexDeclarationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, symbol, replacement, marked string
	}{
		{"modern_inner", "count", "loopIndex", "let count=3\nrepeat count as «count» {show(«count»)}\nshow(count)\n"},
		{"modern_outer", "count", "total", "let «count»=3\nrepeat «count» as count {show(count)}\nshow(«count»)\n"},
		{"expression_inner", "count", "loopIndex", "let count=3\nrepeat count + count as «count» {show(«count»)}\nshow(count)\n"},
		{"expression_outer", "count", "total", "let «count»=3\nrepeat «count» + «count» as count {show(count)}\nshow(«count»)\n"},
		{"unicode_crlf", "מונה", "index", "// 🍒 e\u0301\r\nlet מונה=3\r\nrepeat מונה as «מונה» {show(«מונה»)}\r\nshow(מונה)\r\n"},
		{"legacy_inner", "count", "loopIndex", "let count=3\nrepeat «count» for count {show(«count»)}\nshow(count)\n"},
		{"legacy_outer", "count", "total", "let «count»=3\nrepeat count for «count» {show(count)}\nshow(«count»)\n"},
		{"distinct_names", "index", "loopIndex", "let count=3\nrepeat count as «index» {show(«index»)}\nshow(count)\n"},
		{"without_index", "count", "total", "let «count»=3\nrepeat «count» {show(«count»)}\nshow(«count»)\n"},
		{"nested_shadow", "count", "innerIndex", "let count=3\nrepeat count as count {repeat count as «count» {show(«count»)}\nshow(count)}\nshow(count)\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const uri = "untitled:repeat-index-scope"
			code, expected, offsets := p15E03MarkedSource(tc.marked, tc.symbol, tc.replacement)
			svc := NewService(nil)
			svc.OpenDocument(uri, 9, code)
			p15E03Healthy(t, svc, uri)
			for _, offset := range offsets {
				position := p15EditorExpectedPosition(code, offset)
				definition := svc.Definition(uri, position.Line, position.Column)
				if definition == nil || definition.Start.ByteOffset != offsets[0] ||
					definition.End.ByteOffset != offsets[0]+len(tc.symbol) {
					t.Errorf("reference at %d selected wrong declaration: %+v, want [%d,%d)",
						offset, definition, offsets[0], offsets[0]+len(tc.symbol))
				}
			}
			position := p15EditorExpectedPosition(code, offsets[len(offsets)-1])
			references, err := svc.FindSymbolReferencesUTF16(uri, 9, position.LSPLine(), position.LSPCharacterColumn(), true)
			if err != nil {
				t.Errorf("original reference request failed: %v", err)
			} else {
				if len(references.Locations) != len(offsets) {
					t.Errorf("reference locations=%+v, expected declaration/use offsets=%v", references.Locations, offsets)
				} else {
					for i, location := range references.Locations {
						if location.URI != uri || location.Name != tc.symbol ||
							location.Span.Start.ByteOffset != offsets[i] ||
							location.Span.End.ByteOffset != offsets[i]+len(tc.symbol) ||
							location.Declaration != (i == 0) {
							t.Errorf("wrong source-bound reference %d: %+v, expected offset %d", i, location, offsets[i])
						}
					}
				}
				if len(references.Documents) != 1 || references.Documents[0].Text != code ||
					references.Documents[0].Version == nil || *references.Documents[0].Version != 9 {
					t.Errorf("reference request changed the original snapshot: %+v", references.Documents)
				}
			}
			actual, edits, err := svc.Rename(uri, position.Line, position.Column, tc.replacement)
			if err != nil {
				t.Fatalf("rename failed: %v", err)
			}
			if err := p15E03RenameError(code, uri, tc.symbol, tc.replacement, actual, expected, edits, offsets); err != nil {
				t.Fatal(err)
			}
			if svc.DocumentVersion(uri) != 9 {
				t.Fatal("navigation/rename mutated the original document")
			}
			svc.ChangeDocument(uri, 10, actual)
			p15E03Healthy(t, svc, uri)
		})
	}
}
