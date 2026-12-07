package main

import (
	"github.com/electrikmilk/cherri/internal/language/schema"
	"strings"
)

// These contracts bind the original installed Notes metadata to its actual
// ToolKit registration and observed AppIntentDescriptor. Classic outer aliases
// remain independent of descriptor identity and of the older Legacy callables.
type appleNotesWorkflowParameter struct {
	definition parameterDefinition
	profile    string
}
type appleNotesWorkflowDefinition struct {
	title, description, outerIdentifier string
	hasOutput                           bool
	platformVersions                    map[string]schema.PlatformVersionBounds
	unavailable                         []string
	parameters                          []appleNotesWorkflowParameter
}

func appleNotesWorkflowParam(name, key, profile string, optional bool) appleNotesWorkflowParameter {
	var kind = Variable
	switch profile {
	case "arrayEntity", "arrayFile":
		kind = Arr
	case "text", "richText", "url", "criteria":
		kind = String
	case "bool":
		kind = Bool
	default:
		if strings.HasPrefix(profile, "enum:") {
			kind = String
		}
	}
	return appleNotesWorkflowParameter{definition: parameterDefinition{name: name, key: key, validType: kind, optional: optional, enum: appleNotesWorkflowEnum(profile)}, profile: profile}
}
func appleNotesWorkflowEnum(profile string) string {
	if name, ok := strings.CutPrefix(profile, "enum:"); ok {
		return "appleNotes" + name
	}
	return ""
}

