package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// Only the original Preview document, page and file fields require a supplied
// native reference before source literals can undergo ordinary promotion.
func (a *Analyzer) checkApplePreviewWorkflowReferenceArgument(identifier, key string, expr syntax.Expression) {
	var referenceRequired, allowsEmptyArray bool
	switch identifier {
	case "com.apple.Preview.AutoEnhanceIntent":
		allowsEmptyArray = key == "target"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.BookmarkIntent":
		allowsEmptyArray = key == "pages"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.CloseIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.DeletePageIntent":
		allowsEmptyArray = key == "entities"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.ExportIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray || key == "folder"
	case "com.apple.Preview.FlipIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.GetPagesIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.InsertPageIntent":
		allowsEmptyArray = key == "files"
		referenceRequired = allowsEmptyArray || key == "page"
	case "com.apple.Preview.OpenIntent":
		allowsEmptyArray = key == "files"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.RemoveBackgroundIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.ResizeIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.RevealDocumentIntent":
		referenceRequired = key == "target"
	case "com.apple.Preview.RevealPageIntent":
		referenceRequired = key == "target"
	case "com.apple.Preview.RotateIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.RotatePageIntent":
		allowsEmptyArray = key == "pages"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.SaveIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray
	case "com.apple.Preview.SearchIntent":
		allowsEmptyArray = key == "documents"
		referenceRequired = allowsEmptyArray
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
	a.error(CodeArgumentType, expr.NodeSpan(), "Preview document, page and file parameters require a native reference; only array fields also accept an empty array")
}
