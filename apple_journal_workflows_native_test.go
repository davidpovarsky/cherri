package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

type appleJournalTestSpec struct{ name, intent, identifier string }

var appleJournalTestSpecs = []appleJournalTestSpec{
	{"createJournalEntry", "CreateEntryIntent", "com.apple.journal.CreateEntryIntent"},
	{"searchJournalEntries", "SearchEntriesIntent", "com.apple.journal.SearchEntriesIntent"},
}

var appleJournalTestCache struct {
	once          sync.Once
	source        map[string]appleNotesTestSourceAction
	rawSource     map[string]map[string]any
	native        appleNotesTestNative
	registrations map[string]appleNotesTestRegistration
}

func appleJournalTestOriginal(t *testing.T, spec appleJournalTestSpec) (appleNotesTestNativeAction, appleNotesTestSourceAction) {
	t.Helper()
	appleJournalTestCache.once.Do(func() {
		raw := contentDeliveryPinned(t, "testdata/apple-journal-workflows-native/installed-actions.original.json", "2c4430646a4a5424de2e243e7b7b89413eb0d1db8221093013459227010c4871")
		for _, target := range []any{&appleJournalTestCache.source, &appleJournalTestCache.rawSource} {
			if err := json.Unmarshal(raw, target); err != nil {
				t.Fatal(err)
			}
		}
		for _, input := range []struct {
			path, sha string
			target    any
		}{
			{"testdata/apple-journal-workflows-native/native01.original.json", "3608531c26fed647375a8c1f4307ecece25a9063dbfa6ced6d6ad8eb4b67ce4f", &appleJournalTestCache.native},
			{"testdata/apple-journal-workflows-native/registrations.original.json", "2a13c2a49d31eea4d09ae8e4d20694bd49015af991865106de07f92b460d6c21", &appleJournalTestCache.registrations},
		} {
			if err := json.Unmarshal(contentDeliveryPinned(t, input.path, input.sha), input.target); err != nil {
				t.Fatal(err)
			}
		}
	})
	n := appleJournalTestCache.native
	if len(appleJournalTestCache.source) != 2 || len(n.Actions) != 2 || len(appleJournalTestCache.registrations) != 2 ||
		n.Status != "OBSERVED" || n.DescriptorRequests != 2 || n.HelperRequests != 8 || n.StateAttempts != 40 ||
		n.ActionExecution != "NOT_RUN" || n.ProviderExecution != "NOT_RUN" || n.EntityOptionsQuery != "NOT_RUN" ||
		n.ShortcutRead != "NOT_RUN" || n.ShortcutsLaunch != "NOT_REQUESTED" {
		t.Fatal("original finite Journal observation scope changed")
	}
	original, found := appleJournalTestCache.source[spec.intent]
	registration, registered := appleJournalTestCache.registrations[spec.identifier]
	if !found || original.Identifier != spec.intent || !original.IsDiscoverable ||
		original.VisibilityMetadata["assistantOnly"] != false || len(original.RequiredCapabilities) != 0 ||
		!registered || registration.Identifier != spec.identifier || registration.AppIntentIdentifier != spec.intent ||
		registration.Classification != "apple_link_runnable" || registration.Provider != "WFLinkActionProvider" ||
		registration.Hidden || registration.Configuration || registration.Synthesized {
		t.Fatal("original public Journal registration changed", spec)
	}
	for _, native := range n.Actions {
		if native.Identifier != spec.identifier {
			continue
		}
		descriptor := map[string]any{"Name": "Journal", "BundleIdentifier": "com.apple.journal", "AppIntentIdentifier": spec.intent, "TeamIdentifier": "0000000000"}
		if native.DescriptorClass != "INAppIntentDescriptor" || !reflect.DeepEqual(native.Descriptor, descriptor) ||
			!reflect.DeepEqual(native.AvailabilityAnnotations, original.AvailabilityAnnotations) || len(native.Parameters) != len(original.Parameters) {
			t.Fatal("observed native descriptor, field count or availability changed", spec)
		}
		return native, original
	}
	t.Fatal("missing original native Journal action", spec)
	return appleNotesTestNativeAction{}, original
}

