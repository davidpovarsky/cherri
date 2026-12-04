package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"howett.net/plist"
)

// The fixture contains original bundled-action metadata and the previous
// canonical catalog. It is not an Apple-serialized or executed workflow.
// Every compiled workflow and invalid-native mutation below is synthetic.
type appleBuiltinEnumFixture struct {
	Kind   string
	Source struct {
		Platform, Version, Build                                                       string
		NativeJSONSHA256                                                               string
		NativeJSONBytes, NativeDefinitionCount                                         int
		RuntimeExecuted, ActionSerializationObserved, IOSPerOptionAvailabilityVerified bool
	}
	NativeDefinitions map[string]struct {
		Identifier string
		Definition struct {
			ActionClass string
			Parameters  []struct {
				Class, Key string
				Items      []string
			}
		}
	}
	PreviousCatalog struct {
		SourceCommit, SHA256 string
		Actions              []map[string]any
	}
}

func appleBuiltinEnumMetadata(t *testing.T) appleBuiltinEnumFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-builtin-enums-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleBuiltinEnumFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	s := fixture.Source
	if fixture.Kind != "original-bundled-action-definitions" ||
		s.Platform != "macOS" || s.Version != "27.0" || s.Build != "26A428" ||
		s.NativeJSONSHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" ||
		s.NativeJSONBytes != 665829 || s.NativeDefinitionCount != 432 ||
		s.RuntimeExecuted || s.ActionSerializationObserved || s.IOSPerOptionAvailabilityVerified {
		t.Fatal("original metadata identity or evidence tier changed")
	}
	if fixture.PreviousCatalog.SourceCommit != "ffa37ee1a03047ed5a904e563d04485cecc147f4" ||
		fixture.PreviousCatalog.SHA256 != "ae688ec325c5e61d24f6917d59d3cc6dd3c1d5d43c781ca1894084d77f2ce7f3" ||
		len(fixture.PreviousCatalog.Actions) != 2 || len(fixture.NativeDefinitions) != 2 {
		t.Fatal("previous canonical contract evidence changed")
	}
	return fixture
}

func appleBuiltinEnumStrings(t *testing.T, value any) []string {
	t.Helper()
	values, ok := value.([]any)
	if !ok {
		t.Fatalf("expected enum array, got %T", value)
	}
	result := make([]string, len(values))
	for i, item := range values {
		s, ok := item.(string)
		if !ok {
			t.Fatalf("enum item %d is %T", i, item)
		}
		result[i] = s
	}
	return result
}

func appleBuiltinEnumSorted(values []string) []string {
	result := append([]string(nil), values...)
	sort.Strings(result)
	return result
}

func appleBuiltinCalculationCorrections() []struct{ name, before, after string } {
	return []struct{ name, before, after string }{
		{"cube", "х^3", "x^3"},
		{"power", "x^у", "x^y"},
		{"natural_logarithm", "In(x)", "ln(x)"},
		{"cosine", "cos(X)", "cos(x)"},
	}
}