var appleNotesWorkflowDefinitions = map[string]appleNotesWorkflowDefinition{
	"AddFileAttachmentLinkAction": {
		title:           "Add File to Note",
		description:     "Adds an attachment into a note.",
		outerIdentifier: "com.apple.Notes.AddFileAttachmentLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("name", "name", "text", true),
			appleNotesWorkflowParam("file", "file", "file", true),
			appleNotesWorkflowParam("note", "note", "entity", false),
			appleNotesWorkflowParam("open", "OpenWhenRun", "bool", true),
		},
	},
	"AddLinkAttachmentLinkAction": {
		title:           "Add Link",
		description:     "Adds a link into a note.",
		outerIdentifier: "com.apple.Notes.AddLinkAttachmentLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("name", "name", "text", true),
			appleNotesWorkflowParam("url", "url", "url", true),
			appleNotesWorkflowParam("note", "note", "entity", false),
			appleNotesWorkflowParam("open", "OpenWhenRun", "bool", true),
		},
	},
	"AddOrRemoveNoteLockLinkAction": {
		title:           "Add or Remove Note Lock",
		description:     "Lock the given note so that viewing it requires a password, passcode, or biometric authentication, or remove the lock to allow unrestricted access.",
		outerIdentifier: "com.apple.Notes.AddOrRemoveNoteLockLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("operation", "operation", "enum:LockOperation", false),
			appleNotesWorkflowParam("target", "target", "entity", true),
			appleNotesWorkflowParam("open", "OpenWhenRun", "bool", true),
		},
	},
	"AddTagsToNotesLinkAction": {
		title:           "Add Tags to Notes",
		description:     "Adds tags to notes.",
		outerIdentifier: "com.apple.Notes.AddTagsToNotesLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("notes", "notes", "arrayEntity", false),
			appleNotesWorkflowParam("tags", "tags", "arrayEntity", false),
		},
	},
	"AppendToNoteLinkAction": {
		title:           "Append to Note",
		description:     "Adds text to the end of a note.",
		outerIdentifier: "is.workflow.actions.appendnote",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("operation", "operation", "enum:AppendOperation", false),
			appleNotesWorkflowParam("entity", "entity", "entity", false),
			appleNotesWorkflowParam("text", "text", "richText", false),
			appleNotesWorkflowParam("section", "section", "text", true),
			appleNotesWorkflowParam("ignoreWhitespace", "ignoreWhitespace", "bool", false),
			appleNotesWorkflowParam("interpretAsMarkdown", "interpretAsMarkdown", "bool", false),
		},
	},
	"ChangeTagSelectionIntent": {
		title:            "Change Tag Selection",
		description:      "Changes the selected tags in the tag browser.",
		outerIdentifier:  "com.apple.Notes.ChangeTagSelectionIntent",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "18.0"}, "macos": {MinVersion: "15.0"}, "visionos": {MinVersion: "2.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("includedTags", "includedTags", "arrayEntity", false),
			appleNotesWorkflowParam("excludedTags", "excludedTags", "arrayEntity", false),
			appleNotesWorkflowParam("selectionOperator", "selectionOperator", "enum:TagSelectionOperatorEnum", false),
		},
	},
	"CloseNoteLinkAction": {
		title:           "Close Note",
		description:     "Closes an open note.",
		outerIdentifier: "com.apple.Notes.CloseNoteLinkAction",
		hasOutput:       false,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
		},
	},
	"CreateChecklistItemLinkAction": {
		title:           "Append Checklist Item",
		description:     "Adds a checklist item to the end of a note.",
		outerIdentifier: "com.apple.Notes.CreateChecklistItemLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("name", "name", "text", true),
			appleNotesWorkflowParam("noteEntity", "noteEntity", "entity", true),
			appleNotesWorkflowParam("open", "OpenWhenRun", "bool", true),
		},
	},
	"CreateNoteLinkAction": {
		title:           "Create Note",
		description:     "Creates a new note.",
		outerIdentifier: "com.apple.mobilenotes.SharingExtension",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("name", "name", "text", true),
			appleNotesWorkflowParam("contents", "contents", "richText", true),
			appleNotesWorkflowParam("folder", "folder", "entity", true),
			appleNotesWorkflowParam("interpretAsMarkdown", "interpretAsMarkdown", "bool", false),
			appleNotesWorkflowParam("open", "OpenWhenRun", "bool", true),
		},
	},
	"CreateTableLinkAction": {
		title:           "Add Table to Note",
		description:     "Adds a table into a note.",
		outerIdentifier: "com.apple.Notes.CreateTableLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("name", "name", "text", true),
			appleNotesWorkflowParam("csvString", "csvString", "text", true),
			appleNotesWorkflowParam("note", "note", "entity", false),
			appleNotesWorkflowParam("open", "OpenWhenRun", "bool", true),
		},
	},
	"DeleteAttachmentsLinkAction": {
		title:           "Delete Attachments",
		description:     "Deletes attachments from a note.",
		outerIdentifier: "com.apple.Notes.DeleteAttachmentsLinkAction",
		hasOutput:       false,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
		},
	},
	"DeleteChecklistItemsLinkAction": {
		title:           "Delete Checklist Items",
		description:     "Deletes checklist items from a note.",
		outerIdentifier: "com.apple.Notes.DeleteChecklistItemsLinkAction",
		hasOutput:       false,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
		},
	},
	"DeleteFoldersLinkAction": {
		title:           "Delete Folders",
		description:     "Deletes folders from Notes.",
		outerIdentifier: "com.apple.Notes.DeleteFoldersLinkAction",
		hasOutput:       false,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
		},
	},
	"DeleteNotesLinkAction": {
		title:           "Delete Notes",
		description:     "Delete notes.",
		outerIdentifier: "com.apple.Notes.DeleteNotesLinkAction",
		hasOutput:       false,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
		},
	},
	"DeleteTablesLinkAction": {
		title:           "Delete Tables",
		description:     "Delete tables from a note.",
		outerIdentifier: "com.apple.Notes.DeleteTablesLinkAction",
		hasOutput:       false,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
		},
	},
	"DeleteTagsLinkAction": {
		title:            "Delete Tags",
		description:      "Delete tags from Notes.",
		outerIdentifier:  "com.apple.Notes.DeleteTagsLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "16.0"}, "macos": {MinVersion: "13.0"}, "visionos": {MinVersion: "1.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
		},
	},
	"GetLinkedNotesLinkAction": {
		title:           "Get Linked Notes",
		description:     "Creates a list of notes that are linked to from the specified note.",
		outerIdentifier: "com.apple.Notes.GetLinkedNotesLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("entity", "entity", "entity", false),
		},
	},
	"InsertAllMentionLinkAction": {
		title:           "Insert All Mention",
		description:     "Insert an all mention into the provided target note, notifying all collaborators.",
		outerIdentifier: "com.apple.Notes.InsertAllMentionLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", true),
		},
	},
	"InsertMentionLinkAction": {
		title:           "Insert Mention",
		description:     "Mentions another participant or all participants in a shared note.",
		outerIdentifier: "com.apple.Notes.InsertMentionLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", true),
			appleNotesWorkflowParam("mentionText", "mentionText", "dynamicOption", false),
		},
	},
	"InsertNoteLinkLinkAction": {
		title:           "Insert Note Link",
		description:     "Adds a link to a note in a note.",
		outerIdentifier: "com.apple.Notes.InsertNoteLinkLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("linkedNote", "linkedNote", "entity", false),
			appleNotesWorkflowParam("target", "target", "entity", true),
			appleNotesWorkflowParam("useNoteTitleAsName", "useNoteTitleAsName", "bool", false),
		},
	},
	"MoveNotesToFolderLinkAction": {
		title:            "Move Notes to Folder",
		description:      "Moves notes into a folder in Notes.",
		outerIdentifier:  "com.apple.Notes.MoveNotesToFolderLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "16.0"}, "macos": {MinVersion: "13.0"}, "visionos": {MinVersion: "1.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("container", "container", "entity", false),
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
		},
	},
	"OpenAccountLinkAction": {
		title:            "Open Account",
		description:      "Opens an existing account in Notes.",
		outerIdentifier:  "com.apple.Notes.OpenAccountLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "16.0"}, "macos": {MinVersion: "13.0"}, "visionos": {MinVersion: "1.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
		},
	},
	"OpenAttachmentLinkAction": {
		title:            "Open Attachment",
		description:      "Opens an attachment that’s in a note.",
		outerIdentifier:  "com.apple.Notes.OpenAttachmentLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "18.0"}, "macos": {MinVersion: "15.0"}, "visionos": {MinVersion: "2.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
		},
	},
	"OpenChecklistItemLinkAction": {
		title:            "Reveal Checklist Item",
		description:      "Opens the note that contains the specified checklist item.",
		outerIdentifier:  "com.apple.Notes.OpenChecklistItemLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "18.0"}, "macos": {MinVersion: "15.0"}, "visionos": {MinVersion: "2.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
		},
	},
	"OpenFolderLinkAction": {
		title:            "Open Folder",
		description:      "Opens an existing folder in Notes.",
		outerIdentifier:  "com.apple.Notes.OpenFolderLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "16.0"}, "macos": {MinVersion: "13.0"}, "visionos": {MinVersion: "1.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
		},
	},
	"OpenNoteLinkAction": {
		title:            "Open Note",
		description:      "Opens the specified note.",
		outerIdentifier:  "is.workflow.actions.shownote",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "16.0"}, "macos": {MinVersion: "13.0"}, "visionos": {MinVersion: "1.0"}, "watchos": {MinVersion: "27.0"}},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
		},
	},
	"OpenTableLinkAction": {
		title:            "Reveal Table",
		description:      "Opens the note that contains the chosen table.",
		outerIdentifier:  "com.apple.Notes.OpenTableLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "18.0"}, "macos": {MinVersion: "15.0"}, "visionos": {MinVersion: "2.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
		},
	},
	"OpenTagLinkAction": {
		title:            "Open Tag",
		description:      "Opens a list of notes that contain a specific tag.",
		outerIdentifier:  "com.apple.Notes.OpenTagLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "16.0"}, "macos": {MinVersion: "13.0"}, "visionos": {MinVersion: "1.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
		},
	},
	"PinNotesLinkAction": {
		title:           "Pin or Unpin Notes",
		description:     "Pins or unpins notes.",
		outerIdentifier: "com.apple.Notes.PinNotesLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("operation", "operation", "enum:FavoriteOperation", false),
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
		},
	},
	"RemoveTagsFromNotesLinkAction": {
		title:           "Remove Tags from Notes",
		description:     "Removes tags from notes.",
		outerIdentifier: "com.apple.Notes.RemoveTagsFromNotesLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("notes", "notes", "arrayEntity", false),
			appleNotesWorkflowParam("tags", "tags", "arrayEntity", false),
		},
	},
	"RenameFolderLinkAction": {
		title:           "Rename Folder",
		description:     "Renames a folder in Notes.",
		outerIdentifier: "com.apple.Notes.RenameFolderLinkAction",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("entity", "entity", "entity", false),
			appleNotesWorkflowParam("name", "name", "text", false),
		},
	},
	"ReplaceSelectionLinkAction": {
		title:            "Replace Selected Text",
		description:      "Replaces selected text with new text in a note.",
		outerIdentifier:  "com.apple.Notes.ReplaceSelectionLinkAction",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "18.0"}, "macos": {MinVersion: "15.0"}, "visionos": {MinVersion: "2.0"}},
		unavailable:      []string{"watchos"},
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("text", "text", "richText", false),
		},
	},
	"SetAttachmentSizeLinkAction": {
		title:           "Set Attachment Size",
		description:     "Sets the size of an attachment in a note.",
		outerIdentifier: "com.apple.Notes.SetAttachmentSizeLinkAction",
		hasOutput:       false,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("target", "target", "entity", false),
			appleNotesWorkflowParam("attachmentSize", "attachmentSize", "enum:AttachmentViewSize", false),
		},
	},
	"SetChecklistItemCheckedLinkActionv2": {
		title:           "Set Checklist Items Checked",
		description:     "Checks or unchecks items in a checklist.",
		outerIdentifier: "com.apple.Notes.SetChecklistItemCheckedLinkActionv2",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("changeOperation", "changeOperation", "enum:CheckedChangeOperationType", false),
			appleNotesWorkflowParam("entities", "entities", "arrayEntity", false),
			appleNotesWorkflowParam("note", "note", "entity", true),
			appleNotesWorkflowParam("open", "OpenWhenRun", "bool", true),
		},
	},
	"ShowNotesAppSearchResultsLinkAction": {
		title:           "Show Note and Attachment Search Result",
		description:     "Searches for notes and attachments in Notes.",
		outerIdentifier: "com.apple.Notes.ShowNotesAppSearchResultsLinkAction",
		hasOutput:       false,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("criteria", "criteria", "criteria", false),
		},
	},
	"ShowQuickNoteIntent": {
		title:            "Show Quick Note",
		description:      "Opens the Quick Note editor view.",
		outerIdentifier:  "com.apple.Notes.ShowQuickNoteIntent",
		hasOutput:        false,
		platformVersions: map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "17.4"}, "macos": {MinVersion: "14.4"}},
		unavailable:      []string{"visionos", "watchos"},
		parameters:       []appleNotesWorkflowParameter{},
	},
	"UpdateNoteIntent": {
		title:           "Update Note",
		description:     "Updates a note in Notes.",
		outerIdentifier: "com.apple.Notes.UpdateNoteIntent",
		hasOutput:       true,
		parameters: []appleNotesWorkflowParameter{
			appleNotesWorkflowParam("name", "name", "richText", true),
			appleNotesWorkflowParam("attachments", "attachments", "arrayFile", true),
			appleNotesWorkflowParam("isPinned", "isPinned", "bool", true),
			appleNotesWorkflowParam("target", "target", "entity", false),
			appleNotesWorkflowParam("folder", "folder", "entity", true),
		},
	},
}

