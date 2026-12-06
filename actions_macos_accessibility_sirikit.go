package main

// These are the exact macOS UniversalAccess SiriKit actions retained in the
// native metadata fixture. They are not modern App Intents. In particular,
// the native Shortcuts state is Boolean even though the intent definition
// declares an integer-backed on/off enum.
func newMacOSAccessibilitySiriKitAction(intent, title string) *actionDefinition {
	enumerations["macAccessibilityOperation"] = []string{"turn", "toggle"}
	return &actionDefinition{
		doc: selfDoc{
			title:       title + " (Mac)",
			description: "Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.",
			category:    "device",
			subcategory: "Accessibility",
		},
		appIdentifier: "com.apple.UniversalAccess.UASettingsShortcuts",
		identifier:    intent,
		// macOS is the qualified authoring target. No per-action minimum version
		// or universal iOS incompatibility is inferred from this observed source.
		macOnly: true,
		parameters: []parameterDefinition{
			{name: "operation", key: "operation", validType: String, enum: "macAccessibilityOperation", literal: true},
			{name: "state", key: "state", validType: Bool, optional: true},
			{name: "showWhenRun", key: "ShowWhenRun", validType: Bool, optional: true},
		},
		check:            checkMacOSAccessibilitySiriKitArguments,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	}
}

func checkMacOSAccessibilitySiriKitArguments(args []actionArgument, _ *actionDefinition) {
	if len(args) == 0 {
		return
	} // The original required-argument gate reports this.
	operation := args[0]
	if operation.valueType == Nil || operation.value == nil {
		parserError("macOS accessibility argument 'operation' is required and cannot be nil.")
		return
	}
	if _, ok := operation.value.(string); !ok || (operation.valueType != String && operation.valueType != RawString) {
		parserError("macOS accessibility operation requires a literal native enum value; variables and Ask are not supported.")
		return
	}
	// The original state relationship is operation == turn. A false state is
	// still an explicitly authored state; nil and absence remain omitted.
	if len(args) > 1 && operation.value == "toggle" && args[1].valueType != Nil && args[1].value != nil {
		parserError("macOS accessibility state is only accepted with operation 'turn'; omit it for 'toggle'.")
	}
}
