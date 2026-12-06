package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

type applePreviewTestSpec struct{ name, intent string }
type applePreviewTestSourceField struct {
	Name       string
	IsOptional bool
	ValueType  map[string]any
}
type applePreviewTestSourceAction struct {
	Identifier           string
	IsDiscoverable       bool
	RequiredCapabilities []any
	OutputType           any
	Parameters           []applePreviewTestSourceField
}
type applePreviewTestSource struct {
	Actions map[string]applePreviewTestSourceAction
	Enums   []struct {
		Identifier string
		Cases      []struct{ Identifier string }
	}
}
type applePreviewTestState struct {
	Name, Route              string
	Input, Serialized        any
	Constructed, NativeValid bool
	Error                    string
}
type applePreviewTestNativeField struct {
	Key, Profile, HelperClass, ParameterClass, StateClass string
	Optional                                              bool
	States                                                []applePreviewTestState
}
type applePreviewTestNativeAction struct {
	Identifier, DescriptorClass string
	Descriptor                  map[string]any
	Parameters                  []applePreviewTestNativeField
}
type applePreviewTestNative struct {
	Status                                            string
	DescriptorRequests, HelperRequests, StateAttempts int
	ActionExecution, EntityOptionsQuery, DocumentRead string
	Actions                                           []applePreviewTestNativeAction
}

var applePreviewTestSpecs = []applePreviewTestSpec{
	{"autoEnhancePreviewDocuments", "AutoEnhanceIntent"},
	{"bookmarkPreviewPages", "BookmarkIntent"},
	{"closePreviewDocuments", "CloseIntent"},
	{"deletePreviewPages", "DeletePageIntent"},
	{"exportPreviewDocuments", "ExportIntent"},
	{"flipPreviewDocuments", "FlipIntent"},
	{"getPreviewPages", "GetPagesIntent"},
	{"insertPreviewPages", "InsertPageIntent"},
	{"openPreviewDocuments", "OpenIntent"},
	{"removePreviewBackground", "RemoveBackgroundIntent"},
	{"resizePreviewDocuments", "ResizeIntent"},
	{"revealPreviewDocument", "RevealDocumentIntent"},
	{"revealPreviewPage", "RevealPageIntent"},
	{"rotatePreviewDocuments", "RotateIntent"},
	{"rotatePreviewPages", "RotatePageIntent"},
	{"savePreviewDocuments", "SaveIntent"},
	{"searchPreviewDocuments", "SearchIntent"},
}

func applePreviewTestOriginal(t *testing.T) (applePreviewTestSource, applePreviewTestNative) {
	t.Helper()
	var source applePreviewTestSource
	var native applePreviewTestNative
	var rawSource = contentDeliveryPinned(t, "testdata/apple-preview-workflows-native/extract.actionsdata.json", "7fd574921e8051deb2c0683c7c472e66e15492ceb61973f5c053f1fbb32c1e20")
	var rawNative = contentDeliveryPinned(t, "testdata/apple-preview-workflows-native/native01.json", "90d8dbd0475fe08658eef6de4e6df0ab69b0b984e8c5a4e85260567782573bff")
	if err := json.Unmarshal(rawSource, &source); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rawNative, &native); err != nil {
		t.Fatal(err)
	}
	if len(source.Actions) != 17 || len(native.Actions) != 17 || native.Status != "OBSERVED" ||
		native.DescriptorRequests != 17 || native.HelperRequests != 30 || native.StateAttempts != 149 ||
		native.ActionExecution != "NOT_RUN" || native.EntityOptionsQuery != "NOT_RUN" || native.DocumentRead != "NOT_RUN" {
		t.Fatal("original finite metadata scope changed")
	}
	return source, native
}

func applePreviewTestOriginalAction(t *testing.T, spec applePreviewTestSpec) (applePreviewTestNativeAction, applePreviewTestSourceAction) {
	t.Helper()
	var source, native = applePreviewTestOriginal(t)
	var original, found = source.Actions[spec.intent]
	if !found || original.Identifier != spec.intent || !original.IsDiscoverable || len(original.RequiredCapabilities) != 0 {
		t.Fatal("missing original eligible Preview declaration", spec)
	}
	for _, action := range native.Actions {
		if action.Identifier == "com.apple.Preview."+spec.intent {
			if action.DescriptorClass != "INAppIntentDescriptor" ||
				action.Descriptor["BundleIdentifier"] != "com.apple.Preview" ||
				action.Descriptor["AppIntentIdentifier"] != spec.intent {
				t.Fatal("original descriptor identity changed")
			}
			return action, original
		}
	}
	t.Fatal("missing original local descriptor", spec)
	return applePreviewTestNativeAction{}, original
}

