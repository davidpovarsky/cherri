package one

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/source"
)

// Format rewrites only gaps between tokens, preserving physical breaks and comments.
// Never publish a change if tokenization (including logical newlines) would differ.
func Format(p *Program) (string, error) {
	if len(p.Diagnostics) != 0 {
		return "", fmt.Errorf("cannot format invalid One source")
	}
	var out strings.Builder
	var prev Token
	var depth, comment int
	var write = func(t Token) {
		if t.style == "arm" { // second or later arm
			depth--
		}
		if t.style == "menuEnd" {
			depth--
		}
		switch t.Kind {
		case "}", ")", "]":
			depth--
		}
		if prev.Kind != "" {
			var gap = p.File.Content[prev.Span.End.ByteOffset:t.Span.Start.ByteOffset]
			if lines := strings.Count(gap, "\n"); lines > 0 {
				out.WriteString(strings.Repeat("\n", min(lines, 2)))
				out.WriteString(strings.Repeat("    ", max(0, depth)))
			} else if spaced(prev, t) {
				out.WriteByte(' ')
			}
		}
		out.WriteString(strings.ReplaceAll(t.Text, "\r\n", "\n"))
		switch t.Kind {
		case "{", "(", "[":
			depth++
		}
		if t.style == "armColon" {
			depth++
		}
		prev = t
	}
	for _, t := range p.Tokens {
		if t.Kind == "NL" {
			continue
		}
		for comment < len(p.Comments) && p.Comments[comment].Span.Start.ByteOffset < t.Span.Start.ByteOffset {
			var c = p.Comments[comment]
			write(Token{Range: Range{c.Span}, Kind: "comment", Text: c.Text})
			comment++
		}
		if t.Kind != "EOF" {
			write(t)
		}
	}
	out.WriteByte('\n')
	var result = out.String()
	var check = Scan(source.NewFile(p.File.ID, p.File.URI, p.File.Version, result))
	if !sameTokens(p, check) {
		return "", fmt.Errorf("formatting would change One tokens")
	}
	return result, nil
}

func spaced(a, b Token) bool {
	if b.Kind == "comment" || a.Kind == "comment" {
		return true
	}
	if a.style == "prefix" || a.style == "generic" && a.Kind == "<" {
		return false
	}
	switch b.style {
	case "generic", "optional", "call", "index":
		return false
	}
	switch a.Kind {
	case "OPEN", "HOLE", "CHUNK", "END", "(", "[", ".":
		return false
	}
	switch b.Kind {
	case "CLOSE", "END", "CHUNK", "HOLE", ",", ";", ")", "]":
		return false
	case ".":
		return b.style == "member"
	case ":":
		return b.style == "conditional"
	case "}":
		return a.Kind != "{" && (b.style == "close" || b.style == "menuEnd")
	}
	if a.Kind == "{" {
		return a.style == "block"
	}
	return true
}
func sameTokens(a, b *Program) bool {
	if len(b.Diagnostics) != 0 || len(a.Tokens) != len(b.Tokens) || len(a.Comments) != len(b.Comments) {
		return false
	}
	for i, t := range a.Tokens {
		var u = b.Tokens[i]
		if t.Kind != u.Kind || t.Value != u.Value || strings.ReplaceAll(t.Text, "\r\n", "\n") != u.Text {
			return false
		}
	}
	for i, c := range a.Comments {
		if strings.ReplaceAll(c.Text, "\r\n", "\n") != b.Comments[i].Text {
			return false
		}
	}
	return true
}
