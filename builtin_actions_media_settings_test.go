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

type appleBuiltinMediaSettingsFixture struct {
	Source struct {
		NativeJSONSHA256      string
		ParameterStatesSHA256 string
		WireSHA256            string
		RuntimeExecuted       bool
	}
	Actions map[string]struct {
		ActionClass         string
		DisabledOnPlatforms []string
	}
	ParameterStates map[string]struct {
		IsMissing  bool
		Parameters []struct {
			Key            string
			Default        any
			PossibleStates []string
		}
	}
	ParameterDefinitions map[string][]struct {
		Key        string
		Definition struct {
			Class        string
			Key          string
			DefaultValue any
			Items        []string
		}
	}
	WireCases []struct {
		Name       string
		Identifier string
		IsMissing  bool
		Serialized map[string]any
	}
}

func appleBuiltinMediaSettingsMetadata(t *testing.T) appleBuiltinMediaSettingsFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-builtin-media-settings-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleBuiltinMediaSettingsFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source.NativeJSONSHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" ||
		fixture.Source.ParameterStatesSHA256 != "ad1b586c89c0dd1471933eb19e2501cd9004d7910529b64cdf894da48cf8c1eb" ||
		fixture.Source.WireSHA256 != "6a3843722529f491e221bd11f73f7aed6e7a35755596e7e7aae7a6b040099041" ||
		fixture.Source.RuntimeExecuted {
		t.Fatal("native metadata evidence changed or was relabeled as execution")
	}
	return fixture
}

func TestAppleBuiltinMediaSettingsCatalog(t *testing.T) {
	fixture := appleBuiltinMediaSettingsMetadata(t)
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, identifier string
		keys             []string
	}{
		{"setAlwaysOnDisplay", "is.workflow.actions.display.always-on.set", []string{"OnValue", "ShowWhenRun"}},
		{"toggleAlwaysOnDisplay", "is.workflow.actions.display.always-on.set", []string{"ShowWhenRun"}},
		{"getiTunesArtistDetail", "is.workflow.actions.properties.itunesartist", []string{"WFInput", "WFContentItemPropertyName"}},
		{"getiTunesProductDetail", "is.workflow.actions.properties.itunesstore", []string{"WFInput", "WFContentItemPropertyName"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			action, ok := catalog[tc.name]
			if !ok || action.ShortcutIdentifier != tc.identifier {
				t.Fatal("missing canonical native identity")
			}
			if len(action.Parameters) != len(tc.keys) {
				t.Fatal("public parameter count changed")
			}
			wantNonMac := tc.identifier == "is.workflow.actions.display.always-on.set"
			if action.NonMacOnly != wantNonMac || action.MacOnly {
				t.Fatal("native platform exclusion changed")
			}
			if action.MinVersion != 0 || action.MaxVersion != 0 || len(action.PlatformVersions) != 0 || action.AppIntent != nil {
				t.Fatal("unobserved version or App Intent metadata was introduced")
			}
			if !wantNonMac && action.OutputType != string(Variable) {
				t.Fatal("selected native detail must remain usable as a dynamic value")
			}
			native := fixture.ParameterDefinitions[tc.identifier]
			for i, key := range tc.keys {
				parameter := action.Parameters[i]
				if parameter.Key != key {
					t.Fatalf("native key changed: %s != %s", parameter.Key, key)
				}
				found := false
				for _, definition := range native {
					if definition.Key != key {
						continue
					}
					found = true
					if definition.Definition.Key != key {
						t.Fatal("native generated parameter key changed")
					}
					if len(definition.Definition.Items) > 0 && !reflect.DeepEqual(parameter.EnumValues, definition.Definition.Items) {
						t.Errorf("native enum changed: %v != %v", parameter.EnumValues, definition.Definition.Items)
					}
					if key == "ShowWhenRun" && (!parameter.Optional || parameter.Default == nil || *parameter.Default != fmt.Sprint(definition.Definition.DefaultValue)) {
						t.Error("native Show When Run optional default changed")
					}
				}
				if !found {
					t.Errorf("missing native parameter evidence for %s", key)
				}
			}
			if fixture.ParameterStates[tc.identifier].IsMissing {
				t.Fatal("native action was missing")
			}
		})
	}
	always := fixture.Actions["is.workflow.actions.display.always-on.set"]
	if always.ActionClass != "WFSetAlwaysOnDisplayAction" ||
		!reflect.DeepEqual(always.DisabledOnPlatforms, []string{"Watch", "Desktop"}) {
		t.Fatal("native Always On capability boundary changed")
	}
}

