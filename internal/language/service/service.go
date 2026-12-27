package service

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/assets"
	"github.com/electrikmilk/cherri/internal/language/modules"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// CompletionItemKind represents categories of completion suggestions.
type CompletionItemKind int

const (
	CompletionKindFunction CompletionItemKind = iota
	CompletionKindVariable
	CompletionKindParameter
	CompletionKindEnum
	CompletionKindKeyword
	CompletionKindSnippet
)

// CompletionItem represents a completion candidate.
type CompletionItem struct {
	Label         string             `json:"label"`
	Kind          CompletionItemKind `json:"kind"`
	Detail        string             `json:"detail,omitempty"`
	Documentation string             `json:"documentation,omitempty"`
	InsertText    string             `json:"insertText,omitempty"`
	TextEdit      *TextEdit          `json:"textEdit,omitempty"`
}

// HoverResult represents hover information at a position.
type HoverResult struct {
	Contents string      `json:"contents"` // Markdown
	Span     source.Span `json:"span"`
}

// SignatureHelpResult represents parameter help for an active call expression.
type SignatureHelpResult struct {
	Label           string   `json:"label"`
	Documentation   string   `json:"documentation,omitempty"`
	Parameters      []string `json:"parameters"`
	ActiveParameter int      `json:"activeParameter"`
}

// TextEdit represents a range replacement in source text.
type TextEdit struct {
	Span    source.Span `json:"span"`
	NewText string      `json:"newText"`
}

// DocumentState holds in-memory parsed and analyzed state for an open file.
type DocumentState struct {
	one               *oneDocument
	AssetDiagnostics  []analysis.Diagnostic
	AssetDependencies []assets.Snapshot
	URI               string
	Version           int
	File              *source.File
	Program           *syntax.Program
	ParseErrors       []syntax.ParseError
	Analyzer          *analysis.Analyzer
	ModuleDiagnostics []analysis.Diagnostic
	ModuleGraph       *modules.Graph
	moduleIdentity    moduleAnalysisIdentity
}

// Service is the shared language service implementation for CLI, LSP, and iOS bridge.
type Service struct {
	forceOne              bool
	checkOne              OneChecker
	assetCache            *assets.Cache
	mu                    sync.RWMutex
	registry              *schema.Registry
	documents             map[string]*DocumentState
	moduleEditorSnapshots map[string]moduleEditorSnapshot
}

// NewService creates a new language service instance.
func NewService(registry *schema.Registry) *Service {
	return NewServiceWithAssetCache(registry, nil)
}

// NewServiceWithAssetCache allows a host to share its bounded cache with compilation.
func NewServiceWithAssetCache(registry *schema.Registry, cache *assets.Cache) *Service {
	if cache == nil {
		cache = assets.Shared()
	}
	if registry == nil {
		registry = schema.DefaultRegistry()
	}
	return &Service{
		assetCache: cache,
		registry:   registry.Clone(),
		documents:  make(map[string]*DocumentState),
	}
}

// OpenDocument opens or creates a document in the service.
// If version > 0 and an existing document has a strictly newer version, the stale edit is ignored.
func (s *Service) OpenDocument(uri string, version int, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.openDocumentLocked(uri, version, text)
}

// The caller owns s.mu; a response snapshot can update and analyze atomically.
func (s *Service) openDocumentLocked(uri string, version int, text string) {
	if existing, ok := s.documents[uri]; ok && version > 0 && existing.Version > version {
		return
	}

	s.documents[uri] = s.analyzeDocumentLocked(uri, version, text)
	delete(s.moduleEditorSnapshots, uri)
	s.refreshAssetDiagnosticsLocked(s.documents[uri])
}

// ChangeDocument updates content of an open document, ignoring stale lower-version updates.
func (s *Service) ChangeDocument(uri string, version int, text string) {
	s.OpenDocument(uri, version, text)
}

// DocumentVersion returns the current version of an open document, or 0 if not open.
func (s *Service) DocumentVersion(uri string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if doc, ok := s.documents[uri]; ok {
		return doc.Version
	}
	return 0
}

// CloseDocument removes a document from the service.
func (s *Service) CloseDocument(uri string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.documents, uri)
	delete(s.moduleEditorSnapshots, uri)
}

// Analyze returns all parse and semantic diagnostics for a document.
func (s *Service) Analyze(uri string) ([]analysis.Diagnostic, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	diagnostics, fingerprint, _ := s.analyzeDocumentSnapshotLocked(uri)
	return diagnostics, fingerprint
}

// AnalyzeVersioned returns diagnostics and their active version from the same
// locked document snapshot. A concurrent edit cannot relabel older diagnostics
// with its newer version. Stale input retains the existing update semantics.
func (s *Service) AnalyzeVersioned(uri string, version int, text string) ([]analysis.Diagnostic, string, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.openDocumentLocked(uri, version, text)
	return s.analyzeDocumentSnapshotLocked(uri)
}

