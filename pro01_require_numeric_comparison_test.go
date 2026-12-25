package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func pro01RequireNumberBody(raw any) map[string]any {
	attachment, _ := raw.(map[string]any)
	if attachment["WFSerializationType"] != "WFTextTokenAttachment" {
		return nil
	}
	body, _ := attachment["Value"].(map[string]any)
	return body
}

func pro01RequireNumberInput(params map[string]any) map[string]any {
	input, _ := params["WFInput"].(map[string]any)
	if input["Type"] != "Variable" {
		return nil
	}
	return pro01RequireNumberBody(input["Variable"])
}

// The native graph must retain the original Number, require passthrough and
// bound assignment. Only the four paired comparison references gain a native
// Number coercion; this oracle does not claim Apple execution.
func pro01RequireNumberGraph(actions []ShortcutAction, wantCount int) error {
	if len(actions) != wantCount {
		return fmt.Errorf("action count changed: got %d, want %d", len(actions), wantCount)
	}
	producers := map[string]ShortcutAction{}
	required := ""
	for _, action := range actions {
		params := action.WFWorkflowActionParameters
		if id, _ := params["UUID"].(string); id != "" {
			if _, duplicate := producers[id]; duplicate {
				return fmt.Errorf("duplicate producer UUID %s", id)
			}
			producers[id] = action
			if params["CustomOutputName"] == "required" {
				if required != "" || action.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
					return fmt.Errorf("require result producer changed")
				}
				required = id
			}
		}
	}
	if required == "" {
		return fmt.Errorf("require result UUID missing")
	}
	origin := pro01RequireNumberBody(producers[required].WFWorkflowActionParameters["WFVariable"])
	original, found := producers[fmt.Sprint(origin["OutputUUID"])]
	if !found || origin["Type"] != "ActionOutput" || origin["Aggrandizements"] != nil ||
		original.WFWorkflowActionIdentifier != "is.workflow.actions.number" ||
		fmt.Sprint(original.WFWorkflowActionParameters["WFNumberActionNumber"]) != "0" {
		return fmt.Errorf("original Number producer was replaced or transformed")
	}
	assignments := 0
	counts := map[string]int{}
	for _, action := range actions {
		params := action.WFWorkflowActionParameters
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.setvariable" && params["WFVariableName"] == "bound" {
			assignments++
			body := pro01RequireNumberBody(params["WFInput"])
			if body["Type"] != "ActionOutput" || body["OutputUUID"] != required || body["Aggrandizements"] != nil {
				return fmt.Errorf("bound assignment lost the original require result")
			}
		}
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" || p15Int(params["WFControlFlowMode"]) != 0 {
			continue
		}
		body := pro01RequireNumberInput(params)
		target := ""
		switch {
		case body["Type"] == "ActionOutput" && body["OutputName"] == "required":
			target = "required"
			if body["OutputUUID"] != required {
				return fmt.Errorf("comparison uses a substituted require producer")
			}
		case body["Type"] == "Variable" && body["VariableName"] == "bound":
			target = "bound"
		default:
			continue
		}
		code := p15Int(params["WFCondition"])
		if (code != 4 && code != 5) || fmt.Sprint(params["WFNumberValue"]) != "0" {
			return fmt.Errorf("paired comparison changed its operator or zero operand")
		}
		aggs, _ := body["Aggrandizements"].([]any)
		if len(aggs) != 1 {
			return fmt.Errorf("%s condition %d lacks one exact numeric coercion: %v", target, code, body)
		}
		coercion, _ := aggs[0].(map[string]any)
		if len(coercion) != 2 || coercion["Type"] != "WFCoercionVariableAggrandizement" || coercion["CoercionItemClass"] != "WFNumberContentItem" {
			return fmt.Errorf("%s condition %d has a different transformation", target, code)
		}
		counts[fmt.Sprintf("%s/%d", target, code)]++
	}
	if assignments != 1 {
		return fmt.Errorf("got %d bound assignments; want one", assignments)
	}
	for _, key := range []string{"required/4", "required/5", "bound/4", "bound/5"} {
		if counts[key] != 1 {
			return fmt.Errorf("got %d consumers for %s; want one", counts[key], key)
		}
	}
	return nil
}

