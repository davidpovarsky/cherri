package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type p15CacheRepeatCapture struct {
	action, depth int
}

// Check the emitted native control stack, not a compiler-maintained counter.
// Only immediate cache helper captures are checked: authored code may still
// intentionally read an outer loop variable inside a nested loop.
func p15CacheRepeatBindings(actions []ShortcutAction) ([]p15CacheRepeatCapture, error) {
	type group struct{ id, kind string }
	var stack []group
	var captures []p15CacheRepeatCapture
	seen := map[string]bool{}
	for index, action := range actions {
		p := action.WFWorkflowActionParameters
		id, control := p["GroupingIdentifier"].(string)
		if !control {
			continue
		}
		kind := strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.")
		switch fmt.Sprint(p["WFControlFlowMode"]) {
		case "0":
			if id == "" || seen[id] {
				return nil, fmt.Errorf("duplicate or missing native group")
			}
			seen[id] = true
			stack = append(stack, group{id, kind})
			if kind != "repeat.each" || index+1 >= len(actions) {
				continue
			}
			next := actions[index+1]
			output, _ := next.WFWorkflowActionParameters["CustomOutputName"].(string)
			if !strings.HasPrefix(output, "__cherri_cache_") && !strings.HasPrefix(output, "__cherri_block_") {
				continue
			}
			if next.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
				return nil, fmt.Errorf("cache repeat item capture is not immediate")
			}
			depth := 0
			for _, parent := range stack {
				if parent.kind == "repeat.each" || parent.kind == "repeat.count" {
					depth++
				}
			}
			raw, err := json.Marshal(next.WFWorkflowActionParameters["WFVariable"])
			if err != nil {
				return nil, err
			}
			var token map[string]any
			if err = json.Unmarshal(raw, &token); err != nil {
				return nil, err
			}
			value, okay := token["Value"].(map[string]any)
			expected := "Repeat Item"
			if depth > 1 {
				expected += fmt.Sprintf(" %d", depth)
			}
			if !okay || token["WFSerializationType"] != "WFTextTokenAttachment" ||
				value["Type"] != "Variable" || value["VariableName"] != expected {
				return nil, fmt.Errorf("cache repeat item at action %d: got %v, want %q", index+1, token, expected)
			}
			captures = append(captures, p15CacheRepeatCapture{index + 1, depth})
		case "1":
			if len(stack) == 0 || stack[len(stack)-1].id != id {
				return nil, fmt.Errorf("unmatched native alternative")
			}
		case "2":
			if len(stack) == 0 || stack[len(stack)-1].id != id || stack[len(stack)-1].kind != kind {
				return nil, fmt.Errorf("unmatched native group end")
			}
			stack = stack[:len(stack)-1]
		default:
			return nil, fmt.Errorf("unknown native group mode")
		}
	}
	if len(stack) != 0 || len(captures) == 0 {
		return nil, fmt.Errorf("unclosed controls or no cache item captures")
	}
	return captures, nil
}

// Bind captures to two distinct actual storage lifecycles. A following cache
// alone must never make a missing header producer appear to pass.
func p15CacheRepeatInvocations(actions []ShortcutAction, captures []p15CacheRepeatCapture, minimum int) error {
	type invocation struct {
		prefix, key string
		start       int
		captures    []p15CacheRepeatCapture
	}
	var calls []invocation
	writes := map[string]int{}
	for index, action := range actions {
		p := action.WFWorkflowActionParameters
		key, _ := p["WFStoredContentKey"].(string)
		switch action.WFWorkflowActionIdentifier {
		case "is.workflow.actions.getstoredcontent":
			name, _ := p["CustomOutputName"].(string)
			uuid, _ := p["UUID"].(string)
			prefix, okay := strings.CutSuffix(name, "_"+uuid)
			if !okay || uuid == "" || prefix == "" || key == "" {
				return fmt.Errorf("cache lifecycle has no original producer identity")
			}
			for _, previous := range calls {
				if previous.prefix == prefix || previous.key == key {
					return fmt.Errorf("cache target and following lifecycle are not distinct")
				}
			}
			calls = append(calls, invocation{prefix: prefix, key: key, start: index})
		case "is.workflow.actions.setstoredcontent":
			writes[key]++
		}
	}
	if len(calls) != 2 || len(writes) != 2 {
		return fmt.Errorf("missing target or following cache lifecycle: reads=%d writes=%d", len(calls), len(writes))
	}
	for _, capture := range captures {
		name, _ := actions[capture.action].WFWorkflowActionParameters["CustomOutputName"].(string)
		owner := -1
		for index := range calls {
			if strings.HasPrefix(name, calls[index].prefix+"_") {
				owner = index
				break
			}
		}
		if owner < 0 {
			return fmt.Errorf("cache capture has no original lifecycle")
		}
		calls[owner].captures = append(calls[owner].captures, capture)
	}
	for index, call := range calls {
		if writes[call.key] != 1 || len(call.captures) == 0 {
			return fmt.Errorf("cache lifecycle %d is incomplete", index)
		}
		maxDepth := 0
		for _, capture := range call.captures {
			if capture.action <= call.start || (index == 0 && capture.action >= calls[1].start) {
				return fmt.Errorf("cache capture is outside its original lifecycle")
			}
			if index == 1 && capture.depth != 1 {
				return fmt.Errorf("following cache inherited an enclosing loop")
			}
			if capture.depth > maxDepth {
				maxDepth = capture.depth
			}
		}
		if index == 0 && maxDepth < minimum {
			return fmt.Errorf("target cache lost its nested context: %v", call.captures)
		}
	}
	return nil
}

