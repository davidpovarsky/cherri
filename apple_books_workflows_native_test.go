package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

type appleBooksTestSpec struct{ name, intent, identifier string }

var appleBooksTestSpecs = []appleBooksTestSpec{
	{"setAudiobookSleepTimer", "AudiobookSleepTimerIntent", "com.apple.iBooksX.AudiobookSleepTimerIntent"},
	{"changeBookTextSize", "ChangeFontSizeIntent", "com.apple.iBooksX.ChangeFontSizeIntent"},
	{"openBookTableOfContents", "OpenTableOfContentsIntent", "com.apple.iBooksX.OpenTableOfContentsIntent"},
}
var appleBooksTestCache struct {
	once   sync.Once
	source struct {
		Actions map[string]appleNotesTestSourceAction
	}
	rawSource     map[string]any
	native        appleNotesTestNative
	rawNative     map[string]any
	registrations map[string]appleNotesTestRegistration
}

func appleBooksTestOriginal(t *testing.T, spec appleBooksTestSpec) (appleNotesTestNativeAction, appleNotesTestSourceAction) {
	t.Helper()
	appleBooksTestCache.once.Do(func() {
		raw := contentDeliveryPinned(t, "testdata/apple-books-workflows-native/installed-metadata.original.json", "497d75ae162f66196f65678b9b238b5d7ae08b8af9b85febe4c88a45ea040feb")
		for _, target := range []any{&appleBooksTestCache.source, &appleBooksTestCache.rawSource} {
			if err := json.Unmarshal(raw, target); err != nil {
				t.Fatal(err)
			}
		}
		raw = contentDeliveryPinned(t, "testdata/apple-books-workflows-native/native01.original.json", "40de9cab719bc7ecdc3455ff12981665656dd699c09f0a08561279c9f0405985")
		for _, target := range []any{&appleBooksTestCache.native, &appleBooksTestCache.rawNative} {
			if err := json.Unmarshal(raw, target); err != nil {
				t.Fatal(err)
			}
		}
		if err := json.Unmarshal(contentDeliveryPinned(t, "testdata/apple-books-workflows-native/registrations.original.json", "cf1d40cc9ac640bf9aa6df29f11e484d8e4029e59985922270f4b66958528f9a"), &appleBooksTestCache.registrations); err != nil {
			t.Fatal(err)
		}
	})
	n := appleBooksTestCache.native
	if len(appleBooksTestCache.source.Actions) != 3 || len(n.Actions) != 3 || len(appleBooksTestCache.registrations) != 3 ||
		n.Status != "OBSERVED" || n.DescriptorRequests != 3 || n.HelperRequests != 6 || n.StateAttempts != 26 ||
		n.ActionExecution != "NOT_RUN" || n.ProviderExecution != "NOT_RUN" || n.EntityOptionsQuery != "NOT_RUN" ||
		n.ShortcutRead != "NOT_RUN" || n.ShortcutsLaunch != "NOT_REQUESTED" {
		t.Fatal("original Books observation scope changed")
	}
	original, found := appleBooksTestCache.source.Actions[spec.intent]
	reg, registered := appleBooksTestCache.registrations[spec.identifier]
	if !found || original.Identifier != spec.intent || !original.IsDiscoverable || original.VisibilityMetadata["assistantOnly"] != false ||
		len(original.RequiredCapabilities) != 0 || original.OutputType != nil ||
		!registered || reg.Identifier != spec.identifier || reg.AppIntentIdentifier != spec.intent ||
		reg.Classification != "apple_link_runnable" || reg.Provider != "WFLinkActionProvider" || reg.Hidden || reg.Configuration || reg.Synthesized {
		t.Fatal("original public Books registration changed", spec)
	}
	for _, native := range n.Actions {
		if native.Identifier != spec.identifier {
			continue
		}
		want := map[string]any{"Name": "Books", "BundleIdentifier": "com.apple.iBooksX", "AppIntentIdentifier": spec.intent, "TeamIdentifier": "0000000000"}
		if native.DescriptorClass != "INAppIntentDescriptor" || !reflect.DeepEqual(native.Descriptor, want) ||
			!reflect.DeepEqual(native.AvailabilityAnnotations, original.AvailabilityAnnotations) || len(native.Parameters) != len(original.Parameters) {
			t.Fatal("native Books descriptor, field count or availability changed", spec)
		}
		return native, original
	}
	t.Fatal("missing original Books native action", spec)
	return appleNotesTestNativeAction{}, original
}

