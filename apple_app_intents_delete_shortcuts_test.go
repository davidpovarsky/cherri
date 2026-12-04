package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// The original private workflows remain outside Git. This fixture retains only
// native identity constants, source hashes and parameter shapes. UUIDs and names
// in the compositions below come from the original compiler, never the corpus.
type appleDeleteShortcutsObservation struct {
	ObservationKind       string
	RuntimeExecution      string
	PrivateValuesIncluded bool
	Source                struct {
		ManifestIndex int
		SHA256        string
	}
	Metadata struct {
		MacOS, PublicRegistry struct{ Path, SHA256 string }
		IOS                   struct {
			SimulatorLaunch string
			Action          struct {
				Intent       string
				Capabilities []any
				Discoverable struct {
					AssistantOnly  bool
					IsDiscoverable bool
				}
				Types        []any
				Availability map[string]any
			}
		}
	}
	Records []struct {
		ActionIndex        int
		OuterIdentifier    string
		ObservedDescriptor map[string]any
		ParameterKeys      []string
		ParameterShapes    map[string]any
	}
}

func readAppleDeleteShortcutsObservation(t *testing.T) appleDeleteShortcutsObservation {
	t.Helper()
	data, err := os.ReadFile("testdata/apple-app-intents-native/corpus/delete-shortcuts-observation.json")
	if err != nil {
		t.Fatal(err)
	}
	var observed appleDeleteShortcutsObservation
	if err := json.Unmarshal(data, &observed); err != nil {
		t.Fatal(err)
	}
	if observed.ObservationKind != "sanitized-native-shortcut-parameter-shapes" ||
		observed.RuntimeExecution != "NOT_RUN" || observed.PrivateValuesIncluded ||
		observed.Source.ManifestIndex != 26 ||
		observed.Source.SHA256 != "5a356f0a0e93a14a8242f6c9880fc3add2706966c085d58b9bfaa42907c7d351" ||
		len(observed.Records) != 2 ||
		observed.Records[0].ActionIndex != 447 || observed.Records[1].ActionIndex != 452 {
		t.Fatal("native shape evidence lost its source or privacy boundary")
	}
	return observed
}

