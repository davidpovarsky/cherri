package main

import (
	"crypto/sha256"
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

// These are metadata and sanitized shape witnesses, not Apple action runs.
// Synthetic workflows below get their UUIDs from the original compiler.
type appleWatchSiriKitSource struct{ Path, SHA256 string }
type appleWatchSiriKitObservation struct {
	ObservationKind       string
	RuntimeExecution      string
	PrivateValuesIncluded bool
	Sources               struct {
		Toolkit, ParameterEncodings, BuiltinRegistry appleWatchSiriKitSource
		Corpus                                       struct {
			ManifestIndex int
			SHA256        string
		}
		IOS struct {
			SHA256, SimulatorLaunch string
			Bytes                   int
		}
	}
	IOSMetadata struct {
		Intents []struct {
			ClassName, Name, Title, Category string
			ManagedParameterCombinations     []string
			Parameters                       []struct {
				Name, UnderlyingType, EnumName, DeclaredDefault string
				Relationship                                    map[string]string
			}
		}
		Enums []struct {
			Name  string
			Cases []struct{ Name, DisplayName string }
		}
	}
	CurrentProvider []struct {
		OuterIdentifier string
		Definition      map[string]any
	}
	CorpusRecords []struct {
		ManifestIndex       int
		SourceSHA256        string
		ActionIndex         int
		OuterIdentifier     string
		ParameterKeys       []string
		DescriptorPresent   bool
		TopLevelUUIDPresent bool
		ParameterShapes     map[string]any
		ObservedOperation   map[string]string
	}
}
type appleWatchSiriKitTool struct {
	Identifier, Provider, ToolType, Classification string
	AppIntentIdentifier                            *string
	Hidden, Configuration                          bool
	Protocols, OutputTypes                         []string
	Parameters                                     []struct {
		Key, Kind string
		Type      struct {
			Name  string
			Cases []struct{ ID string }
		}
	}
}

var appleWatchSiriKitIDs = map[string]string{
	"setWatchTheaterMode": "com.apple.NanoSettings.NPRFSetTheaterModeIntent",
	"setWatchWaterLock":   "com.apple.NanoSettings.NPRFSetWaterLockIntent",
	"pingMyIPhone":        "com.apple.NanoSettings.NPRFPingMyPhoneIntent",
}

func readAppleWatchSiriKitObservation(t *testing.T) appleWatchSiriKitObservation {
	t.Helper()
	data, err := os.ReadFile("testdata/apple-app-intents-native/sirikit/nano-settings-observation.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleWatchSiriKitObservation
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.ObservationKind != "sanitized-sirikit-metadata-and-native-shapes" ||
		fixture.RuntimeExecution != "NOT_RUN" || fixture.PrivateValuesIncluded ||
		fixture.Sources.Corpus.ManifestIndex != 26 ||
		fixture.Sources.Corpus.SHA256 != "5a356f0a0e93a14a8242f6c9880fc3add2706966c085d58b9bfaa42907c7d351" ||
		fixture.Sources.IOS.SHA256 != "61482e5cd7b74c5d9470217810f45a176572648dcccabecd628c454790a6a6f5" ||
		fixture.Sources.IOS.Bytes != 73113 || fixture.Sources.IOS.SimulatorLaunch != "NOT_RUN" ||
		len(fixture.IOSMetadata.Intents) != 3 || len(fixture.IOSMetadata.Enums) != 2 ||
		len(fixture.CurrentProvider) != 3 || len(fixture.CorpusRecords) != 12 {
		t.Fatal("SiriKit source identity, observation counts or evidence boundary changed")
	}
	return fixture
}

func readAppleWatchSiriKitSource(t *testing.T, source appleWatchSiriKitSource, into any) {
	t.Helper()
	data, err := os.ReadFile(source.Path)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != source.SHA256 {
		t.Fatalf("original metadata source changed: %s", source.Path)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

func TestAppleWatchSiriKitCatalogAndNativeSources(t *testing.T) {
	fixture := readAppleWatchSiriKitObservation(t)
	var registry struct{ Tools []appleWatchSiriKitTool }
	readAppleWatchSiriKitSource(t, fixture.Sources.Toolkit, &registry)
	var nativeParameters struct {
		ActionParameters map[string][]struct {
			Class, Key, SingleStateClass string
			Default                      any
		}
	}
	readAppleWatchSiriKitSource(t, fixture.Sources.ParameterEncodings, &nativeParameters)
	var oldProvider map[string]map[string]any
	readAppleWatchSiriKitSource(t, fixture.Sources.BuiltinRegistry, &oldProvider)
	loadTestStandardActions()
	schema.ResetDefaultRegistry()
	catalog := buildActionCatalog()
	for name, outer := range appleWatchSiriKitIDs {
		t.Run(name, func(t *testing.T) {
			definition := actions[name]
			if definition == nil {
				t.Fatal("canonical action missing")
			}
			setCurrentAction(name, definition)
			if getFullActionIdentifier() != outer || definition.appIntent != emptyAppIntent ||
				definition.outputType != "" || !definition.nonMacOnly || definition.macOnly ||
				definition.minVersion != 0 || definition.minVersionString != "" ||
				definition.maxVersion != 0 || len(definition.platformVersions) != 0 {
				t.Fatal("SiriKit identity, no-output contract or conservative platform boundary changed")
			}
			var tool appleWatchSiriKitTool
			found := 0
			for _, candidate := range registry.Tools {
				if candidate.Identifier == outer {
					tool = candidate
					found++
				}
			}
			if found != 1 || tool.Provider != "WFIntentActionProvider" || tool.ToolType != "siriIntent" ||
				tool.Classification != "apple_intent" || tool.Hidden || tool.Configuration ||
				tool.AppIntentIdentifier != nil || !reflect.DeepEqual(tool.Protocols, []string{"siriKitIntent"}) ||
				!reflect.DeepEqual(tool.OutputTypes, []string{"none"}) {
				t.Fatal("missing independent public SiriKit registration or invented modern descriptor")
			}
			matched := 0
			for _, provider := range fixture.CurrentProvider {
				if provider.OuterIdentifier == outer {
					matched++
					if !reflect.DeepEqual(provider.Definition, oldProvider[outer]) {
						t.Fatal("fresh and retained original provider identity differ")
					}
				}
			}
			if matched != 1 {
				t.Fatal("current provider witness missing")
			}
			var nativeClass string
			iosParameters := map[string]string{}
			nativeDefaults := map[string]string{}
			for _, intent := range fixture.IOSMetadata.Intents {
				if intent.ClassName != oldProvider[outer]["IntentName"] {
					continue
				}
				nativeClass = intent.ClassName
				combinations := []string{"operation", "operation,state"}
				if name == "pingMyIPhone" {
					combinations = []string{"state"}
				}
				if !reflect.DeepEqual(intent.ManagedParameterCombinations, combinations) {
					t.Fatal("original SiriKit managed parameter combinations changed")
				}
				for _, parameter := range intent.Parameters {
					if parameter.UnderlyingType != "Integer" {
						t.Fatal("SiriKit underlying enum type was relabelled")
					}
					iosParameters[parameter.Name] = parameter.EnumName
					nativeDefaults[parameter.Name] = parameter.DeclaredDefault
					if parameter.Name == "state" && name != "pingMyIPhone" &&
						!reflect.DeepEqual(parameter.Relationship, map[string]string{
							"INIntentParameterRelationshipParentName":     "operation",
							"INIntentParameterRelationshipPredicateName":  "EnumHasExactValue",
							"INIntentParameterRelationshipPredicateValue": "set",
						}) {
						t.Fatal("conditional native state relationship changed")
					}
				}
			}
			if nativeClass == "" || len(definition.parameters) != len(tool.Parameters) ||
				len(definition.parameters) != len(nativeParameters.ActionParameters[outer]) {
				t.Fatal("native class or parameter count missing")
			}
			for i, p := range definition.parameters {
				original := tool.Parameters[i]
				state := nativeParameters.ActionParameters[outer][i]
				expectedOptional := i > 0
				if p.key != original.Key || p.key != state.Key || p.optional != expectedOptional ||
					p.defaultValue != nil || p.ref || p.qty || p.infinite {
					t.Fatalf("%s changed native key/omission contract or invented a default", p.name)
				}
				if p.key == "ShowWhenRun" {
					if p.validType != Bool || p.enum != "" || p.literal ||
						original.Kind != "bool" || state.SingleStateClass != "WFBooleanSubstitutableState" ||
						state.Default != true {
						t.Fatal("native show-when-run Boolean contract changed")
					}
					continue
				}
				cases := []string{}
				for _, item := range original.Type.Cases {
					cases = append(cases, item.ID)
				}
				if p.validType != String || !p.literal || original.Kind != "string" ||
					state.SingleStateClass != "WFStringSubstitutableState" ||
					state.Class != "WFCustomIntentEnumerationParameter" ||
					original.Type.Name != iosParameters[p.key] ||
					state.Default != nativeDefaults[p.key] ||
					!reflect.DeepEqual(getEnum(p.enum), cases) || slices.Contains(cases, "unknown") {
					t.Fatalf("%s lost independently observed string enum encoding", p.name)
				}
				for _, sourceEnum := range fixture.IOSMetadata.Enums {
					if sourceEnum.Name == iosParameters[p.key] {
						var originalCases []string
						for _, item := range sourceEnum.Cases {
							if item.Name != "unknown" {
								originalCases = append(originalCases, item.Name)
							}
						}
						slices.Sort(originalCases)
						sortedCases := slices.Clone(cases)
						slices.Sort(sortedCases)
						if !reflect.DeepEqual(originalCases, sortedCases) {
							t.Fatal("public cases do not match original iOS enum")
						}
					}
				}
			}
			count := 0
			for _, entry := range catalog {
				if entry.ShortcutIdentifier != outer {
					continue
				}
				count++
				if entry.Name != name || entry.AppIntent != nil || entry.OutputType != "" ||
					!entry.NonMacOnly || entry.MacOnly || entry.MinVersion != 0 ||
					len(entry.PlatformVersions) != 0 || !reflect.DeepEqual(entry.EmittedKeys, []string{"UUID"}) {
					t.Fatal("canonical catalog lost SiriKit contract or created an alias")
				}
				for i, p := range entry.Parameters {
					canonical := definition.parameters[i]
					if p.Key != canonical.key || p.Optional != canonical.optional ||
						p.Literal != canonical.literal || p.Default != nil ||
						p.Enum != canonical.enum || !slices.Equal(p.EnumValues, getEnum(canonical.enum)) {
						t.Fatal("catalog parameter projection differs from canonical definition")
					}
				}
			}
			if count != 1 {
				t.Fatal("native identifier must have exactly one canonical callable")
			}
			generated, ok := schema.DefaultRegistry().LookupAction(name)
			if !ok || generated.AppleIdentifier != outer || generated.AppIntent != nil ||
				!generated.NonMacOnly || generated.MacOnly || generated.MinVersion != 0 ||
				len(generated.PlatformVersions) != 0 || generated.RawOutputType != "" ||
				len(generated.Parameters) != len(definition.parameters) {
				t.Fatal("original derived schema lost SiriKit identity/platform/output facts")
			}
			for i, p := range generated.Parameters {
				canonical := definition.parameters[i]
				if p.WireKey != canonical.key || p.Optional != canonical.optional ||
					p.Literal != canonical.literal || p.DefaultValue != nil ||
					p.EnumName != canonical.enum || !slices.Equal(p.EnumValues, getEnum(canonical.enum)) {
					t.Fatal("original derived schema lost enum or omission facts")
				}
			}
		})
	}
}

type appleWatchSiriKitCase struct {
	Name, Call string
	Expected   map[string]any
}

func appleWatchSiriKitCases() []appleWatchSiriKitCase {
	var cases []appleWatchSiriKitCase
	for _, name := range []string{"setWatchTheaterMode", "setWatchWaterLock"} {
		for _, item := range []struct {
			args string
			want map[string]any
		}{
			{`"toggle"`, map[string]any{"operation": "toggle"}},
			{`"set"`, map[string]any{"operation": "set"}},
			{`"set", nil, nil`, map[string]any{"operation": "set"}},
			{`"set", "off", false`, map[string]any{"operation": "set", "state": "off", "ShowWhenRun": false}},
			{`"set", "on", true`, map[string]any{"operation": "set", "state": "on", "ShowWhenRun": true}},
			{`"toggle", nil, false`, map[string]any{"operation": "toggle", "ShowWhenRun": false}},
			{`"set", nil, true`, map[string]any{"operation": "set", "ShowWhenRun": true}},
		} {
			cases = append(cases, appleWatchSiriKitCase{name, name + "(" + item.args + ")\n", item.want})
		}
	}
	for _, item := range []struct {
		args string
		want map[string]any
	}{
		{`"off"`, map[string]any{"state": "off"}},
		{`"on"`, map[string]any{"state": "on"}},
		{`"off", nil`, map[string]any{"state": "off"}},
		{`"on", false`, map[string]any{"state": "on", "ShowWhenRun": false}},
		{`"off", true`, map[string]any{"state": "off", "ShowWhenRun": true}},
	} {
		cases = append(cases, appleWatchSiriKitCase{"pingMyIPhone", "pingMyIPhone(" + item.args + ")\n", item.want})
	}
	return cases
}

func appleWatchSiriKitPrefix(legacy, mac bool) string {
	if legacy {
		return fmt.Sprintf("#define mac %t\n", mac)
	}
	target := "ios"
	if mac {
		target = "macos"
	}
	return fmt.Sprintf("shortcut \"Native SiriKit shape composition\" {\ntarget: %q\nminVersion: \"27.0\"\n}\n", target)
}

func TestAppleWatchSiriKitCompilationAndRoundTrip(t *testing.T) {
	fixture := readAppleWatchSiriKitObservation(t)
	cases := appleWatchSiriKitCases()
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			source := appleWatchSiriKitPrefix(legacy, false)
			for _, item := range cases {
				source += item.Call
			}
			workflow, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			nativeRows := workflow["WFWorkflowActions"].([]any)
			var selected []map[string]any
			seenUUIDs := map[string]bool{}
			for _, raw := range nativeRows {
				action := debugParamMap(raw)
				if strings.HasPrefix(fmt.Sprint(action["WFWorkflowActionIdentifier"]), "com.apple.NanoSettings.") {
					selected = append(selected, action)
				}
			}
			if len(selected) != len(cases) {
				t.Fatalf("native action count %d, expected %d", len(selected), len(cases))
			}
			for i, action := range selected {
				tc := cases[i]
				params := debugParamMap(action["WFWorkflowActionParameters"])
				uuid, ok := params["UUID"].(string)
				if action["WFWorkflowActionIdentifier"] != appleWatchSiriKitIDs[tc.Name] ||
					!ok || uuid == "" || seenUUIDs[uuid] || len(params) != len(tc.Expected)+1 {
					t.Fatalf("%s lost native identity, UUID or exact omission: %#v", tc.Call, params)
				}
				seenUUIDs[uuid] = true
				for key, expected := range tc.Expected {
					if !reflect.DeepEqual(params[key], expected) {
						t.Fatalf("%s/%s encoded %#v, expected %#v", tc.Call, key, params[key], expected)
					}
				}
				if _, present := params["AppIntentDescriptor"]; present {
					t.Fatal("modern descriptor invented for original SiriKit action")
				}
			}
			for _, witness := range fixture.CorpusRecords {
				if witness.ManifestIndex != 26 || witness.SourceSHA256 != fixture.Sources.Corpus.SHA256 ||
					witness.DescriptorPresent || !witness.TopLevelUUIDPresent {
					t.Fatal("native corpus witness lost its source/identity boundary")
				}
				matched := false
				for _, action := range selected {
					params := debugParamMap(action["WFWorkflowActionParameters"])
					if action["WFWorkflowActionIdentifier"] != witness.OuterIdentifier || len(params) != len(witness.ParameterKeys) {
						continue
					}
					operationMatches := true
					for key, value := range witness.ObservedOperation {
						operationMatches = operationMatches && params[key] == value
					}
					if !operationMatches {
						continue
					}
					for key, shape := range witness.ParameterShapes {
						assertAppleDeleteNativeShape(t, key, shape, params[key])
					}
					matched = true
					break
				}
				if !matched {
					t.Fatalf("no compilation matched original native witness %d", witness.ActionIndex)
				}
			}
			for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
				t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
					doc, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, workflow, format))
					if err != nil {
						t.Fatal(err)
					}
					plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "synthetic-watch-sirikit", true)
					if err != nil {
						t.Fatal(err)
					}
					named := 0
					for _, decision := range plan.Decisions {
						if decision.ActionIndex < 0 || decision.ActionIndex >= len(nativeRows) {
							t.Fatal("import decision lost original index")
						}
						identifier := fmt.Sprint(debugParamMap(nativeRows[decision.ActionIndex])["WFWorkflowActionIdentifier"])
						if !strings.HasPrefix(identifier, "com.apple.NanoSettings.") {
							continue // Original control/tail semantics are still checked by the whole-tree oracle.
						}
						named++
						if decision.Classification != "NATURAL_VERIFIED" {
							t.Fatalf("supported SiriKit call lost named import: %+v", decision)
						}
					}
					if named != len(cases) {
						t.Fatal("new action named-import coverage is incomplete")
					}
				})
			}
		})
	}
}

