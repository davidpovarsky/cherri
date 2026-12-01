package main

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"howett.net/plist"
)

func assertNaturalTriggerLocationRoundTrip(t *testing.T, doc *NativeShortcutDocument, compiled []byte) {
	t.Helper()
	var declarations, err = decodeNaturalTriggerDeclarations(doc.Header)
	if err != nil || len(declarations) == 0 {
		t.Fatalf("known location metadata is not natural: %v", err)
	}
	for _, mode := range []string{"legacy", "v2"} {
		t.Run(mode, func(t *testing.T) {
			var response = decompileForMobileWithOptions(compiled, "Location metadata", mode, "semantic")
			if !response.OK {
				t.Fatal(response.Error)
			}
			for _, escape := range []string{"rawPlist", "native.workflow", "native.plist", "#workflowheader"} {
				if strings.Contains(response.Source, escape) {
					t.Fatalf("natural source contains %s", escape)
				}
			}
			var actual, compileErr = compileHybridSource(response.Source, mode == "legacy")
			if compileErr != nil {
				t.Fatalf("recompile: %v\n%s", compileErr, response.Source)
			}
			if !plistValuesStrictlyEqual(naturalTriggerRows(t, doc.RawRoot), naturalTriggerRows(t, actual)) {
				t.Fatal("natural location source changed native values, scalar types or identity")
			}
			var hybrid = decompileForMobileWithOptions(compiled, "Location metadata", mode, "hybrid")
			if !hybrid.OK {
				t.Fatal(hybrid.Error)
			}
			var verified = VerifyWholeWorkflowAgainstOriginal(doc, hybrid.Source, mode == "legacy")
			if verified.CompileErr != nil || !verified.Equal {
				t.Fatalf("hybrid full-tree parity: %v equal=%v", verified.CompileErr, verified.Equal)
			}
		})
	}
}

func nativeTriggerLocationFixture(t *testing.T) (*NativeShortcutDocument, []byte) {
	t.Helper()
	var source, err = os.ReadFile("tests/language-v2/native-trigger-location-metadata.cherri")
	if err != nil {
		t.Fatal(err)
	}
	var compiled, compileErr = CompileSourceToPlist("location_metadata.cherri", string(source))
	if compileErr != nil {
		t.Fatal(compileErr)
	}
	var doc, decodeErr = DecodeNativeShortcutDocument(compiled)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	return doc, compiled
}

func TestNativeTriggerLocationMetadataNaturalImport(t *testing.T) {
	var doc, compiled = nativeTriggerLocationFixture(t)
	var rows = naturalTriggerRows(t, doc.RawRoot)
	var location = rows[0].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)["WFArriveLocation"].(map[string]any)["placemark"].(map[string]any)["location"].(map[string]any)
	var expected = map[string]any{
		"latitude": float64(32.1), "longitude": float64(34.8), "altitude": float64(123.25),
		"horizontalAccuracy": float64(3.25), "verticalAccuracy": float64(4.5),
		"course": float64(270.5), "speed": float64(2.25),
		"timestamp": time.Date(2026, 11, 30, 12, 34, 56, 125000000, time.UTC),
	}
	if !plistValuesStrictlyEqual(location, expected) {
		t.Fatalf("authored metadata was not compiled exactly: %#v", location)
	}
	assertNaturalTriggerLocationRoundTrip(t, doc, compiled)
	var legacy = decompileForMobileWithOptions(compiled, "Location metadata", "legacy", "semantic")
	if !legacy.OK {
		t.Fatal(legacy.Error)
	}
	var migrated, migrateErr = MigrateSemanticLegacySourceToV2Strict(legacy.Source)
	if migrateErr != nil {
		t.Fatal(migrateErr)
	}
	var rebuilt, compileErr = compileHybridSource(migrated, false)
	if compileErr != nil {
		t.Fatal(compileErr)
	}
	if !plistValuesStrictlyEqual(rows, naturalTriggerRows(t, rebuilt)) {
		t.Fatal("Legacy to V2 migration changed location metadata")
	}
}

func TestNativeTriggerLocationMetadataEditIsolation(t *testing.T) {
	var doc, compiled = nativeTriggerLocationFixture(t)
	for _, mode := range []string{"legacy", "v2"} {
		t.Run(mode, func(t *testing.T) {
			var hybrid = decompileForMobileWithOptions(compiled, "Location metadata", mode, "hybrid")
			if !hybrid.OK {
				t.Fatal(hybrid.Error)
			}
			if strings.Count(hybrid.Source, "123.25") != 1 {
				t.Fatal("altitude is not uniquely editable natural source")
			}
			var edited = strings.Replace(hybrid.Source, "123.25", "234.5", 1)
			var actual, compileErr = compileHybridSource(edited, mode == "legacy")
			if compileErr != nil {
				t.Fatal(compileErr)
			}
			var expected = deepClonePlistMap(doc.RawRoot)
			var row = naturalTriggerRows(t, expected)[0].(map[string]any)
			row["WFTriggerSerializedParameters"].(map[string]any)["WFArriveLocation"].(map[string]any)["placemark"].(map[string]any)["location"].(map[string]any)["altitude"] = float64(234.5)
			if !plistValuesStrictlyEqual(expected, actual) {
				t.Fatal("location edit changed unrelated values/actions or was overwritten")
			}
		})
	}
}