func TestAppleDeleteShortcutsCatalog(t *testing.T) {
	observed := readAppleDeleteShortcutsObservation(t)
	loadTestStandardActions()
	schema.ResetDefaultRegistry()
	definition := actions["deleteShortcuts"]
	if definition == nil {
		t.Fatal("canonical deletion action missing")
	}
	setCurrentAction("deleteShortcuts", definition)
	for _, record := range observed.Records {
		if getFullActionIdentifier() != record.OuterIdentifier ||
			!reflect.DeepEqual(appIntentDescriptor(definition.appIntent)["AppIntentDescriptor"], record.ObservedDescriptor) {
			t.Fatal("canonical native identity differs from original records")
		}
		if !reflect.DeepEqual(record.ParameterKeys, []string{"AppIntentDescriptor", "UUID", "entities"}) {
			t.Fatal("unobserved native parameter was introduced")
		}
	}
	if len(definition.parameters) != 1 || definition.outputType != "" ||
		definition.macOnly || definition.nonMacOnly || definition.minVersion != 0 ||
		definition.maxVersion != 0 || len(definition.platformVersions) != 0 {
		t.Fatal("invented parameter, output or numerical platform bound")
	}
	p := definition.parameters[0]
	if p.name != "shortcuts" || p.key != "entities" || p.validType != Arr || p.optional ||
		p.defaultValue != nil || p.literal || p.ref || p.infinite {
		t.Fatal("required native entity-array contract changed")
	}

	raw, err := os.ReadFile(observed.Metadata.MacOS.Path)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != observed.Metadata.MacOS.SHA256 {
		t.Fatal("original macOS metadata hash changed")
	}
	var original []struct {
		ShortcutActionIdentifier string
		Discoverable             bool
		Parameters               []struct {
			Name      string
			Optional  *bool
			ValueType any
		}
		Availability map[string]any
	}
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, native := range original {
		if native.ShortcutActionIdentifier != "com.apple.shortcuts.DeleteWorkflowAction" {
			continue
		}
		found = true
		if !native.Discoverable || len(native.Parameters) != 1 ||
			native.Parameters[0].Name != "entities" || native.Parameters[0].Optional == nil ||
			*native.Parameters[0].Optional {
			t.Fatal("requiredness differs from original declared metadata")
		}
		ios := observed.Metadata.IOS
		if ios.SimulatorLaunch != "NOT_PERFORMED" || ios.Action.Intent != "DeleteWorkflowAction" ||
			!ios.Action.Discoverable.IsDiscoverable || ios.Action.Discoverable.AssistantOnly ||
			len(ios.Action.Capabilities) != 0 || len(ios.Action.Types) != 1 ||
			!reflect.DeepEqual(ios.Action.Types[0], native.Parameters[0].ValueType) ||
			!reflect.DeepEqual(ios.Action.Availability, native.Availability) {
			t.Fatal("independent iOS metadata disagrees with the native type/availability")
		}
		array := debugParamMap(debugParamMap(native.Parameters[0].ValueType)["array"])
		wrapper := debugParamMap(array["wrapper"])
		member := debugParamMap(debugParamMap(wrapper["memberValueType"])["entity"])
		if debugParamMap(member["wrapper"])["typeName"] != "WFWorkflowReference" {
			t.Fatal("native entity-array member type changed")
		}
	}
	if !found {
		t.Fatal("native requiredness evidence missing")
	}

	raw, err = os.ReadFile(observed.Metadata.PublicRegistry.Path)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != observed.Metadata.PublicRegistry.SHA256 {
		t.Fatal("independent original registry hash changed")
	}
	var registry struct {
		Actions map[string]struct {
			Identifier, AppIntentIdentifier, Classification string
			Hidden, Configuration                           bool
			OutputTypes                                     []string
		}
	}
	if err := json.Unmarshal(raw, &registry); err != nil {
		t.Fatal(err)
	}
	entry, ok := registry.Actions["com.apple.shortcuts.DeleteWorkflowAction"]
	if !ok || entry.Identifier != "com.apple.shortcuts.DeleteWorkflowAction" ||
		entry.AppIntentIdentifier != "DeleteWorkflowAction" ||
		entry.Classification != "apple_link_runnable" || entry.Hidden || entry.Configuration ||
		!reflect.DeepEqual(entry.OutputTypes, []string{"none"}) {
		t.Fatal("missing public native registration or native output contract")
	}
	count := 0
	for _, entry := range buildActionCatalog() {
		if entry.ShortcutIdentifier == "com.apple.shortcuts.DeleteWorkflowAction" {
			count++
			if entry.Name != "deleteShortcuts" || entry.AppIntent == nil ||
				!strings.Contains(entry.Description, "Literal entities and lists are not supported") {
				t.Fatal("catalog lost the supported authoring boundary")
			}
		}
	}
	if count != 1 {
		t.Fatal("duplicate canonical native identity")
	}
	generated, ok := schema.DefaultRegistry().LookupAction("deleteShortcuts")
	if !ok || generated.AppleIdentifier != "com.apple.shortcuts.DeleteWorkflowAction" {
		t.Fatal("original generated schema omitted the new callable")
	}
}

func appleDeleteShortcutsSource(legacy, alias bool) string {
	prefix, declaration := "", "let"
	if legacy {
		prefix, declaration = "#include 'actions/shortcuts'\n", "const"
	}
	source := prefix + declaration + " selected = getShortcuts()\n"
	name := "selected"
	if alias {
		source += declaration + " selectedAlias = selected\n"
		name = "selectedAlias"
	}
	return source + "deleteShortcuts(" + name + ")\n"
}

func assertAppleDeleteNativeShape(t *testing.T, path string, expected, actual any) {
	t.Helper()
	shape := debugParamMap(expected)
	switch shape["type"] {
	case "string":
		value, ok := actual.(string)
		if !ok {
			t.Fatalf("%s must retain its observed string type", path)
		}
		if token, present := shape["nativeWireToken"]; present && token != value {
			t.Fatalf("%s native wire token changed", path)
		}
	case "dictionary":
		fields, values := debugParamMap(shape["fields"]), debugParamMap(actual)
		if len(fields) != len(values) {
			t.Fatalf("%s native dictionary keys changed", path)
		}
		for key, child := range fields {
			value, present := values[key]
			if !present {
				t.Fatalf("%s missing native key %s", path, key)
			}
			assertAppleDeleteNativeShape(t, path+"."+key, child, value)
		}
	default:
		t.Fatalf("unsupported evidence shape: %s", path)
	}
}

