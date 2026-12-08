package main

import "github.com/electrikmilk/cherri/internal/language/schema"

// Native picker parameters do not all admit Ask or promoted text arrays.
// Use the original action-family profiles to select the qualified ShortcutInput
// carrier. This changes only positive fixture data, not admission, assertions,
// missing-required probes, or any of the six parameter-contract dimensions.
func p10NativeReferenceFixture(actionName string, p catalogParameter) (string, bool) {
	action, ok := schema.DefaultRegistry().LookupAction(actionName)
	if !ok {
		return "", false
	}
	identifier := action.AppleIdentifier
	// Preview's original native helpers accept supplied document/page/file
	// references. Use the retained ExtensionInput specimen for these19 fields.
	switch applePreviewWorkflowParameterProfile(identifier, p.Key) {
	case "entity", "file", "arrayEntity", "arrayFile":
		return "ShortcutInput", true
	}
	// Freeform native board/file helpers accept the retained ShortcutInput carrier.
	switch appleFreeformWorkflowParameterProfile(identifier, p.Key) {
	case "entity", "arrayEntity", "arrayFile":
		return "ShortcutInput", true
	}
	// Shortcuts original shortcut/folder/file helpers accept the retained input carrier.
	switch appleShortcutsWorkflowParameterProfile(identifier, p.Key) {
	case "entity", "file", "arrayEntity":
		return "ShortcutInput", true
	}
	// Notes native entity/file/Mention helpers accept supplied input references.
	switch appleNotesWorkflowParameterProfile(identifier, p.Key) {
	case "entity", "file", "arrayEntity", "arrayFile", "dynamicOption":
		return "ShortcutInput", true
	}
	// Four Voice Memos fields use the original observed ExtensionInput carrier.
	switch appleVoiceMemosWorkflowParameterProfile(identifier, p.Key) {
	case "entity", "arrayEntity":
		return "ShortcutInput", true
	}
	// Journal native media, location and date helpers retain the input carrier.
	switch appleJournalWorkflowParameterProfile(identifier, p.Key) {
	case "entity", "arrayFile", "date":
		return "ShortcutInput", true
	}
	// Books original enum/entity helpers preserve the observed input carrier.
	switch appleBooksWorkflowParameterProfile(identifier, p.Key) {
	case "entity", "timerOption", "sizeChange":
		return "ShortcutInput", true
	}
	profiles := []string{
		appleMailWorkflowParameterProfile(identifier, p.Key),
		appleMapsNavigationParameterProfile(identifier, p.Key),
		appleSafariWorkflowParameterProfile(identifier, p.Key),
	}
	for _, profile := range profiles {
		switch profile {
		case "array", "entity", "recipients", "date":
			return "ShortcutInput", true
		}
	}
	if isContentDeliveryReferenceParameter(identifier, p.Key) ||
		isTrelloContentReferenceParameter(identifier, p.Key) ||
		isEvernoteNoteReferenceParameter(identifier, p.Key) {
		return "ShortcutInput", true
	}
	switch identifier {
	case "is.workflow.actions.evernote.new", "is.workflow.actions.evernote.append",
		"is.workflow.actions.tumblr.post":
		if p.Key == "WFInput" {
			return "ShortcutInput", true
		}
	case "is.workflow.actions.wordpress.post":
		if p.Key == "WFInput" || p.Key == "ThumbnailImage" {
			return "ShortcutInput", true
		}
	case "is.workflow.actions.imgur.upload":
		if p.Reference || p.Type == "variable" {
			return "ShortcutInput", true
		}
	}
	return "", false
}
