package source

import (
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func TestLSPLineEndClamping(t *testing.T) {
	const before = "earlier\n"
	for _, tc := range []struct {
		name, content, ending string
	}{
		{"lf", "value", "\n"},
		{"crlf", "value", "\r\n"},
		{"unicode_crlf", "שלום 👩‍💻e\u0301", "\r\n"},
		{"empty_crlf", "", "\r\n"},
		{"end_of_file", "value", ""},
		{"bare_cr_content", "value\rtail", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := before + tc.content + tc.ending
			if tc.ending != "" {
				code += "next"
			}
			file := NewFile("line-end.cherri", "untitled:line-end", 7, code)
			want := Position{
				Line:        2,
				Column:      utf8.RuneCountInString(tc.content) + 1,
				UTF16Column: len(utf16.Encode([]rune(tc.content))) + 1,
				ByteOffset:  len(before) + len(tc.content),
				UTF16Offset: len(utf16.Encode([]rune(before + tc.content))),
			}
			if got := file.PositionFromLSP(1, 999); got != want {
				t.Errorf("position passed the logical line end: got=%+v want=%+v", got, want)
			}
			if got := file.PositionFromLSP(1, want.UTF16Column-1); got != want {
				t.Errorf("exact logical line end changed: got=%+v want=%+v", got, want)
			}
			// This normalization does not move or rewrite the authored source.
			if file.Content != code || file.Version != 7 {
				t.Fatal("coordinate conversion mutated source identity")
			}
		})
	}
}
