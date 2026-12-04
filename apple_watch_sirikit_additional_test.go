package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// These cases compare observed metadata with synthetic compiler compositions.
// They are not exported native action instances or Apple Watch executions.
var appleWatchAdditionalIDs = map[string]string{
	"setWatchAlwaysOn":            "com.apple.NanoSettings.NPRFSetAlwaysOnIntent",
	"setWatchAutoLaunchAudioApps": "com.apple.NanoSettings.NPRFSetAutoLaunchAudioAppsIntent",
	"setWatchFlashlight":          "com.apple.NanoSettings.NPRFSetFlashLightIntent",
	"setWatchSchooltime":          "com.apple.NanoSettings.NPRFSetSchoolTimeIntent",
	"setWatchSilentMode":          "com.apple.NanoSettings.NPRFSetSilentModeIntent",
	"setWatchWakeOnWristRaise":    "com.apple.NanoSettings.NPRFSetWakeOnWristRaiseIntent",
}

var appleWatchAdditionalNames = []string{
	"setWatchAlwaysOn", "setWatchAutoLaunchAudioApps", "setWatchFlashlight",
	"setWatchSchooltime", "setWatchSilentMode", "setWatchWakeOnWristRaise",
}

type appleWatchAdditionalIntent struct {
	ClassName, Name, Title, Category string
	ManagedParameterCombinations     []string
	Parameters                       []struct {
		Name, UnderlyingType, EnumName, EnumNamespace, DeclaredDefault string
		Relationship                                                   map[string]string
		SupportsResolution                                             bool
	}
	ResponseOutputPresent bool
	ResponseOutput        string
	ResponseParameters    []struct{ Name, UnderlyingType, EnumName, EnumNamespace string }
	ExplicitAvailability  map[string]any
}

type appleWatchAdditionalFixture struct {
	ObservationKind, RuntimeExecution                                             string
	NativeActionExportObserved, NativeResponseWireObserved, PrivateValuesIncluded bool
	Sources                                                                       struct {
		Toolkit, ParameterEncodings, BuiltinRegistry appleWatchSiriKitSource
		FreshProvider                                struct {
			SHA256  string
			Records int
		}
		IOS struct {
			SHA256, SimulatorLaunch string
			Bytes                   int
		}
		SanitizedCorpusIndex struct {
			SHA256              string
			MatchingOccurrences int
		}
	}
	IOSMetadata struct {
		Intents []appleWatchAdditionalIntent
		Enums   []struct {
			Name  string
			Cases []struct{ Name string }
		}
	}
	CurrentProvider []struct {
		OuterIdentifier string
		Definition      map[string]any
	}
}

type appleWatchAdditionalTool struct {
	appleWatchSiriKitTool
	OutputName string
}

func readAppleWatchAdditionalFixture(t *testing.T) appleWatchAdditionalFixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/apple-app-intents-native/sirikit/nano-settings-additional-observation.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleWatchAdditionalFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.ObservationKind != "metadata-derived-sirikit-source-contracts" ||
		fixture.RuntimeExecution != "NOT_RUN" || fixture.NativeActionExportObserved ||
		fixture.NativeResponseWireObserved || fixture.PrivateValuesIncluded ||
		fixture.Sources.IOS.SHA256 != "61482e5cd7b74c5d9470217810f45a176572648dcccabecd628c454790a6a6f5" ||
		fixture.Sources.IOS.Bytes != 73113 || fixture.Sources.IOS.SimulatorLaunch != "NOT_RUN" ||
		fixture.Sources.FreshProvider.SHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" ||
		fixture.Sources.FreshProvider.Records != 432 ||
		fixture.Sources.SanitizedCorpusIndex.SHA256 != "940b2de6b0591987a281f36ca59280bc1040c628f49a5571ae608086970bc95d" ||
		fixture.Sources.SanitizedCorpusIndex.MatchingOccurrences != 0 ||
		len(fixture.IOSMetadata.Intents) != 6 || len(fixture.IOSMetadata.Enums) != 2 || len(fixture.CurrentProvider) != 6 {
		t.Fatal("metadata source identity, original counts or non-runtime evidence boundary changed")
	}
	return fixture
}

