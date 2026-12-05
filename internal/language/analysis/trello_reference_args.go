package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// Match only the native Trello content pickers. General content parameters keep
// their original literal-to-producer behavior; no provider records are built.
func (a *Analyzer) checkTrelloReferenceArgument(identifier, key string, expr syntax.Expression) {
	required := false
	switch identifier {
	case "is.workflow.actions.trello.add.list":
		required = key == "WFTrelloBoard"
	case "is.workflow.actions.trello.add.card":
		required = key == "WFTrelloBoard" || key == "WFTrelloList" || key == "WFTrelloAttachments"
	case "is.workflow.actions.trello.get":
		required = key == "WFTrelloBoard" || key == "WFTrelloList"
	case "is.workflow.actions.properties.trello":
		required = key == "WFInput"
	}
	if !required || isReferenceLikeExpr(expr) {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	a.error(CodeArgumentType, expr.NodeSpan(), "Trello content pickers require a native content reference, not a literal value")
}
