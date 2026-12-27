package main

import (
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

// Finalize after all three frontends have emitted their actions. A source
// annotation (or two Number branches) cannot give an If Result a native type.
func finalizeComparisons(actions []ShortcutAction, exact map[int]bool) error {
	var types = shortcutdebug.FindNumberTypes(typedActions(actions), readNumberReference)
	for index, action := range actions {
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" {
			continue
		}
		var params = action.WFWorkflowActionParameters
		var native = nativeCondition(actions, exact, index)
		if !native {
			if converted, changed := convertNumericCondition(types, params); changed {
				// statementLines uses the top-level map identity.
				maps.Copy(params, converted.(map[string]any))
			}
		}
		if issue := comparisonProblem(types, params); issue != "" {
			if !native {
				return fmt.Errorf("E_CONDITION_INPUT: If (action %d): %s", index+1, issue)
			}
			warnNativeComparison(index, issue)
		}
	}
	return nil
}

func warnNativeComparison(index int, issue string) {
	fmt.Fprintf(os.Stderr, "Warning [W_NATIVE_CONDITION]: If (action %d) may stop on iPad. %s Native action preserved.\n", index+1, issue)
}

// Semantic import must keep the original graph, including the producer UUIDs,
// when recompiling an ordinary expression would silently repair a native If.
func nativeComparisonProblems(doc *NativeShortcutDocument, warn bool) bool {
	var actions = make([]ShortcutAction, len(doc.Actions))
	for i, record := range doc.Actions {
		actions[i] = ShortcutAction{WFWorkflowActionIdentifier: record.Identifier, WFWorkflowActionParameters: record.Parameters}
	}
	var types = shortcutdebug.FindNumberTypes(typedActions(actions), readNumberReference)
	var found bool
	for i, action := range actions {
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.conditional" {
			if issue := comparisonProblem(types, action.WFWorkflowActionParameters); issue != "" {
				found = true
				if warn {
					warnNativeComparison(i, issue)
				}
			}
		}
	}
	return found
}

func comparisonProblem(types *shortcutdebug.NumberTypes, params map[string]any) string {
	check := func(input any, fields map[string]any) string {
		if issue := types.ComparisonProblem(input, fields); issue != "" {
			return issue
		}
		// On a Text input the native engine can silently ignore the number.
		if fields["WFNumberValue"] != nil && fields["WFConditionalActionString"] == nil && types.ComparesText(input) {
			return "Convert the If input to Number first with number(value)."
		}
		return ""
	}
	switch table := params["WFConditions"].(type) {
	case WFContentPredicateTableTemplate:
		for _, row := range table.Value.WFActionParameterFilterTemplates {
			if problem := check(row.WFInput.Variable, map[string]any{
				"WFCondition": row.WFCondition, "WFConditionalActionString": row.WFConditionalActionString,
				"WFNumberValue": row.WFNumberValue, "WFAnotherNumber": row.WFAnotherNumber,
				"WFDate": row.WFDate, "WFAnotherDate": row.WFAnotherDate,
				"WFDuration": row.WFDuration, "WFEnumeration": row.WFEnumeration,
			}); problem != "" {
				return problem
			}
		}
	case map[string]any:
		var value, _ = table["Value"].(map[string]any)
		var rows, _ = value["WFActionParameterFilterTemplates"].([]any)
		for _, item := range rows {
			var row, _ = item.(map[string]any)
			if problem := comparisonProblem(types, row); problem != "" {
				return problem
			}
		}
	}
	switch input := params["WFInput"].(type) {
	case WFInputVariable:
		return check(input.Variable, params)
	case map[string]any:
		return check(input["Variable"], params)
	}
	return ""
}

// nativeCondition says that the author gave the exact native form.
func nativeCondition(actions []ShortcutAction, exact map[int]bool, index int) bool {
	var action = actions[index]
	if action.rawNativeEnvelope != nil {
		return true
	}
	// The paginator emits exact actions too, but supplies compiler tokens.
	// Imported references are raw plist maps, even with a __cherri_ name.
	var input, _ = action.WFWorkflowActionParameters["WFInput"].(map[string]any)
	if token, ok := input["Variable"].(WFTextTokenAttachment); ok &&
		strings.HasPrefix(token.Value.OutputName+token.Value.VariableName, "__cherri_") {
		return false
	}
	var _, given = exact[index]
	return given || action.requireNumberOpaque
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
