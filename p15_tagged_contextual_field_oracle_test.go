package main

import "testing"

// These mutations retain the real Dictionary producer and its exact edge.
// Only the static array field changes to Text; the whole graph must reject it.
func TestP15TaggedContextualCellFieldOracle(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		depth        int
	}{
		{"nested_list_text_field", "let values:List<List<Optional<Bool>>>=[[false]]\nreturn count(values)", 2},
		{"deep_list_text_field", "let values:List<List<List<Optional<Bool>>>>=[[[false]]]\nreturn count(values)", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions = p15CompiledActions(t, tc.source)
			if err := p15TaggedContextualGraph(actions, tc.depth, false); err != nil {
				t.Fatal(err)
			}
			var broken = p15TaggedClone(t, actions)
			var fields = p15Param(broken[1])["WFItems"].(map[string]any)["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)
			var changed bool
			for _, field := range fields {
				var row = field.(map[string]any)
				var key, _ = p15LiteralText(row["WFKey"])
				if key != "value" {
					continue
				}
				var payload = row["WFValue"].(map[string]any)
				if p15Int(row["WFItemType"]) != 2 || payload["WFSerializationType"] != "WFArrayParameterState" {
					t.Fatal("cell payload lost its explicit Dictionary array")
				}
				var items = payload["Value"].([]any)
				if len(items) != 1 || changed {
					t.Fatal("causal control requires one exact child cell")
				}
				var child = items[0].(map[string]any)
				if p15Int(child["WFItemType"]) != 1 {
					t.Fatal("source-owned child is not a Dictionary field")
				}
				child["WFItemType"] = uint64(0)
				changed = true
			}
			if !changed {
				t.Fatal("missing nested cell array")
			}
			if p15TaggedContextualGraph(broken, tc.depth, false) == nil {
				t.Fatal("whole graph oracle accepted a Dictionary cell coerced to Text")
			}
		})
	}
}