func TestAppleJournalOriginalEvidence(t *testing.T) {
	valid, refused, fields := 0, 0, 0
	helpers := map[string][3]string{
		"message":       {"WFLinkActionAttributedStringParameterDefinition", "WFTextInputParameter", "WFVariableStringParameterState"},
		"title":         {"WFLinkActionStringParameterDefinition", "WFTextInputParameter", "WFVariableStringParameterState"},
		"locationName":  {"WFLinkActionStringParameterDefinition", "WFTextInputParameter", "WFVariableStringParameterState"},
		"mediaItems":    {"WFLinkActionArrayParameterDefinition", "WFFilePickerParameter", "WFMultipleValueParameterState"},
		"location":      {"WorkflowKit.WFLinkActionPlaceDescriptorParameterDefinition", "WFLocationParameter", "WFLocationParameterState"},
		"entryBookmark": {"WFLinkActionBoolParameterDefinition", "WFSwitchParameter", "WFBooleanSubstitutableState"},
		"entryDate":     {"WFLinkActionDateParameterDefinition", "WFDateFieldParameter", "WFDateFieldParameterState"},
		"criteria":      {"WFLinkActionStringSearchCriteriaParameterDefinition", "WFTextInputParameter", "WFVariableStringParameterState"},
	}
	for _, spec := range appleJournalTestSpecs {
		native, original := appleJournalTestOriginal(t, spec)
		for i, field := range native.Parameters {
			if field.Key != original.Parameters[i].Name || field.Optional != original.Parameters[i].IsOptional ||
				[3]string{field.HelperClass, field.ParameterClass, field.StateClass} != helpers[field.Key] {
				t.Fatal("original helper/key/optional boundary changed", field)
			}
			fields++
			for _, state := range field.States {
				if !state.Constructed {
					if field.Key != "entryDate" || !strings.HasSuffix(state.Name, "-attachment") ||
						state.NativeValid || state.Serialized != nil || state.Error != "" {
						t.Fatal("unexpected or relabeled original refusal", field.Key, state)
					}
					refused++
					continue
				}
				if !state.NativeValid || state.Error != "" || !reflect.DeepEqual(state.Input, state.Serialized) {
					t.Fatal("state lacks exact original native validity and serialization", field.Key, state)
				}
				valid++
			}
		}
	}
	if fields != 8 || valid != 37 || refused != 3 {
		t.Fatalf("original fields/valid/refused = %d/%d/%d, want 8/37/3", fields, valid, refused)
	}
	create := appleJournalTestCache.rawSource["CreateEntryIntent"]
	search := appleJournalTestCache.rawSource["SearchEntriesIntent"]
	if create["openAppWhenRun"] != false || search["openAppWhenRun"] != true {
		t.Fatal("original app-opening behavior changed")
	}
	media := create["parameters"].([]any)[3].(map[string]any)
	metadata := media["typeSpecificMetadata"].([]any)
	if media["name"] != "mediaItems" || media["isOptional"] != false || len(metadata) != 4 ||
		metadata[0] != "LNValueTypeSpecificMetadataKeyDefaultValue" || metadata[2] != "LNValueTypeMetadataKeyFileSupportedTypes" {
		t.Fatal("original nonoptional media array/default metadata changed")
	}
	defaultArray := metadata[1].(map[string]any)["array"].(map[string]any)["elements"].([]any)
	supported := metadata[3].(map[string]any)["array"].(map[string]any)["elements"].([]any)
	if len(defaultArray) != 0 || len(supported) != 2 ||
		supported[0].(map[string]any)["string"].(map[string]any)["wrapper"] != "public.image" ||
		supported[1].(map[string]any)["string"].(map[string]any)["wrapper"] != "public.movie" {
		t.Fatal("native empty default or original file types changed")
	}
}