func (s *Service) analyzeDocumentSnapshotLocked(uri string) ([]analysis.Diagnostic, string, int) {
	doc, ok := s.documents[uri]
	if ok && doc.one != nil {
		doc = s.editorDocumentLocked(uri)
		return doc.one.diagnostics(s.checkOne), s.registry.Fingerprint(), doc.Version
	}
	if ok && modules.HasImports(doc.Program) {
		doc = s.analyzeDocumentLocked(uri, doc.Version, doc.File.Content)
		s.documents[uri] = doc
		delete(s.moduleEditorSnapshots, uri)
	}
	if ok {
		s.refreshAssetDiagnosticsLocked(doc)
	}

	if !ok {
		return nil, s.registry.Fingerprint(), 0
	}

	diags := append([]analysis.Diagnostic(nil), doc.ModuleDiagnostics...)
	diags = append(diags, doc.AssetDiagnostics...)

	// 1. Add parse errors
	for _, pe := range doc.ParseErrors {
		diags = append(diags, analysis.Diagnostic{
			Code:     pe.DiagnosticCode(),
			Severity: analysis.SeverityError,
			Span:     pe.Span,
			Message:  pe.Message,
		})
	}

	// 2. Add semantic diagnostics
	if doc.Analyzer != nil {
		diags = append(diags, doc.Analyzer.Diagnostics()...)
	}

	return uniqueDocumentDiagnostics(diags), s.registry.Fingerprint(), doc.Version
}

// SchemaFingerprint returns the fingerprint of the underlying schema registry.
func (s *Service) SchemaFingerprint() string {
	return s.registry.Fingerprint()
}

// Format formats the document text using canonical Cherri v2 formatting.
func (s *Service) Format(uri string) (string, error) {
	edit, err := s.FormatEdit(uri)
	return edit.NewText, err
}

func completionKindPriority(kind CompletionItemKind) int {
	switch kind {
	case CompletionKindParameter:
		return 0
	case CompletionKindEnum:
		return 1
	case CompletionKindVariable:
		return 2
	case CompletionKindFunction:
		return 3
	case CompletionKindKeyword:
		return 4
	default:
		return 5
	}
}

func sliceLineRunesUpToCol(lineText string, col int) string {
	runes := []rune(lineText)
	if col-1 >= 0 && col-1 <= len(runes) {
		return string(runes[:col-1])
	}
	return lineText
}

// Complete returns contextual completions at the given 1-based line and column.
func (s *Service) Complete(uri string, line, col int) []CompletionItem {
	return s.completeDocument(s.editorDocument(uri), line, col)
}

func (s *Service) completeDocument(doc *DocumentState, line, col int) []CompletionItem {
	if doc != nil && doc.one != nil {
		return doc.one.facts().complete(byteOffsetAtLineCol(doc.File, line, col))
	}

	var items []CompletionItem
	if doc == nil {
		return items
	}

	if aliases, typed := s.typeAliasCompletions(doc, line, col); typed {
		return aliases
	}

	importedEnums := s.moduleEnumCompletions(doc, line, col)
	if importedEnums.namespace {
		return importedEnums.items
	}
	if members, qualified := s.moduleCompletions(doc, line, col); qualified {
		return members
	}

	var offset = byteOffsetAtLineCol(doc.File, line, col)
	tokens, context := enumCompletionTokens(doc.File, offset)
	// Parameter ownership and types come from the same analyzed call as variables.
	items = append(items, s.contextualParameterCompletions(doc, context)...)

	// 2. Members of only the active enum domain.
	if importedEnums.context {
		items = append(items, importedEnums.items...)
	} else {
		items = append(items, s.enumCompletions(doc, line, col)...)
	}

	compatible, typedContext := s.compatibleCompletionVariables(doc, context)

	// 3. Use the same lexical resolution as definition and rename. A binding
	// becomes visible after its initializer and never leaks beyond its block.
	declarations, references := collectScopesAndRefs(doc.File, doc.Program)
	if doc.Program != nil {
		seen := make(map[string]bool)
		for _, candidate := range declarations {
			if seen[candidate.name] {
				continue
			}
			declaration := resolveDeclForRef(declarations, candidate.name, offset)
			if declaration == nil {
				continue
			}
			seen[candidate.name] = true
			if !declaration.isFunc && typedContext {
				if _, proven := compatible[declaration.name]; !proven {
					continue
				}
			}
			item := CompletionItem{Label: declaration.name, Kind: CompletionKindVariable, Detail: "variable"}
			if declaration.isFunc {
				item.Kind = CompletionKindFunction
				item.Detail = fmt.Sprintf("function %s(...)", declaration.name)
			}
			items = append(items, item)
		}
	}

	var triggerInputs = nativeTriggerCompletionContext(doc.Program, declarations, references, tokens, offset)
	for _, input := range schema.NativeTriggerInputs() {
		if !triggerInputs[input.Name] {
			continue
		}
		if typedContext {
			if _, proven := compatible[input.Name]; !proven {
				continue
			}
		}
		items = append(items, CompletionItem{
			Label: input.Name, Kind: CompletionKindVariable, Detail: "AnyContent (trigger input)",
			Documentation: "Content supplied by the " + input.Family + " automation; requires the native trigger context.",
		})
	}

	// 4. Action completions
	for _, a := range append(s.documentRegistry(doc).AllActions(), s.documentRegistry(doc).CompilerMacros()...) {
		items = append(items, CompletionItem{
			Label:         a.CallableName,
			Kind:          CompletionKindFunction,
			Detail:        fmt.Sprintf("action %s(...)%s -> %s", a.CallableName, scopedBlockDisplaySuffix(a), a.OutputTypeName),
			Documentation: a.Docs.Description,
			InsertText:    a.Docs.InsertionSnippet,
		})
	}

	// 5. Keywords
	keywords := []string{"let", "var", "function", "return", "yield", "if", "else", "for", "repeat", "menu", "import", "shortcut"}
	for _, kw := range keywords {
		items = append(items, CompletionItem{
			Label: kw,
			Kind:  CompletionKindKeyword,
		})
	}

	// Deduplicate items preserving priority order
	seen := make(map[string]bool)
	var deduped []CompletionItem
	for _, it := range items {
		key := fmt.Sprintf("%s:%d", it.Label, it.Kind)
		if !seen[key] {
			seen[key] = true
			deduped = append(deduped, it)
		}
	}

	// Sort items: contextual Parameters and Enums first, then Variables, Functions, Keywords, Actions.
	// Within the same kind, sort by Label.
	sort.SliceStable(deduped, func(i, j int) bool {
		ki := completionKindPriority(deduped[i].Kind)
		kj := completionKindPriority(deduped[j].Kind)
		if ki != kj {
			return ki < kj
		}
		return deduped[i].Label < deduped[j].Label
	})

	attachCompletionEdits(doc, line, col, deduped)
	return deduped
}

