package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type appleSafariObservedState struct {
	Name        string
	Route       string
	Constructed bool
	Valid       bool
	StateClass  string
	Serialized  any
}
type appleSafariObservedParameter struct {
	Identifier, Key, HelperClass, ParameterClass, StateClass string
	States                                                   []appleSafariObservedState
}
type appleSafariObservedPhase struct {
	Name, RawSHA256, ReceiptSHA256 string
	Parameters                     []appleSafariObservedParameter
}
type appleSafariObservedCarriers struct {
	Schema, SourceMetadataSHA256 string
	Phases                       []appleSafariObservedPhase
}

func appleSafariTestCarriers(t *testing.T) appleSafariObservedCarriers {
	t.Helper()
	var result appleSafariObservedCarriers
	var data = contentDeliveryPinned(t, "testdata/apple-safari-workflows-native/carriers.json", "35527ea98ac8e84797ebf37d90cec8956fadf05f002a1e28e5c9f2646723ca08")
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Schema != "cherri-safari-native-parameter-states/1" || result.SourceMetadataSHA256 != "c939300a2d613fd94b0ecfbd6c06f38f9557ad7f4124bb895f41e7fbb5fed635" || len(result.Phases) != 2 {
		t.Fatal("original native carrier evidence scope changed")
	}
	return result
}

// The old 13 helper-route refusals remain evidence. Whole-field construction
// supplies the missing URL and criteria observations without repeating the old
// 106 valid states; forward construction adds the first 18 View validations.
func TestAppleSafariWorkflowsObservedNativeStates(t *testing.T) {
	var evidence = appleSafariTestCarriers(t)
	var proofs = map[string]map[string]bool{}
	for phaseIndex, phase := range evidence.Phases {
		var attempts, valid int
		for _, parameter := range phase.Parameters {
			for _, state := range parameter.States {
				attempts++
				if !state.Valid {
					continue
				}
				valid++
				if !state.Constructed || state.StateClass == "" {
					t.Fatal("native validity without construction", parameter.Identifier, parameter.Key, state.Name)
				}
				var kind = strings.Split(state.Name, "-")[0]
				if kind != "ActionOutput" && kind != "Variable" && kind != "ExtensionInput" {
					continue
				}
				var fieldID = parameter.Identifier + "/" + parameter.Key
				if proofs[fieldID] == nil {
					proofs[fieldID] = map[string]bool{}
				}
				proofs[fieldID][kind] = true
				var textCarrier = parameter.StateClass == "WFVariableStringParameterState" || parameter.StateClass == "WFURLStringParameterState"
				var body = appleMapsTestReferenceBody(t, state.Serialized, textCarrier)
				if body["Type"] != kind {
					t.Fatal("native reference kind/carrier changed", fieldID, state.Name, body)
				}
			}
		}
		var wantAttempts, wantValid = 119, 106
		if phaseIndex == 1 {
			wantAttempts, wantValid = 29, 29
		}
		if attempts != wantAttempts || valid != wantValid {
			t.Fatal("original accepted/refused observations changed", phase.Name, attempts, valid)
		}
	}
	var fields int
	for _, spec := range appleSafariTestSpecs {
		_, source := appleSafariTestOriginalAction(t, spec)
		for _, parameter := range source.Parameters {
			fields++
			var fieldID = "com.apple.Safari." + spec.intent + "/" + parameter.Key
			for _, kind := range []string{"ActionOutput", "Variable", "ExtensionInput"} {
				if !proofs[fieldID][kind] {
					t.Fatal("missing actual native field/reference observation", fieldID, kind)
				}
			}
		}
	}
	if fields != 33 || len(proofs) != fields {
		t.Fatal("native proof does not cover exact original parameter inventory", fields, len(proofs))
	}
}

// Only new literal states from the second route are compiled here. Existing
// View and all-reference graph tests consume the same original encoder.
func TestAppleSafariWorkflowsWholeFieldLiterals(t *testing.T) {
	var phase = appleSafariTestCarriers(t).Phases[1]
	var literalStates int
	for _, parameter := range phase.Parameters {
		for _, state := range parameter.States {
			var value, literal = state.Serialized.(string)
			if !state.Valid || !literal {
				continue
			}
			literalStates++
			var spec appleSafariTestSpec
			for _, candidate := range appleSafariTestSpecs {
				if parameter.Identifier == "com.apple.Safari."+candidate.intent {
					spec = candidate
				}
			}
			if spec.name == "" {
				t.Fatal("native literal has no original action", parameter.Identifier)
			}
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, state.Name, legacy), func(t *testing.T) {
					var root = appleSafariTestCompile(t, spec, legacy, map[string]string{parameter.Key: fmt.Sprintf("%q", value)}, map[string]any{parameter.Key: value})
					appleSafariTestRoundTrip(t, spec, root, true)
				})
			}
		}
	}
	if literalStates != 8 {
		t.Fatal("missing first-qualified URL or SearchTabs literal state", literalStates)
	}
}