func pro01RequireNumberNormalize(t *testing.T, actions []ShortcutAction) any {
	t.Helper()
	ids := map[string]string{}
	for index, action := range actions {
		// This source-authored run(name) fixture has no target UUID. The
		// existing Run Shortcut codec generates this placeholder per compile;
		// preserve the complete named target, input and graph around it.
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.runworkflow" {
			workflow, _ := action.WFWorkflowActionParameters["WFWorkflow"].(map[string]any)
			if len(workflow) == 3 && workflow["workflowName"] == "PRO01_SYNTHETIC_NUMBER_NOT_EXECUTED" &&
				action.WFWorkflowActionParameters["WFWorkflowName"] == "PRO01_SYNTHETIC_NUMBER_NOT_EXECUTED" && workflow["isSelf"] == false {
				if id, ok := workflow["workflowIdentifier"].(string); ok && len(id) == 36 {
					if parsed, err := uuid.Parse(id); err == nil && parsed != uuid.Nil {
						ids[id] = fmt.Sprintf("WorkflowPlaceholder_%d", index)
					}
				}
			}
		}
		for _, key := range []string{"UUID", "GroupingIdentifier"} {
			if id, _ := action.WFWorkflowActionParameters[key].(string); id != "" {
				if _, found := ids[id]; !found {
					ids[id] = fmt.Sprintf("%s_%d", key, index)
				}
			}
		}
	}
	data, err := json.Marshal(actions)
	if err != nil {
		t.Fatal(err)
	}
	var tree any
	if err = json.Unmarshal(data, &tree); err != nil {
		t.Fatal(err)
	}
	var visit func(any) any
	visit = func(node any) any {
		switch value := node.(type) {
		case map[string]any:
			for key, child := range value {
				value[key] = visit(child)
			}
		case []any:
			for i, child := range value {
				value[i] = visit(child)
			}
		case string:
			if replacement, found := ids[value]; found {
				return replacement
			}
		}
		return node
	}
	return visit(tree)
}

func TestPRO01RequireNumberOriginalAndSourceGraphs(t *testing.T) {
	t.Run("original_native_fixture", func(t *testing.T) {
		source, err := os.ReadFile("tools/shortcuts-simulator-qa/fixtures/qa-number-comparison-diag-v2.cherri")
		if err != nil {
			t.Fatal(err)
		}
		actions, err := p15RequireConditionCompile(t, string(source), false, BuildProfileDebug)
		if err != nil {
			t.Fatal(err)
		}
		if err = pro01RequireNumberGraph(actions, 89); err != nil {
			t.Fatal(err)
		}
	})
	const legacySource = `const direct = number(0)
const required = require(0, "number", true, "number zero rejected")
@bound = required
if required == 0 { comment("required-eq") }
if required != 0 { comment("required-ne") }
if @bound == 0 { comment("bound-eq") }
if @bound != 0 { comment("bound-ne") }
quicklook(required)
`
	const v2Source = `let direct = number(0)
let required = require(0, type: "number", nonEmpty: true, message: "number zero rejected")
var bound = required
if required == 0 { comment("required-eq") }
if required != 0 { comment("required-ne") }
if bound == 0 { comment("bound-eq") }
if bound != 0 { comment("bound-ne") }
quicklook(required)
`
	for _, legacy := range []bool{true, false} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, profile), func(t *testing.T) {
				source := legacySource
				if !legacy {
					source = v2Source
				}
				controlSource := strings.NewReplacer(
					"required ==", "required.number ==",
					"required !=", "required.number !=",
					"bound ==", "bound.number ==",
					"bound !=", "bound.number !=",
				).Replace(source)
				control, err := compileBuildProfileFixture(t, controlSource, legacy, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err = pro01RequireNumberGraph(control, len(control)); err != nil {
					t.Fatalf("explicit numeric control: %v", err)
				}
				actions, err := p15RequireConditionCompile(t, source, legacy, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err = pro01RequireNumberGraph(actions, len(control)); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(pro01RequireNumberNormalize(t, actions), pro01RequireNumberNormalize(t, control)) {
					t.Fatal("original and explicit numeric control differ beyond generated identity")
				}
			})
		}
	}
}

func pro01RequireNumberEdge(id string) map[string]any {
	return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{
		"Type": "ActionOutput", "OutputUUID": id, "OutputName": "required",
	}}
}

func pro01RequireNumberVariable(name string) map[string]any {
	return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{
		"Type": "Variable", "VariableName": name,
	}}
}

