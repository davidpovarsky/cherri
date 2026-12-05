package lower

import (
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// NestedVisualSourceOrigins freezes original authored pointer/span membership
// before analysis expands copy/paste or imports. Its fields are compiler-private.
type NestedVisualSourceOrigins struct {
	calls map[*syntax.CallExpr]source.Span
}

func CaptureNestedVisualSourceOrigins(program *syntax.Program) *NestedVisualSourceOrigins {
	var origins = &NestedVisualSourceOrigins{calls: make(map[*syntax.CallExpr]source.Span)}
	if program == nil {
		return origins
	}
	syntax.VisitNestedVisualSourceCalls(program, func(call *syntax.CallExpr) {
		if call.Span.Document == program.Span.Document {
			origins.calls[call] = call.Span
		}
	})
	return origins
}

// EnableNestedVisualSourceOrigins is the explicit version-two preview opt-in.
// Lowering copies cannot acquire an origin by sharing offsets. Neither later
// analysis mutations nor a second consumer can add calls to the frozen capture.
func (l *Lowerer) EnableNestedVisualSourceOrigins(origins *NestedVisualSourceOrigins) {
	l.visualSourceCalls = make(map[*syntax.CallExpr]source.Span)
	if origins != nil {
		for call, span := range origins.calls {
			l.visualSourceCalls[call] = span
		}
	}
}
