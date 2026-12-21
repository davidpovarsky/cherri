package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// Exact Maps reference fields, checked before ordinary literal promotion.
// Only the five observed array fields also accept a literal empty array.
// Requiredness and the three qualified native reference kinds remain in the
// action's own final argument check.
func (a *Analyzer) checkAppleMapsNavigationReferenceArgument(identifier, key string, expr syntax.Expression) {
	referenceRequired, allowsEmptyArray := false, false
	switch identifier {
	case "com.apple.Maps.MapsShowPlacesInAppIntent":
		allowsEmptyArray = key == "places" || key == "attributes"
		referenceRequired = allowsEmptyArray
	case "com.apple.Maps.StartNavigationIntent":
		allowsEmptyArray = key == "destinations" || key == "preferences"
		referenceRequired = allowsEmptyArray || key == "origin"
	case "com.apple.Maps.UpdateNavigationIntent":
		allowsEmptyArray = key == "waypoints"
		referenceRequired = allowsEmptyArray || key == "navigation"
	}
	if !referenceRequired || isReferenceLikeExpr(expr) {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	if list, ok := expr.(*syntax.ListExpr); ok && allowsEmptyArray && len(list.Elements) == 0 {
		return
	}
	a.error(CodeArgumentType, expr.NodeSpan(), "Maps parameters require a native reference; only array fields also accept an empty array")
}
