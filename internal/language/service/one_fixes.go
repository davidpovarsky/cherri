package service

import (
	"sort"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

// QuickFix carries both the diagnostic range and the (often smaller) edit.
type QuickFix struct {
	Title, Code string
	Span        source.Span
	Edit        TextEdit
}

func (svc *Service) QuickFixes(uri string) []QuickFix {
	doc := svc.editorDocument(uri)
	if doc == nil || doc.one == nil {
		return nil
	}
	d := doc.one
	issues := d.tree.Diagnostics
	if len(issues) == 0 {
		issues = d.facts().program.Diagnostics
	}
	var fixes []QuickFix
	f := d.tree.File
	seen := map[TextEdit]bool{}
	for _, issue := range issues {
		if issue.Span.Document != f.ID {
			continue
		}
		start, end := issue.Span.Start.ByteOffset, issue.Span.End.ByteOffset
		offer := func(title string, span source.Span, text string) {
			edit := TextEdit{Span: span, NewText: text}
			if seen[edit] {
				return
			}
			seen[edit] = true
			patched := f.Content[:span.Start.ByteOffset] + text + f.Content[span.End.ByteOffset:]
			tree := s.Parse(source.NewFile(f.ID, f.URI, f.Version, patched))
			if len(tree.Diagnostics) > 0 && len(tree.Diagnostics) >= len(d.tree.Diagnostics) {
				return
			}
			if len(tree.Diagnostics) == 0 && len(oneAnalyze(tree).Diagnostics) > 0 {
				return
			}
			fixes = append(fixes, QuickFix{Title: title, Code: issue.Code, Span: issue.Span, Edit: edit})
		}
		word := f.Slice(issue.Span)
		switch issue.Code {
		case "E_ONE_TITLE":
			name := strings.TrimPrefix(issue.Message, "Use the action identifier ")
			offer("Use "+name, issue.Span, name)
		case "E_ONE_POSITION", "E_ONE_LABEL":
			if site := d.facts().callSite(start); site != nil {
				for _, p := range site.sig.params {
					if p.positional || site.used[p.label] {
						continue
					}
					if issue.Code == "E_ONE_POSITION" {
						offer("Label argument "+p.label, f.SpanForOffsets(start, start), p.label+": ")
					} else if oneNear(word, p.label) {
						offer("Use "+p.label, issue.Span, p.label)
					}
				}
			}
		case "E_ONE_UNBOUND", "E_ONE_CALL":
			x := d.facts()
			suggest := func(name string) {
				if oneNear(word, name) {
					offer("Use "+name, issue.Span, name)
				}
			}
			if issue.Code == "E_ONE_CALL" {
				for name := range oneActions() {
					suggest(name)
				}
				for name := range x.defs {
					suggest(name)
				}
			} else {
				for _, v := range x.locals {
					if v.start <= start && start <= v.end {
						suggest(v.name.Text)
					}
				}
			}
		case "E_ONE_CHAR":
			if word == "@" {
				_, i := onePrefix(f.Content, end)
				tail := strings.TrimSpace(f.Content[i:])
				if strings.HasPrefix(tail, "=") && !strings.HasPrefix(tail, "==") {
					offer("Declare with var", issue.Span, "var ")
				}
				offer("Use the bare name", issue.Span, "")
			}
		default:
			if word == "let" {
				offer("Declare with const", issue.Span, "const")
			}
			if word == "\"" && start > 0 && f.Content[start-1] == 'f' {
				if first, _ := onePrefix(f.Content, start); first == start-1 {
					offer("Remove the interpolation prefix", f.SpanForOffsets(start-1, start), "")
				}
			}
		}
		// Reuse the checker's full, case-specific repair. Never substitute
		// a call outside its original parentheses or publish an unchecked fix.
		if _, call, ok := strings.Cut(issue.Message, "\nTry "); ok {
			ts := d.tree.Tokens
			for i := len(ts) - 2; i >= 0; i-- {
				if ts[i].Kind != "ID" || ts[i+1].Kind != "(" || ts[i].Span.Start.ByteOffset > start {
					continue
				}
				depth := 0
				for _, t := range ts[i+1:] {
					if t.Kind == "(" {
						depth++
					}
					if t.Kind == ")" {
						depth--
					}
					if depth == 0 {
						if t.Span.End.ByteOffset >= end {
							offer("Use "+call, f.SpanForOffsets(ts[i].Span.Start.ByteOffset, t.Span.End.ByteOffset), call)
							i = 0
						}
						break
					}
				}
			}
		}
	}
	sort.Slice(fixes, func(i, j int) bool { return fixes[i].Title < fixes[j].Title })
	return fixes
}

// A single insertion, deletion, substitution or adjacent transposition.
// Comparing runes avoids treating a Hebrew letter as several edits.
func oneNear(left, right string) bool {
	a, b := []rune(left), []rune(right)
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 || len(a) == 0 {
		return false
	}
	for len(a) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	if len(a) < len(b) {
		return string(a) == string(b[1:])
	}
	if len(a) == 0 {
		return false
	}
	return string(a[1:]) == string(b[1:]) || len(a) > 1 && a[0] == b[1] && a[1] == b[0] && string(a[2:]) == string(b[2:])
}
