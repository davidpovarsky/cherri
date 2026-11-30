package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/types"
)

// The operation has already passed canonical consumer admission. Its numeric
// arguments must not be reinterpreted through an unrelated ambient action.
func TestP15LegacySelectedNumericCodecAmbient(t *testing.T) {
	const sourceID = "11111111-1111-4111-8111-111111111111"
	const firstID = "22222222-2222-4222-8222-222222222222"
	const lastID = "33333333-3333-4333-8333-333333333333"
	attachment := func(kind, value string) WFTextTokenAttachment {
		body := Value{Type: kind}
		if kind == "Variable" {
			body.VariableName = value
		} else {
			body.OutputUUID, body.OutputName = value, "Number"
		}
		return WFTextTokenAttachment{Value: body, WFSerializationType: "WFTextTokenAttachment"}
	}
	reference := func(kind, value string) actionArgument {
		desc := &ReferenceDescriptor{Kind: kind}
		if kind == "Variable" {
			desc.VariableName = value
		} else {
			desc.OutputUUID, desc.OutputName = value, "Number"
		}
		return actionArgument{valueType: Variable, value: varValue{descriptor: desc}}
	}
	for _, values := range []struct {
		name string
		args []actionArgument
		want []any
	}{
		{"integer", []actionArgument{{valueType: Integer, value: 2}, {valueType: Integer, value: 3}}, []any{2, 3}},
		{"fractional", []actionArgument{{valueType: Float, value: 2.5}, {valueType: Float, value: 3.5}}, []any{2.5, 3.5}},
		{"variable", []actionArgument{reference("Variable", "first"), reference("Variable", "last")}, []any{attachment("Variable", "first"), attachment("Variable", "last")}},
		{"output", []actionArgument{reference("ActionOutput", firstID), reference("ActionOutput", lastID)}, []any{attachment("ActionOutput", firstID), attachment("ActionOutput", lastID)}},
	} {
		for _, ambient := range []string{"empty", "unrelated_text"} {
			for _, kind := range []string{"item", "range"} {
				t.Run(values.name+"/"+ambient+"/"+kind, func(t *testing.T) {
					oldShortcut, oldCurrent, oldVariables, oldHook := shortcut, currentAction, variables, SharedCodecHook
					t.Cleanup(func() {
						shortcut, currentAction, variables, SharedCodecHook = oldShortcut, oldCurrent, oldVariables, oldHook
					})
					shortcut = Shortcut{}
					variables = map[string]varValue{}
					SharedCodecHook = nil
					currentAction = actionReference{}
					if ambient == "unrelated_text" {
						currentAction = actionReference{identifier: "text", definition: actionDefinition{
							identifier: "gettext",
							parameters: []parameterDefinition{{validType: String, key: "WFTextActionText"}},
						}}
					}
					before := currentAction
					source := actionArgument{valueType: Variable, value: varValue{descriptor: &ReferenceDescriptor{Kind: "ActionOutput", OutputUUID: sourceID}}}
					logical := types.Type(types.Number)
					if kind == "range" {
						logical = types.NewCellList(types.Number)
					}
					arguments := values.args
					if kind == "item" {
						arguments = arguments[:1]
					}
					operation := &legacySelectedOperation{Kind: kind, Source: source, Arguments: arguments,
						Output: &legacySelectedValue{Type: logical, Cell: kind == "item", Owner: &legacyScopedBlock{selector: true, selectorType: types.Number}}}
					emitLegacySelectedOperation(operation, &WFActionReference{UUID: "RESULT", CustomOutputName: "result"})
					if !reflect.DeepEqual(currentAction, before) {
						t.Fatal("selected consumer changed the ambient action")
					}
					if len(shortcut.WFWorkflowActions) != 1 {
						t.Fatalf("numeric encoding added actions: %#v", shortcut.WFWorkflowActions)
					}
					want := map[string]any{
						"WFInput": WFTextTokenAttachment{Value: Value{Type: "ActionOutput", OutputUUID: sourceID}, WFSerializationType: "WFTextTokenAttachment"},
						"UUID":    "RESULT", "CustomOutputName": "result",
					}
					if kind == "item" {
						want["WFItemSpecifier"], want["WFItemIndex"] = "Item At Index", values.want[0]
					} else {
						want["WFItemSpecifier"] = "Items in Range"
						want["WFItemRangeStart"], want["WFItemRangeEnd"] = values.want[0], values.want[1]
					}
					got := shortcut.WFWorkflowActions[0]
					if got.WFWorkflowActionIdentifier != "is.workflow.actions.getitemfromlist" || !reflect.DeepEqual(got.WFWorkflowActionParameters, want) {
						t.Fatalf("selected numeric field changed type, value, order or reference:\ngot %#v\nwant %#v", got, want)
					}
				})
			}
		}
	}
}

