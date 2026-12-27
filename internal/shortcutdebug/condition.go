/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"
)

// condition reports known=false when only a device could decide the answer.
func (e *engine) condition(marker Action, f *frame) (met, known bool) {
	if raw, ok := marker.Params["WFConditions"].(map[string]any); ok {
		met, known = e.conditionTable(raw, f)
	} else {
		met, known = e.compare(marker.Params, f)
		if e.stopped != nil {
			return false, true
		}
		var code, _ = toFloat(marker.Params["WFCondition"])
		if value := e.eval(marker.Params["WFInput"], f); (code == 100 || code == 101) && len(value) == 1 && value[0] != nil && value[0].kind() == "text" && textOf(value[0]) == "" && !e.program.generated[marker.Index] {
			e.report("W_EMPTY_TEXT_IS_VALUE", SeverityWarning, "This asks whether a value exists. An empty text is a value for Apple, so compare with \"\" to find an empty text.")
		}
	}
	if !known && e.program.generated[marker.Index] {
		// The function dispatcher asks whether this run is a function call. A
		// person starting the Shortcut never is.
		return false, true
	}
	return met, known
}

func (e *engine) conditionTable(raw map[string]any, f *frame) (bool, bool) {
	var table, _ = raw["Value"].(map[string]any)
	var prefix, _ = toFloat(table["WFActionParameterFilterPrefix"])
	var rows, _ = table["WFActionParameterFilterTemplates"].([]any)
	var all = prefix == 1
	var undecided bool
	for _, rawRow := range rows {
		var row, ok = rawRow.(map[string]any)
		if !ok {
			continue
		}
		var met, known = e.compare(row, f)
		if e.stopped != nil {
			return false, true
		}
		if !known {
			undecided = true
			continue
		}
		if met != all {
			return met, true
		}
	}
	return all, !undecided
}

// ComparisonIssue distinguishes inferred type risks from invalid operands.
type ComparisonIssue struct {
	Message string
	Warning bool
}

// ComparisonProblem checks the fields Shortcuts can see before evaluating a
// value. A runtime number cannot fill an empty parameter in the If editor.
func (t *NumberTypes) ComparisonProblem(input any, params map[string]any) ComparisonIssue {
	raw, ok := toFloat(params["WFCondition"])
	if !ok {
		return ComparisonIssue{}
	}
	code := int(raw)
	number := params["WFNumberValue"] != nil
	date := params["WFDate"] != nil
	text := params["WFConditionalActionString"] != nil
	enum := params["WFEnumeration"] != nil
	if text && !date && t.NeedsText(input, code) {
		return ComparisonIssue{Message: "Convert the If input to Text first with text(value)."}
	}
	switch code {
	case 8, 9, 99, 999:
		if !text && !enum {
			return ComparisonIssue{Message: "Supply a text comparison value."}
		}
		return ComparisonIssue{}
	case 1003:
		if !(date && params["WFAnotherDate"] != nil || number && params["WFAnotherNumber"] != nil) {
			return ComparisonIssue{Message: "Supply both bounds of the same type for between."}
		}
	case 0, 1, 2, 3, 4, 5, 1000, 1001, 1002:
	default:
		return ComparisonIssue{}
	}
	hasDate := date || params["WFDuration"] != nil
	if warning := t.PredicateWarning(input, code, hasDate, number || text || enum); warning != "" {
		return ComparisonIssue{Message: warning, Warning: true}
	}
	if !hasDate && code != 1002 {
		if number && !text && (t.StopsComparison(input) || t.typeOf(input) == typeLater) {
			return ComparisonIssue{Message: "Convert the If input to Number first with number(value)."}
		}
		// Boolean is/is not can legitimately omit the operand.
		if !number && !text && !enum && code != 4 && code != 5 {
			return ComparisonIssue{Message: "Supply a comparison value."}
		}
	}
	return ComparisonIssue{}
}

