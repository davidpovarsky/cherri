package main

import "testing"

// Keep every original RP20 source, test and fault. These additional faults
// target the cardinality carrier that the old one-Dictionary oracle omitted.
func TestP15RP20DynamicListCellGraphCausalFaults(t *testing.T) {
	actions, _ := p15RP20Compile(t, BuildProfileRelease)
	pos, err := p15RP20Graph(actions)
	if err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"items_join", "rows_join"} {
		for _, fault := range []string{
			"snapshot_rebound", "count_items_removed", "empty_boundary", "singleton_boundary",
			"singleton_text", "whole_list_text", "whole_list_wrapped", "joined_result_rebound",
		} {
			t.Run(prefix+"/"+fault, func(t *testing.T) {
				broken := p15TaggedClone(t, actions)
				parameters := func(suffix string) map[string]any { return p15Param(broken[pos[prefix+suffix]]) }
				fields := func(suffix string) map[string]map[string]any {
					value, fieldErr := p15ContainerFields(parameters(suffix)["WFItems"])
					if fieldErr != nil {
						t.Fatal(fieldErr)
					}
					return value
				}
				switch fault {
				case "snapshot_rebound":
					other := "rows"
					if prefix == "rows_join" {
						other = "items"
					}
					parameters("_snapshot")["WFVariable"] = p15FunctionEdge(p15Param(broken[pos[other]])["UUID"].(string))
				case "count_items_removed":
					delete(parameters("_count"), "WFCountType")
				case "empty_boundary":
					parameters("_empty_start")["WFNumberValue"] = 1
				case "singleton_boundary":
					parameters("_single_start")["WFNumberValue"] = 2
				case "singleton_text":
					rows := fields("_single_cell")["value"]["WFValue"].(map[string]any)["Value"].([]any)
					rows[0].(map[string]any)["WFItemType"] = 0
				case "whole_list_text":
					fields("_cell")["value"]["WFItemType"] = 0
				case "whole_list_wrapped":
					field := fields("_cell")["value"]
					field["WFValue"] = map[string]any{"WFSerializationType": "WFArrayParameterState", "Value": []any{
						map[string]any{"WFItemType": 2, "WFValue": field["WFValue"]},
					}}
				case "joined_result_rebound":
					joined, fieldErr := p15ContainerFields(p15Param(broken[pos["joined"]])["WFItems"])
					if fieldErr != nil {
						t.Fatal(fieldErr)
					}
					key := "items"
					if prefix == "rows_join" {
						key = "rows"
					}
					joined[key]["WFValue"] = p15FunctionEdge(parameters("_cell")["UUID"].(string))
				default:
					t.Fatal("unregistered dynamic-cell fault", fault)
				}
				if _, err := p15RP20Graph(broken); err == nil {
					t.Fatal("accepted dynamic-cell semantic/structural corruption:", prefix, fault)
				}
			})
		}
	}
}
