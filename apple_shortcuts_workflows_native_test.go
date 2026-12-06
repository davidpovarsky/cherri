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

type appleShortcutsTestSpec struct{ name, intent string }
type appleShortcutsTestSourceField struct {
	Name       string
	IsOptional bool
	ValueType  map[string]any
}
type appleShortcutsTestSourceAction struct {
	Identifier              string
	IsDiscoverable          bool
	RequiredCapabilities    []any
	AvailabilityAnnotations map[string]map[string]any
	VisibilityMetadata      map[string]any
	DeprecationMetadata     map[string]any
	OutputType              any
	Parameters              []appleShortcutsTestSourceField
}
type appleShortcutsTestSource struct {
	Actions map[string]appleShortcutsTestSourceAction
	Enums   []struct {
		Identifier string
		Cases      []struct{ Identifier string }
	}
}
type appleShortcutsTestState struct {
	Name, Route              string
	Input, Serialized        any
	Constructed, NativeValid bool
	Error                    string
}
type appleShortcutsTestNativeField struct {
	Key, Profile, HelperClass, ParameterClass, StateClass string
	Optional                                              bool
	States                                                []appleShortcutsTestState
}
type appleShortcutsTestNativeAction struct {
	Identifier, DescriptorClass string
	Descriptor                  map[string]any
	Parameters                  []appleShortcutsTestNativeField
}
type appleShortcutsTestNative struct {
	Status                                                                                string
	DescriptorRequests, HelperRequests, StateAttempts                                     int
	ActionExecution, EntityOptionsQuery, ShortcutRead, ProviderExecution, ShortcutsLaunch string
	Actions                                                                               []appleShortcutsTestNativeAction
}

var appleShortcutsTestSpecs = []appleShortcutsTestSpec{
	{"addShortcutToHomeScreen", "AddShortcutToHomeScreenAction"},
	{"changeShortcutIcon", "ChangeShortcutIconAction"},
	{"getShortcutAttribute", "GetShortcutAttributesAction"},
	{"moveShortcutsToFolder", "MoveShortcutToFolderAction"},
	{"openShortcutsFolder", "OpenNavigationDestinationAction"},
	{"renameShortcut", "RenameShortcutAction"},
	{"setShortcutAttribute", "SetShortcutAttributesAction"},
}

func appleShortcutsTestOriginal(t *testing.T) (appleShortcutsTestSource, appleShortcutsTestNative) {
	t.Helper()
	var source appleShortcutsTestSource
	var native appleShortcutsTestNative
	var rawSource = contentDeliveryPinned(t, "testdata/apple-shortcuts-workflows-native/extract.actionsdata.json", "1d65edcfc9ce1dc3cc8a2cb6e97d81778a94435186520ecf33d4f01832a0dc97")
	var rawNative = contentDeliveryPinned(t, "testdata/apple-shortcuts-workflows-native/native01.json", "1173c38c704295ef25f40986d265f5bfbef23cdba32055e2634ea8247970be17")
	if err := json.Unmarshal(rawSource, &source); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rawNative, &native); err != nil {
		t.Fatal(err)
	}
	if len(source.Actions) != 15 || len(native.Actions) != 7 || native.Status != "OBSERVED" ||
		native.DescriptorRequests != 7 || native.HelperRequests != 15 || native.StateAttempts != 68 ||
		native.ActionExecution != "NOT_RUN" || native.EntityOptionsQuery != "NOT_RUN" ||
		native.ShortcutRead != "NOT_RUN" || native.ProviderExecution != "NOT_RUN" ||
		native.ShortcutsLaunch != "NOT_REQUESTED" {
		t.Fatal("original finite metadata scope changed")
	}
	return source, native
}

