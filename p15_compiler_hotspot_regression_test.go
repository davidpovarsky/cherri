package main

import (
	"reflect"
	"strings"
	"testing"
	"unicode"
)

// Exercise request-local origin storage through a large generated prefix and a
// subsequent shrink. Capacity changes must never grant generated text an origin
// or move an authored UTF-8/CRLF span.
func TestP15PreviewResetOriginsAfterGrowShrink(t *testing.T) {
	oldState, oldLines, oldChars := legacyPreviewSource, lines, chars
	t.Cleanup(func() { legacyPreviewSource, lines, chars = oldState, oldLines, oldChars })
	const content = "// שלום 🍒\r\nwait(2)\rwait(3)\n"
	legacyPreviewSource = newLegacyPreviewSource("entry.cherri", content)
	normalized := strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n")
	lines, chars = strings.Split(normalized, "\n"), []rune(normalized)
	legacyPreviewResetLines()
	baseline := append([]legacyPreviewByteOrigin(nil), legacyPreviewSource.runes...)
	originalLineCount := len(lines)
	check := func(prefix string) {
		t.Helper()
		state := legacyPreviewSource
		if state.lost {
			t.Fatal("registered transformation lost source provenance")
		}
		width := len([]rune(prefix))
		if len(state.runes) != width+len(baseline) || !reflect.DeepEqual(state.runes[width:], baseline) {
			t.Fatal("buffer growth or shrink changed authored UTF-8 intervals")
		}
		for _, origin := range state.runes[:width] {
			if origin.start != -1 || origin.end != -1 {
				t.Fatal("generated prefix acquired an authored origin")
			}
		}
		chars = []rune(prefix + normalized)
		start := width + len([]rune("// שלום 🍒\n"))
		span := state.span(start, start+len([]rune("wait(2)")))
		if span.IsZero() || span.Start.ByteOffset != strings.Index(content, "wait(2)") || span.End.ByteOffset != strings.Index(content, "wait(2)")+7 {
			t.Fatalf("original byte interval changed: %+v", span)
		}
	}
	for _, prefix := range []string{strings.Repeat("generated שלום ", 3000), "", strings.Repeat("x", 80000), "short"} {
		if len(lines) == originalLineCount {
			legacyPreviewPrependLines([]string{prefix})
			lines = append([]string{prefix}, lines...)
		} else {
			legacyPreviewInvalidateLine(0)
			lines[0] = prefix
		}
		legacyPreviewResetLines()
		check(prefix + "\n")
	}
	lines[1] = "// unrelated authored replacement"
	legacyPreviewResetLines()
	if !legacyPreviewSource.lost || !legacyPreviewSource.span(1, 2).IsZero() {
		t.Fatal("unregistered source replacement retained an edit witness")
	}
}

// Keep the original rune-slice recognizer as a differential oracle for cursor
// behavior, including invalid UTF-8, Unicode keywords and failed prefixes.
func TestP15KeywordStreamingMatchesOriginalRuneRecognition(t *testing.T) {
	savedChars, savedChar, savedIdx := chars, char, idx
	savedLine, savedColumn := lineIdx, lineCharIdx
	t.Cleanup(func() {
		chars, char, idx = savedChars, savedChar, savedIdx
		lineIdx, lineCharIdx = savedLine, savedColumn
	})
	original := func(keyword string) bool {
		runes := []rune(keyword)
		for index, value := range runes {
			if next(index) != value {
				return false
			}
		}
		after := next(len(runes))
		if unicode.IsLetter(after) || unicode.IsDigit(after) || after == '_' {
			return false
		}
		advanceTimes(len(runes))
		return true
	}
	for _, keyword := range []string{"", "action", "#define", "!mac", "שלום", "café", "🍒", "bad\xff", strings.Repeat("x", 128)} {
		for _, input := range []string{keyword, keyword + " ", keyword + "(", keyword + "\n", keyword + "שלום", keyword + "1", keyword + "_", "!" + keyword, "", keyword + "\u0301"} {
			t.Run(keyword+"/"+input, func(t *testing.T) {
				set := func() { chars, idx = []rune(input), 0; char, lineIdx, lineCharIdx = getChar(0), 4, 7 }
				set()
				want := original(keyword)
				wantState := [4]int{idx, int(char), lineIdx, lineCharIdx}
				set()
				got := consumeKeyword(keyword)
				if got != want || [4]int{idx, int(char), lineIdx, lineCharIdx} != wantState {
					t.Fatalf("keyword recognition/cursor changed: got %v/%v want %v/%v", got, [4]int{idx, int(char), lineIdx, lineCharIdx}, want, wantState)
				}
			})
		}
	}
}
