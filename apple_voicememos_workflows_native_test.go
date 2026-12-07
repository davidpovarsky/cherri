package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// Expected native values come from byte-pinned installed source, independent
// registrations and the actual native observation, never from the factory.
// The existing metadata structs describe the same Apple on-disk format.
type appleVoiceMemosTestSpec struct {
	name, intent, identifier, key, label, entity string
	array                                        bool
}

var appleVoiceMemosTestSpecs = []appleVoiceMemosTestSpec{
	{"deleteVoiceMemosFolders", "DeleteFolder", "com.apple.VoiceMemos.DeleteFolder", "entities", "folders", "RCFolderEntity", true},
	{"deleteVoiceMemos", "DeleteRecording", "com.apple.VoiceMemos.DeleteRecording", "entities", "recordings", "RCRecordingEntity", true},
	{"openVoiceMemosFolder", "OpenFolder", "com.apple.VoiceMemos.OpenFolder", "target", "folder", "RCFolderEntity", false},
	{"selectVoiceMemo", "SelectRecording", "com.apple.VoiceMemos.SelectRecording", "target", "recording", "RCRecordingEntity", false},
}

var appleVoiceMemosTestCache struct {
	once          sync.Once
	source        appleNotesTestSource
	native        appleNotesTestNative
	registrations map[string]appleNotesTestRegistration
}

func appleVoiceMemosTestOriginal(t *testing.T) (appleNotesTestSource, appleNotesTestNative) {
	t.Helper()
	appleVoiceMemosTestCache.once.Do(func() {
		for _, input := range []struct {
			path, sha string
			target    any
		}{
			{"testdata/apple-voicememos-workflows-native/extract.actionsdata.json", "bb3c175f113df5efeed5feef8d13303b278d9226f2b0a595ef0e1d42a3f108a6", &appleVoiceMemosTestCache.source},
			{"testdata/apple-voicememos-workflows-native/native01.json", "2c7735815199d5497075f187739c6079257e25549734c15fdbf156bbfba1db50", &appleVoiceMemosTestCache.native},
			{"testdata/apple-voicememos-workflows-native/registrations.json", "0d37667816617e161cbe8917a96a06818f55b35bc5e63131e7d7abd6490f2b3f", &appleVoiceMemosTestCache.registrations},
		} {
			if err := json.Unmarshal(contentDeliveryPinned(t, input.path, input.sha), input.target); err != nil {
				t.Fatal(err)
			}
		}
	})
	source, native := appleVoiceMemosTestCache.source, appleVoiceMemosTestCache.native
	if len(source.Actions) != 14 || len(native.Actions) != 4 || len(appleVoiceMemosTestCache.registrations) != 4 ||
		native.Status != "OBSERVED" || native.DescriptorRequests != 4 || native.HelperRequests != 4 || native.StateAttempts != 14 ||
		native.ActionExecution != "NOT_RUN" || native.EntityOptionsQuery != "NOT_RUN" ||
		native.ShortcutRead != "NOT_RUN" || native.ProviderExecution != "NOT_RUN" || native.ShortcutsLaunch != "NOT_REQUESTED" {
		t.Fatal("original finite Voice Memos observation scope changed")
	}
	return source, native
}

func appleVoiceMemosTestOriginalAction(t *testing.T, spec appleVoiceMemosTestSpec) (appleNotesTestNativeAction, appleNotesTestSourceAction) {
	t.Helper()
	source, native := appleVoiceMemosTestOriginal(t)
	original, found := source.Actions[spec.intent]
	if !found || original.Identifier != spec.intent || !original.IsDiscoverable ||
		original.VisibilityMetadata["assistantOnly"] != false || len(original.RequiredCapabilities) != 0 ||
		len(original.Parameters) != 1 || original.OutputType != nil {
		t.Fatal("missing original public one-parameter, no-output action", spec)
	}
	field := original.Parameters[0]
	if field.Name != spec.key || field.IsOptional {
		t.Fatal("original required wire key differs", spec, field)
	}
	valueType := field.ValueType
	if spec.array {
		array, ok := valueType["array"].(map[string]any)
		if !ok {
			t.Fatal("original collection type missing", spec)
		}
		valueType = array["wrapper"].(map[string]any)["memberValueType"].(map[string]any)
	}
	entity, ok := valueType["entity"].(map[string]any)
	if !ok || entity["wrapper"].(map[string]any)["typeName"] != spec.entity {
		t.Fatal("original entity type differs", spec, valueType)
	}
	registration, registered := appleVoiceMemosTestCache.registrations[spec.identifier]
	if !registered || registration.Identifier != spec.identifier || registration.AppIntentIdentifier != spec.intent ||
		registration.Classification != "apple_link_runnable" || registration.Provider != "WFLinkActionProvider" ||
		registration.Hidden || registration.Configuration || registration.Synthesized ||
		len(registration.Parameters) != 1 || registration.Parameters[0].Key != field.Name {
		t.Fatal("original public registration differs", spec)
	}
	for _, action := range native.Actions {
		if action.Identifier != spec.identifier {
			continue
		}
		expected := map[string]any{"Name": "Voice Memos", "BundleIdentifier": "com.apple.VoiceMemos", "AppIntentIdentifier": spec.intent, "TeamIdentifier": "0000000000"}
		if action.DescriptorClass != "INAppIntentDescriptor" || !reflect.DeepEqual(action.Descriptor, expected) ||
			!reflect.DeepEqual(action.AvailabilityAnnotations, original.AvailabilityAnnotations) || len(action.Parameters) != 1 {
			t.Fatal("observed descriptor/availability differs", spec)
		}
		return action, original
	}
	t.Fatal("missing actual original descriptor", spec)
	return appleNotesTestNativeAction{}, original
}

