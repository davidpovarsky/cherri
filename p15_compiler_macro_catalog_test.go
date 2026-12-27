package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func TestP15CompilerMacroCatalogBoundary(t *testing.T) {
	body := p15ExtractedGit(t, ".", "show", "ed59e7d589aa8f477802bdb833adf2dba4d061ad:docs/apple-runtime/p10/p10-505-execution-evidence.json")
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
	// ed59e7d5 recorded the 722-entry catalog before the shared compiler.
	// Keep every original identity and check the full current generated schema too.
	if fmt.Sprintf("%x", sha256.Sum256(body)) != "fa2a58475c59a39102ad0c8088fc9c86dc2f2be0bc7e2744cb5ad26d4c0ac0a4" {
		t.Fatal("historical catalog execution record changed")
	}
	var canonical = p15CurrentNativeCatalogIdentities(t)
	p15RequireCurrentNativeSchema(t, schema.DefaultRegistry())
	if frozen.Total != 722 || frozen.Callables != 714 || frozen.Constructs != 8 || len(frozen.Entries) != frozen.Total {
		t.Fatal("recorded native catalog partition changed")
	}
	var constructs int
	var recorded = make(map[string]bool, len(frozen.Entries))
	for _, entry := range frozen.Entries {
		if recorded[entry.Name] || entry.Name == "" {
			t.Fatalf("duplicate or empty frozen catalog identity: %q", entry.Name)
		}
		want, found := canonical[entry.Name]
		if !found || entry.ShortcutIdentifier != want.identifier || entry.CompilerConstruct != want.construct {
			t.Fatalf("recorded native catalog identity differs from current definitions: %s", entry.Name)
		}
		if entry.CompilerConstruct {
			constructs++
		}
		recorded[entry.Name] = true
	}

	if constructs != frozen.Constructs {
		t.Fatal("historical construct count changed")
	}
	// 818fc1c1 added 26 to the original 948, then f4c764c1 withdrew eight.
	// Pin every remaining name, wire identifier and construct flag.
	digest := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(canonical)) {
		entry := canonical[name]
		fmt.Fprintf(digest, "%s\t%s\t%t\n", name, entry.identifier, entry.construct)
	}
	if fmt.Sprintf("%x", digest.Sum(nil)) != "bd406fbb92293c3007243c7967514481eef8c5c48a4d8472837b0f2a1065e7de" {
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
			if len(catalog) != len(canonical) {
				t.Fatalf("expected all %d current native catalog identities, got %d", len(canonical), len(catalog))
			}
			var actual = make(map[string]p15NativeCatalogIdentity, len(catalog))
			for _, entry := range catalog {
				if _, duplicate := actual[entry.Name]; duplicate {
					t.Fatalf("duplicate current catalog identity: %s", entry.Name)
				}
				actual[entry.Name] = p15NativeCatalogIdentity{entry.ShortcutIdentifier, entry.CompilerConstruct}
			}
			if !maps.Equal(actual, canonical) {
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
		if len(catalog) != len(canonical)+len(nearNames) {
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
