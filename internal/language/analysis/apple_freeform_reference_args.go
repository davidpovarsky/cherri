package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// Only original native board/file fields are guarded before literal promotion.
func (a *Analyzer) checkAppleFreeformWorkflowReferenceArgument(identifier, key string, expr syntax.Expression) {
	var referenceRequired, allowsEmptyArray bool
	switch identifier {
	case "com.apple.freeform.CRLAddItemToBoardIntent":
		allowsEmptyArray = key == "mediaItems"
		referenceRequired = key == "target" || key == "mediaItems"
	case "com.apple.freeform.CRLAddStickyNoteToBoardIntent":
		referenceRequired = key == "board"
	case "com.apple.freeform.CRLAddTextToBoardIntent":
		referenceRequired = key == "board"
	case "com.apple.freeform.CRLChangeBoardCanvasGridIntent":
		referenceRequired = key == "entity"
	case "com.apple.freeform.CRLChangeBoardObjectConnectorsIntent":
		referenceRequired = key == "entity"
	case "com.apple.freeform.CRLDeleteBoardIntent":
		allowsEmptyArray = key == "entities"
		referenceRequired = key == "entities"
	case "com.apple.freeform.CRLFavoriteBoardIntent_v2":
		referenceRequired = key == "entity"
	case "com.apple.freeform.CRLInsertFilesToBoardIntent":
		allowsEmptyArray = key == "files"
		referenceRequired = key == "board" || key == "files"
	case "com.apple.freeform.CRLInsertPhotosToBoardIntent":
		allowsEmptyArray = key == "images"
		referenceRequired = key == "board" || key == "images"
	case "com.apple.freeform.CRLInsertShapeToBoardIntent":
		referenceRequired = key == "board"
	case "com.apple.freeform.CRLInsertURLToBoardIntent":
		referenceRequired = key == "board"
	case "com.apple.freeform.CRLOpenBoardIntent":
		referenceRequired = key == "target"
	case "com.apple.freeform.CRLUpdateBoardIntent":
		referenceRequired = key == "target"
	case "com.apple.freeform.CRLiOSOpenBoardIntent":
		referenceRequired = key == "board"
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
	a.error(CodeArgumentType, expr.NodeSpan(), "Freeform board and file parameters require a native reference; only array fields also accept an empty array")
}
