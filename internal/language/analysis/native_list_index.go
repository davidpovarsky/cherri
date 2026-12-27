package analysis

import (
	"fmt"
	"math"
	"strconv"

	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func immutableLiteral(expr syntax.Expression, scope *Scope) syntax.Expression {
	switch e := expr.(type) {
	case *syntax.IdentExpr:
		if sym, ok := scope.Lookup(e.Name); ok && !sym.Mutable {
			return sym.literalOrigin
		}
	case *syntax.ListExpr, *syntax.LiteralExpr:
		return e
	case *syntax.UnaryExpr, *syntax.BinaryExpr:
		if v, ok := knownBool(expr, scope); ok {
			kind := syntax.TokenFalse
			if v {
				kind = syntax.TokenTrue
			}
			return &syntax.LiteralExpr{Type: kind, Value: strconv.FormatBool(v), Span: expr.NodeSpan()}
		}
		// Fold at the declaration, while aliases still refer to their original scope.
		if n, known := constantPosition(expr, scope); known {
			return &syntax.LiteralExpr{Type: syntax.TokenNumber, Value: strconv.FormatFloat(n, 'g', -1, 64), Span: expr.NodeSpan()}
		}
	}
	return nil
}

// Only evaluate pure arithmetic within the exact integer range. A dynamic
// operand, unsupported operator or unsafe conversion leaves validation to runtime.
func constantPosition(expr syntax.Expression, scope *Scope) (float64, bool) {
	var n float64
	switch e := expr.(type) {
	case *syntax.IdentExpr:
		return constantPosition(immutableLiteral(e, scope), scope)
	case *syntax.LiteralExpr:
		if e.Type != syntax.TokenNumber {
			return 0, false
		}
		value, err := strconv.ParseFloat(e.Value, 64)
		if err != nil {
			return 0, false
		}
		n = value
	case *syntax.UnaryExpr:
		value, ok := constantPosition(e.Operand, scope)
		if !ok {
			return 0, false
		}
		switch e.Op {
		case syntax.TokenMinus:
			n = -value
		case syntax.TokenPlus:
			n = value
		default:
			return 0, false
		}
	case *syntax.BinaryExpr:
		left, ok := constantPosition(e.Left, scope)
		if !ok {
			return 0, false
		}
		right, ok := constantPosition(e.Right, scope)
		if !ok {
			return 0, false
		}
		switch e.Op {
		case syntax.TokenPlus:
			n = left + right
		case syntax.TokenMinus:
			n = left - right
		case syntax.TokenStar:
			n = left * right
		case syntax.TokenSlash:
			n = left / right
		case syntax.TokenPercent:
			if math.Trunc(left) != left || math.Trunc(right) != right {
				return 0, false
			}
			n = math.Mod(left, right)
		default:
			return 0, false
		}
	default:
		return 0, false
	}
	return n, math.Abs(n) < 1<<53
}

func (a *Analyzer) checkNativeListIndex(inputs map[string]syntax.Expression, scope *Scope) {
	index := inputs["WFItemIndex"]
	operand := index
	if unary, ok := operand.(*syntax.UnaryExpr); ok {
		operand = unary.Operand
	}
	_, direct := operand.(*syntax.LiteralExpr)
	n, known := constantPosition(index, scope)
	if !known {
		return
	}
	if n < 1 || n != math.Trunc(n) {
		a.flowDiagnostic(direct, CodeArgumentType, index.NodeSpan(), "getListItem uses whole positions starting at 1; use list[0] for the first item by subscript")
		return
	}
	if list, ok := immutableLiteral(inputs["WFInput"], scope).(*syntax.ListExpr); ok && n > float64(len(list.Elements)) {
		a.flowDiagnostic(direct && inputs["WFInput"] == list, CodeArgumentType, index.NodeSpan(), fmt.Sprintf("getListItem starts at 1 and this list has %d items; use a subscript with ?? for a missing item", len(list.Elements)))
	}
}
