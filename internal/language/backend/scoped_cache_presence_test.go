package backend

import "testing"

func TestScopedCachePresenceShapeAuthority(t *testing.T) {
	var number = &CacheValueShape{Kind: "number"}
	var optional = &CacheValueShape{Kind: "optional", Element: number}
	var cycle = &CacheValueShape{Kind: "optional"}
	cycle.Element = &CacheValueShape{Kind: "list", Element: cycle}
	for _, tc := range []struct {
		name  string
		shape *CacheValueShape
		want  string
	}{
		{"optional", optional, "optional<number>"},
		{"list_optional", &CacheValueShape{Kind: "list", Element: optional}, "list<optional<number>>"},
		{"nested_null", &CacheValueShape{Kind: "map", Element: &CacheValueShape{Kind: "null"}}, "map<null>"},
		{"inline_list", &CacheValueShape{Kind: "map", Element: &CacheValueShape{Kind: "list", Inline: true, Element: &CacheValueShape{Kind: "list", Element: number}}}, "map<list<list<number>>>"},
		{"optional_without_type", &CacheValueShape{Kind: "optional"}, ""},
		{"nested_optional_wrapper", &CacheValueShape{Kind: "optional", Element: optional}, ""},
		{"optional_with_list_bit", &CacheValueShape{Kind: "optional", Element: number, CellElements: true}, ""},
		{"optional_with_inline_bit", &CacheValueShape{Kind: "optional", Element: number, Inline: true}, ""},
		{"inline_scalar", &CacheValueShape{Kind: "list", Element: &CacheValueShape{Kind: "number", Inline: true}}, ""},
		{"inline_without_nested_list", &CacheValueShape{Kind: "list", Element: number, Inline: true}, ""},
		{"conflicting_list_bits", &CacheValueShape{Kind: "list", Element: &CacheValueShape{Kind: "list", Element: number}, Inline: true, CellElements: true}, ""},
		{"cycle", cycle, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.shape.Identity(); got != tc.want {
				t.Fatalf("shape %q want %q", got, tc.want)
			}
			if tc.want == "" {
				var _, err = EmitScopedCache(ScopedCacheConfig{Namespace: "x", Kind: "optional<number>", Shape: tc.shape, TTL: 300}, "private",
					func() string { t.Fatal("invalid shape acquired producer identity"); return "" },
					func(string, map[string]any, string, string) error {
						t.Fatal("invalid shape emitted native work")
						return nil
					},
					func() (*Reference, error) { t.Fatal("invalid shape executed body compiler"); return nil, nil })
				if err == nil {
					t.Fatal("invalid shape admitted")
				}
			}
		})
	}
}
