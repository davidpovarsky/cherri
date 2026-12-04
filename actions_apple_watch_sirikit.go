package main

// This family is legacy SiriKit, not a modern App Intent. Exact registered
// identifiers, string enum states and iOS source definitions are retained in
// testdata/apple-app-intents-native/sirikit. Register the enums beside the
// canonical definitions before compiler baselines are captured.
func newAppleWatchSiriKitAction(intent, title, description string, withOperation bool) *actionDefinition {
	enumerations["appleWatchSettingOperation"] = []string{"set", "toggle"}
	enumerations["appleWatchSettingState"] = []string{"off", "on"}
	parameters := []parameterDefinition{
		{name: "lights", key: "state", validType: String, enum: "appleWatchSettingState", literal: true},
	}
	if withOperation {
		parameters = []parameterDefinition{
			{name: "operation", key: "operation", validType: String, enum: "appleWatchSettingOperation", literal: true},
			{name: "state", key: "state", validType: String, enum: "appleWatchSettingState", literal: true, optional: true},
		}
	}
	parameters = append(parameters, parameterDefinition{
		name: "showWhenRun", key: "ShowWhenRun", validType: Bool, optional: true,
	})
	return &actionDefinition{
		doc: selfDoc{
			title:       title,
			description: description,
			category:    "device",
			subcategory: "Apple Watch",
		},
		appIdentifier: "com.apple.NanoSettings",
		identifier:    intent,
		// This is a conservative authoring qualification from the retained
		// iOS source, not a claim of universal macOS incompatibility. No
		// per-action minimum version was present in the source metadata.
		nonMacOnly:       true,
		parameters:       parameters,
		check:            checkAppleWatchSiriKitArguments,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	}
}

// Native enum metadata advertises Ask, but its wire state was not qualified
// by the retained shortcut witnesses. Keep the supported named-authoring
// subset literal-only without changing the generic Ask or parameter codecs.
// Legacy named imports use RawString before canonical normalization.
func checkAppleWatchSiriKitArguments(args []actionArgument, definition *actionDefinition) {
	for i, arg := range args {
		if i < len(definition.parameters) && !definition.parameters[i].optional &&
			(arg.valueType == Nil || arg.value == nil) {
			parserError("Apple Watch SiriKit argument '" + definition.parameters[i].name + "' is required and cannot be nil.")
			return
		}
		if i >= len(definition.parameters) || definition.parameters[i].enum == "" ||
			arg.valueType == Nil || arg.value == nil {
			continue
		}
		if _, ok := arg.value.(string); !ok || (arg.valueType != String && arg.valueType != RawString) {
			parserError("Apple Watch SiriKit settings require literal native enum values; variables and Ask are not supported.")
			return
		}
	}
	// The original SiriKit state relationship is operation == set.
	// An omitted state remains omitted, including an explicit nil hole.
	if len(args) > 1 && definition.parameters[0].key == "operation" &&
		args[0].value == "toggle" && args[1].valueType != Nil && args[1].value != nil {
		parserError("Apple Watch SiriKit state is only accepted with operation 'set'; omit it for 'toggle'.")
	}
}
