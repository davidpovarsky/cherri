package backend

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestDebugSourceTypeKeepsExplicitLayoutBoundaries(t *testing.T) {
	for _, tc := range []struct {
		source        types.Type
		kind, element string
		cardinality   int
	}{
		{types.Bool, "Bool", "", 1}, {types.Number, "Number", "", 1}, {types.Text, "Text", "", 1}, {types.Date, "Date", "", 1},
		{types.NewList(types.Number), "List", "Number", -1}, {types.NewList(types.Bool), "List", "Bool", -1},
		{types.NewList(types.Unknown), "List", "Unknown", 0}, {types.NewList(types.NewList(types.Number)), "UnsupportedList", "", -2},
		{types.NewOptional(types.Bool), "Optional", "", -2}, {types.JsonNull, "JsonNull", "", -2}, {types.JsonValue, "JsonValue", "", -2}, {types.File, "Unknown", "", -2},
	} {
		got := DebugSourceTypeFor(tc.source)
		if got.Kind != tc.kind || got.Element != tc.element || got.ExactCardinality() != tc.cardinality {
			t.Fatalf("%s: %+v cardinality %d", tc.source.String(), got, got.ExactCardinality())
		}
	}
	if (DebugSourceType{Kind: "Bool", Element: "Number"}).Valid() {
		t.Fatal("malformed scalar descriptor accepted")
	}
	if DebugFlatListSourceType([]DebugSourceType{{Kind: "Bool"}, {Kind: "Number"}}).Kind != "UnsupportedList" {
		t.Fatal("heterogeneous list erased distinct source element types")
	}
	if DebugFlatListSourceType([]DebugSourceType{{Kind: "Number"}, {Kind: "Number"}}) != (DebugSourceType{Kind: "List", Element: "Number"}) {
		t.Fatal("homogeneous source list lost")
	}
}
