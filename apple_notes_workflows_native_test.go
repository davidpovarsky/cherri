package main

import (
	"encoding/json"
	"fmt"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Expected values are read from pinned Apple source, original registrations
// and actual parameter-state output, independently of the canonical factory.
type appleNotesTestSpec struct{ name, intent, identifier string }
type appleNotesTestSourceField struct {
	Name                  string
	IsOptional            bool
	DynamicOptionsSupport int
	ValueType             map[string]any
}
type appleNotesTestSourceAction struct {
	Identifier              string
	IsDiscoverable          bool
	RequiredCapabilities    []any
	AvailabilityAnnotations map[string]map[string]any
	VisibilityMetadata      map[string]any
	OutputType              any
	Parameters              []appleNotesTestSourceField
}
type appleNotesTestSource struct {
	Actions map[string]appleNotesTestSourceAction
	Enums   []struct {
		Identifier string
		Cases      []struct{ Identifier string }
	}
}
type appleNotesTestState struct {
	Name, Route              string
	Input, Serialized        any
	Constructed, NativeValid bool
	Error                    string
}
type appleNotesTestNativeField struct {
	Key, Profile, HelperClass, ParameterClass, StateClass string
	Optional                                              bool
	States                                                []appleNotesTestState
}
type appleNotesTestNativeAction struct {
	Identifier, DescriptorClass string
	Descriptor                  map[string]any
	Parameters                  []appleNotesTestNativeField
	AvailabilityAnnotations     map[string]map[string]any
}
type appleNotesTestNative struct {
	Status                                                                                string
	DescriptorRequests, HelperRequests, StateAttempts                                     int
	ActionExecution, EntityOptionsQuery, ShortcutRead, ProviderExecution, ShortcutsLaunch string
	Actions                                                                               []appleNotesTestNativeAction
}
type appleNotesTestRegistrationField struct {
	Key, Kind, Name string
	Order, Flags    int
	Type            map[string]any
}
type appleNotesTestRegistration struct {
	Identifier, AppIntentIdentifier, Classification, Provider string
	Configuration, Hidden, Synthesized                        bool
	Parameters                                                []appleNotesTestRegistrationField
}

var appleNotesTestCache struct {
	once          sync.Once
	source        appleNotesTestSource
	native        appleNotesTestNative
	registrations map[string]appleNotesTestRegistration
}
var appleNotesTestSpecs = []appleNotesTestSpec{
	{"addFileToNote", "AddFileAttachmentLinkAction", "com.apple.Notes.AddFileAttachmentLinkAction"},
	{"addLinkToNote", "AddLinkAttachmentLinkAction", "com.apple.Notes.AddLinkAttachmentLinkAction"},
	{"changeNoteLock", "AddOrRemoveNoteLockLinkAction", "com.apple.Notes.AddOrRemoveNoteLockLinkAction"},
	{"addTagsToNotes", "AddTagsToNotesLinkAction", "com.apple.Notes.AddTagsToNotesLinkAction"},
	{"appendTextToNote", "AppendToNoteLinkAction", "is.workflow.actions.appendnote"},
	{"changeNotesTagSelection", "ChangeTagSelectionIntent", "com.apple.Notes.ChangeTagSelectionIntent"},
	{"closeNote", "CloseNoteLinkAction", "com.apple.Notes.CloseNoteLinkAction"},
	{"addNotesChecklistItem", "CreateChecklistItemLinkAction", "com.apple.Notes.CreateChecklistItemLinkAction"},
	{"makeNote", "CreateNoteLinkAction", "com.apple.mobilenotes.SharingExtension"},
	{"addTableToNote", "CreateTableLinkAction", "com.apple.Notes.CreateTableLinkAction"},
	{"deleteNotesAttachments", "DeleteAttachmentsLinkAction", "com.apple.Notes.DeleteAttachmentsLinkAction"},
	{"deleteNotesChecklistItems", "DeleteChecklistItemsLinkAction", "com.apple.Notes.DeleteChecklistItemsLinkAction"},
	{"deleteNotesFolders", "DeleteFoldersLinkAction", "com.apple.Notes.DeleteFoldersLinkAction"},
	{"deleteNotes", "DeleteNotesLinkAction", "com.apple.Notes.DeleteNotesLinkAction"},
	{"deleteNotesTables", "DeleteTablesLinkAction", "com.apple.Notes.DeleteTablesLinkAction"},
	{"deleteNotesTags", "DeleteTagsLinkAction", "com.apple.Notes.DeleteTagsLinkAction"},
	{"getLinkedNotes", "GetLinkedNotesLinkAction", "com.apple.Notes.GetLinkedNotesLinkAction"},
	{"mentionAllInNote", "InsertAllMentionLinkAction", "com.apple.Notes.InsertAllMentionLinkAction"},
	{"insertMentionInNote", "InsertMentionLinkAction", "com.apple.Notes.InsertMentionLinkAction"},
	{"insertNoteLink", "InsertNoteLinkLinkAction", "com.apple.Notes.InsertNoteLinkLinkAction"},
	{"moveNotesToFolder", "MoveNotesToFolderLinkAction", "com.apple.Notes.MoveNotesToFolderLinkAction"},
	{"openNotesAccount", "OpenAccountLinkAction", "com.apple.Notes.OpenAccountLinkAction"},
	{"openNotesAttachment", "OpenAttachmentLinkAction", "com.apple.Notes.OpenAttachmentLinkAction"},
	{"openNotesChecklistItem", "OpenChecklistItemLinkAction", "com.apple.Notes.OpenChecklistItemLinkAction"},
	{"openNotesFolder", "OpenFolderLinkAction", "com.apple.Notes.OpenFolderLinkAction"},
	{"openNotesNote", "OpenNoteLinkAction", "is.workflow.actions.shownote"},
	{"openNotesTable", "OpenTableLinkAction", "com.apple.Notes.OpenTableLinkAction"},
	{"openNotesTag", "OpenTagLinkAction", "com.apple.Notes.OpenTagLinkAction"},
	{"pinNotes", "PinNotesLinkAction", "com.apple.Notes.PinNotesLinkAction"},
	{"removeTagsFromNotes", "RemoveTagsFromNotesLinkAction", "com.apple.Notes.RemoveTagsFromNotesLinkAction"},
	{"renameNotesFolder", "RenameFolderLinkAction", "com.apple.Notes.RenameFolderLinkAction"},
	{"replaceNotesSelection", "ReplaceSelectionLinkAction", "com.apple.Notes.ReplaceSelectionLinkAction"},
	{"setNotesAttachmentSize", "SetAttachmentSizeLinkAction", "com.apple.Notes.SetAttachmentSizeLinkAction"},
	{"setNotesChecklistItemsChecked", "SetChecklistItemCheckedLinkActionv2", "com.apple.Notes.SetChecklistItemCheckedLinkActionv2"},
	{"searchNotes", "ShowNotesAppSearchResultsLinkAction", "com.apple.Notes.ShowNotesAppSearchResultsLinkAction"},
	{"showNotesQuickNote", "ShowQuickNoteIntent", "com.apple.Notes.ShowQuickNoteIntent"},
	{"updateNote", "UpdateNoteIntent", "com.apple.Notes.UpdateNoteIntent"},
}

func appleNotesTestOriginal(t *testing.T) (appleNotesTestSource, appleNotesTestNative) {
	t.Helper()
	appleNotesTestCache.once.Do(func() {
		for _, input := range []struct {
			path, sha string
			target    any
		}{
			{"testdata/apple-notes-workflows-native/extract.actionsdata.json", "cc3a2b31da7ef9b878479865d93f475798ea9e1c5c14b9cf37f74b506a21fbfc", &appleNotesTestCache.source},
			{"testdata/apple-notes-workflows-native/native01.json", "71c48dba0e334b23453c16f7007cf39815a10eec3353e5f1e71e93fffcb9ec56", &appleNotesTestCache.native},
			{"testdata/apple-notes-workflows-native/registrations.json", "370d4da316cad0987a1c708a31288abf95a10b7a8e5831086f6f32f82e926e67", &appleNotesTestCache.registrations},
		} {
			if err := json.Unmarshal(contentDeliveryPinned(t, input.path, input.sha), input.target); err != nil {
				t.Fatal(err)
			}
		}
	})
	var source, native = appleNotesTestCache.source, appleNotesTestCache.native
	if len(source.Actions) != 51 || len(native.Actions) != 37 || native.Status != "OBSERVED" || native.DescriptorRequests != 37 || native.HelperRequests != 69 || native.StateAttempts != 279 || native.ActionExecution != "NOT_RUN" || native.EntityOptionsQuery != "NOT_RUN" || native.ShortcutRead != "NOT_RUN" || native.ProviderExecution != "NOT_RUN" || native.ShortcutsLaunch != "NOT_REQUESTED" {
		t.Fatal("original finite Notes metadata scope changed")
	}
	return source, native
}

func appleNotesTestOriginalAction(t *testing.T, spec appleNotesTestSpec) (appleNotesTestNativeAction, appleNotesTestSourceAction) {
	t.Helper()
	var source, native = appleNotesTestOriginal(t)
	var original, found = source.Actions[spec.intent]
	if !found || original.Identifier != spec.intent || !original.IsDiscoverable || original.VisibilityMetadata["assistantOnly"] != false || len(original.RequiredCapabilities) != 0 {
		t.Fatal("missing discoverable original Notes declaration", spec)
	}
	var registration, registered = appleNotesTestCache.registrations[spec.identifier]
	if !registered || registration.Identifier != spec.identifier || registration.AppIntentIdentifier != spec.intent || registration.Classification != "apple_link_runnable" || registration.Provider != "WFLinkActionProvider" || registration.Hidden || registration.Configuration || registration.Synthesized {
		t.Fatal("original outer registration changed", spec)
	}
	for _, action := range native.Actions {
		if action.Identifier != spec.identifier {
			continue
		}
		var descriptor = map[string]any{"Name": "Notes", "BundleIdentifier": "com.apple.Notes", "AppIntentIdentifier": spec.intent, "TeamIdentifier": "0000000000"}
		if spec.intent == "CreateNoteLinkAction" {
			descriptor = map[string]any{"BundleIdentifier": "com.apple.mobilenotes", "AppIntentIdentifier": spec.intent}
		}
		if action.DescriptorClass != "INAppIntentDescriptor" || !reflect.DeepEqual(action.Descriptor, descriptor) || !reflect.DeepEqual(action.AvailabilityAnnotations, original.AvailabilityAnnotations) {
			t.Fatal("original descriptor/availability differs", spec)
		}
		return action, original
	}
	t.Fatal("missing exact original descriptor", spec)
	return appleNotesTestNativeAction{}, original
}

// These seven UI Boolean fields are separate from the69 helper observations.
func appleNotesTestFields(t *testing.T, spec appleNotesTestSpec) []appleNotesTestSourceField {
	t.Helper()
	var _, source = appleNotesTestOriginalAction(t, spec)
	var fields = append([]appleNotesTestSourceField(nil), source.Parameters...)
	var registration = appleNotesTestCache.registrations[spec.identifier]
	var names = map[string]bool{}
	for _, field := range fields {
		names[field.Name] = true
	}
	for _, field := range registration.Parameters {
		if names[field.Key] {
			continue
		}
		if field.Key != "OpenWhenRun" || field.Kind != "bool" || field.Flags != 2 || field.Order != len(fields) || field.Type["kind"] != "primitive" || field.Type["primitive"] != "bool" {
			t.Fatal("unobserved extra UI field", spec, field)
		}
		fields = append(fields, appleNotesTestSourceField{Name: field.Key, IsOptional: true, ValueType: map[string]any{"primitive": map[string]any{"wrapper": map[string]any{"typeIdentifier": float64(1)}}}})
	}
	return fields
}
func appleNotesTestLabel(field string) string {
	if field == "OpenWhenRun" {
		return "open"
	}
	return field
}

func appleNotesTestProfile(t *testing.T, field appleNotesTestSourceField) string {
	t.Helper()
	if field.Name == "mentionText" && field.DynamicOptionsSupport == 1 {
		return "dynamicOption"
	}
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
	if file, ok := field.ValueType["intents"].(map[string]any); ok && file["wrapper"].(map[string]any)["typeIdentifier"] == float64(12) {
		return "file"
	}
	if enum, ok := field.ValueType["linkEnumeration"].(map[string]any); ok {
		return "enum:" + enum["wrapper"].(map[string]any)["identifier"].(string)
	}
	if primitive, ok := field.ValueType["primitive"].(map[string]any); ok {
		switch primitive["wrapper"].(map[string]any)["typeIdentifier"] {
		case float64(0):
			return "text"
		case float64(1):
			return "bool"
		case float64(11):
			return "url"
		case float64(12):
			return "richText"
		}
	}
	if _, ok := field.ValueType["searchCriteria"]; ok {
		return "criteria"
	}
	t.Fatal("unobserved Notes type", field)
	return ""
}
func appleNotesTestTextCarrier(profile string) bool {
	return profile == "text" || profile == "richText" || profile == "url" || profile == "criteria"
}

func appleNotesTestStateFor(t *testing.T, action appleNotesTestNativeAction, key, name string) appleNotesTestState {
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
	return appleNotesTestState{}
}

func appleNotesTestCall(t *testing.T, spec appleNotesTestSpec, legacy bool, values map[string]string) string {
	t.Helper()
	var fields = appleNotesTestFields(t, spec)
	var last = -1
	for i, field := range fields {
		if _, ok := values[field.Name]; ok || !field.IsOptional {
			last = i
		}
	}
	var args []string
	for i, field := range fields {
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
				value = appleNotesTestLabel(field.Name) + ": " + value
			}
			args = append(args, value)
		}
	}
	return spec.name + "(" + strings.Join(args, ", ") + ")"
}

