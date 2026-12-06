/*
 * Copyright (c) Cherri
 */

package main

// These are the original bundled identifiers. App attribution and Lightroom's
// intent name do not turn them into invented App Intent descriptors.
func newShareWithAppsAction() *actionDefinition {
	return &actionDefinition{
		doc:        selfDoc{title: "Share with Apps", description: "Shares a native content reference using another app's extension. Optional appID is an opaque literal bundle identifier supplied by the author; omission stays absent. The native host may enrich the app descriptor with its own name and team. Rich or reference-valued app descriptors retain exact native import fallback. Requires user interaction and a compatible installed sharing extension.", category: "sharing", subcategory: "Apps"},
		identifier: "runextension",
		parameters: []parameterDefinition{
			{name: "content", key: "WFInput", validType: Variable},
			{name: "appID", key: "WFApp", validType: String, optional: true, literal: true},
		},
		outputType: Variable,
		check:      checkContentDeliveryArguments,
		makeParams: makeShareWithAppsParameters,
	}
}

func makeShareWithAppsParameters(args []actionArgument) map[string]any {
	params := make(map[string]any)
	// Reuse the original input and optional parameter encoders. Only the observed
	// app-descriptor envelope is added; no app lookup or identifier normalization.
	makeActionParams(args, params)
	if app, ok := params["WFApp"]; ok {
		params["WFApp"] = map[string]any{"BundleIdentifier": app}
	}
	return params
}

func newImportToLightroomAction() *actionDefinition {
	enumerations["lightroomPresetGroup"] = []string{"B&W", "Color", "Creative", "Curve", "Grain", "Sharpening", "Vignetting"}
	return &actionDefinition{
		doc:        selfDoc{title: "Import to Lightroom", description: "Imports native photo references to Lightroom and preserves the input passthrough. Optional fields stay absent; inactive fields are retained. presetGroup accepts an observed literal choice or Ask, because other references are replaced by Color on the observed host. preset accepts a native reference to the opaque preset value; static INObject selections remain available through exact native import. Requires Lightroom and its provider.", category: "media", subcategory: "Lightroom"},
		identifier: "lightroom.import",
		parameters: []parameterDefinition{
			{name: "photos", key: "WFInput", validType: Variable},
			{name: "applyPreset", key: "applyPreset", validType: Bool, optional: true},
			{name: "presetGroup", key: "presetGroup", validType: String, enum: "lightroomPresetGroup", optional: true},
			{name: "preset", key: "preset", validType: Variable, optional: true},
		},
		outputType: Variable,
		check:      checkContentDeliveryArguments,
	}
}

func newOpenInGoodReaderAction() *actionDefinition {
	return &actionDefinition{
		doc:        selfDoc{title: "Open in GoodReader", description: "Passes a native file reference to GoodReader, retaining the native input passthrough. Requires the installed GoodReader app and a compatible host; compiling this action does not open the app or send a file.", category: "documents", subcategory: "GoodReader"},
		identifier: "goodreader.open",
		parameters: []parameterDefinition{{name: "file", key: "WFInput", validType: Variable}},
		outputType: Variable,
		check:      checkContentDeliveryArguments,
	}
}

func newConvertImageInFinderAction() *actionDefinition {
	enumerations["finderImageFormat"] = []string{"JPEG", "PNG", "HEIF"}
	enumerations["finderImageSize"] = []string{"Small", "Medium", "Large", "Original"}
	return &actionDefinition{
		doc:        selfDoc{title: "Convert Image in Finder", description: "Authors the native Finder image-conversion variant with its own format, size and metadata fields. Apple marks this action Discoverable:false; this explicit API does not make it a discoverable action. Omitted options stay absent, and false remains explicit. Qualified on macOS; no execution or cross-platform availability is implied.", category: "media", subcategory: "Images"},
		identifier: "image.convert.finder",
		parameters: []parameterDefinition{
			{name: "image", key: "WFImage", validType: Variable},
			{name: "format", key: "WFFileFormat", validType: String, enum: "finderImageFormat", optional: true},
			{name: "size", key: "WFSize", validType: String, enum: "finderImageSize", optional: true},
			{name: "preserveMetadata", key: "WFPreserveMetadata", validType: Bool, optional: true},
		},
		outputType: Variable,
		check:      checkContentDeliveryArguments,
	}
}

// Only these three observed string-state fields use direct native attachments.
func isContentDeliveryStringStateParameter(identifier, key string) bool {
	switch identifier {
	case "is.workflow.actions.lightroom.import":
		return key == "presetGroup"
	case "is.workflow.actions.image.convert.finder":
		return key == "WFFileFormat" || key == "WFSize"
	default:
		return false
	}
}