func newAppleNotesWorkflowAction(intent string) *actionDefinition {
	var spec, found = appleNotesWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Notes intent: " + intent)
	}
	for name, cases := range appleNotesWorkflowEnums {
		enumerations["appleNotes"+name] = append([]string(nil), cases...)
	}
	var parameters = make([]parameterDefinition, len(spec.parameters))
	for i, p := range spec.parameters {
		parameters[i] = p.definition
	}
	var output tokenType
	if spec.hasOutput {
		output = Variable
	}
	var descriptor = appleAppIntent("Notes", "com.apple.Notes", intent)
	if intent == "CreateNoteLinkAction" {
		// The original SharingExtension descriptor has exactly these two fields.
		// Its absent Name and TeamIdentifier must not become empty or inferred data.
		descriptor = appIntent{bundleIdentifier: "com.apple.mobilenotes", appIntentIdentifier: intent, omitName: true}
	}
	var description = spec.description + " Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately."
	if intent == "InsertMentionLinkAction" {
		description += " Mention uses the observed dynamic-option reference carrier; arbitrary mention text literals are unsupported."
	}
	if len(spec.unavailable) > 0 {
		description += " Apple marks this intent unavailable on " + strings.Join(spec.unavailable, ", ") + "."
	}
	var definition = &actionDefinition{
		builtin: true, doc: selfDoc{title: spec.title, description: description, category: "productivity", subcategory: "Notes"},
		appIdentifier: "com.apple.Notes", identifier: intent, overrideIdentifier: spec.outerIdentifier,
		appIntent: descriptor, parameters: parameters, outputType: output, platformVersions: spec.platformVersions,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() }, emittedKeys: []string{"UUID"},
		check: checkAppleNotesWorkflowArguments,
	}
	if ios, ok := spec.platformVersions["ios"]; ok {
		definition.minVersionString = ios.MinVersion
	}
	return definition
}

