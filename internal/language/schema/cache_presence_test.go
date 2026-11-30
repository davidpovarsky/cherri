package schema

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestCacheIndependentPresenceShapeIdentity(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value types.Type
		want  string
	}{
		{"number", types.Number, "number"},
		{"optional_number", types.NewOptional(types.Number), "optional<number>"},
		{"optional_bool", types.NewOptional(types.Bool), "optional<bool>"},
		{"optional_null", types.NewOptional(types.JsonNull), "optional<null>"},
		{"list_null", types.NewList(types.JsonNull), "list<null>"},
		{"map_optional", types.NewMap(types.Text, types.NewOptional(types.Bool)), "map<optional<bool>>"},
		{"map_inline_nested", types.NewMap(types.Text, types.NewList(types.NewList(types.Number))), "map<list<list<number>>>"},
		{"native_nested_map", types.NewList(types.NewList(types.NewMap(types.Text, types.Number))), "list<cell<list<map<number>>>>"},
		{"untyped_none", types.OptionalType{Inner: types.Unknown}, ""},
		{"optional_file", types.NewOptional(types.File), ""},
		{"optional_date", types.NewOptional(types.Date), ""},
		{"opaque_json", types.JsonValue, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := CacheValueKind(tc.value); got != tc.want {
				t.Fatalf("kind=%q want %q", got, tc.want)
			}
		})
	}
	var options = CacheOptions{Key: "presence", TTL: 300}
	var seen = map[string]bool{}
	for _, kind := range []string{"text", "number", "bool", "null", "optional<text>", "optional<number>", "optional<bool>", "optional<null>", "map<text>"} {
		var namespace = options.Namespace(kind)
		if seen[namespace] {
			t.Fatalf("value/presence types share persistence identity: %s", kind)
		}
		seen[namespace] = true
	}
}
