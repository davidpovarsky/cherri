package analysis

import (
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"strings"
)

// Exact original outer registrations and parameter keys, including the three
// Notes aliases. Legacy calls using WFInput/WFNote keep their original rules.
func (a *Analyzer) checkAppleNotesWorkflowReferenceArgument(identifier, key string, expr syntax.Expression) {
	var referenceRequired, allowsEmptyArray bool
	switch identifier {
	case "com.apple.Notes.AddFileAttachmentLinkAction":
		referenceRequired = key == "file" || key == "note"
	case "com.apple.Notes.AddLinkAttachmentLinkAction":
		referenceRequired = key == "note"
	case "com.apple.Notes.AddOrRemoveNoteLockLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.AddTagsToNotesLinkAction":
		referenceRequired = key == "notes" || key == "tags"
		allowsEmptyArray = key == "notes" || key == "tags"
	case "is.workflow.actions.appendnote":
		referenceRequired = key == "entity"
	case "com.apple.Notes.ChangeTagSelectionIntent":
		referenceRequired = key == "includedTags" || key == "excludedTags"
		allowsEmptyArray = key == "includedTags" || key == "excludedTags"
	case "com.apple.Notes.CloseNoteLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.CreateChecklistItemLinkAction":
		referenceRequired = key == "noteEntity"
	case "com.apple.mobilenotes.SharingExtension":
		referenceRequired = key == "folder"
	case "com.apple.Notes.CreateTableLinkAction":
		referenceRequired = key == "note"
	case "com.apple.Notes.DeleteAttachmentsLinkAction":
		referenceRequired = key == "entities"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.DeleteChecklistItemsLinkAction":
		referenceRequired = key == "entities"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.DeleteFoldersLinkAction":
		referenceRequired = key == "entities"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.DeleteNotesLinkAction":
		referenceRequired = key == "entities"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.DeleteTablesLinkAction":
		referenceRequired = key == "entities"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.DeleteTagsLinkAction":
		referenceRequired = key == "entities"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.GetLinkedNotesLinkAction":
		referenceRequired = key == "entity"
	case "com.apple.Notes.InsertAllMentionLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.InsertMentionLinkAction":
		referenceRequired = key == "target" || key == "mentionText"
	case "com.apple.Notes.InsertNoteLinkLinkAction":
		referenceRequired = key == "linkedNote" || key == "target"
	case "com.apple.Notes.MoveNotesToFolderLinkAction":
		referenceRequired = key == "container" || key == "entities"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.OpenAccountLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.OpenAttachmentLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.OpenChecklistItemLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.OpenFolderLinkAction":
		referenceRequired = key == "target"
	case "is.workflow.actions.shownote":
		referenceRequired = key == "target"
	case "com.apple.Notes.OpenTableLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.OpenTagLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.PinNotesLinkAction":
		referenceRequired = key == "entities"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.RemoveTagsFromNotesLinkAction":
		referenceRequired = key == "notes" || key == "tags"
		allowsEmptyArray = key == "notes" || key == "tags"
	case "com.apple.Notes.RenameFolderLinkAction":
		referenceRequired = key == "entity"
	case "com.apple.Notes.SetAttachmentSizeLinkAction":
		referenceRequired = key == "target"
	case "com.apple.Notes.SetChecklistItemCheckedLinkActionv2":
		referenceRequired = key == "entities" || key == "note"
		allowsEmptyArray = key == "entities"
	case "com.apple.Notes.UpdateNoteIntent":
		referenceRequired = key == "attachments" || key == "target" || key == "folder"
		allowsEmptyArray = key == "attachments"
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
	a.error(CodeArgumentType, expr.NodeSpan(), "Notes entity, file and mention fields require a native reference; only collection fields also accept an empty array")
}

func (a *Analyzer) checkAppleNotesWorkflowTarget(identifier string, expr syntax.Expression) {
	if !a.hasExplicitTarget {
		return
	}
	var excluded []string
	switch identifier {
	case "com.apple.Notes.ChangeTagSelectionIntent":
		excluded = []string{"watchos"}
	case "com.apple.Notes.DeleteTagsLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.MoveNotesToFolderLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.OpenAccountLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.OpenAttachmentLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.OpenChecklistItemLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.OpenFolderLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.OpenTableLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.OpenTagLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.ReplaceSelectionLinkAction":
		excluded = []string{"watchos"}
	case "com.apple.Notes.ShowQuickNoteIntent":
		excluded = []string{"visionos", "watchos"}
	}
	for _, target := range a.targets {
		for _, platform := range excluded {
			if strings.ToLower(target) == platform {
				a.error(CodeUnsupportedTarget, expr.NodeSpan(), "This Notes intent is not available on "+platform)
			}
		}
	}
}