func appleNotesWorkflowParameterProfile(identifier, key string) string {
	for _, spec := range appleNotesWorkflowDefinitions {
		if spec.outerIdentifier != identifier {
			continue
		}
		for _, parameter := range spec.parameters {
			if parameter.definition.key == key {
				return parameter.profile
			}
		}
	}
	return ""
}
func isAppleNotesEnumParameter(identifier, key string) bool {
	return appleNotesWorkflowEnum(appleNotesWorkflowParameterProfile(identifier, key)) != ""
}

// This wire-key-scoped check leaves Legacy appendNote/WFNote/WFInput and
// openNote/WFInput untouched even though their registered outer aliases match.
func checkAppleNotesWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	switch appleNotesWorkflowParameterProfile(getFullActionIdentifier(), parameter.key) {
	case "arrayEntity", "arrayFile":
		if appleMapsEmptyArray(argument) {
			return
		}
	case "entity", "file", "dynamicOption":
	default:
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Notes argument '" + parameter.name + "' requires a native reference; only array fields also accept an explicit empty array.")
	}
}
func checkAppleNotesWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		var parameter = definition.parameters[i]
		var profile = appleNotesWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional {
				parserError("Notes argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		if (profile == "arrayEntity" || profile == "arrayFile") && appleMapsEmptyArray(argument) {
			continue
		}
		if kind := trelloArgumentReferenceKind(argument); kind != "" {
			switch kind {
			case "ActionOutput", "ExtensionInput", "Variable":
				continue
			default:
				parserError("Notes argument '" + parameter.name + "' does not support native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "entity", "file", "arrayEntity", "arrayFile", "dynamicOption":
			parserError("Notes argument '" + parameter.name + "' requires a native reference; Notes entities and dynamic options are not synthesized.")
		case "text", "richText", "url", "criteria":
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Notes argument '" + parameter.name + "' requires text or a qualified native reference.")
			}
		case "bool":
			if argument.valueType != Bool {
				parserError("Notes argument '" + parameter.name + "' requires a Boolean or a qualified native reference.")
			}
		default:
			if appleNotesWorkflowEnum(profile) != "" {
				var value, ok = argument.value.(string)
				if !ok || (argument.valueType != String && argument.valueType != RawString) || (argument.valueType == String && checkInlineVarRegex.MatchString(value)) {
					parserError("Notes enum arguments require an original literal case or a qualified native reference.")
				}
			}
		}
	}
}