func TestAppleBuiltinEnumCatalog(t *testing.T) {
	fixture := appleBuiltinEnumMetadata(t)
	entries, registry := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, previous := range fixture.PreviousCatalog.Actions {
		name, ok := previous["name"].(string)
		if !ok {
			t.Fatal("previous action name is missing")
		}
		t.Run(name, func(t *testing.T) {
			action, ok := catalog[name]
			if !ok {
				t.Fatal("canonical callable disappeared")
			}
			native := fixture.NativeDefinitions[name]
			if action.ShortcutIdentifier != native.Identifier {
				t.Fatal("native identity changed")
			}
			raw, err := json.Marshal(action)
			if err != nil {
				t.Fatal(err)
			}
			var current map[string]any
			if err := json.Unmarshal(raw, &current); err != nil {
				t.Fatal(err)
			}
			parameters, ok := current["parameters"].([]any)
			if !ok || len(parameters) == 0 {
				t.Fatal("canonical parameters missing")
			}
			oldParameters, ok := previous["parameters"].([]any)
			if !ok || len(oldParameters) != len(parameters) {
				t.Fatal("parameter count changed")
			}
			parameter, ok := parameters[0].(map[string]any)
			if !ok {
				t.Fatal("canonical enum parameter missing")
			}
			oldParameter, ok := oldParameters[0].(map[string]any)
			if !ok {
				t.Fatal("previous enum parameter missing")
			}
			currentValues := appleBuiltinEnumStrings(t, parameter["enumValues"])
			oldValues := appleBuiltinEnumStrings(t, oldParameter["enumValues"])
			var nativeValues []string
			for _, p := range native.Definition.Parameters {
				if p.Key == parameter["key"] {
					if p.Class != "WFEnumerationParameter" {
						t.Fatal("native choice parameter class changed")
					}
					nativeValues = p.Items
				}
			}
			if len(nativeValues) == 0 || !reflect.DeepEqual(
				appleBuiltinEnumSorted(currentValues), appleBuiltinEnumSorted(nativeValues)) {
				t.Fatalf("canonical enum differs from original native Items: %q != %q", currentValues, nativeValues)
			}
			enumName, ok := parameter["enum"].(string)
			if !ok {
				t.Fatal("enum reference missing")
			}
			generated, ok := registry.LookupEnum(enumName)
			if !ok || !reflect.DeepEqual(generated, currentValues) {
				t.Fatal("original generated V2 schema did not receive the canonical choices")
			}

			switch name {
			case "calculate":
				if native.Definition.ActionClass != "WFCalculateAction" || len(oldValues) != 15 {
					t.Fatal("original Calculate contract changed")
				}
				expected := append([]string(nil), oldValues...)
				replacements := map[string]string{}
				for _, change := range appleBuiltinCalculationCorrections() {
					replacements[change.before] = change.after
				}
				preserved, corrected := 0, 0
				for i, value := range expected {
					if replacement, exists := replacements[value]; exists {
						expected[i] = replacement
						corrected++
					} else {
						preserved++
					}
				}
				if corrected != 4 || preserved != 11 || !reflect.DeepEqual(expected, currentValues) {
					t.Fatal("the four spellings or eleven existing choices were not preserved exactly")
				}
			case "getDeviceDetail":
				if native.Definition.ActionClass != "WFGetDeviceDetailsAction" || len(oldValues) != 10 {
					t.Fatal("original Get Device Details contract changed")
				}
				old := map[string]bool{}
				for _, value := range oldValues {
					old[value] = true
				}
				var preserved, added []string
				for _, value := range currentValues {
					if old[value] {
						preserved = append(preserved, value)
					} else {
						added = append(added, value)
					}
				}
				if !reflect.DeepEqual(preserved, oldValues) ||
					!reflect.DeepEqual(added, []string{"System Build Number", "Device Is Locked"}) {
					t.Fatal("the two observed additions changed existing device choices or their relative order")
				}
			default:
				t.Fatal("unrelated action entered the fixture")
			}
			// Only this enum's choice data may differ. This compares the complete
			// old signature, wire keys, defaults, output, static values and platform
			// contract without mutating the canonical definitions.
			parameter["enumValues"] = oldParameter["enumValues"]
			if !reflect.DeepEqual(current, previous) {
				t.Fatal("a non-enum portion of the canonical action contract changed")
			}
		})
	}
}

func appleBuiltinEnumSource(name, choice string, legacy bool) string {
	category, call := "device", fmt.Sprintf("getDeviceDetail(%q)", choice)
	if name == "calculate" {
		category, call = "math", fmt.Sprintf("calculate(%q, 2)", choice)
		if choice == "x^y" || choice == "Modulus" {
			if legacy {
				call = fmt.Sprintf("calculate(%q, 7, 3)", choice)
			} else {
				call = fmt.Sprintf("calculate(%q, 7, operandTwo: 3)", choice)
			}
		}
	}
	if legacy {
		return "#include 'actions/" + category + "'\n" + call + "\n"
	}
	return call + "\n"
}

func appleBuiltinEnumParameters(t *testing.T, root map[string]any, name string) map[string]any {
	t.Helper()
	identifier := "is.workflow.actions.getdevicedetails"
	if name == "calculate" {
		identifier = "is.workflow.actions.math"
	}
	rows, ok := root["WFWorkflowActions"].([]any)
	if !ok {
		t.Fatal("compiled workflow action array missing")
	}
	var parameters map[string]any
	count := 0
	for _, row := range rows {
		action, ok := row.(map[string]any)
		if !ok {
			t.Fatal("compiled action is not a native dictionary")
		}
		if action["WFWorkflowActionIdentifier"] != identifier {
			continue
		}
		count++
		parameters, ok = action["WFWorkflowActionParameters"].(map[string]any)
		if !ok {
			t.Fatal("explicit native enum parameter dictionary missing")
		}
	}
	if count != 1 {
		t.Fatalf("expected one %s native action; got %d", name, count)
	}
	return parameters
}

func assertAppleBuiltinEnumChoice(t *testing.T, root map[string]any, name, choice string) {
	t.Helper()
	params := appleBuiltinEnumParameters(t, root, name)
	key := "WFDeviceDetail"
	allowed := map[string]bool{"WFDeviceDetail": true, "UUID": true, "CustomOutputName": true}
	if name == "calculate" {
		key = "WFScientificMathOperation"
		allowed = map[string]bool{"WFScientificMathOperation": true, "WFInput": true,
			"WFMathOperation": true, "WFScientificMathOperand": true, "WFMathOperand": true,
			"UUID": true, "CustomOutputName": true}
		if params["WFMathOperation"] != "…" {
			t.Fatal("original scientific-operation discriminator changed")
		}
		if _, present := params["WFInput"]; !present {
			t.Fatal("required numeric input disappeared")
		}
		scientific, sPresent := params["WFScientificMathOperand"]
		ordinary, oPresent := params["WFMathOperand"]
		wantsOperand := choice == "x^y" || choice == "Modulus"
		// These tests preserve the original action-specific second-operand
		// encoding; the enum patch does not modify that existing mechanism.
		if sPresent != wantsOperand || oPresent != wantsOperand ||
			(wantsOperand && !plistValuesStrictlyEqual(scientific, ordinary)) {
			t.Fatal("existing scientific operand presence or native mirror changed")
		}
	}
	value, ok := params[key].(string)
	if !ok || value != choice {
		t.Fatalf("native enum string/type changed: %#v != %q", params[key], choice)
	}
	for k := range params {
		if !allowed[k] {
			t.Fatalf("unrelated native parameter introduced: %s", k)
		}
	}
}

