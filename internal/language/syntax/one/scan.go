package one

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/language/source"
	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/unicode/rangetable"
)

const MaxDepth = 256
const maxErrors = 64
const keywords = " import as shortcut trigger setup export function action type enum const var if else repeat for in menu item return yield true false none null do "

var assigned = rangetable.Assigned("15.0.0")

func start(r rune) bool  { return r == '_' || unicode.IsLetter(r) && unicode.Is(assigned, r) }
func digit(r rune) bool  { return '0' <= r && r <= '9' }
func word(k string) bool { return k == "ID" || strings.Contains(keywords, " "+k+" ") }

// A second capitalized word distinguishes a punctuated title from
// arithmetic, a raw string, and the "in" of a loop. Binding still requires
// an exact catalog spelling. Limit lookahead on malformed input.
var titleTail = regexp.MustCompile(`^ [A-Z][a-zA-Z0-9]*(?:[-/'+ ][a-zA-Z0-9]+| & [a-zA-Z0-9]+)*(?: \([a-zA-Z0-9]+\))?\(`)

type scanner struct {
	*Program
	pos     source.Position
	pending *Token
}

func Scan(f *source.File) *Program {
	var initial = source.Position{Line: 1, Column: 1, UTF16Column: 1}
	var s = scanner{Program: &Program{File: f}, pos: initial}
	s.code(nil, 0)
	s.pending = nil
	s.emit("EOF", s.pos, "")
	s.Range = s.since(initial)
	s.order()
	return s.Program
}

func (p *Program) order() {
	sort.SliceStable(p.Diagnostics, func(i, j int) bool {
		return p.Diagnostics[i].Span.Start.ByteOffset < p.Diagnostics[j].Span.Start.ByteOffset
	})
}
func (s *scanner) rest() string { return s.File.Content[s.pos.ByteOffset:] }
func (s *scanner) peek() rune   { r, _ := utf8.DecodeRuneInString(s.rest()); return r }
func (s *scanner) since(a source.Position) Range {
	return Range{source.Span{Document: s.File.ID, Start: a, End: s.pos}}
}
func (s *scanner) errorAt(a source.Position, code, msg string) {
	if len(s.Diagnostics) < maxErrors {
		var span = s.since(a).Span
		// A multiline unterminated construct points to its opener alone.
		var width int
		switch code {
		case "RAW", "STRING", "HOLE":
			width = 1
		case "COMMENT":
			width = 2
		}
		if width > 0 {
			span.End = a
			span.End.ByteOffset += width
			span.End.Column += width
			span.End.UTF16Offset += width
			span.End.UTF16Column += width
		}
		s.Diagnostics = append(s.Diagnostics, Diagnostic{"lex", "E_ONE_" + code, span, msg})
	}
}

// Advance even across bad bytes. Keep original coordinates through CRLF, including inside trivia.
func (s *scanner) advance() rune {
	var a = s.pos
	r, n := utf8.DecodeRuneInString(s.rest())
	if r == '\r' && strings.HasPrefix(s.rest(), "\r\n") {
		r = '\n'
		n = 2
	}
	s.pos.ByteOffset += n
	var units = 1
	if r > 0xffff || n == 2 && r == '\n' {
		units = 2
	}
	s.pos.UTF16Offset += units
	if r == '\n' {
		s.pos.Line++
		s.pos.Column = 1
		s.pos.UTF16Column = 1
	} else {
		s.pos.Column++
		s.pos.UTF16Column += units
	}
	switch {
	case r == utf8.RuneError && n == 1:
		s.errorAt(a, "UTF8", "Save the file as UTF-8.")
	case a.ByteOffset == 0 && r == 0xfeff:
		s.errorAt(a, "BOM", "Remove the UTF-8 BOM.")
	case r < 32 && r != '\t' && r != '\n', r == 0x61c, r == 0x200e, r == 0x200f, r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
		s.errorAt(a, "CONTROL", "Remove the control character. Use LF or CRLF for line breaks.")
	}
	return r
}
func (s *scanner) newline(a source.Position) {
	if s.pending != nil || len(s.Tokens) == 0 {
		return
	}
	switch s.Tokens[len(s.Tokens)-1].Kind {
	case "{", "[", "(", ",", ":", "HOLE":
		return
	}
	s.pending = &Token{Range: s.since(a), Kind: "NL", Text: s.File.Content[a.ByteOffset:s.pos.ByteOffset]}
}
func (s *scanner) emit(k string, a source.Position, value string) {
	if s.pending != nil {
		switch k {
		case "}", "]", ")", "else", "END":
		default:
			s.Tokens = append(s.Tokens, *s.pending)
		}
		s.pending = nil
	}
	s.Tokens = append(s.Tokens, Token{Range: s.since(a), Kind: k, Text: s.File.Content[a.ByteOffset:s.pos.ByteOffset], Value: value})
}

