package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
	"testing"
)

type appleMapsObservedState struct {
	Input      any
	Serialized any
	StateClass string
}
type appleMapsObservedParameter struct {
	Key, HelperClass string
	States           []appleMapsObservedState
}
type appleMapsObservedAction struct {
	OuterIdentifier, DescriptorClass string
	Descriptor                       map[string]any
	Parameters                       []appleMapsObservedParameter
}

func appleMapsOriginalAction(t *testing.T, intent string) appleMapsObservedAction {
	t.Helper()
	var evidence struct{ Native []appleMapsObservedAction }
	raw := contentDeliveryPinned(t, "testdata/apple-maps-navigation-native/metadata.json", "d10bea6b40ca797fe12bee8414b73c4ff0273bccdff06e4d054422d8130543bc")
	if err := json.Unmarshal(raw, &evidence); err != nil {
		t.Fatal(err)
	}
	if len(evidence.Native) != 3 {
		t.Fatal("original three-action metadata changed")
	}
	for _, action := range evidence.Native {
		if action.OuterIdentifier == "com.apple.Maps."+intent {
			if action.DescriptorClass != "INAppIntentDescriptor" || action.Descriptor["AppIntentIdentifier"] != intent || action.Descriptor["BundleIdentifier"] != "com.apple.Maps" {
				t.Fatal("original native descriptor identity changed")
			}
			return action
		}
	}
	t.Fatal("missing original Maps observation", intent)
	return appleMapsObservedAction{}
}

func appleMapsOriginalLiteral(t *testing.T, action appleMapsObservedAction, key, input string) any {
	t.Helper()
	for _, p := range action.Parameters {
		if p.Key != key {
			continue
		}
		for _, state := range p.States {
			if value, ok := state.Input.(string); ok && value == input {
				return state.Serialized
			}
		}
	}
	t.Fatal("unobserved native literal", action.OuterIdentifier, key, input)
	return nil
}

// This source-level gate starts on the immutable previous catalog. It remains
// the same gate when the three actually qualified native actions are registered.
// Entity/reference runtime compatibility is a separate provider boundary.
func TestAppleMapsNavigationNamedAuthoring(t *testing.T) {
	cases := []struct {
		name, intent, legacy, v2 string
		referenceKeys            []string
		literalKey, literalInput string
	}{
		{"showPlacesInMaps", "MapsShowPlacesInAppIntent",
			"showPlacesInMaps(ShortcutInput, ShortcutInput, \"Cherri coverage\")",
			"showPlacesInMaps(ShortcutInput, attributes: ShortcutInput, languageId: \"Cherri coverage\")",
			[]string{"places", "attributes"}, "languageId", "Cherri coverage"},
		{"startMapsNavigation", "StartNavigationIntent",
			"startMapsNavigation(ShortcutInput, ShortcutInput, \"driving\")",
			"startMapsNavigation(ShortcutInput, destinations: ShortcutInput, transportationType: \"driving\")",
			[]string{"origin", "destinations"}, "transportationType", "driving"},
		{"updateMapsNavigation", "UpdateNavigationIntent",
			"updateMapsNavigation(ShortcutInput, ShortcutInput)",
			"updateMapsNavigation(ShortcutInput, waypoints: ShortcutInput)",
			[]string{"navigation", "waypoints"}, "", ""},
	}
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			if _, err := compileHybridSource("getVariable(ShortcutInput)\n", legacy); err != nil {
				t.Fatalf("unchanged original reference control failed: %v", err)
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					original := appleMapsOriginalAction(t, tc.intent)
					source := tc.v2
					if legacy {
						source = tc.legacy
					}
					root, err := compileHybridSource(source+"\n", legacy)
					if err != nil {
						t.Fatal(err)
					}
					want := map[string]any{"AppIntentDescriptor": original.Descriptor}
					for _, key := range tc.referenceKeys {
						want[key] = trelloTestAttachment("ExtensionInput")
					}
					if tc.literalKey != "" {
						want[tc.literalKey] = appleMapsOriginalLiteral(t, original, tc.literalKey, tc.literalInput)
					}
					if err := appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: original.OuterIdentifier, explicit: want}, legacy); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}

