/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"fmt"
	"strings"
)

// Apple compares numbers only when it knows, before the run, that the value is
// a number. The output of Get Variable, a list item, a dictionary value or a
// text has no such type: "is" and "is not" then compare text, and the other
// comparisons stop the Shortcut. All of this was measured in Apple's engine on
// macOS 27.3. This file finds those values. The compilers convert them to a
// number, and the debug run reports the ones that an imported Shortcut left.
//
// compat/cherri-3.0 and compat/cherri-2.4 are separate modules and hold a copy
// of this file. TestNumberTypesCopiesAreCurrent fails when a copy is behind.

type numberType int

const (
	typeNone   numberType = iota // no value was found yet
	typeNumber                   // Apple knows that it is a number
	typeOther                    // a date, a file, or something not studied here
	typeLater                    // its content is known only when the Shortcut runs
	typeText                     // Apple compares it as text
	typeMixed                    // Apple cannot tell, and stops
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
	read      func(any) (NumberReference, bool)
	outputs   map[string]numberType
	variables map[string]numberType
}

var numberActions = map[string]bool{"number": true, "count": true, "math": true, "calculateexpression": true, "round": true,
	"statistics": true, "detect.number": true, "gettimebetweendates": true, "number.random": true}

var textActions = map[string]bool{"gettext": true, "getvariable": true, "detect.text": true, "urlencode": true}

var laterActions = map[string]bool{"runworkflow": true, "getclipboard": true, "downloadurl": true}

// FindNumberTypes repeats until nothing changes, because a loop can write a
// variable after the place that reads it.
func FindNumberTypes(actions []TypedAction, read func(any) (NumberReference, bool)) *NumberTypes {
	var types = &NumberTypes{read: read, outputs: map[string]numberType{}, variables: map[string]numberType{}}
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
	// last is what the current branch gives when it ends here.
	type block struct{ last, joined numberType }
	var blocks = []block{{}}
	var loops int
	for _, action := range actions {
		var current = &blocks[len(blocks)-1]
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
						write(t.variables, "Repeat Item"+suffix, t.typeOf(action.Params["WFInput"]))
					}
				}
				blocks = append(blocks, block{})
				continue
			case "1":
				current.joined, current.last = joinNumberTypes(current.joined, current.last), typeNone
				continue
			}
			if len(blocks) == 1 {
				continue
			}
			result = joinNumberTypes(current.joined, current.last)
			if loop {
				loops, result = max(0, loops-1), typeText
			}
			blocks = blocks[:len(blocks)-1]
			current = &blocks[len(blocks)-1]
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
		current.last = result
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
	case name == "getvalueforkey", strings.HasPrefix(name, "text.match"):
		return typeMixed
	case strings.HasPrefix(name, "text."):
		return typeText
	case name == "ask":
		switch kind, _ := action.Params["WFInputType"].(string); kind {
		case "Number":
			return typeNumber
		case "", "Text":
			return typeLater
		}
	case name == "getitemfromlist":
		if mode, _ := action.Params["WFItemSpecifier"].(string); mode == "" || mode == "First Item" {
			return t.typeOf(action.Params["WFInput"])
		}
		return typeMixed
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
	case "key":
		return typeMixed
	default:
		return typeOther
	}
	switch {
	case reference.Special == "ExtensionInput":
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
	return t.ComparesText(raw) || t.StopsComparison(raw) || t.typeOf(raw) == typeLater
}

// ComparesText says that "is" and "is not" compare this value as text.
func (t *NumberTypes) ComparesText(raw any) bool { return t.typeOf(raw) == typeText }

// StopsComparison says that every comparison with a number stops here. An
// output with no value is left alone: nothing in this Shortcut fills it.
func (t *NumberTypes) StopsComparison(raw any) bool {
	var found = t.typeOf(raw)
	if found == typeNone {
		var reference, _ = t.read(raw)
		return reference.Variable
	}
	return found == typeMixed
}
