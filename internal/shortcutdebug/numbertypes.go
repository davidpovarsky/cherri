/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"fmt"
	"strings"
)

// One iPad run stopped at an untyped dictionary read compared to 1.
// Apple's macOS engine also stopped on untyped text comparisons. Text
// and Number coercions worked there. Neither fix was tested on iPad.
//
// compat/cherri-3.0 and compat/cherri-2.4 are separate modules and hold a copy
// of this file. TestNumberTypesCopiesAreCurrent fails when a copy is behind.

type numberType int

const (
	typeNone   numberType = iota // no value was found yet
	typeNumber                   // Apple knows that it is a number
	typeOther                    // an opaque property or an action not studied here
	typeDate
	typeBoolean
	typeLater    // its content is known only when the Shortcut runs
	typeText     // Apple compares it as text
	typeResult   // If and Repeat can compare as text without promising a numeric result
	typeVariable // Get Variable can compare as Text even when its value is a Number
	typeMixed    // no reliable scalar type for the comparison editor
)

// NumberReference is a value that an action reads.
type NumberReference struct {
	Variable bool   // Name is a variable and not the UUID of an output
	Name     string // empty for Shortcut Input and other special values
	Special  string // the type of a special value, such as ExtensionInput
	Last     string // the class of the last conversion, or "key" or "property"
}

// TypedAction is an action as its compiler holds it.
type TypedAction struct {
	Name   string // without the is.workflow.actions prefix
	Params map[string]any
	Items  []any // what the rows of a List action hold
}

// NumberTypes knows how Apple sees each output and variable of a Shortcut.
type NumberTypes struct {
	simulate  bool // compilers keep protective casts even for cases that worked on one Mac
	read      func(any) (NumberReference, bool)
	outputs   map[string]numberType
	variables map[string]numberType
}

var numberActions = map[string]bool{"number": true, "count": true, "math": true, "calculateexpression": true, "round": true,
	"statistics": true, "detect.number": true, "gettimebetweendates": true, "number.random": true}

var textActions = map[string]bool{"gettext": true, "detect.text": true, "urlencode": true}

var laterActions = map[string]bool{"getclipboard": true, "downloadurl": true}

// FindNumberTypes repeats until nothing changes, because a loop can write a
// variable after the place that reads it.
func FindNumberTypes(actions []TypedAction, read func(any) (NumberReference, bool)) *NumberTypes {
	return findNumberTypes(actions, read, false)
}

func findNumberTypes(actions []TypedAction, read func(any) (NumberReference, bool), simulate bool) *NumberTypes {
	var types = &NumberTypes{simulate: simulate, read: read, outputs: map[string]numberType{}, variables: map[string]numberType{}}
	for types.pass(actions) {
	}
	return types
}

func joinNumberTypes(a, b numberType) numberType {
	switch {
	case a == b || b == typeNone:
		return a
	case a == typeNone:
		return b
	}
	return typeMixed
}

func (t *NumberTypes) pass(actions []TypedAction) (changed bool) {
	var write = func(into map[string]numberType, name string, found numberType) {
		var joined = joinNumberTypes(into[name], found)
		if old, exists := into[name]; name != "" && (!exists || old != joined) {
			into[name], changed = joined, true
		}
	}
	var loops int
	for _, action := range actions {
		var id, _ = action.Params["UUID"].(string)
		var result numberType
		switch action.Name {
		case "conditional", "choosefrommenu", "repeat.count", "repeat.each":
			var loop = strings.HasPrefix(action.Name, "repeat.")
			switch fmt.Sprint(action.Params["WFControlFlowMode"]) {
			case "0":
				if loop {
					loops++
					var suffix = ""
					if loops > 1 {
						suffix = fmt.Sprintf(" %d", loops)
					}
					write(t.variables, "Repeat Index"+suffix, typeNumber)
					if action.Name == "repeat.each" {
						write(t.variables, "Repeat Item"+suffix, typeMixed)
					}
				}
				continue
			case "2":
				if loop {
					loops = max(0, loops-1)
				}
				// M3-022/023: text If and Repeat results compare directly.
				// Keep Number casts even for branches ending in Number.
				result = typeMixed
				if action.Name != "choosefrommenu" {
					result = typeResult
				}
			default:
				continue
			}
		case "comment":
			continue
		case "setvariable", "appendvariable":
			result = t.typeOf(action.Params["WFInput"])
			var name, _ = action.Params["WFVariableName"].(string)
			write(t.variables, name, result)
		default:
			result = t.result(action)
		}
		write(t.outputs, id, result)
	}
	return changed
}

