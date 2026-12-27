package main

import (
	"maps"
	"strings"

	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

// convertNumericConditions gives every numeric condition a value that Apple
// reads as a number. Without the conversion, "x != 4" is true for x = 4 when x
// came through Get Variable, and "x > 4" stops the Shortcut. An action that the
// author wrote natively, or a value already converted, stays as it is.
func convertNumericConditions(actions []ShortcutAction, native func(int) bool) {
	var types = shortcutdebug.FindNumberTypes(typedActions(actions), readNumberReference)
	for index := range actions {
		var action = &actions[index]
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" || native(index) {
			continue
		}
		if converted, changed := convertNumericCondition(types, action.WFWorkflowActionParameters); changed {
			// Keep the top-level map identity used by statementLines. Conversion
			// only replaces existing fields and still copies the nested tokens.
			maps.Copy(action.WFWorkflowActionParameters, converted.(map[string]any))
		}
	}
}

// nativeCondition says that the author gave the exact native form.
func nativeCondition(actions []ShortcutAction, exact map[int]bool, index int) bool {
	var _, given = exact[index]
	return (given || actions[index].rawNativeEnvelope != nil || actions[index].requireNumberOpaque) &&
		!readsMacroValue(actions[index].WFWorkflowActionParameters["WFInput"])
}

// readsMacroValue recognizes the macros' own values. They use native references
// too, and no author wrote those. Without it, paginateSelect reads no page.
func readsMacroValue(raw any) bool {
	var token any
	switch input := raw.(type) {
	case WFInputVariable:
		token = input.Variable
	case map[string]any:
		token = input["Variable"]
	}
	switch token := token.(type) {
	case WFTextTokenAttachment:
		return strings.HasPrefix(token.Value.OutputName+token.Value.VariableName, "__cherri_")
	case map[string]any:
		var body, _ = token["Value"].(map[string]any)
		var output, _ = body["OutputName"].(string)
		var variable, _ = body["VariableName"].(string)
		return strings.HasPrefix(output+variable, "__cherri_")
	}
	return false
}

func typedActions(actions []ShortcutAction) []shortcutdebug.TypedAction {
	var typed = make([]shortcutdebug.TypedAction, len(actions))
	for index, action := range actions {
		typed[index] = shortcutdebug.TypedAction{
			Name:   strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions."),
			Params: action.WFWorkflowActionParameters,
		}
		if typed[index].Name == "list" {
			typed[index].Items = listRows(action.WFWorkflowActionParameters["WFItems"])
		}
	}
	return typed
}

func listRows(raw any) (rows []any) {
	switch items := raw.(type) {
	case []WFDictionaryFieldValueItem:
		for _, item := range items {
			rows = append(rows, item.WFValue)
		}
	case WFArrayValue:
		return listRows(items.Value)
	case []string:
		for _, item := range items {
			rows = append(rows, item)
		}
	case []any:
		for _, item := range items {
			if row, isRow := item.(map[string]any); isRow && row["WFValue"] != nil {
				item = row["WFValue"]
			} else if row, isRow := item.(WFDictionaryFieldValueItem); isRow {
				item = row.WFValue
			}
			rows = append(rows, item)
		}
	}
	return rows
}

func readNumberReference(raw any) (reference shortcutdebug.NumberReference, ok bool) {
	switch token := raw.(type) {
	case WFTextTokenAttachment:
		reference = numberReference(token.Value.Type, token.Value.VariableName, token.Value.OutputUUID)
		if count := len(token.Value.Aggrandizements); count > 0 {
			var last = token.Value.Aggrandizements[count-1]
			reference.Last = conversionName(last.Type, last.CoercionItemClass)
		}
		return reference, token.Value.Type != ""
	case *WFTextTokenAttachment:
		if token != nil {
			return readNumberReference(*token)
		}
	case map[string]any:
		if token["WFSerializationType"] != "WFTextTokenAttachment" {
			return reference, false
		}
		if value, isValue := token["Value"].(Value); isValue {
			return readNumberReference(WFTextTokenAttachment{Value: value})
		}
		var body, _ = token["Value"].(map[string]any)
		var kind, _ = body["Type"].(string)
		var variable, _ = body["VariableName"].(string)
		var output, _ = body["OutputUUID"].(string)
		reference = numberReference(kind, variable, output)
		switch list := body["Aggrandizements"].(type) {
		case []Aggrandizement:
			if len(list) > 0 {
				reference.Last = conversionName(list[len(list)-1].Type, list[len(list)-1].CoercionItemClass)
			}
		case []any:
			if len(list) > 0 {
				var last, _ = list[len(list)-1].(map[string]any)
				var name, _ = last["Type"].(string)
				var class, _ = last["CoercionItemClass"].(string)
				reference.Last = conversionName(name, class)
			}
		case []map[string]any:
			if len(list) > 0 {
				var name, _ = list[len(list)-1]["Type"].(string)
				var class, _ = list[len(list)-1]["CoercionItemClass"].(string)
				reference.Last = conversionName(name, class)
			}
		}
		return reference, kind != ""
	}
	return reference, false
}

