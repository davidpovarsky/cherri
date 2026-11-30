package main

import "testing"

func p15TypedNumberCellFieldGraph(actions []map[string]any) error {
	var g = &p15FunctionGraph{actual: actions, groups: map[string]bool{}}
	var number = g.value("number", map[string]any{"WFNumberActionNumber": 0})
	var cell = p15TaggedCellGraph(g, "number", p15FunctionArgument{true, 3, p15FunctionText("\ufffc", number)})
	var list = p15CompleteCellList(g, cell)
	var count = g.value("count", map[string]any{"Input": p15FunctionEdge(list)})
	g.output(count)
	return g.compare()
}

// An enclosing generic map must not erase the compiler's typed payload field.
// Each fault retains the full payload and producer edge and changes only kind.
func TestP15TypedCellPayloadFieldOracle(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		cell, kind   int
		oracle       func([]map[string]any) error
	}{
		{"dictionary_payload", p15CompleteT05Source, 6, 1, p15CompleteT05Graph},
		{"number_payload", "let value=0\nlet values:List<Optional<Number>>=[value]\nreturn count(values)", 1, 3, p15TypedNumberCellFieldGraph},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions = p15CompleteCompile(t, tc.source, BuildProfileRelease)
			if err := tc.oracle(actions); err != nil {
				t.Fatal(err)
			}
			var broken = p15TaggedClone(t, actions)
			var fields, err = p15ContainerFields(p15Param(broken[tc.cell])["WFItems"])
			if err != nil {
				t.Fatal(err)
			}
			var field = fields["value"]
			if p15Int(field["WFItemType"]) != tc.kind {
				t.Fatal("typed payload lost its explicit field kind")
			}
			field["WFItemType"] = uint64(0)
			if tc.oracle(broken) == nil {
				t.Fatal("whole graph oracle accepted a typed payload coerced to Text")
			}
		})
	}
}