func applePreviewTestProfile(t *testing.T, field applePreviewTestSourceField) string {
	t.Helper()
	if array, ok := field.ValueType["array"].(map[string]any); ok {
		var member = array["wrapper"].(map[string]any)["memberValueType"].(map[string]any)
		if _, ok := member["entity"]; ok {
			return "arrayEntity"
		}
		if _, ok := member["intents"]; ok {
			return "arrayFile"
		}
		if primitive, ok := member["primitive"].(map[string]any); ok && primitive["wrapper"].(map[string]any)["typeIdentifier"] == float64(0) {
			return "arrayText"
		}
	}
	if _, ok := field.ValueType["entity"]; ok {
		return "entity"
	}
	if file, ok := field.ValueType["intents"].(map[string]any); ok && file["wrapper"].(map[string]any)["typeIdentifier"] == float64(12) {
		return "file"
	}
	if enumeration, ok := field.ValueType["linkEnumeration"].(map[string]any); ok {
		switch enumeration["wrapper"].(map[string]any)["identifier"] {
		case "DocumentType":
			return "documentType"
		case "PageSelector":
			return "pageSelector"
		}
	}
	if primitive, ok := field.ValueType["primitive"].(map[string]any); ok {
		switch primitive["wrapper"].(map[string]any)["typeIdentifier"] {
		case float64(0):
			return "text"
		case float64(1):
			return "bool"
		case float64(7):
			return "number"
		}
	}
	t.Fatal("unobserved Preview type", field)
	return ""
}

func applePreviewTestStateFor(t *testing.T, action applePreviewTestNativeAction, key, name string) applePreviewTestState {
	t.Helper()
	for _, field := range action.Parameters {
		if field.Key != key {
			continue
		}
		for _, state := range field.States {
			if state.Name == name {
				if !state.Constructed || !state.NativeValid || state.Error != "" {
					t.Fatal("state is not qualified", key, name)
				}
				return state
			}
		}
	}
	t.Fatal("missing original native state", key, name)
	return applePreviewTestState{}
}

func applePreviewTestCall(t *testing.T, spec applePreviewTestSpec, legacy bool, values map[string]string) string {
	t.Helper()
	var _, source = applePreviewTestOriginalAction(t, spec)
	var last = -1
	for i, field := range source.Parameters {
		if _, ok := values[field.Name]; ok || !field.IsOptional {
			last = i
		}
	}
	var args []string
	for i, field := range source.Parameters {
		var value, present = values[field.Name]
		if !present && !field.IsOptional {
			value, present = "ShortcutInput", true
		}
		if legacy {
			if i > last {
				break
			}
			if !present {
				value = "nil"
			}
			args = append(args, value)
		} else if present {
			if i > 0 {
				value = field.Name + ": " + value
			}
			args = append(args, value)
		}
	}
	return spec.name + "(" + strings.Join(args, ", ") + ")"
}

func applePreviewTestExpected(t *testing.T, spec applePreviewTestSpec, overrides map[string]any) map[string]any {
	t.Helper()
	var native, source = applePreviewTestOriginalAction(t, spec)
	var want = map[string]any{"AppIntentDescriptor": native.Descriptor}
	for _, field := range source.Parameters {
		if field.IsOptional {
			continue
		}
		var stateName = "ExtensionInput-attachment"
		if applePreviewTestProfile(t, field) == "text" {
			stateName = "ExtensionInput-text"
		}
		want[field.Name] = applePreviewTestStateFor(t, native, field.Name, stateName).Serialized
	}
	for key, value := range overrides {
		if value == nil {
			delete(want, key)
		} else {
			want[key] = value
		}
	}
	return want
}

func applePreviewTestCompile(t *testing.T, spec applePreviewTestSpec, legacy bool, values map[string]string, wire map[string]any) map[string]any {
	t.Helper()
	var root, err = compileHybridSource(applePreviewTestCall(t, spec, legacy, values)+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.Preview." + spec.intent, explicit: applePreviewTestExpected(t, spec, wire)}, legacy); err != nil {
		t.Fatal(err)
	}
	return root
}

