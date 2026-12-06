package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// These native content and preset pickers require references before general
// content literals are promoted into producer actions. Exact reference kinds
// and optional-parameter requiredness remain in the original action checks.
func (a *Analyzer) checkContentDeliveryReferenceArgument(identifier, key string, expr syntax.Expression) {
	referenceRequired := false
	switch identifier {
	case "is.workflow.actions.runextension", "is.workflow.actions.goodreader.open":
		referenceRequired = key == "WFInput"
	case "is.workflow.actions.lightroom.import":
		referenceRequired = key == "WFInput" || key == "preset"
	case "is.workflow.actions.image.convert.finder":
		referenceRequired = key == "WFImage"
	}
	if !referenceRequired || isReferenceLikeExpr(expr) {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}

	a.error(CodeArgumentType, expr.NodeSpan(), "content-delivery inputs require a native content reference, not a literal value")
}