func appleVoiceMemosTestState(t *testing.T, native appleNotesTestNativeAction, name string) appleNotesTestState {
	t.Helper()
	if len(native.Parameters) != 1 {
		t.Fatal("unexpected observed field count")
	}
	for _, state := range native.Parameters[0].States {
		if state.Name != name {
			continue
		}
		if !state.Constructed || !state.NativeValid || state.Error != "" || !reflect.DeepEqual(state.Input, state.Serialized) {
			t.Fatal("state did not retain exact native serialization", name, state)
		}
		return state
	}
	t.Fatal("missing original qualified state", name)
	return appleNotesTestState{}
}

func TestAppleVoiceMemosOriginalEvidence(t *testing.T) {
	states := 0
	for _, spec := range appleVoiceMemosTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			native, source := appleVoiceMemosTestOriginalAction(t, spec)
			field := native.Parameters[0]
			profile, helper, stateClass, count := "entity", "WFLinkActionDynamicOptionsParameterDefinition", "WFLinkDynamicOptionSubstitutableState", 3
			if spec.array {
				profile, helper, stateClass, count = "array-entity", "WFLinkActionArrayParameterDefinition", "WFMultipleValueParameterState", 4
			}
			if field.Key != source.Parameters[0].Name || field.Optional || field.Profile != profile ||
				field.HelperClass != helper || field.StateClass != stateClass || len(field.States) != count {
				t.Fatal("native helper/state boundary changed", field)
			}
			for _, kind := range []string{"ActionOutput", "ExtensionInput", "Variable"} {
				state := appleVoiceMemosTestState(t, native, kind+"-attachment")
				body := appleMapsTestReferenceBody(t, state.Serialized, false)
				if body["Type"] != kind {
					t.Fatal("native kind differs", state)
				}
				states++
			}
			if spec.array {
				state := appleVoiceMemosTestState(t, native, "empty-array")
				value, ok := state.Serialized.([]any)
				if !ok || len(value) != 0 {
					t.Fatal("native empty collection changed", state)
				}
				states++
			}
		})
	}
	if states != 14 {
		t.Fatalf("observed original states=%d, want14", states)
	}
}

