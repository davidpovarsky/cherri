/*
 * Copyright (c) Cherri
 */

package main

// These are Apple's bundled Dropbox actions, not Dropbox App Intents. Keep
// native defaults out of defaultValue: absence is meaningful when importing
// an existing shortcut, and Apple supplies defaults for newly authored calls.
func newGetDropboxFileAction() *actionDefinition {
	return &actionDefinition{
		doc: selfDoc{
			title:       "Get Dropbox File",
			description: "Gets files from Dropbox. Set showDocumentPicker to false and supply path to retrieve a file directly. Select Multiple applies to the picker; Error If Not Found applies to a path. Omitted fields stay absent; Apple's defaults are picker on, multiple selection off, and error if not found on. Requires a Dropbox account configured in Shortcuts.",
			category:    "documents",
			subcategory: "Dropbox",
		},
		identifier: "dropbox.open",
		parameters: []parameterDefinition{
			{name: "showDocumentPicker", key: "WFShowFilePicker", validType: Bool, optional: true},
			{name: "selectMultiple", key: "SelectMultiple", validType: Bool, optional: true},
			{name: "path", key: "WFGetFilePath", validType: String, optional: true},
			{name: "initialPath", key: "WFGetFileInitialDirectoryPath", validType: String, optional: true},
			{name: "errorIfNotFound", key: "WFFileErrorIfNotFound", validType: Bool, optional: true},
		},
		outputType: Variable,
	}
}

func newAppendToDropboxFileAction() *actionDefinition {
	enumerations["dropboxFileWriteMode"] = []string{"Append", "Prepend"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Append to Dropbox Text File",
			description: "Adds text to a Dropbox file and returns the file. Mode accepts Append or Prepend. Omitting mode or newLine leaves the native defaults Append and true to Apple. If the file does not exist, Apple creates it. Requires a Dropbox account configured in Shortcuts.",
			category:    "documents",
			subcategory: "Dropbox",
		},
		identifier: "dropbox.appendfile",
		parameters: []parameterDefinition{
			{name: "path", key: "WFFilePath", validType: String},
			{name: "text", key: "WFInput", validType: String},
			{name: "mode", key: "WFAppendFileWriteMode", validType: String, enum: "dropboxFileWriteMode", optional: true},
			{name: "newLine", key: "WFAppendOnNewLine", validType: Bool, optional: true},
		},
		outputType: Variable,
		check:      checkDropboxAppendArguments,
	}
}

// Generic requiredness checks argument count. Reject explicit nil only for
// this action's required path/text; optional nil still means field omission.
// Do not resolve or replace dynamic references here: the original text codec
// owns their native token-string representation.
func checkDropboxAppendArguments(args []actionArgument, definition *actionDefinition) {
	for i, arg := range args {
		if i < len(definition.parameters) && !definition.parameters[i].optional &&
			(arg.valueType == Nil || arg.value == nil) {
			parserError("appendToDropboxFile argument '" + definition.parameters[i].name + "' is required and cannot be nil.")
			return
		}
	}
}