func TestAppleBooksOriginalEvidence(t *testing.T) {
	fields, valid, refused, refs, measurements, enumRefusals, quantityRefusals := 0, 0, 0, 0, 0, 0, 0
	helpers := map[string][3]string{
		"enum":        {"WFLinkActionEnumParameterDefinition", "WFLinkEnumerationParameter", "WFLinkEnumerationSubstitutableState"},
		"entity":      {"WFLinkActionDynamicOptionsParameterDefinition", "WFLinkDynamicOptionsEnumerationParameter", "WFLinkDynamicOptionSubstitutableState"},
		"measurement": {"WFLinkActionMeasurementParameterDefinition", "WFUnitQuantityFieldParameter", "WFQuantityParameterState"},
	}
	for _, spec := range appleBooksTestSpecs {
		native, original := appleBooksTestOriginal(t, spec)
		for i, field := range native.Parameters {
			fields++
			if field.Key != original.Parameters[i].Name || field.Optional != original.Parameters[i].IsOptional ||
				[3]string{field.HelperClass, field.ParameterClass, field.StateClass} != helpers[field.Profile] {
				t.Fatal("original Books field identity changed", field)
			}
			for _, state := range field.States {
				if !state.Constructed || state.Error != "" {
					t.Fatal("original constructed state lost or error relabeled", state)
				}
				if state.NativeValid {
					valid++
				} else {
					refused++
				}
				switch {
				case strings.HasPrefix(state.Name, "original-enum-"):
					if field.Profile != "enum" || state.NativeValid || !reflect.DeepEqual(state.Input, state.Serialized) {
						t.Fatal("original enum refusal changed", state)
					}
					enumRefusals++
				case strings.HasPrefix(state.Name, "native-minutes-"):
					if field.Profile != "measurement" || !state.NativeValid {
						t.Fatal("original Foundation measurement changed", state)
					}
					input := state.Input.(map[string]any)
					expected := map[string]any{"WFSerializationType": "WFQuantityFieldValue", "Value": map[string]any{"Magnitude": fmt.Sprint(input["magnitude"]), "Unit": "min"}}
					if input["unit"] != "min" || !reflect.DeepEqual(state.Serialized, expected) {
						t.Fatal("actual native quantity differs", state)
					}
					measurements++
				case field.Profile == "measurement":
					if state.NativeValid || !reflect.DeepEqual(state.Serialized, map[string]any{"WFSerializationType": "WFQuantityFieldValue", "Value": map[string]any{}}) {
						t.Fatal("whole duration attachment refusal changed", state)
					}
					quantityRefusals++
				default:
					if !state.NativeValid || !reflect.DeepEqual(state.Input, state.Serialized) {
						t.Fatal("native reference identity changed", state)
					}
					refs++
				}
			}
		}
	}
	if fields != 6 || valid != 18 || refused != 8 || refs != 15 || measurements != 3 || enumRefusals != 5 || quantityRefusals != 3 {
		t.Fatalf("original Books counts changed: %d/%d/%d/%d/%d/%d/%d", fields, valid, refused, refs, measurements, enumRefusals, quantityRefusals)
	}
	source := appleBooksTestCache.rawSource["actions"].(map[string]any)["AudiobookSleepTimerIntent"].(map[string]any)
	duration := source["parameters"].([]any)[1].(map[string]any)
	metadata := duration["typeSpecificMetadata"].([]any)
	foundNegative, foundUnit := false, false
	for i := 0; i < len(metadata); i += 2 {
		switch metadata[i] {
		case "LNValueTypeMetadataKeyMeasurementSupportsNegativeNumbers":
			foundNegative = metadata[i+1].(map[string]any)["int"].(map[string]any)["wrapper"] == float64(0)
		case "LNValueTypeMetadataKeyMeasurementDefaultUnitSymbol":
			foundUnit = metadata[i+1].(map[string]any)["string"].(map[string]any)["wrapper"] == "min"
		}
	}
	if !foundNegative || !foundUnit {
		t.Fatal("original negative-input policy or default unit changed")
	}
	// This witness must remain true even though authoring rejects -1 by the
	// installed declaration's policy; helper tolerance is not silently rewritten.
	native, _ := appleBooksTestOriginal(t, appleBooksTestSpecs[0])
	if native.Parameters[1].States[2].Name != "native-minutes--1" || !native.Parameters[1].States[2].NativeValid {
		t.Fatal("accepted native negative specimen was relabeled")
	}
}