func applePreviewTestRoundTrip(t *testing.T, spec applePreviewTestSpec, root map[string]any, requireNatural bool) {
	t.Helper()
	for _, output := range p15NativeImportRoundTrip(t, "preview-"+spec.name, root, plist.XMLFormat, plist.BinaryFormat) {
		var index, _ = appleMapsTestAction(t, output.compiled, "com.apple.Preview."+spec.intent)
		if requireNatural && output.fidelity == "hybrid" && (output.plan == nil || output.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(output.source, spec.name+"(")) {
			t.Fatalf("qualified Preview action lost natural strict import: %+v\n%s", output.plan, output.source)
		}
	}
}

func TestApplePreviewWorkflowsOriginalEvidence(t *testing.T) {
	var source, native = applePreviewTestOriginal(t)
	var fields, attempts, valid, refused, normalized int
	for _, action := range native.Actions {
		var original = source.Actions[strings.TrimPrefix(action.Identifier, "com.apple.Preview.")]
		if len(action.Parameters) != len(original.Parameters) {
			t.Fatal("original parameter count changed")
		}
		for i, field := range action.Parameters {
			fields++
			if field.Key != original.Parameters[i].Name || field.Optional != original.Parameters[i].IsOptional {
				t.Fatal("native field identity changed")
			}
			for _, state := range field.States {
				attempts++
				if !state.Constructed || state.Error != "" {
					t.Fatal("native construction changed", state)
				}
				if state.NativeValid {
					valid++
					if !reflect.DeepEqual(state.Input, state.Serialized) {
						normalized++
					}
				} else {
					refused++
					if field.Profile != "enum" || !strings.HasPrefix(state.Name, "original-enum-") {
						t.Fatal("unrecorded native refusal", state)
					}
				}
			}
		}
	}
	if fields != 30 || attempts != 149 || valid != 137 || refused != 12 || normalized != 8 {
		t.Fatalf("original observations changed: fields=%d attempts=%d valid=%d refused=%d normalized=%d", fields, attempts, valid, refused, normalized)
	}
}

func TestApplePreviewWorkflowsCatalogMetadata(t *testing.T) {
	var entries, _ = p15CurrentCatalog(t)
	var catalog, err = p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	var reg = schema.DefaultRegistry()
	var source, _ = applePreviewTestOriginal(t)
	for _, spec := range applePreviewTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			var native, original = applePreviewTestOriginalAction(t, spec)
			var entry, found = catalog[spec.name]
			if !found {
				t.Fatal("missing canonical catalog action")
			}
			var current = actions[spec.name]
			if current == nil || current.appIdentifier+"."+current.identifier != native.Identifier || len(current.parameters) != len(original.Parameters) {
				t.Fatal("canonical declaration changed")
			}
			if (current.outputType != "") != (original.OutputType != nil) {
				t.Fatal("invented or missing native result")
			}
			if entry.ShortcutIdentifier != native.Identifier || entry.AppIntent == nil ||
				entry.AppIntent.Name != native.Descriptor["Name"] || entry.AppIntent.TeamIdentifier != native.Descriptor["TeamIdentifier"] ||
				entry.AppIntent.BundleIdentifier != "com.apple.Preview" || entry.AppIntent.AppIntentIdentifier != spec.intent ||
				entry.Category != "documents" || entry.Subcategory != "Preview" {
				t.Fatal("catalog identity differs from original descriptor")
			}
			var actionSchema, exists = reg.LookupAction(spec.name)
			if !exists || actionSchema.AppleIdentifier != native.Identifier || len(actionSchema.Parameters) != len(original.Parameters) {
				t.Fatal("generated schema mismatch")
			}
			for i, field := range original.Parameters {
				var parameter = current.parameters[i]
				if parameter.key != field.Name || parameter.optional != field.IsOptional || parameter.defaultValue != nil {
					t.Fatal("parameter identity/optionality/default changed", field.Name)
				}
				if enumeration, ok := field.ValueType["linkEnumeration"].(map[string]any); ok {
					var identifier = enumeration["wrapper"].(map[string]any)["identifier"].(string)
					var want []string
					for _, originalEnum := range source.Enums {
						if originalEnum.Identifier == identifier {
							for _, item := range originalEnum.Cases {
								want = append(want, item.Identifier)
							}
						}
					}
					if len(want) == 0 || !reflect.DeepEqual(getEnum(parameter.enum), want) {
						t.Fatal("original enum cases changed", identifier)
					}
				}
			}
		})
	}
}

