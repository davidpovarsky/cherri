package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type macOSAccessibilityCase struct{ name, identifier string }

func macOSAccessibilityPrefix(legacy, mac bool) string {
	if legacy {
		return fmt.Sprintf("#define mac %t\n", mac)
	}
	target := "ios"
	if mac {
		target = "macos"
	}
	return fmt.Sprintf("shortcut \"Synthetic macOS accessibility composition\" {\ntarget: %q\nminVersion: \"27.0\"\n}\n", target)
}

func TestMacOSAccessibilitySiriKitCallable(t *testing.T) {
	for _, tc := range macOSAccessibilityCases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				call := tc.name + "(\"turn\", false, false)\n"
				if !legacy {
					call = tc.name + "(\"turn\", state: false, showWhenRun: false)\n"
				}
				root, err := compileHybridSource(macOSAccessibilityPrefix(legacy, true)+call, legacy)
				if err != nil {
					t.Fatal(err)
				}
				rows := root["WFWorkflowActions"].([]any)
				wantRows := 1
				if !legacy {
					wantRows = 2 // The original V2 Void output policy appends Nothing.
				}
				if len(rows) != wantRows {
					t.Fatalf("native control and original output-policy row count %d, want %d", len(rows), wantRows)
				}
				if !legacy && !plistValuesStrictlyEqual(debugParamMap(rows[1]), map[string]any{
					"WFWorkflowActionIdentifier": "is.workflow.actions.nothing",
				}) {
					t.Fatal("original trailing Nothing shape changed, including parameters-key absence")
				}
				action := debugParamMap(rows[0])
				params := debugParamMap(action["WFWorkflowActionParameters"])
				if action["WFWorkflowActionIdentifier"] != tc.identifier || params["operation"] != "turn" || params["state"] != false || params["ShowWhenRun"] != false || len(params) != 4 {
					t.Fatalf("native identity/Boolean/false shape mismatch: %#v", action)
				}
				if uuid, ok := params["UUID"].(string); !ok || uuid == "" {
					t.Fatal("original action instance UUID missing")
				}
				if _, ok := params["AppIntentDescriptor"]; ok {
					t.Fatal("legacy SiriKit gained a fabricated modern descriptor")
				}
			})
		}
	}
}

