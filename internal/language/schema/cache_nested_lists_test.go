package schema

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestCacheNestedListAdmission(t *testing.T) {
	var number2 = types.NewList(types.NewList(types.Number))
	var number3 = types.NewList(number2)
	var text4 = types.NewList(types.NewList(types.NewList(types.NewList(types.Text))))
	for _, tc := range []struct {
		name  string
		value types.Type
		kind  string
	}{
		{"number", number2, "list<cell<list<number>>>"},
		{"bool", types.NewList(types.NewList(types.Bool)), "list<cell<list<bool>>>"},
		{"depth3", number3, "list<cell<list<cell<list<number>>>>>"},
		{"depth4", text4, "list<cell<list<cell<list<cell<list<text>>>>>>>"},
		{"map_nested", types.NewMap(types.Text, number2), "map<list<list<number>>>"},
		{"nested_map", types.NewList(types.NewList(types.NewMap(types.Text, types.Number))), "list<cell<list<map<number>>>>"},
		{"nested_optional", types.NewList(types.NewList(types.NewOptional(types.Bool))), "list<cell<list<optional<bool>>>>"},
		{"nested_null", types.NewList(types.NewList(types.JsonNull)), "list<cell<list<null>>>"},
		{"nested_file", types.NewList(types.NewList(types.File)), ""},
		{"nested_date", types.NewList(types.NewList(types.Date)), ""},
		{"nested_unknown", types.NewList(types.NewList(types.Unknown)), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := CacheValueKind(tc.value); got != tc.kind {
				t.Fatalf("nested layout identity %q want %q", got, tc.kind)
			}
		})
	}
}
