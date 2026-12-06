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

type appleFreeformTestSpec struct{ name, intent string }
type appleFreeformTestSourceField struct {
	Name       string
	IsOptional bool
	ValueType  map[string]any
}
type appleFreeformTestSourceAction struct {
	Identifier              string
	IsDiscoverable          bool
	RequiredCapabilities    []any
	AvailabilityAnnotations map[string]map[string]any
	VisibilityMetadata      map[string]any
	DeprecationMetadata     map[string]any
	OutputType              any
	Parameters              []appleFreeformTestSourceField
}
type appleFreeformTestSource struct {
	Actions map[string]appleFreeformTestSourceAction
	Enums   []struct {
		Identifier string
		Cases      []struct{ Identifier string }
	}
}
type appleFreeformTestState struct {
	Name, Route              string
	Input, Serialized        any
	Constructed, NativeValid bool
	Error                    string
}
type appleFreeformTestNativeField struct {
	Key, Profile, HelperClass, ParameterClass, StateClass string
	Optional                                              bool
	States                                                []appleFreeformTestState
}
type appleFreeformTestNativeAction struct {
	Identifier, DescriptorClass string
	Descriptor                  map[string]any
	Parameters                  []appleFreeformTestNativeField
}
type appleFreeformTestNative struct {
	Status                                                                                                 string
	DescriptorRequests, HelperRequests, StateAttempts                                                      int
	ActionExecution, EntityOptionsQuery, BoardRead, ProviderExecution, FeatureFlagMutation, FreeformLaunch string
	Actions                                                                                                []appleFreeformTestNativeAction
}

var appleFreeformTestSpecs = []appleFreeformTestSpec{
	{"addFreeformItem", "CRLAddItemToBoardIntent"},
	{"addFreeformStickyNote", "CRLAddStickyNoteToBoardIntent"},
	{"addFreeformText", "CRLAddTextToBoardIntent"},
	{"setFreeformDotGrid", "CRLChangeBoardCanvasGridIntent"},
	{"setFreeformObjectConnectors", "CRLChangeBoardObjectConnectorsIntent"},
	{"makeFreeformBoard", "CRLCreateBoardIntent"},
	{"deleteFreeformBoards", "CRLDeleteBoardIntent"},
	{"setFreeformFavorite", "CRLFavoriteBoardIntent_v2"},
	{"addFreeformFiles", "CRLInsertFilesToBoardIntent"},
	{"addFreeformPhotos", "CRLInsertPhotosToBoardIntent"},
	{"addFreeformShape", "CRLInsertShapeToBoardIntent"},
	{"addFreeformURL", "CRLInsertURLToBoardIntent"},
	{"openFreeformBoard", "CRLOpenBoardIntent"},
	{"updateFreeformBoard", "CRLUpdateBoardIntent"},
	{"makeFreeformBoardIOS", "CRLiOSCreateBoardIntent"},
	{"openFreeformBoardIOS", "CRLiOSOpenBoardIntent"},
}

func appleFreeformTestOriginal(t *testing.T) (appleFreeformTestSource, appleFreeformTestNative) {
	t.Helper()
	var source appleFreeformTestSource
	var native appleFreeformTestNative
	var rawSource = contentDeliveryPinned(t, "testdata/apple-freeform-workflows-native/extract.actionsdata.json", "c9e7c5ee7eb6b5a8b312a2e7233683ca0c2f0011b8727980865b0ef9b8dfe359")
	var rawNative = contentDeliveryPinned(t, "testdata/apple-freeform-workflows-native/native01.json", "7ba112dcc4858ba62473495d6f88d18015b0af302742fc5b87155eceb378ca0d")
	if err := json.Unmarshal(rawSource, &source); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rawNative, &native); err != nil {
		t.Fatal(err)
	}
	if len(source.Actions) != 24 || len(native.Actions) != 16 || native.Status != "OBSERVED" ||
		native.DescriptorRequests != 16 || native.HelperRequests != 30 || native.StateAttempts != 135 ||
		native.ActionExecution != "NOT_RUN" || native.EntityOptionsQuery != "NOT_RUN" ||
		native.BoardRead != "NOT_RUN" || native.ProviderExecution != "NOT_RUN" ||
		native.FeatureFlagMutation != "NOT_REQUESTED" || native.FreeformLaunch != "NOT_REQUESTED" {
		t.Fatal("original finite metadata scope changed")
	}
	return source, native
}

