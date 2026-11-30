package types

import "testing"

func TestValueCellLayoutPreservesLogicalOptionalUnknown(t *testing.T) {
	none := OptionalType{Inner: Unknown}
	list := NewList(none)
	cells := NewCellList(none)
	for _, tc := range []struct {
		name                   string
		logical, storage, want Type
	}{
		{"none_optional_storage", none, none, none},
		{"none_present_storage", none, Unknown, none},
		{"list_none", list, list, list},
		{"cell_list_none", list, cells, cells},
		{"nested_cell_list_none", NewList(list), NewCellList(cells), NewCellList(cells)},
		{"map_none", NewMap(Text, none), NewMap(Text, none), NewMap(Text, none)},
		{"map_cell_list_none", NewMap(Text, list), NewMap(Text, cells), NewMap(Text, cells)},
		{"optional_cell_list_none", OptionalType{Inner: list}, OptionalType{Inner: cells}, OptionalType{Inner: cells}},
		{"optional_read_present_cell_list", OptionalType{Inner: list}, cells, OptionalType{Inner: cells}},
		{"refined_present_cell_list", list, OptionalType{Inner: cells}, cells},
		{"refined_unknown", Unknown, none, Unknown},
		{"plain_unknown", Unknown, Unknown, Unknown},
		{"refined_present_bool", Bool, OptionalType{Inner: Bool}, Bool},
		{"optional_bool_present_storage", OptionalType{Inner: Bool}, Bool, OptionalType{Inner: Bool}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := WithValueCellLayout(tc.logical, tc.storage)
			if !got.Equals(tc.logical) || !tc.logical.Equals(got) || !got.Equals(tc.want) || !tc.want.Equals(got) {
				t.Fatalf("layout transfer changed the logical type: got %s, logical %s, want %s", got, tc.logical, tc.want)
			}
			if !SameValueCellLayout(got, tc.want) || !SameValueCellLayout(tc.want, got) {
				t.Fatalf("layout transfer lost or invented storage authority: got %s, want %s", got, tc.want)
			}
			alias := WithValueCellLayout(got, tc.storage)
			if !alias.Equals(got) || !got.Equals(alias) || !SameValueCellLayout(alias, got) || !SameValueCellLayout(got, alias) {
				t.Fatalf("a subsequent alias read changed logical presence or storage: got %s, alias %s", got, alias)
			}
		})
	}
	if got := NewOptional(Unknown); got.Kind() != KindUnknown {
		t.Fatal("layout preservation must not change the existing optional constructor contract", got)
	}
}
