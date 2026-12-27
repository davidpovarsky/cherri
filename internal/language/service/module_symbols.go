package service

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/modules"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/workspace"
)

// DefinitionResult identifies both the defining document and its original source
// coordinates. The older Definition API intentionally remains document-local.
type DefinitionResult struct {
	URI  string
	Span source.Span
}

type moduleAnalysisIdentity struct {
	source   edition.Key
	registry *schema.Registry
	macros   string
}

type moduleEditorSnapshot struct {
	caller   *DocumentState
	analysis *DocumentState
}

func (s *Service) editorModuleIdentity(uri string, version int, text string) moduleAnalysisIdentity {
	return moduleAnalysisIdentity{
		source:   edition.Key{Edition: edition.V2, URI: uri, Version: version, Content: text, Catalog: s.registry.Fingerprint()},
		registry: s.registry, macros: s.registry.CompilerMacroFingerprint(),
	}
}

// Every imported request reauthorizes and reads current dependencies through
// the original resolver. Only the immutable semantic analysis is reused. Equal
// mtimes, cached filenames, or a caller version alone never authorize a hit.
func (s *Service) editorDocument(uri string) *DocumentState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.editorDocumentLocked(uri)
}

// editorDocumentLocked retains the original resolver/cache path while a versioned request owns s.mu.
func (s *Service) editorDocumentLocked(uri string) *DocumentState {
	doc := s.documents[uri]
	if doc != nil && doc.one != nil && doc.one.imports {
		// Always reauthorize module reads, even on an unchanged entry snapshot.
		fresh := *doc
		fresh.one = &oneDocument{tree: doc.one.tree, imports: true}
		return &fresh
	}
	if doc == nil || doc.File == nil || doc.Program == nil || !modules.HasImports(doc.Program) {
		return doc
	}
	identity := s.editorModuleIdentity(uri, doc.Version, doc.File.Content)
	candidate := doc
	if cached, ok := s.moduleEditorSnapshots[uri]; ok && cached.caller == doc && cached.analysis != nil {
		candidate = cached.analysis
	}
	graph, issue := s.resolveDocumentModulesLocked(uri, doc.File.Content, doc.Program)
	if issue == nil && candidate.moduleIdentity == identity &&
		candidate.File != nil && candidate.File.ID == source.DocumentID(uri) &&
		candidate.File.URI == uri && candidate.File.Version == doc.Version &&
		sameEditorModuleGraph(candidate.ModuleGraph, graph) {
		return candidate
	}
	// A miss follows the original complete parse/analysis path. In particular,
	// a failed authorization can never revive a previously successful graph.
	delete(s.moduleEditorSnapshots, uri)
	current := s.analyzeDocumentLocked(uri, doc.Version, doc.File.Content)
	if current.ModuleGraph != nil {
		if s.moduleEditorSnapshots == nil {
			s.moduleEditorSnapshots = make(map[string]moduleEditorSnapshot)
		}
		s.moduleEditorSnapshots[uri] = moduleEditorSnapshot{caller: doc, analysis: current}
	}
	return current
}

func sameEditorModuleMetadata(left, right *modules.Module) bool {
	if left == nil || right == nil || left.Key != right.Key || left.Path != right.Path ||
		left.Builtin != right.Builtin || left.SourceHash != right.SourceHash || left.Migrated != right.Migrated {
		return false
	}
	if left.File == nil || right.File == nil {
		return left.File == nil && right.File == nil
	}
	return left.File.ID == right.File.ID && left.File.URI == right.File.URI &&
		left.File.Version == right.File.Version && left.File.Content == right.File.Content
}