func appleBuiltinMediaSettingsCases() []appleBuiltinCompileCase {
	return []appleBuiltinCompileCase{
		{name: "always_set_default", callable: "setAlwaysOnDisplay", category: "settings", identifier: "is.workflow.actions.display.always-on.set",
			legacy: "setAlwaysOnDisplay(true)", v2: "setAlwaysOnDisplay(true)",
			explicit: map[string]any{"OnValue": true}, defaults: map[string]any{"ShowWhenRun": true}},
		{name: "always_set_explicit", callable: "setAlwaysOnDisplay", category: "settings", identifier: "is.workflow.actions.display.always-on.set",
			legacy: "setAlwaysOnDisplay(false, false)", v2: "setAlwaysOnDisplay(false, showWhenRun: false)",
			explicit: map[string]any{"OnValue": false, "ShowWhenRun": false}},
		{name: "always_toggle_default", callable: "toggleAlwaysOnDisplay", category: "settings", identifier: "is.workflow.actions.display.always-on.set",
			legacy: "toggleAlwaysOnDisplay()", v2: "toggleAlwaysOnDisplay()",
			explicit: map[string]any{"operation": "toggle"}, defaults: map[string]any{"ShowWhenRun": true}},
		{name: "always_toggle_explicit", callable: "toggleAlwaysOnDisplay", category: "settings", identifier: "is.workflow.actions.display.always-on.set",
			legacy: "toggleAlwaysOnDisplay(false)", v2: "toggleAlwaysOnDisplay(showWhenRun: false)",
			explicit: map[string]any{"operation": "toggle", "ShowWhenRun": false}},
		{name: "artist_store_url", callable: "getiTunesArtistDetail", category: "media", identifier: "is.workflow.actions.properties.itunesartist",
			legacy: "getiTunesArtistDetail(ShortcutInput, \"Store URL\")", v2: "getiTunesArtistDetail(ShortcutInput, detail: \"Store URL\")",
			inputKey: "WFInput", inputKind: "attachment", explicit: map[string]any{"WFContentItemPropertyName": "Store URL"}},
		{name: "product_artist", callable: "getiTunesProductDetail", category: "media", identifier: "is.workflow.actions.properties.itunesstore",
			legacy: "getiTunesProductDetail(ShortcutInput, \"Artist\")", v2: "getiTunesProductDetail(ShortcutInput, detail: \"Artist\")",
			inputKey: "WFInput", inputKind: "attachment", explicit: map[string]any{"WFContentItemPropertyName": "Artist"}},
	}
}

func TestAppleBuiltinMediaSettingsCompileAndRoundTrip(t *testing.T) {
	for _, tc := range appleBuiltinMediaSettingsCases() {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2 + "\n"
				if legacy {
					source = "#include 'actions/" + tc.category + "'\n" + tc.legacy + "\n"
				}
				root, err := compileHybridSource(source, legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err := appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				for _, observed := range p15NativeImportRoundTrip(t, "builtin-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if observed.fidelity == "hybrid" && !strings.Contains(observed.source, tc.callable+"(") {
						t.Fatalf("supported variant lost its named native import:\n%s", observed.source)
					}
					if err := appleBuiltinGraphError(observed.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinMediaSettingsNativeStateEncoding(t *testing.T) {
	fixture := appleBuiltinMediaSettingsMetadata(t)
	names := map[string]string{"artist_store_url": "artist_store_url", "product_artist": "product_artist", "always_on_set": "always_set_explicit", "always_on_toggle": "always_toggle_explicit"}
	for _, native := range fixture.WireCases {
		wanted, ok := names[native.Name]
		if !ok {
			t.Fatalf("unexpected original native wire case %s", native.Name)
		}
		if native.IsMissing {
			t.Fatal("native action construction returned missing")
		}
		for _, tc := range appleBuiltinMediaSettingsCases() {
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
					row := root["WFWorkflowActions"].([]any)[0].(map[string]any)
					if row["WFWorkflowActionIdentifier"] != native.Identifier {
						t.Fatal("native identifier changed")
					}
					actual := deepClonePlistMap(row["WFWorkflowActionParameters"].(map[string]any))
					// UUID is produced by the original compiler; it is never invented by the
					// fixture. Exact workflow import tests preserve its real emitted value.
					delete(actual, "UUID")
					delete(actual, "CustomOutputName")
					if !plistValuesStrictlyEqual(actual, native.Serialized) {
						t.Fatalf("compiled public parameters differ from Apple state output: %#v != %#v", actual, native.Serialized)
					}
				})
			}
		}
	}
}

func TestAppleBuiltinMediaSettingsRejectsInvalidArguments(t *testing.T) {
	cases := []struct{ name, category, legacy, v2 string }{
		{"set_missing", "settings", "setAlwaysOnDisplay()", "setAlwaysOnDisplay()"},
		{"set_wrong_type", "settings", "setAlwaysOnDisplay(\"on\")", "setAlwaysOnDisplay(\"on\")"},
		{"toggle_wrong_type", "settings", "toggleAlwaysOnDisplay(\"show\")", "toggleAlwaysOnDisplay(showWhenRun: \"show\")"},
		{"artist_missing_detail", "media", "getiTunesArtistDetail(ShortcutInput)", "getiTunesArtistDetail(ShortcutInput)"},
		{"artist_wrong_detail", "media", "getiTunesArtistDetail(ShortcutInput, \"Duration\")", "getiTunesArtistDetail(ShortcutInput, detail: \"Duration\")"},
		{"product_missing_input", "media", "getiTunesProductDetail()", "getiTunesProductDetail()"},
		{"product_wrong_detail", "media", "getiTunesProductDetail(ShortcutInput, \"Type\")", "getiTunesProductDetail(ShortcutInput, detail: \"Type\")"},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2 + "\n"
				mode := string(MobileCompileModeV2)
				if legacy {
					source = "#include 'actions/" + tc.category + "'\n" + tc.legacy + "\n"
					mode = string(MobileCompileModeLegacy)
				}
				response := compileForMobileMode(source, "Builtin media/settings rejection", mode, false)
				if response.OK || response.Mode != mode || response.Error == "" || response.PlistBase64 != "" || response.SignedBase64 != "" {
					t.Fatalf("invalid source escaped embedded boundary: ok=%v mode=%q error=%q plistBytes=%d signedBytes=%d", response.OK, response.Mode, response.Error, len(response.PlistBase64), len(response.SignedBase64))
				}
			})
		}
	}
}

