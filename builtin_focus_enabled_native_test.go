package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// Boolean authoring is supported by original installed metadata. These tests
// compile and preserve native wire values; they never change a device's Focus.
type appleFocusEnabledFixture struct {
	Source struct {
		NativeJSONSHA256, ToolkitRegistrySHA256, ParameterEncodingsSHA256 string
		NativeBooleanInstanceObserved, RuntimeExecuted                    bool
		MetadataOnlyForBooleanAuthoring                                   bool
	}
	NativeDefinition struct {
		ActionClass, FillingProvider string
		InputPassthrough             bool
		Parameters                   []struct {
			Key, Class        string
			DefaultValue      any
			RequiredResources []any
		}
	}
	Toolkit []struct {
		Identifier, Provider, Classification string
		Hidden, Synthesized                  bool
		Parameters                           []struct {
			Key, Kind     string
			BooleanLabels map[string]string
			Type          struct{ Kind, Primitive string }
		}
	}
	ParameterEncodings []struct {
		Key, Class, SingleStateClass string
		Default                      any
		VariableTypes                []string
	}
	PreviousCatalog struct {
		SourceCommit, SourceSHA256 string
		CatalogEntryCount          int
		Action, ToggleAction       map[string]any
		BooleanProducer            map[string]any
	}
	PrivateShapeObservation struct {
		ProjectionSHA256, SourceSHA256                 string
		SourceUnchanged, FullShortcutEmbedded          bool
		OriginalIntegerValuePublished, RuntimeExecuted bool
		Observations                                   []struct {
			ActionIndex       int
			Identifier        string
			ParameterKeys     []string
			ParameterTypes    map[string]string
			WhitelistedFields map[string]map[string]any
		}
	}
}

func appleFocusEnabledMetadata(t *testing.T) appleFocusEnabledFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-builtin-focus-enabled-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f appleFocusEnabledFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.Source.NativeJSONSHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" ||
		f.Source.ToolkitRegistrySHA256 != "79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f" ||
		f.Source.ParameterEncodingsSHA256 != "9b153807299ae503ed2f9f665ab17ffbe650a4f6defec9f81eb0deac5a9e7969" ||
		f.Source.NativeBooleanInstanceObserved || f.Source.RuntimeExecuted || !f.Source.MetadataOnlyForBooleanAuthoring {
		t.Fatal("original Boolean metadata evidence changed or was promoted to native execution")
	}
	if f.PreviousCatalog.SourceCommit != "add4dc78a3e36ac70187e8e857dcb1ad8837f834" ||
		f.PreviousCatalog.SourceSHA256 != "46888352cae8fbb4bad55ef4e47d00c03d403ce6f10c1f8923a4dcb781ebb129" ||
		f.PreviousCatalog.CatalogEntryCount != 543 {
		t.Fatal("qualified prior canonical catalog binding changed")
	}
	p := f.PrivateShapeObservation
	if p.ProjectionSHA256 != "2596494c479da5cb4331191bb9be1e98744ddcda1635e23c9def997d92aa5d1b" ||
		p.SourceSHA256 != "4b7e8b9f467a2ddd992e95d5ec4030132058121448845cf9584792146eb5b5bf" ||
		!p.SourceUnchanged || p.FullShortcutEmbedded || p.OriginalIntegerValuePublished || p.RuntimeExecuted ||
		len(p.Observations) != 2 {
		t.Fatal("private shape evidence was changed, disclosed or promoted")
	}
	first, second := p.Observations[0], p.Observations[1]
	enabled := first.WhitelistedFields["Enabled"]
	if first.ActionIndex != 501 || first.Identifier != "is.workflow.actions.dnd.set" ||
		!slices.Equal(first.ParameterKeys, []string{"Enabled"}) ||
		!reflect.DeepEqual(first.ParameterTypes, map[string]string{"Enabled": "int"}) ||
		len(enabled) != 3 || enabled["present"] != true || enabled["type"] != "int" || enabled["valueRedacted"] != true ||
		second.ActionIndex != 504 || second.Identifier != first.Identifier || len(second.ParameterKeys) != 0 ||
		len(second.ParameterTypes) != 0 {
		t.Fatal("the original Integer and explicit-empty observations must remain distinct from Boolean metadata")
	}
	return f
}

