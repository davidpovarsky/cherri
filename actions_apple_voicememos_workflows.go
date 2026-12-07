package main

// These four public Voice Memos workflows are grounded in the retained installed
// extract.actionsdata, ToolKit registrations, and original native parameter
// states. They extend the existing Voice Memos family without changing its six
// previous definitions or querying user recordings.
type appleVoiceMemosWorkflowSpec struct {
	title, description, parameterName, parameterKey, profile string
	unavailableOnWatchOS                                     bool
}

var appleVoiceMemosWorkflowDefinitions = map[string]appleVoiceMemosWorkflowSpec{
	"DeleteFolder": {
		title: "Delete Voice Memos Folders", description: "Deletes the supplied Voice Memos folders.",
		parameterName: "folders", parameterKey: "entities", profile: "arrayEntity", unavailableOnWatchOS: true,
	},
	"DeleteRecording": {
		title: "Delete Voice Memos", description: "Deletes the supplied Voice Memos recordings.",
		parameterName: "recordings", parameterKey: "entities", profile: "arrayEntity",
	},
	"OpenFolder": {
		title: "Open Voice Memos Folder", description: "Opens the supplied folder in Voice Memos.",
		parameterName: "folder", parameterKey: "target", profile: "entity", unavailableOnWatchOS: true,
	},
	"SelectRecording": {
		title: "Select Voice Memo", description: "Opens the supplied recording in Voice Memos.",
		parameterName: "recording", parameterKey: "target", profile: "entity", unavailableOnWatchOS: true,
	},
}

func newAppleVoiceMemosWorkflowAction(intent string) *actionDefinition {
	spec, found := appleVoiceMemosWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Voice Memos intent: " + intent)
	}
	kind := Variable
	description := spec.description + " Requires an existing native entity reference."
	if spec.profile == "arrayEntity" {
		kind = Arr
		description = spec.description + " Accepts a native collection reference or an explicit empty array."
	}
	if spec.unavailableOnWatchOS {
		description += " Unavailable on watchOS."
	}
	return &actionDefinition{
		builtin:       true,
		doc:           selfDoc{title: spec.title, description: description, category: "media", subcategory: "Voice Memos"},
		appIdentifier: "com.apple.VoiceMemos", identifier: intent,
		overrideIdentifier: "com.apple.VoiceMemos." + intent,
		appIntent:          appleAppIntent("Voice Memos", "com.apple.VoiceMemos", intent),
		parameters:         []parameterDefinition{{name: spec.parameterName, key: spec.parameterKey, validType: kind}},
		appendParamsFunc:   func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:        []string{"UUID"},
		check:              checkAppleVoiceMemosWorkflowArguments,
	}
}

func appleVoiceMemosWorkflowParameterProfile(identifier, key string) string {
	for intent, spec := range appleVoiceMemosWorkflowDefinitions {
		if identifier == "com.apple.VoiceMemos."+intent && key == spec.parameterKey {
			return spec.profile
		}
	}
	return ""
}

// Run before Legacy's ordinary variable/type promotion. Text, numeric values,
// dictionaries and fabricated entity arrays are not native picker values.
func checkAppleVoiceMemosWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	profile := appleVoiceMemosWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
	if profile == "" || (profile == "arrayEntity" && appleMapsEmptyArray(argument)) {
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Voice Memos argument '" + parameter.name + "' requires a native reference; only collections also accept an explicit empty array.")
	}
}

func checkAppleVoiceMemosWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		parameter := definition.parameters[i]
		profile := appleVoiceMemosWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			parserError("Voice Memos argument '" + parameter.name + "' is required and cannot be nil.")
		}
		if profile == "arrayEntity" && appleMapsEmptyArray(argument) {
			continue
		}
		switch trelloArgumentReferenceKind(argument) {
		case "ActionOutput", "ExtensionInput", "Variable":
			continue
		default:
			parserError("Voice Memos argument '" + parameter.name + "' requires a qualified native reference; folders and recordings are not synthesized.")
		}
	}
}
