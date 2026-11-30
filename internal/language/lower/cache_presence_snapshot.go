package lower

import (
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// The persistent cell freezes the body value and its independent presence at
// the same boundary. Reuse the ordinary immutable-alias snapshot so later
// native validation and storage cannot observe a mutable presence variable.
func (l *Lowerer) lowerCacheValueCell(expr syntax.Expression, expected types.Type) (any, error) {
	if name, okay := expr.(*syntax.IdentExpr); okay {
		if original, found := l.bindings[name.Name]; found {
			var captured = original
			captured.OptionalPresence = l.snapshotOptionalPresence(original.OptionalPresence)
			l.bindings[name.Name] = captured
			defer func() { l.bindings[name.Name] = original }()
		}
	}
	return l.lowerTypedValueCell(expr, expected)
}
