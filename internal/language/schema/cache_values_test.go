package schema

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestCacheStructuralAdmission(t *testing.T) {
	for _, tc := range []struct {
		value types.Type
		kind  string
	}{
		{types.NewList(types.Text), "list<text>"},
		{types.NewList(types.Number), "list<number>"},
		{types.NewList(types.Bool), "list<bool>"},
		{types.NewMap(types.Text, types.Number), "map<number>"},
		{types.NewMap(types.Text, types.NewList(types.Bool)), "map<list<bool>>"},
		{types.NewList(types.NewMap(types.Text, types.NewList(types.Number))), "list<map<list<number>>>"},
		{types.JsonNull, "null"},
		{types.NewList(types.NewList(types.Number)), "list<cell<list<number>>>"},
		{types.NewList(types.NewOptional(types.Bool)), "list<optional<bool>>"},
		{types.NewMap(types.Text, types.JsonNull), "map<null>"},
		{types.NewMap(types.Number, types.Text), ""},
		{types.NewList(types.Date), ""},
		{types.NewList(types.File), ""},
		{types.NewList(types.Unknown), ""},
		{types.NewOptional(types.JsonNull), "optional<null>"},
	} {
		t.Run(tc.value.String(), func(t *testing.T) {
			if got := CacheValueKind(tc.value); got != tc.kind {
				t.Fatalf("kind=%q want %q", got, tc.kind)
			}
		})
	}
}
func TestCacheStructuralNamespace(t *testing.T) {
	var options = CacheOptions{Key: "קובץ", TTL: 300}
	var key = sha256.Sum256([]byte(options.Key))
	var seen = map[string]bool{}
	for _, global := range []bool{false, true} {
		options.Global = global
		var scope = "local"
		if global {
			scope = "global"
		}
		for _, kind := range []string{"list<number>", "list<bool>", "map<number>", "map<list<number>>", "null"} {
			var shape = sha256.Sum256([]byte(kind))
			var want = "cherri.cache.v2." + scope + "." + hex.EncodeToString(shape[:]) + "." + hex.EncodeToString(key[:])
			var got = options.Namespace(kind)
			if got != want || seen[got] || strings.Contains(got, options.Key) {
				t.Fatalf("namespace identity: %q want %q", got, want)
			}
			seen[got] = true
		}
	}
}
