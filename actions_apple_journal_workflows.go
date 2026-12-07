package main

import "github.com/electrikmilk/cherri/internal/language/schema"

// These public registrations reuse Cherri's original parameter serializers.
// Journal's installed metadata and the retained native observation supply the
// exact wire keys, descriptors, availability and supported reference carriers.
type appleJournalWorkflowParameter struct {
	definition parameterDefinition
	profile    string
}

type appleJournalWorkflowSpec struct {
	title, description string
	hasOutput          bool
	parameters         []appleJournalWorkflowParameter
}

func appleJournalWorkflowParam(name, key, profile string, optional bool) appleJournalWorkflowParameter {
	kind := String
	switch profile {
	case "arrayFile":
		kind = Arr
	case "entity":
		kind = Variable
	case "bool":
		kind = Bool
	}
	return appleJournalWorkflowParameter{
		definition: parameterDefinition{name: name, key: key, validType: kind, optional: optional},
		profile:    profile,
	}
}

var appleJournalWorkflowDefinitions = map[string]appleJournalWorkflowSpec{
	"CreateEntryIntent": {
		title: "Create Entry", description: "Creates a new Journal entry. Media items and location require supplied native references; media items also accept an empty array. Dates accept text or a supplied date reference.",
		hasOutput: true,
		parameters: []appleJournalWorkflowParameter{
			appleJournalWorkflowParam("message", "message", "richText", false),
			appleJournalWorkflowParam("title", "title", "text", true),
			appleJournalWorkflowParam("locationName", "locationName", "text", true),
			{
				// Apple declares a nonoptional array with an original empty
				// default. Cherri's existing default mechanism permits omission
				// without injecting a value into the authored workflow.
				definition: parameterDefinition{name: "mediaItems", key: "mediaItems", validType: Arr, defaultValue: []any{}},
				profile:    "arrayFile",
			},
			appleJournalWorkflowParam("location", "location", "entity", true),
			appleJournalWorkflowParam("entryBookmark", "entryBookmark", "bool", true),
			appleJournalWorkflowParam("entryDate", "entryDate", "date", true),
			// This is the original ToolKit UI field, separate from the seven
			// App Intent fields and their native helper observations.
			appleJournalWorkflowParam("open", "OpenWhenRun", "bool", true),
		},
	},
	"SearchEntriesIntent": {
		title: "Search Entries", description: "Searches entries in Journal.",
		parameters: []appleJournalWorkflowParameter{
			appleJournalWorkflowParam("criteria", "criteria", "criteria", false),
		},
	},
}

func newAppleJournalWorkflowAction(intent string) *actionDefinition {
	spec, found := appleJournalWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Journal intent: " + intent)
	}
	parameters := make([]parameterDefinition, len(spec.parameters))
	for i, p := range spec.parameters {
		parameters[i] = p.definition
	}
	var output tokenType
	if spec.hasOutput {
		output = Variable
	}
	return &actionDefinition{
		builtin: true,
		doc: selfDoc{
			title: spec.title, description: spec.description + " Available on iOS 18 and macOS 26 or later. Unavailable on tvOS, visionOS and watchOS.",
			category: "documents", subcategory: "Journal",
		},
		appIdentifier: "com.apple.journal", identifier: intent,
		overrideIdentifier: "com.apple.journal." + intent,
		appIntent:          appleAppIntent("Journal", "com.apple.journal", intent),
		parameters:         parameters,
		outputType:         output,
		minVersionString:   "18.0",
		platformVersions: map[string]schema.PlatformVersionBounds{
			"ios":   {MinVersion: "18.0"},
			"macos": {MinVersion: "26.0"},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
		check:            checkAppleJournalWorkflowArguments,
	}
}

func appleJournalWorkflowParameterProfile(identifier, key string) string {
	for intent, spec := range appleJournalWorkflowDefinitions {
		if identifier != "com.apple.journal."+intent {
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

// Reject fabricated native picker values before Legacy's ordinary promotion.
func checkAppleJournalWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	switch appleJournalWorkflowParameterProfile(getFullActionIdentifier(), parameter.key) {
	case "arrayFile":
		if appleMapsEmptyArray(argument) {
			return
		}
	case "entity":
	default:
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Journal argument '" + parameter.name + "' requires a native reference; media items also accept an explicit empty array.")
	}
}

func checkAppleJournalWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		parameter := definition.parameters[i]
		profile := appleJournalWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional && parameter.defaultValue == nil {
				parserError("Journal argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		if profile == "arrayFile" && appleMapsEmptyArray(argument) {
			continue
		}
		if kind := trelloArgumentReferenceKind(argument); kind != "" {
			switch kind {
			case "ActionOutput", "ExtensionInput", "Variable":
				continue
			default:
				parserError("Journal argument '" + parameter.name + "' does not support native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "entity", "arrayFile":
			parserError("Journal argument '" + parameter.name + "' requires a native reference; files and locations are not synthesized.")
		case "text", "richText", "criteria", "date":
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Journal argument '" + parameter.name + "' requires text or a qualified native reference.")
			}
		case "bool":
			if argument.valueType != Bool {
				parserError("Journal argument '" + parameter.name + "' requires a Boolean or a qualified native reference.")
			}
		}
	}
}
