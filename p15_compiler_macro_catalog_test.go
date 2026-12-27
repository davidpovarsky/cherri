package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func TestP15CompilerMacroCatalogBoundary(t *testing.T) {
	var body, err = os.ReadFile("docs/apple-runtime/p10/p10-505-execution-evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var frozen struct {
		Total      int `json:"totalCatalogEntries"`
		Callables  int `json:"callableCount"`
		Constructs int `json:"constructCount"`
		Entries    []struct {
			Name               string `json:"name"`
			ShortcutIdentifier string `json:"shortcutIdentifier"`
			CompilerConstruct  bool   `json:"compilerConstruct"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(body, &frozen); err != nil {
		t.Fatal(err)
	}
	// ed59e7d5 covers the original 722 identities. Check every one,
	// then pin the expanded inventory separately without relabelling evidence.
	var canonical = p15CurrentNativeCatalogIdentities(t)
	if frozen.Total != 722 || frozen.Callables+frozen.Constructs != frozen.Total || len(frozen.Entries) != frozen.Total {
		t.Fatal("historical native catalog partition changed")
	}
	var constructs int
	type identity struct {
		identifier string
		construct  bool
	}
	var expected = make(map[string]identity, len(frozen.Entries))
	for _, entry := range frozen.Entries {
		if _, duplicate := expected[entry.Name]; duplicate || entry.Name == "" {
			t.Fatalf("duplicate or empty frozen catalog identity: %q", entry.Name)
		}
		want, found := canonical[entry.Name]
		if !found || entry.ShortcutIdentifier != want.identifier || entry.CompilerConstruct != want.construct {
			t.Fatalf("recorded native catalog identity differs from current definitions: %s", entry.Name)
		}
		if entry.CompilerConstruct {
			constructs++
		}
		expected[entry.Name] = identity{entry.ShortcutIdentifier, entry.CompilerConstruct}
	}

	if constructs != frozen.Constructs {
		t.Fatal("historical construct count changed")
	}
	// b7fe2aea records 948 entries and 818fc1c1 adds 26. A new callable,
	// a changed wire identifier or a construct reclassification requires review.
	digest := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(canonical)) {
		entry := canonical[name]
		fmt.Fprintf(digest, "%s\t%s\t%t\n", name, entry.identifier, entry.construct)
		expected[name] = identity{entry.identifier, entry.construct}
	}
	if fmt.Sprintf("%x", digest.Sum(nil)) != "a295ff0a5dd55c191cab137fe022e16eefe48f85c0819e3c4c91d40c71787128" {
		t.Fatalf("native catalog identity digest changed: %x", digest.Sum(nil))
	}

	// Use the original raw505 initialization so macro registration and repeated
	// resets cannot accidentally hide the catalog boundary.
	var initialize = func() {
		resetCompilerStateFully()
		schema.ResetDefaultRegistry()
		relativePath = ""
		resetParser()
		markBuiltins()
		defineRawAction()
		loadStandardActions()
	}
	var previousRelativePath = relativePath
	t.Cleanup(func() {
		resetCompilerStateFully()
		schema.ResetDefaultRegistry()
		relativePath = previousRelativePath
	})
	var nearNames = []string{"paginateSelectUser", "PaginateSelect", "paginateSelected", "vendor.paginateSelect"}

	t.Run("frozen_505_identity_and_reset", func(t *testing.T) {
		for pass := 0; pass < 2; pass++ {
			initialize()
			for _, name := range []string{"paginate", "paginateSelect"} {
				if actions[name] == nil || actions[name].makeParams == nil {
					t.Fatalf("semantic macro is no longer registered: %s", name)
				}
				if !isDebugStdlibMacro(name) || isRemovableDiagnosticMacro(name) {
					t.Fatalf("semantic macro crossed the catalog or Release boundary: %s", name)
				}
			}
			var before = maps.Clone(actions)
			var catalog = buildActionCatalog()
			if len(catalog) != len(expected) {
				t.Fatalf("expected all %d current native catalog identities, got %d", len(expected), len(catalog))
			}
			var actual = make(map[string]identity, len(catalog))
			for _, entry := range catalog {
				if _, duplicate := actual[entry.Name]; duplicate {
					t.Fatalf("duplicate current catalog identity: %s", entry.Name)
				}
				actual[entry.Name] = identity{entry.ShortcutIdentifier, entry.CompilerConstruct}
			}
			if !maps.Equal(actual, expected) {
				t.Fatal("native catalog names, Apple identifiers, or construct flags changed")
			}
			if !maps.Equal(actions, before) {
				t.Fatal("catalog construction replaced or removed registered definitions")
			}
		}
	})

	t.Run("exact_name_callable_aliases", func(t *testing.T) {
		initialize()
		if actions["getVariable"] == nil {
			t.Fatal("native getVariable definition missing")
		}
		var saved = actions
		defer func() { actions = saved }()
		actions = maps.Clone(actions)
		for _, name := range nearNames {
			var definition = *actions["getVariable"]
			actions[name] = &definition
			if isDebugStdlibMacro(name) {
				t.Fatalf("exact-name macro classification swallowed a user callable: %s", name)
			}
		}
		var catalog = buildActionCatalog()
		if len(catalog) != len(expected)+len(nearNames) {
			t.Fatal("catalog removed a similarly named callable")
		}
		var byName = make(map[string]catalogActionInfo, len(catalog))
		for _, entry := range catalog {
			byName[entry.Name] = entry
		}
		for _, name := range nearNames {
			entry, found := byName[name]
			if !found || entry.CompilerConstruct || entry.ShortcutIdentifier != "is.workflow.actions.getvariable" {
				t.Fatalf("similarly named callable lost its native identity: %s", name)
			}
		}
	})

	t.Run("reverse_registry_excludes_only_macros", func(t *testing.T) {
		initialize()
		if actions["getVariable"] == nil {
			t.Fatal("native getVariable definition missing")
		}
		var definitions = maps.Clone(actions)
		for _, name := range nearNames {
			var definition = *actions["getVariable"]
			definitions[name] = &definition
		}
		var registry = BuildReverseActionRegistryFromMap(definitions)
		for _, name := range []string{"paginate", "paginateSelect"} {
			if _, found := registry.ByCallableName[name]; found {
				t.Fatalf("compiler macro became a reverse native alias: %s", name)
			}
		}
		for _, name := range append([]string{"getVariable"}, nearNames...) {
			candidate, found := registry.ByCallableName[name]
			if !found || candidate.AppleIdentifier != "is.workflow.actions.getvariable" {
				t.Fatalf("native reverse callable was lost: %s", name)
			}
		}
		var indexed = map[string]bool{}
		for _, candidate := range registry.ByAppleIdentifier["is.workflow.actions.getvariable"] {
			if candidate.CallableName == "paginate" || candidate.CallableName == "paginateSelect" {
				t.Fatalf("macro leaked through reverse identifier index: %s", candidate.CallableName)
			}
			indexed[candidate.CallableName] = true
		}
		for _, name := range append([]string{"getVariable"}, nearNames...) {
			if !indexed[name] {
				t.Fatalf("native reverse identifier index lost callable: %s", name)
			}
		}
	})
}