func TestAppleBooksCatalogMetadata(t *testing.T) {
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range appleBooksTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			native, original := appleBooksTestOriginal(t, spec)
			current, exists := actions[spec.name]
			generated, registered := schema.DefaultRegistry().LookupAction(spec.name)
			entry, exported := catalog[spec.name]
			reg := appleBooksTestCache.registrations[spec.identifier]
			if !exists || current == nil || !registered || !exported || !current.builtin || !generated.Builtin || generated.Custom ||
				current.overrideIdentifier != native.Identifier || generated.AppleIdentifier != native.Identifier || entry.ShortcutIdentifier != native.Identifier ||
				entry.Category != "documents" || entry.Subcategory != "Books" || len(current.parameters) != len(reg.Parameters) ||
				len(generated.Parameters) != len(reg.Parameters) || len(entry.Parameters) != len(reg.Parameters) {
				t.Fatal("Books canonical/generated contract differs", spec)
			}
			for _, def := range []*actionDefinition{current, newAppleBooksWorkflowAction(spec.intent)} {
				if !reflect.DeepEqual(appIntentDescriptor(def.appIntent)["AppIntentDescriptor"], native.Descriptor) ||
					def.outputType != "" || def.minVersion != 0 || def.maxVersion != 0 || def.minVersionString != "" || def.macOnly || def.nonMacOnly || len(def.platformVersions) != 0 {
					t.Fatal("unobserved descriptor/output/API floor injected", spec)
				}
			}
			for i, field := range reg.Parameters {
				p, g, e := current.parameters[i], generated.Parameters[i], entry.Parameters[i]
				if field.Order != i || p.key != field.Key || g.WireKey != p.key || e.Key != p.key || p.ref || p.compileTimeMetadata || p.defaultValue != nil {
					t.Fatal("original Books key/order/default differs", field, p)
				}
				if p.key == "ShowWhenRun" {
					if spec.intent != "AudiobookSleepTimerIntent" || i != 2 || p.name != "show" || p.validType != Bool || !p.optional || p.literal || field.Kind != "bool" || len(native.Parameters) != 2 {
						t.Fatal("ToolKit-only UI field was conflated with a native helper", p)
					}
					continue
				}
				src := original.Parameters[i]
				if src.Name != p.key || src.IsOptional != p.optional || g.Optional != p.optional || e.Optional != p.optional {
					t.Fatal("native requiredness changed", src, p)
				}
				switch p.key {
				case "duration":
					if p.validType != Quantity || !p.qty || !p.literal || !g.Literal || g.RawType != "qty" || !reflect.DeepEqual(g.AcceptedForms, []string{"literal"}) ||
						!reflect.DeepEqual(e.EnumValues, []string{"min"}) {
						t.Fatal("literal quantity declaration lost its exact capability", p, g, e)
					}
				case "option", "changeOperation":
					if p.validType != String || p.literal || p.enum == "" {
						t.Fatal("enum scalar type or reference capability changed", p)
					}
					var expected []string
					for _, value := range field.Type["cases"].([]any) {
						expected = append(expected, value.(map[string]any)["id"].(string))
					}
					actual := append([]string(nil), getEnum(p.enum)...)
					sort.Strings(expected)
					sort.Strings(actual)
					if !reflect.DeepEqual(actual, expected) {
						t.Fatal("enum IDs differ from original registry", actual, expected)
					}
				default:
					if p.validType != Variable || p.literal {
						t.Fatal("opaque Books entity became a literal", p)
					}
				}
			}
		})
	}
}