func TestAppleWatchSiriKitRejectionAndPlatformBoundary(t *testing.T) {
	invalid := []string{
		"setWatchTheaterMode()", "setWatchWaterLock()",
		"setWatchTheaterMode(17)", "setWatchWaterLock(\"unknown\")",
		"setWatchTheaterMode(\"set\", true)", "setWatchWaterLock(\"set\", \"unknown\")",
		"setWatchTheaterMode(\"set\", \"on\", \"true\")",
		"setWatchTheaterMode(Ask)", "setWatchWaterLock(\"set\", Ask)",
		"setWatchTheaterMode(\"toggle\", \"on\")",
		"setWatchWaterLock(\"toggle\", \"off\")",
		"pingMyIPhone()", "pingMyIPhone(nil)", "pingMyIPhone(true)",
		"pingMyIPhone(1)", "pingMyIPhone(\"unknown\")", "pingMyIPhone(Ask)",
		"pingMyIPhone(\"on\", \"true\")",
	}
	for _, legacy := range []bool{true, false} {
		mode := string(MobileCompileModeV2)
		if legacy {
			mode = string(MobileCompileModeLegacy)
		}
		for i, call := range invalid {
			t.Run(fmt.Sprintf("invalid=%d/legacy=%t", i, legacy), func(t *testing.T) {
				response := compileForMobileMode(appleWatchSiriKitPrefix(legacy, false)+call+"\n", "Unsupported SiriKit state", mode, false)
				if response.OK || response.Error == "" || response.PlistBase64 != "" || response.SignedBase64 != "" {
					t.Fatalf("unsupported SiriKit authoring escaped: %s", call)
				}
			})
		}
		t.Run(fmt.Sprintf("dynamic-enum/legacy=%t", legacy), func(t *testing.T) {
			prefix, reference := "var state = \"on\"\n", "state"
			if legacy {
				prefix, reference = "@state = \"on\"\n", "@state"
			}
			prefix = appleWatchSiriKitPrefix(legacy, false) + prefix
			control := compileForMobileMode(prefix+"getVariable("+reference+")\n", "Enum producer control", mode, false)
			if !control.OK || control.PlistBase64 == "" {
				t.Fatalf("producer must compile before testing a literal enum rejection: %s", control.Error)
			}
			response := compileForMobileMode(prefix+"setWatchWaterLock(\"set\", "+reference+")\n", "Unsupported dynamic enum", mode, false)
			if response.OK || response.Error == "" || response.PlistBase64 != "" {
				t.Fatal("dynamic enum escaped the literal wire qualification")
			}
		})
		for _, call := range []string{"setWatchTheaterMode(\"toggle\")", "setWatchWaterLock(\"set\")", "pingMyIPhone(\"off\")"} {
			for _, mac := range []bool{false, true} {
				t.Run(fmt.Sprintf("platform/%s/legacy=%t/mac=%t", call, legacy, mac), func(t *testing.T) {
					response := compileForMobileMode(appleWatchSiriKitPrefix(legacy, mac)+call+"\n", "Conservative SiriKit platform boundary", mode, false)
					if response.OK == mac || (response.OK && response.PlistBase64 == "") ||
						(!response.OK && (response.Error == "" || response.PlistBase64 != "")) {
						t.Fatalf("unexpected conservative authoring platform decision: %+v", response)
					}
				})
			}
		}
	}
}