func TestAppleDeleteShortcutsDynamicInputAndRoundTrip(t *testing.T) {
	observed := readAppleDeleteShortcutsObservation(t)
	for _, legacy := range []bool{true, false} {
		for _, variant := range []string{"direct", "alias", "inline"} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, variant), func(t *testing.T) {
				source := appleDeleteShortcutsSource(legacy, variant == "alias")
				if variant == "inline" {
					source = "deleteShortcuts(getShortcuts())\n"
					if legacy {
						source = "#include 'actions/shortcuts'\n" + source
					}
				}
				compiled, err := compileBuildProfileFixture(t, source, legacy, BuildProfileRelease)
				if err != nil {
					t.Fatal(err)
				}
				var producer, previousOutput any
				found := false
				for _, action := range compiled {
					switch action.WFWorkflowActionIdentifier {
					case "is.workflow.actions.getmyworkflows":
						producer = action.WFWorkflowActionParameters["UUID"]
					case "com.apple.shortcuts.DeleteWorkflowAction":
						found = true
						params := action.WFWorkflowActionParameters
						if len(params) != 3 ||
							!reflect.DeepEqual(params["AppIntentDescriptor"], observed.Records[0].ObservedDescriptor) {
							t.Fatal("native descriptor/parameter set changed")
						}
						for _, record := range observed.Records {
							for key, shape := range record.ParameterShapes {
								assertAppleDeleteNativeShape(t, key, shape, params[key])
							}
						}
						token := debugParamMap(params["entities"])
						value := debugParamMap(token["Value"])
						if producer == nil || producer == "" || params["UUID"] == producer ||
							value["OutputUUID"] != previousOutput || value["OutputName"] == "" {
							t.Fatal("original compiler action-output linkage was lost")
						}
					}
					if action.WFWorkflowActionIdentifier != "com.apple.shortcuts.DeleteWorkflowAction" && action.WFWorkflowActionParameters["UUID"] != nil {
						previousOutput = action.WFWorkflowActionParameters["UUID"]
					}
				}
				if !found {
					t.Fatal("deletion action was not emitted")
				}
				workflow, err := compileHybridSource(source, legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15AssignmentReferenceGraphError(workflow); err != nil {
					t.Fatal(err)
				}
				for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
					t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
						raw := buildNativePlistBytes(t, workflow, format)
						doc, err := DecodeNativeShortcutDocument(raw)
						if err != nil {
							t.Fatal(err)
						}
						plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "synthetic-delete-shortcuts-action-output", true)
						if err != nil {
							t.Fatal(err)
						}
						named := 0
						nativeRows := workflow["WFWorkflowActions"].([]any)
						for _, decision := range plan.Decisions {
							if decision.ActionIndex < 0 || decision.ActionIndex >= len(nativeRows) {
								t.Fatal("import decision lost its original action index")
							}
							if debugParamMap(nativeRows[decision.ActionIndex])["WFWorkflowActionIdentifier"] != "com.apple.shortcuts.DeleteWorkflowAction" {
								continue
							}
							named++
							if decision.Classification != "NATURAL_VERIFIED" {
								t.Fatalf("supported deletion input lost named import: %+v", decision)
							}
						}
						if named != 1 {
							t.Fatal("new deletion action was not classified exactly once")
						}
					})
				}
			})
		}
	}
}

func TestAppleDeleteShortcutsRejectsUnsupportedAuthoring(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		for _, tc := range []struct {
			name, call string
			constant   bool
		}{
			{"missing", "deleteShortcuts()\n", false},
			{"nil", "deleteShortcuts(nil)\n", false},
			{"literal-array", "deleteShortcuts([])\n", false},
			{"literal-entity", "deleteShortcuts({\"identifier\": \"synthetic\"})\n", false},
			{"scalar", "deleteShortcuts(\"synthetic\")\n", false},
			{"ask", "deleteShortcuts(Ask)\n", false},
			{"shortcut-input", "deleteShortcuts(ShortcutInput)\n", false},
			{"constant-literal-array", "deleteShortcuts(selected)\n", true},
			{"extra", "deleteShortcuts([], [])\n", false},
		} {
			if tc.name == "constant-literal-array" && !legacy {
				continue // The V2 snapshot is qualified separately as an action-output reference.
			}
			t.Run(fmt.Sprintf("%s/legacy=%t", tc.name, legacy), func(t *testing.T) {
				source, mode := tc.call, string(MobileCompileModeV2)
				declaration := "let"
				if legacy {
					mode, declaration = string(MobileCompileModeLegacy), "const"
				}
				if tc.constant {
					source = declaration + " selected = []\n" + source
				}
				response := compileForMobileMode(source, "Synthetic deletion rejection", mode, false)
				if response.OK || response.Error == "" || response.PlistBase64 != "" || response.SignedBase64 != "" {
					t.Fatalf("unsupported authoring escaped the original compiler boundary: %s", tc.name)
				}
			})
		}
	}
}