func TestAppleBuiltinMediaSettingsPlatformExclusion(t *testing.T) {
	for _, call := range []string{"setAlwaysOnDisplay(false)", "toggleAlwaysOnDisplay()"} {
		for _, legacy := range []bool{true, false} {
			for _, mac := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/legacy_%t/mac_%t", strings.Split(call, "(")[0], legacy, mac), func(t *testing.T) {
					target := "ios"
					if mac {
						target = "macos"
					}
					source := fmt.Sprintf("shortcut \"Native display capability\" {\ntarget: \"%s\"\nminVersion: \"27.0\"\n}\n%s\n", target, call)
					mode := string(MobileCompileModeV2)
					if legacy {
						source = fmt.Sprintf("#define mac %t\n#include 'actions/settings'\n%s\n", mac, call)
						mode = string(MobileCompileModeLegacy)
					}
					response := compileForMobileMode(source, "Native display capability", mode, false)
					if response.Mode != mode || response.SignedBase64 != "" {
						t.Fatalf("unsigned compile boundary changed: mode=%q signedBytes=%d", response.Mode, len(response.SignedBase64))
					}
					if mac {
						if response.OK || response.Error == "" || response.PlistBase64 != "" || !strings.Contains(strings.ToLower(response.Error), "mac") {
							t.Fatalf("native Desktop exclusion was not enforced: ok=%v error=%q plistBytes=%d", response.OK, response.Error, len(response.PlistBase64))
						}
					} else if !response.OK || response.Error != "" || response.PlistBase64 == "" {
						t.Fatalf("supported platform authoring failed: ok=%v error=%q", response.OK, response.Error)
					}
				})
			}
		}
	}
}

func TestAppleBuiltinMediaSettingsDetailOutputBinding(t *testing.T) {
	for _, tc := range appleBuiltinMediaSettingsCases() {
		if tc.category != "media" {
			continue
		}
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := "let result = " + tc.v2 + "\ngetVariable(result)\n"
				if legacy {
					source = "#include 'actions/media'\nconst result = " + tc.legacy + "\ngetVariable(result)\n"
				}
				actionsOut, err := compileBuildProfileFixture(t, source, legacy, BuildProfileRelease)
				if err != nil {
					t.Fatal(err)
				}
				checkDebugFallthroughSequence(t, actionsOut, legacy, strings.TrimPrefix(tc.identifier, "is.workflow.actions."), "getvariable")
				producer := actionsOut[0].WFWorkflowActionParameters["UUID"]
				if producer == nil || producer == "" {
					t.Fatal("original compiler did not emit producer identity")
				}
				token := debugParamMap(actionsOut[1].WFWorkflowActionParameters["WFVariable"])
				reference := debugParamMap(token["Value"])
				if token["WFSerializationType"] != "WFTextTokenAttachment" || reference["Type"] != "ActionOutput" || reference["OutputUUID"] != producer {
					t.Fatalf("native detail output was disconnected from its consumer: %#v", reference)
				}
			})
		}
	}
}