func TestAppleWatchSiriKitAdditionalCatalogSources(t *testing.T) {
	fixture := readAppleWatchAdditionalFixture(t)
	var registry struct{ Tools []appleWatchAdditionalTool }
	readAppleWatchSiriKitSource(t, fixture.Sources.Toolkit, &registry)
	var states struct {
		ActionParameters map[string][]struct {
			Class, Key, SingleStateClass string
			Default                      any
			VariableTypes                []string
		}
		ActionOutputNames map[string]string
		ActionDefaults    map[string]any
	}
	readAppleWatchSiriKitSource(t, fixture.Sources.ParameterEncodings, &states)
	var provider map[string]map[string]any
	readAppleWatchSiriKitSource(t, fixture.Sources.BuiltinRegistry, &provider)
	loadTestStandardActions()
	schema.ResetDefaultRegistry()
	catalog := buildActionCatalog()
	for _, name := range appleWatchAdditionalNames {
		t.Run(name, func(t *testing.T) {
			outer := appleWatchAdditionalIDs[name]
			definition := actions[name]
			if definition == nil {
				t.Fatal("canonical callable missing")
			}
			wantOutput := tokenType("")
			wantNativeOutput := []string{"none"}
			if name == "setWatchSchooltime" {
				wantOutput = String
				wantNativeOutput = []string{"string"}
			}
			setCurrentAction(name, definition)
			if getFullActionIdentifier() != outer || definition.appIntent != emptyAppIntent ||
				definition.outputType != wantOutput || !definition.nonMacOnly || definition.macOnly ||
				definition.minVersion != 0 || definition.minVersionString != "" ||
				definition.maxVersion != 0 || definition.maxVersionString != "" ||
				len(definition.platformVersions) != 0 || len(definition.parameters) != 3 {
				t.Fatal("legacy identity, independently sourced output or conservative platform boundary changed")
			}
			var tool appleWatchAdditionalTool
			found := 0
			for _, item := range registry.Tools {
				if item.Identifier == outer {
					tool, found = item, found+1
				}
			}
			if found != 1 || tool.Provider != "WFIntentActionProvider" || tool.ToolType != "siriIntent" ||
				tool.Classification != "apple_intent" || tool.Hidden || tool.Configuration ||
				tool.AppIntentIdentifier != nil || !slices.Equal(tool.Protocols, []string{"siriKitIntent"}) ||
				!slices.Equal(tool.OutputTypes, wantNativeOutput) || len(tool.Parameters) != 3 {
				t.Fatal("independent public SiriKit identity, visibility or result type changed")
			}
			if _, present := states.ActionDefaults[outer]; present {
				t.Fatal("metadata-only fixture unexpectedly gained a serialized native action witness")
			}
			if name == "setWatchSchooltime" && (tool.OutputName != "Is On" || states.ActionOutputNames[outer] != "Is On") {
				t.Fatal("Schooltime's independently registered string result label changed")
			}
			matches := 0
			for _, fresh := range fixture.CurrentProvider {
				if fresh.OuterIdentifier == outer {
					matches++
					if !reflect.DeepEqual(fresh.Definition, provider[outer]) {
						t.Fatal("fresh and retained original provider records disagree")
					}
				}
			}
			if matches != 1 {
				t.Fatal("fresh native provider identity missing")
			}
			var intent appleWatchAdditionalIntent
			matches = 0
			for _, candidate := range fixture.IOSMetadata.Intents {
				if candidate.ClassName == provider[outer]["IntentName"] {
					intent, matches = candidate, matches+1
				}
			}
			combinations := []string{"operation", "operation,state"}
			if name == "setWatchFlashlight" {
				combinations = []string{"operation", "state,operation"}
			}
			if matches != 1 || !slices.Equal(intent.ManagedParameterCombinations, combinations) ||
				len(intent.Parameters) != 2 || len(intent.ExplicitAvailability) != 0 ||
				len(intent.ResponseParameters) != 1 {
				t.Fatal("original iOS managed combinations, availability or response definition changed")
			}
			response := intent.ResponseParameters[0]
			if response.Name != "state" || response.UnderlyingType != "Integer" ||
				response.EnumName != "BoolSettingState" || response.EnumNamespace == "" {
				t.Fatal("original SiriKit response enum was relabelled or replaced")
			}
			if name == "setWatchSchooltime" {
				if !intent.ResponseOutputPresent || intent.ResponseOutput != "state" {
					t.Fatal("Schooltime's explicit native response output was lost")
				}
			} else if intent.ResponseOutputPresent || intent.ResponseOutput != "" {
				t.Fatal("dialog response metadata was promoted to a callable output")
			}
			if len(states.ActionParameters[outer]) != 3 {
				t.Fatal("generated native parameter-state metadata missing")
			}
			for i, parameter := range definition.parameters {
				original := tool.Parameters[i]
				nativeState := states.ActionParameters[outer][i]
				wantName := []string{"operation", "state", "showWhenRun"}[i]
				if parameter.name != wantName || parameter.key != original.Key || parameter.key != nativeState.Key ||
					parameter.optional != (i > 0) || parameter.defaultValue != nil ||
					parameter.ref || parameter.qty || parameter.infinite {
					t.Fatal("parameter key, requiredness or omission contract changed")
				}
				if i == 2 {
					if parameter.validType != Bool || parameter.literal || parameter.enum != "" ||
						original.Kind != "bool" || nativeState.Class != "WFSwitchParameter" ||
						nativeState.SingleStateClass != "WFBooleanSubstitutableState" || nativeState.Default != true {
						t.Fatal("native ShowWhenRun Boolean/default metadata changed")
					}
					continue
				}
				iosParameter := intent.Parameters[i]
				wantEnum := []string{"appleWatchSettingOperation", "appleWatchSettingState"}[i]
				cases := []string{}
				for _, item := range original.Type.Cases {
					cases = append(cases, item.ID)
				}
				if iosParameter.Name != parameter.key || iosParameter.UnderlyingType != "Integer" ||
					iosParameter.EnumName != original.Type.Name || iosParameter.EnumNamespace == "" ||
					!iosParameter.SupportsResolution || nativeState.Default != iosParameter.DeclaredDefault ||
					parameter.validType != String || !parameter.literal || parameter.enum != wantEnum ||
					original.Kind != "string" || nativeState.Class != "WFCustomIntentEnumerationParameter" ||
					nativeState.SingleStateClass != "WFStringSubstitutableState" ||
					!slices.Contains(nativeState.VariableTypes, "Ask") ||
					!slices.Equal(getEnum(parameter.enum), cases) || slices.Contains(cases, "unknown") {
					t.Fatal("independent underlying enum/string wire/default contract changed")
				}
				if i == 1 && !reflect.DeepEqual(iosParameter.Relationship, map[string]string{
					"INIntentParameterRelationshipParentName":     "operation",
					"INIntentParameterRelationshipPredicateName":  "EnumHasExactValue",
					"INIntentParameterRelationshipPredicateValue": "set",
				}) {
					t.Fatal("state lost its original operation=set relationship")
				}
				originalCases := []string{}
				for _, sourceEnum := range fixture.IOSMetadata.Enums {
					if sourceEnum.Name == iosParameter.EnumName {
						for _, item := range sourceEnum.Cases {
							if item.Name != "unknown" {
								originalCases = append(originalCases, item.Name)
							}
						}
					}
				}
				slices.Sort(originalCases)
				sortedCases := slices.Clone(cases)
				slices.Sort(sortedCases)
				if !slices.Equal(originalCases, sortedCases) {
					t.Fatal("public choices differ from the original iOS enum")
				}
			}
			count := 0
			for _, entry := range catalog {
				if entry.ShortcutIdentifier != outer {
					continue
				}
				count++
				if entry.Name != name || entry.AppIntent != nil || entry.OutputType != string(wantOutput) ||
					!entry.NonMacOnly || entry.MacOnly || entry.MinVersion != 0 || entry.MaxVersion != 0 ||
					len(entry.PlatformVersions) != 0 || len(entry.StaticParameters) != 0 ||
					!slices.Equal(entry.EmittedKeys, []string{"UUID"}) || len(entry.Parameters) != 3 {
					t.Fatal("canonical catalog lost native identity/output or invented an alias/default")
				}
				for i, p := range entry.Parameters {
					native := definition.parameters[i]
					if p.Name != native.name || p.Key != native.key || p.Type != string(native.validType) ||
						p.Optional != native.optional || p.Literal != native.literal || p.Reference ||
						p.Default != nil || p.Enum != native.enum || !slices.Equal(p.EnumValues, getEnum(native.enum)) {
						t.Fatal("canonical parameter projection changed")
					}
				}
			}
			if count != 1 {
				t.Fatal("observed native identity must have exactly one canonical callable")
			}
			generated, ok := schema.DefaultRegistry().LookupAction(name)
			if !ok || generated.AppleIdentifier != outer || generated.AppIntent != nil ||
				generated.RawOutputType != string(wantOutput) || !generated.NonMacOnly || generated.MacOnly ||
				generated.MinVersion != 0 || len(generated.PlatformVersions) != 0 || len(generated.Parameters) != 3 {
				t.Fatal("original derived registry lost native identity/output/platform facts")
			}
			for i, p := range generated.Parameters {
				native := definition.parameters[i]
				if p.Label != native.name || p.WireKey != native.key || p.RawType != string(native.validType) ||
					p.Optional != native.optional || p.Literal != native.literal || p.Reference ||
					p.DefaultValue != nil || p.EnumName != native.enum || !slices.Equal(p.EnumValues, getEnum(native.enum)) {
					t.Fatal("original derived registry lost enum/type/omission facts")
				}
			}
		})
	}
}