func TestAppleJournalCatalogMetadata(t *testing.T) {
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]tokenType{"message": String, "title": String, "locationName": String, "mediaItems": Arr, "location": Variable, "entryBookmark": Bool, "entryDate": String, "criteria": String, "OpenWhenRun": Bool}
	for _, spec := range appleJournalTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			native, original := appleJournalTestOriginal(t, spec)
			current, exists := actions[spec.name]
			generated, registered := schema.DefaultRegistry().LookupAction(spec.name)
			entry, exported := catalog[spec.name]
			registration := appleJournalTestCache.registrations[spec.identifier]
			if !exists || current == nil || !registered || !exported || !current.builtin || !generated.Builtin || generated.Custom ||
				current.overrideIdentifier != native.Identifier || generated.AppleIdentifier != native.Identifier ||
				entry.ShortcutIdentifier != native.Identifier || entry.Category != "documents" || entry.Subcategory != "Journal" ||
				len(current.parameters) != len(registration.Parameters) || len(generated.Parameters) != len(registration.Parameters) ||
				len(entry.Parameters) != len(registration.Parameters) {
				t.Fatal("canonical/generated public Journal contract changed", spec)
			}
			for _, definition := range []*actionDefinition{current, newAppleJournalWorkflowAction(spec.intent)} {
				if !reflect.DeepEqual(appIntentDescriptor(definition.appIntent)["AppIntentDescriptor"], native.Descriptor) ||
					definition.minVersionString != "18.0" ||
					!reflect.DeepEqual(definition.platformVersions, map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "18.0"}, "macos": {MinVersion: "26.0"}}) {
					t.Fatal("native descriptor or exact API availability differs", spec)
				}
				if (spec.intent == "CreateEntryIntent" && definition.outputType != Variable) ||
					(spec.intent == "SearchEntriesIntent" && definition.outputType != "") {
					t.Fatal("original output contract differs", spec)
				}
			}
			for i, registeredField := range registration.Parameters {
				p, g, e := current.parameters[i], generated.Parameters[i], entry.Parameters[i]
				if registeredField.Order != i || p.key != registeredField.Key || g.WireKey != p.key || e.Key != p.key ||
					p.validType != kinds[p.key] || p.ref || p.literal || p.compileTimeMetadata {
					t.Fatal("ordered field/type/capability differs", p, registeredField)
				}
				if p.key == "OpenWhenRun" {
					if spec.intent != "CreateEntryIntent" || i != 7 || p.name != "open" || !p.optional || p.defaultValue != nil ||
						registeredField.Kind != "bool" || len(native.Parameters) != 7 {
						t.Fatal("separate registered UI Boolean was promoted into native helper scope")
					}
					continue
				}
				sourceField := original.Parameters[i]
				if sourceField.Name != p.key || p.optional != sourceField.IsOptional {
					t.Fatal("original native optionality differs", p, sourceField)
				}
				if p.key == "mediaItems" {
					if sourceField.IsOptional || !reflect.DeepEqual(p.defaultValue, []any{}) || !g.Optional || !e.Optional ||
						!reflect.DeepEqual(e.Default, schema.StringDefault("[]")) {
						t.Fatal("existing default mechanism lost the original nonoptional empty-array default")
					}
				} else if p.defaultValue != nil || g.Optional != sourceField.IsOptional || e.Optional != sourceField.IsOptional {
					t.Fatal("unobserved default or optionality was injected", p)
				}
			}
			if spec.intent == "CreateEntryIntent" {
				output, ok := original.OutputType.(map[string]any)
				if !ok || output["entity"].(map[string]any)["wrapper"].(map[string]any)["typeName"] != "JournalEntity" {
					t.Fatal("original native entity output changed")
				}
			} else if original.OutputType != nil {
				t.Fatal("search acquired an unobserved output")
			}
		})
	}
}