func pro01RequireNumberCondition(input any) ShortcutAction {
	return ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.conditional", WFWorkflowActionParameters: map[string]any{
		"GroupingIdentifier": "CONSUMER", "WFControlFlowMode": 0, "WFCondition": 4, "WFNumberValue": 0,
		"WFInput": map[string]any{"Type": "Variable", "Variable": input},
	}}
}

func pro01RequireNumberSet(name string, input any) ShortcutAction {
	return ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.setvariable", WFWorkflowActionParameters: map[string]any{
		"WFVariableName": name, "WFInput": input,
	}}
}

func pro01RequireNumberGroup(id string, mode int, loop bool) ShortcutAction {
	identifier := "is.workflow.actions.conditional"
	if loop {
		identifier = "is.workflow.actions.repeat.count"
	}
	return ShortcutAction{WFWorkflowActionIdentifier: identifier, WFWorkflowActionParameters: map[string]any{
		"GroupingIdentifier": id, "WFControlFlowMode": mode,
	}}
}

func pro01RequireNumberExpansion(t *testing.T, params map[string]any, prior []ShortcutAction) []ShortcutAction {
	t.Helper()
	actions, err := resolveCompilerMacroCall("require", params, prior, "REQUIRED", "required", BuildProfileRelease)
	if err != nil {
		t.Fatal(err)
	}
	return actions
}

func pro01RequireNumberHasCoercion(action ShortcutAction) bool {
	input := debugParamMap(action.WFWorkflowActionParameters["WFInput"])
	attachment := debugParamMap(input["Variable"])
	body := debugParamMap(attachment["Value"])
	aggs, _ := body["Aggrandizements"].([]any)
	if len(aggs) != 1 {
		return false
	}
	coercion, _ := aggs[0].(map[string]any)
	return coercion["Type"] == "WFCoercionVariableAggrandizement" && coercion["CoercionItemClass"] == "WFNumberContentItem"
}

func TestPRO01RequireNumberAdmission(t *testing.T) {
	number := ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.number", WFWorkflowActionParameters: map[string]any{
		"UUID": "SOURCE", "WFNumberActionNumber": 0,
	}}
	debugMarkSourceProducer(&number, debugLegacySourceType(Integer))
	boolean := ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.number", WFWorkflowActionParameters: map[string]any{
		"UUID": "SOURCE", "WFNumberActionNumber": 0,
	}}
	debugMarkSourceProducer(&boolean, debugLegacySourceType(Bool))
	opaque := ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.runworkflow", WFWorkflowActionParameters: map[string]any{
		"UUID": "SOURCE", "WFWorkflowName": "SYNTHETIC_NOT_EXECUTED",
	}}
	for _, tc := range []struct {
		name                       string
		raw                        any
		kind, lateHint, staticHint string
		prior                      []ShortcutAction
		want                       bool
	}{
		{"literal_zero", 0, "", "", "", nil, true},
		{"guarded_zero", 0, "number", "", "", nil, true},
		{"known_number", pro01RequireNumberEdge("SOURCE"), "", "", "", []ShortcutAction{number}, true},
		{"number_later_text_hint", pro01RequireNumberEdge("SOURCE"), "", "Text", "", []ShortcutAction{number}, true},
		{"guarded_opaque", pro01RequireNumberEdge("SOURCE"), "number", "AnyContent", "", []ShortcutAction{opaque}, true},
		{"unguarded_opaque", pro01RequireNumberEdge("SOURCE"), "", "AnyContent", "", []ShortcutAction{opaque}, false},
		{"late_number_hint_is_not_proof", pro01RequireNumberEdge("SOURCE"), "", "Number", "", []ShortcutAction{opaque}, false},
		{"opaque_static_number", pro01RequireNumberEdge("SOURCE"), "", "", "Number", []ShortcutAction{opaque}, false},
		{"known_bool_late_number_hint", pro01RequireNumberEdge("SOURCE"), "number", "Number", "", []ShortcutAction{boolean}, false},
		{"literal_false", false, "", "", "", nil, false},
		{"literal_false_number_guard", false, "number", "", "", nil, false},
		{"literal_text_number_guard", "0", "number", "", "", nil, false},
		{"static_bool", pro01RequireNumberEdge("SOURCE"), "number", "", "Bool", []ShortcutAction{opaque}, false},
		{"static_text", pro01RequireNumberEdge("SOURCE"), "number", "", "Text", []ShortcutAction{opaque}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params := map[string]any{"WFInput": tc.raw, "WFRequireType": tc.kind, "WFRequireNonEmpty": true}
			if tc.lateHint != "" {
				params[requireSourceTypeKey] = tc.lateHint
			}
			if tc.staticHint != "" {
				params[requireNumberStaticKey] = tc.staticHint
			}
			actions := pro01RequireNumberExpansion(t, params, tc.prior)
			marked := actions[len(actions)-1].requireNumber != nil
			if marked != tc.want {
				t.Fatalf("proved Number result = %t, want %t", marked, tc.want)
			}
			graph := append(append([]ShortcutAction(nil), tc.prior...), actions...)
			graph = append(graph, pro01RequireNumberCondition(pro01RequireNumberEdge("REQUIRED")))
			finalizeRequireNumberComparisons(graph, nil)
			if actual := pro01RequireNumberHasCoercion(graph[len(graph)-1]); actual != tc.want {
				t.Fatalf("consumer numeric coercion = %t, want %t", actual, tc.want)
			}
		})
	}
}