func appleWatchAdditionalPrefix(legacy, mac bool) string {
	// 27.0 is this synthetic fixture's target, never an inferred action minimum.
	return strings.Replace(appleWatchSiriKitPrefix(legacy, mac),
		"Native SiriKit shape composition", "Metadata-derived Watch composition", 1)
}

func appleWatchAdditionalCases() []appleWatchSiriKitCase {
	var cases []appleWatchSiriKitCase
	for _, name := range appleWatchAdditionalNames {
		for _, item := range []struct {
			args string
			want map[string]any
		}{
			{"\"toggle\"", map[string]any{"operation": "toggle"}},
			{"\"set\"", map[string]any{"operation": "set"}},
			{"\"set\", nil, nil", map[string]any{"operation": "set"}},
			{"\"set\", \"off\", false", map[string]any{"operation": "set", "state": "off", "ShowWhenRun": false}},
			{"\"set\", \"on\", true", map[string]any{"operation": "set", "state": "on", "ShowWhenRun": true}},
			{"\"toggle\", nil, false", map[string]any{"operation": "toggle", "ShowWhenRun": false}},
			{"\"set\", nil, true", map[string]any{"operation": "set", "ShowWhenRun": true}},
		} {
			cases = append(cases, appleWatchSiriKitCase{name, name + "(" + item.args + ")\n", item.want})
		}
	}
	return cases
}