func extractWordAtRuneCol(lineText string, col int) (word string, startRune int, endRune int, ok bool) {
	runes := []rune(lineText)
	if len(runes) == 0 {
		return "", 0, 0, false
	}
	colIdx := col - 1
	if colIdx < 0 {
		colIdx = 0
	}
	if colIdx >= len(runes) {
		colIdx = len(runes) - 1
	}
	if !isIdentChar(runes[colIdx]) && colIdx > 0 && isIdentChar(runes[colIdx-1]) {
		colIdx--
	}
	if !isIdentChar(runes[colIdx]) {
		return "", 0, 0, false
	}
	start := colIdx
	for start > 0 && isIdentChar(runes[start-1]) {
		start--
	}
	end := colIdx
	for end < len(runes) && isIdentChar(runes[end]) {
		end++
	}
	if start >= end {
		return "", 0, 0, false
	}
	return string(runes[start:end]), start, end, true
}

// Hover returns hover information at 1-based line and column.
func (s *Service) Hover(uri string, line, col int) *HoverResult {
	return s.hoverDocument(s.editorDocument(uri), line, col)
}

func (s *Service) hoverDocument(doc *DocumentState, line, col int) *HoverResult {
	if doc != nil && doc.one != nil {
		return doc.one.facts().hover(byteOffsetAtLineCol(doc.File, line, col))
	}
	if doc == nil {
		return nil
	}
	if hover := typeAliasHover(doc, line, col); hover != nil {
		return hover
	}
	if hover := moduleEnumHover(doc, line, col); hover != nil {
		return hover
	}
	if hover := moduleHover(doc, line, col); hover != nil {
		return hover
	}
	ref, declarations, _, found := semanticIdentifierAt(doc, line, col)
	if !found {
		return nil
	}
	word := ref.name
	if declaration := resolveIdentifierReference(declarations, ref); declaration != nil {
		if fn := authoredFunctionForDeclaration(doc, declaration); fn != nil {
			var params []string
			for _, parameter := range fn.Parameters {
				params = append(params, parameter.Name)
			}
			return &HoverResult{Contents: fmt.Sprintf("\x60\x60\x60cherri\nfunction %s(%s)\n\x60\x60\x60", fn.Name, strings.Join(params, ", ")), Span: ref.span}
		}
		return &HoverResult{Contents: fmt.Sprintf("\x60\x60\x60cherri\n(variable) %s\n\x60\x60\x60", declaration.name), Span: ref.span}
	}
	if a, found := s.documentRegistry(doc).LookupAction(word); found {
		var md strings.Builder
		fmt.Fprintf(&md, "### %s\n\n", a.CallableName)
		fmt.Fprintf(&md, "**Action:** `%s`\n\n", a.AppleIdentifier)
		if a.Docs.Description != "" {
			fmt.Fprintf(&md, "%s\n\n", a.Docs.Description)
		}
		md.WriteString("**Parameters:**\n")
		for _, p := range a.Parameters {
			opt := ""
			if p.Optional {
				opt = " (optional)"
			}
			fmt.Fprintf(&md, "- `%s`: `%s`%s\n", p.Label, p.TypeName, opt)
		}
		output := a.OutputTypeName
		inferred, contextual := inferredCallResultAt(doc, word, line, col)
		if contextual {
			output = inferred.Name()
		}
		if output != "" && (output != "Unknown" || contextual) {
			fmt.Fprintf(&md, "\n**Returns:** `%s`\n", output)
		}

		span := ref.span

		return &HoverResult{
			Contents: md.String(),
			Span:     span,
		}
	}

	return nil
}

// SignatureHelp returns active signature and parameter information at 1-based line and column.
func (s *Service) SignatureHelp(uri string, line, col int) *SignatureHelpResult {
	return s.signatureHelpDocument(s.editorDocument(uri), line, col)
}