func appleFocusEnabledCatalogMap(t *testing.T, value any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAppleBuiltinFocusEnabledCatalog(t *testing.T) {
	f := appleFocusEnabledMetadata(t)
	if f.NativeDefinition.ActionClass != "WFToggleDoNotDisturbAction" ||
		f.NativeDefinition.FillingProvider != "WFBundledActionProvider" || !f.NativeDefinition.InputPassthrough {
		t.Fatal("original Focus definition changed")
	}
	nativeFound := false
	for _, p := range f.NativeDefinition.Parameters {
		if p.Key == "Enabled" {
			nativeFound = true
			if p.Class != "WFSwitchParameter" || p.DefaultValue != false ||
				!reflect.DeepEqual(p.RequiredResources, []any{map[string]any{
					"WFParameterKey": "Operation", "WFParameterValue": "Turn", "WFResourceClass": "WFParameterRelationResource",
				}}) {
				t.Fatal("native Bool key/default/Turn relation changed")
			}
		}
	}
	if !nativeFound || len(f.Toolkit) != 1 || f.Toolkit[0].Identifier != "is.workflow.actions.dnd.set" ||
		f.Toolkit[0].Provider != "WFBundledActionProvider" || f.Toolkit[0].Classification != "builtin_visible" ||
		f.Toolkit[0].Hidden || f.Toolkit[0].Synthesized {
		t.Fatal("original independent native registration missing")
	}
	toolkitFound := false
	for _, p := range f.Toolkit[0].Parameters {
		if p.Key == "Enabled" {
			toolkitFound = true
			if p.Kind != "bool" || p.Type.Kind != "primitive" || p.Type.Primitive != "bool" ||
				!reflect.DeepEqual(p.BooleanLabels, map[string]string{"false": "Off", "true": "On"}) {
				t.Fatal("independent ToolKit Boolean type changed")
			}
		}
	}
	stateFound := false
	for _, p := range f.ParameterEncodings {
		if p.Key == "Enabled" {
			stateFound = true
			if p.Class != "WFSwitchParameter" || p.SingleStateClass != "WFBooleanSubstitutableState" || p.Default != false ||
				!slices.Equal(p.VariableTypes, []string{"ActionOutput", "Ask", "ExtensionInput", "TriggerOutput", "Variable"}) {
				t.Fatal("original parameter-state boundary changed")
			}
		}
	}
	if !toolkitFound || !stateFound {
		t.Fatal("independent Boolean sources missing")
	}
	entries, _ := p15CurrentCatalog(t)
	byName, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := byName["setFocusMode"]
	if !ok || got.ShortcutIdentifier != "is.workflow.actions.dnd.set" || len(got.Parameters) != 5 {
		t.Fatal("canonical Focus parameter missing")
	}
	p := got.Parameters[4]
	if p.Name != "enabled" || p.Key != "Enabled" || p.Type != "bool" || !p.Optional || p.Default != nil ||
		p.Enum != "" || len(p.EnumValues) != 0 || p.Literal || p.Reference {
		t.Fatalf("fifth native Boolean must remain optional with no inserted default: %+v", p)
	}
	prior := got
	prior.Parameters = prior.Parameters[:4]
	if !reflect.DeepEqual(appleFocusEnabledCatalogMap(t, prior), f.PreviousCatalog.Action) {
		t.Fatal("an old parameter, native identity, output, default, insertion or availability field changed")
	}
	toggle, ok := byName["toggleFocusMode"]
	if !ok || !reflect.DeepEqual(appleFocusEnabledCatalogMap(t, toggle), f.PreviousCatalog.ToggleAction) {
		t.Fatal("sibling toggle action changed")
	}
	producer, ok := byName["isCharging"]
	if !ok || !reflect.DeepEqual(appleFocusEnabledCatalogMap(t, producer), f.PreviousCatalog.BooleanProducer) {
		t.Fatal("existing canonical Boolean producer changed")
	}
	typed, ok := schema.DefaultRegistry().LookupAction("setFocusMode")
	if !ok || len(typed.Parameters) != 5 || typed.AppleIdentifier != got.ShortcutIdentifier || typed.AppIntent != nil {
		t.Fatal("canonical change did not reach the original typed registry")
	}
	sp := typed.Parameters[4]
	if sp.Label != p.Name || sp.WireKey != p.Key || sp.RawType != p.Type || !sp.Optional ||
		sp.DefaultValue != nil || sp.EnumName != "" || len(sp.EnumValues) != 0 || sp.Literal || sp.Reference {
		t.Fatal("typed registry changed the optional Boolean contract")
	}
}

func appleFocusEnabledExpected(includeMode bool, enabled any, present bool) map[string]any {
	out := make(map[string]any)
	if includeMode {
		// This is the unchanged canonical default-mode mapping, also present
		// in the original protected DND declarations. No new entity is inferred.
		out["FocusModes"] = map[string]any{
			"DisplayString": "Do Not Disturb", "Identifier": "com.apple.donotdisturb.mode.default",
		}
	}
	if present {
		out["Enabled"] = enabled
	}
	return out
}

func appleFocusEnabledDecision(t *testing.T, observed p15NativeImportObservation, requireFallback bool) {
	t.Helper()
	if observed.fidelity != "hybrid" {
		return
	}
	if observed.plan == nil {
		t.Fatal("missing original hybrid plan")
	}
	found := 0
	for _, d := range observed.plan.Decisions {
		if d.AppleIdentifier != "is.workflow.actions.dnd.set" {
			continue
		}
		found++
		if d.Classification != "NATURAL_VERIFIED" && d.Classification != "EXACT_NATIVE_FALLBACK" {
			t.Fatalf("Focus did not preserve an accepted original import route: %+v", d)
		}
		if requireFallback && d.Classification != "EXACT_NATIVE_FALLBACK" {
			t.Fatalf("unrepresented native Focus type/absence was guessed: %+v", d)
		}
	}
	if found != 1 {
		t.Fatalf("expected one Focus import decision, got %d", found)
	}
}

func TestAppleBuiltinFocusEnabledAuthoringAndRoundTrip(t *testing.T) {
	appleFocusEnabledMetadata(t)
	// Equivalent emitted graphs still exercise every authoring spelling, but
	// only the distinct selected graph cases enter the strict import matrix.
	cases := []struct {
		name, legacy, v2 string
		mode, present    bool
		enabled          bool
		until, time      string
		event            bool
		roundTrip        bool
	}{
		{name: "explicit_true", legacy: "setFocusMode(\"Do Not Disturb\", nil, nil, nil, true)", v2: "setFocusMode(\"Do Not Disturb\", enabled: true)", mode: true, present: true, enabled: true, roundTrip: true},
		{name: "explicit_false", legacy: "setFocusMode(\"Do Not Disturb\", nil, nil, nil, false)", v2: "setFocusMode(\"Do Not Disturb\", enabled: false)", mode: true, present: true, roundTrip: true},
		{name: "omitted_mode_true", legacy: "setFocusMode(nil, nil, nil, nil, true)", v2: "setFocusMode(enabled: true)", present: true, enabled: true, roundTrip: true},
		{name: "omitted_mode_false", legacy: "setFocusMode(nil, nil, nil, nil, false)", v2: "setFocusMode(enabled: false)", present: true, roundTrip: true},
		{name: "prior_no_arguments", legacy: "setFocusMode()", v2: "setFocusMode()"},
		{name: "prior_nil_first", legacy: "setFocusMode(nil)", v2: "setFocusMode(nil)"},
		{name: "prior_mode_only", legacy: "setFocusMode(\"Do Not Disturb\")", v2: "setFocusMode(\"Do Not Disturb\")", mode: true, roundTrip: true},
		{name: "explicit_nil_enabled", legacy: "setFocusMode(\"Do Not Disturb\", nil, nil, nil, nil)", v2: "setFocusMode(\"Do Not Disturb\", enabled: nil)", mode: true},
		{name: "prior_time", legacy: "setFocusMode(\"Do Not Disturb\", \"Time\", \"19:00\")", v2: "setFocusMode(\"Do Not Disturb\", until: \"Time\", time: \"19:00\")", mode: true, until: "Time", time: "19:00", roundTrip: true},
		{name: "inactive_time_false", legacy: "setFocusMode(\"Do Not Disturb\", \"Time\", \"19:00\", nil, false)", v2: "setFocusMode(\"Do Not Disturb\", until: \"Time\", time: \"19:00\", enabled: false)", mode: true, present: true, until: "Time", time: "19:00", roundTrip: true},
		{name: "event_and_enabled_true", legacy: "setFocusMode(\"Do Not Disturb\", \"Event Ends\", nil, ShortcutInput, true)", v2: "setFocusMode(\"Do Not Disturb\", until: \"Event Ends\", event: ShortcutInput, enabled: true)", mode: true, present: true, enabled: true, until: "Event Ends", event: true, roundTrip: true},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2
				if legacy {
					source = tc.legacy
				}
				root, err := compileHybridSource(source+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				want := appleFocusEnabledExpected(tc.mode, tc.enabled, tc.present)
				if tc.until != "" {
					want["AssertionType"] = tc.until
				}
				if tc.time != "" {
					want["Time"] = tc.time
				}
				shape := appleBuiltinCompileCase{identifier: "is.workflow.actions.dnd.set", explicit: want}
				if tc.event {
					shape.inputKey, shape.inputKind = "Event", "content"
				}
				if err := appleBuiltinGraphError(root, shape, legacy); err != nil {
					t.Fatal(err)
				}
				// This also rejects false becoming Integer(0), or an omitted
				// Enabled being filled with Apple's metadata default.
				target := debugParamMap(root["WFWorkflowActions"].([]any)[0])
				params := debugParamMap(target["WFWorkflowActionParameters"])
				value, present := params["Enabled"]
				if present != tc.present || (present && value != tc.enabled) {
					t.Fatal("explicit Boolean and omitted native key were conflated")
				}
				if len(want) == 0 && !tc.event {
					_, hasParameters := target["WFWorkflowActionParameters"]
					if hasParameters != legacy {
						t.Fatal("original dialect-specific empty parameter presence changed")
					}
				}
				if tc.roundTrip {
					for _, observed := range p15NativeImportRoundTrip(t, "builtin-focus-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
						appleFocusEnabledDecision(t, observed, false)
						if err := appleBuiltinGraphError(observed.compiled, shape, legacy); err != nil {
							t.Fatal(err)
						}
					}
				}
			})
		}
	}
}

