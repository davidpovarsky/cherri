package schema

import (
	"bufio"
	"encoding/json"
	"howett.net/plist"
	"os"
	"testing"
	"time"
)

func TestNativeTriggerPlatformDateRoundTrip(t *testing.T) {
	var inputs = []string{"08:30", "17:00", "2026-11-30T08:30:15.25+02:00"}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			var encoded, err = triggerMacClock(input)
			if err != nil {
				t.Fatal(err)
			}
			var decoded, decodeErr = decodeMacTriggerClock(encoded)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			var restored, restoreErr = triggerMacClock(decoded)
			if restoreErr != nil || !encoded.(time.Time).Equal(restored.(time.Time)) {
				t.Fatalf("typed date changed: %v %v %v", encoded, restored, restoreErr)
			}
			if len(input) == 5 && decoded != input {
				t.Fatalf("anchor clock changed: %v", decoded)
			}
		})
	}
}

func TestNativeTriggerPlatformValidation(t *testing.T) {
	for _, input := range []any{nil, true, "host", "macOS", ""} {
		t.Run("platform", func(t *testing.T) {
			if _, err := BuildNativeTriggerParameters("charging", map[string]any{"platform": input}); err == nil {
				t.Fatalf("invalid platform accepted: %v", input)
			}
		})
	}
	for _, input := range []any{true, "24:00", "1:23", "2026-11-30", map[string]any{"hour": 8}} {
		t.Run("mac_clock", func(t *testing.T) {
			if _, err := triggerMacClock(input); err == nil {
				t.Fatalf("invalid date accepted: %v", input)
			}
		})
	}
	if _, err := decodeMacTriggerClock("08:30"); err == nil {
		t.Fatal("native string passed as a plist Date")
	}
	for family, overrides := range nativeTriggerMacDateFields {
		for _, field := range extendedTriggerFields[family] {
			if mac, present := overrides[field.alias]; present {
				var mixed = map[string]any{field.wire: map[string]any{"hour": 8, "minute": 30}, mac: time.Now()}
				if _, err := nativeTriggerPlatformForParameters(family, mixed); err == nil {
					t.Fatalf("mixed platform clocks accepted for %s", family)
				}
			}
		}
	}
	var bad = []struct {
		family string
		args   map[string]any
	}{
		{"timeOfDay", map[string]any{"platform": "macos", "event": "sunrise", "time": "08:30"}},
		{"timeOfDay", map[string]any{"platform": "macos", "event": "time"}},
		{"arrive", map[string]any{"platform": "macos", "location": map[string]any{"name": "Synthetic", "latitude": 0, "longitude": 0}, "start": "08:30"}},
	}
	for _, tc := range bad {
		if _, err := BuildNativeTriggerParameters(tc.family, tc.args); err == nil {
			t.Fatalf("incomplete or contradictory configuration accepted: %s %v", tc.family, tc.args)
		}
	}
}

// The expected clock values are decoded from Apple's actual native plist,
// not reconstructed by the Cherri encoder under test.
func TestNativeTriggerPlatformNativeDateWitness(t *testing.T) {
	var file, err = os.Open("../../../docs/apple-runtime/triggers-27/platform-date-witness.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var scanner = bufio.NewScanner(file)
	var families = map[string]string{
		"WFTimeOfDayTrigger":      "timeOfDay",
		"WFArriveLocationTrigger": "arrive",
		"WFLeaveLocationTrigger":  "leave",
	}
	var checked int
	for scanner.Scan() {
		var witness map[string]json.RawMessage
		if err := json.Unmarshal(scanner.Bytes(), &witness); err != nil {
			t.Fatal(err)
		}
		var identifier string
		if data := witness["id"]; data != nil {
			if err := json.Unmarshal(data, &identifier); err != nil {
				t.Fatal(err)
			}
		}
		var family, relevant = families[identifier]
		if !relevant {
			continue
		}
		var restored bool
		if err := json.Unmarshal(witness["nativeRoundTripEqual"], &restored); err != nil || !restored {
			t.Fatalf("unverified native witness: %s %v", identifier, err)
		}
		var xml string
		if err := json.Unmarshal(witness["nativePlistXML"], &xml); err != nil {
			t.Fatal(err)
		}
		var native map[string]any
		if _, err := plist.Unmarshal([]byte(xml), &native); err != nil {
			t.Fatal(err)
		}
		var expected = native["WFTriggerSerializedParameters"].(map[string]any)
		var args = map[string]any{"platform": "macos"}
		if family == "timeOfDay" {
			args["time"] = "08:30"
		} else {
			args["location"] = map[string]any{"name": "Synthetic", "latitude": 0, "longitude": 0}
			args["start"] = "08:30"
			args["end"] = "17:00"
		}
		var encoded, encodeErr = BuildNativeTriggerParameters(family, args)
		if encodeErr != nil {
			t.Fatal(encodeErr)
		}
		if family == "timeOfDay" && (len(encoded) != len(expected) || encoded["WFTimeEvent"] != expected["WFTimeEvent"]) {
			t.Fatalf("native macOS time parameters changed: got %v, want %v", encoded, expected)
		}
		if NativeTriggerMinimumClientVersion(encoded) != "" {
			t.Fatal("macOS Date was mislabeled as an iOS date-component trigger")
		}
		var platform, platformErr = nativeTriggerPlatformForParameters(family, encoded)
		if platformErr != nil || platform != "macos" {
			t.Fatalf("platform identity: %s %v", platform, platformErr)
		}
		for key, value := range expected {
			if date, isDate := value.(time.Time); isDate {
				var actual, dateType = encoded[key].(time.Time)
				if !dateType || !actual.Equal(date) {
					t.Fatalf("native date %s: expected %v, got %T %v", key, date, encoded[key], encoded[key])
				}
				checked++
			}
		}
		delete(args, "platform")
		var ios, iosErr = BuildNativeTriggerParameters(family, args)
		if iosErr != nil || NativeTriggerMinimumClientVersion(ios) != "5114" {
			t.Fatalf("default iOS behavior changed: %v %v", ios, iosErr)
		}
		for key, value := range expected {
			if _, isDate := value.(time.Time); isDate {
				if _, leaked := ios[key]; leaked {
					t.Fatalf("macOS date leaked into default iOS: %s", key)
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if checked != 5 {
		t.Fatalf("native date witness coverage: got %d, want 5", checked)
	}
}
