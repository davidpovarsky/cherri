package main

import (
	"fmt"
	"testing"
)

func TestP15CacheStableStorageContracts(t *testing.T) {
	for _, tc := range []struct{ name, prelude, body, kind string }{
		{"alias_chain", "var value:Optional<Bool>=false\n", "let first=value\nlet second=first\nvalue=none\nyield second", "optional<bool>"},
		{"assigned_present", "var value:Optional<Bool>=none\n", "value=false\nyield value", "optional<bool>"},
		{"empty_list_alias", "let value:Optional<List<Number>>=[]\n", "let first=value\nlet second=first\nyield second", "optional<list<number>>"},
		{"empty_map_alias", "let value:Optional<Map<Text,Number>>={}\n", "let saved=value\nyield saved", "optional<map<number>>"},
		{"local_branches", "", "if true {let x:Optional<Bool>=false\nyield x} else {let x:Optional<Bool>=true\nyield x}", "optional<bool>"},
		{"branch_alias", "var value:Optional<Number>=0\n", "if true {let saved=value\nvalue=none\nyield saved} else {yield value}", "optional<number>"},
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				var source = fmt.Sprintf("shortcut \"cache stable contract\" {version:\"27\"}\n%slet cached=cache(key:\"P15_COMPLEX_KEY\",ttl:300){text(\"P15_CACHE_BODY_ONCE\")\n%s}\nvar present=0\nif cached!=none {present=1}\nreturn present\n", tc.prelude, tc.body)
				var actions, err = p15CacheCompileRecord(t, source, false, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15CacheNestedGraphContract(actions, tc.kind, false); err != nil {
					t.Fatal(err)
				}
				if err := p15CachePresenceConsumerError(actions); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