func TestAppleBuiltinFocusEnabledDynamic(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := "let charging = isCharging()\nsetFocusMode(enabled: charging)\n"
			if legacy {
				source = "#include 'actions/device'\nconst charging = isCharging()\nsetFocusMode(nil, nil, nil, nil, charging)\n"
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			check := func(workflow map[string]any) {
				rows, ok := workflow["WFWorkflowActions"].([]any)
				wantCount := 2
				if !legacy {
					wantCount++
				}
				if !ok || len(rows) != wantCount {
					t.Fatal("Boolean producer/Focus graph gained or lost an action")
				}
				producer := debugParamMap(rows[0])
				pp := debugParamMap(producer["WFWorkflowActionParameters"])
				uuid, ok := pp["UUID"].(string)
				if !ok || uuid == "" || producer["WFWorkflowActionIdentifier"] != "is.workflow.actions.getbatterylevel" ||
					pp["Subject"] != "Is Charging" {
					t.Fatal("existing Boolean producer or its compiler-generated identity changed")
				}
				target := debugParamMap(rows[1])
				params := debugParamMap(target["WFWorkflowActionParameters"])
				token := debugParamMap(params["Enabled"])
				ref := debugParamMap(token["Value"])
				name, isName := ref["OutputName"].(string)
				if target["WFWorkflowActionIdentifier"] != "is.workflow.actions.dnd.set" || len(params) != 1 ||
					len(token) != 2 || token["WFSerializationType"] != "WFTextTokenAttachment" ||
					len(ref) != 3 || ref["Type"] != "ActionOutput" || ref["OutputUUID"] != uuid || !isName || name == "" {
					t.Fatal("original Boolean attachment codec or actual producer binding changed")
				}
				if !legacy {
					last := debugParamMap(rows[2])
					if last["WFWorkflowActionIdentifier"] != "is.workflow.actions.nothing" ||
						len(debugParamMap(last["WFWorkflowActionParameters"])) != 0 {
						t.Fatal("original V2 output boundary changed")
					}
				}
			}
			check(root)
			for _, observed := range p15NativeImportRoundTrip(t, "builtin-focus-dynamic", root, plist.XMLFormat, plist.BinaryFormat) {
				appleFocusEnabledDecision(t, observed, false)
				check(observed.compiled)
			}
		})
	}
}

