package main

import (
	"math"
	"strconv"
	"strings"
)

// Preview's installed metadata declares these document and page operations.
// Native entities and files are supplied references; authoring never queries
// user documents or fabricates native Preview entity values.
type applePreviewWorkflowParameter struct {
	definition parameterDefinition
	profile    string
}

type applePreviewWorkflowDefinition struct {
	title      string
	hasOutput  bool
	parameters []applePreviewWorkflowParameter
}

func applePreviewWorkflowParam(name, profile string, optional bool) applePreviewWorkflowParameter {
	var kind = Variable
	switch profile {
	case "arrayEntity", "arrayFile", "arrayText":
		kind = Arr
	case "text", "documentType", "pageSelector":
		kind = String
	case "bool":
		kind = Bool
	case "number":
		kind = Float
	}
	var parameter = parameterDefinition{name: name, key: name, validType: kind, optional: optional}
	switch profile {
	case "documentType":
		parameter.enum = "applePreviewDocumentType"
	case "pageSelector":
		parameter.enum = "applePreviewPageSelector"
	}
	return applePreviewWorkflowParameter{definition: parameter, profile: profile}
}

var applePreviewWorkflowDefinitions = map[string]applePreviewWorkflowDefinition{
	"AutoEnhanceIntent": {
		title:     "Auto Enhance Preview Documents",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("target", "arrayEntity", false),
		},
	},
	"BookmarkIntent": {
		title:     "Bookmark Preview Pages",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("pages", "arrayEntity", false),
		},
	},
	"CloseIntent": {
		title:     "Close Preview Documents",
		hasOutput: false,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("documents", "arrayEntity", false),
		},
	},
	"DeletePageIntent": {
		title:     "Delete Preview Pages",
		hasOutput: false,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("entities", "arrayEntity", false),
		},
	},
	"ExportIntent": {
		title:     "Export Preview Documents",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("documents", "arrayEntity", false),
			applePreviewWorkflowParam("type", "documentType", true),
			applePreviewWorkflowParam("folder", "file", false),
			applePreviewWorkflowParam("overwriteIfExists", "bool", false),
		},
	},
	"FlipIntent": {
		title:     "Flip Preview Documents",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("documents", "arrayEntity", false),
			applePreviewWorkflowParam("horizontally", "bool", false),
		},
	},
	"GetPagesIntent": {
		title:     "Get Pages in Preview Documents",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("pageSelector", "pageSelector", false),
			applePreviewWorkflowParam("pages", "arrayText", true),
			applePreviewWorkflowParam("documents", "arrayEntity", false),
		},
	},
	"InsertPageIntent": {
		title:     "Insert Pages in Preview",
		hasOutput: false,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("files", "arrayFile", false),
			applePreviewWorkflowParam("isAfter", "bool", false),
			applePreviewWorkflowParam("page", "entity", false),
		},
	},
	"OpenIntent": {
		title:     "Open Preview Documents",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("files", "arrayFile", false),
		},
	},
	"RemoveBackgroundIntent": {
		title:     "Remove Image Background in Preview",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("documents", "arrayEntity", false),
		},
	},
	"ResizeIntent": {
		title:     "Resize Preview Documents",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("documents", "arrayEntity", false),
			applePreviewWorkflowParam("width", "number", true),
			applePreviewWorkflowParam("height", "number", true),
		},
	},
	"RevealDocumentIntent": {
		title:     "Reveal Preview Document",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("target", "entity", false),
		},
	},
	"RevealPageIntent": {
		title:     "Reveal Preview Page",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("target", "entity", false),
		},
	},
	"RotateIntent": {
		title:     "Rotate Preview Documents",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("documents", "arrayEntity", false),
			applePreviewWorkflowParam("isClockwise", "bool", false),
		},
	},
	"RotatePageIntent": {
		title:     "Rotate Preview Pages",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("pages", "arrayEntity", false),
			applePreviewWorkflowParam("isClockwise", "bool", false),
		},
	},
	"SaveIntent": {
		title:     "Save Preview Documents",
		hasOutput: true,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("documents", "arrayEntity", false),
		},
	},
	"SearchIntent": {
		title:     "Search Preview Documents",
		hasOutput: false,
		parameters: []applePreviewWorkflowParameter{
			applePreviewWorkflowParam("documents", "arrayEntity", false),
			applePreviewWorkflowParam("criteria", "text", false),
		},
	},
}

func newApplePreviewWorkflowAction(intent string) *actionDefinition {
	var spec, found = applePreviewWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Preview intent: " + intent)
	}
	if intent == "ExportIntent" {
		enumerations["applePreviewDocumentType"] = []string{"jpeg", "png", "tiff", "heic", "pdf"}
	}
	if intent == "GetPagesIntent" {
		enumerations["applePreviewPageSelector"] = []string{"current", "previous", "next", "first", "last", "all", "specific"}
	}
	var parameters = make([]parameterDefinition, len(spec.parameters))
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
			description: "Authors the native Preview " + intent + ". Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.",
			category:    "documents", subcategory: "Preview",
		},
		appIdentifier:    "com.apple.Preview",
		identifier:       intent,
		appIntent:        appleAppIntent("Preview", "com.apple.Preview", intent),
		parameters:       parameters,
		outputType:       output,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
		check:            checkApplePreviewWorkflowArguments,
		makeParams:       makeApplePreviewWorkflowParameters,
	}
}

