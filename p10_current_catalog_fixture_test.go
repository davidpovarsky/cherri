package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func p10CurrentFixtureCatalog(t *testing.T) (map[string]catalogActionInfo, *schema.Registry) {
	t.Helper()
	resetCompilerStateFully()
	schema.ResetDefaultRegistry()
	relativePath = ""
	resetParser()
	markBuiltins()
	defineRawAction()
	loadStandardActions()
	t.Cleanup(func() {
		resetCompilerStateFully()
		schema.ResetDefaultRegistry()
	})
	entries := make(map[string]catalogActionInfo)
	for _, entry := range buildActionCatalog() {
		if _, duplicate := entries[entry.Name]; duplicate {
			t.Fatalf("duplicate current catalog name %s", entry.Name)
		}
		entries[entry.Name] = entry
	}
	return entries, schema.DefaultRegistry()
}

// The embedded adapter is part of the real include ingress. Scanning only the
// preserved upstream bytes loses the include requirements of admitted actions.
func TestP10CurrentCatalogFixturesUseEffectiveDeclarations(t *testing.T) {
	entries, reg := p10CurrentFixtureCatalog(t)
	categories := buildActionIncludeCategoryMap()
	for _, tc := range []struct{ name, category, identifier string }{
		{"followPodcast", "media", "is.workflow.actions.podcasts.subscribe"},
		{"getiTunesArtistDetail", "media", "is.workflow.actions.properties.itunesartist"},
		{"getiTunesProductDetail", "media", "is.workflow.actions.properties.itunesstore"},
		{"importAudioFiles", "mac", "is.workflow.actions.importaudiofiles"},
		{"postToSharedAlbum", "photos", "com.apple.mobileslideshow.StreamShareService"},
		{"setAlwaysOnDisplay", "settings", "is.workflow.actions.display.always-on.set"},
		{"switchWallpaper", "settings", "is.workflow.actions.posters.switch"},
		{"toggleAlwaysOnDisplay", "settings", "is.workflow.actions.display.always-on.set"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry, ok := entries[tc.name]
			if !ok || entry.ShortcutIdentifier != tc.identifier || categories[tc.name] != tc.category {
				t.Fatalf("effective declaration include identity was lost: entry=%+v category=%q", entry, categories[tc.name])
			}
			source := buildLegacySourceForEntry(entry, categories)
			include := fmt.Sprintf("#include 'actions/%s'\n", tc.category)
			if strings.Count(source, include) != 1 {
				t.Fatalf("fixture must retain exactly its real include: %s", source)
			}
			compiled, err := compileHybridSource(source, true)
			if err != nil {
				t.Fatalf("effective fixture did not compile: %v", err)
			}
			actions, ok := compiled["WFWorkflowActions"].([]any)
			if !ok {
				t.Fatal("compiled workflow has no action array")
			}
			matched := 0
			for _, value := range actions {
				action, ok := value.(map[string]any)
				if ok && action["WFWorkflowActionIdentifier"] == tc.identifier {
					matched++
				}
			}
			if matched != 1 {
				t.Fatalf("fixture must emit exactly one target identity, got %d", matched)
			}
			withoutInclude := strings.Replace(source, include, "", 1)
			refused := compileForMobileMode(withoutInclude, "Missing effective include", "legacy", false)
			if refused.OK || !strings.Contains(refused.Error, "requires include") {
				t.Fatalf("omitting the real include must remain rejected: %+v", refused)
			}
			contract := verifyCatalogActionParameterContract(entry, reg, categories)
			if !contract.ContractPassed {
				t.Fatalf("all unchanged parameter dimensions must pass the effective fixture: %s", contract.FailureReason)
			}
		})
	}
}

// Literal-only is an argument admission rule, not a change to the scalar type.
// Verify the generated optional fixture through the real compiler and complete
// action oracle, then require the causal text/dynamic/range mutations to fail.
func TestP10CurrentCatalogFixtureLiteralScalarWireTypes(t *testing.T) {
	entries, reg := p10CurrentFixtureCatalog(t)
	entry, ok := entries["getOnScreenContext"]
	if !ok || entry.ShortcutIdentifier != "is.workflow.actions.getonscreencontext" {
		t.Fatal("missing actual on-screen context identity")
	}
	contract := verifyCatalogActionParameterContract(entry, reg, buildActionIncludeCategoryMap())
	if !contract.ContractPassed || contract.OptionalParams.Status != ParamCheckStatusPass {
		t.Fatalf("literal scalar optional fixture must compile: %s", contract.FailureReason)
	}
	source := contract.OptionalParams.TestInput
	root, err := compileHybridSource(source, true)
	if err != nil {
		t.Fatal(err)
	}
	want := appleBuiltinCompileCase{
		name:       "current_catalog_literal_optional_fixture",
		callable:   "getOnScreenContext",
		identifier: "is.workflow.actions.getonscreencontext",
		explicit: map[string]any{
			"WFOnScreenContextResultType":   "Calendar Events",
			"WFOnScreenContextScope":        "Focused App Only",
			"WFOnScreenContextLimitEnabled": true,
			"WFOnScreenContextLimit":        int64(1),
		},
	}
	if err := appleBuiltinGraphError(root, want, true); err != nil {
		t.Fatalf("literal optional values changed their native types or keys: %v", err)
	}
	const tail = ", true, 1)"
	if strings.Count(source, tail) != 1 {
		t.Fatalf("expected one nondefault Boolean/integer fixture tail: %s", source)
	}
	for _, tc := range []struct{ name, replacement string }{
		{"boolean_as_text", ", \"true\", 1)"},
		{"integer_as_text", ", true, \"1\")"},
		{"boolean_as_dynamic", ", Ask, 1)"},
		{"integer_as_dynamic", ", true, Ask)"},
		{"integer_below_bound", ", true, 0)"},
		{"integer_above_bound", ", true, 101)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mutated := strings.Replace(source, tail, tc.replacement, 1)
			response := compileForMobileMode(mutated, "Literal scalar fixture control", "legacy", false)
			if response.OK || response.Error == "" {
				t.Fatalf("invalid literal scalar fixture must be rejected: %+v", response)
			}
		})
	}
}
