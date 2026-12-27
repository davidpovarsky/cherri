package service

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/modules"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
	"github.com/electrikmilk/cherri/internal/language/workspace"
)

// ReferenceDocument authenticates every returned location against an immutable
// source snapshot. Version is nil for a dependency read from disk.
type ReferenceDocument struct {
	URI     string
	Version *int
	Text    string
	SHA256  string
}

type SymbolReference struct {
	URI         string
	Span        source.Span
	Name        string
	Declaration bool
}

// SymbolReferencesResult covers only the entry and its authorized dependency
// closure. It never claims to have searched unrelated importers or a workspace.
type SymbolReferencesResult struct {
	URI       string
	Version   int
	Coverage  string
	Documents []ReferenceDocument
	Locations []SymbolReference
}

type referenceSource struct {
	*typeRenameSnapshot
	module *modules.Module
	scopes []scopedDeclaration
	refs   []identRef
}

type referenceSymbol struct {
	owner *referenceSource
	name  string
	span  source.Span
}

type referenceOccurrence struct {
	symbol   *referenceSymbol
	location SymbolReference
}

type referenceLocationKey struct {
	uri        string
	start, end int
}

type referenceIndex struct {
	sources      []*referenceSource
	modules      map[*modules.Module]*referenceSource
	declarations map[syntax.Declaration]*referenceSymbol
	locals       map[*referenceSource]map[source.Span]*referenceSymbol
	members      map[*syntax.EnumDecl]map[string]*referenceSymbol
	parameters   map[syntax.Declaration]map[string]*referenceSymbol
	imports      map[*referenceSource]map[string]*referenceSymbol
	occurrences  []referenceOccurrence
	positions    map[referenceLocationKey]referenceOccurrence
}

func referenceOriginalModule(module *modules.Module) bool {
	return module != nil && module.File != nil && module.Program != nil &&
		!module.Migrated && module.Builtin == "" && !strings.HasPrefix(module.Key, "builtin:") &&
		!strings.HasPrefix(module.Key, "builtin-action:") && filepath.IsLocal(module.Path)
}

// Capture parser nodes before the original analyzer expands copy/paste. Every
// request reauthorizes the dependency closure through the original resolver.
func (s *Service) referenceSnapshotLocked(uri string, version int, text string) (*referenceIndex, error) {
	var file = source.NewFile(source.DocumentID(uri), uri, version, text)
	var parser = syntax.NewParser(file)
	var program = parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		return nil, fmt.Errorf("references require a complete parsed document")
	}
	var analyzer = analysis.NewAnalyzer(s.registry)
	analyzer.EnableEditorContexts()
	var graph *modules.Graph
	if modules.HasImports(program) {
		var issue *modules.Issue
		graph, issue = s.resolveDocumentModulesLocked(uri, text, program)
		if issue != nil {
			return nil, fmt.Errorf("references cannot resolve dependencies: %s", issue.Message)
		}
		analyzer.SetModuleGraph(graph)
	}
	var index = &referenceIndex{
		modules:      make(map[*modules.Module]*referenceSource),
		declarations: make(map[syntax.Declaration]*referenceSymbol),
		locals:       make(map[*referenceSource]map[source.Span]*referenceSymbol),
		members:      make(map[*syntax.EnumDecl]map[string]*referenceSymbol),
		parameters:   make(map[syntax.Declaration]map[string]*referenceSymbol),
		imports:      make(map[*referenceSource]map[string]*referenceSymbol),
		positions:    make(map[referenceLocationKey]referenceOccurrence),
	}
	var capture = func(destination string, documentFile *source.File, parsed *syntax.Program, module *modules.Module) error {
		var original, err = typeRenameOriginalNodes(parsed)
		if err != nil {
			return err
		}
		original.DocumentState = &DocumentState{URI: destination, Version: documentFile.Version,
			File: documentFile, Program: parsed, Analyzer: analyzer}
		if module != nil {
			original.ModuleGraph = &modules.Graph{Root: module, Modules: graph.Modules}
		}
		var scopes, refs = collectScopesAndRefs(documentFile, parsed)
		var captured = &referenceSource{original, module, scopes, refs}
		index.sources = append(index.sources, captured)
		if module != nil {
			index.modules[module] = captured
		}
		return nil
	}
	var root *modules.Module
	if graph != nil {
		root = graph.Root
	}
	if err := capture(uri, file, program, root); err != nil {
		return nil, err
	}
	if graph != nil {
		var entry, local = workspace.FilePath(uri)
		if !local {
			return nil, fmt.Errorf("references require an authorized local import root")
		}
		for _, module := range graph.Modules {
			if module.Migrated {
				return nil, fmt.Errorf("references cannot map a migrated dependency to its authored source")
			}
			if module == graph.Root || !referenceOriginalModule(module) {
				continue
			}
			var path = filepath.Join(filepath.Dir(entry), filepath.FromSlash(module.Path))
			var destination = (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
			if err := capture(destination, module.File, module.Program, module); err != nil {
				return nil, err
			}
		}
	}
	analyzer.Analyze(program)
	for _, diagnostic := range analyzer.Diagnostics() {
		if diagnostic.Severity == analysis.SeverityError {
			return nil, fmt.Errorf("references require valid analysis: %s", diagnostic.Message)
		}
	}
	var annotations = analyzer.TypeAnnotations()
	for _, document := range index.sources {
		document.resolved = annotations
	}
	return index, nil
}

