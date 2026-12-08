package schema

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestCanonicalQuantityParameterTypes(t *testing.T) {
	var expected = map[string]string{
		"adjustDate":             "unit",
		"findPlaces":             "radius",
		"makeSizedDiskImage":     "diskSize",
		"seek":                   "timeInterval",
		"setAudiobookSleepTimer": "duration",
		"startTimer":             "duration",
	}
	var registry = DefaultRegistry()
	var found = make(map[string]string)
	for _, action := range registry.AllActions() {
		for _, parameter := range action.Parameters {
			if parameter.RawType != "qty" {
				continue
			}
			found[action.CallableName] = parameter.Label
			t.Run(action.CallableName+"/"+parameter.Label, func(t *testing.T) {
				if parameter.Type == nil || parameter.Type.Kind() != types.KindQuantity {
					t.Fatalf("canonical qty parameter is not a quantity: %v", parameter.Type)
				}
				if parameter.TypeName != "Quantity" || parameter.Type.Name() != parameter.TypeName {
					t.Fatalf("quantity schema and semantic type disagree: %q, %v", parameter.TypeName, parameter.Type)
				}
				var parsed, ok = types.ParseNamedType(parameter.TypeName)
				if !ok || !parsed.Equals(parameter.Type) {
					t.Fatalf("quantity type cannot be resolved by consumers: %q", parameter.TypeName)
				}
				if parameter.Codec != "enum" || parameter.EnumName == "" || len(parameter.EnumValues) == 0 {
					t.Fatalf("quantity unit contract was removed: %#v", parameter)
				}
				if parameter.Literal != (action.CallableName == "setAudiobookSleepTimer") {
					t.Fatalf("original literal policy changed for %s", action.CallableName)
				}
			})
		}
	}
	for action, parameter := range expected {
		if found[action] != parameter {
			t.Errorf("original quantity parameter is missing: %s.%s", action, parameter)
		}
	}
}