func appleShortcutsTestOriginalAction(t *testing.T, spec appleShortcutsTestSpec) (appleShortcutsTestNativeAction, appleShortcutsTestSourceAction) {
	t.Helper()
	var source, native = appleShortcutsTestOriginal(t)
	var original, found = source.Actions[spec.intent]
	if !found || original.Identifier != spec.intent || !original.IsDiscoverable || original.VisibilityMetadata["assistantOnly"] != false || len(original.RequiredCapabilities) != 0 {
		t.Fatal("missing original discoverable Shortcuts declaration", spec)
	}
	if spec.intent == "AddShortcutToHomeScreenAction" {
		if original.AvailabilityAnnotations["LNPlatformNameIOS"]["introducedVersion"] != "18" {
			t.Fatal("original iOS18 introduction changed")
		}
		for _, platform := range []string{"MACOS", "WATCHOS", "TVOS", "VISIONOS"} {
			if original.AvailabilityAnnotations["LNPlatformName"+platform]["obsoletedVersion"] != "*" {
				t.Fatal("original platform exclusion changed", platform)
			}
		}
	} else if !reflect.DeepEqual(original.AvailabilityAnnotations, map[string]map[string]any{"LNPlatformNameWildcard": {"introducedVersion": "*"}}) {
		t.Fatal("original availability metadata changed")
	}
	for _, action := range native.Actions {
		if action.Identifier == "com.apple.shortcuts."+spec.intent {
			if action.DescriptorClass != "INAppIntentDescriptor" ||
				action.Descriptor["BundleIdentifier"] != "com.apple.shortcuts" ||
				action.Descriptor["AppIntentIdentifier"] != spec.intent {
				t.Fatal("original descriptor identity changed")
			}
			return action, original
		}
	}
	t.Fatal("missing original local descriptor", spec)
	return appleShortcutsTestNativeAction{}, original
}

func appleShortcutsTestProfile(t *testing.T, field appleShortcutsTestSourceField) string {
	t.Helper()
	if array, ok := field.ValueType["array"].(map[string]any); ok {
		var member = array["wrapper"].(map[string]any)["memberValueType"].(map[string]any)
		if _, ok := member["entity"]; ok {
			return "arrayEntity"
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
		case "ShortcutAttribute":
			return "attribute"
		case "SetShortcutAttributesOperation":
			return "operation"
		}
	}
	if primitive, ok := field.ValueType["primitive"].(map[string]any); ok {
		switch primitive["wrapper"].(map[string]any)["typeIdentifier"] {
		case float64(0):
			return "text"
		case float64(1):
			return "bool"
		}
	}
	t.Fatal("unobserved Shortcuts type", field)
	return ""
}

func appleShortcutsTestStateFor(t *testing.T, action appleShortcutsTestNativeAction, key, name string) appleShortcutsTestState {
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
	return appleShortcutsTestState{}
}