// Exercise both real selected-emission entry points after an ordinary Text
// action, with mutable Number references and the original complete graph guard.
func TestP15LegacySelectedNumericConsumerSources(t *testing.T) {
	prefix := "@first=1\n@last=2\nconst rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " {item in\nyield item\n}\ntext(\"UNRELATED_TEXT\")\n"
	for _, kind := range []string{"item", "range"} {
		for _, use := range []string{"assigned", "discarded"} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(kind+"/"+use+"/"+string(profile), func(t *testing.T) {
					call := "getListItem(rows,@first)"
					if kind == "range" {
						call = "getListItems(rows,@first,@last)"
					}
					body := prefix + call + "\ntext(\"AFTER\")\n"
					if use == "assigned" {
						body = prefix + "const picked=" + call + "\ngetVariable(picked)\n"
						if kind == "range" {
							body = prefix + "const picked=" + call + "\ngetVariable(count(picked))\n"
						}
					}
					actions, err := compileBuildProfileFixture(t, body, true, profile)
					if err != nil {
						t.Fatal(err)
					}
					if err = p15TypedSelectorGraphError(actions, []string{"number"}); err != nil {
						t.Fatal(err)
					}
					at := -1
					for i, action := range actions {
						if action.WFWorkflowActionIdentifier == "is.workflow.actions.getitemfromlist" {
							at = i
						}
					}
					if at < 0 {
						t.Fatal("selected numeric consumer missing")
					}
					params := actions[at].WFWorkflowActionParameters
					keys, names := []string{"WFItemIndex"}, []string{"first"}
					specifier := "Item At Index"
					if kind == "range" {
						keys, names = []string{"WFItemRangeStart", "WFItemRangeEnd"}, []string{"first", "last"}
						specifier = "Items in Range"
					}
					if params["WFItemSpecifier"] != specifier {
						t.Fatalf("wrong selected operation: %#v", params)
					}
					for i, key := range keys {
						got, err := p15SelectionRef(params[key], "Variable")
						if err != nil || got != names[i] {
							t.Fatalf("%s lost its Number attachment: got %q, %v, raw %#v", key, got, err, params[key])
						}
					}
				})
			}
		}
	}
}

func TestP15LegacySelectedNumericAdmission(t *testing.T) {
	prefix := "const rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " {item in\nyield item\n}\n"
	for _, tc := range []struct{ name, source string }{
		{"missing_index", "getListItem(rows)\n"},
		{"missing_range_end", "getListItems(rows,1)\n"},
		{"absent_selected_index", "const indices=" + p15TypedSelectorCall("url", "number", 3, 6) + " {item in\nyield nil\n}\nconst index=getListItem(indices,1)\ngetListItem(rows,index)\n"},
		{"bool_selected_index", "const indices=" + p15TypedSelectorCall("url", "number", 3, 6) + " {item in\nyield false\n}\nconst index=getListItem(indices,1)\ngetListItem(rows,index)\n"},
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				_, err := compileBuildProfileFixture(t, prefix+tc.source, true, profile)
				if err == nil || !strings.Contains(err.Error(), "E_PAGINATE_SELECTOR_INDEX") {
					t.Fatalf("numeric encoding bypassed original index admission: %s", fmt.Sprint(err))
				}
			})
		}
	}
}