func appleNotesTestExpected(t *testing.T, spec appleNotesTestSpec, overrides map[string]any) map[string]any {
	t.Helper()
	var native, source = appleNotesTestOriginalAction(t, spec)
	var want = map[string]any{"AppIntentDescriptor": native.Descriptor}
	for _, field := range source.Parameters {
		if !field.IsOptional {
			want[field.Name] = appleNotesTestReferenceStateFor(t, native, field.Name, "ExtensionInput").Serialized
		}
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

func appleNotesTestCompile(t *testing.T, spec appleNotesTestSpec, legacy bool, values map[string]string, wire map[string]any) map[string]any {
	t.Helper()
	var root, err = compileHybridSource(appleNotesTestCall(t, spec, legacy, values)+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: spec.identifier, explicit: appleNotesTestExpected(t, spec, wire)}, legacy); err != nil {
		t.Fatal(err)
	}
	return root
}

func appleNotesTestRoundTrip(t *testing.T, spec appleNotesTestSpec, root map[string]any, requireNatural bool) {
	t.Helper()
	for _, output := range p15NativeImportRoundTrip(t, "notes-"+spec.name, root, plist.XMLFormat, plist.BinaryFormat) {
		var index, _ = appleMapsTestAction(t, output.compiled, spec.identifier)
		if requireNatural && output.fidelity == "hybrid" && (output.plan == nil || output.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(output.source, spec.name+"(")) {
			t.Fatalf("qualified Notes action lost natural strict import: %+v\n%s", output.plan, output.source)
		}
	}
}

func TestAppleNotesWorkflowsOriginalEvidence(t *testing.T) {
	var _, native = appleNotesTestOriginal(t)
	var fields, attempts, valid, enumRefused, mentionRefused, normalized int
	for _, spec := range appleNotesTestSpecs {
		var action, original = appleNotesTestOriginalAction(t, spec)
		if len(action.Parameters) != len(original.Parameters) {
			t.Fatal("original field count changed")
		}
		for i, field := range action.Parameters {
			fields++
			if field.Key != original.Parameters[i].Name || field.Optional != original.Parameters[i].IsOptional {
				t.Fatal("original field identity changed")
			}
			for _, state := range field.States {
				attempts++
				if state.NativeValid {
					if !state.Constructed || state.Error != "" {
						t.Fatal("invalid claimed native acceptance", state)
					}
					valid++
					if !reflect.DeepEqual(state.Input, state.Serialized) {
						normalized++
						if spec.intent != "InsertMentionLinkAction" || field.Key != "mentionText" || field.StateClass != "WFLinkDynamicOptionSubstitutableState" {
							t.Fatal("unexpected native normalization", state)
						}
						var envelope, ok = state.Serialized.(map[string]any)
						if !ok || envelope["WFSerializationType"] != "WFTextTokenAttachment" {
							t.Fatal("mention canonical attachment changed")
						}
					}
				} else if strings.HasPrefix(state.Name, "original-enum-") {
					enumRefused++
					if !state.Constructed || field.Profile != "enum" || state.Serialized != state.Input || state.Error != "" {
						t.Fatal("original enum refusal changed", state)
					}
				} else {
					mentionRefused++
					if spec.intent != "InsertMentionLinkAction" || field.Key != "mentionText" || state.Constructed || !strings.HasPrefix(state.Name, "literal-") {
						t.Fatal("unknown refusal", state)
					}
				}
			}
		}
	}
	if fields != 69 || attempts != 279 || valid != 261 || enumRefused != 16 || mentionRefused != 2 || normalized != 3 || native.ActionExecution != "NOT_RUN" {
		t.Fatalf("scope fields=%d attempts=%d valid=%d enumRefused=%d mentionRefused=%d normalized=%d", fields, attempts, valid, enumRefused, mentionRefused, normalized)
	}
}

func TestAppleNotesWorkflowsCatalogMetadata(t *testing.T) {
	var entries, _ = p15CurrentCatalog(t)
	var catalog, err = p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	var source, _ = appleNotesTestOriginal(t)
	var fields, uiFields int
	for _, spec := range appleNotesTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			var native, original = appleNotesTestOriginalAction(t, spec)
			var entry, found = catalog[spec.name]
			if !found {
				t.Fatal("missing Notes action")
			}
			var current = actions[spec.name]
			var expectedFields = appleNotesTestFields(t, spec)
			if current == nil || current.overrideIdentifier != native.Identifier || !current.builtin || len(current.parameters) != len(expectedFields) {
				t.Fatal("canonical Notes declaration changed")
			}
			if (current.outputType != "") != (original.OutputType != nil) {
				t.Fatal("native result invented or lost")
			}
			if entry.ShortcutIdentifier != native.Identifier || entry.AppIntent == nil || entry.Category != "productivity" || entry.Subcategory != "Notes" {
				t.Fatal("catalog identity mismatch")
			}
			if !reflect.DeepEqual(appIntentDescriptor(current.appIntent)["AppIntentDescriptor"], native.Descriptor) {
				t.Fatal("emitted descriptor differs from actual original")
			}
			raw, err := json.Marshal(entry.AppIntent)
			if err != nil {
				t.Fatal(err)
			}
			var facet map[string]any
			if err = json.Unmarshal(raw, &facet); err != nil {
				t.Fatal(err)
			}
			var expectedFacet = map[string]any{"bundleIdentifier": native.Descriptor["BundleIdentifier"], "appIntentIdentifier": spec.intent}
			if value, ok := native.Descriptor["Name"]; ok {
				expectedFacet["name"] = value
			}
			if value, ok := native.Descriptor["TeamIdentifier"]; ok {
				expectedFacet["teamIdentifier"] = value
			}
			if !reflect.DeepEqual(facet, expectedFacet) {
				t.Fatalf("catalog descriptor presence differs: got=%v want=%v", facet, expectedFacet)
			}
			var generated, exists = schema.DefaultRegistry().LookupAction(spec.name)
			if !exists || generated.AppleIdentifier != spec.identifier || len(generated.Parameters) != len(expectedFields) || !generated.Builtin || generated.Custom {
				t.Fatal("generated schema differs")
			}
			raw, err = json.Marshal(generated.AppIntent)
			if err != nil {
				t.Fatal(err)
			}
			var typed map[string]any
			if err = json.Unmarshal(raw, &typed); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(typed, facet) {
				t.Fatal("generated/mobile descriptor differs", typed, facet)
			}
			var bounds = map[string]schema.PlatformVersionBounds{}
			for platform, annotation := range original.AvailabilityAnnotations {
				var key = map[string]string{"LNPlatformNameIOS": "ios", "LNPlatformNameMACOS": "macos", "LNPlatformNameVISIONOS": "visionos", "LNPlatformNameWATCHOS": "watchos", "LNPlatformNameTVOS": "tvos"}[platform]
				if version, ok := annotation["introducedVersion"].(string); ok && version != "*" && key != "" {
					bounds[key] = schema.PlatformVersionBounds{MinVersion: version}
				}
			}
			if len(bounds) == 0 {
				bounds = nil
			}
			if !reflect.DeepEqual(entry.PlatformVersions, bounds) || !reflect.DeepEqual(generated.PlatformVersions, bounds) {
				t.Fatal("original platform versions differ")
			}
			for i, field := range expectedFields {
				fields++
				if field.Name == "OpenWhenRun" {
					uiFields++
				}
				var param = current.parameters[i]
				if param.key != field.Name || param.name != appleNotesTestLabel(field.Name) || param.optional != field.IsOptional || param.defaultValue != nil {
					t.Fatal("field identity/optionality/default differs", field)
				}
				if param.key != generated.Parameters[i].WireKey || param.optional != generated.Parameters[i].Optional {
					t.Fatal("generated field differs", field)
				}
				var profile = appleNotesTestProfile(t, field)
				if profile != appleNotesWorkflowParameterProfile(spec.identifier, field.Name) {
					t.Fatal("profile differs from original source/native helper", field)
				}
				if enum, ok := strings.CutPrefix(profile, "enum:"); ok {
					var cases []string
					for _, domain := range source.Enums {
						if domain.Identifier == enum {
							for _, c := range domain.Cases {
								cases = append(cases, c.Identifier)
							}
						}
					}
					if len(cases) == 0 || !reflect.DeepEqual(getEnum(param.enum), cases) {
						t.Fatal("original enum cases differ", enum)
					}
				}
			}
		})
	}
	if fields != 76 || uiFields != 7 {
		t.Fatalf("fields=%d ui=%d", fields, uiFields)
	}
}