func (s *Service) signatureHelpDocument(doc *DocumentState, line, col int) *SignatureHelpResult {
	if doc != nil && doc.one != nil {
		return doc.one.facts().signature(byteOffsetAtLineCol(doc.File, line, col))
	}
	if doc == nil || !validDocumentPosition(doc, line, col) {
		return nil
	}
	tokens, context := enumCompletionTokens(doc.File, byteOffsetAtLineCol(doc.File, line, col))
	signature, context, qualified := s.moduleSignatureHelp(doc, tokens, context)
	if qualified {
		return signature
	}
	callIdent := context.name
	if callIdent == "" {
		return nil
	}
	activeParam := len(context.arguments) - 1
	declarations, _ := collectScopesAndRefs(doc.File, doc.Program)
	if declaration := resolveDeclForRef(declarations, callIdent, context.calleeSpan.Start.ByteOffset); declaration != nil {
		fn := authoredFunctionForDeclaration(doc, declaration)
		if fn == nil {
			return nil
		}
		return functionSignature(doc, fn, context)
	}
	if act, found := s.documentRegistry(doc).LookupAction(callIdent); found {
		params := make([]string, len(act.Parameters))
		parameters := make([]enumCompletionParameter, len(act.Parameters))
		primary := -1
		for i, p := range act.Parameters {
			parameters[i] = enumCompletionParameter{name: p.ID, label: p.Label}
			if selected, ok := act.PrimaryParameter(); ok && selected == &act.Parameters[i] {
				primary = i
			}
			opt := ""
			if p.Optional {
				opt = "?"
			}
			params[i] = fmt.Sprintf("%s%s: %s", p.Label, opt, p.TypeName)
		}
		if index, _ := activeCallParameter(parameters, primary, context); index >= 0 {
			activeParam = index
		}
		if activeParam >= len(params) && len(params) > 0 {
			activeParam = len(params) - 1
		}
		ret := "Void"
		if act.OutputTypeName != "" {
			ret = act.OutputTypeName
		}
		if inferred, contextual := inferredCallResultAt(doc, callIdent, context.calleeSpan.Start.Line, context.calleeSpan.Start.Column); contextual {
			ret = inferred.Name()
		}
		return &SignatureHelpResult{
			Label:           fmt.Sprintf("%s(%s)%s -> %s", act.CallableName, strings.Join(params, ", "), scopedBlockDisplaySuffix(act), ret),
			Documentation:   act.Docs.Description,
			Parameters:      params,
			ActiveParameter: activeParam,
		}
	}

	return nil
}

type scopedDeclaration struct {
	name              string
	declSpan          source.Span // exact span of the identifier at declaration site
	scopeSpan         source.Span // enclosing lexical scope span
	isFunc            bool
	scopeEndExclusive bool
	ownerSpan         source.Span // complete lexical scope, independent of visibility start
	parameter         bool
}

type identRef struct {
	name        string
	span        source.Span
	declaration *source.Span // explicit owner for a user-function argument label
	label       bool
}

