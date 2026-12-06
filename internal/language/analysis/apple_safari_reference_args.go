package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// Match the exact Safari entity and entity-array fields before ordinary
// content literals are promoted to output actions. SearchTabs is a native
// text field; it deliberately does not enter this reference-only guard.
func (a *Analyzer) checkAppleSafariWorkflowReferenceArgument(identifier, key string, expr syntax.Expression) {
	var referenceRequired, allowsEmptyArray bool
	switch identifier {
	case "com.apple.Safari.BookmarkTabIntent", "com.apple.Safari.FindOnPage", "com.apple.Safari.LoadURLInTab":
		referenceRequired = key == "tab"
	case "com.apple.Safari.CloseTab", "com.apple.Safari.OpenBookmark", "com.apple.Safari.OpenReadingListItem",
		"com.apple.Safari.OpenTab", "com.apple.Safari.OpenTabGroup", "com.apple.Safari.ShowWindowIntent":
		referenceRequired = key == "target"
	case "com.apple.Safari.QuickWebsiteSearchIntent":
		referenceRequired = key == "website"
	case "com.apple.Safari.CloseWindowsIntent":
		allowsEmptyArray = key == "target"
		referenceRequired = allowsEmptyArray
	case "com.apple.Safari.CreateNewTabGroup":
		allowsEmptyArray = key == "contents"
		referenceRequired = allowsEmptyArray
	case "com.apple.Safari.DeleteBookmarks", "com.apple.Safari.DeleteTabGroups":
		allowsEmptyArray = key == "entities"
		referenceRequired = allowsEmptyArray
	case "com.apple.Safari.MoveTabsToTabGroup", "com.apple.Safari.MoveTabsToWindowIntent":
		allowsEmptyArray = key == "entities"
		referenceRequired = allowsEmptyArray || key == "container"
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
	a.error(CodeArgumentType, expr.NodeSpan(), "Safari parameters require a native reference; only array fields also accept an empty array")
}