func TestApplePreviewWorkflowsNamedAuthoring(t *testing.T) {
	for _, spec := range applePreviewTestSpecs {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", spec.name, legacy), func(t *testing.T) {
				var root = applePreviewTestCompile(t, spec, legacy, nil, nil)
				if legacy {
					applePreviewTestRoundTrip(t, spec, root, true)
				}
			})
		}
	}
}

// These are the 41 original accepted non-reference states. Numeric JSON
// captures preserve values but do not record NSNumber's private storage kind;
// explicit fractional-source syntax is used for the native Double dimensions.
func TestApplePreviewWorkflowsLiteralStates(t *testing.T) {
	var count int
	for _, spec := range applePreviewTestSpecs {
		var native, _ = applePreviewTestOriginalAction(t, spec)
		for _, field := range native.Parameters {
			for _, state := range field.States {
				if !state.NativeValid || strings.HasPrefix(state.Name, "ActionOutput-") || strings.HasPrefix(state.Name, "ExtensionInput-") || strings.HasPrefix(state.Name, "Variable-") {
					continue
				}
				count++
				var raw, err = json.Marshal(state.Input)
				if err != nil {
					t.Fatal(err)
				}
				var expression = string(raw)
				if text, ok := state.Input.(string); ok {
					expression = strconv.Quote(text)
				}
				if number, ok := state.Input.(float64); ok {
					expression = strconv.FormatFloat(number, 'f', 1, 64)
				}
				for _, legacy := range []bool{true, false} {
					t.Run(fmt.Sprintf("%s/%s/%s/legacy_%t", spec.name, field.Key, state.Name, legacy), func(t *testing.T) {
						var root = applePreviewTestCompile(t, spec, legacy, map[string]string{field.Key: expression}, map[string]any{field.Key: state.Serialized})
						if legacy {
							applePreviewTestRoundTrip(t, spec, root, true)
						}
					})
				}
			}
		}
	}
	if count != 41 {
		t.Fatalf("literal acceptance scope changed: %d", count)
	}
}

func TestApplePreviewWorkflowsAllReferenceKinds(t *testing.T) {
	for _, spec := range applePreviewTestSpecs {
		_, source := applePreviewTestOriginalAction(t, spec)
		if len(source.Parameters) == 0 {
			continue
		}
		for _, legacy := range []bool{true, false} {
			for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, kind, legacy), func(t *testing.T) {
					prelude, expression := "", "ShortcutInput"
					if kind == "ActionOutput" {
						prelude, expression = "let previewInput=getVariable(ShortcutInput)\n", "previewInput"
						if legacy {
							prelude = "const previewInput=getVariable(ShortcutInput)\n"
						}
					} else if kind == "Variable" {
						prelude, expression = "var previewInput=getVariable(ShortcutInput)\n", "previewInput"
						if legacy {
							prelude, expression = "@previewInput=getVariable(ShortcutInput)\n", "@previewInput"
						}
					}
					values := map[string]string{}
					for _, p := range source.Parameters {
						values[p.Name] = expression
					}
					root, err := compileHybridSource(prelude+applePreviewTestCall(t, spec, legacy, values)+"\n", legacy)
					if err != nil {
						t.Fatal(err)
					}
					verify := func(graph map[string]any) int {
						index, params := appleMapsTestAction(t, graph, "com.apple.Preview."+spec.intent)
						native, _ := applePreviewTestOriginalAction(t, spec)
						if !reflect.DeepEqual(params["AppIntentDescriptor"], native.Descriptor) {
							t.Fatal("native descriptor changed", params)
						}
						allowed := map[string]bool{"UUID": true, "AppIntentDescriptor": true}
						for _, p := range source.Parameters {
							allowed[p.Name] = true
							profile := applePreviewTestProfile(t, p)
							stateName := kind + "-attachment"
							if profile == "text" {
								stateName = kind + "-text"
							}
							applePreviewTestStateFor(t, native, p.Name, stateName)

							body := appleMapsTestReferenceBody(t, params[p.Name], profile == "text")
							if body["Type"] != kind {
								t.Fatal("native reference kind changed", p.Name, body)
							}
							if kind == "Variable" && body["VariableName"] != "previewInput" {
								t.Fatal("variable identity changed", body)
							}
							if kind == "ActionOutput" {
								found := false
								for _, row := range graph["WFWorkflowActions"].([]any)[:index] {
									action := row.(map[string]any)
									producer, _ := action["WFWorkflowActionParameters"].(map[string]any)
									if uuid, ok := body["OutputUUID"].(string); ok && uuid != "" && producer["UUID"] == uuid && action["WFWorkflowActionIdentifier"] == "is.workflow.actions.getvariable" {
										found = true
									}
								}
								if !found {
									t.Fatal("native reference has no actual earlier original producer", p.Name, body)
								}
							}
						}
						for key := range params {
							if !allowed[key] {
								t.Fatal("unexpected native parameter", key)
							}
						}
						return index
					}
					verify(root)
					// Every field/kind is checked in both compiler modes. One
					// native-input mode also receives the complete original
					// XML/binary x Legacy/V2 x hybrid/lossless import proof.
					if legacy {
						for _, o := range p15NativeImportRoundTrip(t, "preview-ref-"+spec.name+"-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
							index := verify(o.compiled)
							if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, spec.name+"(")) {
								t.Fatal("qualified reference graph lost natural import", o.plan)
							}
						}
					}
				})
			}
		}
	}
}