// Keep ordered requiredness from original declarations and the separately
// registered UI field. The fixture supplies only the observed input reference.
func appleBooksTestCall(t *testing.T, spec appleBooksTestSpec, key, expr string, named bool) string {
	t.Helper()
	_, original := appleBooksTestOriginal(t, spec)
	reg := appleBooksTestCache.registrations[spec.identifier]
	required := map[string]bool{}
	for _, p := range original.Parameters {
		required[p.Name] = !p.IsOptional
	}
	last := -1
	for i, p := range reg.Parameters {
		if required[p.Key] || p.Key == key {
			last = i
		}
	}
	if key != "" && last < 0 {
		t.Fatal("unknown original Books key", key)
	}
	args := make([]string, last+1)
	var parts []string
	for i := 0; i <= last; i++ {
		p := reg.Parameters[i]
		value := "nil"
		if required[p.Key] {
			value = "ShortcutInput"
		}
		if p.Key == key {
			value = expr
		}
		args[i] = value
		if named && (required[p.Key] || p.Key == key) {
			label := p.Key
			if label == "ShowWhenRun" {
				label = "show"
			}
			if spec.intent == "OpenTableOfContentsIntent" && label == "target" {
				label = "book"
			}
			parts = append(parts, label+": "+value)
		}
	}
	if named {
		return spec.name + "(" + strings.Join(parts, ", ") + ")\n"
	}
	return spec.name + "(" + strings.Join(args, ", ") + ")\n"
}

func appleBooksTestExpression(t *testing.T, state appleNotesTestState, legacy bool) (string, string) {
	t.Helper()
	if strings.HasPrefix(state.Name, "native-minutes-") {
		input := state.Input.(map[string]any)
		return "", fmt.Sprintf("qty(%v, %q)", input["magnitude"], input["unit"])
	}
	return appleJournalTestExpression(t, state, legacy)
}

func TestAppleBooksNativeValuesAndGraphs(t *testing.T) {
	for _, spec := range appleBooksTestSpecs {
		native, original := appleBooksTestOriginal(t, spec)
		for _, field := range native.Parameters {
			for _, state := range field.States {
				if field.Profile == "measurement" && (!strings.HasPrefix(state.Name, "native-minutes-") || state.Name == "native-minutes--1") {
					continue
				}
				// Original enum literals retain exact source IDs/serialization;
				// their five native validation refusals remain in the separate ledger.
				for _, legacy := range []bool{true, false} {
					t.Run(fmt.Sprintf("%s/%s/%s/legacy_%t", spec.name, field.Key, state.Name, legacy), func(t *testing.T) {
						prelude, expr := appleBooksTestExpression(t, state, legacy)
						graph, err := compileHybridSource(prelude+appleBooksTestCall(t, spec, field.Key, expr, false), legacy)
						if err != nil {
							t.Fatal(err)
						}
						verify := func(root map[string]any) int {
							index, params := appleMapsTestAction(t, root, spec.identifier)
							expectedKeys := map[string]bool{"AppIntentDescriptor": true, "UUID": true, field.Key: true}
							for _, p := range original.Parameters {
								if !p.IsOptional {
									expectedKeys[p.Name] = true
								}
							}
							if len(params) != len(expectedKeys) || !reflect.DeepEqual(params["AppIntentDescriptor"], native.Descriptor) {
								t.Fatal("descriptor or omission changed", params)
							}
							for key := range expectedKeys {
								if _, ok := params[key]; !ok {
									t.Fatal("missing original key", key)
								}
							}
							if uuid, ok := params["UUID"].(string); !ok || uuid == "" {
								t.Fatal("missing instance UUID")
							}
							for _, p := range original.Parameters {
								if !p.IsOptional && p.Name != field.Key && !reflect.DeepEqual(params[p.Name], map[string]any{"Value": map[string]any{"Type": "ExtensionInput"}, "WFSerializationType": "WFTextTokenAttachment"}) {
									t.Fatal("required context reference changed", p.Name, params[p.Name])
								}
							}
							expected := state.Serialized
							if m, ok := expected.(map[string]any); ok {
								expected = clonePlistMapDeep(m)
							}
							if strings.HasPrefix(state.Name, "ActionOutput-") {
								body := appleMapsTestReferenceBody(t, params[field.Key], false)
								found := false
								for _, row := range root["WFWorkflowActions"].([]any)[:index] {
									a := row.(map[string]any)
									producer, _ := a["WFWorkflowActionParameters"].(map[string]any)
									if uuid, ok := body["OutputUUID"].(string); ok && uuid != "" && producer["UUID"] == uuid && a["WFWorkflowActionIdentifier"] == "is.workflow.actions.getvariable" {
										found = true
									}
								}
								if !found {
									t.Fatal("reference does not resolve to its earlier producer", body)
								}
								appleMapsTestReferenceBody(t, expected, false)["OutputUUID"] = body["OutputUUID"]
							}
							if !reflect.DeepEqual(params[field.Key], expected) {
								t.Fatal("wire value differs from original native state", params[field.Key], expected)
							}
							return index
						}
						verify(graph)
						if legacy {
							for _, out := range p15NativeImportRoundTrip(t, "books-"+spec.name+"-"+field.Key+"-"+state.Name, graph, plist.XMLFormat, plist.BinaryFormat) {
								index := verify(out.compiled)
								if out.fidelity == "hybrid" && (out.plan == nil || out.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(out.source, spec.name+"(")) {
									t.Fatal("qualified Books shape lost natural import", out.plan)
								}
							}
						}
					})
				}
			}
		}
	}
}

