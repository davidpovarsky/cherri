package lower

import (
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

type functionVisualDeclaration struct {
	name     string
	span     source.Span
	body     *syntax.BlockStmt
	bodySpan source.Span
}

type functionVisualCall struct {
	function *syntax.FunctionDecl
	span     source.Span
}

// FunctionVisualSourceOrigins is a private pre-analysis identity snapshot.
// It does not hold reconstructed source or grant ownership to equal-offset copies.
type FunctionVisualSourceOrigins struct {
	program      *syntax.Program
	document     source.DocumentID
	nested       *NestedVisualSourceOrigins
	declarations map[*syntax.FunctionDecl]functionVisualDeclaration
	calls        map[*syntax.CallExpr]functionVisualCall
}

// FunctionVisualSourceOwner is a copied value for a compiler-emitted source entry.
// Consumers must not infer structural-edit authority from parameter provenance.
type FunctionVisualSourceOwner struct {
	Name            string
	DeclarationSpan source.Span
}

type FunctionVisualSourceOwners struct {
	calls map[source.Span]FunctionVisualSourceOwner
}

func (o *FunctionVisualSourceOwners) Owner(span source.Span) (FunctionVisualSourceOwner, bool) {
	if o == nil {
		return FunctionVisualSourceOwner{}, false
	}
	var owner, ok = o.calls[span]
	return owner, ok
}

func functionVisualMembership(program *syntax.Program) (map[*syntax.FunctionDecl]int, map[string]int, map[*syntax.CallExpr]int, map[source.Span]int) {
	var declarations = make(map[*syntax.FunctionDecl]int)
	var names = make(map[string]int)
	var calls = make(map[*syntax.CallExpr]int)
	var spans = make(map[source.Span]int)
	if program == nil {
		return declarations, names, calls, spans
	}
	for _, declaration := range program.Declarations {
		if function, ok := declaration.(*syntax.FunctionDecl); ok && function != nil {
			declarations[function]++
			names[function.Name]++
		}
	}
	var count = func(call *syntax.CallExpr) {
		calls[call]++
		spans[call.Span]++
	}
	syntax.VisitNestedVisualSourceCalls(program, count)
	syntax.VisitFunctionVisualSourceCalls(program, func(_ *syntax.FunctionDecl, call *syntax.CallExpr) { count(call) })
	return declarations, names, calls, spans
}

func functionVisualSpanContains(outer, inner source.Span) bool {
	return outer.Document == inner.Document && outer.Start.ByteOffset <= inner.Start.ByteOffset &&
		outer.Start.ByteOffset < outer.End.ByteOffset && inner.Start.ByteOffset < inner.End.ByteOffset &&
		inner.End.ByteOffset <= outer.End.ByteOffset
}

func CaptureFunctionVisualSourceOrigins(program *syntax.Program) *FunctionVisualSourceOrigins {
	var result = &FunctionVisualSourceOrigins{
		program: program, nested: CaptureNestedVisualSourceOrigins(program),
		declarations: make(map[*syntax.FunctionDecl]functionVisualDeclaration),
		calls:        make(map[*syntax.CallExpr]functionVisualCall),
	}
	if program == nil {
		return result
	}
	result.document = program.Span.Document
	var declarationCounts, names, callCounts, spanCounts = functionVisualMembership(program)
	for function, count := range declarationCounts {
		if count != 1 || names[function.Name] != 1 || function.Name == "" ||
			function.Span.Document != result.document || function.Body == nil ||
			!functionVisualSpanContains(function.Span, function.Body.Span) {
			continue
		}
		result.declarations[function] = functionVisualDeclaration{
			name: function.Name, span: function.Span, body: function.Body, bodySpan: function.Body.Span,
		}
	}
	syntax.VisitFunctionVisualSourceCalls(program, func(function *syntax.FunctionDecl, call *syntax.CallExpr) {
		var declaration, ok = result.declarations[function]
		if !ok || callCounts[call] != 1 || spanCounts[call.Span] != 1 ||
			!functionVisualSpanContains(declaration.bodySpan, call.Span) {
			return
		}
		result.calls[call] = functionVisualCall{function: function, span: call.Span}
	})
	return result
}

// EnableFunctionVisualSourceOrigins revalidates the original ownership after
// analysis, before the unchanged function dispatcher lowers those exact nodes.
// Every consumer receives new maps, so it cannot mutate the frozen capture.
func (l *Lowerer) EnableFunctionVisualSourceOrigins(program *syntax.Program, captured *FunctionVisualSourceOrigins) *FunctionVisualSourceOwners {
	var owners = &FunctionVisualSourceOwners{calls: make(map[source.Span]FunctionVisualSourceOwner)}
	l.visualSourceCalls = make(map[*syntax.CallExpr]source.Span)
	l.visualSourceStatements = nil
	l.visualSourceControls = nil
	l.visualSourceControlGroups = nil
	if captured == nil || program == nil || program != captured.program || program.Span.Document != captured.document {
		return owners
	}
	l.EnableNestedVisualSourceOrigins(captured.nested)
	l.enableVisualStatementOrigins(program, captured.nested)
	l.enableVisualControlOrigins(program, captured.nested)
	var declarations, names, calls, spans = functionVisualMembership(program)
	var currentOwners = make(map[*syntax.CallExpr]*syntax.FunctionDecl)
	syntax.VisitFunctionVisualSourceCalls(program, func(function *syntax.FunctionDecl, call *syntax.CallExpr) {
		currentOwners[call] = function
	})
	for call, origin := range captured.calls {
		var function = origin.function
		var declaration, ok = captured.declarations[function]
		if !ok || declarations[function] != 1 || names[declaration.name] != 1 ||
			function.Name != declaration.name || function.Span != declaration.span ||
			function.Body != declaration.body || function.Body == nil || function.Body.Span != declaration.bodySpan ||
			currentOwners[call] != function || calls[call] != 1 || spans[origin.span] != 1 || call.Span != origin.span {
			continue
		}
		l.visualSourceCalls[call] = origin.span
		owners.calls[origin.span] = FunctionVisualSourceOwner{Name: declaration.name, DeclarationSpan: declaration.span}
	}
	return owners
}