func sameEditorModuleGraph(left, right *modules.Graph) bool {
	if left == nil || right == nil || !sameEditorModuleMetadata(left.Root, right.Root) ||
		len(left.Modules) != len(right.Modules) {
		return false
	}
	type importKey struct{ alias, path string }
	for index, module := range left.Modules {
		other := right.Modules[index]
		if !sameEditorModuleMetadata(module, other) || len(module.Imports) != len(other.Imports) {
			return false
		}
		imports := make(map[importKey]*syntax.ImportDecl, len(other.Imports))
		for declaration := range other.Imports {
			key := importKey{declaration.Alias, declaration.Path}
			if imports[key] != nil {
				return false
			}
			imports[key] = declaration
		}
		for declaration, dependency := range module.Imports {
			matched := imports[importKey{declaration.Alias, declaration.Path}]
			if matched == nil || declaration.Span != matched.Span ||
				!sameEditorModuleMetadata(dependency, other.Imports[matched]) {
				return false
			}
		}
	}
	return true
}

type moduleFunction struct {
	alias    string
	module   *modules.Module
	function *syntax.FunctionDecl
}

// Only direct imports belong to this namespace. Imported modules' own aliases
// are not re-exported; the existing lexical resolver decides local shadowing.
func importedModule(doc *DocumentState, alias string, offset int) (*modules.Module, bool) {
	if doc == nil || doc.ModuleGraph == nil || doc.ModuleGraph.Root == nil {
		return nil, false
	}
	for declaration, module := range doc.ModuleGraph.Root.Imports {
		if declaration.Alias != alias {
			continue
		}
		declarations, _ := collectScopesAndRefs(doc.File, doc.Program)
		if resolveDeclForRef(declarations, alias, offset) != nil {
			return nil, true
		}
		return module, true
	}
	return nil, false
}

func importedFunction(doc *DocumentState, alias, name string, offset int) *moduleFunction {
	module, _ := importedModule(doc, alias, offset)
	if module == nil || module.Program == nil || module.File == nil {
		return nil
	}
	var found *syntax.FunctionDecl
	for _, declaration := range module.Program.Declarations {
		if fn, ok := declaration.(*syntax.FunctionDecl); ok && fn.Name == name {
			if found != nil {
				return nil
			}
			found = fn
		}
	}
	if found == nil {
		return nil
	}
	return &moduleFunction{alias: alias, module: module, function: found}
}

func qualifiedModuleName(callee syntax.Expression) (string, string, bool) {
	switch member := callee.(type) {
	case *syntax.MemberExpr:
		if name, ok := member.Target.(*syntax.IdentExpr); ok {
			return name.Name, member.Property, true
		}
	case *syntax.EnumMemberExpr:
		return member.TypeName, member.Member, true
	}
	return "", "", false
}

// Navigation and hover require an actual analyzed call, not a same-spelled word
// in a comment, literal, annotation, record key, or another module's source.
func moduleFunctionAt(doc *DocumentState, line, column int) (*moduleFunction, source.Span) {
	if !validDocumentPosition(doc, line, column) || doc.Analyzer == nil {
		return nil, source.Span{}
	}
	offset := byteOffsetAtLineCol(doc.File, line, column)
	for expression := range doc.Analyzer.ExprTypes() {
		call, ok := expression.(*syntax.CallExpr)
		if !ok || call.Callee == nil {
			continue
		}
		span := call.Callee.NodeSpan()
		if span.Document != doc.File.ID {
			continue
		}
		alias, name, qualified := qualifiedModuleName(call.Callee)
		if !qualified {
			continue
		}
		end := span.End.ByteOffset
		start := end - len(name)
		if start < span.Start.ByteOffset || end > len(doc.File.Content) || start < 0 ||
			doc.File.Content[start:end] != name || offset < start || offset > end {
			continue
		}
		target := importedFunction(doc, alias, name, span.Start.ByteOffset)
		if target != nil {
			return target, doc.File.SpanForOffsets(start, end)
		}
	}
	return nil, source.Span{}
}

func importedFunctionSignature(target *moduleFunction, context enumCallContext) *SignatureHelpResult {
	fn := *target.function // qualify the display name without mutating the parsed AST
	fn.Name = target.alias + "." + fn.Name
	return functionSignature(&DocumentState{File: target.module.File}, &fn, context)
}

