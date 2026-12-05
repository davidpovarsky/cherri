/*
 * Copyright (c) Cherri
 */

package main

// These are Apple's bundled service actions. In particular, Imgur's app
// attribution is not an App Intent descriptor. Optional fields intentionally
// have no Cherri defaults: existing shortcuts retain the native field absence.
func newCreateDropboxFolderAction() *actionDefinition {
	return &actionDefinition{
		doc: selfDoc{
			title:       "Create Dropbox Folder",
			description: "Creates a Dropbox folder at path, such as /Photos/Adventure/. Uses Apple's bundled Dropbox action and requires Dropbox access in Shortcuts. Availability depends on the Shortcuts host; no output type is advertised by the native definition.",
			category:    "documents",
			subcategory: "Dropbox",
		},
		identifier: "dropbox.createfolder",
		parameters: []parameterDefinition{
			{name: "path", key: "WFFilePath", validType: String},
		},
		check: checkBundledSharingArguments,
	}
}

func newUploadToImgurAction() *actionDefinition {
	enumerations["imgurAlbumLayout"] = []string{"Blog", "Grid", "Horizontal", "Vertical"}
	enumerations["imgurAlbumPrivacy"] = []string{"Public", "Hidden", "Secret"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Upload to Imgur",
			description: "Uploads images to Imgur and returns their URLs. directLink applies to individual images; albumLayout and albumPrivacy apply when createAlbum is true. Omitted options stay absent, preserving Apple's defaults (anonymous on, album off, Blog layout and Hidden privacy). Requires Imgur and network access in Shortcuts.",
			category:    "sharing",
			subcategory: "Imgur",
		},
		identifier: "imgur.upload",
		parameters: []parameterDefinition{
			{name: "images", key: "WFInput", validType: Variable},
			{name: "anonymous", key: "WFImgurAnonymous", validType: Bool, optional: true},
			{name: "directLink", key: "WFImgurDirectLink", validType: Bool, optional: true},
			{name: "createAlbum", key: "WFImgurAlbum", validType: Bool, optional: true},
			{name: "albumLayout", key: "WFImgurAlbumLayout", validType: String, enum: "imgurAlbumLayout", optional: true},
			{name: "albumPrivacy", key: "WFImgurAlbumPrivacy", validType: String, enum: "imgurAlbumPrivacy", optional: true},
			{name: "title", key: "WFImgurTitle", validType: String, optional: true},
			{name: "description", key: "WFImgurDescription", validType: String, optional: true},
		},
		outputType: Variable,
		check:      checkBundledSharingArguments,
	}
}

// Required nil arguments otherwise pass the original argument-count check.
// Leave dynamic values intact for the original parameter codecs. WFInput's
// native variable picker explicitly excludes Ask; text parameters allow it.
func checkBundledSharingArguments(args []actionArgument, definition *actionDefinition) {
	for i, arg := range args {
		if i >= len(definition.parameters) {
			continue
		}
		param := definition.parameters[i]
		if !param.optional && (arg.valueType == Nil || arg.value == nil) {
			parserError("argument '" + param.name + "' is required and cannot be nil.")
			return
		}
		if param.name == "images" && arg.valueType == Variable && isBundledSharingAsk(arg) {
			parserError("uploadToImgur images requires an image variable; Ask is not supported.")
			return
		}
	}
}

// Both frontends retain variable identity in varValue, not in the argument value itself.
func isBundledSharingAsk(arg actionArgument) bool {
	value, ok := arg.value.(varValue)
	if !ok {
		return false
	}
	if value.descriptor != nil {
		return value.descriptor.Kind == "Ask"
	}
	return value.value == Ask
}

// This allowlist is shared by authoring and import. No other action or text
// parameter changes its carrier based only on the presence of an enum.
func isImgurEnumParameter(identifier, key string) bool {
	return identifier == "is.workflow.actions.imgur.upload" &&
		(key == "WFImgurAlbumLayout" || key == "WFImgurAlbumPrivacy")
}
