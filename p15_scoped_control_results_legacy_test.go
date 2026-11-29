package main

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var p15LegacyControlPrivateName = regexp.MustCompile("^__cherri_block_[0-9a-fA-F]{32}_[1-9][0-9]*$")
var p15LegacyControlForwardName = regexp.MustCompile("^__cherri_block_[0-9a-fA-F]{32}_forward$")

func p15LegacyControlCloneValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		copy := make(map[string]any, len(v))
		for key, item := range v {
			copy[key] = p15LegacyControlCloneValue(item)
		}
		return copy
	case []any:
		copy := make([]any, len(v))
		for i, item := range v {
			copy[i] = p15LegacyControlCloneValue(item)
		}
		return copy
	default:
		// Native plist scalars retain their original Go types.
		return value
	}
}

func p15LegacyControlClone(actions []ShortcutAction) []ShortcutAction {
	copy := append([]ShortcutAction(nil), actions...)
	for i := range copy {
		if copy[i].WFWorkflowActionParameters != nil {
			copy[i].WFWorkflowActionParameters = p15LegacyControlCloneValue(copy[i].WFWorkflowActionParameters).(map[string]any)
		}
	}
	return copy
}

func p15LegacyControlEnd(action ShortcutAction) bool {
	switch action.WFWorkflowActionIdentifier {
	case "is.workflow.actions.conditional", "is.workflow.actions.choosefrommenu",
		"is.workflow.actions.repeat.count", "is.workflow.actions.repeat.each":
	default:
		return false
	}
	switch mode := action.WFWorkflowActionParameters["WFControlFlowMode"].(type) {
	case uint64:
		return mode == 2
	case int64:
		return mode == 2
	case int:
		return mode == 2
	case float64:
		return mode == 2
	}
	return false
}

