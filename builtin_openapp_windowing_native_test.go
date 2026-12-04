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

// This is compiler/native-wire qualification, without opening an application
// or asserting that a device supports any particular window arrangement.
type appleOpenAppWindowFixture struct {
	Source struct {
		NativeJSONSHA256, ToolkitRegistrySHA256, ParameterEncodingsSHA256 string
		RuntimeExecuted, WindowingExportObserved, MetadataOnly            bool
	}
	NativeDefinition struct {
		ActionClass, FillingProvider string
		Parameters                   []struct {
			Key, Class        string
			DefaultValue      any
			Items             []string
			Hidden            bool
			RequiredResources []map[string]any
		}
	}
	Toolkit []struct {
		Identifier, Provider, Classification string
		Hidden, Synthesized                  bool
		AppIntentIdentifier                  *string
		Parameters                           []struct {
			Key  string
			Type struct {
				Kind  string
				Cases []struct{ ID string }
			}
		}
	}
	ParameterEncodings []struct {
		Key, Class, SingleStateClass string
		Default                      any
		VariableTypes                []string
	}
	PreviousCatalog struct {
		SourceSHA256 string
		Action       map[string]any
	}
	PublicWindowingOriginal struct {
		SourceSHA256, AuthorPageSHA256, RecordSHA256, AttributionReceiptSHA256, Identifier string
		ActionIndex, ActionCount                                                           int
		FullShortcutEmbedded, RuntimeExecuted                                              bool
		ParameterKeys                                                                      []string
		Fields                                                                             map[string]struct {
			Keys, ReferenceKeys              []string
			SerializationType, ReferenceType string
			ReferenceValueTypes              map[string]string
			Producer                         struct {
				Index      int
				Identifier string
			}
		}
		WindowingFieldIsSeparateFromSelectedApp bool
	}
	PublicOriginal struct {
		SourceSHA256, AttributionReceiptSHA256, Identifier       string
		ActionIndex                                              int
		Parameters                                               map[string]any
		WindowingPresent, WholeShortcutRetained, RuntimeExecuted bool
	}
}

func appleOpenAppWindowMetadata(t *testing.T) appleOpenAppWindowFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-builtin-openapp-windowing-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f appleOpenAppWindowFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.Source.NativeJSONSHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" ||
		f.Source.ToolkitRegistrySHA256 != "79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f" ||
		f.Source.ParameterEncodingsSHA256 != "9b153807299ae503ed2f9f665ab17ffbe650a4f6defec9f81eb0deac5a9e7969" ||
		f.Source.MetadataOnly || f.Source.RuntimeExecuted || !f.Source.WindowingExportObserved {
		t.Fatal("original metadata provenance changed or was promoted")
	}
	o := f.PublicOriginal
	if o.SourceSHA256 != "c191e7f7d62bc49e3c8a2b83fe162a5962de5379b3a326dbb979df52bee0dd3a" ||
		o.AttributionReceiptSHA256 != "fab4ebc612e0bb8ccd6986b43215db1e55a50b78bbbcb6f54cc2889bbef7f23f" ||
		o.Identifier != "is.workflow.actions.openapp" || o.ActionIndex != 0 ||
		o.WindowingPresent || o.WholeShortcutRetained || o.RuntimeExecuted {
		t.Fatal("public original observation changed or was promoted")
	}
	if len(o.Parameters) != 2 || o.Parameters["WFAppIdentifier"] != "com.sindresorhus.Actions" ||
		!reflect.DeepEqual(o.Parameters["WFSelectedApp"], map[string]any{
			"BundleIdentifier": "com.sindresorhus.Actions", "Name": "Actions", "TeamIdentifier": "YG56YK5RN5",
		}) {
		t.Fatal("original public app descriptor changed")
	}
	w := f.PublicWindowingOriginal
	if w.SourceSHA256 != "9733dd614a8c71c69b57af5406099a9c138c305fb5e3a441d6939f471ec3d122" ||
		w.AuthorPageSHA256 != "efbf68d0fce3a72628f7fa08a2d99ea5aed385faf3f4b5b95f474c5a6731a447" ||
		w.RecordSHA256 != "8eb55d0bfff10733cd3251e467f8cea33e11d94603338cc6ca9d16797442635a" ||
		w.AttributionReceiptSHA256 != "c91ccb67b9986fa014142482e47020d49c8e31a22e317c11a89ed5384ebebae2" ||
		w.Identifier != "is.workflow.actions.openapp" || w.ActionIndex != 7 || w.ActionCount != 8 ||
		w.FullShortcutEmbedded || w.RuntimeExecuted || !w.WindowingFieldIsSeparateFromSelectedApp ||
		!slices.Equal(w.ParameterKeys, []string{"UUID", "WFSelectedApp", "WFWindowingFormat"}) || len(w.Fields) != 2 {
		t.Fatal("original author-linked windowing specimen attribution or native boundary changed")
	}
	for key, field := range w.Fields {
		index, identifier := 4, "is.workflow.actions.text.match"
		if key == "WFSelectedApp" {
			index, identifier = 6, "is.workflow.actions.getcurrentapp"
		} else if key != "WFWindowingFormat" {
			t.Fatal("unexpected original public parameter")
		}
		if !slices.Equal(field.Keys, []string{"Value", "WFSerializationType"}) ||
			!slices.Equal(field.ReferenceKeys, []string{"OutputName", "OutputUUID", "Type"}) ||
			field.SerializationType != "WFTextTokenAttachment" || field.ReferenceType != "ActionOutput" ||
			field.Producer.Index != index || field.Producer.Identifier != identifier ||
			!reflect.DeepEqual(field.ReferenceValueTypes, map[string]string{"OutputUUID": "str", "Type": "str", "OutputName": "str"}) {
			t.Fatal("original dynamic app/window references were flattened or disconnected")
		}
	}
	return f
}

