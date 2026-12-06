package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// The native Tumblr content picker requires a reference before general content
// literals are promoted into producer actions. Native reference-kind validation
// (including Ask rejection) remains in the exact Tumblr action check.
func (a *Analyzer) checkReadingPublishingReferenceArgument(identifier, key string, expr syntax.Expression) {
	if identifier != "is.workflow.actions.tumblr.post" || key != "WFInput" || isReferenceLikeExpr(expr) {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	a.error(CodeArgumentType, expr.NodeSpan(), "Tumblr content requires a native content reference, not a literal value")
}