func (t *NumberTypes) result(action TypedAction) numberType {
	switch name := action.Name; {
	case numberActions[name]:
		return typeNumber
	case textActions[name], strings.HasPrefix(name, "format."):
		return typeText
	case laterActions[name]:
		return typeLater
	case name == "nothing":
		return typeNone
	case name == "getvariable":
		switch kind := t.typeOf(action.Params["WFVariable"]); kind {
		case typeText:
			return kind
		}
		return typeVariable
	case name == "runworkflow":
		target, _ := action.Params["WFWorkflow"].(map[string]any)
		if target["isSelf"] == true {
			return typeVariable
		}
		return typeMixed
	case name == "getitemfromlist":
		// result4: First of a text List worked. First of a dictionary value stopped.
		if t.simulate && t.typeOf(action.Params["WFInput"]) == typeText {
			return typeText
		}
		return typeMixed
	case name == "getvalueforkey", strings.HasPrefix(name, "text.match"):
		return typeMixed
	case strings.HasPrefix(name, "text."):
		return typeText
	case name == "ask":
		switch kind, _ := action.Params["WFInputType"].(string); kind {
		case "Number":
			return typeNumber
		case "Date", "Date and Time":
			return typeDate
		case "", "Text":
			return typeLater
		}
	case name == "base64encode":
		return typeText
	case name == "choosefromlist",
		name == "dictionary", name == "detect.dictionary", name == "com.Scripting.Lumen.GetStoredValueIntent":
		return typeMixed
	case name == "date", name == "adjustdate", name == "detect.date":
		return typeDate
	case name == "getbatterylevel":
		switch action.Params["Subject"] {
		case "Is Charging", "Is Connected to Charger":
			return typeBoolean
		}
		return typeNumber
	case name == "list":
		var joined numberType
		for _, item := range action.Items {
			var found numberType = typeText
			if _, isReference := t.read(item); isReference {
				found = t.typeOf(item)
			}
			joined = joinNumberTypes(joined, found)
		}
		return joined
	}
	return typeOther
}

func (t *NumberTypes) typeOf(raw any) numberType {
	var reference, ok = t.read(raw)
	if !ok {
		return typeOther
	}
	switch reference.Last {
	case "":
	case "WFNumberContentItem":
		return typeNumber
	case "WFDateContentItem":
		return typeDate
	case "WFBooleanContentItem":
		return typeBoolean
	case "WFStringContentItem":
		return typeText
	case "key":
		return typeMixed
	default:
		return typeOther
	}
	switch {
	case reference.Special == "CurrentDate":
		return typeDate
	case reference.Special == "ExtensionInput":
		return typeMixed
	case reference.Special == "Clipboard":
		return typeLater
	case reference.Special != "":
		return typeOther
	case reference.Variable:
		return t.variables[reference.Name]
	}
	return t.outputs[reference.Name]
}

// LosesNumber says that Apple may not compare this value as a number.
func (t *NumberTypes) LosesNumber(raw any) bool {
	kind := t.typeOf(raw)
	return t.ComparesText(raw) || t.StopsComparison(raw) || kind == typeLater
}

// ComparesText says that "is" and "is not" compare this value as text.
func (t *NumberTypes) ComparesText(raw any) bool {
	kind := t.typeOf(raw)
	return kind == typeText || kind == typeVariable
}

// NeedsText excludes existence tests, which work without a type.
func (t *NumberTypes) NeedsText(input, code any) bool {
	switch fmt.Sprint(code) {
	case "4", "5", "8", "9", "99", "999":
		kind := t.typeOf(input)
		return kind == typeMixed || !t.simulate && (kind == typeResult || kind == typeVariable)
	}
	return false
}

func (t *NumberTypes) NumberWarning(input any) string {
	if t.typeOf(input) == typeText {
		return `Comparing Text with a number can silently return No even for "1" == 1. Use number(value) for numeric comparison.`
	}
	return ""
}

// StopsComparison flags unsafe numeric inputs. An
// output with no value is left alone: nothing in this Shortcut fills it.
func (t *NumberTypes) StopsComparison(raw any) bool {
	var found = t.typeOf(raw)
	if found == typeNone {
		var reference, _ = t.read(raw)
		return reference.Variable
	}
	return found == typeMixed || found == typeDate || found == typeResult
}

// PredicateClass applies only to generated conditions. Exact imports
// retain their original fields, including untyped native predicates.
func (t *NumberTypes) PredicateClass(input, code any, date, operand bool) string {
	switch t.typeOf(input) {
	case typeMixed, typeLater, typeVariable, typeResult:
		op := fmt.Sprint(code)
		if date || op == "1002" {
			return "WFDateContentItem"
		}
		if !operand && (op == "4" || op == "5") {
			return "WFBooleanContentItem"
		}
	}
	return ""
}

func (t *NumberTypes) PredicateWarning(input any, code int, hasDate, hasOperand bool) string {
	kind := t.typeOf(input)
	switch {
	case hasDate || code == 1002:
		if kind != typeDate && kind != typeOther {
			return "The If input may need a Date. Use date(text) or an explicit .date reference."
		}
	case (code == 4 || code == 5) && !hasOperand:
		if kind != typeBoolean && kind != typeOther {
			return "The If has no comparison value. For a Boolean predicate, use a Boolean input."
		}
	}
	return ""
}