func appleOpenAppWindowValues(t *testing.T, f appleOpenAppWindowFixture) []string {
	t.Helper()
	for _, p := range f.NativeDefinition.Parameters {
		if p.Key == "WFWindowingFormat" {
			if p.Class != "WFEnumerationParameter" || p.DefaultValue != "Full Screen" || p.Hidden ||
				!reflect.DeepEqual(p.RequiredResources, []map[string]any{{"resource": "WFDeviceIdiomResource"}}) ||
				len(p.Items) != 12 {
				t.Fatal("native windowing type/default/device relation changed")
			}
			return p.Items
		}
	}
	t.Fatal("native windowing parameter missing")
	return nil
}

func TestAppleBuiltinOpenAppWindowCatalog(t *testing.T) {
	f := appleOpenAppWindowMetadata(t)
	values := appleOpenAppWindowValues(t, f)
	if f.NativeDefinition.ActionClass != "WFOpenAppAction" || f.NativeDefinition.FillingProvider != "WFBundledActionProvider" {
		t.Fatal("native action class changed")
	}
	if len(f.Toolkit) != 1 || f.Toolkit[0].Identifier != "is.workflow.actions.openapp" ||
		f.Toolkit[0].Provider != "WFBundledActionProvider" || f.Toolkit[0].Classification != "builtin_visible" ||
		f.Toolkit[0].Hidden || f.Toolkit[0].Synthesized || f.Toolkit[0].AppIntentIdentifier != nil {
		t.Fatal("independent native registration changed")
	}
	var toolkitValues []string
	for _, p := range f.Toolkit[0].Parameters {
		if p.Key == "WFWindowingFormat" {
			if p.Type.Kind != "enum" {
				t.Fatal("native ToolKit kind changed")
			}
			for _, c := range p.Type.Cases {
				toolkitValues = append(toolkitValues, c.ID)
			}
		}
	}
	ordered := slices.Clone(values)
	slices.Sort(ordered)
	slices.Sort(toolkitValues)
	if !slices.Equal(ordered, toolkitValues) {
		t.Fatal("native definition and actual enum case IDs disagree")
	}
	foundState := false
	for _, p := range f.ParameterEncodings {
		if p.Key == "WFWindowingFormat" {
			foundState = true
			if p.Class != "WFEnumerationParameter" || p.SingleStateClass != "WFStringSubstitutableState" ||
				p.Default != "Full Screen" || !slices.Contains(p.VariableTypes, "ActionOutput") {
				t.Fatal("original native parameter-state contract changed")
			}
		}
	}
	if !foundState {
		t.Fatal("native windowing state missing")
	}
	entries, _ := p15CurrentCatalog(t)
	byName, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := byName["openApp"]
	if !ok || len(got.Parameters) != 3 || got.ShortcutIdentifier != "is.workflow.actions.openapp" {
		t.Fatal("canonical action missing")
	}
	p := got.Parameters[2]
	if p.Name != "windowingFormat" || p.Key != "WFWindowingFormat" || p.Type != "text" ||
		!p.Optional || p.Default != nil || p.Enum != "openAppWindowingFormat" ||
		!slices.Equal(p.EnumValues, values) || p.Literal || p.Reference {
		t.Fatalf("new optional canonical parameter changed: %+v", p)
	}
	// Removing just the new parameter must recover the entire previous public
	// catalog contract, including both old slots, output and availability.
	priorShape := got
	priorShape.Parameters = priorShape.Parameters[:2]
	raw, err := json.Marshal(priorShape)
	if err != nil {
		t.Fatal(err)
	}
	var priorMap map[string]any
	if err := json.Unmarshal(raw, &priorMap); err != nil {
		t.Fatal(err)
	}
	if f.PreviousCatalog.SourceSHA256 != "31a6c671987e3c3b59a51a1b71b96a508a2ea7cf8a57b2f5947af1abfa106daa" ||
		!reflect.DeepEqual(priorMap, f.PreviousCatalog.Action) {
		t.Fatalf("unrelated existing catalog contract changed\n%v\n%v", priorMap, f.PreviousCatalog.Action)
	}
	typed, ok := schema.DefaultRegistry().LookupAction("openApp")
	if !ok || len(typed.Parameters) != 3 || typed.AppleIdentifier != got.ShortcutIdentifier || typed.AppIntent != nil {
		t.Fatal("canonical change did not reach the original typed registry")
	}
	sp := typed.Parameters[2]
	if sp.Label != p.Name || sp.WireKey != p.Key || sp.RawType != p.Type || !sp.Optional ||
		sp.DefaultValue != nil || sp.EnumName != p.Enum || !slices.Equal(sp.EnumValues, values) || sp.Literal || sp.Reference {
		t.Fatal("typed registry lost the exact optional enum contract")
	}
}

