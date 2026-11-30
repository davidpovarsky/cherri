package types

import "testing"

func TestPaginateSelectorLogicalListAndStorage(t *testing.T) {
	for _, element := range []Type{Text, Number, Bool, NewOptional(Bool), NewList(Number), NewMap(Text, NewList(Bool))} {
		t.Run(element.String(), func(t *testing.T) {
			native, selected := NewList(element), NewCellList(element)
			if !native.Equals(selected) || !selected.Equals(native) || !native.AssignableTo(selected) || !selected.AssignableTo(native) || native.String() != selected.String() {
				t.Fatal("storage changed logical List<T> compatibility")
			}
			if native.ExplicitValueCells() || !selected.ExplicitValueCells() || SameValueCellLayout(native, selected) || SameValueCellLayout(selected, native) {
				t.Fatal("explicit layout was erased or fabricated")
			}
			if !TaggedListElements(selected) || !PrivateValueTransport(selected) || !InlineDataNeedsCells(selected) {
				t.Fatal("selected List escaped private storage boundaries")
			}
			joined, okay := NewUnion(native, selected).(UnionType)
			if !okay || len(joined.Members) != 2 {
				t.Fatal("semantic equality collapsed two different storage layouts")
			}
			if deduplicated := NewUnion(selected, selected); !SameValueCellLayout(deduplicated, selected) {
				t.Fatal("one original storage layout was duplicated")
			}
		})
	}
}

func TestPaginateSelectorLayoutSurvivesAnnotations(t *testing.T) {
	for _, tc := range []struct {
		name             string
		logical, storage Type
	}{
		{"list", NewList(Bool), NewCellList(Bool)},
		{"optional", NewOptional(NewList(Bool)), NewOptional(NewCellList(Bool))},
		{"refined", NewList(Bool), NewOptional(NewCellList(Bool))},
		{"map", NewMap(Text, NewList(Bool)), NewMap(Text, NewCellList(Bool))},
		{"nested", NewList(NewList(Number)), NewList(NewCellList(Number))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := WithValueCellLayout(tc.logical, tc.storage)
			if !got.Equals(tc.logical) || !PrivateValueTransport(got) {
				t.Fatal("annotation changed logical type or hid private storage", got)
			}
			want := tc.storage
			if optional, okay := want.(OptionalType); okay && tc.logical.Kind() != KindOptional {
				want = optional.Inner
			}
			if !SameValueCellLayout(got, want) {
				t.Fatal("annotation/refinement lost a nested selector layout")
			}
		})
	}
	if got := WithValueCellLayout(NewList(Bool), NewList(Bool)).(ListType); got.ExplicitValueCells() {
		t.Fatal("ordinary annotation manufactured selector authority")
	}
}

func TestPaginateSelectorLayoutUnionAlternatives(t *testing.T) {
	native, selected := NewList(Number), NewCellList(Number)
	orders := []struct {
		name  string
		value Type
	}{
		{"native_first", NewUnion(native, selected)},
		{"selected_first", NewUnion(selected, native)},
	}
	for _, logical := range orders {
		for _, stored := range orders {
			t.Run("self/"+logical.name+"/"+stored.name, func(t *testing.T) {
				got := WithValueCellLayout(logical.value, stored.value)
				union, okay := got.(UnionType)
				if !okay || len(union.Members) != 2 || !SameValueCellLayout(got, logical.value) {
					t.Fatal("semantic equality erased a real storage alternative", got)
				}
				if again := WithValueCellLayout(got, stored.value); !SameValueCellLayout(got, again) {
					t.Fatal("layout transfer is not idempotent", got, again)
				}
			})
		}
		for _, tc := range []struct {
			name         string
			read, stored Type
			optional     bool
		}{
			{"refined", native, logical.value, false},
			{"refined_optional", native, NewOptional(logical.value), false},
			{"optional", NewOptional(native), NewOptional(logical.value), true},
			{"present_optional", NewOptional(native), logical.value, true},
		} {
			t.Run(tc.name+"/"+logical.name, func(t *testing.T) {
				got := WithValueCellLayout(tc.read, tc.stored)
				inner := got
				optional, isOptional := got.(OptionalType)
				if isOptional != tc.optional {
					t.Fatal("layout transfer changed logical presence", got)
				}
				if isOptional {
					inner = optional.Inner
				}
				union, okay := inner.(UnionType)
				if !okay || len(union.Members) != 2 || !SameValueCellLayout(inner, logical.value) || !got.AssignableTo(tc.read) {
					t.Fatal("refinement silently selected a storage layout", got)
				}
			})
		}
	}
	for _, tc := range []struct {
		name                   string
		read, stored, expected Type
	}{
		{"unique_cell_alternative", native, NewUnion(Text, selected), selected},
		{"unique_cell_alternative_reversed", native, NewUnion(selected, Text), selected},
		{"unique_native_alternative", native, NewUnion(Text, native), native},
		{"unique_native_alternative_reversed", native, NewUnion(native, Text), native},
		{"optional_unique_alternative", native, NewUnion(Text, NewOptional(selected)), selected},
		{"one_actual_layout", NewUnion(native, selected), selected, selected},
		{"ordinary_native_layout", native, native, native},
		{"nested_map_alternatives", NewMap(Text, native), NewMap(Text, NewUnion(native, selected)), NewMap(Text, NewUnion(native, selected))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := WithValueCellLayout(tc.read, tc.stored)
			if !SameValueCellLayout(got, tc.expected) || !got.AssignableTo(tc.read) {
				t.Fatal("unrelated or absent layout authority changed a read", got, tc.expected)
			}
		})
	}
}
