package main

import "testing"

// Both consumers contain compiler-owned cells in a static Dictionary field.
// The original complete graph proves each producer and edge before mutation.
func TestP15TaggedDictionaryCellFieldOracle(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		defaults     bool
	}{
		{"inline_array", "let values:Map<Text,List<Optional<Bool>>>={\"slot\":[false]}\nreturn 1", false},
		{"default_map", "function first(values:Map<Text,Optional<Bool>>={\"flag\":false})->Bool {let item=values[\"flag\"]\nreturn item==none}\nreturn first()", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions = p15CompiledActions(t, tc.source)
			var oracle = func(actual []map[string]any) error {
				if tc.defaults {
					return p15TaggedDefaultGraph(actual, true)
				}
				return p15TaggedContextualGraph(actual, 0, true)
			}
			if err := oracle(actions); err != nil {
				t.Fatal(err)
			}
			var broken = p15TaggedClone(t, actions)
			var region = broken
			if tc.defaults {
				var err error
				region, err = p15TaggedDefaultRegion(broken)
				if err != nil {
					t.Fatal(err)
				}
			}
			var fields, err = p15ContainerFields(p15Param(region[1])["WFItems"])
			if err != nil {
				t.Fatal(err)
			}
			var field map[string]any
			if tc.defaults {
				field = fields["flag"]
			} else {
				var array = fields["slot"]
				var payload = array["WFValue"].(map[string]any)
				if p15Int(array["WFItemType"]) != 2 || payload["WFSerializationType"] != "WFArrayParameterState" {
					t.Fatal("authored List lost its static array wrapper")
				}
				var items = payload["Value"].([]any)
				if len(items) != 1 {
					t.Fatal("authored List lost its one child")
				}
				field = items[0].(map[string]any)
			}
			if p15Int(field["WFItemType"]) != 1 {
				t.Fatal("compiler-owned cell is not a Dictionary field")
			}
			field["WFItemType"] = uint64(0)
			if oracle(broken) == nil {
				t.Fatal("whole graph oracle accepted a cell coerced to Text")
			}
		})
	}
}

// L01 retains the original false/None/true values and every existing control.
// Each additional fault changes one child field without altering its producer.
func TestP15L01DictionaryCellFieldOracle(t *testing.T) {
	var actions = p15CompleteCompile(t, p15CompleteL01Source, BuildProfileRelease)
	if err := p15CompleteL01Graph(actions); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name         string
		action, item int
	}{
		{"false_cell_text_field", 2, 0},
		{"absent_cell_text_field", 2, 1},
		{"true_cell_text_field", 5, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var broken = p15TaggedClone(t, actions)
			var fields, err = p15ContainerFields(p15Param(broken[tc.action])["WFItems"])
			if err != nil {
				t.Fatal(err)
			}
			var payload = fields["value"]["WFValue"].(map[string]any)
			if p15Int(fields["value"]["WFItemType"]) != 2 || payload["WFSerializationType"] != "WFArrayParameterState" {
				t.Fatal("nested List lost its static array")
			}
			var items = payload["Value"].([]any)
			var field = items[tc.item].(map[string]any)
			if p15Int(field["WFItemType"]) != 1 {
				t.Fatal("source-owned child is not a Dictionary field")
			}
			field["WFItemType"] = uint64(0)
			if p15CompleteL01Graph(broken) == nil {
				t.Fatal("whole L01 graph oracle accepted a child coerced to Text")
			}
		})
	}
}
