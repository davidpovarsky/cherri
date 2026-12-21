package main

import (
	"slices"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

// The installed Freeform source distinguishes flag-dependent modern intents
// from deprecated iOS-only intents. Native board/file values remain supplied
// references; this family never fabricates them or changes an Apple feature flag.
type appleFreeformWorkflowParameter struct {
	definition parameterDefinition
	profile    string
}

type appleFreeformWorkflowDefinition struct {
	title                 string
	hasOutput             bool
	iosLegacy             bool
	deprecatedReplacement string
	deprecated            bool
	parameters            []appleFreeformWorkflowParameter
}

func appleFreeformWorkflowParam(name, profile string, optional bool) appleFreeformWorkflowParameter {
	var kind = Variable
	switch profile {
	case "arrayEntity", "arrayFile":
		kind = Arr
	case "text", "richText", "url", "canvasItemType", "visibilityOperation", "favoriteOperation", "shapeType":
		kind = String
	}
	var parameter = parameterDefinition{name: name, key: name, validType: kind, optional: optional}
	parameter.enum = appleFreeformWorkflowEnum(profile)
	return appleFreeformWorkflowParameter{definition: parameter, profile: profile}
}

func appleFreeformWorkflowEnum(profile string) string {
	switch profile {
	case "canvasItemType":
		return "appleFreeformCanvasItemType"
	case "visibilityOperation":
		return "appleFreeformVisibilityOperation"
	case "favoriteOperation":
		return "appleFreeformFavoriteOperation"
	case "shapeType":
		return "appleFreeformShapeType"
	}
	return ""
}

var appleFreeformWorkflowDefinitions = map[string]appleFreeformWorkflowDefinition{
	"CRLAddItemToBoardIntent": {
		title: "Add Item to Freeform Board", hasOutput: true, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("target", "entity", false),
			appleFreeformWorkflowParam("itemType", "canvasItemType", true),
			appleFreeformWorkflowParam("text", "richText", true),
			appleFreeformWorkflowParam("mediaItems", "arrayFile", false),
			appleFreeformWorkflowParam("url", "url", true),
		},
	},
	"CRLAddStickyNoteToBoardIntent": {
		title: "Add Sticky Note to Freeform Board", hasOutput: true, iosLegacy: false,
		deprecated: true, deprecatedReplacement: "CRLAddItemToBoardIntent",
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("board", "entity", false),
			appleFreeformWorkflowParam("string", "richText", true),
		},
	},
	"CRLAddTextToBoardIntent": {
		title: "Add Text to Freeform Board", hasOutput: true, iosLegacy: false,
		deprecated: true, deprecatedReplacement: "CRLAddItemToBoardIntent",
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("board", "entity", false),
			appleFreeformWorkflowParam("string", "richText", true),
		},
	},
	"CRLChangeBoardCanvasGridIntent": {
		title: "Show or Hide Freeform Dot Grid", hasOutput: true, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("entity", "entity", false),
			appleFreeformWorkflowParam("operation", "visibilityOperation", false),
		},
	},
	"CRLChangeBoardObjectConnectorsIntent": {
		title: "Show or Hide Freeform Object Connectors", hasOutput: true, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("entity", "entity", false),
			appleFreeformWorkflowParam("operation", "visibilityOperation", false),
		},
	},
	"CRLCreateBoardIntent": {
		title: "Make Freeform Board", hasOutput: true, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("title", "text", true),
		},
	},
	"CRLDeleteBoardIntent": {
		title: "Delete Freeform Boards", hasOutput: false, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("entities", "arrayEntity", false),
		},
	},
	"CRLFavoriteBoardIntent_v2": {
		title: "Favorite or Unfavorite Freeform Board", hasOutput: false, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("entity", "entity", false),
			appleFreeformWorkflowParam("operation", "favoriteOperation", false),
		},
	},
	"CRLInsertFilesToBoardIntent": {
		title: "Add Files to Freeform Board", hasOutput: true, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("board", "entity", false),
			appleFreeformWorkflowParam("files", "arrayFile", false),
		},
	},
	"CRLInsertPhotosToBoardIntent": {
		title: "Add Photos to Freeform Board", hasOutput: true, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("board", "entity", false),
			appleFreeformWorkflowParam("images", "arrayFile", false),
		},
	},
	"CRLInsertShapeToBoardIntent": {
		title: "Add Shape to Freeform Board", hasOutput: true, iosLegacy: false,
		deprecated: true, deprecatedReplacement: "CRLAddItemToBoardIntent",
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("board", "entity", false),
			appleFreeformWorkflowParam("shapes", "shapeType", false),
			appleFreeformWorkflowParam("string", "richText", true),
		},
	},
	"CRLInsertURLToBoardIntent": {
		title: "Add Link to Freeform Board", hasOutput: true, iosLegacy: false,
		deprecated: true, deprecatedReplacement: "CRLAddItemToBoardIntent",
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("board", "entity", false),
			appleFreeformWorkflowParam("url", "url", false),
		},
	},
	"CRLOpenBoardIntent": {
		title: "Open Freeform Board", hasOutput: false, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("target", "entity", false),
		},
	},
	"CRLUpdateBoardIntent": {
		title: "Update Freeform Board", hasOutput: true, iosLegacy: false,
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("target", "entity", false),
			appleFreeformWorkflowParam("title", "text", true),
		},
	},
	"CRLiOSCreateBoardIntent": {
		title: "Make Freeform Board with Deprecated iOS Intent", hasOutput: false, iosLegacy: true,
		deprecated: true, deprecatedReplacement: "CRLCreateBoardIntent",
		parameters: []appleFreeformWorkflowParameter{},
	},
	"CRLiOSOpenBoardIntent": {
		title: "Open Freeform Board with Deprecated iOS Intent", hasOutput: false, iosLegacy: true,
		deprecated: true, deprecatedReplacement: "CRLOpenBoardIntent",
		parameters: []appleFreeformWorkflowParameter{
			appleFreeformWorkflowParam("board", "entity", false),
		},
	},
}