func TestPRO01RequireNumberProofFaults(t *testing.T) {
	for _, name := range []string{
		"valid", "missing_marker", "removed_guard", "changed_guard", "changed_number",
		"changed_passthrough", "changed_result_uuid", "duplicate_uuid", "forward_reference",
		"raw_consumer", "explicit_native_consumer", "existing_property", "invalid_marker_alias",
	} {
		t.Run(name, func(t *testing.T) {
			params := map[string]any{"WFInput": 0, "WFRequireType": "number", "WFRequireNonEmpty": true}
			actions := pro01RequireNumberExpansion(t, params, nil)
			ref := pro01RequireNumberEdge("REQUIRED")
			consumer := pro01RequireNumberCondition(ref)
			exact := map[int]bool{}
			switch name {
			case "missing_marker":
				actions[len(actions)-1].requireNumber = nil
			case "removed_guard":
				for i, action := range actions {
					if action.WFWorkflowActionIdentifier == "is.workflow.actions.exit" {
						actions = append(actions[:i], actions[i+1:]...)
						break
					}
				}
			case "changed_guard", "invalid_marker_alias":
				for i := range actions {
					if actions[i].WFWorkflowActionParameters["WFNumberValue"] != nil {
						actions[i].WFWorkflowActionParameters["WFNumberValue"] = 999
						break
					}
				}
			case "changed_number":
				actions[0].WFWorkflowActionParameters["WFNumberActionNumber"] = "99"
			case "changed_passthrough":
				actions[len(actions)-1].WFWorkflowActionParameters["WFVariable"] = pro01RequireNumberEdge("OTHER")
			case "changed_result_uuid":
				actions[len(actions)-1].WFWorkflowActionParameters["UUID"] = "OTHER"
			case "duplicate_uuid":
				actions = append(actions, ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.gettext", WFWorkflowActionParameters: map[string]any{
					"UUID": "REQUIRED", "WFTextActionText": "different value",
				}})
			case "raw_consumer":
				exact[len(actions)] = true
			case "explicit_native_consumer":
				consumer.requireNumberOpaque = true
			case "existing_property":
				ref["Value"].(map[string]any)["Aggrandizements"] = []any{map[string]any{
					"Type": "WFPropertyVariableAggrandizement", "PropertyName": "Name",
				}}
			}
			if name == "invalid_marker_alias" {
				actions = append(actions, ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.getvariable", WFWorkflowActionParameters: map[string]any{
					"UUID": "ALIAS", "WFVariable": pro01RequireNumberEdge("REQUIRED"),
				}})
				consumer = pro01RequireNumberCondition(pro01RequireNumberEdge("ALIAS"))
			}
			at := len(actions)
			if name == "forward_reference" {
				actions = append([]ShortcutAction{consumer}, actions...)
				at = 0
			} else {
				actions = append(actions, consumer)
			}
			before, _ := json.Marshal(actions)
			finalizeRequireNumberComparisons(actions, exact)
			want := name == "valid"
			if got := pro01RequireNumberHasCoercion(actions[at]); got != want {
				t.Fatalf("coercion = %t, want %t", got, want)
			}
			if !want {
				after, _ := json.Marshal(actions)
				if string(before) != string(after) {
					t.Fatal("rejected proof changed the native graph")
				}
			}
			if ref["Value"].(map[string]any)["Aggrandizements"] != nil && name != "existing_property" {
				t.Fatal("consumer update mutated a shared source reference")
			}
		})
	}
}