// Use the same native operand rules in execution and static import diagnostics.
func (p *program) nativeIssue(params map[string]any, ref any, code int, textLoop bool) ComparisonIssue {
	types := p.types()
	issue := types.ComparisonProblem(ref, params)
	// M1-182..184 and M3-037: legacy equality reads the runtime value
	// of a key in both decoded JSON and a native Dictionary.
	if code == 4 && params["WFConditionalLegacyComparisonBehavior"] == true && params["WFNumberValue"] != nil && params["WFConditionalActionString"] == nil {
		if r, ok := types.read(ref); ok && !r.Variable && r.Last == "" && p.lookupKeys[r.Name] {
			issue = ComparisonIssue{}
		}
	}
	// cmp/result4: Repeat Item has loop-local provenance. A sibling loop may
	// use the same variable name for a completely different collection.
	if textLoop && (params["WFConditionalActionString"] != nil && types.NeedsText(ref, code) || params["WFNumberValue"] != nil && (code == 4 || code == 5)) {
		issue = ComparisonIssue{}
	}
	// M3-019/036: a runtime Date or Boolean does not supply the
	// missing editor type. Presence tests need neither operand.
	if types.typeOf(ref) == typeMixed {
		if params["WFDate"] != nil || code == 1002 {
			issue = ComparisonIssue{Message: "Convert the If input to Date first."}
		} else if (code == 4 || code == 5) && params["WFNumberValue"] == nil && params["WFConditionalActionString"] == nil && params["WFEnumeration"] == nil {
			issue = ComparisonIssue{Message: "Convert the If input to Boolean first."}
		}
	}
	return issue
}

func (e *engine) compare(params map[string]any, f *frame) (met, known bool) {
	var rawCode, hasCode = toFloat(params["WFCondition"])
	if !hasCode {
		e.report("E_CONDITION", SeverityError, "This condition has no comparison.")
		return false, true
	}
	var code = int(rawCode)
	var input, _ = params["WFInput"].(map[string]any)
	ref := input["Variable"]
	issue := e.program.nativeIssue(params, ref, code, f.textLoopItem(ref))
	if issue.Warning {
		e.report("W_CONDITION_INPUT", SeverityWarning, "%s", issue.Message)
	} else if issue.Message != "" {
		var id = "E_CONDITION"
		if params["WFNumberValue"] != nil {
			id = "E_NUMBER_UNKNOWN"
		}
		e.stopped = failure(id, "If (action %d): Please choose a value for each parameter. %s", e.current.Index+1, issue.Message)
		return false, true
	}
	var left = e.eval(params["WFInput"], f)
	if code == 100 || code == 101 {
		if len(left) == 1 {
			if _, device := left[0].(Unknown); device {
				return false, false
			}
		}
		// Apple counts an empty text as a value.
		var empty = len(left) == 0 || len(left) == 1 && left[0] == nil
		return empty == (code == 101), true
	}
	if hasUnknown(left) {
		return false, false
	}
	if (code == 4 || code == 5) && params["WFConditionalActionString"] == nil && params["WFNumberValue"] == nil &&
		params["WFDate"] == nil && params["WFEnumeration"] == nil {
		var value, ok = numberOf(single(left))
		return (value != 0) == (code == 4), ok
	}
	if params["WFDate"] != nil || code == 1000 || code == 1001 || code == 1002 {
		return e.compareDate(params, code, left, f)
	}
	if params["WFNumberValue"] != nil && params["WFConditionalActionString"] == nil {
		return e.compareNumber(params, code, left, f)
	}
	var operandKey = "WFConditionalActionString"
	if params[operandKey] == nil && params["WFEnumeration"] != nil {
		operandKey = "WFEnumeration"
	}
	var right = e.evalText(params[operandKey], f)
	if hasUnknown(right) {
		return false, false
	}
	if len(right) == 0 && (len(left) > 0 || code == 99 || code == 999) {
		e.report("W_EMPTY_COMPARISON", SeverityWarning, "The value to compare with is empty.")
	}
	return e.compareText(code, left, textOf(single(right)))
}

func (e *engine) compareText(code int, left []Value, right string) (bool, bool) {
	var test func(string, string) bool
	var negate bool
	switch code {
	case 4, 5:
		test, negate = func(a, b string) bool { return a == b }, code == 5
	case 8:
		test = strings.HasPrefix
	case 9:
		test = strings.HasSuffix
	case 99, 999:
		test, negate = strings.Contains, code == 999
	default:
		e.report("E_CONDITION", SeverityError, "This comparison needs numbers or dates, but it received text.")
		return false, true
	}
	if len(left) == 0 {
		if code == 4 || code == 5 {
			return negate, true // for Apple nothing is not equal even to an empty text
		}
		return test("", right) != negate, true
	}
	// M1-037, M3-024/039: the whole collection is the text operand.
	// ["ab","cd"] neither equals "ab" nor lacks "a". Normalize both sides.
	if len(left) > 1 {
		e.approximate("Multi-item text comparison measured on macOS 27.3.1. The separator is inferred.")
	}
	text := norm.NFC.String(textOf(single(left)))
	right = norm.NFC.String(right)
	if text != right && strings.ToLower(text) == strings.ToLower(right) {
		e.approximate("Case-sensitive comparison measured on macOS 27.3.1 (en_US).")
	}
	return test(text, right) != negate, true
}