func newAppleFreeformWorkflowAction(intent string) *actionDefinition {
	var spec, found = appleFreeformWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Freeform intent: " + intent)
	}
	enumerations["appleFreeformCanvasItemType"] = []string{"circle", "line", "roundedRectangle", "square", "stickyNote", "star", "textBox", "triangle", "url", "media"}
	enumerations["appleFreeformVisibilityOperation"] = []string{"show", "hide", "toggle"}
	enumerations["appleFreeformFavoriteOperation"] = []string{"favorite", "unfavorite", "toggle"}
	enumerations["appleFreeformShapeType"] = []string{"circle", "line", "roundedRectangle", "square", "star", "triangle"}

	var parameters = make([]parameterDefinition, len(spec.parameters))
	for i, p := range spec.parameters {
		parameters[i] = p.definition
	}
	var output tokenType
	if spec.hasOutput {
		output = Variable
	}
	var description = "Authors the original Freeform " + intent + ". Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. "
	if spec.iosLegacy {
		description += "Apple marks this deprecated intent as introduced in iOS 17.0 and obsoleted on macOS. "
	} else {
		description += "Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. "
	}
	if spec.deprecated {
		description += "The original metadata marks this intent deprecated."
		if spec.deprecatedReplacement != "" {
			description += " Apple names " + spec.deprecatedReplacement + " as its replacement."
		}
	}
	var definition = &actionDefinition{
		builtin:          true,
		doc:              selfDoc{title: spec.title, description: description, category: "productivity", subcategory: "Freeform"},
		appIdentifier:    "com.apple.freeform",
		identifier:       intent,
		appIntent:        appleAppIntent("Freeform", "com.apple.freeform", intent),
		parameters:       parameters,
		outputType:       output,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
		check:            checkAppleFreeformWorkflowArguments,
		makeParams:       makeAppleFreeformWorkflowParameters,
	}
	if spec.iosLegacy {
		definition.nonMacOnly = true
		definition.minVersion = 17
		definition.platformVersions = map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "17.0"}}
	}
	return definition
}

func appleFreeformWorkflowParameterProfile(identifier, key string) string {
	var intent, inFamily = strings.CutPrefix(identifier, "com.apple.freeform.")
	if !inFamily {
		return ""
	}
	var spec, found = appleFreeformWorkflowDefinitions[intent]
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

func isAppleFreeformEnumParameter(identifier, key string) bool {
	return appleFreeformWorkflowEnum(appleFreeformWorkflowParameterProfile(identifier, key)) != ""
}

// Prevent ordinary literal promotion from inventing a native board/file picker
// value. The accepted native array helper additionally permits explicit [].
func checkAppleFreeformWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	switch appleFreeformWorkflowParameterProfile(getFullActionIdentifier(), parameter.key) {
	case "arrayEntity", "arrayFile":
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
		parserError("Freeform argument '" + parameter.name + "' requires a native reference; only array fields also accept an explicit empty array.")
	}
}

func checkAppleFreeformWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		var parameter = definition.parameters[i]
		var profile = appleFreeformWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional {
				parserError("Freeform argument '" + parameter.name + "' is required and cannot be nil.")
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
				parserError("Freeform argument '" + parameter.name + "' does not support the qualified native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "entity", "arrayEntity", "arrayFile":
			parserError("Freeform argument '" + parameter.name + "' requires a native reference; native board and file values are not synthesized.")
		case "text", "richText", "url":
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Freeform argument '" + parameter.name + "' requires text or a qualified native reference.")
			}
		case "canvasItemType", "visibilityOperation", "favoriteOperation", "shapeType":
			var value, ok = argument.value.(string)
			if !ok || (argument.valueType != String && argument.valueType != RawString) || (argument.valueType == String && checkInlineVarRegex.MatchString(value)) {
				parserError("Freeform enum arguments require an original literal option or a qualified native reference.")
			}
		}
	}
}

func makeAppleFreeformWorkflowParameters(args []actionArgument) map[string]any {
	var parameters = make(map[string]any)
	makeActionParams(args, parameters)
	for i, argument := range args {
		if i >= len(currentAction.definition.parameters) {
			break
		}
		var parameter = currentAction.definition.parameters[i]
		if appleFreeformWorkflowParameterProfile(getFullActionIdentifier(), parameter.key) != "shapeType" {
			continue
		}
		if value, ok := argument.value.(string); ok && (argument.valueType == String || argument.valueType == RawString) {
			parameters[parameter.key] = map[string]any{"identifier": value, "value": value}
		}
	}
	return parameters
}

// Only the original two-key Shape option is reversible as a literal. Unknown
// values, additional keys and other actions retain the existing exact fallback.
func appleFreeformShapeSourceValue(identifier, key string, raw any) (string, bool) {
	if identifier != "com.apple.freeform.CRLInsertShapeToBoardIntent" || key != "shapes" {
		return "", false
	}
	var envelope, ok = raw.(map[string]any)
	if !ok || len(envelope) != 2 {
		return "", false
	}
	var value, isText = envelope["identifier"].(string)
	if !isText || envelope["value"] != value || !slices.Contains(getEnum("appleFreeformShapeType"), value) {
		return "", false
	}
	return value, true
}
