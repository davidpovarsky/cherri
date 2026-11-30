package backend

import (
	"errors"
	"fmt"
	"testing"
)

func TestScopedCacheStructuralShapeBoundary(t *testing.T) {
	var number = &CacheValueShape{Kind: "number"}
	var list = &CacheValueShape{Kind: "list", Element: number}
	var cycle = &CacheValueShape{Kind: "list"}
	cycle.Element = cycle
	for _, tc := range []struct {
		name     string
		shape    *CacheValueShape
		identity string
	}{
		{"list", list, "list<number>"},
		{"map_list", &CacheValueShape{Kind: "map", Element: list}, "map<list<number>>"},
		{"null", &CacheValueShape{Kind: "null"}, "null"},
		{"top_scalar", number, ""},
		{"cycle", cycle, ""},
		{"nested_list", &CacheValueShape{Kind: "list", Element: list}, ""},
		{"nested_null", &CacheValueShape{Kind: "map", Element: &CacheValueShape{Kind: "null"}}, "map<null>"},
		{"unknown", &CacheValueShape{Kind: "map", Element: &CacheValueShape{Kind: "unknown"}}, ""},
		{"file", &CacheValueShape{Kind: "map", Element: &CacheValueShape{Kind: "file"}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.shape.Identity(); got != tc.identity {
				t.Fatalf("identity %q want %q", got, tc.identity)
			}
		})
	}
}

func TestScopedCacheStructuralPreviousAndFailures(t *testing.T) {
	for _, stage := range []string{"success", "capture", "restore", "body", "ttl0"} {
		t.Run(stage, func(t *testing.T) {
			var sentinel = errors.New("controlled-" + stage)
			var shape = &CacheValueShape{Kind: "list", Element: &CacheValueShape{Kind: "text"}}
			var config = ScopedCacheConfig{Namespace: "source-proven-shape", Kind: shape.Identity(), Shape: shape, TTL: 300}
			if stage == "ttl0" {
				config.TTL = 0
			}
			var emitted []cacheSnapshotEmission
			var serial, bodyCalls, bodyAt int
			var result, err = EmitScopedCache(config, "private",
				func() string { serial++; return fmt.Sprintf("S-%d", serial) },
				func(id string, p map[string]any, _, _ string) error {
					emitted = append(emitted, cacheSnapshotEmission{id, p})
					if stage == "capture" && id == "is.workflow.actions.setvariable" && p["WFVariableName"] == "private_input" {
						return sentinel
					}
					if stage == "restore" && id == "is.workflow.actions.getvariable" && cacheSnapshotVariable(p["WFVariable"]) == "private_input" {
						return sentinel
					}
					return nil
				}, func() (*Reference, error) {
					bodyCalls++
					bodyAt = len(emitted)
					if stage == "body" {
						return nil, sentinel
					}
					return &Reference{Kind: RefMutableBinding, ProducerName: "source-list"}, nil
				})
			if stage == "capture" || stage == "restore" || stage == "body" {
				var want = 0
				if stage == "body" {
					want = 1
				}
				if !errors.Is(err, sentinel) || bodyCalls != want {
					t.Fatal("failure changed body boundary", err, bodyCalls)
				}
				return
			}
			if err != nil || result == nil || bodyCalls != 1 {
				t.Fatal(result, err, bodyCalls)
			}
			if stage == "ttl0" {
				if bodyAt != 0 || len(emitted) != 1 || emitted[0].id != "is.workflow.actions.getvariable" {
					t.Fatal("TTL0 added helper", emitted)
				}
				return
			}
			if emitted[0].id != "is.workflow.actions.setvariable" || emitted[0].params["WFVariableName"] != "private_input" {
				t.Fatal("capture not first")
			}
			if _, found := emitted[0].params["WFInput"]; found {
				t.Fatal("Previous was fabricated")
			}
			if bodyAt < 2 || emitted[bodyAt-1].id != "is.workflow.actions.getvariable" || cacheSnapshotVariable(emitted[bodyAt-1].params["WFVariable"]) != "private_input" {
				t.Fatal("restore separated from body")
			}
			for _, action := range emitted {
				if action.id == "is.workflow.actions.alert" || action.id == "is.workflow.actions.exit" {
					t.Fatal("structural domain rejection aborts body result")
				}
			}
		})
	}
}

func TestScopedCacheStructuralIdentityMismatchDoesNotRunBody(t *testing.T) {
	var calls int
	var _, err = EmitScopedCache(ScopedCacheConfig{Namespace: "x", Kind: "list<bool>", Shape: &CacheValueShape{Kind: "list", Element: &CacheValueShape{Kind: "number"}}, TTL: 300},
		"private", func() string { t.Fatal("invalid type requested output identity"); return "" },
		func(string, map[string]any, string, string) error { t.Fatal("invalid type emitted action"); return nil },
		func() (*Reference, error) { calls++; return nil, nil })
	if err == nil || calls != 0 {
		t.Fatal("mismatched recursive type acquired body authority", err, calls)
	}
}