func (index *referenceIndex) add(document *referenceSource, symbol *referenceSymbol, span source.Span, name string, declaration bool) error {
	if symbol == nil {
		return nil
	}
	var start, end = span.Start.ByteOffset, span.End.ByteOffset
	if span.Document != document.File.ID || start < 0 || end <= start || end > len(document.File.Content) ||
		document.File.Content[start:end] != name {
		return fmt.Errorf("reference has no exact original source token")
	}
	span = document.File.SpanForOffsets(start, end)
	span.Document = source.DocumentID(document.URI)
	var key = referenceLocationKey{document.URI, start, end}
	if prior, exists := index.positions[key]; exists {
		if prior.symbol != symbol || prior.location.Declaration != declaration {
			return fmt.Errorf("ambiguous source reference")
		}
		return nil
	}
	var occurrence = referenceOccurrence{symbol,
		SymbolReference{URI: document.URI, Span: span, Name: name, Declaration: declaration}}
	index.positions[key] = occurrence
	index.occurrences = append(index.occurrences, occurrence)
	return nil
}

func (index *referenceIndex) declare(document *referenceSource, name string, span source.Span) (*referenceSymbol, error) {
	var symbol = &referenceSymbol{document, name, span}
	if err := index.add(document, symbol, span, name, true); err != nil {
		return nil, err
	}
	return symbol, nil
}

func (index *referenceIndex) declarationsForSource(document *referenceSource) error {
	index.locals[document] = make(map[source.Span]*referenceSymbol)
	index.imports[document] = make(map[string]*referenceSymbol)
	for _, local := range document.scopes {
		var symbol, err = index.declare(document, local.name, local.declSpan)
		if err != nil {
			return err
		}
		index.locals[document][local.declSpan] = symbol
	}
	for _, declaration := range document.declarations {
		var name string
		switch node := declaration.(type) {
		case *syntax.FunctionDecl:
			name = node.Name
		case *syntax.TypeDecl:
			name = node.Name
		case *syntax.EnumDecl:
			name = node.Name
		case *syntax.ActionDecl:
			name = node.Name
		case *syntax.ImportDecl:
			if document.ModuleGraph == nil || index.modules[document.ModuleGraph.Root.Imports[node]] == nil {
				continue // Native/builtin modules do not supply authored source symbols.
			}
			var span, explicit, err = moduleAliasImportSpan(document.File, node)
			if err != nil {
				return err
			}
			var symbol = &referenceSymbol{document, node.Alias, span}
			index.imports[document][node.Alias] = symbol
			if explicit {
				if err := index.add(document, symbol, span, node.Alias, true); err != nil {
					return err
				}
			}
			continue
		default:
			continue
		}
		var span, found = enumEditorNameSpan(document.File, declaration.NodeSpan(), name)
		if !found {
			return fmt.Errorf("declaration has no original name token")
		}
		var symbol = index.locals[document][span]
		if symbol == nil {
			var err error
			symbol, err = index.declare(document, name, span)
			if err != nil {
				return err
			}
		}
		index.declarations[declaration] = symbol
		switch node := declaration.(type) {
		case *syntax.FunctionDecl:
			index.parameters[node] = make(map[string]*referenceSymbol)
			for _, parameter := range node.Parameters {
				index.parameters[node][parameter.Name] = index.locals[document][parameter.Span]
			}
		case *syntax.ActionDecl:
			index.parameters[node] = make(map[string]*referenceSymbol)
			for _, parameter := range node.Parameters {
				var symbol, err = index.declare(document, parameter.Name, parameter.Span)
				if err != nil {
					return err
				}
				index.parameters[node][parameter.Name] = symbol
			}
		case *syntax.EnumDecl:
			index.members[node] = make(map[string]*referenceSymbol)
			for _, member := range node.Members {
				var span, found = enumEditorNameSpan(document.File, member.Span, member.Name)
				if !found {
					return fmt.Errorf("enum member has no original name token")
				}
				var symbol, err = index.declare(document, member.Name, span)
				if err != nil {
					return err
				}
				index.members[node][member.Name] = symbol
			}
		}
	}
	return nil
}