func TestAppleWatchSiriKitUnknownNativeStateRemainsLossless(t *testing.T) {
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
			workflow, err := compileHybridSource(appleWatchSiriKitPrefix(true, false)+"setWatchTheaterMode(\"set\", \"on\")\n", true)
			if err != nil {
				t.Fatal(err)
			}
			rows := workflow["WFWorkflowActions"].([]any)
			target := -1
			for index, raw := range rows {
				action := debugParamMap(raw)
				if action["WFWorkflowActionIdentifier"] == appleWatchSiriKitIDs["setWatchTheaterMode"] {
					params := debugParamMap(action["WFWorkflowActionParameters"])
					params[tc.key] = tc.value // Explicit synthetic negative, never an Apple observation.
					action["WFWorkflowActionParameters"] = params
					rows[index] = action
					target = index
				}
			}
			if target < 0 {
				t.Fatal("negative fixture lost its original target action")
			}
			workflow["WFWorkflowActions"] = rows
			for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
				t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
					doc, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, workflow, format))
					if err != nil {
						t.Fatal(err)
					}
					plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "synthetic-unknown-watch-"+tc.name, true)
					if err != nil {
						t.Fatal(err)
					}
					found := false
					for _, decision := range plan.Decisions {
						if decision.ActionIndex == target {
							found = true
							if decision.Classification == "NATURAL_VERIFIED" {
								t.Fatal("unsupported native state was silently promoted to named authoring")
							}
						}
					}
					if !found {
						t.Fatal("native fallback decision missing")
					}
				})
			}
		})
	}
}

