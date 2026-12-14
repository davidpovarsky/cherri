package lsp

import (
	"sort"
	"testing"
)

func TestLSPRepeatIndexRenameUsesAuthoredDeclaration(t *testing.T) {
	const uri = "untitled:repeat-index-wire"
	const replacement = "loopIndex"
	const expected = "// 🍒\r\nlet מונה=3\r\nrepeat מונה as loopIndex {show(loopIndex)}\r\nshow(מונה)\r\n"
	code, ranges, cursor := documentHighlightSource(t,
		"// 🍒\r\nlet מונה=3\r\nrepeat מונה as «מונה» {show(«§מונה»)}\r\nshow(מונה)\r\n")
	params := documentHighlightParams(uri, code, cursor)
	rename := documentHighlightParams(uri, code, cursor)
	rename["newName"] = replacement
	frames := nextTypeRenameLSPExchange(t, nextTypeRenameLSPOpen(uri, 9, code),
		p15Request("before", documentHighlightMethod, params),
		p15Request("rename", "textDocument/rename", rename),
		p15Request("after", documentHighlightMethod, params))
	documentHighlightCheck(t, p15Result(t, frames, "before"), code, ranges)
	documentHighlightCheck(t, p15Result(t, frames, "after"), code, ranges)
	if !p15E06JSONEqual(p15Result(t, frames, "before"), p15Result(t, frames, "after")) {
		t.Fatal("rename request changed the original open document")
	}
	changes := p15Object(t, p15Object(t, p15Result(t, frames, "rename"))["changes"])
	if len(changes) != 1 || changes[uri] == nil {
		t.Fatalf("rename changed another document: %v", changes)
	}
	edits := p15Array(t, changes[uri])
	if len(edits) != len(ranges) {
		t.Fatalf("rename edits=%v, expected authored index ranges=%v", edits, ranges)
	}
	type edit struct{ start, end int }
	var actual []edit
	for i, value := range edits {
		item := p15Object(t, value)
		if item["newText"] != replacement {
			t.Fatalf("wrong rename text: %v", item)
		}
		span := p15Object(t, item["range"])
		start, a := p15E06ByteOffset(code, span["start"])
		end, b := p15E06ByteOffset(code, span["end"])
		if a != nil || b != nil || [2]int{start, end} != ranges[i] {
			t.Fatalf("wire edit targets count expression or wrong UTF-16 span: %v, want %v", span, ranges[i])
		}
		actual = append(actual, edit{start, end})
	}
	sort.Slice(actual, func(i, j int) bool { return actual[i].start > actual[j].start })
	result := code
	for _, item := range actual {
		result = result[:item.start] + replacement + result[item.end:]
	}
	if result != expected {
		t.Fatalf("actual wire edits corrupt the authored loop:\n%q\nwant:\n%q", result, expected)
	}
}
