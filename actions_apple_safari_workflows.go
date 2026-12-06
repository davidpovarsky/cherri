package main

import "slices"

// Safari metadata declares these exact intents, parameter keys and native
// result types. Entity values remain references to supplied values; authoring
// does not enumerate browser data or manufacture native Safari entities.
type appleSafariWorkflowParameter struct {
	definition parameterDefinition
	profile    string
}
type appleSafariWorkflowDefinition struct {
	title, description string
	hasOutput          bool
	parameters         []appleSafariWorkflowParameter
}

func appleSafariWorkflowParam(name, profile string, optional bool) appleSafariWorkflowParameter {
	kind := Variable
	switch profile {
	case "array":
		kind = Arr
	case "text", "url", "view", "criteria":
		kind = String
	case "bool":
		kind = Bool
	}
	parameter := parameterDefinition{name: name, key: name, validType: kind, optional: optional}
	if profile == "view" {
		parameter.enum = "appleSafariView"
	}
	return appleSafariWorkflowParameter{definition: parameter, profile: profile}
}

var appleSafariWorkflowDefinitions = map[string]appleSafariWorkflowDefinition{
	"BookmarkTabIntent": {
		title:       "Bookmark Safari Tab",
		description: "Authors the native Safari Bookmark Safari Tab.",
		hasOutput:   true,
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("tab", "entity", false),
			appleSafariWorkflowParam("name", "text", true),
		},
	},
	"BookmarkURLIntent": {
		title:       "Bookmark Safari URL",
		description: "Authors the native Safari Bookmark Safari URL.",
		hasOutput:   true,
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("url", "url", false),
			appleSafariWorkflowParam("name", "text", true),
		},
	},
	"CloseTab": {
		title:       "Close Safari Tab",
		description: "Authors the native Safari Close Safari Tab.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "entity", false),
		},
	},
	"CloseView": {
		title:       "Close Safari View",
		description: "Authors the native Safari Close Safari View.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "view", false),
		},
	},
	"CloseWindowsIntent": {
		title:       "Close Safari Windows",
		description: "Authors the native Safari Close Safari Windows.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "array", false),
		},
	},
	"CreateNewBookmark": {
		title:       "Add Safari Bookmark",
		description: "Authors the native Safari Add Safari Bookmark. Its original metadata declares no output value.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("name", "text", true),
		},
	},
	"CreateNewTab": {
		title:       "Create Safari Tab",
		description: "Authors the native Safari Create Safari Tab.",
		hasOutput:   true,
	},
	"CreateNewTabGroup": {
		title:       "Create Safari Tab Group",
		description: "Authors the native Safari Create Safari Tab Group.",
		hasOutput:   true,
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("contents", "array", true),
			appleSafariWorkflowParam("name", "text", true),
		},
	},
	"CreateNewWindow": {
		title:       "Create Safari Window",
		description: "Authors the native Safari Create Safari Window.",
		hasOutput:   true,
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("isPrivate", "bool", false),
		},
	},
	"CreateReadingListItem": {
		title:       "Create Safari Reading List Item",
		description: "Authors the native Safari Create Safari Reading List Item.",
		hasOutput:   true,
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("name", "text", true),
			appleSafariWorkflowParam("title", "text", true),
			appleSafariWorkflowParam("url", "url", false),
		},
	},
	"DeleteBookmarks": {
		title:       "Delete Safari Bookmarks",
		description: "Authors the native Safari Delete Safari Bookmarks.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("entities", "array", false),
		},
	},
	"DeleteTabGroups": {
		title:       "Delete Safari Tab Groups",
		description: "Authors the native Safari Delete Safari Tab Groups.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("entities", "array", false),
		},
	},
	"FindOnPage": {
		title:       "Find in Safari Page",
		description: "Authors the native Safari Find in Safari Page.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("searchPhrase", "text", false),
			appleSafariWorkflowParam("tab", "entity", false),
		},
	},
	"LoadURLInTab": {
		title:       "Load URL in Safari Tab",
		description: "Authors the native Safari Load URL in Safari Tab.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("url", "url", false),
			appleSafariWorkflowParam("tab", "entity", false),
		},
	},
	"MoveTabsToTabGroup": {
		title:       "Move Safari Tabs to Group",
		description: "Authors the native Safari Move Safari Tabs to Group.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("entities", "array", false),
			appleSafariWorkflowParam("container", "entity", false),
		},
	},
	"MoveTabsToWindowIntent": {
		title:       "Move Safari Tabs to Window",
		description: "Authors the native Safari Move Safari Tabs to Window.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("entities", "array", false),
			appleSafariWorkflowParam("container", "entity", false),
		},
	},
	"OpenBookmark": {
		title:       "Open Safari Bookmark",
		description: "Authors the native Safari Open Safari Bookmark.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "entity", false),
		},
	},
	"OpenReadingListItem": {
		title:       "Open Safari Reading List Item",
		description: "Authors the native Safari Open Safari Reading List Item.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "entity", false),
		},
	},
	"OpenTab": {
		title:       "Open Safari Tab",
		description: "Authors the native Safari Open Safari Tab.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "entity", false),
		},
	},
	"OpenTabGroup": {
		title:       "Open Safari Tab Group",
		description: "Authors the native Safari Open Safari Tab Group.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "entity", false),
		},
	},
	"OpenView": {
		title:       "Open Safari View",
		description: "Authors the native Safari Open Safari View.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "view", false),
		},
	},
	"QuickWebsiteSearchIntent": {
		title:       "Search Safari Website",
		description: "Authors the native Safari Search Safari Website.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("term", "text", false),
			appleSafariWorkflowParam("website", "entity", false),
		},
	},
	"SearchTabs": {
		title:       "Search Safari Tabs",
		description: "Authors the native Safari Search Safari Tabs. This opens the native tab-search interface; it does not return a tab-query result.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("criteria", "criteria", false),
		},
	},
	"ShowWindowIntent": {
		title:       "Show Safari Window",
		description: "Authors the native Safari Show Safari Window.",
		parameters: []appleSafariWorkflowParameter{
			appleSafariWorkflowParam("target", "entity", false),
		},
	},
}