type appleMapsTestParameter struct {
	name, key, profile string
	optional           bool
}
type appleMapsTestSpec struct {
	name, intent string
	parameters   []appleMapsTestParameter
}

func appleMapsTestSpecs() []appleMapsTestSpec {
	return []appleMapsTestSpec{
		{"showPlacesInMaps", "MapsShowPlacesInAppIntent", []appleMapsTestParameter{
			{"places", "places", "array", false}, {"attributes", "attributes", "array", false}, {"languageId", "languageId", "text", false},
		}},
		{"startMapsNavigation", "StartNavigationIntent", []appleMapsTestParameter{
			{"origin", "origin", "entity", false}, {"destinations", "destinations", "array", false}, {"transportationType", "transportationType", "transport", false}, {"preferences", "preferences", "array", true},
		}},
		{"updateMapsNavigation", "UpdateNavigationIntent", []appleMapsTestParameter{
			{"navigation", "navigation", "entity", false}, {"waypoints", "waypoints", "array", false},
		}},
	}
}

func appleMapsTestCall(spec appleMapsTestSpec, legacy bool, values map[string]string) string {
	last := -1
	for i, p := range spec.parameters {
		if _, ok := values[p.name]; ok || !p.optional {
			last = i
		}
	}
	args := []string{}
	for i, p := range spec.parameters {
		value, present := values[p.name]
		if !present && !p.optional {
			value = "ShortcutInput"
			if p.profile == "text" {
				value = strconv.Quote("Cherri coverage")
			}
			if p.profile == "transport" {
				value = strconv.Quote("driving")
			}
			present = true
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
				value = p.name + ": " + value
			}
			args = append(args, value)
		}
	}
	return spec.name + "(" + strings.Join(args, ", ") + ")"
}

func appleMapsTestExpected(t *testing.T, spec appleMapsTestSpec, values map[string]any) map[string]any {
	t.Helper()
	original := appleMapsOriginalAction(t, spec.intent)
	want := map[string]any{"AppIntentDescriptor": original.Descriptor}
	for _, p := range spec.parameters {
		if p.optional {
			continue
		}
		switch p.profile {
		case "text":
			want[p.key] = appleMapsOriginalLiteral(t, original, p.key, "Cherri coverage")
		case "transport":
			want[p.key] = appleMapsOriginalLiteral(t, original, p.key, "driving")
		default:
			want[p.key] = trelloTestAttachment("ExtensionInput")
		}
	}
	for key, value := range values {
		want[key] = value
	}
	return want
}

func appleMapsTestNatural(t *testing.T, spec appleMapsTestSpec, legacy bool, values map[string]string, wire map[string]any) map[string]any {
	t.Helper()
	root, err := compileHybridSource(appleMapsTestCall(spec, legacy, values)+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.Maps." + spec.intent, explicit: appleMapsTestExpected(t, spec, wire)}, legacy); err != nil {
		t.Fatal(err)
	}
	for _, outcome := range p15NativeImportRoundTrip(t, "maps-"+spec.name, root, plist.XMLFormat, plist.BinaryFormat) {
		if outcome.fidelity == "hybrid" && (outcome.plan == nil || len(outcome.plan.Decisions) == 0 || outcome.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(outcome.source, spec.name+"(")) {
			t.Fatalf("qualified native Maps graph lost natural strict import: %+v\n%s", outcome.plan, outcome.source)
		}
	}
	return root
}

