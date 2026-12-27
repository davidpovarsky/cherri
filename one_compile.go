package main

import (
	"fmt"
	"path/filepath"
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	lower "github.com/electrikmilk/cherri/internal/language/lower/one"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

// oneDeclaredName returns the name in the shortcut header, or nothing without one.
func oneDeclaredName(tree *s.Program) string {
	name := ""
	for _, n := range tree.Body {
		if h, ok := n.(*s.Header); ok {
			name, _ = a.Text(h.Name)
		}
	}
	return name
}

func compileOne(tree *s.Program, profile BuildProfile) (data []byte, origins actionOrigins, issues []s.Diagnostic) {
	p := a.Check(tree)
	if len(p.Diagnostics) > 0 {
		return nil, origins, p.Diagnostics
	}
	if len(p.Archive) > 0 {
		if err := validateOneGraph(p.Archive, true); err != nil {
			return nil, origins, []s.Diagnostic{{Code: "E_ONE_ARCHIVE", Stage: "backend", Span: tree.Span, Message: err.Error()}}
		}
		return p.Archive, origins, nil
	}
	session := NewCanonicalBackendSession()
	session.preserveEmptySurfaces = true
	defer session.Close()
	session.buildProfile = profile
	session.statementLines = &statementLines{document: tree.File.ID, lines: map[uintptr]int{}}
	session.configureAssets(tree.File.URI, nil)
	session.configurePlatformVersions(p.Registry, nil, "", "")
	ensureCanonicalStandardActionsLocked()
	name := oneDeclaredName(tree)
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(tree.File.URI), ".cherri")
	}
	configureGeneratedUUIDs(true, func() string { return name })
	if err := SafeExecute(func() error {
		issues = lower.Lower(p, session, func() string { return strings.ToUpper(nextGeneratedUUID("one")) })
		if len(issues) > 0 {
			return nil
		}
		var err error
		data, err = session.Finalize()
		if err == nil {
			err = oneGraph(data)
		}
		origins = session.statementLines.finish(session.shortcut.WFWorkflowActions)
		return err
	}); err != nil {
		data = nil
		issues = []s.Diagnostic{{Code: "E_ONE_BACKEND", Stage: "backend", Span: tree.Span, Message: fmt.Sprint(err)}}
	}
	return
}

func oneGraph(data []byte) error { return validateOneGraph(data, false) }

func validateOneGraph(data []byte, archive bool) error {
	doc, e := DecodeNativeShortcutDocument(data)
	if e != nil {
		return e
	}
	if !doc.HasActionsKey || !doc.ControlFlowValid {
		return fmt.Errorf("invalid workflow control graph")
	}
	if archive {
		nativeComparisonProblems(doc, true)
	}
	ids := map[string]bool{}
	for _, action := range doc.Actions {
		for _, ref := range action.ReferencedUUIDs {
			if !ids[ref] {
				return fmt.Errorf("action %d references a missing producer %s", action.Index+1, ref)
			}
		}
		if action.UUID != "" {
			if ids[action.UUID] {
				return fmt.Errorf("duplicate action UUID at %d", action.Index+1)
			}
			ids[action.UUID] = true
		}
	}
	return nil
}
