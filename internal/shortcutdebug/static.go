/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"fmt"
	"strings"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Finding is one problem. Action is zero-based internally and one-based in JSON.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Action   int      `json:"action,omitempty"`
	Line     int      `json:"line,omitempty"`
	Name     string   `json:"name,omitempty"`
	Message  string   `json:"message"`
	Scenario string   `json:"scenario,omitempty"`
}

type scope struct {
	defined map[string]bool
	parent  *scope
}

func (s *scope) has(name string) bool {
	for current := s; current != nil; current = current.parent {
		if current.defined[name] {
			return true
		}
	}
	return false
}

// checkStructure finds the faults that do not depend on any runtime value.
func checkStructure(p *program, catalog Catalog, report func(Finding)) {
	var producers = map[string]int{}
	var everSet = map[string]bool{}
	for _, action := range p.actions {
		if id := action.text("UUID"); id != "" {
			if first, exists := producers[id]; exists {
				report(Finding{Code: "E_DUPLICATE_ID", Severity: SeverityError, Action: action.Index,
					Message: fmt.Sprintf("This action has the same identity as action %d, so references to either are ambiguous.", first+1)})
			} else {
				producers[id] = action.Index
			}
		}
		switch action.short() {
		case "setvariable", "appendvariable":
			everSet[action.text("WFVariableName")] = true
		}
		walkTokenStrings(action.Params, func(value map[string]any) {
			if _, err := tokenParts(value); err != nil {
				report(Finding{Code: "E_TEXT_VARIABLE", Severity: SeverityError, Action: action.Index, Message: err.Error()})
			}
		})
		if catalog != nil && !catalog.Known(action.Identifier) && strings.HasPrefix(action.Identifier, nativePrefix) {
			report(Finding{Code: "W_UNKNOWN_ACTION", Severity: SeverityWarning, Action: action.Index,
				Message: fmt.Sprintf("%q is not in the action catalog. Check the identifier: Shortcuts shows an unknown action and stops there.", action.Identifier)})
		}
	}
	for number, question := range p.questions {
		var index, ok = toFloat(question["ActionIndex"])
		var key, _ = question["ParameterKey"].(string)
		if !ok || int(index) < 0 || int(index) >= len(p.actions) {
			report(Finding{Code: "E_SETUP_QUESTION", Severity: SeverityError, Action: -1,
				Message: fmt.Sprintf("Setup question %d points at an action that does not exist.", number+1)})
		} else if key == "" {
			report(Finding{Code: "E_SETUP_QUESTION", Severity: SeverityError, Action: int(index),
				Message: fmt.Sprintf("Setup question %d does not name the field it fills.", number+1)})
		}
	}
	checkReferences(p, producers, everSet, report)
}

func checkReferences(p *program, producers map[string]int, everSet map[string]bool, report func(Finding)) {
	var loops int
	var available = map[string]bool{}
	var use = func(action Action, visible *scope) {
		var seen = map[string]bool{}
		walkReferences(action.Params, func(ref map[string]any) {
			var id, _ = ref["OutputUUID"].(string)
			var name, _ = ref["VariableName"].(string)
			var key = id + "/" + name
			if seen[key] {
				return
			}
			seen[key] = true
			switch ref["Type"] {
			case "ActionOutput":
				var label, _ = ref["OutputName"].(string)
				if label == "" || strings.Contains(label, "_cherri_") {
					label = "an action's output"
				} else {
					label = fmt.Sprintf("%q", label)
				}
				var producer, exists = producers[id]
				if !exists {
					report(Finding{Code: "E_MISSING_REFERENCE", Severity: SeverityError, Action: action.Index,
						Message: fmt.Sprintf("Uses %s, but no action produces it.", label)})
				} else if !available[id] {
					report(Finding{Code: "E_REFERENCE_ORDER", Severity: SeverityError, Action: action.Index,
						Message: fmt.Sprintf("Uses %s before action %d has produced it.", label, producer+1)})
				} else if !visible.has(id) {
					report(Finding{Code: "W_BRANCH_OUTPUT", Severity: SeverityWarning, Action: action.Index,
						Message: fmt.Sprintf("Uses %s from inside another block (action %d). It is empty whenever that block does not run.", label, producer+1)})
				}
			case "Variable":
				var base = strings.TrimRight(name, " 0123456789")
				if base == "Repeat Item" || base == "Repeat Index" {
					if loops == 0 {
						report(Finding{Code: "E_OUTSIDE_LOOP", Severity: SeverityError, Action: action.Index,
							Message: fmt.Sprintf("%q only exists inside a loop.", name)})
					}
				} else if !everSet[name] {
					report(Finding{Code: "E_UNSET_VARIABLE", Severity: SeverityError, Action: action.Index,
						Message: fmt.Sprintf("Variable %q is never set.", name)})
				}
			}
		})
	}
	var walk func([]node, *scope)
	walk = func(nodes []node, visible *scope) {
		for _, current := range nodes {
			use(current.action, visible)
			if len(current.branches) == 0 {
				if id := current.action.text("UUID"); id != "" {
					available[id], visible.defined[id] = true, true
				}
				continue
			}
			var isLoop = strings.HasPrefix(current.action.short(), "repeat.")
			if isLoop {
				loops++
			}
			for index, item := range current.branches {
				if index > 0 {
					use(item.marker, visible)
				}
				walk(item.body, &scope{defined: map[string]bool{}, parent: visible})
			}
			if isLoop {
				loops--
			}
			if id := current.end.text("UUID"); id != "" {
				available[id], visible.defined[id] = true, true
			}
		}
	}
	walk(p.nodes, &scope{defined: map[string]bool{}})
}

// checkClean rejects anything that belongs only in an agent's debug build.
func checkClean(p *program, report func(Finding)) {
	for _, action := range p.actions {
		var name = action.text("WFVariableName")
		var found = strings.HasPrefix(name, "__cherri_debug") || strings.HasPrefix(name, "__cherri_qa")
		walkReferences(action.Params, func(ref map[string]any) {
			var variable, _ = ref["VariableName"].(string)
			found = found || strings.HasPrefix(variable, "__cherri_debug") || strings.HasPrefix(variable, "__cherri_qa")
		})
		if found {
			report(Finding{Code: "E_DEBUG_LEFTOVER", Severity: SeverityError, Action: action.Index,
				Message: "A debugging action is still in this Shortcut. Build the final version with --build-profile=release."})
		}
	}
}
