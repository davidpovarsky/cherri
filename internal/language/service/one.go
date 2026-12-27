package service

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/language/workspace"
)

// OneChecker lets a host with the canonical backend provide check's final
// lowering and graph diagnostics. Interactive queries never invoke it.
type OneChecker func(*s.Program) []s.Diagnostic

// ConfigureOne must precede opening documents. Unmarked clients retain V2.
func (svc *Service) ConfigureOne(force bool, check OneChecker) {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	svc.forceOne, svc.checkOne = force, check
}

type oneDocument struct {
	tree      *s.Program
	imports   bool
	indexOnce sync.Once
	index     *oneIndex
	checkOnce sync.Once
	issues    []analysis.Diagnostic
}

func (svc *Service) oneDocument(file *source.File) *DocumentState {
	path, local := workspace.FilePath(file.URI)
	var flags []edition.ID
	if svc.forceOne {
		flags = append(flags, edition.One)
	}
	id, err := edition.Resolve(path, flags...)
	if err == nil && id != edition.One {
		return nil
	}
	// Keep the client URI as span identity. The compiler resolves imports
	// relative to a filesystem path, never relative to an encoded file URI.
	input := *file
	if local {
		input.URI = path
	}
	tree := a.Parse(&input)
	d := &oneDocument{tree: tree}
	for _, n := range tree.Body {
		if imp, ok := n.(*s.Import); ok {
			d.imports = true
			if !local {
				tree.Diagnostics = []s.Diagnostic{{Code: "E_ONE_IMPORT", Span: imp.Span, Message: "Imports require a local document."}}
			}
		}
	}
	if err != nil {
		tree.Diagnostics = []s.Diagnostic{{Code: "E_ONE_EDITION", Span: file.SpanForOffsets(0, 0), Message: err.Error()}}
	}
	return &DocumentState{URI: file.URI, Version: file.Version, File: file, one: d}
}

func (d *oneDocument) diagnostics(check OneChecker) []analysis.Diagnostic {
	d.checkOnce.Do(func() {
		issues := d.tree.Diagnostics
		if len(issues) == 0 {
			if check != nil {
				issues = oneBackendDiagnostics(d.tree, check)
			} else {
				issues = d.facts().program.Diagnostics
			}
		}
		if len(issues) == 0 {
			for _, issue := range d.facts().program.Warnings {
				d.issues = append(d.issues, analysis.Diagnostic{Severity: analysis.SeverityWarning, Code: issue.Code, Span: issue.Span, Message: issue.Message})
			}
		}
		for _, issue := range issues {
			d.issues = append(d.issues, analysis.Diagnostic{Severity: analysis.SeverityError, Code: issue.Code, Span: issue.Span, Message: issue.Message})
		}
	})
	return append([]analysis.Diagnostic(nil), d.issues...)
}

func (d *oneDocument) format() (TextEdit, error) {
	text, err := a.Format(d.tree)
	if err != nil {
		return TextEdit{}, err
	}
	return TextEdit{Span: d.tree.File.SpanForOffsets(0, len(d.tree.File.Content)), NewText: text}, nil
}

func oneURI(file *source.File) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(file.URI)}).String()
}

func (d *oneDocument) facts() *oneIndex {
	d.indexOnce.Do(func() {
		tree := *d.tree
		// Recovery is confined to the editor. Never clear diagnostics on the
		// original tree or submit recovered code to the backend.
		if len(tree.Diagnostics) > 0 && tree.Diagnostics[0].Code != "E_ONE_EDITION" && tree.Diagnostics[0].Code != "E_ONE_IMPORT" {
			tree.Diagnostics = nil
			tree = oneRecoverBlocks(tree)
		}
		p := oneAnalyze(&tree)
		// An unresolved name in an otherwise complete call aborts binding
		// before type checking. Keep types of completed preceding statements.
		if p.DeclarationTypes == nil && p.Root != nil && len(p.Diagnostics) > 0 && !d.imports {
			issue := p.Diagnostics[0].Span
			for i, n := range tree.Body {
				if i > 0 && n.NodeSpan().Start.ByteOffset <= issue.Start.ByteOffset && issue.End.ByteOffset <= n.NodeSpan().End.ByteOffset {
					prefix := tree
					prefix.Body = tree.Body[:i]
					p.DeclarationTypes = oneAnalyze(&prefix).DeclarationTypes
					break
				}
			}
		}
		indexTree := *d.tree
		indexTree.Body = tree.Body
		d.index = newOneIndex(&indexTree, p)
	})
	return d.index
}

func (d *oneDocument) valid() error {
	if len(d.tree.Diagnostics) > 0 {
		return fmt.Errorf("cannot edit invalid One syntax")
	}
	if len(d.facts().program.Diagnostics) > 0 {
		return fmt.Errorf("cannot rename unresolved One symbols")
	}
	return nil
}

// A malformed call must not terminate a long-lived editor process. Keep
// internal checker failures distinct from ordinary language diagnostics.
func oneInternal(tree *s.Program) []s.Diagnostic {
	return []s.Diagnostic{{Code: "E_ONE_INTERNAL", Stage: "analysis", Span: tree.Span, Message: "One checker failed internally. Check required arguments."}}
}
func oneAnalyze(tree *s.Program) (p *a.Program) {
	defer func() {
		if recover() != nil {
			p = &a.Program{Registry: schema.DefaultRegistry(), Diagnostics: oneInternal(tree)}
		}
	}()
	return a.Check(tree)
}
func oneBackendDiagnostics(tree *s.Program, check OneChecker) (issues []s.Diagnostic) {
	defer func() {
		if recover() != nil {
			issues = oneInternal(tree)
		}
	}()
	return check(tree)
}

// A half-written final statement may discard the surrounding function
// during recovery. Close only previously opened blocks for scope lookup.
func oneRecoverBlocks(tree s.Program) s.Program {
	f := tree.File
	start := strings.LastIndexByte(f.Content, '\n') + 1
	depth := 0
	for _, token := range tree.Tokens {
		if token.Span.Start.ByteOffset >= start {
			break
		}
		switch token.Kind {
		case "{":
			depth++
		case "}":
			depth--
		}
	}
	if depth <= 0 || depth > s.MaxDepth {
		return tree
	}
	text := f.Content[:start] + strings.Repeat(" ", len(f.Content)-start) + strings.Repeat("}", depth)
	repaired := s.Parse(source.NewFile(f.ID, f.URI, f.Version, text))
	if len(repaired.Diagnostics) == 0 {
		tree.Body = repaired.Body
	}
	return tree
}