func appleWatchAdditionalIdentifier(identifier string) bool {
	for _, expected := range appleWatchAdditionalIDs {
		if identifier == expected {
			return true
		}
	}
	return false
}

func appleWatchAdditionalRoundTrip(t *testing.T, workflow map[string]any, label string, expectedCount int, named bool) {
	t.Helper()
	rows := workflow["WFWorkflowActions"].([]any)
	for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
		t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
			doc, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, workflow, format))
			if err != nil {
				t.Fatal(err)
			}
			plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, label, true)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, decision := range plan.Decisions {
				if decision.ActionIndex < 0 || decision.ActionIndex >= len(rows) {
					t.Fatal("native decision lost its original action index")
				}
				identifier := fmt.Sprint(debugParamMap(rows[decision.ActionIndex])["WFWorkflowActionIdentifier"])
				if !appleWatchAdditionalIdentifier(identifier) {
					continue // The strict whole-tree oracle still preserves every control and tail action.
				}
				found++
				if (decision.Classification == "NATURAL_VERIFIED") != named {
					t.Fatalf("unexpected named/fallback boundary for metadata-derived composition: %+v", decision)
				}
			}
			if found != expectedCount {
				t.Fatalf("metadata-derived action decision coverage %d, expected %d", found, expectedCount)
			}
		})
	}
}

