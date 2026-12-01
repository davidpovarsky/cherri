package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type p15PaginateRepeatCapture struct {
	action, depth int
	prefix        string
}

// Validate the original native group stack independently of compiler counters.
// Authored references may address outer items; these checks select only the
// paginator's own immediate-value captures.
func p15PaginateRepeatBindings(actions []ShortcutAction) ([]p15PaginateRepeatCapture, error) {
	type group struct{ id, kind string }
	var stack []group
	seen := map[string]bool{}
	var captures []p15PaginateRepeatCapture
	for index, action := range actions {
		p := action.WFWorkflowActionParameters
		kind := strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.")
		if id, control := p["GroupingIdentifier"].(string); control {
			switch fmt.Sprint(p["WFControlFlowMode"]) {
			case "0":
				if id == "" || seen[id] {
					return nil, fmt.Errorf("duplicate or missing native group")
				}
				seen[id] = true
				stack = append(stack, group{id, kind})
			case "1":
				if len(stack) == 0 || stack[len(stack)-1].id != id {
					return nil, fmt.Errorf("unmatched native alternative")
				}
			case "2":
				if len(stack) == 0 || stack[len(stack)-1] != (group{id, kind}) {
					return nil, fmt.Errorf("unmatched native group end")
				}
				stack = stack[:len(stack)-1]
			default:
				return nil, fmt.Errorf("unknown native group mode")
			}
		}
		output, _ := p["CustomOutputName"].(string)
		if kind != "getvariable" || !strings.HasPrefix(output, "__cherri_paginate_") {
			continue
		}
		raw, err := json.Marshal(p["WFVariable"])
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
		if !strings.HasPrefix(name, "Repeat Item") {
			continue
		}
		depth, innermost := 0, ""
		for _, parent := range stack {
			if parent.kind == "repeat.count" || parent.kind == "repeat.each" {
				depth++
				innermost = parent.kind
			}
		}
		expected := "Repeat Item"
		if depth > 1 {
			expected += fmt.Sprintf(" %d", depth)
		}
		if depth == 0 || innermost != "repeat.each" || name != expected ||
			token["WFSerializationType"] != "WFTextTokenAttachment" || value["Type"] != "Variable" {
			return nil, fmt.Errorf("paginator repeat item at action %d: got %v, want %q", index, token, expected)
		}
		end := strings.LastIndex(output, "_")
		if end <= len("__cherri_paginate_") {
			return nil, fmt.Errorf("paginator capture lost its call identity")
		}
		captures = append(captures, p15PaginateRepeatCapture{index, depth, output[:end]})
	}
	if len(stack) != 0 || len(captures) == 0 {
		return nil, fmt.Errorf("unclosed controls or no paginator captures")
	}
	return captures, nil
}

func p15PaginateRepeatURL(label, mode string) string {
	url := "https://example.invalid/" + label + "/one.json"
	if mode == "page" {
		url += "?page=1"
	} else if mode == "offset" {
		url += "?offset=0"
	}
	return url
}

func p15PaginateRepeatCall(label, mode string) string {
	// itemKey adds a key loop inside the item loop, in addition to seen URLs
	// and page keys. Non-URL modes also traverse seen continuation markers.
	return fmt.Sprintf("paginate(%q,\"items\",\"next\",3,6,{},%q,nil,\"payload\",\"text\")",
		p15PaginateRepeatURL(label, mode), mode)
}

func p15PaginateRepeatSource(context, mode string, legacy bool) string {
	decl, header := "let", "shortcut \"pagination loop context\" {version:\"27\"}\n"
	if legacy {
		decl, header = "const", "#define version 27\n"
	}
	call := p15PaginateRepeatCall("target", mode)
	inside := decl + " rows=" + call + "\ngetVariable(rows)\nwait(0)\n"
	var body string
	switch context {
	case "top":
		body = inside
	case "repeat":
		body = "repeat outer for 2 {\n" + inside + "}\n"
	case "each":
		body = "for outer in [1,2] {\n" + inside + "}\n"
	case "mixed":
		body = "repeat outer for 2 {\nfor inner in [1,2] {\n" + inside + "}\n}\n"
	case "page", "page_repeat":
		if context == "page_repeat" {
			inside = "repeat inner for 2 {\n" + inside + "}\n"
		}
		body = decl + " pages=paginate(\"https://example.invalid/wrapper/one.json\",\"items\",\"next\",3,6) { page in\n" + inside + "wait(0)\n}\n"
	case "selector", "selector_repeat":
		if context == "selector_repeat" {
			inside = "repeat inner for 2 {\n" + inside + "}\n"
		}
		body = decl + " selected=" + p15TypedSelectorCall("url", "number", 3, 6) +
			" { item in\n" + inside + "yield 0\n}\n"
	case "each_header", "each_header_outer", "each_header_page", "each_header_page_outer":
		if strings.Contains(context, "_page") {
			call += " { page in\ngetVariable(page)\nwait(0)\n}"
			if !legacy {
				call = "(" + call + ")"
			}
		}
		body = "for inner in " + call + " {\ngetVariable(inner)\nwait(0)\n}\n"
		if strings.HasSuffix(context, "_outer") {
			body = "repeat outer for 2 {\n" + body + "}\n"
		}
	case "count_header", "count_header_outer":
		body = "repeat inner for count(" + call + ") {\nwait(0)\n}\n"
		if context == "count_header_outer" {
			body = "for outer in [1,2] {\n" + body + "}\n"
		}
	default:
		panic("unknown pagination loop context")
	}
	return header + body + decl + " after=" + p15PaginateRepeatCall("after", "url") + "\ngetVariable(after)\n"
}