func appleOpenAppWindowSource(value string, legacy bool) string {
	if legacy {
		return fmt.Sprintf("openApp(\"com.sindresorhus.Actions\", nil, %s)\n", value)
	}
	return fmt.Sprintf("openApp(\"com.sindresorhus.Actions\", windowingFormat: %s)\n", value)
}

func appleOpenAppWindowExpected(window any, present bool) map[string]any {
	out := map[string]any{
		"WFAppIdentifier": "com.sindresorhus.Actions",
		"WFSelectedApp":   map[string]any{"BundleIdentifier": "com.sindresorhus.Actions"},
	}
	if present {
		out["WFWindowingFormat"] = window
	}
	return out
}

func appleOpenAppWindowDecision(t *testing.T, o p15NativeImportObservation) {
	t.Helper()
	if o.fidelity != "hybrid" {
		return
	}
	if o.plan == nil || len(o.plan.Decisions) == 0 {
		t.Fatal("missing original import decision")
	}
	found := 0
	for _, d := range o.plan.Decisions {
		if d.AppleIdentifier != "is.workflow.actions.openapp" {
			continue
		}
		found++
		if d.ActionIndex < 0 || d.Classification != "EXACT_NATIVE_FALLBACK" {
			t.Fatalf("existing openApp exact native fallback changed: %+v", d)
		}
	}
	if found != 1 {
		t.Fatalf("expected one original openApp import decision, got %d", found)
	}
}