func TestAppleVoiceMemosCatalogMetadata(t *testing.T) {
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range appleVoiceMemosTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			native, original := appleVoiceMemosTestOriginalAction(t, spec)
			current, exists := actions[spec.name]
			fresh := newAppleVoiceMemosWorkflowAction(spec.intent)
			generated, registered := schema.DefaultRegistry().LookupAction(spec.name)
			entry, exported := catalog[spec.name]
			if !exists || current == nil || !registered || !exported || !current.builtin || !fresh.builtin || !generated.Builtin || generated.Custom ||
				current.overrideIdentifier != native.Identifier || generated.AppleIdentifier != native.Identifier || entry.ShortcutIdentifier != native.Identifier ||
				len(current.parameters) != 1 || len(generated.Parameters) != 1 || current.outputType != "" || fresh.outputType != "" ||
				entry.Category != "media" || entry.Subcategory != "Voice Memos" {
				t.Fatal("canonical/generated identity or native no-output contract differs", spec)
			}
			for _, definition := range []*actionDefinition{current, fresh} {
				if !reflect.DeepEqual(appIntentDescriptor(definition.appIntent)["AppIntentDescriptor"], native.Descriptor) {
					t.Fatal("descriptor differs from original native observation")
				}
				p := definition.parameters[0]
				kind := Variable
				if spec.array {
					kind = Arr
				}
				if p.key != original.Parameters[0].Name || p.name != spec.label || p.optional || p.defaultValue != nil || p.validType != kind {
					t.Fatal("required argument contract differs", p)
				}
				if len(definition.platformVersions) != 0 || definition.minVersionString != "" || definition.minVersion != 0 {
					t.Fatal("unobserved numeric platform minimum was invented")
				}
			}
			if generated.Parameters[0].WireKey != spec.key || generated.Parameters[0].Optional ||
				len(generated.PlatformVersions) != 0 || len(entry.PlatformVersions) != 0 || entry.AppIntent == nil {
				t.Fatal("generated field/platform presence differs")
			}
			expectedFacet := map[string]any{"name": "Voice Memos", "bundleIdentifier": "com.apple.VoiceMemos", "appIntentIdentifier": spec.intent, "teamIdentifier": "0000000000"}
			for _, facet := range []any{entry.AppIntent, generated.AppIntent} {
				raw, err := json.Marshal(facet)
				if err != nil {
					t.Fatal(err)
				}
				var value map[string]any
				if err = json.Unmarshal(raw, &value); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(value, expectedFacet) {
					t.Fatal("generated descriptor fields differ", value)
				}
			}
		})
	}
}

func appleVoiceMemosTestCall(spec appleVoiceMemosTestSpec, expression string, named bool) string {
	if named {
		expression = spec.label + ": " + expression
	}
	return spec.name + "(" + expression + ")\n"
}

func TestAppleVoiceMemosReferenceGraphs(t *testing.T) {
	for _, spec := range appleVoiceMemosTestSpecs {
		native, _ := appleVoiceMemosTestOriginalAction(t, spec)
		for _, legacy := range []bool{true, false} {
			for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, kind, legacy), func(t *testing.T) {
					prelude, expression := "", "ShortcutInput"
					if kind == "ActionOutput" {
						prelude, expression = "let VoiceMemosFixtureOutput=getVariable(ShortcutInput)\n", "VoiceMemosFixtureOutput"
						if legacy {
							prelude = "const VoiceMemosFixtureOutput=getVariable(ShortcutInput)\n"
						}
					}
					if kind == "Variable" {
						prelude, expression = "var VoiceMemosFixtureValue=getVariable(ShortcutInput)\n", "VoiceMemosFixtureValue"
						if legacy {
							prelude, expression = "@VoiceMemosFixtureValue=getVariable(ShortcutInput)\n", "@VoiceMemosFixtureValue"
						}
					}
					root, err := compileHybridSource(prelude+appleVoiceMemosTestCall(spec, expression, false), legacy)
					if err != nil {
						t.Fatal(err)
					}
					verify := func(graph map[string]any) int {
						index, params := appleMapsTestAction(t, graph, spec.identifier)
						if !reflect.DeepEqual(params["AppIntentDescriptor"], native.Descriptor) || len(params) != 3 {
							t.Fatal("native descriptor, key presence or absence changed", params)
						}
						if uuid, ok := params["UUID"].(string); !ok || uuid == "" {
							t.Fatal("missing instance UUID")
						}
						state := appleVoiceMemosTestState(t, native, kind+"-attachment")
						expected := clonePlistMapDeep(state.Serialized.(map[string]any))
						body := appleMapsTestReferenceBody(t, params[spec.key], false)
						if kind == "ActionOutput" {
							found := false
							for _, row := range graph["WFWorkflowActions"].([]any)[:index] {
								action := row.(map[string]any)
								producer, _ := action["WFWorkflowActionParameters"].(map[string]any)
								if uuid, ok := body["OutputUUID"].(string); ok && uuid != "" && producer["UUID"] == uuid &&
									action["WFWorkflowActionIdentifier"] == "is.workflow.actions.getvariable" {
									found = true
								}
							}
							if !found {
								t.Fatal("reference does not point to an earlier original producer", body)
							}
							expected["Value"].(map[string]any)["OutputUUID"] = body["OutputUUID"]
						}
						if !reflect.DeepEqual(params[spec.key], expected) {
							t.Fatal("wire carrier differs from exact native state with graph-bound UUID", params[spec.key], expected)
						}
						return index
					}
					verify(root)
					// Both compilers author each carrier. The Legacy input graph then
					// traverses the original XML/binary x Legacy/V2 x hybrid/lossless proof.
					if legacy {
						for _, out := range p15NativeImportRoundTrip(t, "voicememos-"+spec.name+"-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
							index := verify(out.compiled)
							if out.fidelity == "hybrid" && (out.plan == nil || out.plan.Decisions[index].Classification != "NATURAL_VERIFIED" ||
								!strings.Contains(out.source, spec.name+"(")) {
								t.Fatal("qualified native reference lost natural import", out.plan)
							}
						}
					}
				})
			}
			if !legacy {
				t.Run(spec.name+"/named", func(t *testing.T) {
					root, err := compileHybridSource(appleVoiceMemosTestCall(spec, "ShortcutInput", true), false)
					if err != nil {
						t.Fatal(err)
					}
					_, params := appleMapsTestAction(t, root, spec.identifier)
					expected := appleVoiceMemosTestState(t, native, "ExtensionInput-attachment")
					if !reflect.DeepEqual(params[spec.key], expected.Serialized) {
						t.Fatal("named reference changed", params)
					}
				})
			}
		}
	}
}

