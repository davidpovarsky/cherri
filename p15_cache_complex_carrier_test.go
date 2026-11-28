package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type p15CacheCarrierRoute struct {
	action, key, class, state string
}

var p15CacheCarrierRoutes = []p15CacheCarrierRoute{
	{"text.match", "text", "WFTextInputParameter", "WFVariableStringParameterState"},
	{"text.replace", "WFInput", "WFTextInputParameter", "WFVariableStringParameterState"},
	{"text.split", "text", "WFTextInputParameter", "WFVariableStringParameterState"},
	{"number", "WFNumberActionNumber", "WFNumberFieldParameter", "WFNumberStringSubstitutableState"},
	// joinText's declared Variable/list input retains the entire content
	// collection. This control must not inherit the Text consumer policy.
	{"text.combine", "text", "", ""},
}

func p15CacheCarrierSamples(t *testing.T) map[string]map[string]any {
	t.Helper()
	var encodingBytes, err = os.ReadFile("docs/apple-runtime/macos-27/parameter-encodings.json")
	if err != nil {
		t.Fatal(err)
	}
	var encodings struct {
		ActionParameters map[string][]struct{ Key, Class, SingleStateClass string }
	}
	if err = json.Unmarshal(encodingBytes, &encodings); err != nil {
		t.Fatal(err)
	}
	var tableBytes []byte
	tableBytes, err = os.ReadFile("docs/apple-runtime/macos-27/encoding-table.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		StateClasses map[string]map[string]any
	}
	if err = json.Unmarshal(tableBytes, &table); err != nil {
		t.Fatal(err)
	}
	var samples = map[string]map[string]any{}
	for _, route := range p15CacheCarrierRoutes {
		var name = route.action + "." + route.key
		if route.state == "" {
			samples[name] = map[string]any{
				"WFSerializationType": "WFTextTokenAttachment",
				"Value":               map[string]any{"Type": "ActionOutput"},
			}
			continue
		}
		var matches int
		for _, field := range encodings.ActionParameters["is.workflow.actions."+route.action] {
			if field.Key == route.key {
				matches++
				if field.Class != route.class || field.SingleStateClass != route.state {
					t.Fatalf("native cache field binding changed for %s: %+v", name, field)
				}
			}
		}
		if matches != 1 {
			t.Fatalf("native cache field is not unique: %s (%d)", name, matches)
		}
		var sample, ok = table.StateClasses[route.state]["variable:ActionOutput"].(map[string]any)
		if !ok {
			t.Fatalf("captured Apple state is absent for %s", name)
		}
		samples[name] = sample
	}
	return samples
}

func p15CacheCarrierRefs(value any) []map[string]any {
	var result []map[string]any
	switch item := value.(type) {
	case map[string]any:
		if item["Type"] == "ActionOutput" {
			result = append(result, item)
		}
		for _, child := range item {
			result = append(result, p15CacheCarrierRefs(child)...)
		}
	case []any:
		for _, child := range item {
			result = append(result, p15CacheCarrierRefs(child)...)
		}
	}
	return result
}

// Only the producer identity is substituted into an independently captured
// native envelope. The wrapper, placeholder and UTF-16 range are not inferred
// from the actual value or the compiler's serialization helpers.
func p15CacheCarrierWireError(actual any, sample map[string]any, prior map[string]string) error {
	var refs = p15CacheCarrierRefs(actual)
	if len(refs) != 1 {
		return fmt.Errorf("expected one producer reference, got %d", len(refs))
	}
	var id, ok = refs[0]["OutputUUID"].(string)
	var name, exists = prior[id]
	if !ok || !exists || name == "" {
		return fmt.Errorf("missing, forward or unnamed producer %q", id)
	}
	var reference = map[string]any{"Type": "ActionOutput", "OutputUUID": id, "OutputName": name}
	var expected = deepClonePlistMap(sample)
	switch expected["WFSerializationType"] {
	case "WFTextTokenString":
		expected["Value"].(map[string]any)["attachmentsByRange"].(map[string]any)["{0, 1}"] = reference
	case "WFTextTokenAttachment":
		expected["Value"] = reference
	default:
		return fmt.Errorf("unexpected captured carrier: %#v", expected)
	}
	if !reflect.DeepEqual(actual, expected) {
		return fmt.Errorf("native carrier mismatch: got %#v; want %#v", actual, expected)
	}
	return nil
}

