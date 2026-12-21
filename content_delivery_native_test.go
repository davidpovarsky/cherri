package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

func TestAppleBuiltinContentDeliveryNamedAuthoring(t *testing.T) {
	cases := []struct{ name, identifier, inputKey string }{
		{"shareWithApps", "is.workflow.actions.runextension", "WFInput"},
		{"importToLightroom", "is.workflow.actions.lightroom.import", "WFInput"},
		{"openInGoodReader", "is.workflow.actions.goodreader.open", "WFInput"},
		{"convertImageInFinder", "is.workflow.actions.image.convert.finder", "WFImage"},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				if _, err := compileHybridSource("getVariable(ShortcutInput)\n", legacy); err != nil {
					t.Fatalf("existing reference control: %v", err)
				}
				root, err := compileHybridSource(tc.name+"(ShortcutInput)\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				expected := appleBuiltinCompileCase{callable: tc.name, identifier: tc.identifier, inputKey: tc.inputKey, inputKind: "attachment"}
				if err = appleBuiltinGraphError(root, expected, legacy); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

type contentDeliveryTestParameter struct {
	name, key, kind, state string
	optional, literal      bool
	choices                []string
}
type contentDeliveryTestDefinition struct {
	name, identifier, class, category, subcategory string
	parameters                                     []contentDeliveryTestParameter
}

var contentDeliveryTestDefinitions = []contentDeliveryTestDefinition{
	{"shareWithApps", "is.workflow.actions.runextension", "WFShareAction", "sharing", "Apps", []contentDeliveryTestParameter{
		{"content", "WFInput", "variable", "WFVariableParameterState", false, false, nil},
		{"appID", "WFApp", "text", "WFAppDescriptorParameterState", true, true, nil},
	}},
	{"importToLightroom", "is.workflow.actions.lightroom.import", "WFImportToLightroomAction", "media", "Lightroom", []contentDeliveryTestParameter{
		{"photos", "WFInput", "variable", "WFVariableParameterState", false, false, nil},
		{"applyPreset", "applyPreset", "bool", "WFBooleanSubstitutableState", true, false, nil},
		{"presetGroup", "presetGroup", "text", "WFStringSubstitutableState", true, false, []string{"B&W", "Color", "Creative", "Curve", "Grain", "Sharpening", "Vignetting"}},
		{"preset", "preset", "variable", "WFINObjectSubstitutableState", true, false, nil},
	}},
	{"openInGoodReader", "is.workflow.actions.goodreader.open", "WFSendToGoodReaderAction", "documents", "GoodReader", []contentDeliveryTestParameter{
		{"file", "WFInput", "variable", "WFVariableParameterState", false, false, nil},
	}},
	{"convertImageInFinder", "is.workflow.actions.image.convert.finder", "WFFinderImageConvertAction", "media", "Images", []contentDeliveryTestParameter{
		{"image", "WFImage", "variable", "WFVariableParameterState", false, false, nil},
		{"format", "WFFileFormat", "text", "WFStringSubstitutableState", true, false, []string{"JPEG", "PNG", "HEIF"}},
		{"size", "WFSize", "text", "WFStringSubstitutableState", true, false, []string{"Small", "Medium", "Large", "Original"}},
		{"preserveMetadata", "WFPreserveMetadata", "bool", "WFBooleanSubstitutableState", true, false, nil},
	}},
}

func contentDeliveryDefinition(t *testing.T, name string) contentDeliveryTestDefinition {
	t.Helper()
	for _, d := range contentDeliveryTestDefinitions {
		if d.name == name {
			return d
		}
	}
	t.Fatal("unknown fixture", name)
	return contentDeliveryTestDefinition{}
}
func contentDeliveryCall(t *testing.T, legacy bool, name string, values map[string]string) string {
	t.Helper()
	d := contentDeliveryDefinition(t, name)
	args := []string{}
	last := 0
	for i, p := range d.parameters {
		if _, ok := values[p.name]; ok {
			last = i
		}
	}
	for i, p := range d.parameters {
		value, ok := values[p.name]
		if i == 0 && !ok {
			value = "ShortcutInput"
			ok = true
		}
		if legacy {
			if i > last {
				break
			}
			if !ok {
				value = "nil"
			}
			args = append(args, value)
		} else if ok {
			if i == 0 {
				args = append(args, value)
			} else {
				args = append(args, p.name+": "+value)
			}
		}
	}
	return name + "(" + strings.Join(args, ", ") + ")"
}
func contentDeliveryRequireNatural(t *testing.T, source string, legacy bool, d contentDeliveryTestDefinition, expected map[string]any) {
	t.Helper()
	root, err := compileHybridSource(source+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: d.identifier, explicit: expected}, legacy); err != nil {
		t.Fatal(err)
	}
	for _, o := range p15NativeImportRoundTrip(t, "content-delivery-"+d.name, root, plist.XMLFormat, plist.BinaryFormat) {
		if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) == 0 || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, d.name+"(")) {
			t.Fatalf("qualified value lost named strict import: %+v\n%s", o.plan, o.source)
		}
	}
}
func contentDeliveryPinned(t *testing.T, path, digest string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) != digest {
		t.Fatal("retained evidence changed", path)
	}
	return b
}
func TestAppleBuiltinContentDeliveryCatalog(t *testing.T) {
	raw := contentDeliveryPinned(t, "tests/apple-builtin-content-delivery-native-metadata-20261206.json", "a5b9030a67df4a141d4af4664326819590c8e1b3dbb02927f884548142fd1fab")
	var fixture struct {
		RuntimeExecuted bool
		Provider        string
		Actions         map[string]struct {
			Class, Identifier string
			IsMissing         bool
			Parameters        []struct {
				Key, Class, StateClass string
				VariableTypes, Choices []string
			}
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.RuntimeExecuted || fixture.Provider != "WFBundledActionProvider" || len(fixture.Actions) != 4 {
		t.Fatal("wrong native metadata source")
	}
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range contentDeliveryTestDefinitions {
		t.Run(d.name, func(t *testing.T) {
			native, found := fixture.Actions[d.identifier]
			got, ok := catalog[d.name]
			typed, typedOK := schema.DefaultRegistry().LookupAction(d.name)
			if !found || native.Identifier != d.identifier || native.IsMissing || native.Class != d.class || len(native.Parameters) != len(d.parameters) || !ok || !typedOK || got.ShortcutIdentifier != d.identifier || typed.AppleIdentifier != d.identifier || got.AppIntent != nil || typed.AppIntent != nil || !got.Builtin || got.Category != d.category || got.Subcategory != d.subcategory || got.OutputType != "variable" || len(got.Parameters) != len(d.parameters) || len(typed.Parameters) != len(d.parameters) {
				t.Fatal("native/catalog/schema identity mismatch")
			}
			for i, p := range d.parameters {
				t.Run(p.key, func(t *testing.T) {
					gp, sp := got.Parameters[i], typed.Parameters[i]
					if gp.Name != p.name || gp.Key != p.key || gp.Type != p.kind || gp.Optional != p.optional || gp.Default != nil || gp.Reference || gp.Literal != p.literal || sp.Label != p.name || sp.WireKey != p.key || sp.RawType != p.kind || sp.Optional != p.optional || sp.DefaultValue != nil || sp.Literal != p.literal || !slices.Equal(gp.EnumValues, p.choices) || !slices.Equal(sp.EnumValues, p.choices) {
						t.Fatalf("authored parameter mismatch: %+v / %+v", gp, sp)
					}
					matched := false
					for _, np := range native.Parameters {
						if np.Key != p.key {
							continue
						}
						matched = true
						if np.StateClass != p.state || np.Class == "" || !slices.Equal(np.Choices, p.choices) {
							t.Fatal("native state mismatch", np)
						}
						switch p.key {
						case "WFApp":
							if len(np.VariableTypes) != 0 {
								t.Fatal("app picker advertised variables changed")
							}
						case "presetGroup":
							if !slices.Equal(np.VariableTypes, []string{"Ask"}) {
								t.Fatal("group reference restriction changed")
							}
						default:
							if !slices.Contains(np.VariableTypes, "ActionOutput") {
								t.Fatal("missing observed reference class")
							}
						}
					}
					if !matched {
						t.Fatal("unobserved parameter")
					}
				})
			}
		})
	}
	var definitions map[string]map[string]any
	if err = json.Unmarshal(contentDeliveryPinned(t, "tests/apple-builtin-content-delivery-native-definitions-20261206.json", "2c103e8dc69ebf6bce5a4fdbc57ef2ba17ba8518d7bd09ddd28d119edcff4eb8"), &definitions); err != nil {
		t.Fatal(err)
	}
	if definitions["is.workflow.actions.image.convert.finder"]["Discoverable"] != false {
		t.Fatal("Finder discovery restriction lost")
	}
	if !strings.Contains(catalog["convertImageInFinder"].Description, "Discoverable:false") {
		t.Fatal("Finder authored limitation hidden")
	}
}
func TestAppleBuiltinContentDeliveryNativeCarrierObservations(t *testing.T) {
	raw := contentDeliveryPinned(t, "tests/apple-builtin-content-delivery-native-states-20261206.json", "bd5762bf2a57c26b25181e847ca673cf03fa7c4dce6daf50d2c396fb20483e98")
	var rows []struct {
		Name, Identifier, Error string
		IsMissing               bool
		Submitted, Serialized   map[string]any
		Validity                map[string]bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 17 {
		t.Fatal("original case count changed")
	}
	for _, row := range rows {
		t.Run(row.Name, func(t *testing.T) {
			if row.IsMissing || row.Error != "" {
				t.Fatal("native action failed", row)
			}
			if len(row.Submitted) != len(row.Serialized) || len(row.Validity) != len(row.Submitted) {
				t.Fatal("state observation incomplete")
			}
			for key, value := range row.Submitted {
				expected := value
				valid := true
				if key == "WFApp" && (row.Name == "share-installed-app-descriptor" || row.Name == "share-app-string-boundary") {
					expected = map[string]any{"BundleIdentifier": "com.apple.TextEdit", "Name": "TextEdit", "TeamIdentifier": "0000000000"}
				}
				if row.Name == "lightroom-group-reference-boundary" && key == "presetGroup" {
					expected = "Color"
				}
				if row.Name == "lightroom-empty-preset-boundary" && key == "preset" {
					expected = nil
					valid = false
				}
				if row.Validity[key] != valid || !plistValuesStrictlyEqual(row.Serialized[key], expected) {
					t.Fatal("native observation or recorded normalization changed", key, row)
				}
			}
		})
	}
}
func TestAppleBuiltinContentDeliveryDynamicStringStates(t *testing.T) {
	cases := []struct{ name, label, key, source, kind string }{
		{"importToLightroom", "presetGroup", "presetGroup", "Ask", "Ask"},
		{"convertImageInFinder", "format", "WFFileFormat", "ShortcutInput", "ExtensionInput"},
		{"convertImageInFinder", "size", "WFSize", "ShortcutInput", "ExtensionInput"},
		{"convertImageInFinder", "format", "WFFileFormat", "Ask", "Ask"},
		{"convertImageInFinder", "size", "WFSize", "Ask", "Ask"},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s_%s_%s/legacy_%t", tc.name, tc.label, tc.kind, legacy), func(t *testing.T) {
				d := contentDeliveryDefinition(t, tc.name)
				expected := map[string]any{d.parameters[0].key: trelloTestAttachment("ExtensionInput"), tc.key: trelloTestAttachment(tc.kind)}
				contentDeliveryRequireNatural(t, contentDeliveryCall(t, legacy, tc.name, map[string]string{tc.label: tc.source}), legacy, d, expected)
			})
		}
	}
}
func TestAppleBuiltinContentDeliveryShareDescriptorNatural(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			d := contentDeliveryDefinition(t, "shareWithApps")
			contentDeliveryRequireNatural(t, contentDeliveryCall(t, legacy, d.name, map[string]string{"appID": strconv.Quote("com.apple.TextEdit")}), legacy, d, map[string]any{"WFInput": trelloTestAttachment("ExtensionInput"), "WFApp": map[string]any{"BundleIdentifier": "com.apple.TextEdit"}})
		})
	}
}
func TestAppleBuiltinContentDeliveryReferenceBoundary(t *testing.T) {
	for _, tc := range []struct{ name, label string }{{"shareWithApps", "content"}, {"importToLightroom", "photos"}, {"importToLightroom", "preset"}, {"openInGoodReader", "file"}, {"convertImageInFinder", "image"}} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s_%s/legacy_%t", tc.name, tc.label, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				good := compileForMobileMode(contentDeliveryCall(t, legacy, tc.name, map[string]string{tc.label: "ShortcutInput"})+"\n", "reference positive", mode, false)
				if !good.OK || good.PlistBase64 == "" {
					t.Fatal("positive reference failed", good.Error)
				}
				for _, value := range []string{strconv.Quote("literal"), "123", "true", "[]", "{}"} {
					bad := compileForMobileMode(contentDeliveryCall(t, legacy, tc.name, map[string]string{tc.label: value})+"\n", "reference boundary", mode, false)
					if bad.OK || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
						t.Fatal("literal escaped native reference boundary", value, bad)
					}
				}
			})
		}
	}
}
func TestAppleBuiltinContentDeliveryCompileAndRoundTrip(t *testing.T) {
	input, ask := trelloTestAttachment("ExtensionInput"), trelloTestAttachment("Ask")
	cases := []struct {
		name, callable string
		values         map[string]string
		expected       map[string]any
	}{
		{"share_minimal", "shareWithApps", nil, map[string]any{"WFInput": input}},
		{"share_nil_app", "shareWithApps", map[string]string{"appID": "nil"}, map[string]any{"WFInput": input}},
		{"lightroom_minimal", "importToLightroom", nil, map[string]any{"WFInput": input}},
		{"lightroom_inactive", "importToLightroom", map[string]string{"applyPreset": "false", "presetGroup": strconv.Quote("Color")}, map[string]any{"WFInput": input, "applyPreset": false, "presetGroup": "Color"}},
		{"lightroom_preset", "importToLightroom", map[string]string{"applyPreset": "true", "presetGroup": strconv.Quote("B&W"), "preset": "ShortcutInput"}, map[string]any{"WFInput": input, "applyPreset": true, "presetGroup": "B&W", "preset": input}},
		{"lightroom_all_ask", "importToLightroom", map[string]string{"applyPreset": "Ask", "presetGroup": "Ask", "preset": "Ask"}, map[string]any{"WFInput": input, "applyPreset": ask, "presetGroup": ask, "preset": ask}},
		{"lightroom_all_nil", "importToLightroom", map[string]string{"applyPreset": "nil", "presetGroup": "nil", "preset": "nil"}, map[string]any{"WFInput": input}},
		{"lightroom_bool_reference", "importToLightroom", map[string]string{"applyPreset": "ShortcutInput"}, map[string]any{"WFInput": input, "applyPreset": input}},
		{"goodreader_minimal", "openInGoodReader", nil, map[string]any{"WFInput": input}},
		{"goodreader_clipboard", "openInGoodReader", map[string]string{"file": "Clipboard"}, map[string]any{"WFInput": trelloTestAttachment("Clipboard")}},
		{"finder_minimal", "convertImageInFinder", nil, map[string]any{"WFImage": input}},
		{"finder_all_nil", "convertImageInFinder", map[string]string{"format": "nil", "size": "nil", "preserveMetadata": "nil"}, map[string]any{"WFImage": input}},
		{"finder_explicit_false", "convertImageInFinder", map[string]string{"format": strconv.Quote("PNG"), "size": strconv.Quote("Original"), "preserveMetadata": "false"}, map[string]any{"WFImage": input, "WFFileFormat": "PNG", "WFSize": "Original", "WFPreserveMetadata": false}},
		{"finder_bool_reference", "convertImageInFinder", map[string]string{"preserveMetadata": "ShortcutInput"}, map[string]any{"WFImage": input, "WFPreserveMetadata": input}},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				contentDeliveryRequireNatural(t, contentDeliveryCall(t, legacy, tc.callable, tc.values), legacy, contentDeliveryDefinition(t, tc.callable), tc.expected)
			})
		}
	}
	for _, d := range contentDeliveryTestDefinitions {
		for _, p := range d.parameters {
			for _, choice := range p.choices {
				t.Run(d.name+"_"+p.name+"_"+choice, func(t *testing.T) {
					contentDeliveryRequireNatural(t, contentDeliveryCall(t, false, d.name, map[string]string{p.name: strconv.Quote(choice)}), false, d, map[string]any{d.parameters[0].key: input, p.key: choice})
				})
			}
		}
	}
}
func TestAppleBuiltinContentDeliveryInvalidArguments(t *testing.T) {
	cases := []struct {
		name, callable string
		values         map[string]string
	}{
		{"share_required_nil", "shareWithApps", map[string]string{"content": "nil"}},
		{"share_ask_input", "shareWithApps", map[string]string{"content": "Ask"}},
		{"share_dynamic_app", "shareWithApps", map[string]string{"appID": "ShortcutInput"}},
		{"share_app_number", "shareWithApps", map[string]string{"appID": "4"}},
		{"share_app_interpolation", "shareWithApps", map[string]string{"appID": strconv.Quote("{ShortcutInput}")}},
		{"lightroom_required_nil", "importToLightroom", map[string]string{"photos": "nil"}},
		{"lightroom_ask_input", "importToLightroom", map[string]string{"photos": "Ask"}},
		{"lightroom_group_reference", "importToLightroom", map[string]string{"presetGroup": "ShortcutInput"}},
		{"lightroom_group_clipboard", "importToLightroom", map[string]string{"presetGroup": "Clipboard"}},
		{"lightroom_unknown_group", "importToLightroom", map[string]string{"presetGroup": strconv.Quote("FutureGroup")}},
		{"lightroom_preset_clipboard", "importToLightroom", map[string]string{"preset": "Clipboard"}},
		{"lightroom_bool_number", "importToLightroom", map[string]string{"applyPreset": "1"}},
		{"lightroom_bool_text", "importToLightroom", map[string]string{"applyPreset": strconv.Quote("false")}},
		{"goodreader_required_nil", "openInGoodReader", map[string]string{"file": "nil"}},
		{"goodreader_ask_input", "openInGoodReader", map[string]string{"file": "Ask"}},
		{"finder_required_nil", "convertImageInFinder", map[string]string{"image": "nil"}},
		{"finder_ask_input", "convertImageInFinder", map[string]string{"image": "Ask"}},
		{"finder_wrong_format", "convertImageInFinder", map[string]string{"format": strconv.Quote("GIF")}},
		{"finder_wrong_size", "convertImageInFinder", map[string]string{"size": strconv.Quote("original")}},
		{"finder_format_clipboard", "convertImageInFinder", map[string]string{"format": "Clipboard"}},
		{"finder_bool_number", "convertImageInFinder", map[string]string{"preserveMetadata": "0"}},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				control := compileForMobileMode(contentDeliveryCall(t, legacy, tc.callable, nil)+"\n", "content delivery positive control", mode, false)
				if !control.OK || control.PlistBase64 == "" {
					t.Fatal("positive control failed", control.Error)
				}
				values := tc.values
				if !legacy && tc.name == "share_app_interpolation" {
					// V2 plain quoted braces are literal; interpolation requires f"...".
					values = map[string]string{"appID": `f"{ShortcutInput}"`}
				}
				code := contentDeliveryCall(t, legacy, tc.callable, values) + "\n"
				bad := compileForMobileMode(code, "content delivery invalid input", mode, false)
				if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatalf("invalid input escaped boundary: %s %+v", code, bad)
				}
			})
		}
	}
}
func TestAppleBuiltinContentDeliveryOpaqueNativeShapesStayExact(t *testing.T) {
	cases := []struct {
		name, callable, key string
		value               any
	}{
		{"share_rich_descriptor", "shareWithApps", "WFApp", map[string]any{"BundleIdentifier": "com.apple.TextEdit", "Name": "TextEdit", "TeamIdentifier": "0000000000"}},
		{"share_native_reference", "shareWithApps", "WFApp", trelloTestAttachment("ExtensionInput")},
		{"share_legacy_string", "shareWithApps", "WFApp", "com.apple.TextEdit"},
		{"share_legacy_parameter_key", "shareWithApps", "WFAppIdentifier", "com.apple.TextEdit"},
		{"share_malformed_identifier", "shareWithApps", "WFApp", map[string]any{"BundleIdentifier": int64(42)}},
		{"share_extra_descriptor_key", "shareWithApps", "WFApp", map[string]any{"BundleIdentifier": "com.apple.TextEdit", "FutureDescriptorField": false}},
		{"share_absent_identifier", "shareWithApps", "WFApp", map[string]any{}},
		{"lightroom_static_opaque", "importToLightroom", "preset", map[string]any{"opaqueTestValue": []any{int64(0), false, ""}}},
		{"lightroom_empty_preset", "importToLightroom", "preset", ""},
		{"lightroom_unqualified_group_reference", "importToLightroom", "presetGroup", trelloTestAttachment("ExtensionInput")},
		{"lightroom_group_tokens", "importToLightroom", "presetGroup", trelloTestText("ExtensionInput")},
		{"finder_format_tokens", "convertImageInFinder", "WFFileFormat", trelloTestText("ExtensionInput")},
		{"finder_unknown_size", "convertImageInFinder", "WFSize", "FutureSize"},
		{"finder_integer_bool", "convertImageInFinder", "WFPreserveMetadata", int64(0)},
		{"goodreader_literal_content", "openInGoodReader", "WFInput", "saved literal"},
		{"unknown_native_field", "openInGoodReader", "FutureContentDeliveryField", map[string]any{"empty": []any{}, "false": false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(contentDeliveryCall(t, true, tc.callable, nil)+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			a := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			p := a["WFWorkflowActionParameters"].(map[string]any)
			p[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "content-delivery-opaque-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) != 1 || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("opaque native shape reinterpreted", o.plan)
				}
			}
		})
	}
}
func TestAppleBuiltinContentDeliveryParameterPresence(t *testing.T) {
	for _, d := range contentDeliveryTestDefinitions {
		for _, present := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/present_%t", d.name, present), func(t *testing.T) {
				root, err := compileHybridSource(contentDeliveryCall(t, true, d.name, nil)+"\n", true)
				if err != nil {
					t.Fatal(err)
				}
				a := root["WFWorkflowActions"].([]any)[0].(map[string]any)
				if present {
					a["WFWorkflowActionParameters"] = map[string]any{}
				} else {
					delete(a, "WFWorkflowActionParameters")
				}
				for _, o := range p15NativeImportRoundTrip(t, "content-delivery-presence-"+d.name, root, plist.XMLFormat, plist.BinaryFormat) {
					got := o.compiled["WFWorkflowActions"].([]any)[0].(map[string]any)
					p, exists := got["WFWorkflowActionParameters"]
					if exists != present || (exists && !plistValuesStrictlyEqual(p, map[string]any{})) {
						t.Fatal("whole parameter presence changed")
					}
					if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
						t.Fatal("required input fabricated")
					}
				}
			})
		}
	}
}
func TestAppleBuiltinContentDeliveryOpaqueLiteralAppID(t *testing.T) {
	for _, value := range []string{"", "Com.App.Mixed", "literal {braces}", "שלום 🧪", "path\\with\"quote"} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%q/legacy_%t", value, legacy), func(t *testing.T) {
				literal := strconv.Quote(value)
				if legacy && strings.Contains(value, "{") {
					literal = "'" + value + "'"
				}
				d := contentDeliveryDefinition(t, "shareWithApps")
				contentDeliveryRequireNatural(t, contentDeliveryCall(t, legacy, d.name, map[string]string{"appID": literal}), legacy, d, map[string]any{"WFInput": trelloTestAttachment("ExtensionInput"), "WFApp": map[string]any{"BundleIdentifier": value}})
			})
		}
	}
}
func TestAppleBuiltinContentDeliveryWorkflowReferences(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := "let image=getVariable(ShortcutInput)\nlet converted=convertImageInFinder(image,format:\"PNG\",size:\"Original\",preserveMetadata:false)\nlet imported=importToLightroom(converted,applyPreset:false)\nlet opened=openInGoodReader(imported)\nlet shared=shareWithApps(opened)\ngetVariable(shared)\n"
			if legacy {
				source = "const image=getVariable(ShortcutInput)\nconst converted=convertImageInFinder(image,\"PNG\",\"Original\",false)\nconst imported=importToLightroom(converted,false)\nconst opened=openInGoodReader(imported)\nconst shared=shareWithApps(opened)\ngetVariable(shared)\n"
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			verify := func(root map[string]any) {
				rows := root["WFWorkflowActions"].([]any)
				ids := []string{"getvariable", "image.convert.finder", "lightroom.import", "goodreader.open", "runextension", "getvariable"}
				if !legacy {
					ids = append(ids, "nothing")
				}
				if len(rows) != len(ids) {
					t.Fatal("synthetic/missing action", len(rows))
				}
				parameters := make([]map[string]any, len(rows))
				for i, row := range rows {
					a := row.(map[string]any)
					if a["WFWorkflowActionIdentifier"] != "is.workflow.actions."+ids[i] {
						t.Fatal("action order changed", i, a)
					}
					parameters[i], _ = a["WFWorkflowActionParameters"].(map[string]any)
				}
				for _, edge := range []struct {
					consumer, producer int
					key                string
				}{{1, 0, "WFImage"}, {2, 1, "WFInput"}, {3, 2, "WFInput"}, {4, 3, "WFInput"}, {5, 4, "WFVariable"}} {
					carrier, ok := parameters[edge.consumer][edge.key].(map[string]any)
					if !ok || carrier["WFSerializationType"] != "WFTextTokenAttachment" {
						t.Fatal("missing native attachment", edge)
					}
					ref, ok := carrier["Value"].(map[string]any)
					id, _ := parameters[edge.producer]["UUID"].(string)
					if !ok || id == "" || ref["Type"] != "ActionOutput" || ref["OutputUUID"] != id {
						t.Fatal("real producer edge changed", edge, ref)
					}
				}
				if _, present := parameters[4]["WFApp"]; present {
					t.Fatal("omitted app injected")
				}
				if _, present := parameters[2]["preset"]; present {
					t.Fatal("omitted preset injected")
				}
			}
			verify(root)
			for _, o := range p15NativeImportRoundTrip(t, "content-delivery-workflow", root, plist.XMLFormat, plist.BinaryFormat) {
				verify(o.compiled)
				if o.fidelity == "hybrid" {
					for _, i := range []int{1, 2, 3, 4} {
						if o.plan == nil || o.plan.Decisions[i].Classification != "NATURAL_VERIFIED" {
							t.Fatal("referenced action lost named import", o.plan)
						}
					}
				}
			}
		})
	}
}

func TestAppleBuiltinContentDeliveryShareLiteralSchema(t *testing.T) {
	action, ok := schema.DefaultRegistry().LookupAction("shareWithApps")
	if !ok || action.AppleIdentifier != "is.workflow.actions.runextension" {
		t.Fatal("Share schema identity missing")
	}
	var matches int
	for _, parameter := range action.Parameters {
		if parameter.ID != "appID" {
			continue
		}
		matches++
		if parameter.WireKey != "WFApp" || !parameter.Optional || !parameter.Literal ||
			!slices.Equal(parameter.AcceptedForms, []string{"literal"}) {
			t.Fatalf("opaque literal appID authoring contract widened: %+v", parameter)
		}
	}
	if matches != 1 {
		t.Fatalf("appID schema occurrence count = %d, want 1", matches)
	}
}
