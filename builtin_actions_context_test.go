package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

type appleBuiltinContextFixture struct {
	Source struct {
		NativeJSONSHA256      string
		ParameterStatesSHA256 string
		WireRoundTripSHA256   string
		RuntimeExecuted       bool
	}
	Actions map[string]struct {
		Parameters []struct {
			Key          string
			Class        string
			DefaultValue any
			MinimumValue int
			MaximumValue int
		}
	}
	ParameterStates map[string]struct {
		Parameters []struct {
			Key            string
			Default        any
			PossibleStates []string
			PossibleUnits  []string
			VariableTypes  []string
		}
	}
	WireCases []struct {
		Name       string
		Identifier string
		Serialized map[string]any
	}
}

func appleBuiltinContextMetadata(t *testing.T) appleBuiltinContextFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-builtin-context-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleBuiltinContextFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source.NativeJSONSHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" ||
		fixture.Source.ParameterStatesSHA256 != "06b366298ff47ce08d60120cc09a888a6c34b80e69773bf8642a704e60aacaad" ||
		fixture.Source.WireRoundTripSHA256 != "b2a27298848ee5ebe4fd4a52411e2c9d50d91d080db902309f17c3f33a29f511" ||
		fixture.Source.RuntimeExecuted {
		t.Fatal("native source evidence changed or was relabeled as action execution")
	}
	return fixture
}

func TestAppleBuiltinContextCatalog(t *testing.T) {
	fixture := appleBuiltinContextMetadata(t)
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, identifier string }{
		{"getOnScreenContext", "is.workflow.actions.getonscreencontext"},
		{"findPlaces", "is.workflow.actions.searchlocalbusinesses"},
		{"switchWallpaper", "is.workflow.actions.posters.switch"},
		{"postToSharedAlbum", "com.apple.mobileslideshow.StreamShareService"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			action, ok := catalog[tc.name]
			if !ok || action.ShortcutIdentifier != tc.identifier {
				t.Fatal("missing native callable identity")
			}
			metadata, ok := fixture.Actions[tc.identifier]
			if !ok {
				t.Fatal("missing original metadata")
			}
			if len(metadata.Parameters) != len(action.Parameters) {
				t.Fatal("native parameter cardinality changed")
			}
			// Public argument order is independent of Apple's display order.
			for _, native := range metadata.Parameters {
				found := false
				for _, parameter := range action.Parameters {
					if parameter.Key != native.Key {
						continue
					}
					found = true
					if native.DefaultValue != nil && (parameter.Default == nil || *parameter.Default != fmt.Sprint(native.DefaultValue)) {
						t.Errorf("%s default differs from Apple: %v != %v", native.Key, parameter.Default, native.DefaultValue)
					}
					for _, state := range fixture.ParameterStates[tc.identifier].Parameters {
						if state.Key != native.Key {
							continue
						}
						choices := state.PossibleStates
						if len(state.PossibleUnits) > 0 {
							choices = state.PossibleUnits
						}
						if len(choices) > 0 && !reflect.DeepEqual(parameter.EnumValues, choices) {
							t.Errorf("%s choices differ from original native states: %v != %v", native.Key, parameter.EnumValues, choices)
						}
						if tc.name == "getOnScreenContext" && (!parameter.Literal || len(state.VariableTypes) != 0) {
							t.Errorf("%s gained unsupported variable values", native.Key)
						}
					}
					if tc.name == "findPlaces" && (native.Key == "WFInput" || native.Key == "WFSearchRadius") && parameter.Default != nil {
						t.Errorf("%s must preserve the native location/locale default", native.Key)
					}
				}
				if !found {
					t.Errorf("missing native key %s", native.Key)
				}
			}
		})
	}
	for _, p := range fixture.Actions["is.workflow.actions.getonscreencontext"].Parameters {
		if p.Key == "WFOnScreenContextLimit" && (p.MinimumValue != 1 || p.MaximumValue != 100) {
			t.Fatal("declared native stepper bounds changed")
		}
	}
}