func TestAppleMapsNavigationTransportationCarrier(t *testing.T) {
	spec := appleMapsTestSpecs()[1]
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			root, err := compileHybridSource(appleMapsTestCall(spec, legacy, map[string]string{"transportationType": "ShortcutInput"})+"\n", legacy)
			if err != nil {
				t.Fatal(err)
			}
			if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.Maps." + spec.intent, explicit: appleMapsTestExpected(t, spec, map[string]any{"transportationType": trelloTestAttachment("ExtensionInput")})}, legacy); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAppleMapsNavigationTransportationNaturalImport(t *testing.T) {
	spec := appleMapsTestSpecs()[1]
	for _, option := range []string{"driving", "walking", "transit", "cycling", "any"} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", option, legacy), func(t *testing.T) {
				original := appleMapsOriginalAction(t, spec.intent)
				appleMapsTestNatural(t, spec, legacy, map[string]string{"transportationType": strconv.Quote(option)}, map[string]any{"transportationType": appleMapsOriginalLiteral(t, original, "transportationType", option)})
			})
		}
	}
}

func TestAppleMapsNavigationPrePromotionBoundary(t *testing.T) {
	for _, spec := range appleMapsTestSpecs() {
		for _, p := range spec.parameters {
			if p.profile != "array" && p.profile != "entity" {
				continue
			}
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s_%s/legacy_%t", spec.name, p.name, legacy), func(t *testing.T) {
					mode := string(MobileCompileModeV2)
					if legacy {
						mode = string(MobileCompileModeLegacy)
					}
					good := compileForMobileMode(appleMapsTestCall(spec, legacy, nil)+"\n", "maps original reference control", mode, false)
					if !good.OK || good.PlistBase64 == "" {
						t.Fatal("positive native reference control failed", good.Error)
					}
					values := []string{strconv.Quote("not a native entity"), "123", "true", "{}", "[\"opaque\"]"}
					if p.profile == "entity" {
						values = append(values, "[]")
					}
					for _, value := range values {
						source := appleMapsTestCall(spec, legacy, map[string]string{p.name: value}) + "\n"
						bad := compileForMobileMode(source, "maps native reference boundary", mode, false)
						if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
							t.Fatalf("unqualified literal was promoted into a native value: %s\n%+v", source, bad)
						}
					}
				})
			}
		}
	}
}

func appleMapsTestAction(t *testing.T, root map[string]any, identifier string) (int, map[string]any) {
	t.Helper()
	found := -1
	var params map[string]any
	for i, row := range root["WFWorkflowActions"].([]any) {
		action := row.(map[string]any)
		if action["WFWorkflowActionIdentifier"] == identifier {
			if found >= 0 {
				t.Fatal("unexpected duplicate test action", identifier)
			}
			found = i
			params = action["WFWorkflowActionParameters"].(map[string]any)
		}
	}
	if found < 0 {
		t.Fatal("expected native action missing", identifier)
	}
	return found, params
}

func appleMapsTestReferenceBody(t *testing.T, value any, text bool) map[string]any {
	t.Helper()
	token, ok := value.(map[string]any)
	if !ok {
		t.Fatal("missing native reference token", value)
	}
	body, ok := token["Value"].(map[string]any)
	if !ok {
		t.Fatal("missing native reference body", value)
	}
	if text {
		if token["WFSerializationType"] != "WFTextTokenString" || body["string"] != "\uFFFC" {
			t.Fatal("original language token carrier changed", value)
		}
		ranges, ok := body["attachmentsByRange"].(map[string]any)
		if !ok || len(ranges) != 1 {
			t.Fatal("language reference range changed", value)
		}
		body, ok = ranges["{0, 1}"].(map[string]any)
		if !ok {
			t.Fatal("language reference lost original range", value)
		}
	} else if token["WFSerializationType"] != "WFTextTokenAttachment" {
		t.Fatal("native attachment carrier changed", value)
	}
	return body
}