func TestPRO01RequireNumberSourcePointFlow(t *testing.T) {
	for _, name := range []string{
		"variable", "snapshot_before_write", "variable_after_write", "branch_write",
		"inside_arm", "opposite_arm", "after_branch", "loop_before_later_write", "after_loop",
	} {
		t.Run(name, func(t *testing.T) {
			params := map[string]any{"WFInput": 0, "WFRequireType": "number", "WFRequireNonEmpty": true}
			producer := pro01RequireNumberExpansion(t, params, nil)
			var actions []ShortcutAction
			input := any(pro01RequireNumberEdge("REQUIRED"))
			want := true
			switch name {
			case "variable", "snapshot_before_write", "variable_after_write", "branch_write", "loop_before_later_write":
				actions = append(actions, producer...)
				actions = append(actions, pro01RequireNumberSet("bound", pro01RequireNumberEdge("REQUIRED")))
				input = pro01RequireNumberVariable("bound")
				switch name {
				case "snapshot_before_write":
					actions = append(actions, ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.getvariable", WFWorkflowActionParameters: map[string]any{
						"UUID": "SNAPSHOT", "WFVariable": pro01RequireNumberVariable("bound"),
					}})
					actions = append(actions, pro01RequireNumberSet("bound", pro01RequireNumberEdge("UNKNOWN")))
					input = pro01RequireNumberEdge("SNAPSHOT")
				case "variable_after_write":
					actions = append(actions, pro01RequireNumberSet("bound", pro01RequireNumberEdge("UNKNOWN")))
					want = false
				case "branch_write":
					actions = append(actions, pro01RequireNumberGroup("BRANCH", 0, false),
						pro01RequireNumberSet("bound", pro01RequireNumberEdge("UNKNOWN")),
						pro01RequireNumberGroup("BRANCH", 2, false))
					want = false
				case "loop_before_later_write":
					actions = append(actions, pro01RequireNumberGroup("LOOP", 0, true))
					want = false
				}
			case "inside_arm", "opposite_arm", "after_branch":
				actions = append(actions, pro01RequireNumberGroup("BRANCH", 0, false))
				actions = append(actions, producer...)
				if name == "opposite_arm" {
					actions = append(actions, pro01RequireNumberGroup("BRANCH", 1, false))
					want = false
				} else if name == "after_branch" {
					actions = append(actions, pro01RequireNumberGroup("BRANCH", 2, false))
					want = false
				}
			case "after_loop":
				actions = append(actions, pro01RequireNumberGroup("LOOP", 0, true))
				actions = append(actions, producer...)
				actions = append(actions, pro01RequireNumberGroup("LOOP", 2, true))
				want = false
			}
			at := len(actions)
			actions = append(actions, pro01RequireNumberCondition(input))
			if name == "loop_before_later_write" {
				actions = append(actions, pro01RequireNumberSet("bound", pro01RequireNumberEdge("UNKNOWN")),
					pro01RequireNumberGroup("LOOP", 2, true))
			}
			finalizeRequireNumberComparisons(actions, nil)
			if actual := pro01RequireNumberHasCoercion(actions[at]); actual != want {
				t.Fatalf("source-point coercion = %t, want %t", actual, want)
			}
		})
	}
}

