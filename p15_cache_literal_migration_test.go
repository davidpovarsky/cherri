package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
)

// These literal values and expected storage identities are authored independently
// of the cache's type join. Retain the original migration fixture unchanged.
func TestP15CacheLiteralMigrationOriginalFixture(t *testing.T) {
	path := "tests/cache-presence-shapes.cherri"
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	migrated, diagnostics, err := migrate.MigrateSourceWithDiagnosticsAtPath(string(original), path)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("original fixture migration: %v %v", err, diagnostics)
	}
	if !strings.Contains(migrated, "outputMode: \"legacy\"") ||
		!strings.Contains(migrated, `yield {"empty": [], "values": [0, -2.5, 7]}`) {
		t.Fatalf("migration changed the original value or entry output contract:\n%s", migrated)
	}
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			actions, err := p15CacheCompileRecord(t, migrated, false, profile)
			if err != nil {
				t.Fatal("unchanged migrated literal must retain its proven recursive shape", err)
			}
			p15CacheLiteralStorageContract(t, actions, "recursive-literal-example", "map<list<number>>")
			// The migrated entry preserves Legacy output. It must not silently
			// gain the V2 main-void sentinel after its existing final producer.
			if len(actions) == 0 || actions[len(actions)-1].WFWorkflowActionIdentifier == "is.workflow.actions.nothing" {
				t.Fatal("migrated cache acquired a new empty main result")
			}
		})
	}
}

func TestP15CacheLiteralRecursiveShapeGraphs(t *testing.T) {
	for _, tc := range []struct{ name, value, kind string }{
		{"map_lists", `{"empty":[],"values":[0,-2.5,7]}`, "map<list<number>>"},
		{"map_lists_reverse", `{"values":[false,true],"empty":[]}`, "map<list<bool>>"},
		{"map_maps", `{"empty":{},"values":{"zero":0}}`, "map<map<number>>"},
		{"list_maps", `[{},{"zero":0}]`, "list<map<number>>"},
		{"map_nested", `{"empty":[],"lists":[[],[0],[]]}`, "map<list<list<number>>>"},
		{"null_lists", `{"empty":[],"values":[null]}`, "map<list<null>>"},
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				source := "shortcut \"cache literal shapes\" {version:27}\n" +
					"let cached=cache(key:\"P15_COMPLEX_KEY\",ttl:300){\n" +
					"text(\"P15_CACHE_BODY_ONCE\")\nyield " + tc.value + "\n}\nreturn count(cached)\n"
				actions, err := p15CacheCompileRecord(t, source, false, profile)
				if err != nil {
					t.Fatal("authored empty literal lost its concrete sibling evidence", err)
				}
				p15CacheLiteralStorageContract(t, actions, "P15_COMPLEX_KEY", tc.kind)
				bodies := 0
				for _, action := range actions {
					if action.WFWorkflowActionIdentifier == "is.workflow.actions.gettext" &&
						action.WFWorkflowActionParameters["WFTextActionText"] == "P15_CACHE_BODY_ONCE" {
						bodies++
					}
				}
				if bodies != 1 {
					t.Fatalf("cache body duplicated or omitted: %d", bodies)
				}
			})
		}
	}
}