func isContentDeliveryReferenceParameter(identifier, key string) bool {
	switch identifier {
	case "is.workflow.actions.runextension", "is.workflow.actions.goodreader.open":
		return key == "WFInput"
	case "is.workflow.actions.lightroom.import":
		return key == "WFInput" || key == "preset"
	case "is.workflow.actions.image.convert.finder":
		return key == "WFImage"
	default:
		return false
	}
}

// Reject literals before generic content promotion would create a new producer.
// Nil requiredness and exact native reference-kind checks remain below.
func checkContentDeliveryReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	if !isContentDeliveryReferenceParameter(getFullActionIdentifier(), parameter.key) {
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Content delivery argument '" + parameter.name + "' requires a native reference, not a literal value.")
	}
}

func checkContentDeliveryArguments(args []actionArgument, definition *actionDefinition) {
	identifier := getFullActionIdentifier()
	for i, arg := range args {
		if i >= len(definition.parameters) {
			continue
		}
		parameter := definition.parameters[i]
		if arg.valueType == Nil || arg.value == nil {
			if !parameter.optional {
				parserError("argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		kind := trelloArgumentReferenceKind(arg)
		if isContentDeliveryReferenceParameter(identifier, parameter.key) {
			if arg.valueType != Variable && arg.valueType != Action {
				parserError("Content delivery argument '" + parameter.name + "' requires a native reference, not a literal value.")
			}
			if identifier == "is.workflow.actions.lightroom.import" && parameter.key == "preset" {
				switch kind {
				case "Ask", "ActionOutput", "Variable", "TriggerOutput", "ExtensionInput":
				default:
					parserError("Lightroom preset does not support the native reference kind '" + kind + "'.")
				}
			} else {
				switch kind {
				case "CurrentApp", "Clipboard", "Variable", "DeviceDetails", "TriggerOutput", "ExtensionInput", "ActionOutput", "CurrentDate":
				default:
					parserError("Content delivery argument '" + parameter.name + "' does not support the native reference kind '" + kind + "'.")
				}
			}
			continue
		}
		if identifier == "is.workflow.actions.runextension" && parameter.key == "WFApp" {
			value, ok := arg.value.(string)
			if !ok || (arg.valueType != String && arg.valueType != RawString) || (arg.valueType == String && checkInlineVarRegex.MatchString(value)) {
				parserError("Share appID requires literal text without interpolation; native import preserves other app descriptors.")
			}
			continue
		}
		if identifier == "is.workflow.actions.lightroom.import" && parameter.key == "presetGroup" && kind != "" {
			if kind != "Ask" {
				parserError("Lightroom presetGroup supports literal choices or Ask; other references are not lossless on the observed host.")
			}
			continue
		}
		if isContentDeliveryStringStateParameter(identifier, parameter.key) || parameter.key == "applyPreset" || parameter.key == "WFPreserveMetadata" {
			if kind != "" {
				switch kind {
				case "Ask", "ActionOutput", "Variable", "TriggerOutput", "ExtensionInput":
				default:
					parserError("argument '" + parameter.name + "' does not support the native reference kind '" + kind + "'.")
				}
				continue
			}
			if parameter.key == "applyPreset" || parameter.key == "WFPreserveMetadata" {
				if arg.valueType != Bool {
					parserError("argument '" + parameter.name + "' requires a Boolean or native reference.")
				}
			} else {
				value, ok := arg.value.(string)
				if !ok || (arg.valueType != String && arg.valueType != RawString) || (arg.valueType == String && checkInlineVarRegex.MatchString(value)) {
					parserError("argument '" + parameter.name + "' requires literal text or an allowed native reference, not text interpolation.")
				}
			}
		}
	}
}

// The named appID argument represents precisely this one-key envelope. Rich,
// malformed, historical and reference descriptors are never stripped to fit it.
func contentDeliveryAppBundleSourceValue(identifier, key string, raw any) (string, bool) {
	if identifier != "is.workflow.actions.runextension" || key != "WFApp" {
		return "", false
	}
	app, ok := raw.(map[string]any)
	if !ok || len(app) != 1 {
		return "", false
	}
	value, ok := app["BundleIdentifier"].(string)
	return value, ok
}

// RawString is still literal text. This exact app descriptor must preserve
// braces without treating them as variable interpolation or widening other slots.
func contentDeliveryAcceptsRawAppLiteral(parameter *parameterDefinition, argument *actionArgument) bool {
	if parameter == nil || argument == nil || getFullActionIdentifier() != "is.workflow.actions.runextension" || parameter.key != "WFApp" || !parameter.literal || parameter.validType != String || argument.valueType != RawString {
		return false
	}
	_, ok := argument.value.(string)
	return ok
}