func moduleHover(doc *DocumentState, line, column int) *HoverResult {
	target, span := moduleFunctionAt(doc, line, column)
	if target == nil {
		return nil
	}
	label := importedFunctionSignature(target, enumCallContext{}).Label
	return &HoverResult{Contents: fmt.Sprintf("\x60\x60\x60cherri\n%s\n\x60\x60\x60", label), Span: span}
}

// enumCallContext already owns the active nested/named argument. Inspect its
// exact callee tokens to recover the namespace without changing the shared
// argument parser or allowing a qualified name to borrow an unqualified symbol.
func (s *Service) moduleSignatureHelp(doc *DocumentState, tokens []syntax.Token, context enumCallContext) (*SignatureHelpResult, enumCallContext, bool) {
	for index, token := range tokens {
		if token.Span != context.calleeSpan || token.Type != syntax.TokenIdent {
			continue
		}
		if index < 1 || tokens[index-1].Type != syntax.TokenDot {
			return nil, context, false
		}
		if index < 2 || tokens[index-2].Type != syntax.TokenIdent ||
			index >= 3 && tokens[index-3].Type == syntax.TokenDot {
			return nil, context, true
		}
		alias := tokens[index-2]
		module, imported := importedModule(doc, alias.Text, alias.Span.Start.ByteOffset)
		if !imported || module == nil {
			return nil, context, true
		}
		target := importedFunction(doc, alias.Text, token.Text, alias.Span.Start.ByteOffset)
		if target != nil {
			return importedFunctionSignature(target, context), context, true
		}
		// Preserve canonical/custom action modules through the same existing
		// signature renderer, but select their actually bound qualified schema.
		// A missing export must never borrow an unqualified action or function.
		if module.Program != nil {
			for _, declaration := range module.Program.Declarations {
				if fn, ok := declaration.(*syntax.FunctionDecl); ok && fn.Name == token.Text {
					return nil, context, true // ambiguous/invalid authored function
				}
			}
		}
		qualified := alias.Text + "." + token.Text
		if _, found := s.documentRegistry(doc).LookupAction(qualified); found {
			context.name = qualified
			return nil, context, false
		}
		return nil, context, true
	}
	return nil, context, false
}

// A member completion replaces only the member token. The alias and its authored
// whitespace remain intact. Lexing the actual complete document preserves
// the rest of a partially typed identifier after the cursor.
func (s *Service) moduleCompletions(doc *DocumentState, line, column int) ([]CompletionItem, bool) {
	if !validDocumentPosition(doc, line, column) {
		return nil, false
	}
	offset := byteOffsetAtLineCol(doc.File, line, column)
	tokens, _ := enumCompletionTokens(doc.File, offset)
	if len(tokens) == 0 {
		return nil, false
	}
	end := len(tokens) - 1
	if tokens[end].Type == syntax.TokenIdent {
		end--
	}
	if end < 1 || tokens[end].Type != syntax.TokenDot || tokens[end-1].Type != syntax.TokenIdent {
		return nil, false
	}
	if end >= 2 && tokens[end-2].Type == syntax.TokenDot {
		return nil, false
	}
	last := tokens[len(tokens)-1].Span.End.ByteOffset
	if last > offset || strings.Trim(doc.File.Content[last:offset], " \t") != "" {
		return nil, false
	}
	alias := tokens[end-1]
	if moduleTypePosition(doc, alias.Span.Start.ByteOffset) {
		return nil, true
	}
	module, imported := importedModule(doc, alias.Text, alias.Span.Start.ByteOffset)
	if !imported {
		return nil, false
	}
	if module == nil {
		return nil, true
	}
	// Existing canonical action modules keep their original schema completion.
	if module.Builtin != "" {
		return nil, false
	}
	if module.Program == nil || module.File == nil {
		return nil, true
	}
	var items []CompletionItem
	functions := map[string]int{}
	actions := map[string]int{}
	for _, declaration := range module.Program.Declarations {
		switch declaration := declaration.(type) {
		case *syntax.FunctionDecl:
			functions[declaration.Name]++
		case *syntax.ActionDecl:
			actions[declaration.Name]++
		}
	}
	for _, declaration := range module.Program.Declarations {
		switch declaration := declaration.(type) {
		case *syntax.FunctionDecl:
			if functions[declaration.Name] != 1 {
				continue
			}
			target := &moduleFunction{alias: alias.Text, module: module, function: declaration}
			items = append(items, CompletionItem{Label: declaration.Name, Kind: CompletionKindFunction,
				Detail: importedFunctionSignature(target, enumCallContext{}).Label})
		case *syntax.ActionDecl:
			// Match analyzer.moduleCallName: an authored function owns the
			// spelling before a same-named registered action.
			if functions[declaration.Name] != 0 || actions[declaration.Name] != 1 {
				continue
			}
			action, found := s.documentRegistry(doc).LookupAction(alias.Text + "." + declaration.Name)
			if !found {
				continue
			}
			items = append(items, CompletionItem{Label: declaration.Name, Kind: CompletionKindFunction,
				Detail:        fmt.Sprintf("action %s(...)%s -> %s", action.CallableName, scopedBlockDisplaySuffix(action), action.OutputTypeName),
				Documentation: action.Docs.Description})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Label < items[j].Label })
	replacement := doc.File.SpanForOffsets(offset, offset)
	if tokens[len(tokens)-1].Type == syntax.TokenIdent {
		memberStart := tokens[len(tokens)-1].Span.Start.ByteOffset
		lexer := syntax.NewLexer(doc.File)
		for {
			token := lexer.NextToken()
			if token.Type == syntax.TokenEOF || token.Span.Start.ByteOffset > memberStart {
				break
			}
			if token.Type == syntax.TokenIdent && token.Span.Start.ByteOffset == memberStart {
				replacement = token.Span
				break
			}
		}
	}
	for i := range items {
		items[i].TextEdit = &TextEdit{Span: replacement, NewText: items[i].Label}
	}
	return items, true
}

