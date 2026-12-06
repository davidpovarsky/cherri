package main

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/language/source"
)

// This state belongs only to one mobile Legacy compilation under both compiler
// mutexes. It grants no resource authority and is independent of document URIs.
// Each ordinary parser rune carries its original UTF-8 interval. Prefixes and
// replacements are enrolled explicitly as generated, never matched by content.
type legacyPreviewSourceState struct {
	file          *source.File
	lines         []legacyPreviewLine
	runes         []legacyPreviewByteOrigin
	argumentDepth int
	lost          bool
	candidates    []previewSourceCandidate
}

type legacyPreviewLine struct {
	text     string
	start    int
	end      int
	next     int
	authored bool
}

type legacyPreviewByteOrigin struct{ start, end int }

type legacyPreviewCallOrigin struct {
	call      source.Span
	arguments []source.Span
}

var legacyPreviewSource *legacyPreviewSourceState

func newLegacyPreviewSource(entry, content string) *legacyPreviewSourceState {
	state := &legacyPreviewSourceState{file: source.NewFile(source.DocumentID(entry), entry, 1, content)}
	if !utf8.ValidString(content) {
		state.lost = true
		return state
	}
	// Follow exactly initParse's CRLF/CR normalization while retaining the
	// original widths. No normalized byte offset is later used on the source.
	for start := 0; ; {
		end := start
		for end < len(content) && content[end] != '\r' && content[end] != '\n' {
			end++
		}
		next := end
		if next < len(content) {
			if content[next] == '\r' && next+1 < len(content) && content[next+1] == '\n' {
				next += 2
			} else {
				next++
			}
		}
		state.lines = append(state.lines, legacyPreviewLine{
			text: content[start:end], start: start, end: end, next: next, authored: true,
		})
		if end == len(content) {
			break
		}
		start = next
	}
	return state
}

func legacyPreviewInitializeLines() { legacyPreviewResetLines() }

func legacyPreviewInvalidateLine(line int) {
	if state := legacyPreviewSource; state != nil {
		if line < 0 || line >= len(state.lines) {
			state.lost = true
			state.candidates = nil
			return
		}
		state.lines[line].authored = false
	}
}

func legacyPreviewPrependLines(chunks []string) {
	state := legacyPreviewSource
	if state == nil || state.lost {
		return
	}
	if len(state.lines) != len(lines) {
		state.lost = true
		state.candidates = nil
		return
	}
	generated := make([]legacyPreviewLine, len(chunks))
	for index, chunk := range chunks {
		generated[index].text = chunk
	}
	state.lines = append(generated, state.lines...)
}

func legacyPreviewResetLines() {
	state := legacyPreviewSource
	if state == nil || state.lost {
		return
	}
	if len(state.lines) != len(lines) {
		// An unregistered source transformation cannot gain an inferred origin.
		state.lost = true
		state.candidates = nil
		return
	}
	flattened := make([]legacyPreviewLine, 0, len(lines))
	for index, chunk := range lines {
		original := state.lines[index]
		if original.authored && original.text != chunk {
			// The explicit mutation hooks should already have invalidated this
			// line. Fail closed for the entire witness if a future path bypasses
			// them; equal text is never searched for at a different position.
			state.lost = true
			state.candidates = nil
			return
		}
		if original.authored {
			flattened = append(flattened, original)
			continue
		}
		normalized := strings.ReplaceAll(strings.ReplaceAll(chunk, "\r\n", "\n"), "\r", "\n")
		for _, text := range strings.Split(normalized, "\n") {
			flattened = append(flattened, legacyPreviewLine{text: text})
		}
	}
	state.lines = flattened
	// Origins stay request-local. Reserve the exact normalized rune count and
	// reuse this request's storage across parser passes; growing one rune at a
	// time copied large generated include prefixes on every reset.
	runeCount := 0
	if len(state.lines) > 0 {
		runeCount = len(state.lines) - 1
	}
	for _, line := range state.lines {
		runeCount += utf8.RuneCountInString(line.text)
	}
	if cap(state.runes) < runeCount {
		state.runes = make([]legacyPreviewByteOrigin, 0, runeCount)
	} else {
		state.runes = state.runes[:0]
	}
	for index, line := range state.lines {
		for offset, char := range line.text {
			origin := legacyPreviewByteOrigin{-1, -1}
			if line.authored {
				origin = legacyPreviewByteOrigin{line.start + offset, line.start + offset + utf8.RuneLen(char)}
			}
			state.runes = append(state.runes, origin)
		}
		if index+1 < len(state.lines) {
			origin := legacyPreviewByteOrigin{-1, -1}
			next := state.lines[index+1]
			if line.authored && next.authored && line.next == next.start && line.next > line.end {
				origin = legacyPreviewByteOrigin{line.end, line.next}
			}
			state.runes = append(state.runes, origin)
		}
	}
}

func (state *legacyPreviewSourceState) span(start, end int) source.Span {
	if state == nil || state.lost || len(state.runes) != len(chars) || start < 0 || start >= end || end > len(state.runes) {
		return source.Span{}
	}
	first, last := state.runes[start], state.runes[end-1]
	if first.start < 0 || last.end <= first.start {
		return source.Span{}
	}
	next := first.start
	for _, origin := range state.runes[start:end] {
		if origin.start != next || origin.end <= origin.start {
			return source.Span{}
		}
		next = origin.end
	}
	return state.file.SpanForOffsets(first.start, last.end)
}

func legacyPreviewArgumentSpan(start, end int) source.Span {
	if start < 0 || end > len(chars) || start >= end {
		return source.Span{}
	}
	if chars[start] == ',' {
		start++
	}
	for start < end && unicode.IsSpace(chars[start]) {
		start++
	}
	for end > start && unicode.IsSpace(chars[end-1]) {
		end--
	}
	return legacyPreviewSource.span(start, end)
}

func legacyPreviewParsedCall(start, end int, arguments []source.Span) *legacyPreviewCallOrigin {
	span := legacyPreviewSource.span(start, end)
	if span.IsZero() {
		return nil
	}
	return &legacyPreviewCallOrigin{call: span, arguments: append([]source.Span(nil), arguments...)}
}

func legacyPreviewRememberCall(origin *legacyPreviewCallOrigin, parameters map[string]any, identifier string, writes []previewParameterWrite) {
	state := legacyPreviewSource
	if state == nil || state.lost || origin == nil {
		return
	}
	positions := make([]int, len(origin.arguments))
	for index := range positions {
		positions[index] = index
	}
	if candidate := previewCandidateFromWrites(parameters, identifier, origin.call, origin.arguments, positions, writes); candidate != nil {
		state.candidates = append(state.candidates, *candidate)
	}
}