func appleShortcutsTestCall(t *testing.T, spec appleShortcutsTestSpec, legacy bool, values map[string]string) string {
	t.Helper()
	var _, source = appleShortcutsTestOriginalAction(t, spec)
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

func appleShortcutsTestExpected(t *testing.T, spec appleShortcutsTestSpec, overrides map[string]any) map[string]any {
	t.Helper()
	var native, source = appleShortcutsTestOriginalAction(t, spec)
	var want = map[string]any{"AppIntentDescriptor": native.Descriptor}
	for _, field := range source.Parameters {
		if field.IsOptional {
			continue
		}
		var stateName = "ExtensionInput-attachment"
		if profile := appleShortcutsTestProfile(t, field); profile == "text" || profile == "richText" || profile == "url" {
			stateName = "ExtensionInput-text"
		}
		want[field.Name] = appleShortcutsTestStateFor(t, native, field.Name, stateName).Serialized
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

func appleShortcutsTestCompile(t *testing.T, spec appleShortcutsTestSpec, legacy bool, values map[string]string, wire map[string]any) map[string]any {
	t.Helper()
	var root, err = compileHybridSource(appleShortcutsTestCall(t, spec, legacy, values)+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.shortcuts." + spec.intent, explicit: appleShortcutsTestExpected(t, spec, wire)}, legacy); err != nil {
		t.Fatal(err)
	}
	return root
}

func appleShortcutsTestRoundTrip(t *testing.T, spec appleShortcutsTestSpec, root map[string]any, requireNatural bool) {
	t.Helper()
	for _, output := range p15NativeImportRoundTrip(t, "shortcuts-"+spec.name, root, plist.XMLFormat, plist.BinaryFormat) {
		var index, _ = appleMapsTestAction(t, output.compiled, "com.apple.shortcuts."+spec.intent)
		if requireNatural && output.fidelity == "hybrid" && (output.plan == nil || output.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(output.source, spec.name+"(")) {
			t.Fatalf("qualified Shortcuts action lost natural strict import: %+v\n%s", output.plan, output.source)
		}
	}
}

func TestAppleShortcutsWorkflowsOriginalEvidence(t *testing.T) {
	var source, native = appleShortcutsTestOriginal(t)
	var fields, attempts, valid, refused, normalized int
	for _, action := range native.Actions {
		var original = source.Actions[strings.TrimPrefix(action.Identifier, "com.apple.shortcuts.")]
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
	if fields != 15 || attempts != 68 || valid != 52 || refused != 16 || normalized != 0 {
		t.Fatalf("original observations changed: fields=%d attempts=%d valid=%d refused=%d normalized=%d", fields, attempts, valid, refused, normalized)
	}
}

func TestAppleShortcutsWorkflowsCatalogMetadata(t *testing.T) {
	var entries, _ = p15CurrentCatalog(t)
	var catalog, err = p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	var reg = schema.DefaultRegistry()
	var source, _ = appleShortcutsTestOriginal(t)
	for _, spec := range appleShortcutsTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			var native, original = appleShortcutsTestOriginalAction(t, spec)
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
				entry.AppIntent.BundleIdentifier != "com.apple.shortcuts" || entry.AppIntent.AppIntentIdentifier != spec.intent ||
				entry.Category != "scripting" || entry.Subcategory != "Shortcuts" {
				t.Fatal("catalog identity differs from original descriptor")
			}

			var homeScreen = spec.intent == "AddShortcutToHomeScreenAction"
			if entry.NonMacOnly != homeScreen || current.nonMacOnly != homeScreen {
				t.Fatal("original macOS exclusion changed")
			}
			if homeScreen {
				var bounds = map[string]schema.PlatformVersionBounds{"ios": {MinVersion: "18"}}
				if entry.MinVersion != 18 || !reflect.DeepEqual(entry.PlatformVersions, bounds) {
					t.Fatal("original iOS18 boundary changed")
				}
				for _, excluded := range []string{"macOS", "watchOS", "tvOS", "visionOS"} {
					if !strings.Contains(entry.Description, excluded) {
						t.Fatal("original exclusion missing in catalog", excluded)
					}
				}
			} else if entry.MinVersion != 0 || len(entry.PlatformVersions) != 0 {
				t.Fatal("unobserved platform version invented")
			}
			var wantOutput tokenType
			switch spec.intent {
			case "GetShortcutAttributesAction":
				wantOutput = Bool
			case "RenameShortcutAction":
				wantOutput = Variable
			}
			if current.outputType != wantOutput {
				t.Fatal("original declared output type changed")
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

func TestAppleShortcutsWorkflowsNamedAuthoring(t *testing.T) {
	for _, spec := range appleShortcutsTestSpecs {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", spec.name, legacy), func(t *testing.T) {
				var root = appleShortcutsTestCompile(t, spec, legacy, nil, nil)
				if legacy {
					appleShortcutsTestRoundTrip(t, spec, root, true)
				}
			})
		}
	}
}

// These are the seven original accepted non-reference states. The16 original
// unbound enum refusals remain separate from successful native validation.
func TestAppleShortcutsWorkflowsLiteralStates(t *testing.T) {
	var count int
	for _, spec := range appleShortcutsTestSpecs {
		var native, _ = appleShortcutsTestOriginalAction(t, spec)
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
						var root = appleShortcutsTestCompile(t, spec, legacy, map[string]string{field.Key: expression}, map[string]any{field.Key: state.Serialized})
						if legacy {
							appleShortcutsTestRoundTrip(t, spec, root, true)
						}
					})
				}
			}
		}
	}
	if count != 7 {
		t.Fatalf("literal acceptance scope changed: %d", count)
	}
}

