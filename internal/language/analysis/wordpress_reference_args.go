package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// Only the native WordPress content and featured-image pickers require references
// before general content literals are promoted into producer actions.
func (a *Analyzer) checkWordPressReferenceArgument(identifier, key string, expr syntax.Expression) {
	if identifier != "is.workflow.actions.wordpress.post" ||
		(key != "WFInput" && key != "ThumbnailImage") || isReferenceLikeExpr(expr) {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	a.error(CodeArgumentType, expr.NodeSpan(), "WordPress content and featured-image inputs require a native content reference, not a literal value")
}