// Control result labels have no CustomOutputName field on their native End
// action. Normalize only the consistent display label of that exact producer,
// after checking private scoped names and one-to-one producer identity. UUID
// edges, literal strings, all native parameter fields and scalar types remain.
func p15LegacyControlCanonical(actions []ShortcutAction, scoped bool, prefix int) (any, error) {
	actions = p15LegacyControlClone(actions)
	controls := map[string]int{}
	for i, action := range actions {
		if p15LegacyControlEnd(action) {
			if id, okay := action.WFWorkflowActionParameters["UUID"].(string); okay && id != "" {
				controls[id] = i
			}
		}
	}
	labels, owners := map[string]string{}, map[string]string{}
	var walk func(any) error
	walk = func(value any) error {
		switch v := value.(type) {
		case map[string]any:
			if v["Type"] == "ActionOutput" {
				id, _ := v["OutputUUID"].(string)
				if at, found := controls[id]; found {
					name, okay := v["OutputName"].(string)
					if !okay || name == "" || (scoped && at >= prefix && !p15LegacyControlPrivateName.MatchString(name)) {
						return fmt.Errorf("control output lost its original lexical label")
					}
					if old, found := labels[id]; found && old != name {
						return fmt.Errorf("one control producer has conflicting labels")
					}
					if owner, found := owners[name]; found && owner != id {
						return fmt.Errorf("distinct control producers share one lexical label")
					}
					labels[id], owners[name] = name, id
					v["OutputName"] = fmt.Sprintf("control_output_%d", at)
				}
			}
			for _, child := range v {
				if err := walk(child); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range v {
				if err := walk(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, action := range actions {
		if err := walk(action.WFWorkflowActionParameters); err != nil {
			return nil, err
		}
	}
	return p15MeasureVoidCanonicalGraph(actions)
}

// Compare a bare value-producing measure with its real ordinary Legacy body
// and getVariable(result). Validate the complete native wrapper first; only its
// exact input boundary, timer lifecycle and final forwarding UUID/name are
// projected. The real final WFVariable edge and every authored action remain.
func p15LegacyControlGraphError(actual, ordinary []ShortcutAction, prefix int, profile BuildProfile) error {
	var err error
	actual, err = p15MeasureProjectInput(actual, 1, profile)
	if err != nil {
		return err
	}
	actual = p15LegacyControlClone(actual)
	n := len(actual)
	if n <= prefix+1 {
		return fmt.Errorf("incomplete scoped control value")
	}
	last := actual[n-1]
	p := last.WFWorkflowActionParameters
	id, _ := p["UUID"].(string)
	name, _ := p["CustomOutputName"].(string)
	if last.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" ||
		len(p) != 3 || id == "" || !p15LegacyControlForwardName.MatchString(name) {
		return fmt.Errorf("scoped result lost its exact final native forwarding action")
	}
	if err := p15MeasureVoidAllowedKeys(p, "WFVariable", "UUID", "CustomOutputName"); err != nil {
		return err
	}
	result, err := p15MeasureVoidAttachment(p["WFVariable"])
	if err != nil || len(result) != 3 || result["Type"] != "ActionOutput" {
		return fmt.Errorf("scoped control result lost its uncoerced ActionOutput")
	}
	producer := -1
	for i, action := range actual[:n-1] {
		if action.WFWorkflowActionParameters["UUID"] == result["OutputUUID"] {
			producer = i
		}
	}
	if producer < prefix || !p15LegacyControlEnd(actual[producer]) {
		return fmt.Errorf("scoped result does not reference its original native control End")
	}
	label, _ := result["OutputName"].(string)
	if !p15LegacyControlPrivateName.MatchString(label) ||
		!strings.HasPrefix(label, strings.TrimSuffix(name, "_forward")+"_") {
		return fmt.Errorf("scoped control result escaped its private lexical binding")
	}
	// The original ordinary getVariable(result) has these same native input
	// parameters but no wrapper-owned producer identity.
	last.WFWorkflowActionParameters = map[string]any{"WFVariable": p["WFVariable"]}
	actual[n-1] = last
	if profile == BuildProfileDebug {
		stop := n - 4
		if prefix < 0 || stop <= prefix || producer <= prefix || producer >= stop {
			return fmt.Errorf("Debug timer does not bracket the complete scoped control body")
		}
		start, end := actual[prefix], actual[stop]
		sp, ep := start.WFWorkflowActionParameters, end.WFWorkflowActionParameters
		key, _ := sp["WFVariableName"].(string)
		if start.WFWorkflowActionIdentifier != "is.workflow.actions.setvariable" ||
			!p15ConditionalTimerName.MatchString(key) {
			return fmt.Errorf("Debug control wrapper lost its leading timer")
		}
		if err := p15MeasureVoidAllowedKeys(sp, "WFVariableName", "WFInput", "UUID", "CustomOutputName"); err != nil {
			return err
		}
		clock, err := p15MeasureVoidAttachment(sp["WFInput"])
		if err != nil || len(clock) != 1 || clock["Type"] != "CurrentDate" {
			return fmt.Errorf("Debug control wrapper lost exact CurrentDate")
		}
		if end.WFWorkflowActionIdentifier != "is.workflow.actions.gettimebetweendates" {
			return fmt.Errorf("Debug control wrapper lost its elapsed operation")
		}
		if err := p15MeasureVoidAllowedKeys(ep, "WFTimeUntilFromDate", "WFInput", "WFTimeUntilUnit", "UUID", "CustomOutputName"); err != nil {
			return err
		}
		from, err := p15MeasureVoidDateString(ep["WFTimeUntilFromDate"])
		if err != nil {
			return err
		}
		to, err := p15MeasureVoidDateString(ep["WFInput"])
		if err != nil || len(from) != 2 || from["Type"] != "Variable" || from["VariableName"] != key ||
			len(to) != 1 || to["Type"] != "CurrentDate" || ep["WFTimeUntilUnit"] != "Seconds" {
			return fmt.Errorf("Debug control timer changed endpoint, unit or original start")
		}
		elapsed, _ := ep["UUID"].(string)
		if elapsed == "" {
			return fmt.Errorf("Debug elapsed producer has no UUID")
		}
		for offset, field := range []string{"WFInput", "WFVariable"} {
			row := actual[stop+1+offset]
			rp := row.WFWorkflowActionParameters
			if offset == 0 {
				if row.WFWorkflowActionIdentifier != "is.workflow.actions.appendvariable" || rp["WFVariableName"] != "__cherri_debug_log" {
					return fmt.Errorf("Debug elapsed log changed")
				}
				if err := p15MeasureVoidAllowedKeys(rp, "WFInput", "WFVariableName", "UUID", "CustomOutputName"); err != nil {
					return err
				}
			} else {
				if row.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
					return fmt.Errorf("Debug elapsed forwarding changed")
				}
				if err := p15MeasureVoidAllowedKeys(rp, "WFVariable", "UUID", "CustomOutputName"); err != nil {
					return err
				}
			}
			ref, err := p15MeasureVoidAttachment(rp[field])
			if err != nil || len(ref) != 3 || ref["Type"] != "ActionOutput" ||
				ref["OutputUUID"] != elapsed || ref["OutputName"] != "Time Between Dates" {
				return fmt.Errorf("Debug diagnostics lost the exact elapsed producer")
			}
		}
		body := append([]ShortcutAction(nil), actual[:prefix]...)
		body = append(body, actual[prefix+1:stop]...)
		actual = append(body, last)
	}
	actualGraph, err := p15LegacyControlCanonical(actual, true, prefix)
	if err != nil {
		return err
	}
	ordinaryGraph, err := p15LegacyControlCanonical(ordinary, false, prefix)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(actualGraph, ordinaryGraph) {
		return fmt.Errorf("complete scoped control graph changed:\ngot %#v\nwant %#v", actualGraph, ordinaryGraph)
	}
	return nil
}

type p15LegacyControlCase struct {
	name, prefix, ordinaryPrefix, body, ordinaryBody string
	prefixActions, randomCalls                       int
}

func p15LegacyControlCases() []p15LegacyControlCase {
	return []p15LegacyControlCase{
		{"if_else", "", "", "const result = if 1 == 1 {\ntext(\"YES\")\n} else {\ntext(\"NO\")\n}\n", "const result = if 1 == 1 {\ntext(\"YES\")\n} else {\ntext(\"NO\")\n}\n", 0, 0},
		{"menu_two", "", "", "const prompt = text(\"PROMPT\")\nconst result = menu prompt {\nitem \"one\":\ntext(\"ONE\")\nitem \"two\":\ntext(\"TWO\")\n}\n", "const prompt = text(\"PROMPT\")\nconst result = menu prompt {\nitem \"one\":\ntext(\"ONE\")\nitem \"two\":\ntext(\"TWO\")\n}\n", 0, 0},
		{"repeat_0", "", "", "const result = repeat index for 0 {\ntext(\"INDEX:{index}\")\n}\n", "const result = repeat index for 0 {\ntext(\"INDEX:{index}\")\n}\n", 0, 0},
		{"repeat_2", "", "", "const result = repeat index for 2 {\ntext(\"INDEX:{index}\")\n}\n", "const result = repeat index for 2 {\ntext(\"INDEX:{index}\")\n}\n", 0, 0},
		{"for_0", "", "", "@items = []\nconst result = for item in @items {\ntext(\"ITEM:{item}\")\n}\n", "@items = []\nconst result = for item in @items {\ntext(\"ITEM:{item}\")\n}\n", 0, 0},
		{"for_2", "", "", "@items = [\"A\", \"B\"]\nconst result = for item in @items {\ntext(\"ITEM:{item}\")\n}\n", "@items = [\"A\", \"B\"]\nconst result = for item in @items {\ntext(\"ITEM:{item}\")\n}\n", 0, 0},
		{"random_condition_once", "", "", "const result = if randomNumber(1, 2) == 1 {\ntext(\"YES\")\n} else {\ntext(\"NO\")\n}\n", "const result = if randomNumber(1, 2) == 1 {\ntext(\"YES\")\n} else {\ntext(\"NO\")\n}\n", 0, 1},
		{"nested_forms", "", "", "const result = menu \"CHOOSE\" {\nitem \"count\":\nconst counted = repeat index for 2 {\nconst selected = if index == 1 {\ntext(\"FIRST\")\n} else {\ntext(\"OTHER\")\n}\ngetVariable(selected)\n}\ngetVariable(counted)\nitem \"each\":\n@items = [\"A\", \"B\"]\nconst each = for item in @items {\ntext(\"ITEM:{item}\")\n}\ngetVariable(each)\n}\n", "const result = menu \"CHOOSE\" {\nitem \"count\":\nconst counted = repeat index for 2 {\nconst selected = if index == 1 {\ntext(\"FIRST\")\n} else {\ntext(\"OTHER\")\n}\ngetVariable(selected)\n}\ngetVariable(counted)\nitem \"each\":\n@items = [\"A\", \"B\"]\nconst each = for item in @items {\ntext(\"ITEM:{item}\")\n}\ngetVariable(each)\n}\n", 0, 0},
		{"captured_shadow", "const result = text(\"OUTER\")\n", "const captured = text(\"OUTER\")\n", "const result = if result == \"OUTER\" {\ntext(\"שלום😀 THEN:{result}\")\n} else {\ntext(\"ELSE:{result}\")\n}\ntext(\"AFTER:{result}\")\n", "const result = if captured == \"OUTER\" {\ntext(\"שלום😀 THEN:{captured}\")\n} else {\ntext(\"ELSE:{captured}\")\n}\ntext(\"AFTER:{result}\")\n", 1, 0},
		{"branch_shadow", "", "", "const value = text(\"LOCAL\")\nconst result = if 1 == 1 {\nconst value = if value == \"LOCAL\" {\ntext(\"INNER:{value}\")\n} else {\ntext(\"INNER_ELSE:{value}\")\n}\ntext(\"NEW:{value}\")\n} else {\ntext(\"OTHER:{value}\")\n}\ntext(\"OUTER:{value}\")\n", "const local = text(\"LOCAL\")\nconst result = if 1 == 1 {\nconst inner = if local == \"LOCAL\" {\ntext(\"INNER:{local}\")\n} else {\ntext(\"INNER_ELSE:{local}\")\n}\ntext(\"NEW:{inner}\")\n} else {\ntext(\"OTHER:{local}\")\n}\ntext(\"OUTER:{local}\")\n", 0, 0},
		{"repeat_index_result_name", "", "", "const result = repeat result for 2 {\ntext(\"INDEX:{result}\")\n}\n", "const result = repeat index for 2 {\ntext(\"INDEX:{index}\")\n}\n", 0, 0},
		{"for_item_result_name", "", "", "@items = [\"A\", \"B\"]\nconst result = for result in @items {\ntext(\"ITEM:{result}\")\n}\n", "@items = [\"A\", \"B\"]\nconst result = for item in @items {\ntext(\"ITEM:{item}\")\n}\n", 0, 0},
		{"control_reference_snapshot", "", "", "const result = if 1 == 1 {\ntext(\"VALUE\")\n} else {\ntext(\"OTHER\")\n}\nconst saved = result\ntext(\"SAVED:{saved}\")\n", "const result = if 1 == 1 {\ntext(\"VALUE\")\n} else {\ntext(\"OTHER\")\n}\nconst saved = getVariable(result)\ntext(\"SAVED:{saved}\")\n", 0, 0},
		{"control_shadows_control", "", "", "const value = if 1 == 1 {\ntext(\"OUTER\")\n} else {\ntext(\"OTHER\")\n}\nconst result = if 1 == 1 {\nconst value = if value == \"OUTER\" {\ntext(\"INNER:{value}\")\n} else {\ntext(\"INNER_ELSE:{value}\")\n}\ntext(\"NEW:{value}\")\n} else {\ngetVariable(value)\n}\n", "const captured = if 1 == 1 {\ntext(\"OUTER\")\n} else {\ntext(\"OTHER\")\n}\nconst result = if 1 == 1 {\nconst inner = if captured == \"OUTER\" {\ntext(\"INNER:{captured}\")\n} else {\ntext(\"INNER_ELSE:{captured}\")\n}\ntext(\"NEW:{inner}\")\n} else {\ngetVariable(captured)\n}\n", 0, 0},
		{"repeat_alias_header_shadow", "", "", "const result = repeat item for 2 {\nif item == 1 {\nconst item = if item == 1 {\ntext(\"FIRST:{item}\")\n} else {\ntext(\"LATER:{item}\")\n}\ngetVariable(item)\n} else {\ntext(\"OTHER:{item}\")\n}\ntext(\"AFTER:{item}\")\n}\n", "const result = repeat index for 2 {\nif index == 1 {\nconst inner = if index == 1 {\ntext(\"FIRST:{index}\")\n} else {\ntext(\"LATER:{index}\")\n}\ngetVariable(inner)\n} else {\ntext(\"OTHER:{index}\")\n}\ntext(\"AFTER:{index}\")\n}\n", 0, 0},
		{"for_alias_header_shadow", "", "", "@items = [\"A\", \"B\"]\nconst result = for item in @items {\nif item == \"A\" {\nconst item = if item == \"A\" {\ntext(\"FIRST:{item}\")\n} else {\ntext(\"LATER:{item}\")\n}\ngetVariable(item)\n} else {\ntext(\"OTHER:{item}\")\n}\ntext(\"AFTER:{item}\")\n}\n", "@items = [\"A\", \"B\"]\nconst result = for element in @items {\nif element == \"A\" {\nconst inner = if element == \"A\" {\ntext(\"FIRST:{element}\")\n} else {\ntext(\"LATER:{element}\")\n}\ngetVariable(inner)\n} else {\ntext(\"OTHER:{element}\")\n}\ntext(\"AFTER:{element}\")\n}\n", 0, 0},
	}
}

func p15LegacyControlCompile(t *testing.T, tc p15LegacyControlCase, profile BuildProfile) ([]ShortcutAction, []ShortcutAction) {
	t.Helper()
	source := tc.prefix + "measure(\"P15_SCOPED_CONTROL\") {\n" + tc.body + "yield result\n}\n"
	ordinarySource := tc.ordinaryPrefix + tc.ordinaryBody + "getVariable(result)\n"
	ordinary, err := compileBuildProfileFixture(t, ordinarySource, true, profile)
	if err != nil {
		t.Fatalf("ordinary authored control did not compile: %v", err)
	}
	actual, err := compileBuildProfileFixture(t, source, true, profile)
	if err != nil {
		t.Fatalf("scoped control did not compile: %v", err)
	}
	return actual, ordinary
}

func TestP15LegacyScopedControlResultGraphs(t *testing.T) {
	cases := p15LegacyControlCases()
	if len(cases) != 16 {
		t.Fatalf("control composition inventory changed: %d", len(cases))
	}
	for _, tc := range cases {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				actual, ordinary := p15LegacyControlCompile(t, tc, profile)
				if err := p15LegacyControlGraphError(actual, ordinary, tc.prefixActions, profile); err != nil {
					t.Fatal(err)
				}
				if got := len(p15ActionsNamed(actual, "number.random")); got != tc.randomCalls {
					t.Fatalf("authored condition evaluation changed: got %d random producers, want %d", got, tc.randomCalls)
				}
			})
		}
	}
}

func TestP15LegacyScopedControlResultStatementTail(t *testing.T) {
	for name, body := range map[string]string{
		"bound_tail":        "const result = if 1 == 1 {\ntext(\"BOUND\")\n}\n",
		"nested_bound_tail": "if 1 == 1 {\nconst result = repeat index for 2 {\ntext(\"BOUND\")\n}\n}\n",
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(name+"/"+string(profile), func(t *testing.T) {
				actual, err := compileBuildProfileFixture(t, p15MeasureVoidWrapped(body), true, profile)
				if err != nil {
					t.Fatal(err)
				}
				ordinary, err := compileBuildProfileFixture(t, p15MeasureVoidFlat(body), true, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15MeasureVoidGraphError(actual, ordinary, 1, profile); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15LegacyScopedControlResultIsolation(t *testing.T) {
	for _, tc := range []struct{ name, source, diagnostic string }{
		{"unbound_header", "measure(\"scope\") {\nconst result = if result == \"VALUE\" {\ntext(\"YES\")\n}\nyield result\n}\n", "Undefined reference 'result'"},
		{"unbound_branch", "measure(\"scope\") {\nconst result = if 1 == 1 {\ntext(\"{result}\")\n}\nyield result\n}\n", "Undefined inline reference 'result'"},
		{"escape_body", "measure(\"scope\") {\nconst result = if 1 == 1 {\ntext(\"YES\")\n}\nyield result\n}\ngetVariable(result)\n", "Undefined reference 'result'"},
		{"escape_branch", "measure(\"scope\") {\nif 1 == 1 {\nconst hidden = if 1 == 1 {\ntext(\"YES\")\n}\ngetVariable(hidden)\n}\nyield hidden\n}\n", "Undefined reference 'hidden'"},
		{"escape_menu_case", "measure(\"scope\") {\nconst result = menu \"CHOOSE\" {\nitem \"first\":\nconst hidden = if 1 == 1 {\ntext(\"YES\")\n}\ngetVariable(hidden)\nitem \"second\":\ngetVariable(hidden)\n}\nyield result\n}\n", "Undefined reference 'hidden'"},
		{"same_scope_redeclaration", "measure(\"scope\") {\nconst result = if 1 == 1 {\ntext(\"YES\")\n}\nconst result = repeat index for 2 {\ntext(\"OTHER\")\n}\nyield result\n}\n", "E_BLOCK_REDECLARATION"},
		{"mutable_control_result", "measure(\"scope\") {\n@result = if 1 == 1 {\ntext(\"YES\")\n}\nyield @result\n}\n", "Control flow output must be a constant"},
		{"nested_yield_still_rejected", "measure(\"scope\") {\nconst result = if 1 == 1 {\nyield \"YES\"\n}\nyield result\n}\n", "E_BLOCK_EARLY_YIELD"},
		{"implicit_control_tail_still_rejected", "measure(\"scope\") {\nif 1 == 1 {\ntext(\"YES\")\n}\n}\n", "E_BLOCK_CONTROL_RESULT"},
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				_, err := compileBuildProfileFixture(t, tc.source, true, profile)
				if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
					t.Fatalf("want %q, got %v", tc.diagnostic, err)
				}
			})
		}
	}
}

func TestP15LegacyScopedControlResultGraphFaults(t *testing.T) {
	tc := p15LegacyControlCases()[0]
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			actual, ordinary := p15LegacyControlCompile(t, tc, profile)
			verify := func(actions []ShortcutAction) error {
				return p15LegacyControlGraphError(actions, ordinary, tc.prefixActions, profile)
			}
			if err := verify(actual); err != nil {
				t.Fatalf("healthy whole graph before mutation: %v", err)
			}
			result, err := p15MeasureVoidAttachment(actual[len(actual)-1].WFWorkflowActionParameters["WFVariable"])
			if err != nil {
				t.Fatal(err)
			}
			control, text, other := -1, -1, -1
			for i, action := range actual[:len(actual)-1] {
				p := action.WFWorkflowActionParameters
				if p["UUID"] == result["OutputUUID"] {
					control = i
				}
				if action.WFWorkflowActionIdentifier == "is.workflow.actions.gettext" && p["WFTextActionText"] == "YES" {
					text = i
				}
				if id, okay := p["UUID"].(string); okay && id != "" && !p15LegacyControlEnd(action) {
					other = i
				}
			}
			if control < 0 || text < 0 || other < 0 {
				t.Fatal("healthy fixture lost control, branch, or independent producer")
			}
			faults := []string{
				"drop_control_end", "duplicate_branch_action", "changed_branch_payload",
				"foreign_result", "wrong_existing_result", "control_group_mismatch",
				"public_result_label", "extra_control_parameter", "duplicate_uuid", "control_mode_scalar_type",
			}
			if profile == BuildProfileDebug {
				faults = append(faults, "wrong_elapsed_unit", "wrong_elapsed_origin")
			}
			for _, fault := range faults {
				t.Run(fault, func(t *testing.T) {
					bad := p15LegacyControlClone(actual)
					final := bad[len(bad)-1].WFWorkflowActionParameters
					ref, err := p15MeasureVoidAttachment(final["WFVariable"])
					if err != nil {
						t.Fatal(err)
					}
					switch fault {
					case "drop_control_end":
						bad = append(bad[:control], bad[control+1:]...)
					case "duplicate_branch_action":
						extra := p15LegacyControlClone([]ShortcutAction{bad[text]})[0]
						bad = append(bad[:text], append([]ShortcutAction{extra}, bad[text:]...)...)
					case "changed_branch_payload":
						bad[text].WFWorkflowActionParameters["WFTextActionText"] = "CHANGED"
					case "foreign_result":
						ref["OutputUUID"] = "UNRELATED_PRODUCER"
					case "wrong_existing_result":
						ref["OutputUUID"] = bad[other].WFWorkflowActionParameters["UUID"]
					case "control_group_mismatch":
						bad[control].WFWorkflowActionParameters["GroupingIdentifier"] = "UNRELATED_GROUP"
					case "public_result_label":
						ref["OutputName"] = "result"
					case "extra_control_parameter":
						bad[control].WFWorkflowActionParameters["UnexpectedValue"] = "UNREVIEWED"
					case "duplicate_uuid":
						bad[text].WFWorkflowActionParameters["UUID"] = result["OutputUUID"]
					case "control_mode_scalar_type":
						bad[control].WFWorkflowActionParameters["WFControlFlowMode"] = "2"
					case "wrong_elapsed_unit", "wrong_elapsed_origin":
						for i := range bad {
							if bad[i].WFWorkflowActionIdentifier != "is.workflow.actions.gettimebetweendates" {
								continue
							}
							if fault == "wrong_elapsed_unit" {
								bad[i].WFWorkflowActionParameters["WFTimeUntilUnit"] = "Minutes"
							} else {
								bad[i].WFWorkflowActionParameters["WFTimeUntilFromDate"] = p15FunctionVariable("UNRELATED_START")
							}
						}
					}
					if verify(bad) == nil {
						t.Fatalf("complete graph oracle accepted %s", fault)
					}
				})
			}
		})
	}
}
