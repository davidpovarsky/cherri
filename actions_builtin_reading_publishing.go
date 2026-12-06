/*
 * Copyright (c) Cherri
 */

package main

// These exact identifiers belong to Apple's bundled service actions. Provider
// folder/blog selections remain opaque supplied values, never fabricated IDs.
func newGetInstapaperBookmarksAction() *actionDefinition {
	return &actionDefinition{
		doc:        selfDoc{title: "Get Instapaper Bookmarks", description: "Gets native bookmark URLs from Instapaper. Optional folder and count stay absent when omitted. Folder values are supplied by the author or a native reference; no provider choices are invented. Requires Instapaper access in Shortcuts.", category: "web", subcategory: "Instapaper"},
		identifier: "instapaper.get",
		parameters: []parameterDefinition{
			{name: "folder", key: "WFInstapaperFolder", validType: String, optional: true},
			{name: "count", key: "WFBookmarkCount", validType: Float, optional: true},
		},
		outputType: Variable,
		check:      checkReadingPublishingArguments,
	}
}

func newAddToInstapaperAction() *actionDefinition {
	return &actionDefinition{
		doc:        selfDoc{title: "Add to Instapaper", description: "Saves URL text or native URL text references to Instapaper and preserves the native input passthrough. Optional folder stays absent when omitted. Folder values are supplied, not discovered or normalized by the compiler. Requires Instapaper access in Shortcuts.", category: "web", subcategory: "Instapaper"},
		identifier: "instapaper.add",
		parameters: []parameterDefinition{
			{name: "url", key: "WFInputURL", validType: String},
			{name: "folder", key: "WFInstapaperFolder", validType: String, optional: true},
		},
		outputType: Variable,
		check:      checkReadingPublishingArguments,
	}
}

func newPostToTumblrAction() *actionDefinition {
	enumerations["tumblrPostState"] = []string{"Post Now", "Add to Queue", "Save as Draft", "Post Privately"}
	return &actionDefinition{
		doc:        selfDoc{title: "Post to Tumblr", description: "Publishes a native content reference to Tumblr and returns its native URL. Optional fields stay absent; blog and postType are opaque text or native references. Inactive title, source, caption and description fields are retained. Literal composeInApp:true is outside this API's observed macOS contract because that host changes it to false; the exact native import path preserves platform-specific wire. This restriction does not assert iOS invalidity. Requires Tumblr access in Shortcuts.", category: "sharing", subcategory: "Tumblr"},
		identifier: "tumblr.post",
		parameters: []parameterDefinition{
			{name: "content", key: "WFInput", validType: Variable},
			{name: "composeInApp", key: "WFComposeInApp", validType: Bool, optional: true},
			{name: "blog", key: "WFBlogName", validType: String, optional: true},
			{name: "postType", key: "WFPostType", validType: String, optional: true},
			{name: "state", key: "WFPostState", validType: String, enum: "tumblrPostState", optional: true},
			{name: "title", key: "WFPostTitle", validType: String, optional: true},
			{name: "source", key: "WFPostSource", validType: String, optional: true},
			{name: "caption", key: "WFPostCaption", validType: String, optional: true},
			{name: "tags", key: "WFPostTags", validType: String, optional: true},
			{name: "description", key: "WFPostDescription", validType: String, optional: true},
		},
		outputType: Variable,
		check:      checkReadingPublishingArguments,
	}
}

// Only these five observed action/key pairs use a native attachment envelope.
// Ordinary URL/title/caption text retains the original token-string encoder.
func isReadingPublishingStringStateParameter(identifier, key string) bool {
	switch identifier {
	case "is.workflow.actions.instapaper.get", "is.workflow.actions.instapaper.add":
		return key == "WFInstapaperFolder"
	case "is.workflow.actions.tumblr.post":
		return key == "WFBlogName" || key == "WFPostType" || key == "WFPostState"
	default:
		return false
	}
}

func checkReadingPublishingReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	if getFullActionIdentifier() != "is.workflow.actions.tumblr.post" || parameter.key != "WFInput" {
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Tumblr content requires a native content reference, not a literal value.")
	}
}

func checkReadingPublishingArguments(args []actionArgument, definition *actionDefinition) {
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
		if identifier == "is.workflow.actions.tumblr.post" && parameter.key == "WFInput" {
			if arg.valueType != Variable && arg.valueType != Action {
				parserError("Tumblr content requires a native content reference, not a literal value.")
			}
			switch kind {
			case "CurrentApp", "Clipboard", "Variable", "DeviceDetails", "TriggerOutput", "ExtensionInput", "ActionOutput", "CurrentDate":
			default:
				parserError("Tumblr content does not support the native reference kind '" + kind + "'.")
			}
			continue
		}
		if isReadingPublishingStringStateParameter(identifier, parameter.key) || parameter.key == "WFBookmarkCount" || parameter.key == "WFComposeInApp" {
			if kind != "" {
				switch kind {
				case "Ask", "ActionOutput", "Variable", "TriggerOutput", "ExtensionInput":
				default:
					parserError("argument '" + parameter.name + "' does not support the native reference kind '" + kind + "'.")
				}
				continue
			}
			switch parameter.key {
			case "WFBookmarkCount":
				// Actual native states retain zero, negative and fractional values. Do
				// not invent stepper limits or silently inject Apple's default count.
				switch arg.valueType {
				case Integer, Float, Expression:
				default:
					parserError("Instapaper count requires a number or native reference.")
				}
			case "WFComposeInApp":
				if arg.valueType != Bool {
					parserError("Tumblr composeInApp requires a Boolean or native reference.")
				}
				if value, ok := arg.value.(bool); ok && value {
					parserError("Tumblr composeInApp:true is outside this API's observed macOS contract; native import preserves platform-specific values.")
				}
			default:
				value, ok := arg.value.(string)
				if !ok || (arg.valueType != String && arg.valueType != RawString) || (arg.valueType == String && checkInlineVarRegex.MatchString(value)) {
					parserError("argument '" + parameter.name + "' requires literal text or a native reference, not text interpolation.")
				}
			}
		}
	}
}
