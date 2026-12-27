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
	layout, err := readLayout(tree)
	if err != nil {
		return nil, origins, []s.Diagnostic{{Code: "E_ONE_IMPORT", Stage: "backend", Span: tree.Span, Message: err.Error()}}
	}
	return compileOneLayout(tree, profile, layout)
}

func compileOneLayout(tree *s.Program, profile BuildProfile, layout *oneLayout) (data []byte, origins actionOrigins, issues []s.Diagnostic) {
	if layout != nil {
		for _, n := range tree.Body {
			switch n.(type) {
			case *s.Header, *s.Setup:
				return nil, origins, []s.Diagnostic{{Code: "E_ONE_IMPORT", Stage: "backend", Span: n.NodeSpan(), Message: "An imported workflow already owns its header and setup questions."}}
			}
		}
	}
	p := a.Check(tree)
	if layout != nil {
		p.Dispatch = layout.Dispatch
	}
	if len(p.Diagnostics) > 0 {
		return nil, origins, p.Diagnostics
	}
	if len(p.Archive) > 0 && layout != nil {
		return nil, origins, []s.Diagnostic{{Code: "E_ONE_IMPORT", Stage: "backend", Span: tree.Span, Message: "A whole workflow archive cannot use an import sidecar."}}
	}
	if len(p.Archive) > 0 {
		if err := validateOneGraph(p.Archive, true); err != nil {
			return nil, origins, []s.Diagnostic{{Code: "E_ONE_ARCHIVE", Stage: "backend", Span: tree.Span, Message: err.Error()}}
		}
		return p.Archive, origins, nil
	}
	session := NewCanonicalBackendSession()
	session.preserveEmptySurfaces = true
	session.deferOneComparisons = layout != nil
	defer session.Close()
	if layout != nil {
		// The CLI's fatal action checks must return to the import planner so
		// that it can retry a platform-specific row in exact form.
		prev := embeddedCompilerMode
		embeddedCompilerMode = true
		defer func() { embeddedCompilerMode = prev }()
	}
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
		if err == nil && layout != nil {
			data, err = layout.restore(data)
		}
		if err == nil {
			err = oneGraph(data)
		}
		origins = session.statementLines.finish(session.shortcut.WFWorkflowActions)
		return err
	}); err != nil {
		data = nil
		span := tree.Span
		if layout != nil && !session.statementLines.current.IsZero() {
			span = session.statementLines.current
		}
		issues = []s.Diagnostic{{Code: "E_ONE_BACKEND", Stage: "backend", Span: span, Message: fmt.Sprint(err)}}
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