func appleBuiltinContextCases() []appleBuiltinCompileCase {
	quantity := func(value any, unit string) map[string]any {
		return map[string]any{"WFSerializationType": "WFQuantityFieldValue", "Value": map[string]any{"Magnitude": value, "Unit": unit}}
	}
	return []appleBuiltinCompileCase{
		{name: "screen_defaults", callable: "getOnScreenContext", identifier: "is.workflow.actions.getonscreencontext",
			legacy: "getOnScreenContext()", v2: "getOnScreenContext()",
			defaults: map[string]any{"WFOnScreenContextResultType": "Images", "WFOnScreenContextScope": "All Visible", "WFOnScreenContextLimitEnabled": false, "WFOnScreenContextLimit": int64(5)}},
		{name: "screen_explicit", callable: "getOnScreenContext", identifier: "is.workflow.actions.getonscreencontext",
			legacy:   "getOnScreenContext(\"URLs\", \"Focused App Only\", true, 100)",
			v2:       "getOnScreenContext(\"URLs\", scope: \"Focused App Only\", limitEnabled: true, limit: 100)",
			explicit: map[string]any{"WFOnScreenContextResultType": "URLs", "WFOnScreenContextScope": "Focused App Only", "WFOnScreenContextLimitEnabled": true, "WFOnScreenContextLimit": int64(100)}},
		{name: "places_current", callable: "findPlaces", category: "location", identifier: "is.workflow.actions.searchlocalbusinesses",
			legacy: "findPlaces(\"coffee\")", v2: "findPlaces(\"coffee\")",
			explicit: map[string]any{"WFSearchQuery": "coffee"}, defaults: map[string]any{"WFSearchSortOrder": "Relevance"}},
		{name: "places_radius", callable: "findPlaces", category: "location", identifier: "is.workflow.actions.searchlocalbusinesses",
			legacy:   "findPlaces(\"coffee\", ShortcutInput, qty(2, \"km\"), \"Distance\")",
			v2:       "findPlaces(\"coffee\", location: ShortcutInput, radius: qty(2, \"km\"), sortBy: \"Distance\")",
			inputKey: "WFInput", inputKind: "attachment", explicit: map[string]any{"WFSearchQuery": "coffee", "WFSearchRadius": quantity("2", "km"), "WFSearchSortOrder": "Distance"}},
		{name: "places_dynamic_radius", callable: "findPlaces", category: "location", identifier: "is.workflow.actions.searchlocalbusinesses",
			legacy:   "findPlaces(\"coffee\", nil, qty(ShortcutInput, \"mi\"), \"Distance\")",
			v2:       "findPlaces(\"coffee\", radius: qty(ShortcutInput, \"mi\"), sortBy: \"Distance\")",
			explicit: map[string]any{"WFSearchQuery": "coffee", "WFSearchRadius": quantity(map[string]any{"Type": "ExtensionInput"}, "mi"), "WFSearchSortOrder": "Distance"}},
		{name: "wallpaper_input", callable: "switchWallpaper", category: "settings", identifier: "is.workflow.actions.posters.switch",
			legacy: "switchWallpaper(ShortcutInput)", v2: "switchWallpaper(ShortcutInput)", inputKey: "WFPoster", inputKind: "attachment"},
		{name: "shared_album_input", callable: "postToSharedAlbum", category: "photos", identifier: "com.apple.mobileslideshow.StreamShareService",
			legacy: "postToSharedAlbum(ShortcutInput)", v2: "postToSharedAlbum(ShortcutInput)", inputKey: "ImageInput", inputKind: "attachment"},
	}
}