func TestP15CacheComplexNativeParameterCarriers(t *testing.T) {
	var samples = p15CacheCarrierSamples(t)
	for _, tc := range p15CacheComplexCases() {
		if tc.name != "list_number" && tc.name != "map_text" && tc.name != "null" {
			continue
		}
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				var actions, err = p15CacheCompileRecord(t, p15CacheComplexSource(tc, 300, false), false, profile)
				if err != nil {
					t.Fatal(err)
				}
				for _, route := range p15CacheCarrierRoutes {
					var routeName = route.action + "." + route.key
					t.Run(routeName, func(t *testing.T) {
						var prior = map[string]string{}
						var checked int
						for index, action := range actions {
							var params = action.WFWorkflowActionParameters
							if strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.") == route.action {
								var encoded, encodeErr = json.Marshal(params[route.key])
								if encodeErr != nil {
									t.Fatal(encodeErr)
								}
								var value any
								if err = json.Unmarshal(encoded, &value); err != nil {
									t.Fatal(err)
								}
								// Source Number literals are not dynamic carriers.
								var _, dynamic = value.(map[string]any)
								if route.action != "number" || dynamic {
									if err = p15CacheCarrierWireError(value, samples[routeName], prior); err != nil {
										t.Fatalf("action %d %s: %v", index, routeName, err)
									}
									checked++
								}
							}
							if id, ok := params["UUID"].(string); ok && id != "" {
								if _, exists := prior[id]; exists {
									t.Fatalf("duplicate producer UUID %q", id)
								}
								prior[id], _ = params["CustomOutputName"].(string)
							}
						}
						if checked == 0 {
							t.Fatalf("no actual dynamic %s consumer was checked", routeName)
						}
						t.Logf("%d actual dynamic parameters match independent native envelopes", checked)
					})
				}
			})
		}
	}
}

func TestP15CacheComplexCarrierOracleRejectsCorruption(t *testing.T) {
	var samples = p15CacheCarrierSamples(t)
	const id = "11111111-2222-3333-4444-555555555555"
	var prior = map[string]string{id: "Stored Content"}
	var textSample = deepClonePlistMap(samples["text.split.text"])
	var numberSample = deepClonePlistMap(samples["number.WFNumberActionNumber"])
	for name, sample := range map[string]map[string]any{"text": textSample, "number": numberSample} {
		if err := p15CacheCarrierWireError(sample, sample, prior); err != nil {
			t.Fatalf("positive %s sample rejected: %v", name, err)
		}
	}
	for _, route := range []string{"text.match.text", "text.replace.WFInput", "text.split.text"} {
		t.Run(route+"_bare_attachment", func(t *testing.T) {
			if p15CacheCarrierWireError(numberSample, samples[route], prior) == nil {
				t.Fatal("Text consumer accepted a bare attachment")
			}
		})
	}
	t.Run("number_token_string", func(t *testing.T) {
		if p15CacheCarrierWireError(textSample, numberSample, prior) == nil {
			t.Fatal("NumberString consumer accepted a Text token string")
		}
	})
	t.Run("combine_token_string", func(t *testing.T) {
		if p15CacheCarrierWireError(textSample, samples["text.combine.text"], prior) == nil {
			t.Fatal("list consumer accepted a coercing Text token string")
		}
	})
	for name, mutate := range map[string]func(map[string]any){
		"literal_placeholder_escape": func(v map[string]any) {
			v["Value"].(map[string]any)["string"] = `\uFFFC`
		},
		"wrong_utf16_range": func(v map[string]any) {
			var ranges = v["Value"].(map[string]any)["attachmentsByRange"].(map[string]any)
			ranges["{1, 1}"] = ranges["{0, 1}"]
			delete(ranges, "{0, 1}")
		},
		"unexpected_outer_field": func(v map[string]any) { v["UnqualifiedCarrier"] = true },
		"forward_producer": func(v map[string]any) {
			p15CacheCarrierRefs(v)[0]["OutputUUID"] = "22222222-2222-2222-2222-222222222222"
		},
		"wrong_output_name": func(v map[string]any) {
			p15CacheCarrierRefs(v)[0]["OutputName"] = "Wrong producer"
		},
	} {
		t.Run(name, func(t *testing.T) {
			var changed = deepClonePlistMap(textSample)
			mutate(changed)
			if p15CacheCarrierWireError(changed, textSample, prior) == nil {
				t.Fatal("native carrier corruption accepted")
			}
		})
	}
}
