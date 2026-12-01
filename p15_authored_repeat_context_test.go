package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type p15AuthoredRepeatCapture struct{ action, depth int }

// Follow actual native groups and the original alias WFInput, including aliases
// renamed by scoped blocks. Compiler counters and source names are not an oracle.
func p15AuthoredRepeatBindings(actions []ShortcutAction, role string) ([]p15AuthoredRepeatCapture, error) {
	type group struct{ id, kind string }
	var stack []group
	var captures []p15AuthoredRepeatCapture
	for index, action := range actions {
		p := action.WFWorkflowActionParameters
		kind := strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.")
		if kind == "repeat.each" || kind == "repeat.count" {
			id, _ := p["GroupingIdentifier"].(string)
			if id == "" {
				return nil, fmt.Errorf("missing authored loop group")
			}
			switch fmt.Sprint(p["WFControlFlowMode"]) {
			case "0":
				stack = append(stack, group{id, kind})
			case "2":
				if len(stack) == 0 || stack[len(stack)-1] != (group{id, kind}) {
					return nil, fmt.Errorf("unmatched authored loop end")
				}
				stack = stack[:len(stack)-1]
			default:
				return nil, fmt.Errorf("invalid authored loop mode")
			}
		}
		if kind != "setvariable" {
			continue
		}
		raw, err := json.Marshal(p["WFInput"])
		if err != nil {
			return nil, err
		}
		var token map[string]any
		if err := json.Unmarshal(raw, &token); err != nil {
			return nil, err
		}
		value, okay := token["Value"].(map[string]any)
		if !okay {
			continue
		}
		name, _ := value["VariableName"].(string)
		if !strings.HasPrefix(name, role) {
			continue
		}
		if len(stack) == 0 {
			return nil, fmt.Errorf("authored alias is outside its loop")
		}
		depth := len(stack)
		expected := role
		if depth > 1 {
			expected += fmt.Sprintf(" %d", depth)
		}
		if name != expected || token["WFSerializationType"] != "WFTextTokenAttachment" || value["Type"] != "Variable" ||
			(role == "Repeat Item" && stack[len(stack)-1].kind != "repeat.each") {
			return nil, fmt.Errorf("authored repeat alias at action %d: got %v, want %q", index, token, expected)
		}
		captures = append(captures, p15AuthoredRepeatCapture{index, depth})
	}
	if len(stack) != 0 {
		return nil, fmt.Errorf("unclosed authored loop")
	}
	return captures, nil
}

func p15AuthoredRepeatSource(context, role string, legacy bool) string {
	decl, header := "let", "shortcut \"authored repeat aliases\" {version:\"27\"}\n"
	if legacy {
		decl, header = "const", "#define version 27\n"
	}
	inside, following := "", ""
	if role == "Repeat Item" {
		inside = "repeat _ for 2 {\nfor middleItem in [\"A\",\"B\"] {\nrepeat _ for 2 {\nfor deepItem in [\"C\"] {\ngetVariable(deepItem)\nwait(0)\n}\n}\nfor innerItem in [\"D\"] {\ngetVariable(innerItem)\nwait(0)\n}\n}\nfor siblingItem in [\"E\"] {\ngetVariable(siblingItem)\nwait(0)\n}\n}\n"
		following = "for afterItem in [\"F\"] {\ngetVariable(afterItem)\nwait(0)\n}\n"
	} else {
		inside = "repeat outerIndex for 2 {\nfor _ in [\"A\",\"B\"] {\nrepeat innerIndex for 3 {\ngetVariable(innerIndex)\nwait(0)\n}\n}\nrepeat siblingIndex for 2 {\ngetVariable(siblingIndex)\nwait(0)\n}\n}\n"
		following = "repeat afterIndex for 2 {\ngetVariable(afterIndex)\nwait(0)\n}\n"
	}
	body := inside
	switch context {
	case "main":
	case "measure":
		body = "measure(\"mixed native aliases\") {\n" + inside + "wait(0)\n}\n"
	case "cache":
		body = decl + " cached=" + p15TypedSelectorCacheCall("mixed-aliases", 300, legacy) + " {\n" + inside + "yield 0\n}\ngetVariable(cached)\n"
	case "page":
		body = decl + " pages=paginate(\"https://example.invalid/aliases/one.json\",\"items\",\"next\",3,6) { page in\n" + inside + "wait(0)\n}\n"
	case "selector":
		body = decl + " selected=" + p15TypedSelectorCall("url", "number", 3, 6) + " { item in\n" + inside + "yield 0\n}\n"
	default:
		panic("unknown authored alias context")
	}
	return header + body + following
}

func TestP15AuthoredMixedRepeatAliases(t *testing.T) {
	for _, context := range []string{"main", "measure", "cache", "page", "selector"} {
		for _, role := range []string{"Repeat Item", "Repeat Index"} {
			for _, legacy := range []bool{false, true} {
				for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
					t.Run(fmt.Sprintf("%s/%s/legacy=%t/%s", context, strings.ReplaceAll(role, " ", "_"), legacy, profile), func(t *testing.T) {
						actions, err := compileBuildProfileFixture(t, p15AuthoredRepeatSource(context, role, legacy), legacy, profile)
						if err != nil {
							t.Fatal(err)
						}
						captures, err := p15AuthoredRepeatBindings(actions, role)
						if err != nil {
							t.Fatal(err)
						}
						count, maximum := 4, 3
						if role == "Repeat Item" {
							count, maximum = 5, 4
						}
						if context == "page" {
							maximum++
						} else if context == "selector" {
							maximum += 2
						}
						actualMaximum := 0
						for _, capture := range captures {
							if capture.depth > actualMaximum {
								actualMaximum = capture.depth
							}
						}
						if len(captures) != count || actualMaximum != maximum || captures[len(captures)-1].depth != 1 {
							t.Fatalf("missing authored aliases or leaked context: %v", captures)
						}
						for _, wrong := range []string{role, role + " 99"} {
							chosen := captures[0]
							if wrong == role {
								for _, capture := range captures {
									if capture.depth > 1 {
										chosen = capture
										break
									}
								}
							}
							raw, err := json.Marshal(actions)
							if err != nil {
								t.Fatal(err)
							}
							var mutated []ShortcutAction
							if err := json.Unmarshal(raw, &mutated); err != nil {
								t.Fatal(err)
							}
							mutated[chosen.action].WFWorkflowActionParameters["WFInput"] = map[string]any{
								"WFSerializationType": "WFTextTokenAttachment",
								"Value":               map[string]any{"Type": "Variable", "VariableName": wrong},
							}
							if _, err := p15AuthoredRepeatBindings(mutated, role); err == nil || !strings.Contains(err.Error(), "authored repeat alias") {
								t.Fatalf("wrong native alias escaped the oracle: %v", err)
							}
						}
					})
				}
			}
		}
	}
}