// DefinitionLocation adds cross-file destinations without changing old mobile
// and native callers of Definition, which still receive current-document spans.
func (s *Service) DefinitionLocation(uri string, line, column int) *DefinitionResult {
	return s.definitionLocationDocument(s.editorDocument(uri), uri, line, column)
}

func (s *Service) definitionLocationDocument(doc *DocumentState, uri string, line, column int) *DefinitionResult {
	if doc == nil {
		return nil
	}
	if doc.one != nil {
		return doc.one.facts().definition(byteOffsetAtLineCol(doc.File, line, column))
	}
	if target, matched := typeAliasDefinition(doc, line, column); matched {
		return target
	}
	if target, matched := moduleEnumDefinition(doc, line, column); matched {
		return target
	}
	if target, _ := moduleFunctionAt(doc, line, column); target != nil {
		module := target.module
		if module.Migrated || module.Builtin != "" || strings.HasPrefix(module.Key, "builtin:") ||
			strings.HasPrefix(module.Key, "builtin-action:") || !filepath.IsLocal(module.Path) {
			return nil
		}
		entry, local := workspace.FilePath(doc.URI)
		if !local {
			return nil
		}
		path := filepath.Join(filepath.Dir(entry), filepath.FromSlash(module.Path))
		destination := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
		declarations, _ := collectScopesAndRefs(module.File, module.Program)
		moduleDoc := &DocumentState{File: module.File, Program: module.Program}
		for _, declaration := range declarations {
			if authoredFunctionForDeclaration(moduleDoc, &declaration) != target.function {
				continue
			}
			span := declaration.declSpan
			span.Document = source.DocumentID(destination)
			return &DefinitionResult{URI: destination, Span: span}
		}
		return nil
	}
	ref, declarations, _, found := semanticIdentifierAt(doc, line, column)
	if !found {
		return nil
	}
	if resolved := resolveIdentifierReference(declarations, ref); resolved != nil {
		return &DefinitionResult{URI: uri, Span: resolved.declSpan}
	}
	return nil
}

