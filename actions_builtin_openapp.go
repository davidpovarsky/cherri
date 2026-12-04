package main

// Native WFOpenAppAction metadata declares these exact windowing case IDs.
// Register them through the existing enum authority; keep Apple's default in
// the native action by omitting a compiler default for this optional field.
func openAppWindowingFormatParameter() parameterDefinition {
	enumerations["openAppWindowingFormat"] = []string{
		"Full Screen", "Left", "Right", "Top", "Bottom",
		"Top Leading", "Top Trailing", "Bottom Leading", "Bottom Trailing",
		"Left Third", "Middle Third", "Right Third",
	}
	return parameterDefinition{
		name: "windowingFormat", key: "WFWindowingFormat",
		validType: String, enum: "openAppWindowingFormat", optional: true,
	}
}

// makeOpenAppParameters preserves the ordinary argument encoder, then gives
// this native enum its direct reference carrier. The original app-selection
// callback is still called once by getActionParameters before this map is merged.
func makeOpenAppParameters(args []actionArgument) map[string]any {
	params := make(map[string]any)
	makeActionParams(args, params)
	if len(args) > 2 && args[2].valueType == Variable {
		params["WFWindowingFormat"] = paramValue(args[2], Variable)
	}
	return params
}