func TestAppleMapsNavigationRetainedNativeObservations(t *testing.T) {
	var observation struct {
		Status     string
		Parameters []struct {
			Identifier, Key, HelperClass, ParameterClass, StateClass string
			States                                                   []struct {
				Name, Route, StateClass, Error string
				Input, Serialized              any
				Accepted, Valid                bool
			}
		}
	}
	raw := contentDeliveryPinned(t, "testdata/apple-maps-navigation-native/carriers.json", "8519fda19c3f160811287886095d3a6250208ec0c72bd00ba9f11b14d00cf1cf")
	if err := json.Unmarshal(raw, &observation); err != nil {
		t.Fatal(err)
	}
	if observation.Status != "OBSERVED" || len(observation.Parameters) != 9 {
		t.Fatal("original nine-field observation changed")
	}
	attempts, exact, refs, empty, text, routeErrors, wrapperRefusal := 0, 0, 0, 0, 0, 0, 0
	for _, p := range observation.Parameters {
		t.Run(p.Identifier+"/"+p.Key, func(t *testing.T) {
			if p.HelperClass == "" || p.ParameterClass == "" || p.StateClass == "" {
				t.Fatal("actual native metadata missing")
			}
			for _, state := range p.States {
				attempts++
				if state.Accepted && state.Valid {
					if !plistValuesStrictlyEqual(state.Input, state.Serialized) {
						t.Fatal("accepted state lost original typed wire", state)
					}
					exact++
					switch state.Name {
					case "ActionOutput", "ExtensionInput", "Variable":
						refs++
						body := appleMapsTestReferenceBody(t, state.Serialized, p.Key == "languageId")
						if body["Type"] != state.Name {
							t.Fatal("original reference kind changed", state)
						}
					case "literal-empty-array":
						items, ok := state.Serialized.([]any)
						if !ok || len(items) != 0 {
							t.Fatal("original explicit array changed", state)
						}
						empty++
					case "literal-empty", "literal-Unicode":
						text++
					default:
						t.Fatal("unplanned accepted state", state.Name)
					}
				} else if state.Name == "phase01-observed-driving-wrapper" {
					if state.Accepted || state.Error != "" {
						t.Fatal("original nil reconstruction outcome changed")
					}
					wrapperRefusal++
				} else {
					if state.Error == "" || !strings.Contains(state.Error, "valueType") || state.Route != "original-link-value" {
						t.Fatal("original link-value exception changed", state)
					}
					routeErrors++
				}
			}
		})
	}
	if attempts != 55 || exact != 34 || refs != 27 || empty != 5 || text != 2 || routeErrors != 20 || wrapperRefusal != 1 {
		t.Fatalf("retained observation accounting changed: %d/%d refs%d empty%d text%d errors%d nil%d", attempts, exact, refs, empty, text, routeErrors, wrapperRefusal)
	}
	// These are constructor observations, not Maps navigation executions.
}