var appleNotesWorkflowEnums = map[string][]string{
	"AppendOperation":            {"append", "prepend"},
	"AttachmentViewSize":         {"defaultSize", "small", "medium", "large"},
	"CheckedChangeOperationType": {"check", "uncheck", "toggle"},
	"FavoriteOperation":          {"add", "remove"},
	"LockOperation":              {"add", "remove", "toggle"},
	"TagSelectionOperatorEnum":   {"any", "all"},
}

// matchAppleNotesWorkflowAlias disambiguates only the three registered Notes
// outer aliases shared with older action contracts. A present descriptor must
// match the original exactly; an unknown or extended descriptor stays raw.
// Descriptor-free Legacy actions continue through the existing split matcher.
func matchAppleNotesWorkflowAlias(action *ShortcutAction) (name string, definition actionDefinition, handled bool) {
	switch action.WFWorkflowActionIdentifier {
	case "is.workflow.actions.appendnote", "is.workflow.actions.shownote", "com.apple.mobilenotes.SharingExtension":
	default:
		return
	}
	descriptor, present := action.WFWorkflowActionParameters["AppIntentDescriptor"]
	if !present {
		return
	}
	for _, entry := range matchActionCachedEntries {
		candidate := entry.defPtr
		spec, found := appleNotesWorkflowDefinitions[candidate.appIntent.appIntentIdentifier]
		if !found || spec.outerIdentifier != action.WFWorkflowActionIdentifier ||
			!plistValuesStrictlyEqual(descriptor, appIntentDescriptor(candidate.appIntent)["AppIntentDescriptor"]) {
			continue
		}
		if name != "" {
			return "", actionDefinition{}, true
		}
		name, definition = entry.call, *candidate
	}
	return name, definition, true
}