// Required/optional positions come from pinned Apple fields, not the factory.
func appleJournalTestCall(t *testing.T, spec appleJournalTestSpec, key, expression string, named bool) string {
	t.Helper()
	_, original := appleJournalTestOriginal(t, spec)
	if named {
		parts := []string{}
		if spec.intent == "CreateEntryIntent" && key != "message" {
			parts = append(parts, "message: "+strconv.Quote("Journal fixture"))
		}
		label := key
		if key == "OpenWhenRun" {
			label = "open"
		}
		if key != "" {
			parts = append(parts, label+": "+expression)
		}
		return spec.name + "(" + strings.Join(parts, ", ") + ")\n"
	}
	index := -1
	for i, field := range original.Parameters {
		if field.Name == key {
			index = i
		}
	}
	if key == "OpenWhenRun" && spec.intent == "CreateEntryIntent" {
		index = 7
	}
	if key != "" && index < 0 {
		t.Fatal("unknown original argument key", key)
	}
	args := make([]string, index+1)
	for i := range args {
		args[i] = "nil"
	}
	if len(args) > 0 && spec.intent == "CreateEntryIntent" {
		args[0] = strconv.Quote("Journal fixture")
	}
	if index >= 0 {
		args[index] = expression
	}
	return spec.name + "(" + strings.Join(args, ", ") + ")\n"
}

func appleJournalTestExpression(t *testing.T, state appleNotesTestState, legacy bool) (string, string) {
	t.Helper()
	switch {
	case strings.HasPrefix(state.Name, "ExtensionInput-"):
		return "", "ShortcutInput"
	case strings.HasPrefix(state.Name, "ActionOutput-"):
		binding := "let"
		if legacy {
			binding = "const"
		}
		return binding + " JournalFixtureOutput=getVariable(ShortcutInput)\n", "JournalFixtureOutput"
	case strings.HasPrefix(state.Name, "Variable-"):
		if legacy {
			return "@JournalFixtureValue=getVariable(ShortcutInput)\n", "@JournalFixtureValue"
		}
		return "var JournalFixtureValue=getVariable(ShortcutInput)\n", "JournalFixtureValue"
	default:
		// Use the original Notes authoring route for strings; preserve literal <&>.
		if text, ok := state.Input.(string); ok {
			return "", strconv.Quote(text)
		}
		raw, err := json.Marshal(state.Input)
		if err != nil {
			t.Fatal(err)
		}
		return "", string(raw)
	}
}

func TestAppleJournalNativeValuesAndGraphs(t *testing.T) {
	for _, spec := range appleJournalTestSpecs {
		native, _ := appleJournalTestOriginal(t, spec)
		for _, field := range native.Parameters {
			for _, state := range field.States {
				if !state.Constructed || !state.NativeValid {
					continue // Original refusals are required by TestAppleJournalOriginalEvidence.
				}
				for _, legacy := range []bool{true, false} {
					t.Run(fmt.Sprintf("%s/%s/%s/legacy_%t", spec.name, field.Key, state.Name, legacy), func(t *testing.T) {
						prelude, expression := appleJournalTestExpression(t, state, legacy)
						root, err := compileHybridSource(prelude+appleJournalTestCall(t, spec, field.Key, expression, false), legacy)
						if err != nil {
							t.Fatal(err)
						}
						verify := func(graph map[string]any) int {
							index, params := appleMapsTestAction(t, graph, spec.identifier)
							if !reflect.DeepEqual(params["AppIntentDescriptor"], native.Descriptor) {
								t.Fatal("native descriptor changed", params)
							}
							if uuid, ok := params["UUID"].(string); !ok || uuid == "" {
								t.Fatal("missing original instance UUID")
							}
							expectedCount := 3
							if spec.intent == "CreateEntryIntent" && field.Key != "message" {
								expectedCount++
							}
							if len(params) != expectedCount {
								t.Fatal("omitted parameters or defaults were injected", params)
							}
							expected := state.Serialized
							if originalMap, ok := expected.(map[string]any); ok {
								expected = clonePlistMapDeep(originalMap)
							}
							if strings.HasPrefix(state.Name, "ActionOutput-") {
								text := strings.HasSuffix(state.Name, "-text")
								body := appleMapsTestReferenceBody(t, params[field.Key], text)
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
									t.Fatal("native reference does not resolve to its original earlier producer", body)
								}
								appleMapsTestReferenceBody(t, expected, text)["OutputUUID"] = body["OutputUUID"]
							}
							if !reflect.DeepEqual(params[field.Key], expected) {
								t.Fatal("wire value differs from the exact native state and graph-bound UUID", params[field.Key], expected)
							}
							return index
						}
						verify(root)
						if legacy {
							for _, out := range p15NativeImportRoundTrip(t, "journal-"+spec.name+"-"+field.Key+"-"+state.Name, root, plist.XMLFormat, plist.BinaryFormat) {
								index := verify(out.compiled)
								if out.fidelity == "hybrid" && (out.plan == nil || out.plan.Decisions[index].Classification != "NATURAL_VERIFIED" ||
									!strings.Contains(out.source, spec.name+"(")) {
									t.Fatal("qualified Journal value lost natural import", out.plan)
								}
							}
						}
					})
				}
			}
		}
	}
}