func collectScopesAndRefs(file *source.File, prog *syntax.Program) ([]scopedDeclaration, []identRef) {
	if file == nil || prog == nil {
		return nil, nil
	}

	// Tokenize file to locate exact identifier token spans for declaration sites
	lexer := syntax.NewLexer(file)
	var identTokens []syntax.Token
	var blockInputTokens []syntax.Token
	// Binding names may be contextual keywords under the original parser.
	// Keep their actual next token instead of inventing a span at let/var.
	bindingNameTokens := map[int]syntax.Token{}
	var previous syntax.Token
	for {
		tok := lexer.NextToken()
		if tok.Type == syntax.TokenEOF {
			break
		}
		if previous.Type == syntax.TokenLet || previous.Type == syntax.TokenVar {
			bindingNameTokens[previous.Span.Start.ByteOffset] = tok
		}
		previous = tok
		if tok.Type == syntax.TokenIdent {
			identTokens = append(identTokens, tok)
		}
		if tok.Type == syntax.TokenIn {
			blockInputTokens = append(blockInputTokens, tok)
		}
	}

	findIdentSpanAfter := func(offset int, name string) source.Span {
		for _, tok := range identTokens {
			if tok.Span.Start.ByteOffset >= offset && tok.Text == name {
				return tok.Span
			}
		}
		return file.SpanForOffsets(offset, offset+len(name))
	}

	progScope := prog.Span
	if progScope.End.ByteOffset < len(file.Content) {
		progScope = file.SpanForOffsets(0, len(file.Content))
	}

	var decls []scopedDeclaration
	var refs []identRef
	var calls []*syntax.CallExpr
	functions := map[int]*syntax.FunctionDecl{}

	var walkExpr func(expr syntax.Expression)
	var walkStmt func(stmt syntax.Statement, currentScope source.Span)

	walkExpr = func(expr syntax.Expression) {
		if expr == nil {
			return
		}
		switch e := expr.(type) {
		case *syntax.IdentExpr:
			refs = append(refs, identRef{name: e.Name, span: e.Span})
		case *syntax.FStringExpr:
			for _, part := range e.Parts {
				if part.IsExpr {
					walkExpr(part.Expr)
				}
			}
		case *syntax.UnaryExpr:
			walkExpr(e.Operand)
		case *syntax.BinaryExpr:
			walkExpr(e.Left)
			walkExpr(e.Right)
		case *syntax.CallExpr:
			calls = append(calls, e)
			walkExpr(e.Callee)
			if e.PrimaryArg != nil {
				walkExpr(e.PrimaryArg)
			}
			for _, arg := range e.NamedArgs {
				walkExpr(arg.Value)
			}
			if e.Block != nil && e.Block.Body != nil {
				parameters, parameterRefs := scopedBlockSymbols(file, e.Block, blockInputTokens)
				decls = append(decls, parameters...)
				refs = append(refs, parameterRefs...)
				walkStmt(e.Block.Body, e.Block.Body.Span)
			}
		case *syntax.MemberExpr:
			walkExpr(e.Target)
		case *syntax.IndexExpr:
			walkExpr(e.Target)
			walkExpr(e.Index)
		case *syntax.ListExpr:
			for _, el := range e.Elements {
				walkExpr(el)
			}
		case *syntax.MapExpr:
			for _, entry := range e.Entries {
				walkExpr(entry.Key)
				walkExpr(entry.Value)
			}
		case *syntax.RecordExpr:
			for _, f := range e.Fields {
				walkExpr(f.Value)
			}
		case *syntax.IfStmt:
			walkStmt(e, progScope)
		case *syntax.RepeatStmt:
			walkStmt(e, progScope)
		case *syntax.ForStmt:
			walkStmt(e, progScope)
		case *syntax.MenuStmt:
			walkStmt(e, progScope)
		}
	}

	walkStmt = func(stmt syntax.Statement, currentScope source.Span) {
		if stmt == nil {
			return
		}
		switch s := stmt.(type) {
		case *syntax.BindingStmt:
			walkExpr(s.Value)
			declSpan := findIdentSpanAfter(s.Span.Start.ByteOffset, s.Name)
			if token, found := bindingNameTokens[s.Span.Start.ByteOffset]; found && token.Text == s.Name {
				declSpan = token.Span
			}
			decls = append(decls, scopedDeclaration{
				name:              s.Name,
				ownerSpan:         currentScope,
				declSpan:          declSpan,
				scopeSpan:         file.SpanForOffsets(s.Span.End.ByteOffset, currentScope.End.ByteOffset),
				scopeEndExclusive: currentScope.Start.ByteOffset != progScope.Start.ByteOffset || currentScope.End.ByteOffset != progScope.End.ByteOffset,
			})
			refs = append(refs, identRef{name: s.Name, span: declSpan})
		case *syntax.AssignStmt:
			targetSpan := findIdentSpanAfter(s.Span.Start.ByteOffset, s.Name)
			refs = append(refs, identRef{name: s.Name, span: targetSpan})
			walkExpr(s.Value)
		case *syntax.ExprStmt:
			walkExpr(s.Expr)
		case *syntax.ReturnStmt:
			walkExpr(s.Value)
		case *syntax.YieldStmt:
			walkExpr(s.Value)
		case *syntax.BlockStmt:
			for _, child := range s.Statements {
				walkStmt(child, s.Span)
			}
		case *syntax.IfStmt:
			walkExpr(s.Condition)
			if s.ThenBlock != nil && s.Inline != syntax.CoalesceIf { // The value of ?? is its condition, already walked.
				walkStmt(s.ThenBlock, s.ThenBlock.Span)
			}
			if s.ElseBlock != nil {
				walkStmt(s.ElseBlock, s.ElseBlock.NodeSpan())
			}
		case *syntax.ForStmt:
			walkExpr(s.Iterable)
			if s.BodyBlock != nil {
				if s.IndexVar != "" {
					idxSpan := findIdentSpanAfter(s.Span.Start.ByteOffset, s.IndexVar)
					decls = append(decls, scopedDeclaration{
						name:              s.IndexVar,
						ownerSpan:         s.BodyBlock.Span,
						declSpan:          idxSpan,
						scopeSpan:         s.BodyBlock.Span,
						scopeEndExclusive: true,
					})
					refs = append(refs, identRef{name: s.IndexVar, span: idxSpan})
				}
				if s.ItemVar != "" {
					itSpan := findIdentSpanAfter(s.Span.Start.ByteOffset, s.ItemVar)
					decls = append(decls, scopedDeclaration{
						name:              s.ItemVar,
						ownerSpan:         s.BodyBlock.Span,
						declSpan:          itSpan,
						scopeSpan:         s.BodyBlock.Span,
						scopeEndExclusive: true,
					})
					refs = append(refs, identRef{name: s.ItemVar, span: itSpan})
				}
				walkStmt(s.BodyBlock, s.BodyBlock.Span)
			}
		case *syntax.RepeatStmt:
			walkExpr(s.Count)
			if s.BodyBlock != nil {
				if s.IndexVar != "" {
					indexStart := s.Span.Start.ByteOffset
					// In repeat count as index, the declaration follows the count.
					// A same-spelled reference inside count belongs to its outer scope.
					if !s.LegacyIndex && s.Count != nil {
						indexStart = s.Count.NodeSpan().End.ByteOffset
					}
					idxSpan := findIdentSpanAfter(indexStart, s.IndexVar)
					decls = append(decls, scopedDeclaration{
						name:              s.IndexVar,
						ownerSpan:         s.BodyBlock.Span,
						declSpan:          idxSpan,
						scopeSpan:         s.BodyBlock.Span,
						scopeEndExclusive: true,
					})
					refs = append(refs, identRef{name: s.IndexVar, span: idxSpan})
				}
				walkStmt(s.BodyBlock, s.BodyBlock.Span)
			}
		case *syntax.MenuStmt:
			walkExpr(s.Prompt)
			for _, c := range s.Cases {
				if c.BodyBlock != nil {
					walkStmt(c.BodyBlock, c.BodyBlock.Span)
				}
			}
		}
	}

	for _, decl := range prog.Declarations {
		switch d := decl.(type) {
		case *syntax.FunctionDecl:
			fnSpan := findIdentSpanAfter(d.Span.Start.ByteOffset, d.Name)
			functions[fnSpan.Start.ByteOffset] = d
			decls = append(decls, scopedDeclaration{
				name:      d.Name,
				ownerSpan: progScope,
				declSpan:  fnSpan,
				scopeSpan: progScope,
				isFunc:    true,
			})
			refs = append(refs, identRef{name: d.Name, span: fnSpan})
			bodyScope := d.Span
			if d.Body != nil {
				bodyScope = d.Body.Span
			}
			for _, p := range d.Parameters {
				visibleAfter := p.Span.End.ByteOffset
				if p.TypeExpr != nil && p.TypeExpr.NodeSpan().End.ByteOffset > visibleAfter {
					visibleAfter = p.TypeExpr.NodeSpan().End.ByteOffset
				}
				if p.DefaultExpr != nil && p.DefaultExpr.NodeSpan().End.ByteOffset > visibleAfter {
					visibleAfter = p.DefaultExpr.NodeSpan().End.ByteOffset
				}
				decls = append(decls, scopedDeclaration{
					name:      p.Name,
					ownerSpan: bodyScope, parameter: true,
					declSpan:          p.Span,
					scopeSpan:         file.SpanForOffsets(visibleAfter, bodyScope.End.ByteOffset),
					scopeEndExclusive: d.Body != nil,
				})
				refs = append(refs, identRef{name: p.Name, span: p.Span})
				if p.DefaultExpr != nil {
					walkExpr(p.DefaultExpr)
				}
			}
			if d.Body != nil {
				walkStmt(d.Body, d.Body.Span)
			}
		case *syntax.SetupDecl:
			sdSpan := findIdentSpanAfter(d.Span.Start.ByteOffset, d.Name)
			decls = append(decls, scopedDeclaration{
				name:      d.Name,
				ownerSpan: progScope,
				declSpan:  sdSpan,
				scopeSpan: progScope,
			})
			refs = append(refs, identRef{name: d.Name, span: sdSpan})
		}
	}

	for _, stmt := range prog.Statements {
		walkStmt(stmt, progScope)
	}

	refs = appendParameterLabelReferences(file, decls, refs, functions, calls)
	return decls, refs
}

