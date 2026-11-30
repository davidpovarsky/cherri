package schema

import (
	"math"
	"testing"
	"time"
)

func TestNativeTriggerNaturalStrictPlistScalars(t *testing.T) {
	var cases = []struct {
		name, field string
		value       any
	}{
		{"negative_zero", "altitude", math.Copysign(0, -1)},
		{"date_precision", "timestamp", time.Unix(0, 1).UTC()},
		{"integer_for_real", "altitude", int64(0)},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var native, err = BuildNativeTriggerParameters("arrive", map[string]any{
				"location": map[string]any{"name": "Synthetic", "latitude": 0, "longitude": 0},
			})
			if err != nil {
				t.Fatal(err)
			}
			var location = native["WFArriveLocation"].(map[string]any)["placemark"].(map[string]any)["location"].(map[string]any)
			location[test.field] = test.value
			if _, args, err := DecodeNativeTrigger("WFArriveLocationTrigger", native); err == nil || args != nil {
				t.Fatal("unrepresentable native scalar difference received natural support")
			}
		})
	}
}