func p15PaginateRepeatCallPrefix(actions []ShortcutAction, url string) (string, error) {
	prefix := ""
	for _, action := range actions {
		p := action.WFWorkflowActionParameters
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.gettext" || p["WFTextActionText"] != url {
			continue
		}
		name, _ := p["CustomOutputName"].(string)
		end := strings.LastIndex(name, "_")
		if prefix != "" || !strings.HasPrefix(name, "__cherri_paginate_") || end <= len("__cherri_paginate_") {
			return "", fmt.Errorf("target paginator is duplicated or lacks its native producer")
		}
		prefix = name[:end]
	}
	if prefix == "" {
		return "", fmt.Errorf("target paginator was not emitted")
	}
	return prefix, nil
}

func TestP15PaginateRepeatContextGraphs(t *testing.T) {
	cases := []struct {
		context, mode          string
		maximumDepth, requests int
	}{
		{"top", "url", 3, 2},
		{"repeat", "url", 4, 2},
		{"each", "url", 4, 2},
		{"mixed", "url", 5, 2},
		{"page", "url", 4, 3},
		{"page_repeat", "url", 5, 3},
		{"selector", "url", 5, 3},
		{"selector_repeat", "url", 6, 3},
		{"each_header", "url", 3, 2},
		{"each_header_outer", "url", 4, 2},
		{"each_header_page", "url", 3, 2},
		{"each_header_page_outer", "url", 4, 2},
		{"count_header", "url", 3, 2},
		{"count_header_outer", "url", 4, 2},
		{"top", "cursor", 3, 2},
		{"mixed", "cursor", 5, 2},
		{"top", "page", 3, 2},
		{"mixed", "page", 5, 2},
		{"top", "offset", 3, 2},
		{"mixed", "offset", 5, 2},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{false, true} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("%s/%s/legacy=%t/%s", tc.context, tc.mode, legacy, profile), func(t *testing.T) {
					actions, err := compileBuildProfileFixture(t, p15PaginateRepeatSource(tc.context, tc.mode, legacy), legacy, profile)
					if err != nil {
						t.Fatal(err)
					}
					captures, err := p15PaginateRepeatBindings(actions)
					if err != nil {
						t.Fatal(err)
					}
					target, err := p15PaginateRepeatCallPrefix(actions, p15PaginateRepeatURL("target", tc.mode))
					if err != nil {
						t.Fatal(err)
					}
					after, err := p15PaginateRepeatCallPrefix(actions, p15PaginateRepeatURL("after", "url"))
					if err != nil || after == target {
						t.Fatalf("independent following paginator missing: %v", err)
					}
					counts, maxima := map[string]int{}, map[string]int{}
					for _, capture := range captures {
						counts[capture.prefix]++
						if capture.depth > maxima[capture.prefix] {
							maxima[capture.prefix] = capture.depth
						}
					}
					wanted := 4
					if tc.mode != "url" {
						wanted++
					}
					if counts[target] != wanted || maxima[target] != tc.maximumDepth || counts[after] != 4 || maxima[after] != 3 {
						t.Fatalf("target or restored loop context missing: target=%d/%d after=%d/%d", counts[target], maxima[target], counts[after], maxima[after])
					}
					requests := 0
					for _, action := range actions {
						if action.WFWorkflowActionIdentifier == "is.workflow.actions.downloadurl" {
							requests++
						}
					}
					if requests != tc.requests {
						t.Fatalf("paginator emitted %d requests, want %d", requests, tc.requests)
					}
					for _, wrong := range []string{"Repeat Item", "Repeat Item 99"} {
						raw, err := json.Marshal(actions)
						if err != nil {
							t.Fatal(err)
						}
						var mutated []ShortcutAction
						if err := json.Unmarshal(raw, &mutated); err != nil {
							t.Fatal(err)
						}
						chosen := captures[0]
						mutated[chosen.action].WFWorkflowActionParameters["WFVariable"] = map[string]any{
							"WFSerializationType": "WFTextTokenAttachment",
							"Value":               map[string]any{"Type": "Variable", "VariableName": wrong},
						}
						if _, err := p15PaginateRepeatBindings(mutated); err == nil || !strings.Contains(err.Error(), "paginator repeat item") {
							t.Fatalf("wrong native item escaped the oracle: %v", err)
						}
					}
				})
			}
		}
	}
}
