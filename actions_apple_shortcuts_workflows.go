package main

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

// Exact installed Shortcuts App Intent contracts. Existing Generate/Stop/Delete
// definitions retain their own original admission and are not part of this family.
type appleShortcutsWorkflowParameter struct {
	definition parameterDefinition
	profile    string
}

type appleShortcutsWorkflowDefinition struct {
	title       string
	description string
	output      tokenType
	homeScreen  bool
	parameters  []appleShortcutsWorkflowParameter
}

func appleShortcutsWorkflowParam(name, profile string, optional bool) appleShortcutsWorkflowParameter {
	var kind = Variable
	switch profile {
	case "arrayEntity":
		kind = Arr
	case "text", "attribute", "operation":
		kind = String
	case "bool":
		kind = Bool
	}
	var parameter = parameterDefinition{name: name, key: name, validType: kind, optional: optional}
	parameter.enum = appleShortcutsWorkflowEnum(profile)
	return appleShortcutsWorkflowParameter{definition: parameter, profile: profile}
}

func appleShortcutsWorkflowEnum(profile string) string {
	switch profile {
	case "attribute":
		return "appleShortcutAttribute"
	case "operation":
		return "appleShortcutAttributeOperation"
	}
	return ""
}

var appleShortcutsWorkflowDefinitions = map[string]appleShortcutsWorkflowDefinition{
	"AddShortcutToHomeScreenAction": {
		title:       "Add Shortcut to Home Screen",
		description: "Adds an existing shortcut to the Home Screen, with a required custom title and an optional JPEG or PNG image reference. Apple introduces this intent in iOS 18 and marks it unavailable on macOS, watchOS, tvOS and visionOS. The original title field remains required even though its native UI default is empty.",
		homeScreen:  true,
		parameters: []appleShortcutsWorkflowParameter{
			appleShortcutsWorkflowParam("shortcut", "entity", false),
			appleShortcutsWorkflowParam("title", "text", false),
			appleShortcutsWorkflowParam("image", "file", true),
		},
	},
	"ChangeShortcutIconAction": {
		title:       "Change Shortcut Icon",
		description: "Opens the icon editor for the supplied shortcut. Apple's original action exposes only the shortcut reference; icon and color are chosen in the native editor.",
		parameters: []appleShortcutsWorkflowParameter{
			appleShortcutsWorkflowParam("shortcut", "entity", false),
		},
	},
	"GetShortcutAttributesAction": {
		title:       "Get Shortcut Attributes",
		description: "Gets one original shortcut setting and returns a Boolean value.",
		output:      Bool,
		parameters: []appleShortcutsWorkflowParameter{
			appleShortcutsWorkflowParam("attribute", "attribute", false),
			appleShortcutsWorkflowParam("shortcut", "entity", false),
		},
	},
	"MoveShortcutToFolderAction": {
		title:       "Move Shortcut",
		description: "Moves supplied shortcuts to an existing Shortcuts folder. Shortcut and folder entities must be supplied references; a folder name is not a folder entity.",
		parameters: []appleShortcutsWorkflowParameter{
			appleShortcutsWorkflowParam("shortcuts", "arrayEntity", false),
			appleShortcutsWorkflowParam("folder", "entity", false),
		},
	},
	"OpenNavigationDestinationAction": {
		title:       "Open Folder",
		description: "Opens the supplied page or folder within Shortcuts using Apple's original navigation destination reference.",
		parameters: []appleShortcutsWorkflowParameter{
			appleShortcutsWorkflowParam("target", "entity", false),
		},
	},
	"RenameShortcutAction": {
		title:       "Rename Shortcut",
		description: "Renames the supplied shortcut and returns the updated shortcut reference.",
		output:      Variable,
		parameters: []appleShortcutsWorkflowParameter{
			appleShortcutsWorkflowParam("shortcut", "entity", false),
			appleShortcutsWorkflowParam("name", "text", false),
		},
	},
	"SetShortcutAttributesAction": {
		title:       "Set Shortcut Attributes",
		description: "Turns or toggles one original shortcut setting. Operation, attribute, shortcut and Boolean state remain explicit required fields from Apple's contract, including when the native toggle summary hides state.",
		parameters: []appleShortcutsWorkflowParameter{
			appleShortcutsWorkflowParam("operation", "operation", false),
			appleShortcutsWorkflowParam("attribute", "attribute", false),
			appleShortcutsWorkflowParam("shortcut", "entity", false),
			appleShortcutsWorkflowParam("state", "bool", false),
		},
	},
}

