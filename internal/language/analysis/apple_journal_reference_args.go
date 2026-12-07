package analysis

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// Journal's native file collection and PlaceDescriptor picker use opaque
// references. The original empty media default does not create file values.
func (a *Analyzer) checkAppleJournalWorkflowReferenceArgument(identifier, key string, expr syntax.Expression) {
	if identifier != "com.apple.journal.CreateEntryIntent" || (key != "mediaItems" && key != "location") || isReferenceLikeExpr(expr) {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	if list, ok := expr.(*syntax.ListExpr); ok && key == "mediaItems" && len(list.Elements) == 0 {
		return
	}
	a.error(CodeArgumentType, expr.NodeSpan(), "Journal files and locations require native references; media items also accept an empty array")
}

func (a *Analyzer) checkAppleJournalWorkflowTarget(identifier string, expr syntax.Expression) {
	if !a.hasExplicitTarget || (identifier != "com.apple.journal.CreateEntryIntent" && identifier != "com.apple.journal.SearchEntriesIntent") {
		return
	}
	for _, target := range a.targets {
		switch strings.ToLower(target) {
		case "tvos", "visionos", "watchos":
			a.error(CodeUnsupportedTarget, expr.NodeSpan(), "This Journal intent is not available on "+strings.ToLower(target))
		}
	}
}