func TestApplePreviewWorkflowsOptionalOmission(t *testing.T) {
	var count int
	for _, spec := range applePreviewTestSpecs {
		var _, original = applePreviewTestOriginalAction(t, spec)
		for _, field := range original.Parameters {
			if !field.IsOptional {
				continue
			}
			count++
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, field.Name, legacy), func(t *testing.T) {
					var root = applePreviewTestCompile(t, spec, legacy, map[string]string{field.Name: "nil"}, map[string]any{field.Name: nil})
					if legacy {
						applePreviewTestRoundTrip(t, spec, root, true)
					}
				})
			}
		}
	}
	if count != 4 {
		t.Fatalf("original optionality changed: %d", count)
	}
}

func TestApplePreviewWorkflowsInvalidArguments(t *testing.T) {
	for _, spec := range applePreviewTestSpecs {
		var _, original = applePreviewTestOriginalAction(t, spec)
		for _, field := range original.Parameters {
			var profile = applePreviewTestProfile(t, field)
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, field.Name, legacy), func(t *testing.T) {
					var mode = string(MobileCompileModeV2)
					if legacy {
						mode = string(MobileCompileModeLegacy)
					}
					var badValues = []string{"Ask", "Clipboard", "CurrentDate"}
					if !field.IsOptional {
						badValues = append(badValues, "nil")
					}
					switch profile {
					case "entity", "file":
						badValues = append(badValues, strconv.Quote("not-a-native-entity"), "7", "true", "[]", "{}")
					case "arrayEntity", "arrayFile":
						badValues = append(badValues, strconv.Quote("not-a-native-array"), "7", "true", "[\"fabricated\"]", "{}")
					case "arrayText":
						badValues = append(badValues, strconv.Quote("1"), "7", "true", "[1]", "[{}]", "[[\"1\"]]", "{}")
					case "documentType", "pageSelector":
						badValues = append(badValues, strconv.Quote("futurePreviewOption"), "7", "true", "[]", "{}")
					case "bool":
						badValues = append(badValues, strconv.Quote("false"), "7", "[]", "{}")
					case "number":
						badValues = append(badValues, strconv.Quote("640"), "true", "[]", "{}")
					case "text":
						badValues = append(badValues, "7", "true", "[]", "{}")
					}
					for _, value := range badValues {
						var input = applePreviewTestCall(t, spec, legacy, map[string]string{field.Name: value}) + "\n"
						var result = compileForMobileMode(input, "Preview invalid argument", mode, false)
						if result.OK || result.Error == "" || result.Mode != mode || result.PlistBase64 != "" || result.SignedBase64 != "" {
							t.Fatalf("unqualified argument produced an artifact: %s\n%+v", input, result)
						}
					}
				})
			}
		}
	}
}

// The source case lists and native string serialization are observed facts.
// This test deliberately does not turn the 12 original native-validity
// refusals into successful native parameter validation.
func TestApplePreviewWorkflowsDeclaredEnumSerialization(t *testing.T) {
	var count int
	for _, spec := range applePreviewTestSpecs {
		var native, _ = applePreviewTestOriginalAction(t, spec)
		for _, field := range native.Parameters {
			if field.Profile != "enum" {
				continue
			}
			for _, state := range field.States {
				if !strings.HasPrefix(state.Name, "original-enum-") {
					continue
				}
				if !state.Constructed || state.NativeValid || state.Error != "" {
					t.Fatal("original incomplete-context refusal changed", state)
				}
				var value, ok = state.Input.(string)
				if !ok || state.Serialized != value {
					t.Fatal("original enum serialization changed")
				}
				count++
				for _, legacy := range []bool{true, false} {
					t.Run(fmt.Sprintf("%s/%s/%s/legacy_%t", spec.name, field.Key, value, legacy), func(t *testing.T) {
						var root = applePreviewTestCompile(t, spec, legacy, map[string]string{field.Key: strconv.Quote(value)}, map[string]any{field.Key: state.Serialized})
						if legacy {
							applePreviewTestRoundTrip(t, spec, root, true)
						}
					})
				}
			}
		}
	}
	if count != 12 {
		t.Fatalf("original enum source domain changed: %d", count)
	}
}

