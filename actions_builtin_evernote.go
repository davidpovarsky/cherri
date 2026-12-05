/*
 * Copyright (c) Cherri
 */

package main

// These are Apple's bundled Evernote actions, not App Intent descriptors.
// The host exposes ten scalar/reference parameters. Notebook and tag picker
// definitions that do not instantiate on this host stay outside the authored
// API; exact native import preserves those fields without guessing their wire
// representation. Optional fields deliberately have no source defaults.
func newCreateEvernoteNoteAction() *actionDefinition {
	return &actionDefinition{
		doc: selfDoc{
			title:       "Create Evernote Note",
			description: "Creates an Evernote note from content, with an optional title. Requires Evernote access in Shortcuts. Notebook and tag picker fields are preserved by exact native import but are not exposed by this API.",
			category:    "documents", subcategory: "Evernote",
		},
		identifier: "evernote.new",
		parameters: []parameterDefinition{
			{name: "content", key: "WFInput", validType: Variable},
			{name: "title", key: "WFEvernoteNoteTitle", validType: String, optional: true},
		},
		outputType: Variable, check: checkEvernoteArguments,
	}
}

func newAppendToEvernoteAction() *actionDefinition {
	enumerations["evernoteWriteMode"] = []string{"Append", "Prepend"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Append to Evernote",
			description: "Finds an Evernote note by title or part of its title and adds content. mode accepts Append or Prepend; omission preserves Apple's Append default. Returns the updated native note. Notebook selection remains available through exact native import.",
			category:    "documents", subcategory: "Evernote",
		},
		identifier: "evernote.append",
		parameters: []parameterDefinition{
			{name: "content", key: "WFInput", validType: Variable},
			{name: "title", key: "WFEvernoteNotesTitleSearch", validType: String, optional: true},
			{name: "mode", key: "WFEvernoteWriteMode", validType: String, enum: "evernoteWriteMode", optional: true},
		},
		outputType: Variable, check: checkEvernoteArguments,
	}
}

func newGetEvernoteNotesAction() *actionDefinition {
	return &actionDefinition{
		doc: selfDoc{
			title:       "Get Evernote Notes",
			description: "Gets recent native Evernote notes, optionally filtering their titles and specifying a count. Omitted count preserves Apple's default of one. Notebook and tag criteria remain available through exact native import.",
			category:    "documents", subcategory: "Evernote",
		},
		identifier: "evernote.get",
		parameters: []parameterDefinition{
			{name: "title", key: "WFEvernoteNotesTitleSearch", validType: String, optional: true},
			{name: "count", key: "WFEvernoteNotesCount", validType: Integer, optional: true},
		},
		outputType: Variable, check: checkEvernoteArguments,
	}
}

func newGetEvernoteNoteLinkAction() *actionDefinition {
	return &actionDefinition{
		doc: selfDoc{
			title:       "Get Evernote Note Link",
			description: "Gets links for native Evernote note references. inAppLink true requests an evernote:// link; omission preserves Apple's false default. notes accepts a note variable or an earlier note result, not a fabricated note name or dictionary.",
			category:    "documents", subcategory: "Evernote",
		},
		identifier: "evernote.getlink",
		parameters: []parameterDefinition{
			{name: "notes", key: "WFInput", validType: Variable},
			{name: "inAppLink", key: "WFEvernoteShareInAppLink", validType: Bool, optional: true},
		},
		outputType: Variable, check: checkEvernoteArguments,
	}
}

func newDeleteEvernoteNotesAction() *actionDefinition {
	return &actionDefinition{
		doc: selfDoc{
			title:       "Delete Evernote Notes",
			description: "Deletes the native Evernote notes supplied as references when the shortcut is run. Accepts a note variable or an earlier note result. This action has no output.",
			category:    "documents", subcategory: "Evernote",
		},
		identifier: "evernote.delete",
		parameters: []parameterDefinition{
			{name: "notes", key: "WFInput", validType: Variable},
		},
		check: checkEvernoteArguments,
	}
}

// Only this observed enum uses WFStringSubstitutableState. Its dynamic value
// uses the original reference serializer, not text interpolation.
func isEvernoteEnumParameter(identifier, key string) bool {
	return identifier == "is.workflow.actions.evernote.append" && key == "WFEvernoteWriteMode"
}

func isEvernoteNoteReferenceParameter(identifier, key string) bool {
	return key == "WFInput" && (identifier == "is.workflow.actions.evernote.getlink" ||
		identifier == "is.workflow.actions.evernote.delete")
}

func checkEvernoteReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	if !isEvernoteNoteReferenceParameter(getFullActionIdentifier(), parameter.key) {
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Evernote argument '" + parameter.name + "' requires a native note reference, not a literal value.")
	}
}

func checkEvernoteArguments(args []actionArgument, definition *actionDefinition) {
	for i, arg := range args {
		if i >= len(definition.parameters) {
			continue
		}
		param := definition.parameters[i]
		if arg.valueType == Nil || arg.value == nil {
			if !param.optional {
				parserError("argument '" + param.name + "' is required and cannot be nil.")
			}
			continue
		}
		// Reuse the existing symbol-only reference-kind inspector. It does not
		// serialize, evaluate provider content or create native note records.
		kind := trelloArgumentReferenceKind(arg)
		if param.key == "WFInput" && kind == "Ask" {
			parserError("Evernote argument '" + param.name + "' requires a content reference; Ask is not supported.")
		}
		switch param.key {
		case "WFEvernoteWriteMode", "WFEvernoteNotesCount", "WFEvernoteShareInAppLink":
			if kind == "" {
				continue
			}
			switch kind {
			case "ActionOutput", "Variable", "ExtensionInput", "TriggerOutput", "Ask":
			default:
				parserError("Evernote argument '" + param.name + "' does not support the native reference kind '" + kind + "'.")
			}
		}
	}
}
