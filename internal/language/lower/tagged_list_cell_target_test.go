package lower

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestTypedListCellTargetUsesCheckedCellLayout(t *testing.T) {
	union := types.NewUnion(types.NewOptional(types.Unknown), types.Bool, types.Number, types.Text,
		types.NewList(types.Unknown), types.NewMap(types.Text, types.Unknown), types.JsonNull)
	tagged := types.NewList(union)
	for _, tc := range []struct {
		name  string
		value types.Type
		want  bool
	}{
		{"heterogeneous_cells", tagged, true},
		{"optional_heterogeneous_cells", types.NewOptional(tagged), true},
		{"optional_bool_cells", types.NewList(types.NewOptional(types.Bool)), true},
		{"nested_optional_bool_cells", types.NewList(types.NewList(types.NewOptional(types.Bool))), true},
		{"existing_number_list", types.NewList(types.Number), true},
		{"opaque_native_list", types.NewList(types.AnyContent), false},
		{"untyped_list", types.NewList(types.Unknown), false},
		{"raw_file_list", types.NewList(types.File), false},
		{"raw_date_list", types.NewList(types.Date), false},
		{"not_a_list", types.NewMap(types.Text, types.Number), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list, okay := presentListCellTarget(tc.value)
			if okay != tc.want {
				t.Fatalf("checked List-cell boundary changed: type=%v got=%v want=%v", tc.value, okay, tc.want)
			}
			if okay && !list.Equals(presentType(tc.value)) {
				t.Fatal("List-cell admission changed the declared element contract")
			}
		})
	}
	// Representing an already checked List of cells is not persistence codec
	// admission. Keep the original unsupported union/File/native boundaries.
	for _, value := range []types.Type{tagged, types.NewList(types.File), types.NewList(types.AnyContent)} {
		if kind := schema.CacheValueKind(value); kind != "" {
			t.Fatalf("List representation silently admitted an unsupported cache codec: %v %q", value, kind)
		}
	}
}