func readNumberReference(raw any) (reference NumberReference, ok bool) {
	var token, _ = raw.(map[string]any)
	if token["WFSerializationType"] != "WFTextTokenAttachment" {
		return reference, false
	}
	var body, _ = token["Value"].(map[string]any)
	switch kind, _ := body["Type"].(string); kind {
	case "":
		return reference, false
	case "Variable":
		reference.Variable = true
		reference.Name, _ = body["VariableName"].(string)
	case "ActionOutput":
		reference.Name, _ = body["OutputUUID"].(string)
	default:
		reference.Special = kind
	}
	if list, _ := body["Aggrandizements"].([]any); len(list) > 0 {
		var last, _ = list[len(list)-1].(map[string]any)
		switch last["Type"] {
		case "WFCoercionVariableAggrandizement":
			reference.Last, _ = last["CoercionItemClass"].(string)
		case "WFDictionaryValueVariableAggrandizement":
			reference.Last = "key"
		default:
			reference.Last = "property"
		}
	}
	return reference, true
}

// NativeNumberTypes checks native actions without executing any of them.
func NativeNumberTypes(actions []Action) *NumberTypes {
	return (&program{actions: actions}).types()
}

// IsNumber reports whether Apple knows the numeric type before execution.
func (t *NumberTypes) IsNumber(raw any) bool { return t.typeOf(raw) == typeNumber }

func (p *program) types() *NumberTypes {
	if p.numbers == nil {
		var actions = make([]TypedAction, len(p.actions))
		p.lookupKeys = map[string]bool{}
		for index, action := range p.actions {
			if id, _ := action.Params["UUID"].(string); id != "" && action.short() == "getvalueforkey" {
				p.lookupKeys[id] = true
			}
			actions[index] = TypedAction{Name: action.short(), Params: action.Params}
			if rows, isList := action.Params["WFItems"].([]any); isList && action.short() == "list" {
				for _, item := range rows {
					if row, isRow := item.(map[string]any); isRow && row["WFValue"] != nil {
						item = row["WFValue"]
					}
					actions[index].Items = append(actions[index].Items, item)
				}
			}
		}
		p.numbers = findNumberTypes(actions, readNumberReference, true)
	}
	return p.numbers
}

func (e *engine) compareNumber(params map[string]any, code int, left []Value, f *frame) (bool, bool) {
	var rightItems = e.eval(params["WFNumberValue"], f)
	if hasUnknown(rightItems) {
		return false, false
	}
	var input, _ = params["WFInput"].(map[string]any)
	var types = e.program.types()
	// The older behavior looks at the value itself, except for "is not".
	var older = params["WFConditionalLegacyComparisonBehavior"] == true && code != 5
	if ordered := code != 4 && code != 5; !older && ordered && types.ComparesText(input["Variable"]) {
		e.stopped = failure("E_NUMBER_UNKNOWN", "Apple's engine stops here, because it cannot tell that the compared value is a number. Convert it to a number first.")
		return false, true
	}
	if len(left) == 0 {
		e.report("W_EMPTY_COMPARISON", SeverityWarning, "Compares an empty value with a number.")
		return code == 5, true
	}
	var _, isText = plain(left[0]).(Text)
	if older && code == 4 && isText || !older && (types.ComparesText(input["Variable"]) || f.textLoopItem(input["Variable"])) {
		if warning := types.NumberWarning(input["Variable"]); warning != "" {
			e.report("W_TEXT_NUMBER", SeverityWarning, "%s", warning)
		} else if isText {
			// m1-183 and M3-035/040: the comparison ran and returned No, even for Text "4".
			e.report("W_TEXT_NUMBER", SeverityWarning, "Equality distinguishes Text from Number. Convert the text to a number first for numeric equality.")
		} else if number, ok := numberOf(left[0]); ok && len(rightItems) == 1 && textOf(Number(number)) == textOf(rightItems[0]) {
			e.report("E_NUMBER_IGNORED", SeverityError, "Apple's engine says that %s is not %s, because this condition reads a value with no number type, such as a text or the output of Get Variable. Convert it to a number first.", textOf(left[0]), textOf(rightItems[0]))
		}
		return code == 5, true
	}
	var a, leftOK = numberOf(left[0])
	var b, rightOK = numberOf(single(rightItems))
	if !leftOK || !rightOK {
		e.report("W_NOT_NUMBER", SeverityWarning, "Compares %q with %q as numbers.", truncate(preview(left), 60), truncate(preview(rightItems), 60))
		return code == 5, true
	}
	switch code {
	case 0:
		return a < b, true
	case 1:
		return a <= b, true
	case 2:
		return a > b, true
	case 3:
		return a >= b, true
	case 4:
		return a == b, true
	case 5:
		return a != b, true
	case 1003:
		var upperItems = e.eval(params["WFAnotherNumber"], f)
		if hasUnknown(upperItems) {
			return false, false
		}
		var upper, ok = numberOf(single(upperItems))
		if !ok {
			e.report("E_CONDITION", SeverityError, "The upper end of the range is not a number.")
			return false, true
		}
		return a >= min(b, upper) && a <= max(b, upper), true
	}
	return false, false
}