// Type annotations use the same token spelling as members but do not own an
// expression namespace. Inspect the actual authored annotation spans, including
// bindings nested inside control/action blocks; do not guess from a preceding
// colon, which may also belong to a named argument or Dictionary value.
func moduleTypePosition(doc *DocumentState, offset int) bool {
	if doc.Program == nil {
		return false
	}
	annotation := func(value syntax.TypeAnnotation) bool {
		if value == nil {
			return false
		}
		span := value.NodeSpan()
		return span.Document == doc.File.ID && offset >= span.Start.ByteOffset && offset < span.End.ByteOffset
	}
	var statement func(syntax.Statement) bool
	var expression func(syntax.Expression) bool
	expression = func(value syntax.Expression) bool {
		if value == nil {
			return false
		}
		switch value := value.(type) {
		case *syntax.IfStmt:
			return statement(value)
		case *syntax.ForStmt:
			return statement(value)
		case *syntax.RepeatStmt:
			return statement(value)
		case *syntax.MenuStmt:
			return statement(value)
		case *syntax.CallExpr:
			if expression(value.PrimaryArg) {
				return true
			}
			for _, arg := range value.NamedArgs {
				if expression(arg.Value) {
					return true
				}
			}
			return value.Block != nil && statement(value.Block.Body)
		case *syntax.ListExpr:
			for _, item := range value.Elements {
				if expression(item) {
					return true
				}
			}
		case *syntax.MapExpr:
			for _, item := range value.Entries {
				if expression(item.Key) || expression(item.Value) {
					return true
				}
			}
		case *syntax.RecordExpr:
			for _, item := range value.Fields {
				if expression(item.Value) {
					return true
				}
			}
		case *syntax.UnaryExpr:
			return expression(value.Operand)
		case *syntax.BinaryExpr:
			return expression(value.Left) || expression(value.Right)
		case *syntax.FStringExpr:
			for _, part := range value.Parts {
				if part.IsExpr && expression(part.Expr) {
					return true
				}
			}
		}
		return false
	}
	statement = func(value syntax.Statement) bool {
		if value == nil {
			return false
		}
		switch value := value.(type) {
		case *syntax.BindingStmt:
			return annotation(value.TypeExpr) || expression(value.Value)
		case *syntax.AssignStmt:
			return expression(value.Value)
		case *syntax.ExprStmt:
			return expression(value.Expr)
		case *syntax.ReturnStmt:
			return expression(value.Value)
		case *syntax.YieldStmt:
			return expression(value.Value)
		case *syntax.BlockStmt:
			if value == nil {
				return false
			}
			for _, child := range value.Statements {
				if statement(child) {
					return true
				}
			}
		case *syntax.IfStmt:
			return expression(value.Condition) || statement(value.ThenBlock) || statement(value.ElseBlock)
		case *syntax.ForStmt:
			return expression(value.Iterable) || statement(value.BodyBlock)
		case *syntax.RepeatStmt:
			return expression(value.Count) || statement(value.BodyBlock)
		case *syntax.MenuStmt:
			if expression(value.Prompt) {
				return true
			}
			for _, item := range value.Cases {
				if statement(item.BodyBlock) {
					return true
				}
			}
		}
		return false
	}
	for _, declaration := range doc.Program.Declarations {
		switch declaration := declaration.(type) {
		case *syntax.TypeDecl:
			if annotation(declaration.TypeExpr) {
				return true
			}
		case *syntax.FunctionDecl:
			if annotation(declaration.ReturnType) {
				return true
			}
			for _, parameter := range declaration.Parameters {
				if annotation(parameter.TypeExpr) || expression(parameter.DefaultExpr) {
					return true
				}
			}
			if statement(declaration.Body) {
				return true
			}
		case *syntax.ActionDecl:
			if annotation(declaration.ReturnType) {
				return true
			}
			for _, parameter := range declaration.Parameters {
				if annotation(parameter.TypeExpr) || expression(parameter.DefaultExpr) {
					return true
				}
			}
		}
	}
	for _, child := range doc.Program.Statements {
		if statement(child) {
			return true
		}
	}
	return false
}