func TestAppleBooksDefaultsAndNamedArguments(t *testing.T) {
	for _, spec := range appleBooksTestSpecs {
		native, original := appleBooksTestOriginal(t, spec)
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/minimal/legacy_%t", spec.name, legacy), func(t *testing.T) {
				graph, err := compileHybridSource(appleBooksTestCall(t, spec, "", "", false), legacy)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, graph, spec.identifier)
				expected := 2
				for _, p := range original.Parameters {
					if !p.IsOptional {
						expected++
					}
				}
				if len(params) != expected {
					t.Fatal("optional fields/defaults were injected", params)
				}
			})
		}
		for _, field := range native.Parameters {
			var selected *appleNotesTestState
			for i := range field.States {
				if field.States[i].Name == "ExtensionInput-attachment" && field.States[i].NativeValid {
					selected = &field.States[i]
				}
			}
			expr := "ShortcutInput"
			if field.Key == "duration" {
				expr = "qty(unit: \"min\", value: 15)"
				selected = &field.States[1]
			}
			if selected == nil {
				continue
			}
			t.Run(spec.name+"/named/"+field.Key, func(t *testing.T) {
				graph, err := compileHybridSource(appleBooksTestCall(t, spec, field.Key, expr, true), false)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, graph, spec.identifier)
				if !reflect.DeepEqual(params[field.Key], selected.Serialized) {
					t.Fatal("named argument changed native value", params[field.Key], selected.Serialized)
				}
			})
		}
	}
	for _, legacy := range []bool{true, false} {
		for _, show := range []bool{false, true} {
			t.Run(fmt.Sprintf("ToolKitShowWhenRun/%t/legacy_%t", show, legacy), func(t *testing.T) {
				graph, err := compileHybridSource(appleBooksTestCall(t, appleBooksTestSpecs[0], "ShowWhenRun", strconv.FormatBool(show), false), legacy)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, graph, appleBooksTestSpecs[0].identifier)
				if len(params) != 4 || params["ShowWhenRun"] != show {
					t.Fatal("separate UI Boolean presence changed", params)
				}
			})
		}
	}
}

func TestAppleBooksInvalidArguments(t *testing.T) {
	for _, spec := range appleBooksTestSpecs {
		_, original := appleBooksTestOriginal(t, spec)
		for _, legacy := range []bool{true, false} {
			mode := string(MobileCompileModeV2)
			if legacy {
				mode = string(MobileCompileModeLegacy)
			}
			cases := []struct{ name, key, expr string }{{"missingRequired", "", ""}}
			for _, field := range original.Parameters {
				if !field.IsOptional {
					cases = append(cases, struct{ name, key, expr string }{field.Name + "/nil", field.Name, "nil"})
				}
				for _, tc := range []struct{ name, expr string }{{"Ask", "Ask"}, {"Clipboard", "Clipboard"}, {"CurrentDate", "CurrentDate"}} {
					cases = append(cases, struct{ name, key, expr string }{field.Name + "/" + tc.name, field.Name, tc.expr})
				}
				if field.Name == "target" || field.Name == "book" {
					for _, expr := range []string{"\"fabricated\"", "7", "true", "{}", "[]", "[\"fake\"]"} {
						cases = append(cases, struct{ name, key, expr string }{field.Name + "/" + expr, field.Name, expr})
					}
				}
				if field.Name == "option" || field.Name == "changeOperation" {
					for _, expr := range []string{"\"invalid-original-case\"", "7", "true", "{}", "[]"} {
						cases = append(cases, struct{ name, key, expr string }{field.Name + "/" + expr, field.Name, expr})
					}
				}
			}
			for _, tc := range cases {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, tc.name, legacy), func(t *testing.T) {
					input := spec.name + "()\n"
					if tc.key != "" {
						input = appleBooksTestCall(t, spec, tc.key, tc.expr, false)
					}
					got := compileForMobileMode(input, "Books invalid argument", mode, false)
					if got.OK || got.Error == "" || got.Mode != mode || got.PlistBase64 != "" || got.SignedBase64 != "" {
						t.Fatalf("unqualified value emitted a workflow: %s\n%+v", input, got)
					}
				})
			}
		}
	}
}

