package main

import "fmt"

// Apple ran these Text equality controls on macOS 27.3.1. This only narrows
// diagnostics on native rows. It does not remove protective conversions
// from new code or exempt a numeric comparison on the same output.
func nativeTextControl(actions []ShortcutAction, index int, params map[string]any) bool {
	if fmt.Sprint(params["WFCondition"]) != "4" || params["WFNumberValue"] != nil || params["WFConditions"] != nil {
		return false
	}
	if _, literal := params["WFConditionalActionString"].(string); !literal {
		return false
	}
	input, _ := params["WFInput"].(map[string]any)
	ref, ok := readNumberReference(input["Variable"])
	if !ok || ref.Name == "" || ref.Variable || ref.Last != "" {
		return false
	}
	for i := index - 1; i >= 0; i-- {
		action := actions[i]
		p := action.WFWorkflowActionParameters
		if p["UUID"] != ref.Name {
			continue
		}
		switch action.WFWorkflowActionIdentifier {
		case "is.workflow.actions.base64encode":
			return p["WFEncodeMode"] != "Decode"
		case "is.workflow.actions.getvariable":
			return true
		case "is.workflow.actions.conditional", "is.workflow.actions.repeat.count":
			// The measured outputs were Text. Do not generalize that
			// result to the numeric arms of an exact-equality helper.
			return fmt.Sprint(p["WFControlFlowMode"]) == "2" && i > 0 && actions[i-1].WFWorkflowActionIdentifier == "is.workflow.actions.gettext"
		}
		return false
	}
	return false
}