func TestAppleMapsNavigationCatalogMetadata(t *testing.T) {
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		Source struct {
			Actions []struct {
				OuterIdentifier      string
				Discoverable         bool
				VisibilityMetadata   struct{ AssistantOnly, IsDiscoverable bool }
				RequiredCapabilities []any
				Parameters           []struct {
					Key             string
					Optional        bool
					DeclaredDefault any
				}
			}
		}
	}
	if err = json.Unmarshal(contentDeliveryPinned(t, "testdata/apple-maps-navigation-native/metadata.json", "d10bea6b40ca797fe12bee8414b73c4ff0273bccdff06e4d054422d8130543bc"), &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Source.Actions) != 3 {
		t.Fatal("original metadata count changed")
	}
	for i, spec := range appleMapsTestSpecs() {
		t.Run(spec.name, func(t *testing.T) {
			got, ok := catalog[spec.name]
			typed, typedOK := schema.DefaultRegistry().LookupAction(spec.name)
			source := original.Source.Actions[i]
			native := appleMapsOriginalAction(t, spec.intent)
			if !ok || !typedOK || got.ShortcutIdentifier != "com.apple.Maps."+spec.intent || typed.AppleIdentifier != got.ShortcutIdentifier || got.AppIntent == nil || typed.AppIntent == nil || got.AppIntent.BundleIdentifier != "com.apple.Maps" || got.AppIntent.AppIntentIdentifier != spec.intent || got.AppIntent.Name != native.Descriptor["Name"] || got.AppIntent.TeamIdentifier != native.Descriptor["TeamIdentifier"] {
				t.Fatal("original identity/catalog/schema mismatch", got)
			}
			if got.Category != "location" || got.Subcategory != "Maps" || len(got.Parameters) != len(spec.parameters) || len(typed.Parameters) != len(spec.parameters) || len(source.Parameters) != len(spec.parameters) {
				t.Fatal("catalog field/category mismatch", got)
			}
			if source.OuterIdentifier != got.ShortcutIdentifier || !source.Discoverable || !source.VisibilityMetadata.IsDiscoverable || source.VisibilityMetadata.AssistantOnly || len(source.RequiredCapabilities) != 0 {
				t.Fatal("original eligibility changed")
			}
			for j, p := range spec.parameters {
				g, sp := got.Parameters[j], source.Parameters[j]
				wantOptional := sp.Optional || sp.DeclaredDefault != nil
				if g.Name != p.name || g.Key != p.key || sp.Key != p.key || g.Optional != wantOptional || p.optional != wantOptional || g.Default != nil || typed.Parameters[j].WireKey != p.key || typed.Parameters[j].Optional != p.optional {
					t.Fatal("native parameter order/default/presence mismatch", g, sp)
				}
				if p.profile == "transport" {
					if g.Enum != "appleMapsTransportationType" || !reflect.DeepEqual(g.EnumValues, []string{"driving", "walking", "transit", "cycling", "any"}) || !reflect.DeepEqual(typed.Parameters[j].AcceptedForms, []string{"literal", "attachment(output)", "attachment(variable)"}) {
						t.Fatal("transport enum/carrier schema changed", g, typed.Parameters[j])
					}
				}
			}
			wantOutput := "variable"
			if i == 0 {
				wantOutput = ""
			}
			if got.OutputType != wantOutput {
				t.Fatal("native session output/catalog type changed", got.OutputType)
			}
		})
	}
}

func TestAppleMapsNavigationAllReferenceKinds(t *testing.T) {
	for _, spec := range appleMapsTestSpecs() {
		for _, legacy := range []bool{true, false} {
			for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, kind, legacy), func(t *testing.T) {
					prelude, expression := "", "ShortcutInput"
					if kind == "ActionOutput" {
						prelude, expression = "let mapsInput=getVariable(ShortcutInput)\n", "mapsInput"
						if legacy {
							prelude = "const mapsInput=getVariable(ShortcutInput)\n"
						}
					} else if kind == "Variable" {
						prelude, expression = "var mapsInput=getVariable(ShortcutInput)\n", "mapsInput"
						if legacy {
							prelude, expression = "@mapsInput=getVariable(ShortcutInput)\n", "@mapsInput"
						}
					}
					values := map[string]string{}
					for _, p := range spec.parameters {
						values[p.name] = expression
					}
					root, err := compileHybridSource(prelude+appleMapsTestCall(spec, legacy, values)+"\n", legacy)
					if err != nil {
						t.Fatal(err)
					}
					verify := func(graph map[string]any) int {
						index, params := appleMapsTestAction(t, graph, "com.apple.Maps."+spec.intent)
						for _, p := range spec.parameters {
							body := appleMapsTestReferenceBody(t, params[p.key], p.profile == "text")
							if body["Type"] != kind {
								t.Fatal("reference kind changed", p.key, body)
							}
							if kind == "Variable" && body["VariableName"] != "mapsInput" {
								t.Fatal("named variable identity changed", body)
							}
							if kind == "ActionOutput" {
								found := false
								for _, row := range graph["WFWorkflowActions"].([]any)[:index] {
									a := row.(map[string]any)
									params, _ := a["WFWorkflowActionParameters"].(map[string]any)
									if id, ok := body["OutputUUID"].(string); ok && id != "" && params["UUID"] == id && a["WFWorkflowActionIdentifier"] == "is.workflow.actions.getvariable" {
										found = true
									}
								}
								if !found {
									t.Fatal("reference has no actual earlier original producer", p.key, body)
								}
							}
						}
						return index
					}
					verify(root)
					for _, o := range p15NativeImportRoundTrip(t, "maps-all-ref-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
						index := verify(o.compiled)
						if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, spec.name+"(")) {
							t.Fatal("qualified reference graph lost natural import", o.plan)
						}
					}
				})
			}
		}
	}
}