func resolveDeclForRef(decls []scopedDeclaration, name string, offset int) *scopedDeclaration {
	var best *scopedDeclaration
	bestScopeLen := int(^uint(0) >> 1)
	for i := range decls {
		d := &decls[i]
		if d.name != name {
			continue
		}
		// A declaration resolves to itself, but its initializer still belongs
		// to the enclosing environment until the binding is complete.
		if offset >= d.declSpan.Start.ByteOffset && offset < d.declSpan.End.ByteOffset {
			return d
		}
		beforeEnd := offset < d.scopeSpan.End.ByteOffset || !d.scopeEndExclusive && offset == d.scopeSpan.End.ByteOffset
		if offset >= d.scopeSpan.Start.ByteOffset && beforeEnd {
			scopeLen := d.scopeSpan.End.ByteOffset - d.scopeSpan.Start.ByteOffset
			if scopeLen <= bestScopeLen {
				best = d
				bestScopeLen = scopeLen
			}
		}
	}
	return best
}

func byteOffsetAtLineCol(file *source.File, line, col int) int {
	if file == nil {
		return 0
	}
	lines := strings.Split(file.Content, "\n")
	if line-1 < 0 || line-1 >= len(lines) {
		return 0
	}
	byteOff := 0
	for i := 0; i < line-1; i++ {
		byteOff += len(lines[i]) + 1
	}
	runes := []rune(lines[line-1])
	runeIdx := col - 1
	if runeIdx < 0 {
		runeIdx = 0
	}
	if runeIdx > len(runes) {
		runeIdx = len(runes)
	}
	byteOff += len(string(runes[:runeIdx]))
	return byteOff
}

// Definition returns the declaration span of the symbol at 1-based (line, col).
func (s *Service) Definition(uri string, line, col int) *source.Span {
	s.mu.RLock()
	doc, ok := s.documents[uri]
	s.mu.RUnlock()
	if !ok {
		return nil
	}
	if doc.one != nil {
		if target := s.DefinitionLocation(uri, line, col); target != nil && target.URI == uri {
			return &target.Span
		}
		return nil
	}
	ref, declarations, _, found := semanticIdentifierAt(doc, line, col)
	if !found {
		return nil
	}
	resolved := resolveIdentifierReference(declarations, ref)
	if resolved == nil {
		return nil
	}
	span := resolved.declSpan
	return &span
}

func isValidNewIdent(name string) bool {
	if name == "" {
		return false
	}
	reserved := map[string]bool{
		"let": true, "var": true, "function": true, "return": true, "yield": true,
		"if": true, "else": true, "for": true, "in": true, "repeat": true, "as": true,
		"menu": true, "case": true, "import": true, "shortcut": true, "trigger": true,
		"setup": true, "type": true, "enum": true, "action": true, "true": true,
		"false": true, "none": true, "null": true, "while": true, "break": true, "continue": true,
	}
	if reserved[name] {
		return false
	}
	for i, r := range name {
		if i == 0 {
			if !syntax.IsIdentifierStart(r) {
				return false
			}
		} else if !isIdentChar(r) {
			return false
		}
	}
	return true
}

// Rename performs a token- and scope-aware rename of the symbol at 1-based (line, col).
// It ignores string literals, comments, and shadowed inner bindings.
func (s *Service) Rename(uri string, line, col int, newName string) (string, []TextEdit, error) {
	doc := s.editorDocument(uri)
	return renameDocument(doc, uri, line, col, newName)
}