func TestAppleShortcutsWorkflowsAllReferenceKinds(t *testing.T) {
	for _, spec := range appleShortcutsTestSpecs {
		_, source := appleShortcutsTestOriginalAction(t, spec)
		if len(source.Parameters) == 0 {
			continue
		}
		for _, legacy := range []bool{true, false} {
			for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, kind, legacy), func(t *testing.T) {
					prelude, expression := "", "ShortcutInput"
					if kind == "ActionOutput" {
						prelude, expression = "let shortcutsInput=getVariable(ShortcutInput)\n", "shortcutsInput"
						if legacy {
							prelude = "const shortcutsInput=getVariable(ShortcutInput)\n"
						}
					} else if kind == "Variable" {
						prelude, expression = "var shortcutsInput=getVariable(ShortcutInput)\n", "shortcutsInput"
						if legacy {
							prelude, expression = "@shortcutsInput=getVariable(ShortcutInput)\n", "@shortcutsInput"
						}
					}
					values := map[string]string{}
					for _, p := range source.Parameters {
						values[p.Name] = expression
					}
					root, err := compileHybridSource(prelude+appleShortcutsTestCall(t, spec, legacy, values)+"\n", legacy)
					if err != nil {
						t.Fatal(err)
					}
					verify := func(graph map[string]any) int {
						index, params := appleMapsTestAction(t, graph, "com.apple.shortcuts."+spec.intent)
						native, _ := appleShortcutsTestOriginalAction(t, spec)
						if !reflect.DeepEqual(params["AppIntentDescriptor"], native.Descriptor) {
							t.Fatal("native descriptor changed", params)
						}
						allowed := map[string]bool{"UUID": true, "AppIntentDescriptor": true}
						for _, p := range source.Parameters {
							allowed[p.Name] = true
							profile := appleShortcutsTestProfile(t, p)
							stateName := kind + "-attachment"
							if profile == "text" || profile == "richText" || profile == "url" {
								stateName = kind + "-text"
							}
							appleShortcutsTestStateFor(t, native, p.Name, stateName)

							body := appleMapsTestReferenceBody(t, params[p.Name], profile == "text" || profile == "richText" || profile == "url")
							if body["Type"] != kind {
								t.Fatal("native reference kind changed", p.Name, body)
							}
							if kind == "Variable" && body["VariableName"] != "shortcutsInput" {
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
						for _, o := range p15NativeImportRoundTrip(t, "shortcuts-ref-"+spec.name+"-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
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

func TestAppleShortcutsWorkflowsOptionalOmission(t *testing.T) {
	var count int
	for _, spec := range appleShortcutsTestSpecs {
		var _, original = appleShortcutsTestOriginalAction(t, spec)
		for _, field := range original.Parameters {
			if !field.IsOptional {
				continue
			}
			count++
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, field.Name, legacy), func(t *testing.T) {
					var root = appleShortcutsTestCompile(t, spec, legacy, map[string]string{field.Name: "nil"}, map[string]any{field.Name: nil})
					if legacy {
						appleShortcutsTestRoundTrip(t, spec, root, true)
					}
				})
			}
		}
	}
	if count != 1 {
		t.Fatalf("original optionality changed: %d", count)
	}
}

func TestAppleShortcutsWorkflowsInvalidArguments(t *testing.T) {
	for _, spec := range appleShortcutsTestSpecs {
		var _, original = appleShortcutsTestOriginalAction(t, spec)
		for _, field := range original.Parameters {
			var profile = appleShortcutsTestProfile(t, field)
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
					case "arrayEntity":
						badValues = append(badValues, strconv.Quote("not-a-native-array"), "7", "true", "[\"fabricated\"]", "{}")
					case "attribute", "operation":
						badValues = append(badValues, strconv.Quote("futureShortcutsOption"), "7", "true", "[]", "{}")
					case "text":
						badValues = append(badValues, "7", "true", "[]", "{}")
					case "bool":
						badValues = append(badValues, "7", strconv.Quote("true"), "[]", "{}")
					}
					for _, value := range badValues {
						var input = appleShortcutsTestCall(t, spec, legacy, map[string]string{field.Name: value}) + "\n"
						var result = compileForMobileMode(input, "Shortcuts invalid argument", mode, false)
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
// This test deliberately does not turn the16 original native-validity
// refusals into successful native parameter validation.
func TestAppleShortcutsWorkflowsDeclaredEnumSerialization(t *testing.T) {
	var count int
	for _, spec := range appleShortcutsTestSpecs {
		var native, _ = appleShortcutsTestOriginalAction(t, spec)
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
						var root = appleShortcutsTestCompile(t, spec, legacy, map[string]string{field.Key: strconv.Quote(value)}, map[string]any{field.Key: state.Serialized})
						if legacy {
							appleShortcutsTestRoundTrip(t, spec, root, true)
						}
					})
				}
			}
		}
	}
	if count != 16 {
		t.Fatalf("original enum source domain changed: %d", count)
	}
}

func TestAppleShortcutsWorkflowsOpaqueEnums(t *testing.T) {
	for _, spec := range appleShortcutsTestSpecs {
		var native, _ = appleShortcutsTestOriginalAction(t, spec)
		for _, field := range native.Parameters {
			if field.Profile != "enum" {
				continue
			}
			for _, variant := range []struct {
				name  string
				value any
			}{
				{"future-literal", "futureShortcutsOption"},
				{"future-envelope", map[string]any{"identifier": "futureShortcutsOption", "extra": true}},
			} {
				t.Run(spec.name+"/"+field.Key+"/"+variant.name, func(t *testing.T) {
					var root = appleShortcutsTestCompile(t, spec, true, nil, nil)
					var _, params = appleMapsTestAction(t, root, "com.apple.shortcuts."+spec.intent)
					params[field.Key] = variant.value
					for _, output := range p15NativeImportRoundTrip(t, "shortcuts-opaque-"+spec.name+"-"+variant.name, root, plist.XMLFormat, plist.BinaryFormat) {
						var index, _ = appleMapsTestAction(t, output.compiled, "com.apple.shortcuts."+spec.intent)
						if output.fidelity == "hybrid" && (output.plan == nil || output.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
							t.Fatal("unqualified future option became a known natural enum", output.plan)
						}
					}
				})
			}
		}
	}
}

// Compare every emitted Shortcuts parameter after classic decompilation.
// Boolean, text, file absence and array types remain exact; only the action's
// unreferenced UUID can vary in these single-action semantic cases.
func TestAppleShortcutsWorkflowsSemanticDecompile(t *testing.T) {
	cases := []struct{ name, call, intent string }{
		{"image_omitted", "addShortcutToHomeScreen(ShortcutInput, \"\", nil)", "AddShortcutToHomeScreenAction"},
		{"rename_unicode", "renameShortcut(ShortcutInput, \"Cherri — שם <&> 🙂\")", "RenameShortcutAction"},
		{"move_empty", "moveShortcutsToFolder([], ShortcutInput)", "MoveShortcutToFolderAction"},
		{"state_false", "setShortcutAttribute(\"turn\", \"showInShareSheet\", ShortcutInput, false)", "SetShortcutAttributesAction"},
		{"state_true", "setShortcutAttribute(\"turn\", \"showInShareSheet\", ShortcutInput, true)", "SetShortcutAttributesAction"},
		{"toggle_explicit_false", "setShortcutAttribute(\"toggle\", \"showOnWatch\", ShortcutInput, false)", "SetShortcutAttributesAction"},
		{"get_boolean", "getShortcutAttribute(\"pinInMenuBar\", ShortcutInput)", "GetShortcutAttributesAction"},
		{"change_icon", "changeShortcutIcon(ShortcutInput)", "ChangeShortcutIconAction"},
		{"open_folder", "openShortcutsFolder(ShortcutInput)", "OpenNavigationDestinationAction"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(tc.call+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			_, expected := appleMapsTestAction(t, root, "com.apple.shortcuts."+tc.intent)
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
					_, actual := appleMapsTestAction(t, back, "com.apple.shortcuts."+tc.intent)
					expected = clonePlistMapDeep(expected)
					actual = clonePlistMapDeep(actual)
					delete(expected, "UUID")
					delete(actual, "UUID")
					if !reflect.DeepEqual(expected, actual) {
						t.Fatalf("semantic decompiler changed typed Shortcuts parameters\nexpected=%#v\nactual=%#v\n%s", expected, actual, result.FinalSource)
					}
				})
			}
		})
	}
}

