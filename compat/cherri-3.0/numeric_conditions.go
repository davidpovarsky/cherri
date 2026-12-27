package main

import (
	"fmt"
	"os"
	"strings"
)

// Apply the same input conversions as the current compiler.
func convertNumericConditions(actions []ShortcutAction) {
	var types = FindNumberTypes(typedActions(actions), readNumberReference)
	for index := range actions {
		var action = &actions[index]
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" {
			continue
		}
		params := action.WFWorkflowActionParameters
		warn := func(message string) {
			fmt.Fprintf(os.Stderr, "Warning [W_TEXT_NUMBER]: If (action %d): %s\n", index+1, message)
		}
		if converted, changed := convertComparisonCondition(types, params, warn); changed {
			params = converted.(map[string]any)
			action.WFWorkflowActionParameters = params
		}
		check := func(input any, code int, date, other bool) {
			if warning := types.PredicateWarning(input, code, date, other); warning != "" {
				fmt.Fprintf(os.Stderr, "Warning [W_CONDITION_INPUT]: If (action %d): %s\n", index+1, warning)
			}
		}
		if input, ok := params["WFInput"].(WFInputVariable); ok {
			code, _ := params["WFCondition"].(int)
			check(input.Variable, code, params["WFDate"] != nil || params["WFDuration"] != nil,
				params["WFNumberValue"] != nil || params["WFConditionalActionString"] != nil)
		}
		if table, ok := params["WFConditions"].(WFContentPredicateTableTemplate); ok {
			for _, row := range table.Value.WFActionParameterFilterTemplates {
				check(row.WFInput.Variable, row.WFCondition, row.WFDate != nil || row.WFDuration != nil,
					row.WFNumberValue != nil || row.WFConditionalActionString != nil)
			}
		}
	}
}

func typedActions(actions []ShortcutAction) []TypedAction {
	var typed = make([]TypedAction, len(actions))
	for index, action := range actions {
		typed[index] = TypedAction{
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

func readNumberReference(raw any) (reference NumberReference, ok bool) {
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

func numberReference(kind, variable, output string) NumberReference {
	switch kind {
	case "Variable":
		return NumberReference{Variable: true, Name: variable}
	case "ActionOutput":
		return NumberReference{Name: output}
	}
	return NumberReference{Special: kind}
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

// convertComparisonCondition copies what it changes, because the same parameters
// can belong to more than one action.
func convertComparisonCondition(types *NumberTypes, raw any, warn func(string)) (any, bool) {
	switch value := raw.(type) {
	case map[string]any:
		var copied = make(map[string]any, len(value))
		for key, item := range value {
			copied[key] = item
		}
		var changed bool
		if value["WFInput"] != nil && value["WFCondition"] != nil {
			copied["WFInput"], changed = convertComparisonInput(types, value["WFInput"], value["WFCondition"], value["WFNumberValue"], value["WFConditionalActionString"], value["WFDate"] != nil || value["WFDuration"] != nil, value["WFEnumeration"] != nil, warn)
		}
		for _, key := range []string{"WFConditions", "Value", "WFActionParameterFilterTemplates"} {
			if child, found := convertComparisonCondition(types, value[key], warn); found {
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
			if child, found := convertComparisonCondition(types, item, warn); found {
				copied[index], changed = child, true
			}
		}
		if changed {
			return copied, true
		}
	case WFContentPredicateTableTemplate:
		if child, found := convertComparisonCondition(types, value.Value, warn); found {
			value.Value = child.(WFConditionValue)
			return value, true
		}
	case WFConditionValue:
		var copied = append([]WFConditionParam(nil), value.WFActionParameterFilterTemplates...)
		var changed bool
		for index, row := range copied {

			if input, found := convertComparisonInput(types, row.WFInput, row.WFCondition, row.WFNumberValue, row.WFConditionalActionString, row.WFDate != nil || row.WFDuration != nil, false, warn); found {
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

func convertComparisonInput(types *NumberTypes, raw, code, number, text any, date, enum bool, warn func(string)) (any, bool) {
	class := func(token any) string {
		if date || number == nil && text == nil {
			return types.PredicateClass(token, code, date, number != nil || text != nil || enum)
		}
		switch {
		case number != nil && text == nil && types.LosesNumber(token):
			if message := types.NumberWarning(token); message != "" {
				warn(message)
			}
			return "WFNumberContentItem"
		case text != nil && number == nil && types.NeedsText(token, code):
			return "WFStringContentItem"
		}
		return ""
	}
	switch input := raw.(type) {
	case WFInputVariable:
		if target := class(input.Variable); target != "" {
			input.Variable = coerceComparisonInput(input.Variable, target).(WFTextTokenAttachment)
			return input, true
		}
	case map[string]any:
		if input["Type"] == "Variable" {
			if target := class(input["Variable"]); target != "" {
				return map[string]any{"Type": "Variable", "Variable": coerceComparisonInput(input["Variable"], target)}, true
			}
		}
	}
	return raw, false
}

func coerceComparisonInput(raw any, class string) any {
	var cast = Aggrandizement{Type: "WFCoercionVariableAggrandizement", CoercionItemClass: class}
	switch token := raw.(type) {
	case WFTextTokenAttachment:
		token.Value.Aggrandizements = append(append([]Aggrandizement(nil), token.Value.Aggrandizements...), cast)
		return token
	case *WFTextTokenAttachment:
		var copied = coerceComparisonInput(*token, class).(WFTextTokenAttachment)
		return &copied
	case map[string]any:
		var copied = map[string]any{"WFSerializationType": token["WFSerializationType"]}
		if value, isValue := token["Value"].(Value); isValue {
			copied["Value"] = coerceComparisonInput(WFTextTokenAttachment{Value: value}, class).(WFTextTokenAttachment).Value
			return copied
		}
		var body = map[string]any{}
		for key, item := range token["Value"].(map[string]any) {
			body[key] = item
		}
		var native = map[string]any{"Type": cast.Type, "CoercionItemClass": cast.CoercionItemClass}
		switch list := body["Aggrandizements"].(type) {
		case []Aggrandizement:
			body["Aggrandizements"] = append(append([]Aggrandizement(nil), list...), cast)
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