func appleFreeformTestOriginalAction(t *testing.T, spec appleFreeformTestSpec) (appleFreeformTestNativeAction, appleFreeformTestSourceAction) {
	t.Helper()
	var source, native = appleFreeformTestOriginal(t)
	var original, found = source.Actions[spec.intent]
	if !found || original.Identifier != spec.intent || !original.IsDiscoverable || original.VisibilityMetadata["assistantOnly"] != false {
		t.Fatal("missing original discoverable Freeform declaration", spec)
	}
	if strings.HasPrefix(spec.intent, "CRLiOS") {
		if len(original.RequiredCapabilities) != 0 ||
			original.AvailabilityAnnotations["LNPlatformNameIOS"]["introducedVersion"] != "17.0" ||
			original.AvailabilityAnnotations["LNPlatformNameMACOS"]["obsoletedVersion"] != "*" ||
			original.DeprecationMetadata == nil {
			t.Fatal("original iOS17/deprecated/macOS-obsolete boundary changed")
		}
	} else if !reflect.DeepEqual(original.RequiredCapabilities, []any{map[string]any{"domain": "FeatureFlag", "key": "Freeform/AppIntents", "value": true}}) {
		t.Fatal("original FeatureFlag requirement changed")
	}
	for _, action := range native.Actions {
		if action.Identifier == "com.apple.freeform."+spec.intent {
			if action.DescriptorClass != "INAppIntentDescriptor" ||
				action.Descriptor["BundleIdentifier"] != "com.apple.freeform" ||
				action.Descriptor["AppIntentIdentifier"] != spec.intent {
				t.Fatal("original descriptor identity changed")
			}
			return action, original
		}
	}
	t.Fatal("missing original local descriptor", spec)
	return appleFreeformTestNativeAction{}, original
}

func appleFreeformTestProfile(t *testing.T, field appleFreeformTestSourceField) string {
	t.Helper()
	if array, ok := field.ValueType["array"].(map[string]any); ok {
		var member = array["wrapper"].(map[string]any)["memberValueType"].(map[string]any)
		if _, ok := member["entity"]; ok {
			return "arrayEntity"
		}
		if file, ok := member["intents"].(map[string]any); ok && file["wrapper"].(map[string]any)["typeIdentifier"] == float64(12) {
			return "arrayFile"
		}
	}
	if _, ok := field.ValueType["entity"]; ok {
		return "entity"
	}
	if enumeration, ok := field.ValueType["linkEnumeration"].(map[string]any); ok {
		switch enumeration["wrapper"].(map[string]any)["identifier"] {
		case "CRLCanvasItemType":
			return "canvasItemType"
		case "CRLVisibilityOperation":
			return "visibilityOperation"
		case "CRLFavoriteOperation":
			return "favoriteOperation"
		case "CRLShapeTypeEnum":
			return "shapeType"
		}
	}
	if primitive, ok := field.ValueType["primitive"].(map[string]any); ok {
		switch primitive["wrapper"].(map[string]any)["typeIdentifier"] {
		case float64(0):
			return "text"
		case float64(11):
			return "url"
		case float64(12):
			return "richText"
		}
	}
	t.Fatal("unobserved Freeform type", field)
	return ""
}

func appleFreeformTestStateFor(t *testing.T, action appleFreeformTestNativeAction, key, name string) appleFreeformTestState {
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
	return appleFreeformTestState{}
}