func TestAppleJournalDefaultsAndNamedArguments(t *testing.T) {
	create := appleJournalTestSpecs[0]
	for _, legacy := range []bool{true, false} {
		for _, tc := range []struct{ name, source string }{
			{"minimal", "createJournalEntry(\"Journal fixture\")\n"},
			{"explicitNilDefaults", "createJournalEntry(\"Journal fixture\",nil,nil,nil,nil,nil,nil,nil)\n"},
		} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				root, err := compileHybridSource(tc.source, legacy)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, root, create.identifier)
				if len(params) != 3 || params["message"] != "Journal fixture" {
					t.Fatal("optional fields or the native empty default were injected", params)
				}
			})
		}
		for _, open := range []bool{false, true} {
			t.Run(fmt.Sprintf("registeredUIBoolean_%t/legacy_%t", open, legacy), func(t *testing.T) {
				root, err := compileHybridSource(appleJournalTestCall(t, create, "OpenWhenRun", strconv.FormatBool(open), false), legacy)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, root, create.identifier)
				if len(params) != 4 || params["OpenWhenRun"] != open {
					t.Fatal("separate original UI Boolean did not retain its exact presence/value", params)
				}
			})
		}
	}
	for _, spec := range appleJournalTestSpecs {
		native, _ := appleJournalTestOriginal(t, spec)
		for _, field := range native.Parameters {
			for _, state := range field.States {
				if state.Name != "ExtensionInput-text" && state.Name != "ExtensionInput-attachment" {
					continue
				}
				if !state.Constructed || !state.NativeValid {
					continue
				}
				t.Run(spec.name+"/named/"+field.Key, func(t *testing.T) {
					root, err := compileHybridSource(appleJournalTestCall(t, spec, field.Key, "ShortcutInput", true), false)
					if err != nil {
						t.Fatal(err)
					}
					_, params := appleMapsTestAction(t, root, spec.identifier)
					if !reflect.DeepEqual(params[field.Key], state.Serialized) {
						t.Fatal("named source bypassed the native carrier", params[field.Key], state.Serialized)
					}
				})
			}
		}
	}
}