func TestAppleDeleteShortcutsRejectsHiddenReferenceKinds(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		for _, tc := range []struct {
			name, legacyPrefix, v2Prefix, legacyValue, v2Value string
			legacyOnly                                         bool
		}{
			{"mutable", "@selected = getShortcuts()\n", "var selected = getShortcuts()\n", "@selected", "selected", false},
			{"mutable-alias", "@selected = getShortcuts()\nconst alias = @selected\n", "var selected = getShortcuts()\nlet alias = selected\n", "alias", "alias", true},
			{"coerced-alias", "const selected = getShortcuts()\nconst alias = selected.text\n", "let selected = getShortcuts()\nlet alias = selected.text\n", "alias", "alias", false},
			{"selected-alias", "const selected = getShortcuts()\nconst alias = selected['Name']\n", "", "alias", "", true},
			{"transitive-coerced-alias", "const selected = getShortcuts()\nconst first = selected.text\nconst alias = first\n", "let selected = getShortcuts()\nlet first = selected.text\nlet alias = first\n", "alias", "alias", false},
		} {
			if tc.legacyOnly && !legacy {
				continue // V2 snapshots are qualified separately; this selector spelling is Legacy-only.
			}
			t.Run(fmt.Sprintf("%s/legacy=%t", tc.name, legacy), func(t *testing.T) {
				prefix, value, mode := tc.v2Prefix, tc.v2Value, string(MobileCompileModeV2)
				if legacy {
					prefix, value, mode = "#include 'actions/shortcuts'\n"+tc.legacyPrefix, tc.legacyValue, string(MobileCompileModeLegacy)
				}
				// The producer/alias must compile independently. A syntax or unrelated
				// binding failure cannot satisfy the new action's rejection oracle.
				control := compileForMobileMode(prefix+"getVariable("+value+")\n", "Supported reference producer", mode, false)
				if !control.OK || control.PlistBase64 == "" {
					t.Fatalf("reference control must compile before testing rejection: %s", control.Error)
				}
				response := compileForMobileMode(prefix+"deleteShortcuts("+value+")\n", "Unsupported deletion reference", mode, false)
				if response.OK || response.Error == "" || response.PlistBase64 != "" || response.SignedBase64 != "" {
					t.Fatal("unsupported reference escaped the new action boundary")
				}
				if legacy {
					if tc.name == "transitive-coerced-alias" {
						if !strings.Contains(response.Error, "Invalid variable value") ||
							!strings.Contains(response.Error, "for argument 'shortcuts' (array)") {
							t.Fatalf("transitive coercion lost its original type-error boundary: %s", response.Error)
						}
					} else if !strings.Contains(response.Error, "deleteShortcuts expects the output of a shortcut-producing action") {
						t.Fatalf("Legacy rejection did not exercise the action-local check: %s", response.Error)
					}
				}
			})
		}
	}
}