// Exact reverse recognition must not discard unknown dictionary data.

func TestAppleShortcutsNativeAvailabilityBoundaries(t *testing.T) {
	var spec = appleShortcutsTestSpec{"addShortcutToHomeScreen", "AddShortcutToHomeScreenAction"}
	for _, tc := range []struct {
		name, target, minimum string
		wantOK                bool
	}{
		{"ios17", "ios", "17", false},
		{"ios18", "ios", "18", true},
		{"macos", "macos", "27", false},
		{"mac_alias", "mac", "27", false},
		{"watchos", "watchos", "27", false},
		{"tvos", "tvos", "27", false},
		{"visionos", "visionos", "27", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var source = "shortcut \"Shortcuts target boundary\" {\ntarget: " + strconv.Quote(tc.target) + "\nminVersion: " + strconv.Quote(tc.minimum) + "\n}\n" + appleShortcutsTestCall(t, spec, false, nil) + "\n"
			var result = compileForMobileMode(source, "Shortcuts target boundary", string(MobileCompileModeV2), false)
			if result.OK != tc.wantOK {
				t.Fatalf("original target boundary changed: %+v\n%s", result, source)
			}
			if !tc.wantOK && (result.Error == "" || result.PlistBase64 != "" || result.SignedBase64 != "") {
				t.Fatal("unsupported target emitted artifact", result)
			}
		})
	}
	t.Run("mixed_ios_watchos", func(t *testing.T) {
		var source = "shortcut \"Mixed original target boundary\" {\ntargets: [\"ios\", \"watchos\"]\nminVersion: \"18\"\n}\n" + appleShortcutsTestCall(t, spec, false, nil) + "\n"
		var result = compileForMobileMode(source, "Mixed Shortcuts target boundary", string(MobileCompileModeV2), false)
		if result.OK || result.Error == "" || result.PlistBase64 != "" || result.SignedBase64 != "" {
			t.Fatal("excluded mixed target emitted artifact", result)
		}
	})
}