func newAppleSafariWorkflowAction(intent string) *actionDefinition {
	spec, found := appleSafariWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Safari intent: " + intent)
	}
	if intent == "OpenView" || intent == "CloseView" {
		enumerations["appleSafariView"] = []string{"bookmarks", "history", "readingList", "sharedWithYou", "sidebar", "startPage", "tabOverview", "localTabGroup", "privateTabGroup"}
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
		doc: selfDoc{
			title:       spec.title,
			description: spec.description + " Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.",
			category:    "web", subcategory: "Safari",
		},
		appIdentifier:    "com.apple.Safari",
		identifier:       intent,
		appIntent:        appleAppIntent("Safari", "com.apple.Safari", intent),
		parameters:       parameters,
		outputType:       output,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
		check:            checkAppleSafariWorkflowArguments,
		makeParams:       makeAppleSafariWorkflowParameters,
	}
}

func appleSafariWorkflowParameterProfile(identifier, key string) string {
	for intent, spec := range appleSafariWorkflowDefinitions {
		if identifier != "com.apple.Safari."+intent {
			continue
		}
		for _, p := range spec.parameters {
			if p.definition.key == key {
				return p.profile
			}
		}
	}
	return ""
}

func isAppleSafariViewParameter(identifier, key string) bool {
	return key == "target" && (identifier == "com.apple.Safari.OpenView" || identifier == "com.apple.Safari.CloseView")
}

// This is called before ordinary content promotion, only for the exact
// entity and array fields of the new Safari actions.
func checkAppleSafariWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	profile := appleSafariWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
	switch profile {
	case "array":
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
		parserError("Safari argument '" + parameter.name + "' requires a native reference; only array fields also accept an explicit empty array.")
	}
}

func checkAppleSafariWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		parameter := definition.parameters[i]
		profile := appleSafariWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional {
				parserError("Safari argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		if profile == "array" && appleMapsEmptyArray(argument) {
			continue
		}
		if kind := trelloArgumentReferenceKind(argument); kind != "" {
			switch kind {
			case "ActionOutput", "ExtensionInput", "Variable":
				continue
			default:
				parserError("Safari argument '" + parameter.name + "' does not support the qualified native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "array", "entity":
			parserError("Safari argument '" + parameter.name + "' requires a native reference; native entities and nonempty entity arrays are not synthesized.")
		case "text", "criteria":
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Safari argument '" + parameter.name + "' requires original text or a qualified native reference.")
			}
		case "url":
			// Preserve the original URL/text encoder. Literal URL support is
			// restricted to actual native-state observations by qualification.
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Safari URL argument '" + parameter.name + "' requires original URL text or a qualified native reference.")
			}
		case "view":
			value, ok := argument.value.(string)
			if !ok || (argument.valueType != String && argument.valueType != RawString) || (argument.valueType == String && checkInlineVarRegex.MatchString(value)) {
				parserError("Safari view requires an observed literal option or a qualified native reference, not text interpolation.")
			}
		case "bool":
			if _, ok := argument.value.(bool); argument.valueType != Bool || !ok {
				parserError("Safari isPrivate requires a Boolean literal or a qualified native reference.")
			}
		}
	}
}

func makeAppleSafariWorkflowParameters(args []actionArgument) map[string]any {
	params := make(map[string]any)
	makeActionParams(args, params)
	if isAppleSafariViewParameter(getFullActionIdentifier(), "target") && len(args) > 0 {
		argument := args[0]
		if argument.valueType == String || argument.valueType == RawString {
			if value, ok := argument.value.(string); ok {
				params["target"] = map[string]any{"identifier": value, "value": value}
			}
		}
	}
	return params
}

// Only a complete observed ViewEntity envelope can become a natural literal.
// Unknown values, additional fields and other native IDs retain strict raw
// import through the original whole-workflow proof.
func appleSafariViewSourceValue(identifier, key string, raw any) (string, bool) {
	if !isAppleSafariViewParameter(identifier, key) {
		return "", false
	}
	envelope, ok := raw.(map[string]any)
	if !ok || len(envelope) != 2 {
		return "", false
	}
	value, ok := envelope["identifier"].(string)
	if !ok || envelope["value"] != value || !slices.Contains(getEnum("appleSafariView"), value) {
		return "", false
	}
	return value, true
}