func appleFocusEnabledSource(value string, legacy bool) string {
	if legacy {
		return fmt.Sprintf("setFocusMode(\"Do Not Disturb\", nil, nil, nil, %s)\n", value)
	}
	return fmt.Sprintf("setFocusMode(\"Do Not Disturb\", enabled: %s)\n", value)
}

func appleFocusEnabledMode(legacy bool) string {
	if legacy {
		return string(MobileCompileModeLegacy)
	}
	return string(MobileCompileModeV2)
}

func TestAppleBuiltinFocusEnabledRejectsInvalidArguments(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"integer_zero", "0"},
		{"integer_one", "1"},
		{"float_zero", "0.0"},
		{"float_nonzero", "1.5"},
		{"string_boolean", "\"false\""},
		{"empty_string", "\"\""},
		{"array", "[false]"},
		{"dictionary", "{\"value\": false}"},
	} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				mode := appleFocusEnabledMode(legacy)
				good := compileForMobileMode(appleFocusEnabledSource("false", legacy), "Focus Bool control", mode, false)
				if !good.OK || good.PlistBase64 == "" {
					t.Fatal(good.Error)
				}
				bad := compileForMobileMode(appleFocusEnabledSource(tc.value, legacy), "Focus invalid type", mode, false)
				if bad.OK || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" ||
					!strings.Contains(bad.Error, "enabled") {
					t.Fatalf("invalid Bool must reach the existing enabled-argument refusal: %s", bad.Error)
				}
			})
		}
	}
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("extra_argument/legacy_%t", legacy), func(t *testing.T) {
			mode := appleFocusEnabledMode(legacy)
			good := compileForMobileMode(appleFocusEnabledSource("true", legacy), "Focus arity control", mode, false)
			if !good.OK || good.PlistBase64 == "" {
				t.Fatal(good.Error)
			}
			source := "setFocusMode(\"Do Not Disturb\", enabled: true, unobservedState: false)\n"
			if legacy {
				source = "setFocusMode(\"Do Not Disturb\", nil, nil, nil, true, false)\n"
			}
			bad := compileForMobileMode(source, "Focus extra argument", mode, false)
			if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
				t.Fatal("extra parameter escaped original compiler rejection")
			}
		})
	}
}

