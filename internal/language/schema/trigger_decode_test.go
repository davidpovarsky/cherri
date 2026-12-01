package schema

import (
	"bytes"
	"encoding/json"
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
			var family, args, decodeErr = DecodeNativeTrigger("WFArriveLocationTrigger", native)
			if test.name == "integer_for_real" {
				if decodeErr == nil || args != nil {
					t.Fatal("unrepresentable native scalar difference received natural support")
				}
				return
			}
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			var rebuilt, encodeErr = BuildNativeTriggerParameters(family, args)
			if encodeErr != nil || !nativeTriggerPlistEqual(native, rebuilt) {
				t.Fatal("supported native scalar changed value or plist type")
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

// These are the scalar keys recorded in Apple's location-contact witness.
// The epoch-only authoring codec formerly rejected their real metadata.
func TestNativeTriggerLocationMetadataPreservation(t *testing.T) {
	var cases = []struct {
		name, field string
		value       any
	}{
		{"altitude", "altitude", float64(10)},
		{"horizontal_accuracy", "horizontalAccuracy", float64(3.25)},
		{"vertical_accuracy", "verticalAccuracy", float64(4.5)},
		{"course", "course", float64(270.5)},
		{"speed", "speed", float64(2.25)},
		{"native_timestamp", "timestamp", time.Unix(1795992029, 22194000).UTC()},
		{"subsecond_precision", "timestamp", time.Unix(0, 1).UTC()},
		{"negative_zero", "altitude", math.Copysign(0, -1)},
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
			var family, args, decodeErr = DecodeNativeTrigger("WFArriveLocationTrigger", native)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			// Exercise the JSON source carrier, including the sign of real zero.
			var data, marshalErr = json.Marshal(args)
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			var decoder = json.NewDecoder(bytes.NewReader(data))
			decoder.UseNumber()
			var source map[string]any
			if err := decoder.Decode(&source); err != nil {
				t.Fatal(err)
			}
			var rebuilt, encodeErr = BuildNativeTriggerParameters(family, source)
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			if !nativeTriggerPlistEqual(native, rebuilt) {
				t.Fatal("natural source changed native location metadata or plist scalar type")
			}
		})
	}
}

func TestNativeTriggerLocationMetadataValidation(t *testing.T) {
	var cases = []struct {
		name, field string
		value       any
	}{
		{"numeric_text", "altitude", "10"},
		{"numeric_boolean", "speed", true},
		{"nonfinite_altitude", "altitude", math.Inf(1)},
		{"nan_accuracy", "horizontalAccuracy", math.NaN()},
		{"numeric_timestamp", "timestamp", int64(0)},
		{"clock_timestamp", "timestamp", "08:30"},
		{"zoneless_timestamp", "timestamp", "2026-11-30T12:34:56"},
		{"invalid_timestamp", "timestamp", "2026-02-30T12:34:56Z"},
		{"invalid_latitude", "latitude", float64(91)},
		{"invalid_longitude", "longitude", float64(-181)},
		{"unknown_field", "accuracyAuthorization", "full"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var location = map[string]any{"name": "Synthetic", "latitude": 0, "longitude": 0}
			location[test.field] = test.value
			if _, err := BuildNativeTriggerParameters("arrive", map[string]any{"location": location}); err == nil {
				t.Fatal("unsupported location source accepted")
			}
		})
	}
}

func TestNativeTriggerLocationUnknownNativeMetadata(t *testing.T) {
	var cases = []struct {
		name   string
		mutate func(map[string]any, map[string]any)
	}{
		{"unknown_scalar", func(_ map[string]any, location map[string]any) { location["courseAccuracy"] = float64(1) }},
		{"extra_placemark", func(placemark map[string]any, _ map[string]any) { placemark["thoroughfare"] = "Synthetic" }},
		{"missing_timestamp", func(_ map[string]any, location map[string]any) { delete(location, "timestamp") }},
		{"text_timestamp", func(_ map[string]any, location map[string]any) { location["timestamp"] = "1970-01-01T00:00:00Z" }},
		{"integer_metadata", func(_ map[string]any, location map[string]any) { location["altitude"] = int64(10) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var native, err = BuildNativeTriggerParameters("arrive", map[string]any{
				"location": map[string]any{"name": "Synthetic", "latitude": 0, "longitude": 0},
			})
			if err != nil {
				t.Fatal(err)
			}
			var placemark = native["WFArriveLocation"].(map[string]any)["placemark"].(map[string]any)
			test.mutate(placemark, placemark["location"].(map[string]any))
			if _, args, err := DecodeNativeTrigger("WFArriveLocationTrigger", native); err == nil || args != nil {
				t.Fatal("unrecognized native location was partially naturalized")
			}
		})
	}
}