func TestAppleBuiltinOpenAppWindowAuthoringAndRoundTrip(t *testing.T) {
	f := appleOpenAppWindowMetadata(t)
	for _, value := range appleOpenAppWindowValues(t, f) {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", value, legacy), func(t *testing.T) {
				root, err := compileHybridSource(appleOpenAppWindowSource(fmt.Sprintf("%q", value), legacy), legacy)
				if err != nil {
					t.Fatal(err)
				}
				tc := appleBuiltinCompileCase{identifier: "is.workflow.actions.openapp", explicit: appleOpenAppWindowExpected(value, true)}
				if err := appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				for _, o := range p15NativeImportRoundTrip(t, "builtin-openapp-window", root, plist.XMLFormat, plist.BinaryFormat) {
					appleOpenAppWindowDecision(t, o)
					if err := appleBuiltinGraphError(o.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinOpenAppWindowOmissionAndOldSlots(t *testing.T) {
	for _, tc := range []struct {
		name, legacy, v2 string
		slideOver        *bool
	}{
		{name: "original_one_arg", legacy: "openApp(\"com.sindresorhus.Actions\")", v2: "openApp(\"com.sindresorhus.Actions\")"},
		{name: "original_nil_second", legacy: "openApp(\"com.sindresorhus.Actions\", nil)", v2: "openApp(\"com.sindresorhus.Actions\", nil)"},
		{name: "new_nil_third", legacy: "openApp(\"com.sindresorhus.Actions\", nil, nil)", v2: "openApp(\"com.sindresorhus.Actions\", windowingFormat: nil)"},
		{name: "original_slide_true", legacy: "openApp(\"com.sindresorhus.Actions\", true)", v2: "openApp(\"com.sindresorhus.Actions\", slideOver: true)", slideOver: appleOpenAppWindowBool(true)},
		{name: "original_slide_false", legacy: "openApp(\"com.sindresorhus.Actions\", false)", v2: "openApp(\"com.sindresorhus.Actions\", slideOver: false)", slideOver: appleOpenAppWindowBool(false)},
		{name: "slide_true_new_nil", legacy: "openApp(\"com.sindresorhus.Actions\", true, nil)", v2: "openApp(\"com.sindresorhus.Actions\", slideOver: true, windowingFormat: nil)", slideOver: appleOpenAppWindowBool(true)},
	} {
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
				expected := appleOpenAppWindowExpected(nil, false)
				if tc.slideOver != nil {
					expected["WFOpenInSlideOver"] = *tc.slideOver
				}
				shape := appleBuiltinCompileCase{identifier: "is.workflow.actions.openapp", explicit: expected}
				if err := appleBuiltinGraphError(root, shape, legacy); err != nil {
					t.Fatal(err)
				}
				for _, o := range p15NativeImportRoundTrip(t, "builtin-openapp-old-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if err := appleBuiltinGraphError(o.compiled, shape, legacy); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func appleOpenAppWindowBool(value bool) *bool { return &value }

func TestAppleBuiltinOpenAppWindowRejectsInvalidValues(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"unknown_enum", "\"UnverifiedWindowing\""},
		{"wrong_case", "\"left\""},
		{"wrong_default_case", "\"Full screen\""},
		{"empty", "\"\""},
		{"boolean", "true"},
		{"number", "1"},
		{"array", "[\"Left\"]"},
		{"dictionary", "{\"value\": \"Left\"}"},
		{"bundle_id_is_not_windowing", "\"com.sindresorhus.Actions\""},
	} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				good := compileForMobileMode(appleOpenAppWindowSource("\"Left\"", legacy), "Open App window positive", mode, false)
				if !good.OK || good.PlistBase64 == "" {
					t.Fatalf("causal positive failed: %s", good.Error)
				}
				bad := compileForMobileMode(appleOpenAppWindowSource(tc.value, legacy), "Open App window refusal", mode, false)
				if bad.OK || bad.Mode != mode || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatal("invalid native enum/type escaped original compiler refusal")
				}
			})
		}
	}
	// Window labels are accepted only in the new parameter. Existing appID
	// normalization/validation must still reject the same bare word as an app.
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("app_identifier_still_checked/legacy_%t", legacy), func(t *testing.T) {
			mode := string(MobileCompileModeV2)
			if legacy {
				mode = string(MobileCompileModeLegacy)
			}
			good := compileForMobileMode("openApp(\"com.sindresorhus.Actions\")\n", "Original App ID positive", mode, false)
			if !good.OK || good.PlistBase64 == "" {
				t.Fatal(good.Error)
			}
			bad := compileForMobileMode("openApp(\"Left\")\n", "Original App ID refusal", mode, false)
			if bad.OK || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" ||
				!strings.Contains(bad.Error, "Invalid app bundle identifier") {
				t.Fatal("existing application identifier validation changed")
			}
		})
	}
}