func TestAppleBuiltinFocusEnabledNativeShapesStayLossless(t *testing.T) {
	appleFocusEnabledMetadata(t)
	// The source corroborates Integer and empty-dictionary categories. Values
	// 0 and 1 here are synthetic boundary controls, not the redacted specimen.
	for _, tc := range []struct {
		name       string
		absent     bool
		parameters map[string]any
	}{
		{name: "original_empty_dictionary_shape", parameters: map[string]any{}},
		{name: "synthetic_absent_parameters_key", absent: true},
		{name: "synthetic_integer_zero", parameters: map[string]any{"Enabled": int64(0)}},
		{name: "synthetic_integer_one", parameters: map[string]any{"Enabled": int64(1)}},
		{name: "synthetic_real_zero", parameters: map[string]any{"Enabled": float64(0)}},
		{name: "synthetic_string_false", parameters: map[string]any{"Enabled": "false"}},
		{name: "synthetic_unknown_bool_shape", parameters: map[string]any{"Enabled": map[string]any{"UnobservedBooleanShape": false}}},
		{name: "synthetic_future_key", parameters: map[string]any{"Enabled": false, "UnobservedFocusParameter": "synthetic boundary"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := baseTestHeader()
			action := map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.dnd.set"}
			if !tc.absent {
				action["WFWorkflowActionParameters"] = tc.parameters
			}
			root["WFWorkflowActions"] = []any{action}
			for _, observed := range p15NativeImportRoundTrip(t, "builtin-focus-native-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				// The original verifier can name an explicit empty dictionary as
				// setFocusMode(); typed preservation, including presence, still applies.
				emptyDictionary := tc.name == "original_empty_dictionary_shape"
				appleFocusEnabledDecision(t, observed, !emptyDictionary)
				got := debugParamMap(observed.compiled["WFWorkflowActions"].([]any)[0])
				_, hasParameters := got["WFWorkflowActionParameters"]
				if hasParameters == tc.absent {
					t.Fatal("native parameter dictionary absence changed")
				}
				if emptyDictionary {
					params, ok := got["WFWorkflowActionParameters"].(map[string]any)
					if !ok || len(params) != 0 {
						t.Fatal("explicit empty native parameters gained fields or defaults")
					}
					if observed.plan != nil {
						for _, decision := range observed.plan.Decisions {
							if decision.AppleIdentifier == "is.workflow.actions.dnd.set" &&
								decision.Classification == "NATURAL_VERIFIED" && decision.ChosenDefinitionID != "setFocusMode" {
								t.Fatalf("explicit empty native parameters selected an unrelated named action: %+v", decision)
							}
						}
					}
				}
			}
		})
	}
}

func TestAppleBuiltinFocusEnabledToggleUnchanged(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			root, err := compileHybridSource("toggleFocusMode(\"Do Not Disturb\")\n", legacy)
			if err != nil {
				t.Fatal(err)
			}
			want := appleFocusEnabledExpected(true, nil, false)
			want["Operation"] = "Toggle"
			if err := appleBuiltinGraphError(root, appleBuiltinCompileCase{
				identifier: "is.workflow.actions.dnd.set", explicit: want,
			}, legacy); err != nil {
				t.Fatal(err)
			}
		})
	}
}