// The existing evidence was serialized by the native iOS parameter classes.
// JSON loses integral Real tags; restore only the known CLLocation numeric
// fields as Real and its explicit $date tag as Date. Do not invent placemarks
// for the separate name-only witness rows.
func TestNativeTriggerLocationNativeWitnessRoundTrip(t *testing.T) {
	var raw, readErr = os.ReadFile("docs/apple-runtime/triggers-27/location-contact-witness.json")
	if readErr != nil {
		t.Fatal(readErr)
	}
	var report struct {
		Rows []struct {
			ID         string         `json:"id"`
			OK         int            `json:"ok"`
			Serialized map[string]any `json:"serialized"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	var original, _ = nativeTriggerNaturalFixture(t)
	var selected, unselected int
	for _, witness := range report.Rows {
		var key string
		switch witness.ID {
		case "WFArriveLocationTrigger":
			key = "WFArriveLocation"
		case "WFLeaveLocationTrigger":
			key = "WFLeaveLocation"
		default:
			continue
		}
		if witness.OK != 1 {
			continue
		}
		var rawParams = witness.Serialized["WFTriggerSerializedParameters"].(map[string]any)
		var rawLocation = rawParams[key].(map[string]any)
		var rawPlacemark, hasPlacemark = rawLocation["placemark"].(map[string]any)
		var row = restoreTriggerWitness(t, witness.Serialized).(map[string]any)
		if hasPlacemark {
			selected++
			var rawScalars = rawPlacemark["location"].(map[string]any)
			var location = row["WFTriggerSerializedParameters"].(map[string]any)[key].(map[string]any)["placemark"].(map[string]any)["location"].(map[string]any)
			for _, field := range []string{"latitude", "longitude", "altitude", "horizontalAccuracy", "verticalAccuracy", "course", "speed"} {
				var value, ok = rawScalars[field].(float64)
				if !ok {
					t.Fatalf("witness missing native number %s", field)
				}
				location[field] = value
			}
		} else {
			unselected++
		}
		t.Run(witness.ID+map[bool]string{true: "/selected", false: "/unselected"}[hasPlacemark], func(t *testing.T) {
			var root = deepClonePlistMap(original.RawRoot)
			root["WFWorkflowTriggers"] = []any{row}
			var compiled, encodeErr = plist.Marshal(root, plist.BinaryFormat)
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			var doc, decodeErr = DecodeNativeShortcutDocument(compiled)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			if !hasPlacemark {
				if declarations, err := decodeNaturalTriggerDeclarations(doc.Header); err == nil || declarations != nil {
					t.Fatal("unselected native location was fabricated")
				}
				return
			}
			assertNaturalTriggerLocationRoundTrip(t, doc, compiled)
		})
	}
	if selected != 2 || unselected != 2 {
		t.Fatalf("witness coverage changed: selected=%d unselected=%d", selected, unselected)
	}
}

func TestNativeTriggerLocationTimestampWirePrecision(t *testing.T) {
	var source, err = os.ReadFile("tests/language-v2/native-trigger-location-metadata.cherri")
	if err != nil {
		t.Fatal(err)
	}
	var v2 = strings.Replace(string(source), "2026-11-30T12:34:56.125Z", "2026-11-30T12:34:56.123456789Z", 1)
	if v2 == string(source) {
		t.Fatal("missing representable Date control")
	}
	var legacy = "#trigger arrive {\"location\":{\"name\":\"Synthetic arrival\",\"latitude\":32.1,\"longitude\":34.8,\"altitude\":123.25,\"horizontalAccuracy\":3.25,\"verticalAccuracy\":4.5,\"course\":270.5,\"speed\":2.25,\"timestamp\":\"2026-11-30T12:34:56.123456789Z\"}}\n"
	for _, mode := range []string{"legacy", "v2"} {
		t.Run(mode, func(t *testing.T) {
			var input = v2
			if mode == "legacy" {
				input = legacy
			}
			var result = compileForMobileMode(input, "Location precision boundary", mode, false)
			if result.OK || !strings.Contains(result.Error, "PLIST_DATE_PRECISION") || result.PlistBase64 != "" {
				t.Fatalf("unrepresentable native location Date did not fail closed: %+v", result)
			}
		})
	}
}

func TestNativeTriggerLocationNegativeZeroTransport(t *testing.T) {
	var original, _ = nativeTriggerLocationFixture(t)
	for _, field := range []string{"latitude", "longitude", "altitude", "horizontalAccuracy", "verticalAccuracy", "course", "speed"} {
		t.Run(field, func(t *testing.T) {
			var root = deepClonePlistMap(original.RawRoot)
			var row = naturalTriggerRows(t, root)[0].(map[string]any)
			row["WFTriggerSerializedParameters"].(map[string]any)["WFArriveLocation"].(map[string]any)["placemark"].(map[string]any)["location"].(map[string]any)[field] = math.Copysign(0, -1)
			var compiled, encodeErr = plist.Marshal(root, plist.BinaryFormat)
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			var doc, decodeErr = DecodeNativeShortcutDocument(compiled)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			assertNaturalTriggerLocationRoundTrip(t, doc, compiled)
		})
	}
}