func renameDocument(doc *DocumentState, uri string, line, col int, newName string) (string, []TextEdit, error) {
	if doc != nil && doc.one != nil {
		return doc.one.rename(byteOffsetAtLineCol(doc.File, line, col), newName)
	}
	if !isValidNewIdent(newName) {
		return "", nil, fmt.Errorf("invalid identifier %q for rename", newName)
	}
	if doc == nil || doc.File == nil || doc.Program == nil {
		return "", nil, fmt.Errorf("document not found: %s", uri)
	}

	ref, decls, refs, found := semanticIdentifierAt(doc, line, col)
	if !found {
		return "", nil, fmt.Errorf("no semantic identifier at %d:%d", line, col)
	}
	word := ref.name
	targetDecl := resolveIdentifierReference(decls, ref)
	if targetDecl == nil {
		return "", nil, fmt.Errorf("symbol %q is not a renameable local or function declaration", word)
	}
	if err := validateRenameIdentity(decls, refs, targetDecl, newName); err != nil {
		return "", nil, err
	}

	seenOffsets := make(map[int]bool)
	var edits []TextEdit
	for _, ref := range refs {
		if seenOffsets[ref.span.Start.ByteOffset] {
			continue
		}
		resolved := resolveIdentifierReference(decls, ref)
		if sameDeclaration(resolved, targetDecl) {
			seenOffsets[ref.span.Start.ByteOffset] = true
			replacement := newName
			if ref.label {
				replacement = strings.TrimPrefix(newName, "_")
			}
			edits = append(edits, TextEdit{
				Span:    ref.span,
				NewText: replacement,
			})
		}
	}

	if len(edits) == 0 {
		return "", nil, fmt.Errorf("no occurrences found for symbol %q", word)
	}

	// Sort edits in ascending order of offset for deterministic reporting, then apply in reverse order
	sort.Slice(edits, func(i, j int) bool {
		return edits[i].Span.Start.ByteOffset < edits[j].Span.Start.ByteOffset
	})

	updated := doc.File.Content
	for i := len(edits) - 1; i >= 0; i-- {
		ed := edits[i]
		if ed.Span.Start.ByteOffset >= 0 && ed.Span.End.ByteOffset <= len(updated) && ed.Span.Start.ByteOffset <= ed.Span.End.ByteOffset {
			updated = updated[:ed.Span.Start.ByteOffset] + ed.NewText + updated[ed.Span.End.ByteOffset:]
		}
	}

	return updated, edits, nil
}