func TestAppleBuiltinEnumCompileAndRoundTrip(t *testing.T) {
	cases := []struct {
		name, callable, choice string
		roundTrip              bool
	}{}
	for _, change := range appleBuiltinCalculationCorrections() {
		cases = append(cases, struct {
			name, callable, choice string
			roundTrip              bool
		}{
			change.name, "calculate", change.after, true})
	}
	cases = append(cases,
		struct {
			name, callable, choice string
			roundTrip              bool
		}{"system_build", "getDeviceDetail", "System Build Number", true},
		struct {
			name, callable, choice string
			roundTrip              bool
		}{"locked", "getDeviceDetail", "Device Is Locked", true},
		struct {
			name, callable, choice string
			roundTrip              bool
		}{"existing_modulus", "calculate", "Modulus", false})
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				root, err := compileHybridSource(appleBuiltinEnumSource(tc.callable, tc.choice, legacy), legacy)
				if err != nil {
					t.Fatal(err)
				}
				assertAppleBuiltinEnumChoice(t, root, tc.callable, tc.choice)
				if !tc.roundTrip {
					return
				}
				for _, observed := range p15NativeImportRoundTrip(t, "builtin-enum-"+tc.name,
					root, plist.XMLFormat, plist.BinaryFormat) {
					if observed.fidelity == "hybrid" && !strings.Contains(observed.source, tc.callable+"(") {
						t.Fatalf("supported native choice lost named import:\n%s", observed.source)
					}
					assertAppleBuiltinEnumChoice(t, observed.compiled, tc.callable, tc.choice)
				}
			})
		}
	}
}

func TestAppleBuiltinEnumRejectsPriorMisspellings(t *testing.T) {
	for _, change := range appleBuiltinCalculationCorrections() {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", change.name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				good := appleBuiltinEnumSource("calculate", change.after, legacy)
				control := compileForMobileMode(good, "Native enum positive control", mode, false)
				if !control.OK || control.PlistBase64 == "" {
					t.Fatalf("same-source positive control failed: %s", control.Error)
				}
				bad := strings.Replace(good, fmt.Sprintf("%q", change.after), fmt.Sprintf("%q", change.before), 1)
				if good == bad {
					t.Fatal("negative mutation did not change exactly the operation literal")
				}
				response := compileForMobileMode(bad, "Prior enum spelling rejection", mode, false)
				if response.OK || response.Mode != mode || response.Error == "" ||
					response.PlistBase64 != "" || response.SignedBase64 != "" {
					t.Fatal("unsupported operation literal escaped the embedded compiler boundary")
				}
				if !strings.Contains(response.Error, change.before) {
					t.Fatalf("rejection did not identify the mutated operation literal: %s", response.Error)
				}
			})
		}
	}
}

func TestAppleBuiltinEnumUnknownNativeValuesStayLossless(t *testing.T) {
	for _, change := range appleBuiltinCalculationCorrections() {
		t.Run(change.name, func(t *testing.T) {
			root, err := compileHybridSource(appleBuiltinEnumSource("calculate", change.after, true), true)
			if err != nil {
				t.Fatal(err)
			}
			// This deliberately unsupported native-state mutation is synthetic.
			// Unknown enum strings in an imported plist must be preserved, never
			// silently normalized to the new authored spelling.
			appleBuiltinEnumParameters(t, root, "calculate")["WFScientificMathOperation"] = change.before
			for _, observed := range p15NativeImportRoundTrip(t, "builtin-enum-unknown-"+change.name,
				root, plist.XMLFormat, plist.BinaryFormat) {
				value := appleBuiltinEnumParameters(t, observed.compiled, "calculate")["WFScientificMathOperation"]
				if text, ok := value.(string); !ok || text != change.before {
					t.Fatal("unknown native enum spelling or its string type was changed")
				}
				if observed.fidelity == "hybrid" {
					if observed.plan == nil || observed.plan.NaturalVerifiedCount != 0 ||
						observed.plan.ExactNativeCount+observed.plan.SourceInvalidCount != 1 ||
						strings.Contains(observed.source, "calculate(") {
						t.Fatal("unsupported native value was promoted to ordinary named authoring")
					}
				}
			}
		})
	}
}
