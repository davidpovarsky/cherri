package lower

import (
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// NestedVisualSourceOrigins freezes original authored pointer/span membership
// before analysis expands copy/paste or imports. Its fields are compiler-private.
type NestedVisualSourceOrigins struct {
	calls      map[*syntax.CallExpr]source.Span
	statements map[*syntax.CallExpr]source.Span
	controls   map[syntax.Expression]capturedVisualControl
}

func CaptureNestedVisualSourceOrigins(program *syntax.Program) *NestedVisualSourceOrigins {
	var origins = &NestedVisualSourceOrigins{calls: make(map[*syntax.CallExpr]source.Span), statements: make(map[*syntax.CallExpr]source.Span)}
	origins.controls = captureVisualControlOrigins(program)
	if program == nil {
		return origins
	}
	calls := make(map[*syntax.CallExpr]int)
	spans := make(map[source.Span]int)
	syntax.VisitNestedVisualSourceStatements(program, func(call *syntax.CallExpr, statement source.Span) {
		calls[call]++
		spans[call.Span]++
		if call.Span.Document == program.Span.Document {
			origins.calls[call] = call.Span
			if functionVisualSpanContains(statement, call.Span) {
				origins.statements[call] = statement
			}
		}
	})
	for call := range origins.statements {
		if calls[call] != 1 || spans[call.Span] != 1 {
			delete(origins.statements, call)
		}
	}
	return origins
}

// EnableNestedVisualSourceOrigins is the explicit version-two preview opt-in.
// Lowering copies cannot acquire an origin by sharing offsets. Neither later
// analysis mutations nor a second consumer can add calls to the frozen capture.
func (l *Lowerer) EnableNestedVisualSourceOrigins(origins *NestedVisualSourceOrigins) {
	l.visualSourceCalls = make(map[*syntax.CallExpr]source.Span)
	l.visualSourceStatements = nil
	l.visualSourceControls = nil
	l.visualSourceControlGroups = nil
	if origins != nil {
		for call, span := range origins.calls {
			l.visualSourceCalls[call] = span
		}
	}
}

// enableVisualStatementOrigins is version-three only. It revalidates the exact
// containing statement after analysis, while copied/generated/function calls
// never gain structural ownership from equal offsets or scalar provenance.
func (l *Lowerer) enableVisualStatementOrigins(program *syntax.Program, captured *NestedVisualSourceOrigins) {
	l.visualSourceStatements = make(map[*syntax.CallExpr]source.Span)
	if program == nil || captured == nil {
		return
	}
	current := make(map[*syntax.CallExpr]source.Span)
	calls := make(map[*syntax.CallExpr]int)
	spans := make(map[source.Span]int)
	syntax.VisitNestedVisualSourceStatements(program, func(call *syntax.CallExpr, statement source.Span) {
		current[call] = statement
		calls[call]++
		spans[call.Span]++
	})
	for call, statement := range captured.statements {
		callSpan, exists := captured.calls[call]
		if exists && calls[call] == 1 && spans[callSpan] == 1 && call.Span == callSpan &&
			current[call] == statement && callSpan.Document == program.Span.Document &&
			functionVisualSpanContains(statement, callSpan) {
			l.visualSourceStatements[call] = statement
		}
	}
}