func TestAppleVoiceMemosEmptyCollections(t *testing.T) {
	for _, spec := range appleVoiceMemosTestSpecs {
		if !spec.array {
			continue
		}
		native, _ := appleVoiceMemosTestOriginalAction(t, spec)
		expected := appleVoiceMemosTestState(t, native, "empty-array").Serialized
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", spec.name, legacy), func(t *testing.T) {
				root, err := compileHybridSource(appleVoiceMemosTestCall(spec, "[]", false), legacy)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, root, spec.identifier)
				if !reflect.DeepEqual(params[spec.key], expected) {
					t.Fatal("explicit native empty array changed", params)
				}
				if legacy {
					for _, out := range p15NativeImportRoundTrip(t, "voicememos-empty-"+spec.name, root, plist.XMLFormat, plist.BinaryFormat) {
						index, params := appleMapsTestAction(t, out.compiled, spec.identifier)
						if !reflect.DeepEqual(params[spec.key], expected) {
							t.Fatal("empty array changed during import")
						}
						if out.fidelity == "hybrid" && (out.plan == nil || out.plan.Decisions[index].Classification != "NATURAL_VERIFIED") {
							t.Fatal("qualified empty array lost natural import", out.plan)
						}
					}
				}
			})
		}
	}
}

func TestAppleVoiceMemosInvalidArguments(t *testing.T) {
	for _, spec := range appleVoiceMemosTestSpecs {
		for _, legacy := range []bool{true, false} {
			mode := string(MobileCompileModeV2)
			if legacy {
				mode = string(MobileCompileModeLegacy)
			}
			bad := []struct{ name, expression string }{
				{"omitted", ""}, {"nil", "nil"}, {"Ask", "Ask"}, {"Clipboard", "Clipboard"}, {"CurrentDate", "CurrentDate"},
				{"text", strconv.Quote("fabricated native identity")}, {"emptyText", strconv.Quote("")},
				{"number", "7"}, {"boolean", "true"}, {"dictionary", "{}"}, {"fabricatedArray", "[\"fabricated\"]"},
			}
			if !spec.array {
				bad = append(bad, struct{ name, expression string }{"emptyArray", "[]"})
			}
			for _, tc := range bad {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, tc.name, legacy), func(t *testing.T) {
					input := appleVoiceMemosTestCall(spec, tc.expression, false)
					result := compileForMobileMode(input, "Voice Memos invalid argument", mode, false)
					if result.OK || result.Error == "" || result.Mode != mode || result.PlistBase64 != "" || result.SignedBase64 != "" {
						t.Fatalf("unqualified native argument emitted an artifact: %s\n%+v", input, result)
					}
				})
			}
			if !legacy {
				t.Run(spec.name+"/namedInvalid", func(t *testing.T) {
					result := compileForMobileMode(appleVoiceMemosTestCall(spec, strconv.Quote("fabricated"), true), "Voice Memos named invalid", mode, false)
					if result.OK || result.Error == "" || result.PlistBase64 != "" || result.SignedBase64 != "" {
						t.Fatal("named argument bypassed native guard", result)
					}
				})
			}
		}
	}
}

func TestAppleVoiceMemosAvailabilityBoundaries(t *testing.T) {
	for _, spec := range appleVoiceMemosTestSpecs {
		_, source := appleVoiceMemosTestOriginalAction(t, spec)
		for _, target := range []string{"ios", "macos", "watchos"} {
			t.Run(spec.name+"/"+target, func(t *testing.T) {
				expected := target != "watchos" || source.AvailabilityAnnotations["LNPlatformNameWATCHOS"]["obsoletedVersion"] != "*"
				input := "shortcut \"Voice Memos target\" {\ntarget: " + strconv.Quote(target) + "\nminVersion: \"27\"\n}\n" + appleVoiceMemosTestCall(spec, "ShortcutInput", false)
				result := compileForMobileMode(input, "Voice Memos target", string(MobileCompileModeV2), false)
				if result.OK != expected {
					t.Fatalf("original availability boundary changed: %+v\n%s", result, input)
				}
				if !expected && (result.Error == "" || result.PlistBase64 != "" || result.SignedBase64 != "") {
					t.Fatal("excluded target emitted an artifact", result)
				}
			})
		}
	}
}

