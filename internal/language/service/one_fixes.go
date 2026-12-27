package service

import (
	"sort"
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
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
		case "E_ONE_UNBOUND":
			matches := map[string]bool{}
			for _, v := range d.facts().locals {
				if v.start <= start && start <= v.end && a.NearSpelling(word, v.name.Text) {
					matches[v.name.Text] = true
				}
			}
			if len(matches) == 1 {
				for name := range matches {
					offer("Use "+name, issue.Span, name)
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
		// An illustration in a diagnostic is never a workspace edit.
		if len(d.tree.Diagnostics) == 0 {
			edit := d.facts().program.Repair
			if edit.Text != "" && edit.Span.Document == f.ID {
				offer("Use "+edit.Text, edit.Span, edit.Text)
			}
		}
	}
	sort.Slice(fixes, func(i, j int) bool { return fixes[i].Title < fixes[j].Title })
	return fixes
}
