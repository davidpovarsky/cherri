package service

import (
	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/modules"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// The caller holds s.mu. Open document overlays are constrained by the same
// entry workspace as disk reads; unrelated open documents cannot grant access.
func (s *Service) analyzeDocumentLocked(uri string, version int, text string) *DocumentState {
	file := source.NewFile(source.DocumentID(uri), uri, version, text)
	if doc := s.oneDocument(file); doc != nil {
		return doc
	}
	parser := syntax.NewParser(file)
	program := parser.ParseProgram()
	analyzer := analysis.NewAnalyzer(s.registry)
	analyzer.EnableEditorContexts()
	var dependencyDiagnostics []analysis.Diagnostic
	var moduleGraph *modules.Graph
	var moduleIdentity moduleAnalysisIdentity
	// A recovered argument must not erase valid imported signatures. The
	// resolver still validates every dependency and rooted access; parser
	// diagnostics for the incomplete entry remain in DocumentState.
	if modules.HasImports(program) {
		moduleIdentity = s.editorModuleIdentity(uri, version, text)
		graph, issue := s.resolveDocumentModulesLocked(uri, text, program)
		if issue != nil {
			dependencyDiagnostics = append(dependencyDiagnostics, analysis.Diagnostic{
				Code: issue.Code, Severity: analysis.SeverityError, Span: issue.Span, Message: issue.Message,
			})
		} else {
			analyzer.SetModuleGraph(graph)
			moduleGraph = graph
		}
	}
	analyzer.Analyze(program)
	return &DocumentState{
		URI: uri, Version: version, File: file, Program: program, ParseErrors: parser.Errors(),
		Analyzer: analyzer, ModuleDiagnostics: dependencyDiagnostics, ModuleGraph: moduleGraph, moduleIdentity: moduleIdentity,
	}
}

// The caller holds s.mu. This is the same production resolver and overlay
// construction used by full analysis; editor cache checks add no loader or
// filesystem access path and cannot turn unrelated overlays into permission.
func (s *Service) resolveDocumentModulesLocked(uri, text string, program *syntax.Program) (*modules.Graph, *modules.Issue) {
	overlays := map[string]string{}
	for documentURI, document := range s.documents {
		if document.File != nil {
			overlays[documentURI] = document.File.Content
		}
	}
	overlays[uri] = text
	return modules.Resolve(program, uri, overlays, s.registry, migrate.MigrateModuleSource)
}