func TestAppleJournalInvalidArguments(t *testing.T) {
	for _, spec := range appleJournalTestSpecs {
		for _, legacy := range []bool{true, false} {
			mode := string(MobileCompileModeV2)
			if legacy {
				mode = string(MobileCompileModeLegacy)
			}
			_, original := appleJournalTestOriginal(t, spec)
			cases := []struct{ name, key, expr string }{
				{"missingRequired", "", ""},
				{"nilRequired", original.Parameters[0].Name, "nil"},
				{"askRequired", original.Parameters[0].Name, "Ask"},
			}
			if spec.intent == "CreateEntryIntent" {
				for _, key := range []string{"mediaItems", "location"} {
					for _, tc := range []struct{ name, expr string }{
						{"text", "\"fabricated native value\""}, {"emptyText", "\"\""}, {"number", "7"}, {"boolean", "true"},
						{"dictionary", "{}"}, {"fabricatedArray", "[\"fake\"]"}, {"Ask", "Ask"}, {"Clipboard", "Clipboard"}, {"CurrentDate", "CurrentDate"},
					} {
						cases = append(cases, struct{ name, key, expr string }{key + "/" + tc.name, key, tc.expr})
					}
				}
				cases = append(cases,
					struct{ name, key, expr string }{"location/emptyArray", "location", "[]"},
					struct{ name, key, expr string }{"date/directAttachmentDictionary", "entryDate", "{\"WFSerializationType\":\"WFTextTokenAttachment\",\"Value\":{\"Type\":\"ExtensionInput\"}}"},
				)
			}
			for _, tc := range cases {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, tc.name, legacy), func(t *testing.T) {
					input := appleJournalTestCall(t, spec, tc.key, tc.expr, false)
					result := compileForMobileMode(input, "Journal invalid argument", mode, false)
					if result.OK || result.Error == "" || result.Mode != mode || result.PlistBase64 != "" || result.SignedBase64 != "" {
						t.Fatalf("unqualified Journal value emitted an artifact: %s\n%+v", input, result)
					}
				})
			}
			if !legacy && spec.intent == "CreateEntryIntent" {
				t.Run("named/location/fabricated", func(t *testing.T) {
					result := compileForMobileMode(appleJournalTestCall(t, spec, "location", "\"fabricated\"", true), "Journal named invalid", mode, false)
					if result.OK || result.Error == "" || result.PlistBase64 != "" || result.SignedBase64 != "" {
						t.Fatal("named input bypassed the native reference guard", result)
					}
				})
			}
		}
	}
}

func TestAppleJournalAvailabilityBoundaries(t *testing.T) {
	for _, spec := range appleJournalTestSpecs {
		_, original := appleJournalTestOriginal(t, spec)
		for _, tc := range []struct {
			target, minimum string
			accepted        bool
		}{
			{"ios", "17.9", false}, {"ios", "18.0", true},
			{"macos", "25.9", false}, {"macos", "26.0", true},
			{"watchos", "27", false}, {"tvos", "27", false}, {"visionos", "27", false},
		} {
			t.Run(spec.name+"/"+tc.target+"/"+tc.minimum, func(t *testing.T) {
				input := "shortcut \"Journal target\" {\ntarget: " + strconv.Quote(tc.target) + "\nminVersion: " + strconv.Quote(tc.minimum) + "\n}\n" +
					appleJournalTestCall(t, spec, original.Parameters[0].Name, strconv.Quote("Journal fixture"), false)
				result := compileForMobileMode(input, "Journal target", string(MobileCompileModeV2), false)
				if result.OK != tc.accepted || (!tc.accepted && (result.Error == "" || result.PlistBase64 != "" || result.SignedBase64 != "")) {
					t.Fatalf("original API availability boundary changed: %+v\n%s", result, input)
				}
			})
		}
	}
}

func TestAppleJournalUnknownMetadataRoundTrip(t *testing.T) {
	for _, spec := range appleJournalTestSpecs {
		_, original := appleJournalTestOriginal(t, spec)
		for _, extension := range []string{"descriptor", "parameter"} {
			t.Run(spec.name+"/"+extension, func(t *testing.T) {
				root, err := compileHybridSource(appleJournalTestCall(t, spec, original.Parameters[0].Name, strconv.Quote("Journal fixture"), false), true)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, root, spec.identifier)
				if extension == "descriptor" {
					params["AppIntentDescriptor"].(map[string]any)["FutureDescriptorField"] = "retained"
				} else {
					params["FutureNativeParameter"] = map[string]any{"value": "retained", "enabled": true}
				}
				for _, out := range p15NativeImportRoundTrip(t, "journal-unknown-"+spec.name+"-"+extension, root, plist.XMLFormat, plist.BinaryFormat) {
					index, restored := appleMapsTestAction(t, out.compiled, spec.identifier)
					if !plistValuesStrictlyEqual(params, restored) {
						t.Fatal("unknown Journal data was dropped", params, restored)
					}
					if out.fidelity == "hybrid" && (out.plan == nil || out.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
						t.Fatal("unmodeled metadata received natural-import credit", out.plan)
					}
				}
			})
		}
	}
}
