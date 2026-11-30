package main

import "testing"

func TestLegacyCacheSourceShapeAuthority(t *testing.T) {
	var literal = map[string]any{"empty": []any{}, "values": []any{float64(0), float64(2)}}
	var constant = map[string]varValue{"source": {constant: true, valueType: Dict, value: literal}}
	var reference = actionArgument{valueType: Variable, value: varValue{value: "source"}}
	var shape = legacyCacheValueShape(reference, constant)
	if shape == nil || shape.Identity() != "map<list<number>>" {
		t.Fatal("immutable literal lost its recursive shape", shape)
	}
	for _, tc := range []struct {
		name        string
		argument    actionArgument
		environment map[string]varValue
	}{
		{"mutable", reference, map[string]varValue{"source": {valueType: Dict, value: literal}}},
		{"native_producer", actionArgument{valueType: Action, value: action{}}, nil},
		{"coerced_reference", actionArgument{valueType: Variable, value: varValue{value: "source", coerceFirst: true}}, constant},
		{"unknown_empty", actionArgument{valueType: Arr, value: []any{}}, nil},
		{"mixed_leaves", actionArgument{valueType: Arr, value: []any{float64(0), false}}, nil},
		{"native_list_cells", actionArgument{valueType: Arr, value: []any{[]any{float64(0)}}}, nil},
		{"null_leaf", actionArgument{valueType: Dict, value: map[string]any{"x": nil}}, nil},
		{"reference_leaf", actionArgument{valueType: Dict, value: map[string]any{"x": "{@source}"}}, nil},
		{"cycle", reference, map[string]varValue{"source": {constant: true, valueType: Variable, value: varValue{value: "source"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if shape := legacyCacheValueShape(tc.argument, tc.environment); shape != nil {
				t.Fatalf("unproved Legacy source acquired cell/recursive authority: %#v", shape)
			}
		})
	}
	var fake = legacyCacheValueShape(actionArgument{valueType: Dict, value: map[string]any{
		"_cherri_value_cell_v1": "1", "kind": "none", "has_value": "0",
	}}, nil)
	if fake == nil || fake.Identity() != "map<text>" {
		t.Fatal("authored marker-looking Map was reinterpreted as a cell", fake)
	}
}