func TestAppleBooksLiteralQuantityContract(t *testing.T) {
	spec := appleBooksTestSpecs[0]
	for _, legacy := range []bool{true, false} {
		mode := string(MobileCompileModeV2)
		if legacy {
			mode = string(MobileCompileModeLegacy)
		}
		for _, tc := range []struct{ name, prelude, expr string }{
			{"negative", "", "qty(-1,\"min\")"},
			{"otherUnit", "", "qty(15,\"sec\")"},
			{"wholeReference", "", "ShortcutInput"},
			{"nestedReference", "", "qty(ShortcutInput,\"min\")"},
			{"rawDictionary", "", "{\"WFSerializationType\":\"WFQuantityFieldValue\",\"Value\":{\"Magnitude\":\"15\",\"Unit\":\"min\"}}"},
			{"number", "", "15"}, {"text", "", "\"15\""}, {"Ask", "", "Ask"},
		} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				got := compileForMobileMode(tc.prelude+appleBooksTestCall(t, spec, "duration", tc.expr, false), "Books quantity boundary", mode, false)
				if got.OK || got.Error == "" || got.PlistBase64 != "" || got.SignedBase64 != "" {
					t.Fatal("unqualified duration emitted a workflow", got)
				}
			})
		}
		binding := "let"
		if legacy {
			binding = "const"
		}
		for _, tc := range []struct{ name, prelude, expr string }{
			{"boundMagnitude", binding + " durationMagnitude=15\n", "qty(durationMagnitude,\"min\")"},
			{"boundQuantity", binding + " boundDuration=qty(15,\"min\")\n", "boundDuration"},
		} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				got := compileForMobileMode(tc.prelude+appleBooksTestCall(t, spec, "duration", tc.expr, false), "Books quantity binding boundary", mode, false)
				if got.OK || got.Error == "" || got.PlistBase64 != "" || got.SignedBase64 != "" {
					t.Fatal("binding gained literal duration eligibility", got)
				}
			})
		}
	}
}

func TestAppleBooksUnknownMetadataRoundTrip(t *testing.T) {
	for _, spec := range appleBooksTestSpecs {
		for _, extension := range []string{"descriptor", "parameter", "unsupportedQuantity"} {
			if extension == "unsupportedQuantity" && spec.intent != "AudiobookSleepTimerIntent" {
				continue
			}
			t.Run(spec.name+"/"+extension, func(t *testing.T) {
				graph, err := compileHybridSource(appleBooksTestCall(t, spec, "", "", false), true)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, graph, spec.identifier)
				switch extension {
				case "descriptor":
					params["AppIntentDescriptor"].(map[string]any)["FutureDescriptorField"] = "retained"
				case "parameter":
					params["FutureNativeParameter"] = map[string]any{"value": "retained", "enabled": true}
				case "unsupportedQuantity":
					params["duration"] = map[string]any{"WFSerializationType": "WFQuantityFieldValue", "Value": map[string]any{"Magnitude": "-1", "Unit": "min"}}
				}
				for _, out := range p15NativeImportRoundTrip(t, "books-unknown-"+spec.name+"-"+extension, graph, plist.XMLFormat, plist.BinaryFormat) {
					index, restored := appleMapsTestAction(t, out.compiled, spec.identifier)
					if !plistValuesStrictlyEqual(params, restored) {
						t.Fatal("unknown native Books data was lost", params, restored)
					}
					if out.fidelity == "hybrid" && (out.plan == nil || out.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
						t.Fatal("unsupported source form received natural-import credit", out.plan)
					}
				}
			})
		}
	}
}