func TestAppleNotesWorkflowsNamedAuthoring(t *testing.T) {
	for _, spec := range appleNotesTestSpecs {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", spec.name, legacy), func(t *testing.T) {
				var root = appleNotesTestCompile(t, spec, legacy, nil, nil)
				if legacy {
					appleNotesTestRoundTrip(t, spec, root, true)
				}
			})
		}
	}
}

// These are the seven original accepted non-reference states. The16 original
// unbound enum refusals remain separate from successful native validation.
func TestAppleNotesWorkflowsLiteralStates(t *testing.T) {
	var count int
	for _, spec := range appleNotesTestSpecs {
		var native, _ = appleNotesTestOriginalAction(t, spec)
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
						var root = appleNotesTestCompile(t, spec, legacy, map[string]string{field.Key: expression}, map[string]any{field.Key: state.Serialized})
						if legacy {
							appleNotesTestRoundTrip(t, spec, root, true)
						}
					})
				}
			}
		}
	}
	if count != 54 {
		t.Fatalf("literal acceptance scope changed: %d", count)
	}
}

func TestAppleNotesWorkflowsAllReferenceKinds(t *testing.T) {
	for _, spec := range appleNotesTestSpecs {
		_, source := appleNotesTestOriginalAction(t, spec)
		if len(source.Parameters) == 0 {
			continue
		}
		for _, legacy := range []bool{true, false} {
			for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, kind, legacy), func(t *testing.T) {
					prelude, expression := "", "ShortcutInput"
					if kind == "ActionOutput" {
						prelude, expression = "let notesInput=getVariable(ShortcutInput)\n", "notesInput"
						if legacy {
							prelude = "const notesInput=getVariable(ShortcutInput)\n"
						}
					} else if kind == "Variable" {
						prelude, expression = "var notesInput=getVariable(ShortcutInput)\n", "notesInput"
						if legacy {
							prelude, expression = "@notesInput=getVariable(ShortcutInput)\n", "@notesInput"
						}
					}
					values := map[string]string{}
					for _, p := range source.Parameters {
						values[p.Name] = expression
					}
					root, err := compileHybridSource(prelude+appleNotesTestCall(t, spec, legacy, values)+"\n", legacy)
					if err != nil {
						t.Fatal(err)
					}
					verify := func(graph map[string]any) int {
						index, params := appleMapsTestAction(t, graph, spec.identifier)
						native, _ := appleNotesTestOriginalAction(t, spec)
						if !reflect.DeepEqual(params["AppIntentDescriptor"], native.Descriptor) {
							t.Fatal("native descriptor changed", params)
						}
						allowed := map[string]bool{"UUID": true, "AppIntentDescriptor": true}
						for _, p := range source.Parameters {
							allowed[p.Name] = true
							profile := appleNotesTestProfile(t, p)
							appleNotesTestReferenceStateFor(t, native, p.Name, kind)
							body := appleMapsTestReferenceBody(t, params[p.Name], appleNotesTestTextCarrier(profile))
							if body["Type"] != kind {
								t.Fatal("native reference kind changed", p.Name, body)
							}
							if kind == "Variable" && body["VariableName"] != "notesInput" {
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
						for _, o := range p15NativeImportRoundTrip(t, "notes-ref-"+spec.name+"-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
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

func TestAppleNotesWorkflowsOptionalOmission(t *testing.T) {
	var count int
	for _, spec := range appleNotesTestSpecs {
		var _, original = appleNotesTestOriginalAction(t, spec)
		for _, field := range original.Parameters {
			if !field.IsOptional {
				continue
			}
			count++
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, field.Name, legacy), func(t *testing.T) {
					var root = appleNotesTestCompile(t, spec, legacy, map[string]string{field.Name: "nil"}, map[string]any{field.Name: nil})
					if legacy {
						appleNotesTestRoundTrip(t, spec, root, true)
					}
				})
			}
		}
	}
	if count != 21 {
		t.Fatalf("original optionality changed: %d", count)
	}
}

func TestAppleNotesWorkflowsInvalidArguments(t *testing.T) {
	for _, spec := range appleNotesTestSpecs {
		for _, field := range appleNotesTestFields(t, spec) {
			var profile = appleNotesTestProfile(t, field)
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, field.Name, legacy), func(t *testing.T) {
					var mode = string(MobileCompileModeV2)
					if legacy {
						mode = string(MobileCompileModeLegacy)
					}
					var bad = []string{"Ask", "Clipboard", "CurrentDate"}
					if !field.IsOptional {
						bad = append(bad, "nil")
					}
					switch {
					case profile == "entity" || profile == "file" || profile == "dynamicOption":
						bad = append(bad, strconv.Quote("not-a-native-value"), strconv.Quote(""), "7", "true", "[]", "{}")
					case profile == "arrayEntity" || profile == "arrayFile":
						bad = append(bad, strconv.Quote("not-a-native-array"), "7", "true", "[\"fabricated\"]", "{}")
					case strings.HasPrefix(profile, "enum:"):
						bad = append(bad, strconv.Quote("futureNotesOption"), "7", "true", "[]", "{}")
					case appleNotesTestTextCarrier(profile):
						bad = append(bad, "7", "true", "[]", "{}")
					case profile == "bool":
						bad = append(bad, "7", strconv.Quote("true"), "[]", "{}")
					}
					for _, value := range bad {
						var input = appleNotesTestCall(t, spec, legacy, map[string]string{field.Name: value}) + "\n"
						var result = compileForMobileMode(input, "Notes invalid argument", mode, false)
						if result.OK || result.Error == "" || result.Mode != mode || result.PlistBase64 != "" || result.SignedBase64 != "" {
							t.Fatalf("unqualified argument emitted artifact: %s\n%+v", input, result)
						}
					}
				})
			}
		}
	}
}

func TestAppleNotesWorkflowsDeclaredEnumSerialization(t *testing.T) {
	var count int
	for _, spec := range appleNotesTestSpecs {
		var native, _ = appleNotesTestOriginalAction(t, spec)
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
						var root = appleNotesTestCompile(t, spec, legacy, map[string]string{field.Key: strconv.Quote(value)}, map[string]any{field.Key: state.Serialized})
						if legacy {
							appleNotesTestRoundTrip(t, spec, root, true)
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

func TestAppleNotesWorkflowsOpaqueEnums(t *testing.T) {
	for _, spec := range appleNotesTestSpecs {
		var native, _ = appleNotesTestOriginalAction(t, spec)
		for _, field := range native.Parameters {
			if field.Profile != "enum" {
				continue
			}
			for _, variant := range []struct {
				name  string
				value any
			}{
				{"future-literal", "futureNotesOption"},
				{"future-envelope", map[string]any{"identifier": "futureNotesOption", "extra": true}},
			} {
				t.Run(spec.name+"/"+field.Key+"/"+variant.name, func(t *testing.T) {
					var root = appleNotesTestCompile(t, spec, true, nil, nil)
					var _, params = appleMapsTestAction(t, root, spec.identifier)
					params[field.Key] = variant.value
					for _, output := range p15NativeImportRoundTrip(t, "notes-opaque-"+spec.name+"-"+variant.name, root, plist.XMLFormat, plist.BinaryFormat) {
						var index, _ = appleMapsTestAction(t, output.compiled, spec.identifier)
						if output.fidelity == "hybrid" && (output.plan == nil || output.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
							t.Fatal("unqualified future option became a known natural enum", output.plan)
						}
					}
				})
			}
		}
	}
}

// Compare every emitted Notes parameter after classic decompilation.
// Boolean, text, file absence and array types remain exact; only the action's
// unreferenced UUID can vary in these single-action semantic cases.
func TestAppleNotesWorkflowsSemanticDecompile(t *testing.T) {
	cases := []struct{ intent, call string }{
		{"AppendToNoteLinkAction", "appendTextToNote(\"append\", ShortcutInput, \"\", nil, false, true)"},
		{"CreateNoteLinkAction", "makeNote(\"\", \"\", nil, false, false)"},
		{"InsertMentionLinkAction", "insertMentionInNote(nil, ShortcutInput)"},
		{"AddFileAttachmentLinkAction", "addFileToNote(nil, ShortcutInput, ShortcutInput, false)"},
		{"UpdateNoteIntent", "updateNote(\"\", [], false, ShortcutInput, nil)"},
		{"SetChecklistItemCheckedLinkActionv2", "setNotesChecklistItemsChecked(\"toggle\", [], nil, false)"},
		{"ShowNotesAppSearchResultsLinkAction", "searchNotes(\"Cherri — חיפוש <&> 🙂\")"},
	}
	for _, tc := range cases {
		t.Run(tc.intent, func(t *testing.T) {
			var spec appleNotesTestSpec
			for _, candidate := range appleNotesTestSpecs {
				if candidate.intent == tc.intent {
					spec = candidate
				}
			}
			root, err := compileHybridSource(tc.call+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			_, expected := appleMapsTestAction(t, root, spec.identifier)
			data, err := plist.Marshal(root, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			input := filepath.Join(dir, "original.shortcut")
			if err = os.WriteFile(input, data, 0600); err != nil {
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
					_, actual := appleMapsTestAction(t, back, spec.identifier)
					want, got := clonePlistMapDeep(expected), clonePlistMapDeep(actual)
					delete(want, "UUID")
					delete(got, "UUID")
					if !reflect.DeepEqual(want, got) {
						t.Fatalf("semantic decompiler changed typed Notes parameters\nwant=%#v\ngot=%#v\n%s", want, got, result.FinalSource)
					}
				})
			}
		})
	}
}

func TestAppleNotesNativeAvailabilityBoundaries(t *testing.T) {
	for _, spec := range appleNotesTestSpecs {
		_, original := appleNotesTestOriginalAction(t, spec)
		for platform, annotation := range original.AvailabilityAnnotations {
			target := map[string]string{"LNPlatformNameIOS": "ios", "LNPlatformNameMACOS": "macos", "LNPlatformNameVISIONOS": "visionos", "LNPlatformNameWATCHOS": "watchos", "LNPlatformNameTVOS": "tvos"}[platform]
			if target == "" {
				continue
			}
			var cases []struct {
				version string
				ok      bool
			}
			if annotation["obsoletedVersion"] == "*" {
				cases = append(cases, struct {
					version string
					ok      bool
				}{"27", false})
			} else if version, ok := annotation["introducedVersion"].(string); ok && version != "*" {
				cases = append(cases, struct {
					version string
					ok      bool
				}{version, true})
				major, err := strconv.Atoi(strings.Split(version, ".")[0])
				if err != nil {
					t.Fatal(err)
				}
				cases = append(cases, struct {
					version string
					ok      bool
				}{strconv.Itoa(major - 1), false})
			}
			for _, tc := range cases {
				t.Run(spec.name+"/"+target+"/"+tc.version, func(t *testing.T) {
					input := "shortcut \"Notes target boundary\" {\ntarget: " + strconv.Quote(target) + "\nminVersion: " + strconv.Quote(tc.version) + "\n}\n" + appleNotesTestCall(t, spec, false, nil) + "\n"
					result := compileForMobileMode(input, "Notes target boundary", string(MobileCompileModeV2), false)
					if result.OK != tc.ok {
						t.Fatalf("original availability boundary changed: %+v\n%s", result, input)
					}
					if !tc.ok && (result.Error == "" || result.PlistBase64 != "" || result.SignedBase64 != "") {
						t.Fatal("excluded target emitted artifact", result)
					}
				})
			}
		}
	}
}

func appleNotesTestReferenceStateFor(t *testing.T, action appleNotesTestNativeAction, key, kind string) appleNotesTestState {
	t.Helper()
	for _, field := range action.Parameters {
		if field.Key == key {
			for _, state := range field.States {
				if strings.HasPrefix(state.Name, kind+"-") {
					return appleNotesTestStateFor(t, action, key, state.Name)
				}
			}
		}
	}
	t.Fatal("missing original qualified reference", key, kind)
	return appleNotesTestState{}
}

func TestAppleNotesWorkflowUIFlags(t *testing.T) {
	var count int
	for _, spec := range appleNotesTestSpecs {
		for _, field := range appleNotesTestFields(t, spec) {
			if field.Name == "OpenWhenRun" {
				count++
				for _, legacy := range []bool{true, false} {
					for _, value := range []bool{false, true} {
						t.Run(fmt.Sprintf("%s/legacy_%t/value_%t", spec.name, legacy, value), func(t *testing.T) {
							root := appleNotesTestCompile(t, spec, legacy, map[string]string{"OpenWhenRun": strconv.FormatBool(value)}, map[string]any{"OpenWhenRun": value})
							if legacy {
								appleNotesTestRoundTrip(t, spec, root, true)
							}
						})
					}
				}
			}
		}
	}
	if count != 7 {
		t.Fatal("registered OpenWhenRun count changed", count)
	}
}
func TestAppleNotesLegacyAliasesRemainDistinct(t *testing.T) {
	for _, tc := range []struct {
		name, source, identifier string
		keys                     []string
	}{
		{"appendNote", "appendNote(\"existing note\", \"existing text\")", "is.workflow.actions.appendnote", []string{"WFNote", "WFInput"}},
		{"openNote", "openNote(ShortcutInput)", "is.workflow.actions.shownote", []string{"WFInput"}},
		{"showQuickNote", "showQuickNote()", "com.apple.mobilenotes.ShowQuickNoteIntent", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource("#include 'actions/documents'\n"+tc.source+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			_, params := appleMapsTestAction(t, root, tc.identifier)
			if _, found := params["AppIntentDescriptor"]; found {
				t.Fatal("new descriptor changed an original legacy form")
			}
			for _, key := range tc.keys {
				if _, found := params[key]; !found {
					t.Fatal("lost original Legacy parameter", key)
				}
			}
			for key := range params {
				if appleNotesWorkflowParameterProfile(tc.identifier, key) != "" {
					t.Fatal("new field leaked into an old form", key)
				}
			}
		})
	}
}