func p15CacheRepeatContextSource(context, shape string, legacy bool) string {
	decl, header := "let", "shortcut \"cache repeat context\" {version:\"27\"}\n"
	if legacy {
		decl, header = "const", "#define version 27\n"
	}
	call := func(key, value string) string {
		return p15TypedSelectorCacheCall(key, 300, legacy) + " {\n" + value + "\n}\n"
	}
	value, consumer := "yield 0", "getVariable(cached)\n"
	if shape == "selected_numbers" {
		value = decl + " rows=" + p15TypedSelectorCall("url", "number", 3, 6) +
			" { item in\nyield item\n}\nyield rows"
		consumer = "getVariable(count(cached))\n"
	}
	cached := decl + " cached=" + call("loop-context", value) + consumer + "nothing()\n"
	var body string
	switch context {
	case "top":
		body = cached
	case "repeat":
		body = "repeat outer for 2 {\n" + cached + "}\n"
	case "each":
		body = "for outer in [1,2] {\n" + cached + "}\n"
	case "mixed":
		body = "repeat outer for 2 {\nfor inner in [1,2] {\n" + cached + "}\n}\n"
	case "page", "page_repeat":
		inside := cached
		if context == "page_repeat" {
			inside = "repeat inner for 2 {\n" + cached + "}\n"
		}
		body = decl + " pages=paginate(\"https://example.invalid/pages/one.json\",\"items\",\"next\",3,6) { page in\n" + inside + "wait(0)\n}\n"
	case "selector", "selector_repeat":
		inside := cached
		if context == "selector_repeat" {
			inside = "repeat inner for 2 {\n" + cached + "}\n"
		}
		body = decl + " selected=" + p15TypedSelectorCall("url", "number", 3, 6) +
			" { item in\n" + inside + "yield 0\n}\n"
	case "count_header", "each_header":
		key, result := "header-count", "yield 2"
		if context == "each_header" {
			key, result = "header-list", value
		}
		operand := strings.TrimSuffix(call(key, result), "\n")
		if !legacy {
			// V2 requires parentheses to distinguish a block-valued control
			// operand from the loop body; the expression itself is unchanged.
			operand = "(" + operand + ")"
		}
		if context == "count_header" {
			body = "repeat outer for " + operand + " {\nnothing()\n}\n"
		} else {
			body = "for outer in " + operand + " {\ngetVariable(outer)\nnothing()\n}\n"
		}
	default:
		panic("unknown authored cache context")
	}
	// A following independent call proves callback/emitter depth is restored.
	return header + body + decl + " after=" + call("after-context", "yield 0") + "getVariable(after)\n"
}

func TestP15CacheRepeatContextGraphs(t *testing.T) {
	cases := []struct {
		context, shape string
		minimumDepth   int
	}{
		{"top", "scalar", 1},
		{"repeat", "scalar", 2},
		{"each", "scalar", 2},
		{"mixed", "scalar", 3},
		{"top", "selected_numbers", 2},
		{"repeat", "selected_numbers", 3},
		{"each", "selected_numbers", 3},
		{"mixed", "selected_numbers", 4},
		{"page", "scalar", 2},
		{"page_repeat", "scalar", 3},
		{"selector", "scalar", 3},
		{"selector_repeat", "scalar", 4},
		{"count_header", "scalar", 1},
		{"each_header", "selected_numbers", 2},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{false, true} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("%s/%s/legacy=%t/%s", tc.context, tc.shape, legacy, profile), func(t *testing.T) {
					source := p15CacheRepeatContextSource(tc.context, tc.shape, legacy)
					actions, err := compileBuildProfileFixture(t, source, legacy, profile)
					if err != nil {
						t.Fatal(err)
					}
					captures, err := p15CacheRepeatBindings(actions)
					if err != nil {
						t.Fatal(err)
					}
					if err := p15CacheRepeatInvocations(actions, captures, tc.minimumDepth); err != nil {
						t.Fatal(err)
					}
					// Corrupt a real capture without changing its producer or
					// control groups. Both a nonexistent item and the original
					// outer-item regression must be rejected.
					for _, wrong := range []string{"Repeat Item 99", "Repeat Item"} {
						chosen := captures[0]
						if wrong == "Repeat Item" {
							found := false
							for _, capture := range captures {
								if capture.depth > 1 {
									chosen, found = capture, true
									break
								}
							}
							if !found {
								continue
							}
						}
						raw, err := json.Marshal(actions)
						if err != nil {
							t.Fatal(err)
						}
						var mutated []ShortcutAction
						if err = json.Unmarshal(raw, &mutated); err != nil {
							t.Fatal(err)
						}
						mutated[chosen.action].WFWorkflowActionParameters["WFVariable"] = map[string]any{
							"WFSerializationType": "WFTextTokenAttachment",
							"Value":               map[string]any{"Type": "Variable", "VariableName": wrong},
						}
						if _, err = p15CacheRepeatBindings(mutated); err == nil || !strings.Contains(err.Error(), "cache repeat item") {
							t.Fatalf("wrong native item %q escaped the oracle: %v", wrong, err)
						}
					}
				})
			}
		}
	}
}