func numberReference(kind, variable, output string) shortcutdebug.NumberReference {
	switch kind {
	case "Variable":
		return shortcutdebug.NumberReference{Variable: true, Name: variable}
	case "ActionOutput":
		return shortcutdebug.NumberReference{Name: output}
	}
	return shortcutdebug.NumberReference{Special: kind}
}

func conversionName(kind, class string) string {
	switch kind {
	case "WFCoercionVariableAggrandizement":
		return class
	case "WFDictionaryValueVariableAggrandizement":
		return "key"
	}
	return "property"
}

// convertNumericCondition copies what it changes, because the same parameters
// can belong to more than one action.
func convertNumericCondition(types *shortcutdebug.NumberTypes, raw any) (any, bool) {
	switch value := raw.(type) {
	case map[string]any:
		var copied = make(map[string]any, len(value))
		for key, item := range value {
			copied[key] = item
		}
		var changed bool
		if value["WFNumberValue"] != nil && value["WFConditionalActionString"] == nil && value["WFDate"] == nil {
			copied["WFInput"], changed = convertNumericInput(types, value["WFInput"])
		}
		for _, key := range []string{"WFConditions", "Value", "WFActionParameterFilterTemplates"} {
			if child, found := convertNumericCondition(types, value[key]); found {
				copied[key], changed = child, true
			}
		}
		if changed {
			return copied, true
		}
	case []any:
		var copied = append([]any(nil), value...)
		var changed bool
		for index, item := range value {
			if child, found := convertNumericCondition(types, item); found {
				copied[index], changed = child, true
			}
		}
		if changed {
			return copied, true
		}
	case WFContentPredicateTableTemplate:
		if child, found := convertNumericCondition(types, value.Value); found {
			value.Value = child.(WFConditionValue)
			return value, true
		}
	case WFConditionValue:
		var copied = append([]WFConditionParam(nil), value.WFActionParameterFilterTemplates...)
		var changed bool
		for index, row := range copied {
			if row.WFNumberValue == nil || row.WFConditionalActionString != nil || row.WFDate != nil {
				continue
			}
			if input, found := convertNumericInput(types, row.WFInput); found {
				copied[index].WFInput, changed = input.(WFInputVariable), true
			}
		}
		if changed {
			value.WFActionParameterFilterTemplates = copied
			return value, true
		}
	}
	return raw, false
}

func convertNumericInput(types *shortcutdebug.NumberTypes, raw any) (any, bool) {
	switch input := raw.(type) {
	case WFInputVariable:
		if types.LosesNumber(input.Variable) {
			input.Variable = convertToNumber(input.Variable).(WFTextTokenAttachment)
			return input, true
		}
	case map[string]any:
		if input["Type"] == "Variable" && types.LosesNumber(input["Variable"]) {
			return map[string]any{"Type": "Variable", "Variable": convertToNumber(input["Variable"])}, true
		}
	}
	return raw, false
}

func convertToNumber(raw any) any {
	var number = Aggrandizement{Type: "WFCoercionVariableAggrandizement", CoercionItemClass: "WFNumberContentItem"}
	switch token := raw.(type) {
	case WFTextTokenAttachment:
		token.Value.Aggrandizements = append(append([]Aggrandizement(nil), token.Value.Aggrandizements...), number)
		return token
	case *WFTextTokenAttachment:
		var copied = convertToNumber(*token).(WFTextTokenAttachment)
		return &copied
	case map[string]any:
		var copied = map[string]any{"WFSerializationType": token["WFSerializationType"]}
		if value, isValue := token["Value"].(Value); isValue {
			copied["Value"] = convertToNumber(WFTextTokenAttachment{Value: value}).(WFTextTokenAttachment).Value
			return copied
		}
		var body = map[string]any{}
		for key, item := range token["Value"].(map[string]any) {
			body[key] = item
		}
		var native = map[string]any{"Type": number.Type, "CoercionItemClass": number.CoercionItemClass}
		switch list := body["Aggrandizements"].(type) {
		case []Aggrandizement:
			body["Aggrandizements"] = append(append([]Aggrandizement(nil), list...), number)
		case []map[string]any:
			body["Aggrandizements"] = append(append([]map[string]any(nil), list...), native)
		case []any:
			body["Aggrandizements"] = append(append([]any(nil), list...), native)
		default:
			body["Aggrandizements"] = []any{native}
		}
		copied["Value"] = body
		return copied
	}
	return raw
}