func TestAppleDeleteShortcutsV2MaterializedInputs(t *testing.T) {
	observed := readAppleDeleteShortcutsObservation(t)
	for _, tc := range []struct {
		name, source, firstIdentifier string
	}{
		{"constant-literal-array", "let selected = []\ndeleteShortcuts(selected)\n", "is.workflow.actions.nothing"},
		{"mutable-alias", "var selected = getShortcuts()\nlet alias = selected\ndeleteShortcuts(alias)\n", "is.workflow.actions.getmyworkflows"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// These existing V2 bindings materialize an immutable Get Variable
			// snapshot. Its plain ActionOutput attachment is supported; this does
			// not prove the runtime contents are Shortcut entities or execute them.
			workflow, err := compileHybridSource(tc.source, false)
			if err != nil {
				t.Fatal(err)
			}
			if err := p15AssignmentReferenceGraphError(workflow); err != nil {
				t.Fatal(err)
			}
			rows := workflow["WFWorkflowActions"].([]any)
			expected := []string{
				tc.firstIdentifier, "is.workflow.actions.setvariable", "is.workflow.actions.getvariable",
				"com.apple.shortcuts.DeleteWorkflowAction", "is.workflow.actions.nothing",
			}
			if len(rows) != len(expected) {
				t.Fatal("original snapshot/control/Nothing graph changed")
			}
			for i, identifier := range expected {
				if debugParamMap(rows[i])["WFWorkflowActionIdentifier"] != identifier {
					t.Fatalf("original materialized action %d changed", i)
				}
			}
			params := debugParamMap(debugParamMap(rows[3])["WFWorkflowActionParameters"])
			snapshot := debugParamMap(debugParamMap(rows[2])["WFWorkflowActionParameters"])
			if len(params) != 3 ||
				!reflect.DeepEqual(params["AppIntentDescriptor"], observed.Records[0].ObservedDescriptor) {
				t.Fatal("materialization changed the original deletion descriptor or keys")
			}
			for _, record := range observed.Records {
				for key, shape := range record.ParameterShapes {
					assertAppleDeleteNativeShape(t, key, shape, params[key])
				}
			}
			value := debugParamMap(debugParamMap(params["entities"])["Value"])
			if snapshot["UUID"] == nil || value["OutputUUID"] != snapshot["UUID"] ||
				value["OutputName"] != snapshot["CustomOutputName"] {
				t.Fatal("deletion lost its immutable snapshot producer")
			}
			captured := debugParamMap(debugParamMap(snapshot["WFVariable"])["Value"])
			setter := debugParamMap(debugParamMap(rows[1])["WFWorkflowActionParameters"])
			if captured["Type"] != "Variable" || len(captured) != 2 ||
				captured["VariableName"] != setter["WFVariableName"] {
				t.Fatal("original snapshot source binding changed")
			}
			for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
				t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
					doc, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, workflow, format))
					if err != nil {
						t.Fatal(err)
					}
					plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "synthetic-materialized-delete-"+tc.name, true)
					if err != nil {
						t.Fatal(err)
					}
					named := 0
					for _, decision := range plan.Decisions {
						if decision.ActionIndex == 3 {
							named++
							if decision.Classification != "NATURAL_VERIFIED" {
								t.Fatal("plain snapshot output lost named deletion import")
							}
						}
					}
					if named != 1 {
						t.Fatal("materialized deletion action was not classified exactly once")
					}
				})
			}
		})
	}
}

func TestAppleDeleteShortcutsUnsupportedNativeShapesRemainLossless(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"literal-entity-array", []any{map[string]any{"identifier": "synthetic entity"}}},
		{"literal-entity", map[string]any{"identifier": "synthetic entity"}},
		{"ask", map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Ask"}}},
		{"coerced-attachment", nil},
		{"mutable-attachment", map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Variable", "VariableName": "synthetic"}}},
		{"global-attachment", map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ExtensionInput"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			compiled, err := compileBuildProfileFixture(t, appleDeleteShortcutsSource(true, false), true, BuildProfileRelease)
			if err != nil {
				t.Fatal(err)
			}
			var nativeActions []any
			for _, action := range compiled {
				if action.WFWorkflowActionIdentifier == "com.apple.shortcuts.DeleteWorkflowAction" {
					// Deliberate synthetic negative states, not Apple observations.
					if tc.name == "coerced-attachment" {
						token := debugParamMap(action.WFWorkflowActionParameters["entities"])
						value := debugParamMap(token["Value"])
						value["Aggrandizements"] = []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"}}
						token["Value"] = value
						action.WFWorkflowActionParameters["entities"] = token
					} else {
						action.WFWorkflowActionParameters["entities"] = tc.value
					}
				}
				nativeActions = append(nativeActions, map[string]any{
					"WFWorkflowActionIdentifier": action.WFWorkflowActionIdentifier,
					"WFWorkflowActionParameters": action.WFWorkflowActionParameters,
				})
			}
			for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
				t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
					doc, _ := semBuildDocFromActions(t, nativeActions, format)
					plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "synthetic-unsupported-delete-"+tc.name, true)
					if err != nil {
						t.Fatal(err)
					}
					if len(plan.Decisions) != len(nativeActions) ||
						plan.Decisions[len(plan.Decisions)-1].Classification == "NATURAL_VERIFIED" {
						t.Fatal("unsupported entity input was silently promoted to named authoring")
					}
				})
			}
		})
	}
}