func TestAppleMapsNavigationEmptyAndOptionalArrays(t *testing.T) {
	for _, spec := range appleMapsTestSpecs() {
		values := map[string]string{}
		wire := map[string]any{}
		for _, p := range spec.parameters {
			if p.profile == "array" {
				values[p.name] = "[]"
				wire[p.key] = []any{}
			}
		}
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/empty/legacy_%t", spec.name, legacy), func(t *testing.T) {
				appleMapsTestNatural(t, spec, legacy, values, wire)
			})
		}
	}
	spec := appleMapsTestSpecs()[1]
	for _, legacy := range []bool{true, false} {
		for _, omit := range []string{"omitted", "nil"} {
			t.Run(fmt.Sprintf("preferences/%s/legacy_%t", omit, legacy), func(t *testing.T) {
				values := map[string]string{}
				if omit == "nil" {
					values["preferences"] = "nil"
				}
				root := appleMapsTestNatural(t, spec, legacy, values, nil)
				_, params := appleMapsTestAction(t, root, "com.apple.Maps."+spec.intent)
				if _, present := params["preferences"]; present {
					t.Fatal("optional absence was replaced by a native default")
				}
			})
		}
	}
}

func TestAppleMapsNavigationInvalidArguments(t *testing.T) {
	for _, spec := range appleMapsTestSpecs() {
		for _, p := range spec.parameters {
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s_%s/legacy_%t", spec.name, p.name, legacy), func(t *testing.T) {
					mode := string(MobileCompileModeV2)
					if legacy {
						mode = string(MobileCompileModeLegacy)
					}
					badValues := []string{"Ask", "Clipboard", "CurrentDate"}
					if !p.optional {
						badValues = append(badValues, "nil")
					}
					if p.profile == "transport" {
						badValues = append(badValues, strconv.Quote("Driving"), strconv.Quote("futureOption"), "7", "true", "[]", "{}", strconv.Quote("{ShortcutInput}"))
					}
					if p.profile == "text" {
						badValues = append(badValues, "7", "true", "[]", "{}")
					}
					for _, value := range badValues {
						if !legacy && p.profile == "transport" && value == strconv.Quote("{ShortcutInput}") {
							value = "f" + value
						}
						source := appleMapsTestCall(spec, legacy, map[string]string{p.name: value}) + "\n"
						bad := compileForMobileMode(source, "Maps invalid arguments", mode, false)
						if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
							t.Fatalf("invalid native argument escaped: %s\nerror=%s ok=%t", source, bad.Error, bad.OK)
						}
					}
				})
			}
		}
	}
}