func appleFreeformTestCall(t *testing.T, spec appleFreeformTestSpec, legacy bool, values map[string]string) string {
	t.Helper()
	var _, source = appleFreeformTestOriginalAction(t, spec)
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

func appleFreeformTestExpected(t *testing.T, spec appleFreeformTestSpec, overrides map[string]any) map[string]any {
	t.Helper()
	var native, source = appleFreeformTestOriginalAction(t, spec)
	var want = map[string]any{"AppIntentDescriptor": native.Descriptor}
	for _, field := range source.Parameters {
		if field.IsOptional {
			continue
		}
		var stateName = "ExtensionInput-attachment"
		if profile := appleFreeformTestProfile(t, field); profile == "text" || profile == "richText" || profile == "url" {
			stateName = "ExtensionInput-text"
		}
		want[field.Name] = appleFreeformTestStateFor(t, native, field.Name, stateName).Serialized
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

func appleFreeformTestCompile(t *testing.T, spec appleFreeformTestSpec, legacy bool, values map[string]string, wire map[string]any) map[string]any {
	t.Helper()
	var root, err = compileHybridSource(appleFreeformTestCall(t, spec, legacy, values)+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.freeform." + spec.intent, explicit: appleFreeformTestExpected(t, spec, wire)}, legacy); err != nil {
		t.Fatal(err)
	}
	return root
}

func appleFreeformTestRoundTrip(t *testing.T, spec appleFreeformTestSpec, root map[string]any, requireNatural bool) {
	t.Helper()
	for _, output := range p15NativeImportRoundTrip(t, "freeform-"+spec.name, root, plist.XMLFormat, plist.BinaryFormat) {
		var index, _ = appleMapsTestAction(t, output.compiled, "com.apple.freeform."+spec.intent)
		if requireNatural && output.fidelity == "hybrid" && (output.plan == nil || output.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(output.source, spec.name+"(")) {
			t.Fatalf("qualified Freeform action lost natural strict import: %+v\n%s", output.plan, output.source)
		}
	}
}

func TestAppleFreeformWorkflowsOriginalEvidence(t *testing.T) {
	var source, native = appleFreeformTestOriginal(t)
	var fields, attempts, valid, refused, normalized int
	for _, action := range native.Actions {
		var original = source.Actions[strings.TrimPrefix(action.Identifier, "com.apple.freeform.")]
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
	if fields != 30 || attempts != 135 || valid != 116 || refused != 19 || normalized != 6 {
		t.Fatalf("original observations changed: fields=%d attempts=%d valid=%d refused=%d normalized=%d", fields, attempts, valid, refused, normalized)
	}
}

func TestAppleFreeformWorkflowsCatalogMetadata(t *testing.T) {
	var entries, _ = p15CurrentCatalog(t)
	var catalog, err = p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	var reg = schema.DefaultRegistry()
	var source, _ = appleFreeformTestOriginal(t)
	for _, spec := range appleFreeformTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			var native, original = appleFreeformTestOriginalAction(t, spec)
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
				entry.AppIntent.BundleIdentifier != "com.apple.freeform" || entry.AppIntent.AppIntentIdentifier != spec.intent ||
				entry.Category != "productivity" || entry.Subcategory != "Freeform" {
				t.Fatal("catalog identity differs from original descriptor")
			}

			var iosLegacy = strings.HasPrefix(spec.intent, "CRLiOS")
			if entry.NonMacOnly != iosLegacy || current.nonMacOnly != iosLegacy {
				t.Fatal("original macOS exclusion changed")
			}
			if iosLegacy {
				var bounds = map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "17.0"}}
				if entry.MinVersion != 17 || !reflect.DeepEqual(entry.PlatformVersions, bounds) || !strings.Contains(entry.Description, "deprecated") {
					t.Fatal("original iOS17/deprecation metadata changed")
				}
			} else {
				if entry.MinVersion != 0 || len(entry.PlatformVersions) != 0 || !strings.Contains(entry.Description, "FeatureFlag Freeform/AppIntents=true") || !strings.Contains(entry.Description, "does not enable or prove") {
					t.Fatal("feature requirement lost or unavailable version invented")
				}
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

func TestAppleFreeformWorkflowsNamedAuthoring(t *testing.T) {
	for _, spec := range appleFreeformTestSpecs {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", spec.name, legacy), func(t *testing.T) {
				var root = appleFreeformTestCompile(t, spec, legacy, nil, nil)
				if legacy {
					appleFreeformTestRoundTrip(t, spec, root, true)
				}
			})
		}
	}
}

// These are the26 original accepted non-reference states, including six
// original Shape identifier/value envelopes. The19 static enum refusals are
// explicitly tested in the separate incomplete-context serialization group.
func TestAppleFreeformWorkflowsLiteralStates(t *testing.T) {
	var count int
	for _, spec := range appleFreeformTestSpecs {
		var native, _ = appleFreeformTestOriginalAction(t, spec)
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
						var root = appleFreeformTestCompile(t, spec, legacy, map[string]string{field.Key: expression}, map[string]any{field.Key: state.Serialized})
						if legacy {
							appleFreeformTestRoundTrip(t, spec, root, true)
						}
					})
				}
			}
		}
	}
	if count != 26 {
		t.Fatalf("literal acceptance scope changed: %d", count)
	}
}