func TestApplePreviewWorkflowsOpaqueEnums(t *testing.T) {
	for _, spec := range applePreviewTestSpecs {
		var native, _ = applePreviewTestOriginalAction(t, spec)
		for _, field := range native.Parameters {
			if field.Profile != "enum" {
				continue
			}
			for _, variant := range []struct {
				name  string
				value any
			}{
				{"future-literal", "futurePreviewOption"},
				{"future-envelope", map[string]any{"identifier": "futurePreviewOption", "extra": true}},
			} {
				t.Run(spec.name+"/"+variant.name, func(t *testing.T) {
					var root = applePreviewTestCompile(t, spec, true, nil, nil)
					var _, params = appleMapsTestAction(t, root, "com.apple.Preview."+spec.intent)
					params[field.Key] = variant.value
					for _, output := range p15NativeImportRoundTrip(t, "preview-opaque-"+spec.name+"-"+variant.name, root, plist.XMLFormat, plist.BinaryFormat) {
						var index, _ = appleMapsTestAction(t, output.compiled, "com.apple.Preview."+spec.intent)
						if output.fidelity == "hybrid" && (output.plan == nil || output.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
							t.Fatal("unqualified future option became a known natural enum", output.plan)
						}
					}
				})
			}
		}
	}
}

// Reproduce the actual classic-decompiler CLI failure without changing the
// original strict import comparator. Compare every emitted Preview parameter,
// including the concrete integer/real kind; only its unreferenced UUID varies.
func TestApplePreviewWorkflowsSemanticDecompile(t *testing.T) {
	cases := []struct {
		name, call, intent string
	}{
		{"integral_reals", "resizePreviewDocuments(ShortcutInput, 640.0, 480.0)", "ResizeIntent"},
		{"fractional_reals", "resizePreviewDocuments(ShortcutInput, 640.5, -1.25)", "ResizeIntent"},
		{"integers", "resizePreviewDocuments(ShortcutInput, 640, 480)", "ResizeIntent"},
		{"zero_real", "resizePreviewDocuments(ShortcutInput, 0.0, nil)", "ResizeIntent"},
		{"singleton_page", "getPreviewPages(\"specific\", [\"1\"], ShortcutInput)", "GetPagesIntent"},
		{"empty_singleton_page", "getPreviewPages(\"specific\", [\"\"], ShortcutInput)", "GetPagesIntent"},
		{"multiple_pages", "getPreviewPages(\"specific\", [\"1\", \"3\"], ShortcutInput)", "GetPagesIntent"},
		{"empty_page_list", "getPreviewPages(\"specific\", [], ShortcutInput)", "GetPagesIntent"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(tc.call+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			_, expected := appleMapsTestAction(t, root, "com.apple.Preview."+tc.intent)
			data, err := plist.Marshal(root, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			input := filepath.Join(dir, "original.shortcut")
			if err := os.WriteFile(input, data, 0600); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"legacy", "v2"} {
				t.Run(mode, func(t *testing.T) {
					result, err := ExecuteImportPipeline(ImportOptions{InputPath: input, OutputPath: filepath.Join(dir, mode+".cherri"), Mode: mode, Fidelity: "semantic"})
					if err != nil {
						t.Fatal(err)
					}
					back, err := compileHybridSource(result.FinalSource, mode == "legacy")
					if err != nil {
						t.Fatalf("%v\n%s", err, result.FinalSource)
					}
					_, actual := appleMapsTestAction(t, back, "com.apple.Preview."+tc.intent)
					expected = clonePlistMapDeep(expected)
					actual = clonePlistMapDeep(actual)
					delete(expected, "UUID")
					delete(actual, "UUID")
					if !reflect.DeepEqual(expected, actual) {
						t.Fatalf("semantic decompiler changed typed Preview parameters\nexpected=%#v\nactual=%#v\n%s", expected, actual, result.FinalSource)
					}
				})
			}
		})
	}
}