func (s *scanner) code(hole *source.Position, depth int) {
	var braces int
	for len(s.rest()) > 0 {
		var a = s.pos
		var input = s.rest()
		var r = s.advance()
		switch {
		case r == ' ' || r == '\t':
			continue
		case r == '\n':
			s.newline(a)
		case strings.HasPrefix(input, "//"), strings.HasPrefix(input, "/*"):
			s.comment(a)
		case r == '\'':
			s.raw(a)
		case r == '"':
			if depth >= MaxDepth {
				s.errorAt(a, "DEPTH", "Split the nested strings into bindings.")
				return
			}
			s.quoted(a, depth)
		case r == '}' && hole != nil && braces == 0:
			s.emit("END", a, "")
			return
		case start(r):
			for len(s.rest()) > 0 {
				var next = s.peek()
				if !start(next) && !((unicode.IsMark(next) || unicode.IsDigit(next)) && unicode.Is(assigned, next)) {
					break
				}
				s.advance()
			}
			if r >= 'A' && r <= 'Z' && s.peek() == ' ' {
				rest := s.rest()
				if tail := titleTail.FindString(rest[:min(256, len(rest))]); len(tail) > 0 && strings.ContainsAny(tail[:len(tail)-1], "-/&'+(") {
					for range len(tail) - 1 {
						s.advance()
					}
				}
			}
			var name = s.File.Content[a.ByteOffset:s.pos.ByteOffset]
			if !norm.NFC.IsNormalString(name) {
				s.errorAt(a, "NFC", "Use the NFC spelling "+norm.NFC.String(name)+".")
			}
			var kind = "ID"
			if strings.Contains(keywords, " "+name+" ") {
				kind = name
			}
			s.emit(kind, a, "")
		case digit(r):
			if r != '0' {
				for digit(s.peek()) {
					s.advance()
				}
			}
			if len(s.rest()) > 1 && s.peek() == '.' && digit(rune(s.rest()[1])) {
				s.advance()
				for digit(s.peek()) {
					s.advance()
				}
			}
			if next := s.peek(); start(next) || unicode.IsNumber(next) && unicode.Is(assigned, next) || next == '.' {
				s.errorAt(a, "NUMBER", "Write a decimal like 12.5 without leading zeros, exponents or ranges.")
			}
			s.emit("NUM", a, "")
		default:
			if r == '{' {
				braces++
			} else if r == '}' {
				braces--
			}
			if len(input) >= 2 && strings.Contains(" -> ?? || && == != <= >= += -= *= /= %= ", " "+input[:2]+" ") {
				s.advance()
			} else if !strings.ContainsRune("()[]{}.,:=<>|?!+-*/%", r) {
				var hint = "Remove this character."
				switch r {
				case '@':
					hint = "Read a bare name. Declare it with const or var."
				case '#':
					hint = "Use import for modules, shortcut for metadata or // for comments."
				case ';':
					hint = "Start the next statement on a new line."
				case '&':
					hint = "Write && between conditions."
				case '`':
					hint = "Use double quotes and {name} for interpolation."
				}
				s.errorAt(a, "CHAR", hint)
				continue
			}
			s.emit(s.File.Content[a.ByteOffset:s.pos.ByteOffset], a, "")
		}
	}
	if hole != nil {
		s.errorAt(*hole, "HOLE", "Close the interpolation with }.")
	}
}
func (s *scanner) comment(a source.Position) {
	var block = s.advance() == '*'
	var kind = source.TriviaLineComment
	if block {
		kind = source.TriviaBlockComment
	}
	for {
		if block && strings.HasPrefix(s.rest(), "*/") {
			s.advance()
			s.advance()
			break
		}
		if len(s.rest()) == 0 {
			if block {
				s.errorAt(a, "COMMENT", "Close the comment with */.")
			}
			break
		}
		if !block && (s.peek() == '\n' || s.peek() == '\r') {
			break
		}
		var at = s.pos
		if block && strings.HasPrefix(s.rest(), "/*") {
			s.advance()
			s.advance()
			s.errorAt(at, "COMMENT", "Close the first comment before starting another.")
			continue
		}
		if s.advance() == '\n' {
			s.newline(at)
		}
	}
	s.Comments = append(s.Comments, source.Trivia{Kind: kind, Text: s.File.Content[a.ByteOffset:s.pos.ByteOffset], Span: s.since(a).Span})
}
func (s *scanner) raw(a source.Position) {
	var value strings.Builder
	for len(s.rest()) > 0 {
		var r = s.advance()
		if r == '\'' {
			if s.peek() != '\'' {
				s.emit("RAW", a, value.String())
				return
			}
			s.advance()
		}
		value.WriteRune(r)
	}
	s.errorAt(a, "RAW", "Close the raw string with an apostrophe.")
}
func (s *scanner) quoted(a source.Position, depth int) {
	s.emit("OPEN", a, "")
	var chunk = s.pos
	var value strings.Builder
	for len(s.rest()) > 0 {
		var at = s.pos
		if r := s.peek(); r == '"' || r == '{' {
			if at != chunk {
				s.emit("CHUNK", chunk, value.String())
				value.Reset()
			}
			s.advance()
			if r == '"' {
				s.emit("CLOSE", at, "")
				return
			}
			s.emit("HOLE", at, "")
			s.code(&at, depth+1)
			chunk = s.pos
			continue
		}
		var r = s.advance()
		switch r {
		case '\\':
			if len(s.rest()) == 0 {
				break
			}
			r = s.advance()
			switch r {
			case 'n':
				r = '\n'
			case 'r':
				r = '\r'
			case 't':
				r = '\t'
			case '\\', '"', '{', '}', '$':
			default:
				s.errorAt(at, "ESCAPE", `Use {name} to interpolate or single quotes for literal backslashes.`)
			}
		case '$':
			if s.peek() == '{' {
				s.errorAt(at, "DOLLAR", `Write {name} to interpolate or \$ before a hole for currency.`)
			}
		case '}':
			s.errorAt(at, "BRACE", `Write \} for a literal closing brace.`)
		}
		value.WriteRune(r)
	}
	s.errorAt(a, "STRING", "Close the string with a double quote.")
}