func newAppleShortcutsWorkflowAction(intent string) *actionDefinition {
	var spec, found = appleShortcutsWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Shortcuts intent: " + intent)
	}
	enumerations["appleShortcutAttribute"] = []string{
		"receivesInputFromSearch", "showInShareSheet", "showOnWatch",
		"pinInMenuBar", "onScreenContent", "quickActions", "allowWhenLocked",
	}
	enumerations["appleShortcutAttributeOperation"] = []string{"turn", "toggle"}
	var parameters = make([]parameterDefinition, len(spec.parameters))
	for i, p := range spec.parameters {
		parameters[i] = p.definition
	}
	var definition = &actionDefinition{
		builtin:          true,
		doc:              selfDoc{title: spec.title, description: spec.description, category: "scripting", subcategory: "Shortcuts"},
		appIdentifier:    "com.apple.shortcuts",
		identifier:       intent,
		appIntent:        appleAppIntent("Shortcuts", "com.apple.shortcuts", intent),
		parameters:       parameters,
		outputType:       spec.output,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
		check:            checkAppleShortcutsWorkflowArguments,
	}
	if spec.homeScreen {
		definition.nonMacOnly = true
		definition.minVersion = 18
		definition.platformVersions = map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "18"}}
	}
	return definition
}

func appleShortcutsWorkflowParameterProfile(identifier, key string) string {
	var intent, inFamily = strings.CutPrefix(identifier, "com.apple.shortcuts.")
	if !inFamily {
		return ""
	}
	var spec, found = appleShortcutsWorkflowDefinitions[intent]
	if !found {
		return ""
	}
	for _, parameter := range spec.parameters {
		if parameter.definition.key == key {
			return parameter.profile
		}
	}
	return ""
}

func isAppleShortcutsEnumParameter(identifier, key string) bool {
	return appleShortcutsWorkflowEnum(appleShortcutsWorkflowParameterProfile(identifier, key)) != ""
}

// Guard the nine original entity/file positions before generic literal
// promotion can manufacture an unrelated action-output token.
func checkAppleShortcutsWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	switch appleShortcutsWorkflowParameterProfile(getFullActionIdentifier(), parameter.key) {
	case "arrayEntity":
		if appleMapsEmptyArray(argument) {
			return
		}
	case "entity", "file":
	default:
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Shortcuts argument '" + parameter.name + "' requires a native reference; only the shortcuts array also accepts an explicit empty array.")
	}
}

func checkAppleShortcutsWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		var parameter = definition.parameters[i]
		var profile = appleShortcutsWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional {
				parserError("Shortcuts argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		if profile == "arrayEntity" && appleMapsEmptyArray(argument) {
			continue
		}
		if kind := trelloArgumentReferenceKind(argument); kind != "" {
			switch kind {
			case "ActionOutput", "ExtensionInput", "Variable":
				continue
			default:
				parserError("Shortcuts argument '" + parameter.name + "' does not support the native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "entity", "file", "arrayEntity":
			parserError("Shortcuts argument '" + parameter.name + "' requires a native reference; shortcut, folder and file entities are not synthesized.")
		case "text":
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Shortcuts argument '" + parameter.name + "' requires text or a qualified native reference.")
			}
		case "bool":
			if argument.valueType != Bool {
				parserError("Shortcuts state requires a Boolean or a qualified native reference.")
			}
		case "attribute", "operation":
			var value, ok = argument.value.(string)
			if !ok || (argument.valueType != String && argument.valueType != RawString) || (argument.valueType == String && checkInlineVarRegex.MatchString(value)) {
				parserError("Shortcuts enum arguments require an original literal case or a qualified native reference.")
			}
		}
	}
}
