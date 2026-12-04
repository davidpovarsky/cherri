package main

import "slices"

// The Books collection/view targets use WFLinkActionDynamicOptionsParameterDefinition,
// not the plain enumeration state used by the other observed App Intents. Only
// literal native option IDs are supported until dynamic-variable states have
// an independent native observation. See testdata/apple-app-intents-native.
func appleBooksDynamicTargetParams(args []actionArgument) map[string]any {
	if len(args) == 0 {
		return nil
	}
	value, ok := args[0].value.(string)
	if (args[0].valueType != String && args[0].valueType != RawString) || !ok {
		// Generic Ask handling intentionally precedes the literal check.
		// Reject it here without changing Ask behavior for any other action.
		parserError("Books targets currently require a literal native option identifier.")
		return nil
	}
	return map[string]any{
		"target": map[string]any{"value": value, "identifier": value},
	}
}

// Only the two independently observed Books option shapes are accepted here.
// Unknown native keys, type changes and case IDs retain the original fallback.
func appleBooksDynamicTargetSourceValue(identifier string, value any) (string, bool) {
	var enum string
	switch identifier {
	case "com.apple.iBooksX.OpenDefaultCollectionIntent":
		enum = "appleBooksCollection"
	case "com.apple.iBooksX.OpenTabBarItemIntent":
		enum = "appleBooksView"
	default:
		return "", false
	}
	target, ok := value.(map[string]any)
	if !ok || len(target) != 2 {
		return "", false
	}
	option, ok := target["identifier"].(string)
	if !ok || target["value"] != option || !slices.Contains(getEnum(enum), option) {
		return "", false
	}
	return option, true
}

func isAppleBooksDynamicTargetState(identifier, key string, value any) bool {
	if key != "target" {
		return false
	}
	_, ok := appleBooksDynamicTargetSourceValue(identifier, value)
	return ok
}

func decompAppleBooksDynamicTarget(action *ShortcutAction) []string {
	option, ok := appleBooksDynamicTargetSourceValue(action.WFWorkflowActionIdentifier, action.WFWorkflowActionParameters["target"])
	if !ok {
		return nil
	}
	return []string{decompValue(option)}
}
