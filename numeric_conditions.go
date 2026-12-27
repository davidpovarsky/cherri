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
func finalizeComparisons(actions []ShortcutAction, exact map[int]bool, header map[string]any) error {
	return convertNumericConditions(actions, comparisonPreserver(actions, exact, header))
}

func comparisonPreserver(actions []ShortcutAction, exact map[int]bool, header map[string]any) func(int) bool {
	// Hybrid imports can express a native If as source. Only preserve a
	// comparison whose semantic fields still match its import provenance.
	matches := importedConditionMatches(header, actions)
	return func(index int) bool {
		// A native import may itself contain macro-style output names.
		if _, given := exact[index]; given && header != nil {
			return true
		}
		if matches != nil {
			// A readable imported If may spell its input as native.ref.
			// That preserves the link, not an edited comparison's type.
			return matches(index)
		}
		return nativeCondition(actions, exact, index)
	}
}

// Keep pagination and import provenance on the same conversion path.
// A compiler-generated guard can be marked exact without being an import.
func convertNumericConditions(actions []ShortcutAction, preserve func(int) bool) error {
	return applyComparisons(actions, preserve, false)
}

func applyComparisons(actions []ShortcutAction, preserve func(int) bool, verifying bool) error {
	var types = shortcutdebug.FindNumberTypes(typedActions(actions), readNumberReference)
	var check nativeCheck
	for index, action := range actions {
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" {
			continue
		}
		native := preserve(index) // May restore the imported scalar carrier.
		if native && verifying {
			continue
		}
		if native && check == nil {
			check = nativeChecks(actions)
		}
		if err := finishComparison(types, check, actions[index].WFWorkflowActionParameters, index, native); err != nil {
			return err
		}
	}
	return nil
}

func finishComparison(types *shortcutdebug.NumberTypes, check nativeCheck, params map[string]any, index int, native bool) error {
	if native {
		if problem := check(index, params); problem != "" {
			warnNativeComparison(index, problem)
		}
		return nil
	}
	warn := func(message string) {
		fmt.Fprintf(os.Stderr, "Warning [W_TEXT_NUMBER]: If (action %d): %s\n", index+1, message)
	}
	if converted, changed := convertComparisonCondition(types, params, warn); changed {
		// statementLines uses the top-level map identity.
		maps.Copy(params, converted.(map[string]any))
	}
	issue := comparisonProblem(types, params)
	switch {
	case issue.Message == "":
		return nil
	case issue.Warning:
		fmt.Fprintf(os.Stderr, "Warning [W_CONDITION_INPUT]: If (action %d): %s\n", index+1, issue.Message)
	default:
		return fmt.Errorf("E_CONDITION_INPUT: If (action %d): %s", index+1, issue.Message)
	}
	return nil
}

func warnNativeComparison(index int, issue string) {
	fmt.Fprintf(os.Stderr, "Warning [W_NATIVE_CONDITION]: If (action %d): %s Native action preserved.\n", index+1, issue)
}

// Semantic import must keep the original graph, including the producer UUIDs,
// when recompiling an ordinary expression would silently repair a native If.
func nativeComparisonProblems(doc *NativeShortcutDocument, warn bool) bool {
	var actions = make([]ShortcutAction, len(doc.Actions))
	for i, record := range doc.Actions {
		actions[i] = ShortcutAction{WFWorkflowActionIdentifier: record.Identifier, WFWorkflowActionParameters: record.Parameters}
	}
	var types = shortcutdebug.FindNumberTypes(typedActions(actions), readNumberReference)
	var check nativeCheck
	if warn {
		check = nativeChecks(actions)
	}
	var found bool
	for i, action := range actions {
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.conditional" {
			if issue := comparisonProblem(types, action.WFWorkflowActionParameters); issue.Message != "" {
				found = true
			}
			if warn {
				if problem := check(i, action.WFWorkflowActionParameters); problem != "" {
					warnNativeComparison(i, problem)
				}
			}
		}
	}
	return found
}

func comparisonProblem(types *shortcutdebug.NumberTypes, params map[string]any) shortcutdebug.ComparisonIssue {
	check := func(input any, fields map[string]any) shortcutdebug.ComparisonIssue {
		if issue := types.ComparisonProblem(input, fields); issue.Message != "" {
			return issue
		}
		// On a Text input the native engine can silently ignore the number.
		if fields["WFNumberValue"] != nil && fields["WFConditionalActionString"] == nil && types.ComparesText(input) {
			if warning := types.NumberWarning(input); warning != "" {
				return shortcutdebug.ComparisonIssue{Message: warning, Warning: true}
			}
			return shortcutdebug.ComparisonIssue{Message: "Convert the If input to Number first with number(value)."}
		}
		return shortcutdebug.ComparisonIssue{}
	}
	var warning shortcutdebug.ComparisonIssue
	switch table := params["WFConditions"].(type) {
	case WFContentPredicateTableTemplate:
		for _, row := range table.Value.WFActionParameterFilterTemplates {
			if problem := check(row.WFInput.Variable, map[string]any{
				"WFCondition": row.WFCondition, "WFConditionalActionString": row.WFConditionalActionString,
				"WFNumberValue": row.WFNumberValue, "WFAnotherNumber": row.WFAnotherNumber,
				"WFDate": row.WFDate, "WFAnotherDate": row.WFAnotherDate,
				"WFDuration": row.WFDuration, "WFEnumeration": row.WFEnumeration,
			}); problem.Message != "" {
				if !problem.Warning {
					return problem
				}
				warning = problem
			}
		}
	case map[string]any:
		var value, _ = table["Value"].(map[string]any)
		var rows, _ = value["WFActionParameterFilterTemplates"].([]any)
		for _, item := range rows {
			var row, _ = item.(map[string]any)
			if problem := comparisonProblem(types, row); problem.Message != "" {
				if !problem.Warning {
					return problem
				}
				warning = problem
			}
		}
	}
	switch input := params["WFInput"].(type) {
	case WFInputVariable:
		return check(input.Variable, params)
	case map[string]any:
		return check(input["Variable"], params)
	}
	return warning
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

// convertComparisonCondition copies what it changes, because the same parameters
// can belong to more than one action.
func convertComparisonCondition(types *shortcutdebug.NumberTypes, raw any, warn func(string)) (any, bool) {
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

			if input, found := convertComparisonInput(types, row.WFInput, row.WFCondition, row.WFNumberValue, row.WFConditionalActionString, row.WFDate != nil || row.WFDuration != nil, row.WFEnumeration != nil, warn); found {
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

func convertComparisonInput(types *shortcutdebug.NumberTypes, raw, code, number, text any, date, enum bool, warn func(string)) (any, bool) {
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
				converted := maps.Clone(input)
				converted["Variable"] = coerceComparisonInput(input["Variable"], target)
				return converted, true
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
		copied := maps.Clone(token)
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