func TestAppleMapsNavigationOpaqueTransportOptions(t *testing.T) {
	spec := appleMapsTestSpecs()[1]
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"extra", map[string]any{"identifier": "driving", "value": "driving", "future": true}},
		{"unequal", map[string]any{"identifier": "driving", "value": "walking"}},
		{"unknown", map[string]any{"identifier": "futureOption", "value": "futureOption"}},
		{"numeric", map[string]any{"identifier": 7, "value": 7}},
		{"missing_identifier", map[string]any{"value": "driving"}},
		{"scalar", "driving"},
		{"array", []any{"driving"}},
		{"wrong_token_carrier", trelloTestText("ExtensionInput")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(appleMapsTestCall(spec, true, nil)+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			_, params := appleMapsTestAction(t, root, "com.apple.Maps."+spec.intent)
			params["transportationType"] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "maps-opaque-option-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[0].Classification == "NATURAL_VERIFIED") {
					t.Fatal("unknown transport state was normalized into named authoring", o.plan)
				}
			}
		})
	}
}

func TestAppleMapsNavigationSessionProducerGraph(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			binding := "let "
			if legacy {
				binding = "const "
			}
			specs := appleMapsTestSpecs()
			lines := []string{
				binding + "supplied=getVariable(ShortcutInput)",
				binding + "route=" + appleMapsTestCall(specs[1], legacy, map[string]string{"origin": "supplied", "destinations": "supplied", "transportationType": strconv.Quote("walking"), "preferences": "[]"}),
				binding + "updated=" + appleMapsTestCall(specs[2], legacy, map[string]string{"navigation": "route", "waypoints": "supplied"}),
				appleMapsTestCall(specs[0], legacy, map[string]string{"places": "supplied", "attributes": "[]", "languageId": strconv.Quote("he")}),
			}
			root, err := compileHybridSource(strings.Join(lines, "\n")+"\n", legacy)
			if err != nil {
				t.Fatal(err)
			}
			verify := func(graph map[string]any) {
				ids := []string{"is.workflow.actions.getvariable", "com.apple.Maps.StartNavigationIntent", "com.apple.Maps.UpdateNavigationIntent", "com.apple.Maps.MapsShowPlacesInAppIntent"}
				indexes := []int{}
				params := []map[string]any{}
				for _, id := range ids {
					i, p := appleMapsTestAction(t, graph, id)
					indexes = append(indexes, i)
					params = append(params, p)
				}
				for i := 1; i < len(indexes); i++ {
					if indexes[i] <= indexes[i-1] {
						t.Fatal("original producer ordering changed", indexes)
					}
				}
				for _, edge := range []struct {
					consumer, producer int
					key                string
				}{{1, 0, "origin"}, {1, 0, "destinations"}, {2, 1, "navigation"}, {2, 0, "waypoints"}, {3, 0, "places"}} {
					body := appleMapsTestReferenceBody(t, params[edge.consumer][edge.key], false)
					id, _ := params[edge.producer]["UUID"].(string)
					if id == "" || body["Type"] != "ActionOutput" || body["OutputUUID"] != id {
						t.Fatal("actual original Maps producer edge changed", edge, body)
					}
				}
				for _, index := range []int{1, 2, 3} {
					if _, exists := params[index]["OpenWhenRun"]; exists {
						t.Fatal("unqualified OpenWhenRun injected")
					}
				}
				if !plistValuesStrictlyEqual(params[1]["preferences"], []any{}) || !plistValuesStrictlyEqual(params[3]["attributes"], []any{}) {
					t.Fatal("explicit native empty arrays changed")
				}
				if params[3]["languageId"] != "he" {
					t.Fatal("authored language changed")
				}
			}
			verify(root)
			for _, o := range p15NativeImportRoundTrip(t, "maps-session-graph", root, plist.XMLFormat, plist.BinaryFormat) {
				verify(o.compiled)
				if o.fidelity == "hybrid" {
					for _, id := range []string{"com.apple.Maps.StartNavigationIntent", "com.apple.Maps.UpdateNavigationIntent", "com.apple.Maps.MapsShowPlacesInAppIntent"} {
						i, _ := appleMapsTestAction(t, o.compiled, id)
						if o.plan == nil || o.plan.Decisions[i].Classification != "NATURAL_VERIFIED" {
							t.Fatal("session graph lost named strict import", o.plan)
						}
					}
				}
			}
		})
	}
}