func TestP15CacheLiteralUnprovedShapesRemainRejected(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"unreachable_literal_after_return", "return 1\nyield {\"empty\":[],\"values\":[0]}"},
		{"empty_list", "yield []"},
		{"empty_map", "yield {}"},
		{"only_empty_children", `yield {"empty":[]}`},
		{"mixed_scalar", "yield [0,false]"},
		{"mixed_siblings", `yield {"empty":[],"numbers":[0],"text":["x"]}`},
		{"absent_child", `yield {"empty":[],"values":[none]}`},
		{"null_and_absence", "yield [null,none]"},
		{"empty_alias", `let opaque=[];yield {"empty":[],"values":opaque}`},
		{"runtime_unknown", `let opaque=native.action("is.workflow.actions.gettext",parameters:{"WFTextActionText":"unknown"});yield {"empty":[],"values":opaque}`},
		{"mutable_any", `var opaque:AnyContent=[0];opaque=text("changed");yield {"empty":[],"values":opaque}`},
		{"date_collection", `yield {"empty":[],"values":[currentDate()]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "shortcut \"cache unproved literal\" {version:27}\n" +
				"let cached=cache(key:\"P15_COMPLEX_KEY\",ttl:300){\n" + tc.body + "\n}\nreturn 1\n"
			data, err := CompileSourceToPlist("cache-literal-rejected.cherri", source)
			if err == nil || !strings.Contains(err.Error(), "E_CACHE_VALUE_TYPE") || len(data) != 0 {
				t.Fatalf("unproved, absent or unsupported source acquired a persistent shape: bytes=%d error=%v", len(data), err)
			}
		})
	}
}

// The independent full-wire checker validates all producer/control references.
// Namespace expectations are calculated from literal expected contract strings;
// neither cache admission nor the implementation's type/shape helper is called.
func p15CacheLiteralStorageContract(t *testing.T, actions []ShortcutAction, key, kind string) {
	t.Helper()
	keyHash, kindHash := sha256.Sum256([]byte(key)), sha256.Sum256([]byte(kind))
	namespace := fmt.Sprintf("cherri.cache.v2.local.%x.%x", kindHash, keyHash)
	reads, writes := 0, 0
	for _, action := range actions {
		switch action.WFWorkflowActionIdentifier {
		case "is.workflow.actions.getstoredcontent", "is.workflow.actions.setstoredcontent":
			p := action.WFWorkflowActionParameters
			if p["WFStoredContentKey"] != namespace || p["WFStoredContentGlobalValue"] != false {
				t.Fatalf("recursive literal acquired a different persistent type or scope: %v", p)
			}
			if action.WFWorkflowActionIdentifier == "is.workflow.actions.getstoredcontent" {
				reads++
			} else {
				writes++
			}
		case "is.workflow.actions.runworkflow":
			t.Fatal("literal inference moved the body into a separate shortcut")
		}
	}
	if reads != 1 || writes != 1 {
		t.Fatalf("cache read/write count changed: %d/%d", reads, writes)
	}
	if err := p15CacheNativeWireError(actions); err != nil {
		t.Fatal(err)
	}
	// p15CacheCompileRecord retains the complete graph when requested, including
	// the original fixture's uninstrumented action sequence.
	if out := os.Getenv("P15_CACHE_TTL_OUT"); out != "" {
		if _, err := os.Stat(filepath.Join(out, strings.NewReplacer("/", "_", "\\", "_").Replace(t.Name())+".json")); err != nil {
			t.Fatal("missing retained actual graph", err)
		}
	}
}

func TestP15CacheLiteralTypedProducerIdentity(t *testing.T) {
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			source := "shortcut \"cache original producer\" {version:27}\n" +
				"let seed=text(\"P15_CACHE_TYPED_PRODUCER\")\n" +
				"let cached=cache(key:\"P15_COMPLEX_KEY\",ttl:0){yield seed}\nreturn cached\n"
			actions, err := p15CacheCompileRecord(t, source, false, profile)
			if err != nil {
				t.Fatal(err)
			}
			if err := p15CacheTypedProducerIdentityError(actions); err != nil {
				t.Fatal(err)
			}
			for _, field := range []string{"OutputUUID", "OutputName"} {
				t.Run("corrupt_"+field, func(t *testing.T) {
					changed := make([]ShortcutAction, len(actions))
					for i, action := range actions {
						changed[i] = action
						changed[i].WFWorkflowActionParameters = deepClonePlistMap(action.WFWorkflowActionParameters)
					}
					mutated := false
					for _, action := range changed {
						if action.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
							continue
						}
						for _, ref := range p15CacheCarrierRefs(action.WFWorkflowActionParameters["WFVariable"]) {
							ref[field] = "wrong-existing-typed-producer"
							mutated = true
						}
					}
					if !mutated || p15CacheTypedProducerIdentityError(changed) == nil {
						t.Fatal("typed producer oracle accepted a different identity", field)
					}
				})
			}
		})
	}
}

func p15CacheTypedProducerIdentityError(actions []ShortcutAction) error {
	want := []string{"is.workflow.actions.gettext", "is.workflow.actions.getvariable", "is.workflow.actions.output"}
	if len(actions) != len(want) {
		return fmt.Errorf("zero TTL typed cache changed the original producer sequence: %d actions", len(actions))
	}
	for i, identifier := range want {
		if actions[i].WFWorkflowActionIdentifier != identifier {
			return fmt.Errorf("zero TTL typed cache added a materialization action at %d", i)
		}
	}
	var identity, name any
	producers, consumed := 0, 0
	for _, action := range actions {
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.gettext" {
			p := action.WFWorkflowActionParameters
			if p["WFTextActionText"] != "P15_CACHE_TYPED_PRODUCER" {
				return fmt.Errorf("typed cache producer was converted through synthetic Text")
			}
			identity, name = p["UUID"], p["CustomOutputName"]
			producers++
		}
	}
	if producers != 1 || identity == nil || name == nil {
		return fmt.Errorf("expected one named original typed producer, got %d", producers)
	}
	for _, action := range actions {
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.getvariable" {
			for _, ref := range p15CacheCarrierRefs(action.WFWorkflowActionParameters["WFVariable"]) {
				if ref["OutputUUID"] == identity && ref["OutputName"] == name {
					consumed++
				}
			}
		}
	}
	if consumed != 1 {
		return fmt.Errorf("cache lost its original typed producer identity: %d matching consumers", consumed)
	}
	output := p15CacheCarrierRefs(actions[2].WFWorkflowActionParameters["WFOutput"])
	alias := actions[1].WFWorkflowActionParameters
	if len(output) != 1 || output[0]["OutputUUID"] != alias["UUID"] || output[0]["OutputName"] != alias["CustomOutputName"] {
		return fmt.Errorf("cache output lost its typed alias producer")
	}
	return nil
}