func TestAppleFreeformWorkflowsAllReferenceKinds(t *testing.T) {
	for _, spec := range appleFreeformTestSpecs {
		_, source := appleFreeformTestOriginalAction(t, spec)
		if len(source.Parameters) == 0 {
			continue
		}
		for _, legacy := range []bool{true, false} {
			for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, kind, legacy), func(t *testing.T) {
					prelude, expression := "", "ShortcutInput"
					if kind == "ActionOutput" {
						prelude, expression = "let freeformInput=getVariable(ShortcutInput)\n", "freeformInput"
						if legacy {
							prelude = "const freeformInput=getVariable(ShortcutInput)\n"
						}
					} else if kind == "Variable" {
						prelude, expression = "var freeformInput=getVariable(ShortcutInput)\n", "freeformInput"
						if legacy {
							prelude, expression = "@freeformInput=getVariable(ShortcutInput)\n", "@freeformInput"
						}
					}
					values := map[string]string{}
					for _, p := range source.Parameters {
						values[p.Name] = expression
					}
					root, err := compileHybridSource(prelude+appleFreeformTestCall(t, spec, legacy, values)+"\n", legacy)
					if err != nil {
						t.Fatal(err)
					}
					verify := func(graph map[string]any) int {
						index, params := appleMapsTestAction(t, graph, "com.apple.freeform."+spec.intent)
						native, _ := appleFreeformTestOriginalAction(t, spec)
						if !reflect.DeepEqual(params["AppIntentDescriptor"], native.Descriptor) {
							t.Fatal("native descriptor changed", params)
						}
						allowed := map[string]bool{"UUID": true, "AppIntentDescriptor": true}
						for _, p := range source.Parameters {
							allowed[p.Name] = true
							profile := appleFreeformTestProfile(t, p)
							stateName := kind + "-attachment"
							if profile == "text" || profile == "richText" || profile == "url" {
								stateName = kind + "-text"
							}
							appleFreeformTestStateFor(t, native, p.Name, stateName)

							body := appleMapsTestReferenceBody(t, params[p.Name], profile == "text" || profile == "richText" || profile == "url")
							if body["Type"] != kind {
								t.Fatal("native reference kind changed", p.Name, body)
							}
							if kind == "Variable" && body["VariableName"] != "freeformInput" {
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
						for _, o := range p15NativeImportRoundTrip(t, "freeform-ref-"+spec.name+"-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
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

func TestAppleFreeformWorkflowsOptionalOmission(t *testing.T) {
	var count int
	for _, spec := range appleFreeformTestSpecs {
		var _, original = appleFreeformTestOriginalAction(t, spec)
		for _, field := range original.Parameters {
			if !field.IsOptional {
				continue
			}
			count++
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, field.Name, legacy), func(t *testing.T) {
					var root = appleFreeformTestCompile(t, spec, legacy, map[string]string{field.Name: "nil"}, map[string]any{field.Name: nil})
					if legacy {
						appleFreeformTestRoundTrip(t, spec, root, true)
					}
				})
			}
		}
	}
	if count != 8 {
		t.Fatalf("original optionality changed: %d", count)
	}
}

func TestAppleFreeformWorkflowsInvalidArguments(t *testing.T) {
	for _, spec := range appleFreeformTestSpecs {
		var _, original = appleFreeformTestOriginalAction(t, spec)
		for _, field := range original.Parameters {
			var profile = appleFreeformTestProfile(t, field)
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
					case "entity":
						badValues = append(badValues, strconv.Quote("not-a-native-entity"), "7", "true", "[]", "{}")
					case "arrayEntity", "arrayFile":
						badValues = append(badValues, strconv.Quote("not-a-native-array"), "7", "true", "[\"fabricated\"]", "{}")
					case "canvasItemType", "visibilityOperation", "favoriteOperation", "shapeType":
						badValues = append(badValues, strconv.Quote("futureFreeformOption"), "7", "true", "[]", "{}")
					case "text", "richText", "url":
						badValues = append(badValues, "7", "true", "[]", "{}")
					}
					for _, value := range badValues {
						var input = appleFreeformTestCall(t, spec, legacy, map[string]string{field.Name: value}) + "\n"
						var result = compileForMobileMode(input, "Freeform invalid argument", mode, false)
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
// This test deliberately does not turn the19 original native-validity
// refusals into successful native parameter validation.
func TestAppleFreeformWorkflowsDeclaredEnumSerialization(t *testing.T) {
	var count int
	for _, spec := range appleFreeformTestSpecs {
		var native, _ = appleFreeformTestOriginalAction(t, spec)
		for _, field := range native.Parameters {
			if field.Profile != "enum" {
				continue
			}
			for _, state := range field.States {
				if !strings.HasPrefix(state.Name, "original-enum-") || state.NativeValid {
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
						var root = appleFreeformTestCompile(t, spec, legacy, map[string]string{field.Key: strconv.Quote(value)}, map[string]any{field.Key: state.Serialized})
						if legacy {
							appleFreeformTestRoundTrip(t, spec, root, true)
						}
					})
				}
			}
		}
	}
	if count != 19 {
		t.Fatalf("original enum source domain changed: %d", count)
	}
}

func TestAppleFreeformWorkflowsOpaqueEnums(t *testing.T) {
	for _, spec := range appleFreeformTestSpecs {
		var native, _ = appleFreeformTestOriginalAction(t, spec)
		for _, field := range native.Parameters {
			if field.Profile != "enum" {
				continue
			}
			for _, variant := range []struct {
				name  string
				value any
			}{
				{"future-literal", "futureFreeformOption"},
				{"future-envelope", map[string]any{"identifier": "futureFreeformOption", "extra": true}},
			} {
				t.Run(spec.name+"/"+variant.name, func(t *testing.T) {
					var root = appleFreeformTestCompile(t, spec, true, nil, nil)
					var _, params = appleMapsTestAction(t, root, "com.apple.freeform."+spec.intent)
					params[field.Key] = variant.value
					for _, output := range p15NativeImportRoundTrip(t, "freeform-opaque-"+spec.name+"-"+variant.name, root, plist.XMLFormat, plist.BinaryFormat) {
						var index, _ = appleMapsTestAction(t, output.compiled, "com.apple.freeform."+spec.intent)
						if output.fidelity == "hybrid" && (output.plan == nil || output.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
							t.Fatal("unqualified future option became a known natural enum", output.plan)
						}
					}
				})
			}
		}
	}
}

// Compare every emitted Freeform parameter after classic decompilation.
// Shape envelope fields, text and URL types remain exact; only the action's
// unreferenced UUID can vary in these single-action semantic cases.
func TestAppleFreeformWorkflowsSemanticDecompile(t *testing.T) {
	cases := []struct{ name, call, intent string }{
		{"shape_circle", "addFreeformShape(ShortcutInput, \"circle\")", "CRLInsertShapeToBoardIntent"},
		{"shape_line", "addFreeformShape(ShortcutInput, \"line\")", "CRLInsertShapeToBoardIntent"},
		{"shape_roundedRectangle", "addFreeformShape(ShortcutInput, \"roundedRectangle\")", "CRLInsertShapeToBoardIntent"},
		{"shape_square", "addFreeformShape(ShortcutInput, \"square\")", "CRLInsertShapeToBoardIntent"},
		{"shape_star", "addFreeformShape(ShortcutInput, \"star\")", "CRLInsertShapeToBoardIntent"},
		{"shape_triangle", "addFreeformShape(ShortcutInput, \"triangle\")", "CRLInsertShapeToBoardIntent"},
		{"empty_sticky_text", "addFreeformStickyNote(ShortcutInput, \"\")", "CRLAddStickyNoteToBoardIntent"},
		{"optional_item_omission", "addFreeformItem(ShortcutInput, nil, nil, [], nil)", "CRLAddItemToBoardIntent"},
		{"unicode_title", "makeFreeformBoard(\"Cherri — דוגמה <&> 🙂\")", "CRLCreateBoardIntent"},
		{"url", "addFreeformURL(ShortcutInput, \"https://example.invalid/board?q=%D7%90\")", "CRLInsertURLToBoardIntent"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(tc.call+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			_, expected := appleMapsTestAction(t, root, "com.apple.freeform."+tc.intent)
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
					_, actual := appleMapsTestAction(t, back, "com.apple.freeform."+tc.intent)
					expected = clonePlistMapDeep(expected)
					actual = clonePlistMapDeep(actual)
					delete(expected, "UUID")
					delete(actual, "UUID")
					if !reflect.DeepEqual(expected, actual) {
						t.Fatalf("semantic decompiler changed typed Freeform parameters\nexpected=%#v\nactual=%#v\n%s", expected, actual, result.FinalSource)
					}
				})
			}
		})
	}
}

// Exact reverse recognition must not discard unknown dictionary data.
func TestAppleFreeformShapeOpaqueContracts(t *testing.T) {
	var spec = appleFreeformTestSpec{"addFreeformShape", "CRLInsertShapeToBoardIntent"}
	var identifier = "com.apple.freeform.CRLInsertShapeToBoardIntent"
	var cases = []struct {
		name  string
		value any
	}{
		{"known_extra", map[string]any{"identifier": "circle", "value": "circle", "extra": true}},
		{"unequal", map[string]any{"identifier": "circle", "value": "square"}},
		{"missing_value", map[string]any{"identifier": "circle"}},
		{"non_string", map[string]any{"identifier": true, "value": true}},
		{"future_equal", map[string]any{"identifier": "futureFreeformShape", "value": "futureFreeformShape"}},
		{"scalar", "circle"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := appleFreeformShapeSourceValue(identifier, "shapes", tc.value); ok {
				t.Fatal("opaque shape was recognized as an exact option")
			}
			var root = appleFreeformTestCompile(t, spec, true, nil, nil)
			_, params := appleMapsTestAction(t, root, identifier)
			params["shapes"] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "freeform-shape-opaque-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				index, _ := appleMapsTestAction(t, o.compiled, identifier)
				if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
					t.Fatal("opaque shape lost strict fallback", o.plan)
				}
			}
		})
	}
	var known = map[string]any{"identifier": "circle", "value": "circle"}
	if _, ok := appleFreeformShapeSourceValue("com.apple.Preview.ExportIntent", "shapes", known); ok {
		t.Fatal("unrelated family changed")
	}
	if _, ok := appleFreeformShapeSourceValue(identifier, "board", known); ok {
		t.Fatal("unrelated parameter changed")
	}
}

func TestAppleFreeformNativeAvailabilityBoundaries(t *testing.T) {
	for _, spec := range appleFreeformTestSpecs {
		if !strings.HasPrefix(spec.intent, "CRLiOS") {
			continue
		}
		for _, tc := range []struct {
			name, target, minimum string
			wantOK                bool
		}{
			{"ios16", "ios", "16.0", false},
			{"ios17", "ios", "17.0", true},
			{"macos", "macos", "27.0", false},
		} {
			t.Run(spec.name+"/"+tc.name, func(t *testing.T) {
				var source = "shortcut \"Freeform target boundary\" {\ntarget: " + strconv.Quote(tc.target) + "\nminVersion: " + strconv.Quote(tc.minimum) + "\n}\n" + appleFreeformTestCall(t, spec, false, nil) + "\n"
				var result = compileForMobileMode(source, "Freeform target boundary", string(MobileCompileModeV2), false)
				if result.OK != tc.wantOK {
					t.Fatalf("original target boundary changed: %+v\n%s", result, source)
				}
				if !tc.wantOK && (result.Error == "" || result.PlistBase64 != "" || result.SignedBase64 != "") {
					t.Fatal("unsupported target emitted artifact", result)
				}
			})
		}
	}
}
