package lower

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// FunctionNavigationOrigins freezes a deliberately small supported boundary:
// the first direct ordinary call statement of the first local function. The
// existing v3 membership capture supplies unique original call ownership.
type FunctionNavigationOrigins struct {
	program       *syntax.Program
	function      *syntax.FunctionDecl
	declaration   functionVisualDeclaration
	statement     *syntax.ExprStmt
	statementSpan source.Span
	call          *syntax.CallExpr
	callSpan      source.Span
}

func navigationDirectCall(function *syntax.FunctionDecl) (*syntax.ExprStmt, *syntax.CallExpr) {
	if function == nil || function.Body == nil || len(function.Body.Statements) == 0 {
		return nil, nil
	}
	// Defaults can evaluate authored effects before the body. Do not call that
	// earlier output generated dispatcher scaffolding, even for a literal.
	for _, parameter := range function.Parameters {
		if parameter.DefaultExpr != nil {
			return nil, nil
		}
	}
	statement, okay := function.Body.Statements[0].(*syntax.ExprStmt)
	if !okay {
		return nil, nil
	}
	call, okay := statement.Expr.(*syntax.CallExpr)
	if !okay || call.Block != nil {
		return nil, nil
	}
	if _, okay := call.Callee.(*syntax.IdentExpr); !okay {
		return nil, nil
	}
	if call.PrimaryArg != nil {
		if _, okay := call.PrimaryArg.(*syntax.LiteralExpr); !okay {
			return nil, nil
		}
	}
	for _, argument := range call.NamedArgs {
		if _, okay := argument.Value.(*syntax.LiteralExpr); !okay {
			return nil, nil
		}
	}
	return statement, call
}

func firstNavigationFunction(program *syntax.Program) *syntax.FunctionDecl {
	if program == nil {
		return nil
	}
	var first *syntax.FunctionDecl
	for _, declaration := range program.Declarations {
		// Imported execution order/ownership is outside this capability.
		if _, imported := declaration.(*syntax.ImportDecl); imported {
			return nil
		}
		if function, okay := declaration.(*syntax.FunctionDecl); okay && first == nil {
			first = function
		}
	}
	return first
}

func CaptureFunctionNavigationOrigins(program *syntax.Program, original *FunctionVisualSourceOrigins) *FunctionNavigationOrigins {
	if original == nil || program == nil || original.program != program {
		return nil
	}
	function := firstNavigationFunction(program)
	statement, call := navigationDirectCall(function)
	if call == nil {
		return nil
	}
	declaration, ownsDeclaration := original.declarations[function]
	owner, ownsCall := original.calls[call]
	if !ownsDeclaration || !ownsCall || owner.function != function ||
		!functionVisualSpanContains(statement.Span, call.Span) {
		return nil
	}
	return &FunctionNavigationOrigins{program: program, function: function,
		declaration: declaration, statement: statement, statementSpan: statement.Span,
		call: call, callSpan: call.Span}
}

func (l *Lowerer) EnableFunctionNavigationOrigins(program *syntax.Program, captured *FunctionNavigationOrigins) {
	l.functionNavigation = nil
	if captured == nil || program != captured.program ||
		firstNavigationFunction(program) != captured.function {
		return
	}
	function := captured.function
	statement, call := navigationDirectCall(function)
	if statement != captured.statement || call != captured.call ||
		statement.Span != captured.statementSpan || call.Span != captured.callSpan ||
		function.Name != captured.declaration.name || function.Span != captured.declaration.span ||
		function.Body != captured.declaration.body || function.Body.Span != captured.declaration.bodySpan {
		return
	}
	// EnableFunctionVisualSourceOrigins has already revalidated the original
	// AST identity, unique call/span ownership and current document after analysis.
	if origin := l.visualSourceOrigin(call); origin == nil || origin.CallSpan != captured.callSpan {
		return
	}
	l.functionNavigation = captured
}

func (l *Lowerer) beginFunctionNavigationBody(function *syntax.FunctionDecl, statement syntax.Statement) backend.FunctionNavigationSession {
	origin := l.functionNavigation
	if origin == nil || function != origin.function || statement != origin.statement {
		return nil
	}
	session, okay := l.session.(backend.FunctionNavigationSession)
	if !okay {
		return nil
	}
	session.BeginFunctionNavigationBody(backend.FunctionNavigationOrigin{
		CallSpan: origin.callSpan, FunctionName: origin.declaration.name,
		DeclarationSpan: origin.declaration.span,
	})
	return session
}
