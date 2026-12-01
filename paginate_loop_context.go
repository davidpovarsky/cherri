package main

import "fmt"

// Ordinary macro calls already receive the emitted native prefix. Derive their
// scope from that prefix so action-valued loop headers remain outside the loop
// they will feed, and nested page/selector callbacks include their real helpers.
func paginateOpenRepeatDepth(prior []ShortcutAction) (int, error) {
	type loop struct{ id, kind string }
	var stack []loop
	seen := map[string]bool{}
	for _, action := range prior {
		kind := action.WFWorkflowActionIdentifier
		if kind != "is.workflow.actions.repeat.count" && kind != "is.workflow.actions.repeat.each" {
			continue
		}
		p := action.WFWorkflowActionParameters
		id, _ := p["GroupingIdentifier"].(string)
		if id == "" {
			return 0, fmt.Errorf("E_PAGINATE_LOOP_CONTEXT: missing native loop group")
		}
		switch fmt.Sprint(p["WFControlFlowMode"]) {
		case "0":
			if seen[id] {
				return 0, fmt.Errorf("E_PAGINATE_LOOP_CONTEXT: duplicate native loop group")
			}
			seen[id] = true
			stack = append(stack, loop{id, kind})
		case "2":
			if len(stack) == 0 || stack[len(stack)-1] != (loop{id, kind}) {
				return 0, fmt.Errorf("E_PAGINATE_LOOP_CONTEXT: unmatched native loop end")
			}
			stack = stack[:len(stack)-1]
		default:
			return 0, fmt.Errorf("E_PAGINATE_LOOP_CONTEXT: invalid native loop mode")
		}
	}
	return len(stack), nil
}