func applePreviewWorkflowParameterProfile(identifier, key string) string {
	for intent, spec := range applePreviewWorkflowDefinitions {
		if identifier != "com.apple.Preview."+intent {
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

func isApplePreviewEnumParameter(identifier, key string) bool {
	return identifier == "com.apple.Preview.ExportIntent" && key == "type" ||
		identifier == "com.apple.Preview.GetPagesIntent" && key == "pageSelector"
}

// The original document, page and file fields cannot be manufactured by
// promoting source content literals into unrelated Shortcut output actions.
func checkApplePreviewWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	switch applePreviewWorkflowParameterProfile(getFullActionIdentifier(), parameter.key) {
	case "arrayEntity", "arrayFile":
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
		parserError("Preview argument '" + parameter.name + "' requires a native reference; only array fields also accept an explicit empty array.")
	}
}

func applePreviewLiteralTextArray(argument actionArgument) ([]any, bool) {
	if argument.valueType != Arr {
		return nil, false
	}
	var values, ok = argument.value.([]any)
	if !ok {
		return nil, false
	}
	for _, value := range values {
		var text, isText = value.(string)
		if !isText || checkInlineVarRegex.MatchString(text) {
			return nil, false
		}
	}
	return values, true
}

func checkApplePreviewWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		var parameter = definition.parameters[i]
		var profile = applePreviewWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional {
				parserError("Preview argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		if (profile == "arrayEntity" || profile == "arrayFile") && appleMapsEmptyArray(argument) {
			continue
		}
		if profile == "arrayText" {
			if _, ok := applePreviewLiteralTextArray(argument); ok {
				continue
			}
		}
		if kind := trelloArgumentReferenceKind(argument); kind != "" {
			switch kind {
			case "ActionOutput", "ExtensionInput", "Variable":
				continue
			default:
				parserError("Preview argument '" + parameter.name + "' does not support the qualified native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "arrayEntity", "arrayFile", "entity", "file":
			parserError("Preview argument '" + parameter.name + "' requires a native reference; document/page entities and file values are not synthesized.")
		case "arrayText":
			parserError("Preview page numbers require an array of literal text or a qualified native reference.")
		case "text":
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Preview argument '" + parameter.name + "' requires text or a qualified native reference.")
			}
		case "documentType", "pageSelector":
			var value, ok = argument.value.(string)
			if !ok || (argument.valueType != String && argument.valueType != RawString) || (argument.valueType == String && checkInlineVarRegex.MatchString(value)) {
				parserError("Preview enum arguments require an original literal option or a qualified native reference.")
			}
		case "bool":
			if _, ok := argument.value.(bool); argument.valueType != Bool || !ok {
				parserError("Preview argument '" + parameter.name + "' requires a Boolean literal or a qualified native reference.")
			}
		case "number":
			if argument.valueType != Integer && argument.valueType != Float {
				parserError("Preview dimensions require a numeric literal or a qualified native reference.")
			}
		}
	}
}

func makeApplePreviewWorkflowParameters(args []actionArgument) map[string]any {
	var parameters = make(map[string]any)
	makeActionParams(args, parameters)
	for i, argument := range args {
		if i >= len(currentAction.definition.parameters) {
			break
		}
		var parameter = currentAction.definition.parameters[i]
		if applePreviewWorkflowParameterProfile(getFullActionIdentifier(), parameter.key) != "arrayText" {
			continue
		}
		if values, ok := applePreviewLiteralTextArray(argument); ok {
			if len(values) == 1 {
				parameters[parameter.key] = values[0]
			} else {
				parameters[parameter.key] = values
			}
		}
	}
	return parameters
}

// Preview's text-array helper stores exactly one page string as a scalar.
// Keep that observed native shape while authoring uses an explicit list.
func applePreviewTextArraySourceValue(identifier, key string, raw any) ([]any, bool) {
	if identifier != "com.apple.Preview.GetPagesIntent" || key != "pages" {
		return nil, false
	}
	var text, ok = raw.(string)
	if !ok {
		return nil, false
	}
	return []any{text}, true
}

// Preserve the Plist real kind when the classic semantic decompiler writes
// integral Preview dimensions: 480.0 must not become an integer literal 480.
// Other identifiers, fields, integer values and native references are untouched.
func applePreviewDimensionSourceLiteral(identifier, key string, raw any) (string, bool) {
	if identifier != "com.apple.Preview.ResizeIntent" || (key != "width" && key != "height") {
		return "", false
	}
	value, ok := raw.(float64)
	if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
		return "", false
	}
	literal := strconv.FormatFloat(value, 'f', -1, 64)
	if !strings.Contains(literal, ".") {
		literal += ".0"
	}
	return literal, true
}
