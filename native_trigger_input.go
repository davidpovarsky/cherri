package main

import "github.com/electrikmilk/cherri/internal/language/schema"

func init() {
	for _, input := range schema.NativeTriggerInputs() {
		globals[input.Name] = varValue{
			variableType: "TriggerOutput",
			valueType:    Variable,
			value:        input.Name,
		}
	}
}

func nativeTriggerInputIdentifier(name string) string {
	var input, found = schema.LookupNativeTriggerInput(name)
	if found {
		return input.Identifier
	}
	return ""
}

// Extra native fields cannot be silently discarded by natural decompilation.
func nativeTriggerInputName(value map[string]any) (string, bool) {
	if value["Type"] != "TriggerOutput" {
		return "", false
	}
	for key := range value {
		switch key {
		case "Type", "TriggerIdentifier", "Aggrandizements":
		default:
			return "", false
		}
	}
	var identifier, valid = value["TriggerIdentifier"].(string)
	if !valid {
		return "", false
	}
	return schema.NativeTriggerInputName(identifier)
}

func isUnrepresentableTriggerInput(value map[string]any) bool {
	if value["Type"] != "TriggerOutput" {
		return false
	}
	var name, supported = nativeTriggerInputName(value)
	if !supported {
		return true
	}
	var raw, present = value["Aggrandizements"]
	if !present {
		return false
	}
	var aggrs, valid = raw.([]any)
	if !valid {
		return true
	}
	for _, rawAggr := range aggrs {
		var aggr, valid = rawAggr.(map[string]any)
		if !valid || len(aggr) != 2 {
			return true
		}
		var field string
		switch aggr["Type"] {
		case "WFPropertyVariableAggrandizement":
			field = "PropertyName"
		case "WFCoercionVariableAggrandizement":
			field = "CoercionItemClass"
		case "WFDictionaryValueVariableAggrandizement":
			field = "DictionaryKey"
		default:
			return true
		}
		if text, valid := aggr[field].(string); !valid || text == "" {
			return true
		}
	}
	// Reuse the shared natural reference grammar, including ordering and
	// coercion rules; opaque native extensions stay on the compatibility path.
	var context semanticImportContext
	var _, _, fallback, representable = context.applyAggrandizementSuffixes(name, name, aggrs, false, "TriggerOutput")
	return fallback || !representable
}