func TestAppleBuiltinContextCompileAndRoundTrip(t *testing.T) {
	for _, tc := range appleBuiltinContextCases() {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2 + "\n"
				if legacy {
					source = tc.legacy + "\n"
					if tc.category != "" {
						source = "#include 'actions/" + tc.category + "'\n" + source
					}
				}
				root, err := compileHybridSource(source, legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err := appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				// The original importer deliberately keeps an absent parameter
				// dictionary as native fallback. Only this V2 all-default shape
				// has no dictionary; require exact absence, never synthesize one.
				absentDefaultShape := tc.name == "screen_defaults" && !legacy
				if absentDefaultShape {
					originalAction := root["WFWorkflowActions"].([]any)[0].(map[string]any)
					if _, present := originalAction["WFWorkflowActionParameters"]; present {
						t.Fatal("V2 all-default source unexpectedly gained a parameter dictionary")
					}
				}
				for _, observed := range p15NativeImportRoundTrip(t, "builtin-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if absentDefaultShape {
						actualAction := observed.compiled["WFWorkflowActions"].([]any)[0].(map[string]any)
						if actualAction["WFWorkflowActionIdentifier"] != tc.identifier {
							t.Fatal("absent-parameter fallback changed the native identifier")
						}
						if _, present := actualAction["WFWorkflowActionParameters"]; present {
							t.Fatal("absent-parameter fallback synthesized a parameter dictionary")
						}
						if observed.fidelity == "hybrid" {
							if observed.plan == nil || len(observed.plan.Decisions) == 0 {
								t.Fatal("absent-parameter fallback has no explicit import decision")
							}
							decision := observed.plan.Decisions[0]
							if decision.ActionIndex != 0 || decision.AppleIdentifier != tc.identifier ||
								decision.Classification != "EXACT_NATIVE_FALLBACK" {
								t.Fatalf("absent-parameter shape changed its original fallback contract: %+v", decision)
							}
						}
					} else if observed.fidelity == "hybrid" && !strings.Contains(observed.source, tc.callable+"(") {
						t.Fatalf("supported native action lost named import:\n%s", observed.source)
					}
					if err := appleBuiltinGraphError(observed.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

// Compare actual native state output to compiled public inputs independently of
// whole-workflow import tests. A numeric JSON literal does not retain the plist
// integer width, so on-screen numeric bounds are checked separately above.
func TestAppleBuiltinContextNativeStateEncoding(t *testing.T) {
	fixture := appleBuiltinContextMetadata(t)
	names := map[string]string{"places_literal": "places_radius", "places_dynamic": "places_dynamic_radius", "wallpaper": "wallpaper_input", "shared_album": "shared_album_input"}
	for _, native := range fixture.WireCases {
		wanted, ok := names[native.Name]
		if !ok {
			continue
		}
		for _, tc := range appleBuiltinContextCases() {
			if tc.name != wanted {
				continue
			}
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/legacy_%t", native.Name, legacy), func(t *testing.T) {
					source := tc.v2 + "\n"
					if legacy {
						source = "#include 'actions/" + tc.category + "'\n" + tc.legacy + "\n"
					}
					root, err := compileHybridSource(source, legacy)
					if err != nil {
						t.Fatal(err)
					}
					rows := root["WFWorkflowActions"].([]any)
					params := rows[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
					for key, want := range native.Serialized {
						if !plistValuesStrictlyEqual(params[key], want) {
							t.Errorf("%s differs from native serializer: %#v != %#v", key, params[key], want)
						}
					}
				})
			}
		}
	}
}

func TestAppleBuiltinContextRejectsInvalidArguments(t *testing.T) {
	cases := []struct{ name, category, legacy, v2 string }{
		{"screen_bad_type", "", "getOnScreenContext(\"Audio\")", "getOnScreenContext(\"Audio\")"},
		{"screen_bad_scope", "", "getOnScreenContext(\"Text\", \"Everywhere\")", "getOnScreenContext(\"Text\", scope: \"Everywhere\")"},
		{"screen_zero", "", "getOnScreenContext(\"Text\", \"All Visible\", true, 0)", "getOnScreenContext(\"Text\", limitEnabled: true, limit: 0)"},
		{"screen_above_max", "", "getOnScreenContext(\"Text\", \"All Visible\", true, 101)", "getOnScreenContext(\"Text\", limitEnabled: true, limit: 101)"},
		{"screen_fraction", "", "getOnScreenContext(\"Text\", \"All Visible\", true, 1.5)", "getOnScreenContext(\"Text\", limitEnabled: true, limit: 1.5)"},
		{"screen_dynamic", "", "getOnScreenContext(ShortcutInput)", "getOnScreenContext(ShortcutInput)"},
		{"screen_ask_type", "", "getOnScreenContext(Ask)", "getOnScreenContext(Ask)"},
		{"screen_ask_scope", "", "getOnScreenContext(\"Text\", Ask)", "getOnScreenContext(\"Text\", scope: Ask)"},
		{"screen_ask_switch", "", "getOnScreenContext(\"Text\", \"All Visible\", Ask)", "getOnScreenContext(\"Text\", limitEnabled: Ask)"},
		{"screen_ask_limit", "", "getOnScreenContext(\"Text\", \"All Visible\", true, Ask)", "getOnScreenContext(\"Text\", limitEnabled: true, limit: Ask)"},
		{"places_missing", "location", "findPlaces()", "findPlaces()"},
		{"places_bad_sort", "location", "findPlaces(\"coffee\", nil, nil, \"Alphabetical\")", "findPlaces(\"coffee\", sortBy: \"Alphabetical\")"},
		{"places_bad_unit", "location", "findPlaces(\"coffee\", nil, qty(2, \"seconds\"), \"Distance\")", "findPlaces(\"coffee\", radius: qty(2, \"seconds\"), sortBy: \"Distance\")"},
		{"places_dynamic_sort", "location", "findPlaces(\"coffee\", nil, nil, ShortcutInput)", "findPlaces(\"coffee\", sortBy: ShortcutInput)"},
		{"wallpaper_missing", "settings", "switchWallpaper()", "switchWallpaper()"},
		{"album_missing", "photos", "postToSharedAlbum()", "postToSharedAlbum()"},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2 + "\n"
				if legacy {
					source = tc.legacy + "\n"
					if tc.category != "" {
						source = "#include 'actions/" + tc.category + "'\n" + source
					}
				}
				// Action-specific checks use the original parserError contract.
				// The production embedded API owns error recovery and must return
				// a diagnostic without partial plist or signed bytes.
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				response := compileForMobileMode(source, "Builtin argument rejection", mode, false)
				if response.OK || response.Mode != mode || response.Error == "" ||
					response.PlistBase64 != "" || response.SignedBase64 != "" {
					t.Fatalf("invalid input escaped the embedded boundary: ok=%v mode=%q error=%q plistBytes=%d signedBytes=%d",
						response.OK, response.Mode, response.Error, len(response.PlistBase64), len(response.SignedBase64))
				}
			})
		}
	}
}