func (index *referenceIndex) aliasUse(document *referenceSource, alias string, region source.Span) error {
	var symbol = index.imports[document][alias]
	if symbol == nil {
		return nil
	}
	var span, err = moduleAliasQualifierSpan(document.File, region, alias)
	if err != nil {
		return err
	}
	return index.add(document, symbol, span, alias, false)
}

func (index *referenceIndex) typeDeclaration(document *referenceSource, annotation *syntax.NamedTypeAnnotation) syntax.Declaration {
	if target := typeAliasInProgram(document.DocumentState, document.resolved, annotation.Namespace, annotation.Name); target != nil {
		return target.declaration
	}
	if annotation.Namespace == "" {
		if _, primitive := types.ParseNamedType(annotation.Name); primitive {
			return nil
		}
	}
	var target = document
	if annotation.Namespace != "" {
		target = index.modules[typeAliasImportedModule(document.DocumentState, annotation.Namespace)]
	}
	if target == nil {
		return nil
	}
	for _, declaration := range target.declarations {
		if declaration, ok := declaration.(*syntax.EnumDecl); ok && declaration.Name == annotation.Name {
			return declaration
		}
	}
	return nil
}

func (index *referenceIndex) annotationUses(document *referenceSource) error {
	for annotation := range document.annotations {
		var value, analyzed = document.resolved[annotation]
		if !analyzed || !completeAliasType(value) {
			return fmt.Errorf("references require resolved original type annotations")
		}
		var named, ok = annotation.(*syntax.NamedTypeAnnotation)
		if !ok {
			continue
		}
		var declaration = index.typeDeclaration(document, named)
		var symbol = index.declarations[declaration]
		if symbol == nil {
			continue
		}
		var span, found = enumEditorSuffixSpan(document.File, named.Span, named.Name)
		if !found {
			return fmt.Errorf("type reference has no original name token")
		}
		if err := index.add(document, symbol, span, named.Name, false); err != nil {
			return err
		}
		if named.Namespace != "" {
			if err := index.aliasUse(document, named.Namespace, named.Span); err != nil {
				return err
			}
		}
	}
	return nil
}

func (index *referenceIndex) callUses(document *referenceSource, call *syntax.CallExpr) error {
	if call.Callee == nil {
		return nil
	}
	var target = document
	var alias, name, qualified = qualifiedModuleName(call.Callee)
	if qualified {
		var module, _ = importedModule(document.DocumentState, alias, call.Callee.NodeSpan().Start.ByteOffset)
		target = index.modules[module]
		if module == nil {
			return nil
		}
		if err := index.aliasUse(document, alias, call.Callee.NodeSpan()); err != nil {
			return err
		}
	} else if identifier, ok := call.Callee.(*syntax.IdentExpr); ok {
		name = identifier.Name
	} else {
		return nil
	}
	if target == nil {
		return nil // Builtins and migrated modules have no authored destination.
	}
	var function *syntax.FunctionDecl
	var action *syntax.ActionDecl
	for _, declaration := range target.declarations {
		switch declaration := declaration.(type) {
		case *syntax.FunctionDecl:
			if declaration.Name == name {
				function = declaration
			}
		case *syntax.ActionDecl:
			if declaration.Name == name {
				action = declaration
			}
		}
	}
	var symbol *referenceSymbol
	if function != nil && document.Analyzer.ResolvedAction(call) == nil {
		if !qualified {
			var local = resolveDeclForRef(document.scopes, name, call.Callee.NodeSpan().Start.ByteOffset)
			if local == nil || !local.isFunc {
				return nil
			}
		}
		symbol = index.declarations[function]
	} else if action != nil {
		var resolved = document.Analyzer.ResolvedAction(call)
		if resolved == nil || resolved.AppleIdentifier != action.AppleIdentifier {
			return nil
		}
		symbol = index.declarations[action]
	}
	if symbol == nil {
		return nil
	}
	var span, found = enumEditorSuffixSpan(document.File, call.Callee.NodeSpan(), name)
	if !found {
		return fmt.Errorf("call has no original callable token")
	}
	if err := index.add(document, symbol, span, name, false); err != nil {
		return err
	}
	var callable syntax.Declaration = action
	if function != nil && symbol == index.declarations[function] {
		callable = function
	}
	if callable != nil {
		for _, argument := range call.NamedArgs {
			var parameter = index.parameters[callable][argument.Label]
			if parameter == nil {
				parameter = index.parameters[callable]["_"+argument.Label]
			}
			if parameter == nil {
				continue
			}
			var span, found = enumEditorNameSpan(document.File, argument.Span, argument.Label)
			if !found {
				return fmt.Errorf("argument label has no original token")
			}
			if err := index.add(document, parameter, span, argument.Label, false); err != nil {
				return err
			}
		}
	}
	return nil
}