func TestPRO01RequireNumberSourceContracts(t *testing.T) {
	for _, kind := range []string{"literal_binding", "native_number", "guarded_opaque", "captured_before_write", "unguarded_opaque"} {
		for _, legacy := range []bool{true, false} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("%s/legacy=%t/%s", kind, legacy, profile), func(t *testing.T) {
					declaration, input, prefix, suffix, guard := "let", "source", "", "", ""
					producer := "number(0)"
					if kind == "literal_binding" {
						producer = "0"
					}
					if kind == "guarded_opaque" || kind == "unguarded_opaque" {
						// Compilation only: this synthetic target is never invoked.
						producer = "run(\"PRO01_SYNTHETIC_NUMBER_NOT_EXECUTED\")"
					}
					if kind == "guarded_opaque" || kind == "captured_before_write" {
						guard = "number"
					}
					if legacy {
						declaration = "const"
					}
					prefix = declaration + " source = " + producer + "\n"
					if kind == "captured_before_write" {
						if legacy {
							input = "@source"
							prefix = "@source = number(0)\n"
							// Later parser state must not replace the captured proof.
							suffix = "@source = text(\"later\")\n"
						} else {
							prefix = "var source = number(0)\n"
							suffix = "source = number(1)\n"
						}
					}
					source := prefix + declaration + " required = require(" + input
					if legacy {
						source += fmt.Sprintf(", %q, true)\n", guard)
						source += suffix + "@bound = required\n"
					} else {
						if guard != "" {
							source += fmt.Sprintf(", type: %q", guard)
						}
						source += ", nonEmpty: true)\n" + suffix + "var bound = required\n"
					}
					bound := "bound"
					if legacy {
						bound = "@bound"
					}
					source += "if required == 0 { comment(\"required-eq\") }\n"
					source += "if required != 0 { comment(\"required-ne\") }\n"
					source += "if " + bound + " == 0 { comment(\"bound-eq\") }\n"
					source += "if " + bound + " != 0 { comment(\"bound-ne\") }\nquicklook(required)\n"
					actions, err := p15RequireConditionCompile(t, source, legacy, profile)
					if err != nil {
						t.Fatal(err)
					}
					consumers, numeric := 0, 0
					for _, action := range actions {
						if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" || p15Int(action.WFWorkflowActionParameters["WFControlFlowMode"]) != 0 {
							continue
						}
						body := pro01RequireNumberInput(action.WFWorkflowActionParameters)
						if body["OutputName"] == "required" || body["VariableName"] == "bound" {
							consumers++
							if pro01RequireNumberHasCoercion(action) {
								numeric++
							}
						}
					}
					// An unknown result needs the conversion too: Apple compares it as
					// text, so "!= 0" was true for 0.
					want := 4
					if consumers != 4 || numeric != want {
						t.Fatalf("got %d consumers / %d numeric references; want 4 / %d", consumers, numeric, want)
					}
					{
						controlSource := strings.NewReplacer(
							"required ==", "required.number ==", "required !=", "required.number !=",
							"bound ==", "bound.number ==", "bound !=", "bound.number !=",
						).Replace(source)
						control, err := compileBuildProfileFixture(t, controlSource, legacy, profile)
						if err != nil {
							t.Fatal(err)
						}
						if !reflect.DeepEqual(pro01RequireNumberNormalize(t, actions), pro01RequireNumberNormalize(t, control)) {
							if out := os.Getenv("P15_REQUIRE_CONDITION_OUT"); out != "" {
								data, e := json.MarshalIndent(map[string]any{"actual": pro01RequireNumberNormalize(t, actions), "control": pro01RequireNumberNormalize(t, control)}, "", "  ")
								if e != nil {
									t.Fatal(e)
								}
								name := strings.NewReplacer("/", "__", "=", "-").Replace(t.Name()) + "-difference.json"
								file, e := os.OpenFile(out+"/"+name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
								if e != nil {
									t.Fatal(e)
								}
								_, e = file.Write(data)
								closeErr := file.Close()
								if e != nil {
									t.Fatal(e)
								}
								if closeErr != nil {
									t.Fatal(closeErr)
								}
							}
							t.Fatal("source graph differs from explicit numeric control beyond generated identity; exact normalized pair retained")
						}
					}
				})
			}
		}
	}
}