// ApplyVisualSourceEdit applies a bounded AST source splice for a user-written action call at actionIndex.
// It preserves surrounding comments and formatting, and rejects out-of-range or generated/unmappable actions.
func (s *Service) ApplyVisualSourceEdit(src string, actionIndex int, paramLabel string, newExpr string) (string, error) {
	if actionIndex < 0 {
		return src, fmt.Errorf("action index %d cannot be negative", actionIndex)
	}
	trimmedExpr := strings.TrimSpace(newExpr)
	if trimmedExpr == "" {
		return src, fmt.Errorf("replacement expression cannot be empty")
	}

	// Validate replacement expression syntax
	exprFile := source.NewFile("edit-expr", "edit-expr", 1, trimmedExpr)
	exprParser := syntax.NewParser(exprFile)
	exprProg := exprParser.ParseProgram()
	if len(exprParser.Errors()) > 0 || len(exprProg.Statements) != 1 {
		return src, fmt.Errorf("invalid replacement expression %q", newExpr)
	}
	if _, ok := exprProg.Statements[0].(*syntax.ExprStmt); !ok {
		return src, fmt.Errorf("replacement %q is not a valid expression", newExpr)
	}

	file := source.NewFile("visual-edit", "visual-edit", 1, src)
	parser := syntax.NewParser(file)
	prog := parser.ParseProgram()
	if len(parser.Errors()) > 0 {
		return src, fmt.Errorf("cannot apply visual edit to source with syntax errors")
	}

	// The exact import header is metadata and has no native action index.
	statements := prog.Statements
	if len(statements) > 0 {
		if first, ok := statements[0].(*syntax.ExprStmt); ok && importNativeCall(first.Expr, "workflow") != nil {
			statements = statements[1:]
		}
	}
	if actionIndex >= len(statements) {
		return src, fmt.Errorf("action index %d is out of range or refers to a generated action (top-level statements: %d)", actionIndex, len(statements))
	}

	var call *syntax.CallExpr
	switch stmt := statements[actionIndex].(type) {
	case *syntax.ExprStmt:
		if c, ok := stmt.Expr.(*syntax.CallExpr); ok {
			call = c
		}
	case *syntax.BindingStmt:
		if c, ok := stmt.Value.(*syntax.CallExpr); ok {
			call = c
		}
	}
	if call == nil {
		return src, fmt.Errorf("statement at index %d is not a direct action call", actionIndex)
	}

	var calleeName string
	if ident, ok := call.Callee.(*syntax.IdentExpr); ok {
		calleeName = ident.Name
	} else if mem, ok := call.Callee.(*syntax.MemberExpr); ok {
		calleeName = mem.Property
	}
	if importNativeCall(call, "action") != nil {
		if literal, ok := exprProg.Statements[0].(*syntax.ExprStmt).Expr.(*syntax.LiteralExpr); ok && literal.Type == syntax.TokenString {
			if field := s.importedTextField(call, paramLabel); field != nil {
				return src[:field.Span.Start.ByteOffset] + trimmedExpr + src[field.Span.End.ByteOffset:], nil
			}
		}
	}
	if calleeName == "" || calleeName == "action" || calleeName == "rawAction" {
		return src, fmt.Errorf("action call at index %d is a raw/unmappable call", actionIndex)
	}

	// Visual edits receive their own source, which need not be an open
	// document. Resolve its local declarations without consulting another file.
	analyzer := analysis.NewAnalyzer(s.registry)
	analyzer.Analyze(prog)
	actSchema, hasSchema := analyzer.Registry().LookupAction(calleeName)
	canonicalLabel := paramLabel
	isPrimaryTarget := paramLabel == "" || paramLabel == "primary"

	if hasSchema {
		if prim, hasPrim := actSchema.PrimaryParameter(); hasPrim {
			if strings.EqualFold(paramLabel, prim.Label) || strings.EqualFold(paramLabel, prim.WireKey) {
				isPrimaryTarget = true
				canonicalLabel = prim.Label
			}
		}
		if !isPrimaryTarget {
			matched := false
			for i, p := range actSchema.Parameters {
				if strings.EqualFold(p.Label, paramLabel) || strings.EqualFold(p.WireKey, paramLabel) {
					canonicalLabel = p.Label
					if i == 0 && call.PrimaryArg != nil {
						isPrimaryTarget = true
					}
					matched = true
					break
				}
			}
			if !matched {
				return src, fmt.Errorf("parameter %q does not belong to action %s", paramLabel, calleeName)
			}
		}
	}

	// 1. Check if editing existing PrimaryArg
	if isPrimaryTarget && call.PrimaryArg != nil {
		sp := call.PrimaryArg.NodeSpan()
		return src[:sp.Start.ByteOffset] + trimmedExpr + src[sp.End.ByteOffset:], nil
	}

	// 2. Check if editing an existing NamedArg (either explicitly labeled or matching positional parameter index)
	for argIdx, arg := range call.NamedArgs {
		paramIdx := argIdx + 1
		if call.PrimaryArg == nil {
			paramIdx = argIdx
		}
		matchesPositional := false
		if arg.Label == "" && hasSchema && paramIdx < len(actSchema.Parameters) {
			if strings.EqualFold(actSchema.Parameters[paramIdx].Label, canonicalLabel) ||
				strings.EqualFold(actSchema.Parameters[paramIdx].WireKey, canonicalLabel) {
				matchesPositional = true
			}
		}

		if arg.Label == canonicalLabel || (paramLabel != "" && arg.Label == paramLabel) || matchesPositional {
			sp := arg.Value.NodeSpan()
			return src[:sp.Start.ByteOffset] + trimmedExpr + src[sp.End.ByteOffset:], nil
		}
	}

	// 3. Insert new argument before closing ')' of CallExpr
	closeParenOffset := call.Span.End.ByteOffset - 1
	if closeParenOffset < 0 || closeParenOffset >= len(src) || src[closeParenOffset] != ')' {
		return src, fmt.Errorf("unable to locate closing parenthesis for call %s", calleeName)
	}

	hasExistingArgs := call.PrimaryArg != nil || len(call.NamedArgs) > 0
	var insertion string
	if isPrimaryTarget && !hasExistingArgs {
		insertion = trimmedExpr
	} else if hasExistingArgs {
		insertion = fmt.Sprintf(", %s: %s", canonicalLabel, trimmedExpr)
	} else {
		insertion = fmt.Sprintf("%s: %s", canonicalLabel, trimmedExpr)
	}

	return src[:closeParenOffset] + insertion + src[closeParenOffset:], nil
}

func isIdentChar(r rune) bool {
	return syntax.IsIdentifierContinue(r)
}

func importNativeCall(expr syntax.Expression, name string) *syntax.CallExpr {
	call, ok := expr.(*syntax.CallExpr)
	if !ok {
		return nil
	}
	member, ok := call.Callee.(*syntax.MemberExpr)
	if !ok || member.Property != name {
		return nil
	}
	receiver, ok := member.Target.(*syntax.IdentExpr)
	if !ok || receiver.Name != "native" {
		return nil
	}
	return call
}

// Only replace an existing text literal whose label has one unambiguous
// catalog wire key. Never insert an option or rewrite an opaque plist.
func (s *Service) importedTextField(call *syntax.CallExpr, label string) *syntax.LiteralExpr {
	if len(call.NamedArgs) != 1 || call.NamedArgs[0].Label != "parameters" {
		return nil
	}
	wrapper := importNativeCall(call.NamedArgs[0].Value, "plist")
	if wrapper == nil {
		return nil
	}
	m, ok := wrapper.PrimaryArg.(*syntax.MapExpr)
	if !ok {
		return nil
	}
	id, _ := syntax.NativeCallField(call, "")
	var key string
	for _, variant := range s.registry.LookupByIdentifier(id) {
		for _, p := range variant.Parameters {
			if label == "" || p.Label != label {
				continue
			}
			if p.TypeName != "Text" || p.WireKey == "" || key != "" && key != p.WireKey {
				return nil
			}
			key = p.WireKey
		}
	}
	if key == "" {
		return nil
	}
	var result *syntax.LiteralExpr
	for _, entry := range m.Entries {
		k, ok := entry.Key.(*syntax.LiteralExpr)
		if !ok || k.Type != syntax.TokenString {
			return nil
		}
		if k.Value == key {
			v, ok := entry.Value.(*syntax.LiteralExpr)
			if result != nil || !ok || v.Type != syntax.TokenString {
				return nil
			}
			result = v
		}
	}
	return result
}