func TestAppleWatchSiriKitAdditionalMetadataCompilation(t *testing.T) {
	cases := appleWatchAdditionalCases()
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			source := appleWatchAdditionalPrefix(legacy, false)
			for _, tc := range cases {
				source += tc.Call
			}
			workflow, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			var selected []map[string]any
			for _, raw := range workflow["WFWorkflowActions"].([]any) {
				action := debugParamMap(raw)
				if appleWatchAdditionalIdentifier(fmt.Sprint(action["WFWorkflowActionIdentifier"])) {
					selected = append(selected, action)
				}
			}
			if len(selected) != len(cases) {
				t.Fatalf("metadata-derived call count %d, expected %d", len(selected), len(cases))
			}
			seen := map[string]bool{}
			for i, action := range selected {
				tc := cases[i]
				params := debugParamMap(action["WFWorkflowActionParameters"])
				uuid, ok := params["UUID"].(string)
				if action["WFWorkflowActionIdentifier"] != appleWatchAdditionalIDs[tc.Name] ||
					!ok || uuid == "" || seen[uuid] || len(params) != len(tc.Expected)+1 {
					t.Fatalf("original identity/UUID/omission contract changed for %s: %#v", tc.Call, params)
				}
				seen[uuid] = true
				for key, expected := range tc.Expected {
					if !reflect.DeepEqual(params[key], expected) {
						t.Fatalf("metadata-derived literal %s/%s encoded %#v, expected %#v", tc.Name, key, params[key], expected)
					}
				}
				if _, present := params["AppIntentDescriptor"]; present {
					t.Fatal("modern descriptor fabricated for SiriKit")
				}
			}
			appleWatchAdditionalRoundTrip(t, workflow, "metadata-derived-watch-six", len(cases), true)
		})
	}
}

func TestAppleWatchSiriKitAdditionalSchooltimeOutput(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			declaration := "let result = "
			if legacy {
				declaration = "const result = "
			}
			source := appleWatchAdditionalPrefix(legacy, false) + declaration +
				"setWatchSchooltime(\"set\", \"on\", false)\ngetVariable(result)\n"
			workflow, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			producerCount, consumerCount := 0, 0
			var producer string
			for _, raw := range workflow["WFWorkflowActions"].([]any) {
				action := debugParamMap(raw)
				params := debugParamMap(action["WFWorkflowActionParameters"])
				switch action["WFWorkflowActionIdentifier"] {
				case appleWatchAdditionalIDs["setWatchSchooltime"]:
					producerCount++
					producer, _ = params["UUID"].(string)
					if producer == "" || params["operation"] != "set" || params["state"] != "on" || params["ShowWhenRun"] != false {
						t.Fatal("Schooltime input/result identity changed")
					}
					for _, invented := range []string{"AppIntentDescriptor", "INIntentResponseOutput", "Response", "Result"} {
						if _, present := params[invented]; present {
							t.Fatal("response or descriptor payload invented from metadata")
						}
					}
				case "is.workflow.actions.getvariable":
					consumerCount++
					token := debugParamMap(params["WFVariable"])
					value := debugParamMap(token["Value"])
					if producer == "" || token["WFSerializationType"] != "WFTextTokenAttachment" ||
						value["Type"] != "ActionOutput" || value["OutputUUID"] != producer {
						t.Fatal("original Schooltime output attachment was disconnected or reinterpreted")
					}
				}
			}
			if producerCount != 1 || consumerCount != 1 {
				t.Fatal("Schooltime output was duplicated, dropped or re-executed")
			}
			appleWatchAdditionalRoundTrip(t, workflow, "metadata-derived-schooltime-output", 1, true)
		})
	}
}