func (index *referenceIndex) enumUse(document *referenceSource, expression syntax.Expression) error {
	var name, explicit = typeRenameEnumName(expression)
	var domain, found = document.Analyzer.SourceEnumDomain(expression, name)
	if !found || domain.Declaration == nil {
		return nil
	}
	var memberName string
	switch node := expression.(type) {
	case *syntax.EnumMemberExpr:
		memberName = node.Member
	case *syntax.MemberExpr:
		memberName = node.Property
	default:
		return nil
	}
	var member = index.members[domain.Declaration][memberName]
	if member == nil {
		return nil
	}
	var span, exact = enumEditorSuffixSpan(document.File, expression.NodeSpan(), memberName)
	if !exact {
		return fmt.Errorf("enum use has no original member token")
	}
	if err := index.add(document, member, span, memberName, false); err != nil {
		return err
	}
	if !explicit {
		return nil
	}
	var qualifier source.Span
	switch node := expression.(type) {
	case *syntax.MemberExpr:
		qualifier = node.Target.NodeSpan()
	case *syntax.EnumMemberExpr:
		var found bool
		qualifier, found = enumEditorNameSpan(document.File, node.Span, name)
		if !found {
			return fmt.Errorf("enum use has no original qualifier")
		}
	}
	var domainName = domain.Declaration.Name
	var domainSpan, ok = enumEditorSuffixSpan(document.File, qualifier, domainName)
	if !ok {
		return fmt.Errorf("enum domain has no original token")
	}
	if err := index.add(document, index.declarations[domain.Declaration], domainSpan, domainName, false); err != nil {
		return err
	}
	if alias, _, qualified := strings.Cut(name, "."); qualified {
		return index.aliasUse(document, alias, qualifier)
	}
	return nil
}

func (index *referenceIndex) build() error {
	for _, document := range index.sources {
		if err := index.declarationsForSource(document); err != nil {
			return err
		}
	}
	for _, document := range index.sources {
		for _, reference := range document.refs {
			var resolved = resolveIdentifierReference(document.scopes, reference)
			if resolved == nil {
				continue
			}
			var symbol = index.locals[document][resolved.declSpan]
			var declaration = reference.span == resolved.declSpan
			if err := index.add(document, symbol, reference.span, reference.name, declaration); err != nil {
				return err
			}
		}
		if err := index.annotationUses(document); err != nil {
			return err
		}
		for expression := range document.expressions {
			if _, analyzed := document.Analyzer.ExprTypes()[expression]; !analyzed {
				continue
			}
			if call, ok := expression.(*syntax.CallExpr); ok {
				if err := index.callUses(document, call); err != nil {
					return err
				}
			}
			if err := index.enumUse(document, expression); err != nil {
				return err
			}
		}
	}
	return nil
}

// FindSymbolReferences is read-only. Coordinates are 1-based line/rune-column,
// matching the original service; LSP performs exact UTF-16 boundary validation.
func (s *Service) FindSymbolReferences(uri string, version, line, column int, includeDeclaration bool) (SymbolReferencesResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.findSymbolReferencesLocked(uri, version, line, column, includeDeclaration)
}

