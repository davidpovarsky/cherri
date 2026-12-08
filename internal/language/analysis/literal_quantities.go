package analysis

import (
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// A literal quantity is the existing intrinsic constructor with pure scalar
// components. A same-named user function, block, binding, alias or runtime leaf
// does not gain literal eligibility. RawType is the canonical declaration;
// the enum codec alone also describes ordinary string pickers.
func acceptsLiteralQuantity(param *schema.ParameterSchema, expr syntax.Expression, scope *Scope) bool {
	if param == nil || !param.Literal || param.RawType != "qty" {
		return false
	}
	_, ok := literalQuantityArguments(expr, scope)
	return ok
}

func literalQuantityArguments(expr syntax.Expression, scope *Scope) ([2]syntax.Expression, bool) {
	var values [2]syntax.Expression
	call, ok := expr.(*syntax.CallExpr)
	if !ok || call.Block != nil || scope == nil {
		return values, false
	}
	name, ok := call.Callee.(*syntax.IdentExpr)
	if !ok || name.Name != "qty" {
		return values, false
	}
	if _, shadowed := scope.Lookup(name.Name); shadowed {
		return values, false
	}
	bound, diagnostics := BindValueConstructorArguments(call, "qty")
	if len(diagnostics) != 0 {
		return values, false
	}
	for _, argument := range bound {
		values[argument.Parameter] = argument.Expression
	}
	if !quantityScalarLiteral(values[0]) {
		return values, false
	}
	unit, ok := values[1].(*syntax.LiteralExpr)
	if !ok || (unit.Type != syntax.TokenString && unit.Type != syntax.TokenRawString) {
		return values, false
	}
	return values, true
}
