package schema

import (
	"math"
	"testing"
	"time"

	"howett.net/plist"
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

func TestNativeTriggerNaturalUIDKinds(t *testing.T) {
	t.Run("scalar_identity", func(t *testing.T) {
		if nativeTriggerPlistEqual(plist.UID(2), uint64(2)) || nativeTriggerPlistEqual(int64(2), plist.UID(2)) {
			t.Fatal("native UID was equated with an ordinary plist integer")
		}
		if !nativeTriggerPlistEqual(plist.UID(2), plist.UID(2)) || nativeTriggerPlistEqual(plist.UID(2), plist.UID(3)) {
			t.Fatal("UID-to-UID equality must retain the tagged value")
		}
	})
	t.Run("contact_entry", func(t *testing.T) {
		var native, err = BuildNativeTriggerParameters("email", map[string]any{"senders": []any{"sender@example.invalid"}})
		if err != nil {
			t.Fatal(err)
		}
		var contact = native["WFEmailSender"].(map[string]any)["Value"].(map[string]any)["WFContactFieldValues"].([]any)
		contact[0].(map[string]any)["EntryType"] = plist.UID(2)
		if _, args, err := DecodeNativeTrigger("WFEmailTrigger", native); err == nil || args != nil {
			t.Fatal("tagged contact entry UID was silently re-encoded as Integer")
		}
	})
	t.Run("condition_operator", func(t *testing.T) {
		var native, err = BuildNativeTriggerParameters("notification", map[string]any{
			"apps": "com.example.app", "conditions": map[string]any{"match": "all", "rows": []any{
				map[string]any{"field": "title", "value": "Synthetic"},
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		var rows = native["Conditions"].(map[string]any)["Value"].(map[string]any)["WFActionParameterFilterTemplates"].([]any)
		rows[0].(map[string]any)["Operator"] = plist.UID(0)
		if _, args, err := DecodeNativeTrigger("WFNotificationTrigger", native); err == nil || args != nil {
			t.Fatal("tagged condition operator UID was silently re-encoded as Integer")
		}
	})
}