func TestAppleWatchSiriKitRequiredNilAndOptionalHoles(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		mode := string(MobileCompileModeV2)
		if legacy {
			mode = string(MobileCompileModeLegacy)
		}
		for _, name := range []string{"setWatchTheaterMode", "setWatchWaterLock", "pingMyIPhone"} {
			t.Run(fmt.Sprintf("required-nil=%s/legacy=%t", name, legacy), func(t *testing.T) {
				response := compileForMobileMode(appleWatchSiriKitPrefix(legacy, false)+name+"(nil)\n", "Required SiriKit enum", mode, false)
				if response.OK || response.PlistBase64 != "" || response.SignedBase64 != "" ||
					!strings.Contains(response.Error, "is required and cannot be nil") {
					t.Fatalf("required nil did not reach the new family guard: %+v", response)
				}
			})
		}
		for _, tc := range []appleWatchSiriKitCase{
			{"setWatchTheaterMode", "setWatchTheaterMode(\"set\", nil, nil)\n", map[string]any{"operation": "set"}},
			{"setWatchTheaterMode", "setWatchTheaterMode(\"toggle\", nil, false)\n", map[string]any{"operation": "toggle", "ShowWhenRun": false}},
			{"setWatchWaterLock", "setWatchWaterLock(\"set\", nil, nil)\n", map[string]any{"operation": "set"}},
			{"setWatchWaterLock", "setWatchWaterLock(\"set\", nil, true)\n", map[string]any{"operation": "set", "ShowWhenRun": true}},
			{"pingMyIPhone", "pingMyIPhone(\"off\", nil)\n", map[string]any{"state": "off"}},
		} {
			t.Run(fmt.Sprintf("optional-hole=%s/legacy=%t", strings.TrimSpace(tc.Call), legacy), func(t *testing.T) {
				// These positive controls exercise the same family guard with an
				// explicit required literal and genuinely optional nil positions.
				workflow, err := compileHybridSource(appleWatchSiriKitPrefix(legacy, false)+tc.Call, legacy)
				if err != nil {
					t.Fatal(err)
				}
				found := 0
				for _, raw := range workflow["WFWorkflowActions"].([]any) {
					action := debugParamMap(raw)
					if action["WFWorkflowActionIdentifier"] != appleWatchSiriKitIDs[tc.Name] {
						continue
					}
					found++
					params := debugParamMap(action["WFWorkflowActionParameters"])
					uuid, ok := params["UUID"].(string)
					if !ok || uuid == "" || len(params) != len(tc.Expected)+1 {
						t.Fatalf("optional nil changed native identity or key omission: %#v", params)
					}
					for key, expected := range tc.Expected {
						if !reflect.DeepEqual(params[key], expected) {
							t.Fatalf("optional nil changed %s: %#v", key, params[key])
						}
					}
				}
				if found != 1 {
					t.Fatal("optional-hole control did not emit exactly one intended action")
				}
			})
		}
	}
}