func TestAppleWatchSiriKitAdditionalRejections(t *testing.T) {
	invalid := []struct{ name, args, diagnostic string }{
		{"missing", "", ""},
		{"required-nil", "nil", "required and cannot be nil"},
		{"reserved-operation", "\"unknown\"", ""},
		{"numeric-operation", "17", ""},
		{"boolean-state", "\"set\", true", ""},
		{"reserved-state", "\"set\", \"unknown\"", ""},
		{"ask-operation", "Ask", ""},
		{"ask-state", "\"set\", Ask", ""},
		{"toggle-with-state", "\"toggle\", \"on\"", ""},
		{"string-show", "\"set\", \"on\", \"true\"", ""},
		{"extra", "\"set\", \"on\", true, true", ""},
	}
	for _, name := range appleWatchAdditionalNames {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy=%t", name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				prefix := appleWatchAdditionalPrefix(legacy, false)
				controlCall := name + "(\"set\", \"on\", false)\n"
				control := compileForMobileMode(prefix+controlCall, "Metadata-derived positive control", mode, false)
				if !control.OK || control.PlistBase64 == "" {
					t.Fatalf("positive source control failed before negative checks: %s", control.Error)
				}
				for _, tc := range invalid {
					t.Run(tc.name, func(t *testing.T) {
						response := compileForMobileMode(prefix+name+"("+tc.args+")\n", "Metadata-derived negative", mode, false)
						if response.OK || response.Error == "" || response.Mode != mode ||
							response.PlistBase64 != "" || response.SignedBase64 != "" ||
							(tc.diagnostic != "" && !strings.Contains(response.Error, tc.diagnostic)) {
							t.Fatalf("unsupported metadata-derived authoring escaped: %s(%s), error=%q", name, tc.args, response.Error)
						}
					})
				}
				t.Run("mac-boundary", func(t *testing.T) {
					response := compileForMobileMode(appleWatchAdditionalPrefix(legacy, true)+controlCall,
						"Conservative source qualification", mode, false)
					if response.OK || response.Error == "" || response.PlistBase64 != "" || response.SignedBase64 != "" {
						t.Fatal("unqualified Mac authoring escaped the conservative source boundary")
					}
				})
				t.Run("dynamic-enum", func(t *testing.T) {
					declaration, reference := "var state = \"on\"\n", "state"
					if legacy {
						declaration, reference = "@state = \"on\"\n", "@state"
					}
					prelude := prefix + declaration
					producer := compileForMobileMode(prelude+"getVariable("+reference+")\n", "Dynamic enum producer control", mode, false)
					if !producer.OK || producer.PlistBase64 == "" {
						t.Fatalf("producer control failed before enum restriction: %s", producer.Error)
					}
					response := compileForMobileMode(prelude+name+"(\"set\", "+reference+")\n", "Unqualified dynamic enum", mode, false)
					if response.OK || response.Error == "" || response.PlistBase64 != "" || response.SignedBase64 != "" {
						t.Fatal("dynamic enum escaped the existing literal qualification")
					}
				})
			})
		}
	}
}

func TestAppleWatchSiriKitAdditionalUnknownNativeFallback(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		value     any
	}{
		{"reserved-enum", "state", "unknown"},
		{"numeric-enum-index", "state", int64(1)},
		{"ask-enum", "state", map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Ask"}}},
		{"unknown-parameter", "FutureNativeParameter", "synthetic"},
		{"toggle-with-state", "operation", "toggle"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := appleWatchAdditionalPrefix(true, false)
			for _, name := range appleWatchAdditionalNames {
				source += name + "(\"set\", \"on\")\n"
			}
			workflow, err := compileHybridSource(source, true)
			if err != nil {
				t.Fatal(err)
			}
			rows := workflow["WFWorkflowActions"].([]any)
			changed := 0
			for i, raw := range rows {
				action := debugParamMap(raw)
				if !appleWatchAdditionalIdentifier(fmt.Sprint(action["WFWorkflowActionIdentifier"])) {
					continue
				}
				params := debugParamMap(action["WFWorkflowActionParameters"])
				params[tc.key] = tc.value // Explicit synthetic fault, never an observed Apple response.
				action["WFWorkflowActionParameters"] = params
				rows[i] = action
				changed++
			}
			if changed != len(appleWatchAdditionalNames) {
				t.Fatal("synthetic negative composition lost a target")
			}
			workflow["WFWorkflowActions"] = rows
			appleWatchAdditionalRoundTrip(t, workflow, "synthetic-watch-six-"+tc.name, changed, false)
		})
	}
}