func TestAppleVoiceMemosUnknownMetadataRoundTrip(t *testing.T) {
	for _, spec := range appleVoiceMemosTestSpecs {
		for _, extension := range []string{"descriptor", "parameter"} {
			t.Run(spec.name+"/"+extension, func(t *testing.T) {
				root, err := compileHybridSource(appleVoiceMemosTestCall(spec, "ShortcutInput", false), true)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, root, spec.identifier)
				if extension == "descriptor" {
					params["AppIntentDescriptor"].(map[string]any)["FutureDescriptorField"] = "retained"
				} else {
					params["FutureNativeParameter"] = map[string]any{"value": "retained", "enabled": true}
				}
				for _, out := range p15NativeImportRoundTrip(t, "voicememos-unknown-"+spec.name+"-"+extension, root, plist.XMLFormat, plist.BinaryFormat) {
					index, restored := appleMapsTestAction(t, out.compiled, spec.identifier)
					if !plistValuesStrictlyEqual(params, restored) {
						t.Fatal("unknown native metadata was dropped", params, restored)
					}
					if out.fidelity == "hybrid" && (out.plan == nil || out.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
						t.Fatal("unmodeled native metadata received natural-import credit", out.plan)
					}
				}
			})
		}
	}
}

// Invoke the original C0 executor for these four entries only. Native parameter
// observation supplies positive fixtures, not runtime/specimen gate credit.
func TestAppleVoiceMemosCatalogExecution(t *testing.T) {
	catalog, reg := p10CurrentFixtureCatalog(t)
	identToNames := make(map[string][]string)
	for _, entry := range catalog {
		if entry.ShortcutIdentifier != "" {
			identToNames[entry.ShortcutIdentifier] = append(identToNames[entry.ShortcutIdentifier], entry.Name)
		}
	}
	categories := buildActionIncludeCategoryMap()
	out := os.Getenv("CHERRI_VOICEMEMOS_CATALOG_EVIDENCE_DIR")
	if out != "" {
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, spec := range appleVoiceMemosTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			entry, ok := catalog[spec.name]
			if !ok || len(entry.Parameters) != 1 {
				t.Fatal("missing original public callable", spec.name)
			}
			native, _ := appleVoiceMemosTestOriginalAction(t, spec)
			appleVoiceMemosTestState(t, native, "ExtensionInput-attachment")
			value, ok := p10NativeReferenceFixture(entry.Name, entry.Parameters[0])
			if !ok || value != "ShortcutInput" {
				t.Fatal("missing grounded positive native fixture")
			}
			observer := func(mode, source string, data []byte) {
				if out == "" {
					return
				}
				for suffix, body := range map[string][]byte{".cherri": []byte(source), ".shortcut": data} {
					file, err := os.OpenFile(filepath.Join(out, entry.Name+"-"+mode+suffix), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
					if err != nil {
						t.Fatal(err)
					}
					if _, err = file.Write(body); err != nil {
						file.Close()
						t.Fatal(err)
					}
					if err = file.Close(); err != nil {
						t.Fatal(err)
					}
				}
			}
			ev := executeSingleCatalogEntry(entry, reg, identToNames, categories, nil, observer)
			if out != "" {
				raw, err := json.MarshalIndent(ev, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(out, entry.Name+".json"), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if !ev.LegacySupported || !ev.V2Supported || !ev.PlistIdentifierVerified || !ev.ParameterContractVerified ||
				!ev.DecompileSupported || !ev.RoundTripVerified || !ev.StructuralRoundTripPass ||
				ev.ParameterContractDetails == nil || !ev.ParameterContractDetails.ContractPassed {
				t.Fatalf("original C0 entry/parameter/structural checks failed: %+v", ev)
			}
			if ev.NativeSpecimenParityStatus != NativeSpecimenStatusNeedsEvidence || ev.AppleRuntimeExecutedStatus != "BLOCKED_DEVICE" {
				t.Fatalf("unperformed native specimen/runtime gate received credit: %+v", ev)
			}
		})
	}
}