func (e *engine) compareDate(params map[string]any, code int, left []Value, f *frame) (bool, bool) {
	if len(left) == 0 {
		e.report("W_EMPTY_COMPARISON", SeverityWarning, "Compares an empty value with a date.")
		return code == 5, true
	}
	var a, ok = dateOf(left[0], e.zone)
	if !ok {
		return false, false
	}
	if code == 1002 {
		var now = e.now.In(a.Location())
		return a.Year() == now.Year() && a.YearDay() == now.YearDay(), true
	}
	if code == 1000 || code == 1001 {
		if params["WFDate"] != nil && params["WFDuration"] == nil {
			e.report("W_DATE_OPERATOR", SeverityWarning, "This duration comparison has an absolute Date. Use condition 0 for before or 2 for after.")
			return false, true
		}
		return false, false
	}
	// C2-18: a bare date-only token did not work as the bound in
	// "after". M3-012..014 used a Date reference inside or instead of it.
	input, _ := params["WFInput"].(map[string]any)
	ref, _ := readNumberReference(input["Variable"])
	token, _ := params["WFDate"].(map[string]any)
	if code == 2 && ref.Last == "WFDateContentItem" && token["WFSerializationType"] == "WFTextTokenString" {
		body, _ := token["Value"].(map[string]any)
		literal, _ := body["string"].(string)
		if _, err := time.Parse(time.DateOnly, literal); err == nil {
			e.approximate("After with a date-only text token returned No on macOS 27.3.1 (en_US). Use a Date reference.")
			return false, true
		}
	}
	var read = func(key string) (time.Time, bool) {
		var items = e.eval(params[key], f)
		if len(items) == 0 || hasUnknown(items) {
			return time.Time{}, false
		}
		return dateOf(items[0], e.zone)
	}
	var b, known = read("WFDate")
	if !known {
		return false, false
	}
	switch code {
	case 0:
		return a.Before(b), true
	case 1:
		return !a.After(b), true
	case 2:
		return a.After(b), true
	case 3:
		return !a.Before(b), true
	case 4:
		return a.Equal(b), true
	case 5:
		return !a.Equal(b), true
	case 1003:
		var end, endKnown = read("WFAnotherDate")
		return !a.Before(b) && !a.After(end), endKnown
	}
	return false, false
}

var comparisonNames = map[int]string{0: "<", 1: "<=", 2: ">", 3: ">=", 4: "is", 5: "is not", 8: "begins with", 9: "ends with",
	99: "contains", 999: "does not contain", 100: "has any value", 101: "has no value", 1002: "is today", 1003: "is between"}

// conditionText writes a condition with the values it compared in this run.
func (e *engine) conditionText(marker Action, f *frame) string {
	var before = len(e.findings)
	defer func() { e.findings = e.findings[:before] }()
	var table, ok = marker.Params["WFConditions"].(map[string]any)
	if !ok {
		return e.comparisonText(marker.Params, f)
	}
	var value, _ = table["Value"].(map[string]any)
	var rows, _ = value["WFActionParameterFilterTemplates"].([]any)
	var parts []string
	for _, raw := range rows {
		if row, isRow := raw.(map[string]any); isRow {
			parts = append(parts, e.comparisonText(row, f))
		}
	}
	var joiner = " or "
	if prefix, _ := toFloat(value["WFActionParameterFilterPrefix"]); prefix == 1 {
		joiner = " and "
	}
	return strings.Join(parts, joiner)
}

func (e *engine) comparisonText(params map[string]any, f *frame) string {
	var show = func(key string) string {
		if params[key] == nil {
			return ""
		}
		var text = truncate(preview(e.peek(params[key], f)), 80)
		if text == "" {
			return "(empty)"
		}
		return text
	}
	var code, _ = toFloat(params["WFCondition"])
	var parts = []string{show("WFInput"), comparisonNames[int(code)]}
	if code != 100 && code != 101 {
		for _, key := range []string{"WFNumberValue", "WFConditionalActionString", "WFDate", "WFAnotherNumber", "WFAnotherDate", "WFDuration", "WFEnumeration"} {
			if text := show(key); text != "" {
				parts = append(parts, text)
			}
		}
	}
	return strings.Join(parts, " ")
}