// FindSymbolReferencesUTF16 validates coordinates and gathers references under
// the same source lock. Native callers can update the shared service concurrently;
// an equal-version replacement must not reinterpret an earlier rune conversion.
func (s *Service) FindSymbolReferencesUTF16(uri string, version, line, character int, includeDeclaration bool) (SymbolReferencesResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var document = s.documents[uri]
	if document == nil || document.File == nil || document.Version != version {
		return SymbolReferencesResult{}, fmt.Errorf("references require the current open document version")
	}
	if line < 0 || character < 0 {
		return SymbolReferencesResult{}, fmt.Errorf("invalid UTF-16 document position")
	}
	var position = document.File.PositionFromLSP(line, character)
	if position.LSPLine() != line || position.LSPCharacterColumn() != character {
		return SymbolReferencesResult{}, fmt.Errorf("invalid UTF-16 document position")
	}
	return s.findSymbolReferencesLocked(uri, version, position.Line, position.Column, includeDeclaration)
}

func (s *Service) findSymbolReferencesLocked(uri string, version, line, column int, includeDeclaration bool) (SymbolReferencesResult, error) {
	var result = SymbolReferencesResult{URI: uri, Version: version, Coverage: "authorized-import-closure",
		Documents: []ReferenceDocument{}, Locations: []SymbolReference{}}
	var document = s.documents[uri]
	if document == nil || document.File == nil || document.Version != version {
		return result, fmt.Errorf("references require the current open document version")
	}
	if !validDocumentPosition(document, line, column) {
		return result, fmt.Errorf("invalid document position")
	}
	if document.one != nil {
		doc := s.editorDocumentLocked(uri)
		x := doc.one.facts()
		_, target, ok := x.target(byteOffsetAtLineCol(doc.File, line, column))
		if !ok {
			return result, fmt.Errorf("no proven One symbol at position")
		}
		result.Coverage = "current-document"
		var err error
		result.Documents, err = s.editorDocumentsLocked(doc)
		if err != nil {
			return result, err
		}
		for span, t := range x.refs {
			declaration := span == target.Span
			if t == target && (includeDeclaration || !declaration) {
				result.Locations = append(result.Locations, SymbolReference{URI: uri, Span: span, Name: t.Text, Declaration: declaration})
			}
		}
		sort.Slice(result.Locations, func(i, j int) bool {
			return result.Locations[i].Span.Start.ByteOffset < result.Locations[j].Span.Start.ByteOffset
		})
		return result, nil
	}
	var index, err = s.referenceSnapshotLocked(uri, version, document.File.Content)
	if err != nil {
		return result, err
	}
	if err := index.build(); err != nil {
		return result, err
	}
	var offset = byteOffsetAtLineCol(document.File, line, column)
	var selected *referenceSymbol
	for _, occurrence := range index.occurrences {
		if occurrence.location.URI == uri && enumEditorContains(occurrence.location.Span, offset) {
			if selected != nil && selected != occurrence.symbol {
				return result, fmt.Errorf("ambiguous reference position")
			}
			selected = occurrence.symbol
		}
	}
	if selected == nil {
		return result, fmt.Errorf("no proven authored symbol at position")
	}
	var used = make(map[string]bool)
	for _, occurrence := range index.occurrences {
		if occurrence.symbol == selected && (includeDeclaration || !occurrence.location.Declaration) {
			result.Locations = append(result.Locations, occurrence.location)
			used[occurrence.location.URI] = true
		}
	}
	sort.Slice(result.Locations, func(left, right int) bool {
		var a, b = result.Locations[left], result.Locations[right]
		if a.URI != b.URI {
			return a.URI < b.URI
		}
		return a.Span.Start.ByteOffset < b.Span.Start.ByteOffset
	})
	for _, captured := range index.sources {
		if !used[captured.URI] {
			continue
		}
		var snapshot = ReferenceDocument{URI: captured.URI, Text: captured.File.Content,
			SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(captured.File.Content)))}
		if open := s.documents[captured.URI]; open != nil && open.File != nil && open.File.Content == captured.File.Content {
			var version = open.Version
			snapshot.Version = &version
		}
		result.Documents = append(result.Documents, snapshot)
	}
	sort.Slice(result.Documents, func(left, right int) bool { return result.Documents[left].URI < result.Documents[right].URI })
	return result, nil
}
