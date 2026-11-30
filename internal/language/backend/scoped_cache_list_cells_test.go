package backend

import "testing"

func TestScopedCacheNestedListShapeBoundary(t *testing.T) {
	var leaf = &CacheValueShape{Kind: "number"}
	var list = &CacheValueShape{Kind: "list", Element: leaf}
	var nested = &CacheValueShape{Kind: "list", Element: list, CellElements: true}
	var deep = &CacheValueShape{Kind: "list", Element: nested, CellElements: true}
	var cycle = &CacheValueShape{Kind: "list", CellElements: true}
	cycle.Element = cycle
	for _, tc := range []struct {
		name  string
		shape *CacheValueShape
		want  string
	}{
		{"nested", nested, "list<cell<list<number>>>"},
		{"deep", deep, "list<cell<list<cell<list<number>>>>>"},
		{"missing_cell_bit", &CacheValueShape{Kind: "list", Element: list}, ""},
		{"cell_over_scalar", &CacheValueShape{Kind: "list", Element: leaf, CellElements: true}, ""},
		{"cell_on_scalar", &CacheValueShape{Kind: "number", CellElements: true}, ""},
		{"cell_on_null", &CacheValueShape{Kind: "null", CellElements: true}, ""},
		{"cell_on_map", &CacheValueShape{Kind: "map", Element: list, CellElements: true}, ""},
		{"missing_element", &CacheValueShape{Kind: "list", CellElements: true}, ""},
		{"map_with_nested", &CacheValueShape{Kind: "map", Element: nested}, "map<list<cell<list<number>>>>"},
		{"list_map_with_nested", &CacheValueShape{Kind: "list", Element: &CacheValueShape{Kind: "map", Element: nested}}, "list<map<list<cell<list<number>>>>>"},
		{"nested_map", &CacheValueShape{Kind: "list", Element: &CacheValueShape{Kind: "list", Element: &CacheValueShape{Kind: "map", Element: leaf}}, CellElements: true}, "list<cell<list<map<number>>>>"},
		{"cycle", cycle, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.shape.Identity(); got != tc.want {
				t.Fatalf("identity=%q want %q", got, tc.want)
			}
			if tc.want != "" {
				return
			}
			var bodyCalls int
			var _, err = EmitScopedCache(ScopedCacheConfig{Namespace: "source-bound", Kind: "list<cell<list<number>>>", Shape: tc.shape, TTL: 300},
				"private", func() string { t.Fatal("invalid shape requested an output ID"); return "" },
				func(string, map[string]any, string, string) error {
					t.Fatal("invalid shape emitted an action")
					return nil
				},
				func() (*Reference, error) { bodyCalls++; return nil, nil })
			if err == nil || bodyCalls != 0 {
				t.Fatal("invalid layout gained cache lifecycle", err, bodyCalls)
			}
		})
	}
}