func TestAppleBuiltinOpenAppWindowNativeShapesStayLossless(t *testing.T) {
	f := appleOpenAppWindowMetadata(t)
	for _, tc := range []struct {
		name    string
		richApp bool
		window  string
	}{
		{name: "original_public_rich_app", richApp: true},
		{name: "public_rich_app_with_native_window", richApp: true, window: "Left"},
		{name: "unknown_future_window", window: "UnverifiedWindowing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource("openApp(\"com.sindresorhus.Actions\")\n", true)
			if err != nil {
				t.Fatal(err)
			}
			action := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			params := action["WFWorkflowActionParameters"].(map[string]any)
			if tc.richApp {
				params["WFSelectedApp"] = f.PublicOriginal.Parameters["WFSelectedApp"]
			}
			if tc.window != "" {
				params["WFWindowingFormat"] = tc.window
			}
			for _, o := range p15NativeImportRoundTrip(t, "builtin-openapp-shape-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				appleOpenAppWindowDecision(t, o)
			}
		})
	}
}

func TestAppleBuiltinOpenAppWindowDynamicAndCombinedSlots(t *testing.T) {
	f := appleOpenAppWindowMetadata(t)
	field := f.PublicWindowingOriginal.Fields["WFWindowingFormat"]
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("dynamic_output/legacy_%t", legacy), func(t *testing.T) {
			declaration := "let placement = text(\"Left\")\n"
			if legacy {
				declaration = "const placement = text(\"Left\")\n"
			}
			source := declaration + appleOpenAppWindowSource("placement", legacy)
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			check := func(workflow map[string]any) {
				var producer string
				producerCount, targetCount := 0, 0
				for _, raw := range workflow["WFWorkflowActions"].([]any) {
					a := debugParamMap(raw)
					params := debugParamMap(a["WFWorkflowActionParameters"])
					switch a["WFWorkflowActionIdentifier"] {
					case "is.workflow.actions.gettext":
						producerCount++
						producer, _ = params["UUID"].(string)
						if producer == "" || params["WFTextActionText"] != "Left" {
							t.Fatal("original text producer lost its literal or generated identity")
						}
					case "is.workflow.actions.openapp":
						targetCount++
						token := debugParamMap(params["WFWindowingFormat"])
						value := debugParamMap(token["Value"])
						name, isName := value["OutputName"].(string)
						if producer == "" || len(token) != len(field.Keys) || len(value) != len(field.ReferenceKeys) ||
							token["WFSerializationType"] != field.SerializationType || value["Type"] != field.ReferenceType ||
							value["OutputUUID"] != producer || !isName || name == "" {
							t.Fatal("original dynamic-window attachment shape or producer binding changed")
						}
						want := appleOpenAppWindowExpected(token, true)
						if !reflect.DeepEqual(params, want) {
							t.Fatal("dynamic window changed the existing app selection or inserted a default")
						}
					}
				}
				if producerCount != 1 || targetCount != 1 {
					t.Fatal("dynamic window duplicated or lost a producer/action")
				}
			}
			check(root)
			for _, o := range p15NativeImportRoundTrip(t, "builtin-openapp-window-dynamic", root, plist.XMLFormat, plist.BinaryFormat) {
				appleOpenAppWindowDecision(t, o)
				check(o.compiled)
			}
		})
		t.Run(fmt.Sprintf("old_and_new_slots/legacy_%t", legacy), func(t *testing.T) {
			source := "openApp(\"com.sindresorhus.Actions\", slideOver: false, windowingFormat: \"Right\")\n"
			if legacy {
				source = "openApp(\"com.sindresorhus.Actions\", false, \"Right\")\n"
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			want := appleOpenAppWindowExpected("Right", true)
			want["WFOpenInSlideOver"] = false
			shape := appleBuiltinCompileCase{identifier: "is.workflow.actions.openapp", explicit: want}
			if err := appleBuiltinGraphError(root, shape, legacy); err != nil {
				t.Fatal(err)
			}
			for _, o := range p15NativeImportRoundTrip(t, "builtin-openapp-old-and-new", root, plist.XMLFormat, plist.BinaryFormat) {
				appleOpenAppWindowDecision(t, o)
				if err := appleBuiltinGraphError(o.compiled, shape, legacy); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
