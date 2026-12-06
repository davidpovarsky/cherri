/*
 * Copyright (c) Cherri
 */

package main

// Apple's bundled WordPress action, not an App Intent descriptor. Account,
// blog and picker strings are opaque values supplied by the author; no remote
// choices, account records or provider defaults are fabricated.
func newPostToWordPressAction() *actionDefinition {
	return &actionDefinition{
		doc: selfDoc{
			title:       "Post to WordPress",
			description: "Creates a WordPress post from a content reference and returns its native URL. Optional fields remain absent when omitted. Account and blog are supplied literal values; postType, format, status, categories, tags and template accept opaque text or native references. advanced and showCustomFields are literal Boolean controls; fields are preserved even when a control is false or absent. customFields accepts a flat literal dictionary of text values. Requires WordPress access in Shortcuts.",
			category:    "sharing", subcategory: "WordPress",
		},
		identifier: "wordpress.post",
		parameters: []parameterDefinition{
			{name: "content", key: "WFInput", validType: Variable},
			{name: "title", key: "Title", validType: String, optional: true},
			{name: "account", key: "WFAccount", validType: String, optional: true, literal: true},
			{name: "blog", key: "Blog", validType: String, optional: true, literal: true},
			{name: "postType", key: "Type", validType: String, optional: true},
			{name: "format", key: "Format", validType: String, optional: true},
			{name: "status", key: "Status", validType: String, optional: true},
			{name: "categories", key: "Categories", validType: String, optional: true},
			{name: "tags", key: "Tags", validType: String, optional: true},
			{name: "advanced", key: "Advanced", validType: Bool, optional: true, literal: true},
			{name: "allowComments", key: "AllowComments", validType: Bool, optional: true},
			{name: "slug", key: "Slug", validType: String, optional: true},
			{name: "excerpt", key: "Excerpt", validType: String, optional: true},
			{name: "date", key: "Date", validType: String, optional: true},
			{name: "template", key: "Template", validType: String, optional: true},
			{name: "featuredImage", key: "ThumbnailImage", validType: Variable, optional: true},
			{name: "showCustomFields", key: "ShowCustomFields", validType: Bool, optional: true, literal: true},
			{name: "customFields", key: "CustomFields", validType: Dict, optional: true, literal: true},
		},
		outputType: Variable,
		check:      checkWordPressArguments,
	}
}

// Only these six observed string-substitutable states use a native reference
// attachment. Ordinary title/date text keeps the original token-string codec.
func isWordPressStringStateParameter(identifier, key string) bool {
	if identifier != "is.workflow.actions.wordpress.post" {
		return false
	}
	switch key {
	case "Type", "Format", "Status", "Categories", "Tags", "Template":
		return true
	default:
		return false
	}
}

// Reject literal content before the original front end synthesizes a producer;
// the native WFVariableParameterState does not retain a literal value here.
func checkWordPressReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	if getFullActionIdentifier() != "is.workflow.actions.wordpress.post" ||
		(parameter.key != "WFInput" && parameter.key != "ThumbnailImage") {
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("WordPress argument '" + parameter.name + "' requires a native content reference, not a literal value.")
	}
}

func checkWordPressArguments(args []actionArgument, definition *actionDefinition) {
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
		kind := trelloArgumentReferenceKind(arg)
		switch param.key {
		case "WFInput", "ThumbnailImage":
			if arg.valueType != Variable && arg.valueType != Action {
				parserError("WordPress argument '" + param.name + "' requires a native content reference, not a literal value.")
			}
			switch kind {
			case "CurrentApp", "Clipboard", "Variable", "DeviceDetails", "TriggerOutput", "ExtensionInput", "ActionOutput", "CurrentDate":
			default:
				parserError("WordPress argument '" + param.name + "' does not support the native reference kind '" + kind + "'.")
			}
		case "WFAccount", "Blog":
			// A normal String can encode interpolation in the original compiler.
			// These two native pickers deliberately expose no variable choices.
			value, ok := arg.value.(string)
			if !ok || (arg.valueType != String && arg.valueType != RawString) || (arg.valueType == String && checkInlineVarRegex.MatchString(value)) {
				parserError("WordPress argument '" + param.name + "' requires literal text without interpolation.")
			}
		case "Advanced", "ShowCustomFields":
			if arg.valueType != Bool {
				parserError("WordPress argument '" + param.name + "' requires a literal Boolean.")
			}
		case "CustomFields":
			if arg.valueType != Dict || !wordPressLiteralTextDictionary(arg.value) {
				parserError("WordPress customFields requires a flat literal dictionary of text values without references.")
			}
		case "Type", "Format", "Status", "Categories", "Tags", "Template", "AllowComments":
			if kind != "" {
				switch kind {
				case "Ask", "ActionOutput", "Variable", "TriggerOutput", "ExtensionInput":
				default:
					parserError("WordPress argument '" + param.name + "' does not support the native reference kind '" + kind + "'.")
				}
			} else if param.key != "AllowComments" {
				value, ok := arg.value.(string)
				if !ok || (arg.valueType != RawString && checkInlineVarRegex.MatchString(value)) {
					parserError("WordPress argument '" + param.name + "' accepts literal text or a native reference, not a text interpolation.")
				}
			}
		}
	}
}

// Inspect the original frontends' dictionary representations; serialization
// remains entirely in the original dictionary codec. Legacy supplies its
// parsed JSON map; V2 supplies the typed cells created by the canonical adapter.
func wordPressLiteralTextDictionary(value any) bool {
	switch values := value.(type) {
	case map[string]any:
		for key, value := range values {
			text, ok := value.(string)
			if !ok || checkInlineVarRegex.MatchString(key) || checkInlineVarRegex.MatchString(text) {
				return false
			}
		}
		return true
	case []WFDictionaryFieldValueItem:
		for _, item := range values {
			key, keyOK := item.WFKey.(WFTextTokenString)
			text, textOK := item.WFValue.(WFTextTokenString)
			if item.WFItemType != 0 || !keyOK || !textOK ||
				key.WFSerializationType != "WFTextTokenString" || text.WFSerializationType != "WFTextTokenString" ||
				len(key.Value.AttachmentsByRange) != 0 || len(text.Value.AttachmentsByRange) != 0 {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// Apple's WordPress dictionary state drops a Value:{} envelope to nil. Preserve
// an authored empty dictionary with the existing explicit wrapper, while every
// nonempty field continues through the original automatic dictionary encoder.
func canonicalWordPressCustomFieldsValue(parameter parameterDefinition, argument actionArgument) (any, bool) {
	if parameter.key != "CustomFields" || argument.valueType != Dict ||
		getFullActionIdentifier() != "is.workflow.actions.wordpress.post" {
		return nil, false
	}
	empty := false
	switch value := argument.value.(type) {
	case map[string]any:
		empty = len(value) == 0
	case []WFDictionaryFieldValueItem:
		empty = len(value) == 0
	}
	if !empty {
		return nil, false
	}
	return WFDictionaryFieldValue{
		WFSerializationType: "WFDictionaryFieldValue",
		Value:               WFExplicitDictionaryFieldValueWrapper{WFDictionaryFieldValueItems: []WFDictionaryFieldValueItem{}},
	}, true
}