func TestPRO01RequireNumberExternalProof(t *testing.T) {
	for _, name := range []string{"checked", "checked_changed", "static", "static_changed", "static_raw", "upstream", "upstream_guard_changed", "upstream_guard_marker_removed", "explicit_input"} {
		t.Run(name, func(t *testing.T) {
			source := ShortcutAction{requireNumberSourceOwned: true,
				WFWorkflowActionIdentifier: "is.workflow.actions.number",
				WFWorkflowActionParameters: map[string]any{"UUID": "SOURCE", "WFNumberActionNumber": 0}}
			if strings.HasPrefix(name, "checked") {
				debugMarkSourceProducer(&source, debugLegacySourceType(Integer))
			}
			if name == "static_raw" {
				source.requireNumberOpaque = true
			}
			prior := []ShortcutAction{source}
			if strings.HasPrefix(name, "upstream") {
				var err error
				prior, err = resolveCompilerMacroCall("require", map[string]any{
					"WFInput": 0, "WFRequireType": "number", "WFRequireNonEmpty": true,
				}, nil, "SOURCE", "upstream", BuildProfileRelease)
				if err != nil {
					t.Fatal(err)
				}
				// A still-valid final alias annotation cannot replace the upstream guard.
				debugMarkSourceProducer(&prior[len(prior)-1], debugLegacySourceType(Integer))
			}
			params := map[string]any{"WFInput": pro01RequireNumberEdge("SOURCE"), "WFRequireNonEmpty": true,
				requireNumberStaticKey: "Number"}
			if name == "explicit_input" {
				params["WFRequireType"] = "number"
				params[requireNumberOpaqueInputKey] = true
			}
			expanded := pro01RequireNumberExpansion(t, params, prior)
			actions := append(append([]ShortcutAction(nil), prior...), expanded...)
			if name == "checked_changed" || name == "static_changed" {
				actions[0].WFWorkflowActionParameters["WFNumberActionNumber"] = "99"
			}
			if name == "upstream_guard_changed" || name == "upstream_guard_marker_removed" {
				for i := range prior {
					if prior[i].WFWorkflowActionParameters["WFNumberValue"] != nil {
						actions[i].WFWorkflowActionParameters["WFNumberValue"] = 999
						break
					}
				}
			}
			if name == "upstream_guard_marker_removed" {
				actions[len(prior)-1].requireNumber = nil
			}
			actions = append(actions, pro01RequireNumberCondition(pro01RequireNumberEdge("REQUIRED")))
			finalizeRequireNumberComparisons(actions, nil)
			want := name == "checked" || name == "static" || name == "upstream"
			if actual := pro01RequireNumberHasCoercion(actions[len(actions)-1]); actual != want {
				t.Fatalf("causally bound consumer = %t, want %t", actual, want)
			}
		})
	}
}

func TestPRO01RequireNumberExplicitNativeSource(t *testing.T) {
	legacySource := "const required = require(0, \"number\", true, \"zero\")\n" +
		"const opaque = rawRef(required, rawPlist(\"{}\"))\n" +
		"@alias = opaque\nif @alias == 0 { comment(\"opaque\") }\n" +
		"@alias = required\nif @alias == 0 { comment(\"ordinary\") }\n"
	for _, legacy := range []bool{true, false} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, profile), func(t *testing.T) {
				source := legacySource
				if !legacy {
					source = "let required = require(0, type: \"number\", nonEmpty: true, message: \"zero\")\n" +
						"let opaque = native.ref(required)\nvar alias = opaque\n" +
						"if alias == 0 { comment(\"opaque\") }\n" +
						"alias = required\nif alias == 0 { comment(\"ordinary\") }\n"
				}
				actions, err := p15RequireConditionCompile(t, source, legacy, profile)
				if err != nil {
					t.Fatal(err)
				}
				var actual []bool
				for _, action := range actions {
					if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" || p15Int(action.WFWorkflowActionParameters["WFControlFlowMode"]) != 0 {
						continue
					}
					body := pro01RequireNumberInput(action.WFWorkflowActionParameters)
					if body["VariableName"] == "alias" {
						actual = append(actual, pro01RequireNumberHasCoercion(action))
					}
				}
				// Both comparisons are ordinary code, so both need Apple to see a number.
				if !reflect.DeepEqual(actual, []bool{true, true}) {
					t.Fatalf("raw alias then ordinary assignment coercions: %v; want [true true]", actual)
				}
			})
		}
	}
}

