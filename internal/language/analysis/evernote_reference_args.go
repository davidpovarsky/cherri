package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// ENNoteRef inputs must be native references before general content literals
// are promoted into producer actions. Other content inputs keep their original
// literal-to-producer behavior.
func (a *Analyzer) checkEvernoteReferenceArgument(identifier, key string, expr syntax.Expression) {
	if key != "WFInput" || (identifier != "is.workflow.actions.evernote.getlink" &&
		identifier != "is.workflow.actions.evernote.delete") || isReferenceLikeExpr(expr) {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	a.error(CodeArgumentType, expr.NodeSpan(), "Evernote note inputs require a native note reference, not a literal value")
}
