package analysis

import (
	"strconv"

	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// These exact slots are backed by the original Books registrations. No entity
// lookup, settings default or wrapper value is synthesized by the frontend.
func (a *Analyzer) checkAppleBooksWorkflowArgument(identifier, key string, expr syntax.Expression, scope *Scope) {
	entity := (identifier == "com.apple.iBooksX.ChangeFontSizeIntent" && (key == "target" || key == "book")) ||
		(identifier == "com.apple.iBooksX.OpenTableOfContentsIntent" && key == "target")
	duration := identifier == "com.apple.iBooksX.AudiobookSleepTimerIntent" && key == "duration"
	if !entity && !duration {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	if entity {
		if !isReferenceLikeExpr(expr) {
			a.error(CodeArgumentType, expr.NodeSpan(), "Books books and settings require supplied native references")
		}
		return
	}
	values, ok := literalQuantityArguments(expr, scope)
	if !ok {
		a.error(CodeLiteralRequired, expr.NodeSpan(), "Books duration requires a direct literal qty(value, \"min\"); runtime quantities and components are unsupported")
		return
	}
	unit := values[1].(*syntax.LiteralExpr)
	if unit.Value != "min" {
		a.error(CodeArgumentType, unit.NodeSpan(), "Books duration currently supports the independently observed literal minute unit \"min\"")
	}
	magnitude, sign := values[0], 1.0
	for {
		unary, ok := magnitude.(*syntax.UnaryExpr)
		if !ok {
			break
		}
		if unary.Op == syntax.TokenMinus {
			sign = -sign
		}
		magnitude = unary.Operand
	}
	number, _ := strconv.ParseFloat(magnitude.(*syntax.LiteralExpr).Value, 64)
	if sign*number < 0 {
		a.error(CodeArgumentType, values[0].NodeSpan(), "Books declares that duration does not support negative inputs")
	}
}