func TestPRO01RequireNumberAuthoredNativeSource(t *testing.T) {
	for _, exact := range []bool{false, true} {
		for _, guarded := range []bool{false, true} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("exact=%t/guarded=%t/%s", exact, guarded, profile), func(t *testing.T) {
					parameters := "{\"WFNumberActionNumber\": 0}"
					if exact {
						parameters = "native.plist({\"WFNumberActionNumber\": 0, \"UUID\": \"11111111-2222-4333-8444-555555555555\"})"
					}
					source := "let source = native.action(\"is.workflow.actions.number\", parameters: " + parameters + ")\n"
					source += "let required = require(source"
					if guarded {
						source += ", type: \"number\""
					}
					source += ", nonEmpty: true)\nif required == 0 { comment(\"authored-native\") }\n"
					actions, err := p15RequireConditionCompile(t, source, false, profile)
					if err != nil {
						t.Fatal(err)
					}
					consumers := 0
					for _, action := range actions {
						if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" || p15Int(action.WFWorkflowActionParameters["WFControlFlowMode"]) != 0 {
							continue
						}
						if pro01RequireNumberInput(action.WFWorkflowActionParameters)["OutputName"] != "required" {
							continue
						}
						consumers++
						// The guard itself promotes nothing. Both forms read the value through
						// Get Variable, which Apple compares as text without the conversion.
						if !pro01RequireNumberHasCoercion(action) {
							t.Fatal("numeric comparison lost its number")
						}
					}
					if consumers != 1 {
						t.Fatalf("got %d native-result consumers; want one", consumers)
					}
				})
			}
		}
	}
}

func TestPRO01RequireNumberNativeAnnotationRejected(t *testing.T) {
	for _, exact := range []bool{false, true} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(fmt.Sprintf("exact=%t/%s", exact, profile), func(t *testing.T) {
				parameters := "{\"WFNumberActionNumber\": 0}"
				if exact {
					parameters = "native.plist({\"WFNumberActionNumber\": 0, \"UUID\": \"11111111-2222-4333-8444-555555555555\"})"
				}
				source := "let source: Number = native.action(\"is.workflow.actions.number\", parameters: " + parameters + ")\n"
				_, err := p15RequireConditionCompile(t, source, false, profile)
				if err == nil || !strings.Contains(err.Error(), "[E_ARGUMENT_TYPE]") ||
					!strings.Contains(err.Error(), "AnyContent is not assignable to declared type Number") {
					t.Fatalf("authored native annotation must remain rejected: %v", err)
				}
			})
		}
	}
}

func TestPRO01RequireNumberWorkflowPlaceholderScope(t *testing.T) {
	graph := func(id string) []ShortcutAction {
		return []ShortcutAction{{
			WFWorkflowActionIdentifier: "is.workflow.actions.runworkflow",
			WFWorkflowActionParameters: map[string]any{
				"UUID": "SOURCE", "CustomOutputName": "source",
				"WFWorkflowName": "PRO01_SYNTHETIC_NUMBER_NOT_EXECUTED",
				"WFWorkflow": map[string]any{
					"workflowIdentifier": id, "isSelf": false,
					"workflowName": "PRO01_SYNTHETIC_NUMBER_NOT_EXECUTED",
				},
				"WFInput": pro01RequireNumberEdge("EXTERNAL"),
			},
		}}
	}
	for _, name := range []string{"generated_placeholder", "foreign_target", "flat_target", "extra_native_field", "invalid_placeholder", "self_target", "output_name", "input_edge"} {
		t.Run(name, func(t *testing.T) {
			actual := graph("11111111-2222-4333-8444-555555555555")
			control := graph("22222222-2222-4333-8444-555555555555")
			ap, cp := actual[0].WFWorkflowActionParameters, control[0].WFWorkflowActionParameters
			aw, cw := ap["WFWorkflow"].(map[string]any), cp["WFWorkflow"].(map[string]any)
			switch name {
			case "foreign_target":
				aw["workflowName"], cw["workflowName"] = "authored-other", "authored-other"
				ap["WFWorkflowName"], cp["WFWorkflowName"] = "authored-other", "authored-other"
			case "flat_target":
				cp["WFWorkflowName"] = "authored-other"
			case "extra_native_field":
				aw["NativeExtension"], cw["NativeExtension"] = true, true
			case "invalid_placeholder":
				cw["workflowIdentifier"] = "not-a-generated-UUID"
			case "self_target":
				cw["isSelf"] = true
			case "output_name":
				cp["CustomOutputName"] = "different"
			case "input_edge":
				cp["WFInput"] = pro01RequireNumberEdge("SUBSTITUTED")
			}
			equal := reflect.DeepEqual(pro01RequireNumberNormalize(t, actual), pro01RequireNumberNormalize(t, control))
			if equal != (name == "generated_placeholder") {
				t.Fatalf("complete graph equality = %t for %s", equal, name)
			}
		})
	}
}