func TestAppleMapsNavigationLanguageText(t *testing.T) {
	spec := appleMapsTestSpecs()[0]
	for _, legacy := range []bool{true, false} {
		for _, value := range []string{"", "מפות <&> 🙂\nline", "literal {Ask}"} {
			label := "literal"
			if value == "" {
				label = "empty"
			} else if strings.Contains(value, "\n") {
				label = "Unicode_multiline"
			} else {
				label = "literal_braces"
			}
			t.Run(fmt.Sprintf("%s/legacy_%t", label, legacy), func(t *testing.T) {
				expression := strconv.Quote(value)
				if legacy && label == "literal_braces" {
					expression = "'literal {Ask}'"
				}
				appleMapsTestNatural(t, spec, legacy, map[string]string{"languageId": expression}, map[string]any{"languageId": value})
			})
		}
		t.Run(fmt.Sprintf("interpolation/legacy_%t", legacy), func(t *testing.T) {
			expression := "f\"prefix {ShortcutInput}\""
			if legacy {
				expression = "\"prefix {ShortcutInput}\""
			}
			want := map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{"string": "prefix \uFFFC", "attachmentsByRange": map[string]any{"{7, 1}": map[string]any{"Type": "ExtensionInput"}}}}
			appleMapsTestNatural(t, spec, legacy, map[string]string{"languageId": expression}, map[string]any{"languageId": want})
		})
		for _, kind := range []string{"Ask", "Clipboard", "CurrentDate"} {
			t.Run(fmt.Sprintf("unsupported_interpolation_%s/legacy_%t", kind, legacy), func(t *testing.T) {
				expression := "f\"prefix {" + kind + "}\""
				mode := string(MobileCompileModeV2)
				if legacy {
					expression = "\"prefix {" + kind + "}\""
					mode = string(MobileCompileModeLegacy)
				}
				bad := compileForMobileMode(appleMapsTestCall(spec, legacy, map[string]string{"languageId": expression})+"\n", "Maps text kind boundary", mode, false)
				if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatal("unqualified interpolation reference escaped", kind, bad.Error)
				}
			})
		}
	}
}

func TestAppleMapsNavigationUnqualifiedOpenWhenRun(t *testing.T) {
	for _, spec := range appleMapsTestSpecs()[1:] {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/reject_named/legacy_%t", spec.name, legacy), func(t *testing.T) {
				code := appleMapsTestCall(spec, legacy, nil)
				extra := ", openWhenRun: false"
				mode := string(MobileCompileModeV2)
				if legacy {
					extra = ", false"
					mode = string(MobileCompileModeLegacy)
					if spec.name == "startMapsNavigation" {
						extra = ", nil, false"
					}
				}
				code = strings.TrimSuffix(code, ")") + extra + ")\n"
				bad := compileForMobileMode(code, "Maps unqualified ToolKit field", mode, false)
				if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatal("unqualified native field entered named authoring", bad.Error)
				}
			})
		}
		for _, tc := range []struct {
			name  string
			value any
		}{{"false", false}, {"reference", trelloTestAttachment("ExtensionInput")}} {
			t.Run(spec.name+"/preserve_"+tc.name, func(t *testing.T) {
				root, err := compileHybridSource(appleMapsTestCall(spec, true, nil)+"\n", true)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, root, "com.apple.Maps."+spec.intent)
				params["OpenWhenRun"] = tc.value
				for _, o := range p15NativeImportRoundTrip(t, "maps-unqualified-open-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					_, restored := appleMapsTestAction(t, o.compiled, "com.apple.Maps."+spec.intent)
					if value, present := restored["OpenWhenRun"]; !present || !plistValuesStrictlyEqual(value, tc.value) {
						t.Fatal("unqualified original field was dropped or normalized", restored)
					}
				}
			})
		}
	}
}
