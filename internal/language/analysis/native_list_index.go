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
	case *syntax.ListExpr, *syntax.LiteralExpr, *syntax.UnaryExpr:
		return e
	}
	return nil
}

func (a *Analyzer) checkNativeListIndex(inputs map[string]syntax.Expression, scope *Scope) {
	index := inputs["WFItemIndex"]
	value := immutableLiteral(index, scope)
	sign := 1.0
	if unary, ok := value.(*syntax.UnaryExpr); ok && (unary.Op == syntax.TokenMinus || unary.Op == syntax.TokenPlus) {
		value = unary.Operand
		if unary.Op == syntax.TokenMinus {
			sign = -1
		}
	}
	literal, ok := value.(*syntax.LiteralExpr)
	if !ok || literal.Type != syntax.TokenNumber {
		return
	}
	n, err := strconv.ParseFloat(literal.Value, 64)
	if err != nil {
		return
	}
	n *= sign
	if n < 1 || n != math.Trunc(n) {
		a.error(CodeArgumentType, index.NodeSpan(), "getListItem uses whole positions starting at 1; use list[0] for the first item by subscript")
		return
	}
	if list, ok := immutableLiteral(inputs["WFInput"], scope).(*syntax.ListExpr); ok && n > float64(len(list.Elements)) {
		a.error(CodeArgumentType, index.NodeSpan(), fmt.Sprintf("getListItem starts at 1 and this list has %d items; use a subscript with ?? for a missing item", len(list.Elements)))
	}
}