var macOSAccessibilityCases = []macOSAccessibilityCase{
	{"setMacAccessibilityKeyboard", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleAccessibilityKeyboardIntent"},
	{"setMacAlternatePointerActions", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleAlternatePointerActionsIntent"},
	{"setMacAudioDescriptions", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleAudioDescriptionsIntent"},
	{"setMacBackgroundSounds", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleBackgroundSoundsIntent"},
	{"setMacCaptions", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleCaptionsIntent"},
	{"setMacClassicInvert", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleClassicInvertIntent"},
	{"setMacColorFilters", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleColorFiltersIntent"},
	{"setMacContrast", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleContrastIntent"},
	{"setMacFullKeyboardAccess", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleFullKeyboardAccessIntent"},
	{"setMacHeadPointer", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleHeadPointerIntent"},
	{"setMacHoverText", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleHoverTextIntent"},
	{"setMacHoverTyping", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleHoverTypingIntent"},
	{"setMacLiveCaptions", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleLiveCaptionsIntent"},
	{"setMacLiveSpeech", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleLiveSpeechIntent"},
	{"setMacMonoAudio", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleMonoAudioIntent"},
	{"setMacMotionCues", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleMotionCuesIntent"},
	{"setMacMouseKeys", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleMouseKeysIntent"},
	{"setMacReduceMotion", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleReduceMotionIntent"},
	{"setMacSlowKeys", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleSlowKeysIntent"},
	{"setMacSmartInvert", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleSmartInvertIntent"},
	{"setMacStickyKeys", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleStickyKeysIntent"},
	{"setMacSwitchControl", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleSwitchControlIntent"},
	{"setMacReduceTransparency", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleTransparencyIntent"},
	{"setMacVoiceControl", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleVoiceControlIntent"},
	{"setMacVoiceOver", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleVoiceOverIntent"},
	{"setMacZoom", "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleZoomIntent"},
}

func macOSAccessibilityReadJSON(t *testing.T, path, pin string, into any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := sha256.Sum256(raw)
	if hex.EncodeToString(got[:]) != pin {
		t.Fatalf("original fixture bytes changed: %s", path)
	}
	if err = json.Unmarshal(raw, into); err != nil {
		t.Fatal(err)
	}
}

type macOSAccessibilityMetadata struct {
	Provider  string
	Requested []string
	Actions   []struct {
		Identifier, Class string
		IsMissing         bool
		OutputTypes       []string
		Parameters        []struct {
			Key, Class, SingleStateClass string
			Default                      any
			VariableTypes                []string
		}
	}
}

func TestMacOSAccessibilitySiriKitNativeContract(t *testing.T) {
	var metadata macOSAccessibilityMetadata
	macOSAccessibilityReadJSON(t, "tests/apple-macos-accessibility-metadata-20261205.json", "dead5a5a8d971354f8a76f9cad3abb6ec8a0c35da8f129fc59cbc9eb797be976", &metadata)
	var source struct {
		SourcePath  string                    `json:"source_path"`
		SourceSHA   string                    `json:"source_sha256"`
		SourceBytes int                       `json:"source_bytes"`
		Registered  map[string]map[string]any `json:"registered_ids"`
		Intents     []struct {
			Name, Prefix string
			Parameters   []map[string]any
		}
		Enums []map[string]any
	}
	macOSAccessibilityReadJSON(t, "tests/apple-macos-accessibility-source-20261205.json", "a6cf8be126500531a93caa7a6a8e975a8a97569cf52ff7c3854d076356886357", &source)
	if metadata.Provider != "WFIntentActionProvider" || len(metadata.Requested) != 26 || len(metadata.Actions) != 26 ||
		source.SourceSHA != "f298e24ece6eb3070a0d38cc80e1fc986a65363ccddf660e582604b5d2ea6289" || source.SourceBytes != 257559 || len(source.Registered) != 26 || len(source.Intents) != 26 {
		t.Fatal("native source identity or complete observed family count changed")
	}
	loadTestStandardActions()
	schema.ResetDefaultRegistry()
	catalog := buildActionCatalog()
	for _, tc := range macOSAccessibilityCases {
		t.Run(tc.name, func(t *testing.T) {
			definition := actions[tc.name]
			if definition == nil {
				t.Fatal("canonical action missing")
			}
			setCurrentAction(tc.name, definition)
			if getFullActionIdentifier() != tc.identifier || definition.appIntent != emptyAppIntent || !definition.macOnly || definition.nonMacOnly ||
				definition.minVersion != 0 || definition.maxVersion != 0 || definition.minVersionString != "" || definition.maxVersionString != "" ||
				len(definition.platformVersions) != 0 || definition.outputType != "" || len(definition.parameters) != 3 {
				t.Fatal("exact SiriKit identity/no-output or qualified platform boundary changed")
			}
			registered := source.Registered[tc.identifier]
			if registered["FillingProvider"] != "WFIntentActionProvider" ||
				registered["IntentIdentifier"] != "sirikit.intents.custom."+tc.identifier ||
				debugParamMap(registered["AppDefinition"])["BundleIdentifier"] != "com.apple.systempreferences" {
				t.Fatal("original native registration does not back this action identity")
			}
			nativeMatches := 0
			for _, native := range metadata.Actions {
				if native.Identifier != tc.identifier {
					continue
				}
				nativeMatches++
				if native.IsMissing || native.Class != "WFHandleCustomIntentAction" || len(native.OutputTypes) != 0 || len(native.Parameters) != 3 {
					t.Fatal("current native action class/availability/output changed")
				}
				for i, p := range definition.parameters {
					original := native.Parameters[i]
					if p.name != []string{"operation", "state", "showWhenRun"}[i] || p.key != []string{"operation", "state", "ShowWhenRun"}[i] ||
						p.key != original.Key || p.optional != (i > 0) || p.defaultValue != nil || p.qty || p.ref || p.infinite {
						t.Fatal("native parameter key, optional omission or serializer contract changed")
					}
					if i == 0 {
						if p.validType != String || !p.literal || p.enum != "macAccessibilityOperation" || !slices.Equal(getEnum(p.enum), []string{"turn", "toggle"}) ||
							original.Class != "WFCustomIntentEnumerationParameter" || original.SingleStateClass != "WFStringSubstitutableState" || original.Default != "turn" {
							t.Fatal("original turn/toggle string operation lost")
						}
					} else {
						if p.validType != Bool || p.literal || p.enum != "" || original.Class != "WFSwitchParameter" || original.SingleStateClass != "WFBooleanSubstitutableState" {
							t.Fatal("native Boolean wire was replaced with source integer/string enum")
						}
						for _, kind := range []string{"Ask", "ActionOutput", "Variable", "ExtensionInput"} {
							if !slices.Contains(original.VariableTypes, kind) {
								t.Fatal("original Boolean reference capability missing")
							}
						}
						if i == 2 && original.Default != true {
							t.Fatal("observed ShowWhenRun default changed")
						}
					}
				}
			}
			if nativeMatches != 1 {
				t.Fatal("exact native identity missing or ambiguous")
			}
			intentMatches := 0
			for _, intent := range source.Intents {
				if intent.Prefix+intent.Name+"Intent" != registered["IntentName"] {
					continue
				}
				intentMatches++
				if len(intent.Parameters) != 2 {
					t.Fatal("original intent source parameter count changed")
				}
				op, state := intent.Parameters[0], intent.Parameters[1]
				wantRelationship := map[string]any{
					"INIntentParameterRelationshipParentName":     "operation",
					"INIntentParameterRelationshipPredicateName":  "EnumHasExactValue",
					"INIntentParameterRelationshipPredicateValue": "turn",
				}
				if tc.name == "setMacBackgroundSounds" {
					// This exact original source omits the parent name. Retain the
					// omission; do not fill it from the other25 definitions.
					delete(wantRelationship, "INIntentParameterRelationshipParentName")
				}
				if op["INIntentParameterName"] != "operation" || op["INIntentParameterEnumType"] != "Operation" || op["INIntentParameterType"] != "Integer" ||
					debugParamMap(op["INIntentParameterMetadata"])["INIntentParameterMetadataDefaultValue"] != "turn" ||
					state["INIntentParameterName"] != "state" || state["INIntentParameterEnumType"] != "State" || state["INIntentParameterType"] != "Integer" ||
					!reflect.DeepEqual(debugParamMap(state["INIntentParameterRelationship"]), wantRelationship) {
					t.Fatal("original source enum/default/conditional relationship changed")
				}
			}
			if intentMatches != 1 {
				t.Fatal("original intent source mapping missing or ambiguous")
			}
			matches := 0
			for _, entry := range catalog {
				if entry.ShortcutIdentifier != tc.identifier {
					continue
				}
				matches++
				if entry.Name != tc.name || entry.AppIntent != nil || !entry.MacOnly || entry.NonMacOnly || entry.OutputType != "" ||
					len(entry.StaticParameters) != 0 || !slices.Equal(entry.EmittedKeys, []string{"UUID"}) || len(entry.Parameters) != 3 {
					t.Fatal("catalog invented descriptor/default/output or duplicate alias")
				}
			}
			if matches != 1 {
				t.Fatal("native identity must have exactly one new callable")
			}
			generated, ok := schema.DefaultRegistry().LookupAction(tc.name)
			if !ok || generated.AppleIdentifier != tc.identifier || generated.AppIntent != nil || !generated.MacOnly || generated.NonMacOnly || generated.RawOutputType != "" ||
				generated.MinVersion != 0 || len(generated.PlatformVersions) != 0 || len(generated.Parameters) != 3 {
				t.Fatal("original generated schema lost native family contract")
			}
			for i, p := range generated.Parameters {
				native := definition.parameters[i]
				if p.Label != native.name || p.WireKey != native.key || p.RawType != string(native.validType) || p.Optional != native.optional ||
					p.Literal != native.literal || p.Reference || p.DefaultValue != nil || p.EnumName != native.enum || !slices.Equal(p.EnumValues, getEnum(native.enum)) {
					t.Fatal("generated parameter projection differs from canonical source")
				}
			}
		})
	}
}

func macOSAccessibilityIdentifier(identifier string) bool {
	for _, tc := range macOSAccessibilityCases {
		if identifier == tc.identifier {
			return true
		}
	}
	return false
}
func macOSAccessibilitySelected(root map[string]any) []map[string]any {
	var result []map[string]any
	for _, raw := range root["WFWorkflowActions"].([]any) {
		action := debugParamMap(raw)
		if macOSAccessibilityIdentifier(fmt.Sprint(action["WFWorkflowActionIdentifier"])) {
			result = append(result, action)
		}
	}
	return result
}
func macOSAccessibilityRoundTrip(t *testing.T, label string, root map[string]any, named bool) {
	t.Helper()
	expected := len(macOSAccessibilitySelected(root))
	if expected == 0 {
		t.Fatal("round-trip fixture lost all target native actions")
	}
	for _, observation := range p15NativeImportRoundTrip(t, label, root, plist.XMLFormat, plist.BinaryFormat) {
		if observation.fidelity != "hybrid" {
			continue
		}
		if observation.plan == nil {
			t.Fatal("hybrid proof plan missing")
		}
		count := 0
		for _, decision := range observation.plan.Decisions {
			rows := root["WFWorkflowActions"].([]any)
			if decision.ActionIndex < 0 || decision.ActionIndex >= len(rows) {
				t.Fatal("import decision index left original sequence")
			}
			action := debugParamMap(rows[decision.ActionIndex])
			if !macOSAccessibilityIdentifier(fmt.Sprint(action["WFWorkflowActionIdentifier"])) {
				continue
			}
			count++
			if (decision.Classification == "NATURAL_VERIFIED") != named {
				t.Fatalf("wrong natural/exact boundary: %+v\n%s", decision, observation.source)
			}
		}
		if count != expected {
			t.Fatalf("target import coverage %d, want%d", count, expected)
		}
	}
}

func TestMacOSAccessibilitySiriKitLiteralPresence(t *testing.T) {
	variants := []struct {
		name, args string
		want       map[string]any
	}{
		{"turn_omitted", `"turn"`, map[string]any{"operation": "turn"}},
		{"toggle_omitted", `"toggle"`, map[string]any{"operation": "toggle"}},
		{"turn_nil_holes", `"turn", nil, nil`, map[string]any{"operation": "turn"}},
		{"turn_true_false", `"turn", true, false`, map[string]any{"operation": "turn", "state": true, "ShowWhenRun": false}},
		{"turn_false_true", `"turn", false, true`, map[string]any{"operation": "turn", "state": false, "ShowWhenRun": true}},
		{"toggle_nil_false", `"toggle", nil, false`, map[string]any{"operation": "toggle", "ShowWhenRun": false}},
		{"turn_nil_true", `"turn", nil, true`, map[string]any{"operation": "turn", "ShowWhenRun": true}},
	}
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := macOSAccessibilityPrefix(legacy, true)
			for _, tc := range macOSAccessibilityCases {
				for _, v := range variants {
					source += tc.name + "(" + v.args + ")\n"
				}
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			selected := macOSAccessibilitySelected(root)
			if len(selected) != len(macOSAccessibilityCases)*len(variants) {
				t.Fatal("authored control count changed")
			}
			uuids := map[string]bool{}
			for i, tc := range macOSAccessibilityCases {
				for j, v := range variants {
					t.Run(tc.name+"/"+v.name, func(t *testing.T) {
						action := selected[i*len(variants)+j]
						p := debugParamMap(action["WFWorkflowActionParameters"])
						uuid, ok := p["UUID"].(string)
						if action["WFWorkflowActionIdentifier"] != tc.identifier || !ok || uuid == "" || uuids[uuid] || len(p) != len(v.want)+1 {
							t.Fatalf("identity/unique UUID/presence changed: %#v", p)
						}
						uuids[uuid] = true
						for key, want := range v.want {
							if !plistValuesStrictlyEqual(p[key], want) {
								t.Fatalf("%s actual%#v expected%#v", key, p[key], want)
							}
						}
					})
				}
			}
			macOSAccessibilityRoundTrip(t, "mac-accessibility-presence", root, true)
		})
	}
}

func TestMacOSAccessibilitySiriKitBooleanReferences(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := macOSAccessibilityPrefix(legacy, true)
			for _, tc := range macOSAccessibilityCases {
				source += tc.name + "(\"turn\", ShortcutInput, ShortcutInput)\n"
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			selected := macOSAccessibilitySelected(root)
			if len(selected) != 26 {
				t.Fatal("dynamic family count changed")
			}
			expected := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ExtensionInput"}}
			for i, action := range selected {
				t.Run(macOSAccessibilityCases[i].name, func(t *testing.T) {
					p := debugParamMap(action["WFWorkflowActionParameters"])
					if !plistValuesStrictlyEqual(p["state"], expected) || !plistValuesStrictlyEqual(p["ShowWhenRun"], expected) || p["operation"] != "turn" || len(p) != 4 {
						t.Fatalf("original Boolean attachment carrier changed: %#v", p)
					}
				})
			}
			macOSAccessibilityRoundTrip(t, "mac-accessibility-dynamic-booleans", root, true)
		})
	}
}

func TestMacOSAccessibilitySiriKitProducerLinkage(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			declaration := "let enabled = "
			if legacy {
				declaration = "const enabled = "
			}
			source := macOSAccessibilityPrefix(legacy, true) + declaration + "getVariable(ShortcutInput)\nsetMacHeadPointer(\"turn\", enabled, enabled)\n"
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			selected := macOSAccessibilitySelected(root)
			if len(selected) != 1 {
				t.Fatal("consumer duplicated or lost")
			}
			rows := root["WFWorkflowActions"].([]any)
			producer := debugParamMap(rows[0])
			producerParams := debugParamMap(producer["WFWorkflowActionParameters"])
			uuid, _ := producerParams["UUID"].(string)
			if producer["WFWorkflowActionIdentifier"] != "is.workflow.actions.getvariable" || uuid == "" {
				t.Fatal("original producer identity lost")
			}
			params := debugParamMap(selected[0]["WFWorkflowActionParameters"])
			for _, key := range []string{"state", "ShowWhenRun"} {
				token := debugParamMap(params[key])
				value := debugParamMap(token["Value"])
				if token["WFSerializationType"] != "WFTextTokenAttachment" || value["Type"] != "ActionOutput" || value["OutputUUID"] != uuid {
					t.Fatalf("%s producer edge changed: %#v", key, params[key])
				}
			}
			macOSAccessibilityRoundTrip(t, "mac-accessibility-producer", root, true)
		})
	}
}

func TestMacOSAccessibilitySiriKitEnumSourceForms(t *testing.T) {
	for _, call := range []string{
		`setMacHeadPointer(.turn, state: false, showWhenRun: false)`,
		`setMacHeadPointer(macAccessibilityOperation.toggle, showWhenRun: false)`,
		`setMacHeadPointer(operation: "tu"+"rn", state: true)`,
	} {
		t.Run(call, func(t *testing.T) {
			root, err := compileHybridSource(macOSAccessibilityPrefix(false, true)+call+"\n", false)
			if err != nil {
				t.Fatal(err)
			}
			rows := macOSAccessibilitySelected(root)
			if len(rows) != 1 {
				t.Fatal("enum form did not produce exactly one native action")
			}
			params := debugParamMap(rows[0]["WFWorkflowActionParameters"])
			operation, ok := params["operation"].(string)
			if !ok || (operation != "turn" && operation != "toggle") {
				t.Fatal("native operation string changed")
			}
			macOSAccessibilityRoundTrip(t, "mac-accessibility-enum-forms", root, true)
		})
	}
}

func TestMacOSAccessibilitySiriKitRejections(t *testing.T) {
	invalid := []struct{ name, args, contains string }{
		{"missing", "", ""}, {"required_nil", "nil", "required and cannot be nil"},
		{"watch_operation", `"set"`, ""}, {"unknown_operation", `"unknown"`, ""},
		{"case_changed", `"Turn"`, ""}, {"numeric_operation", "1", ""},
		{"dynamic_operation", "ShortcutInput", ""}, {"ask_operation", "Ask", ""},
		{"string_state", `"turn", "on"`, ""}, {"numeric_state", `"turn", 0`, ""},
		{"string_show", `"turn", false, "true"`, ""}, {"numeric_show", `"turn", false, 1`, ""},
		{"toggle_true", `"toggle", true`, "state is only accepted"},
		{"toggle_false", `"toggle", false`, "state is only accepted"},
		{"toggle_dynamic", `"toggle", ShortcutInput`, "state is only accepted"},
		{"extra", `"turn", false, false, true`, ""},
	}
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			mode := string(MobileCompileModeV2)
			if legacy {
				mode = string(MobileCompileModeLegacy)
			}
			prefix := macOSAccessibilityPrefix(legacy, true)
			control := compileForMobileMode(prefix+"setMacHeadPointer(\"turn\", false, false)\n", "UA positive control", mode, false)
			if !control.OK || control.PlistBase64 == "" {
				t.Fatalf("positive control failed before negative cohort: %s", control.Error)
			}
			for _, tc := range invalid {
				t.Run(tc.name, func(t *testing.T) {
					response := compileForMobileMode(prefix+"setMacHeadPointer("+tc.args+")\n", "UA negative", mode, false)
					if response.OK || response.Error == "" || response.Mode != mode || response.PlistBase64 != "" || response.SignedBase64 != "" ||
						(tc.contains != "" && !strings.Contains(response.Error, tc.contains)) {
						t.Fatalf("invalid contract escaped: %s error=%q", tc.name, response.Error)
					}
				})
			}
			for _, tc := range macOSAccessibilityCases {
				t.Run(tc.name+"/ios_qualification_boundary", func(t *testing.T) {
					response := compileForMobileMode(macOSAccessibilityPrefix(legacy, false)+tc.name+"(\"turn\", false)\n", "Unqualified iOS source", mode, false)
					if response.OK || response.Error == "" || response.PlistBase64 != "" || response.SignedBase64 != "" {
						t.Fatal("unqualified target escaped native Mac boundary")
					}
				})
			}
		})
	}
}

func macOSAccessibilityClone(t *testing.T, root map[string]any) map[string]any {
	t.Helper()
	raw, err := plist.Marshal(root, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	var copied map[string]any
	if _, err = plist.Unmarshal(raw, &copied); err != nil {
		t.Fatal(err)
	}
	return copied
}

func TestMacOSAccessibilitySiriKitExactBoundaries(t *testing.T) {
	root, err := compileHybridSource(macOSAccessibilityPrefix(false, true)+"setMacHeadPointer(\"turn\", false, false)\n", false)
	if err != nil {
		t.Fatal(err)
	}
	changes := []struct {
		name   string
		mutate func(map[string]any, map[string]any)
	}{
		{"unknown_field", func(a, p map[string]any) {
			p["FutureField"] = map[string]any{"False": false, "Zero": 0, "List": []any{"kept", true}}
		}},
		{"unknown_operation", func(a, p map[string]any) { p["operation"] = "unknown" }},
		{"dynamic_operation", func(a, p map[string]any) {
			p["operation"] = map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Ask", "Prompt": "Operation?"}}
		}},
		{"source_string_state", func(a, p map[string]any) { p["state"] = "on" }},
		{"numeric_state", func(a, p map[string]any) { p["state"] = int64(0) }},
		{"numeric_show", func(a, p map[string]any) { p["ShowWhenRun"] = int64(1) }},
		{"toggle_authored_false", func(a, p map[string]any) { p["operation"] = "toggle" }},
		{"whole_parameters_absent", func(a, p map[string]any) { delete(a, "WFWorkflowActionParameters") }},
		{"whole_parameters_empty", func(a, p map[string]any) { a["WFWorkflowActionParameters"] = map[string]any{} }},
	}
	for _, tc := range changes {
		t.Run(tc.name, func(t *testing.T) {
			copy := macOSAccessibilityClone(t, root)
			a := debugParamMap(copy["WFWorkflowActions"].([]any)[0])
			p := debugParamMap(a["WFWorkflowActionParameters"])
			tc.mutate(a, p)
			macOSAccessibilityRoundTrip(t, "mac-accessibility-exact-"+tc.name, copy, false)
		})
	}
	t.Run("natural_without_uuid", func(t *testing.T) {
		copy := macOSAccessibilityClone(t, root)
		a := debugParamMap(copy["WFWorkflowActions"].([]any)[0])
		p := debugParamMap(a["WFWorkflowActionParameters"])
		delete(p, "UUID")
		macOSAccessibilityRoundTrip(t, "mac-accessibility-absent-uuid", copy, true)
	})
}

func TestMacOSAccessibilitySiriKitNativeOmittedOperation(t *testing.T) {
	root, err := compileHybridSource(macOSAccessibilityPrefix(false, true)+"setMacHeadPointer(\"turn\", false, false)\n", false)
	if err != nil {
		t.Fatal(err)
	}
	action := debugParamMap(root["WFWorkflowActions"].([]any)[0])
	params := debugParamMap(action["WFWorkflowActionParameters"])
	delete(params, "operation")
	// Native operation has a default. Named authoring deliberately requires the
	// explicit operation; imported omission must remain exact, without injection.
	macOSAccessibilityRoundTrip(t, "mac-accessibility-native-omitted-operation", root, false)
}
