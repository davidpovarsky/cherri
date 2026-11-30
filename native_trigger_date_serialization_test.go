package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"howett.net/plist"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func assertNativeTriggerDateBytes(t *testing.T, compiled []byte, want time.Time) {
	t.Helper()
	var binary = bytes.HasPrefix(compiled, []byte("bplist00"))
	if binary != (want.Nanosecond() != 0) {
		t.Fatalf("date-preserving format: binary=%v for %s", binary, want.Format(time.RFC3339Nano))
	}
	var document, err = DecodeNativeShortcutDocument(compiled)
	if err != nil {
		t.Fatal(err)
	}
	var row = document.RawRoot["WFWorkflowTriggers"].([]any)[0].(map[string]any)
	var date, typed = row["WFTriggerSerializedParameters"].(map[string]any)["WFTime"].(time.Time)
	if !typed || !date.Equal(want) {
		t.Fatalf("native Date changed: got %T %v, want %s", row["WFTriggerSerializedParameters"].(map[string]any)["WFTime"], date, want.Format(time.RFC3339Nano))
	}
}

func TestNativeTriggerDateProductionSerialization(t *testing.T) {
	for _, instant := range []string{"2026-11-30T08:30:15+02:00", "2026-11-30T08:30:15.25+02:00", "2500-01-01T00:00:00.25Z"} {
		var expected, err = time.Parse(time.RFC3339Nano, instant)
		if err != nil {
			t.Fatal(err)
		}
		var legacy = fmt.Sprintf("#trigger timeOfDay {\"platform\":\"macos\",\"time\":%q}\ntext(\"CHERRI_QA_DATE\")\n", instant)
		var v2 = fmt.Sprintf("shortcut \"Native Date\" {\n trigger timeOfDay(platform: \"macos\", time: %q)\n}\ntext(\"CHERRI_QA_DATE\")\n", instant)
		for _, specimen := range []struct{ mode, source string }{{"legacy", legacy}, {"v2", v2}} {
			t.Run(instant+"/"+specimen.mode+"_mobile", func(t *testing.T) {
				var result = compileForMobileMode(specimen.source, "Native Date", specimen.mode, false)
				if !result.OK {
					t.Fatal(result.Error)
				}
				var compiled, err = base64.StdEncoding.DecodeString(result.PlistBase64)
				if err != nil {
					t.Fatal(err)
				}
				assertNativeTriggerDateBytes(t, compiled, expected)
			})
		}
		t.Run(instant+"/legacy_cli", func(t *testing.T) {
			var dir = t.TempDir()
			var source = filepath.Join(dir, "native-date.cherri")
			var output = filepath.Join(dir, "native-date.shortcut")
			if err := os.WriteFile(source, []byte(legacy), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr, err = p15RunCLI(t, p15AcceptanceCLI(t), dir, nil, "compile", source, "--mode=legacy", "--skip-sign", "--output="+output)
			if err != nil {
				t.Fatalf("compile failed: %v %s %s", err, stdout, stderr)
			}
			var compiled, readErr = os.ReadFile(output)
			if readErr != nil {
				t.Fatal(readErr)
			}
			assertNativeTriggerDateBytes(t, compiled, expected)
		})
	}
}

type privateDatePlistCarrier struct {
	date time.Time
}

func (value *privateDatePlistCarrier) MarshalPlist() (any, error) {
	return map[string]any{"Date": value.date}, nil
}

func TestNativeDateSerializedPrivateCarriers(t *testing.T) {
	var date = time.Date(2026, 11, 30, 6, 30, 15, 250000000, time.UTC)
	for _, specimen := range []struct {
		name  string
		value any
		key   string
	}{
		{"action_envelope", ShortcutAction{
			WFWorkflowActionIdentifier: "is.workflow.actions.gettext",
			rawNativeEnvelope:          map[string]any{"NativeDate": date},
		}, "NativeDate"},
		{"aggrandizement", Aggrandizement{
			rawNativeFields: map[string]any{"NativeDate": date},
		}, "NativeDate"},
		{"pointer_marshaler", &privateDatePlistCarrier{date: date}, "Date"},
	} {
		t.Run(specimen.name, func(t *testing.T) {
			var encoded, err = marshalPlistPreserving(specimen.value, "")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(encoded, []byte("bplist00")) {
				t.Fatal("serialized private Date was not seen by format selection")
			}
			var decoded map[string]any
			if _, err = plist.Unmarshal(encoded, &decoded); err != nil {
				t.Fatal(err)
			}
			var actual, typed = decoded[specimen.key].(time.Time)
			if !typed || !date.Equal(actual) {
				t.Fatalf("serialized private Date changed: %#v", decoded)
			}
		})
	}
}

func TestNativeDateCanonicalComparison(t *testing.T) {
	var earlier = time.Date(2026, 11, 30, 6, 30, 15, 250000000, time.UTC)
	var later = earlier.Add(500 * time.Millisecond)
	if plistCanonicalEqual(map[string]any{"Date": earlier}, map[string]any{"Date": later}) {
		t.Fatal("unequal fractional Dates compared equal")
	}
	if !plistCanonicalEqual(map[string]any{"Date": earlier}, map[string]any{"Date": earlier.In(time.FixedZone("offset", 7200))}) {
		t.Fatal("the same Date instant in a different zone compared unequal")
	}
}

func TestNativeDateUnsupportedBinaryPrecision(t *testing.T) {
	for _, instant := range []string{"2500-01-01T00:00:00.000000001Z", "2026-11-30T06:30:15.000000001Z"} {
		for _, mode := range []string{"legacy", "v2"} {
			t.Run(instant+"/"+mode, func(t *testing.T) {
				var source = fmt.Sprintf("#trigger timeOfDay {\"platform\":\"macos\",\"time\":%q}\ntext(\"CHERRI_QA_DATE\")\n", instant)
				if mode == "v2" {
					source = fmt.Sprintf("shortcut \"Native Date\" {\n trigger timeOfDay(platform: \"macos\", time: %q)\n}\ntext(\"CHERRI_QA_DATE\")\n", instant)
				}
				var result = compileForMobileMode(source, "Native Date", mode, false)
				if result.OK || !strings.Contains(result.Error, "PLIST_DATE_PRECISION") || result.PlistBase64 != "" {
					t.Fatalf("unsupported Date did not fail closed: %+v", result)
				}
			})
		}
	}
	var farWhole = time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC)
	var encoded, err = marshalPlistPreserving(map[string]any{"Date": farWhole}, "")
	if err != nil || bytes.HasPrefix(encoded, []byte("bplist00")) {
		t.Fatalf("valid whole-second XML Date rejected: %v", err)
	}
	var decoded map[string]any
	if _, err = plist.Unmarshal(encoded, &decoded); err != nil || !decoded["Date"].(time.Time).Equal(farWhole) {
		t.Fatalf("whole-second XML Date changed: %v %v", decoded, err)
	}
	encoded, err = marshalPlistPreserving(map[string]any{"Date": farWhole, "NeedsBinary": "\x01"}, "")
	if err != nil || !bytes.HasPrefix(encoded, []byte("bplist00")) {
		t.Fatalf("far whole-second Date failed in binary form: %v", err)
	}
	if _, err = plist.Unmarshal(encoded, &decoded); err != nil || !decoded["Date"].(time.Time).Equal(farWhole) {
		t.Fatalf("far binary Date changed: %v %v", decoded, err)
	}
	var trigger = AutomationTrigger{WFTriggerIdentifier: "WFTimeOfDayTrigger", WFTriggerSerializedParameters: map[string]any{"WFTime": farWhole.Add(time.Nanosecond)}}
	var merged, mergeErr = mergeWorkflowHeaderMapWithDialect("v2", nil, nil, nil, Shortcut{WFWorkflowTriggers: []AutomationTrigger{trigger}}, true)
	if mergeErr == nil || merged != nil || !strings.Contains(mergeErr.Error(), "PLIST_DATE_PRECISION") {
		t.Fatalf("header merge silently dropped an unrepresentable native Date: %#v %v", merged, mergeErr)
	}
}

// The legacy semantic conversion must abort before an invalid native value can
// silently become an empty dictionary or input reference.
func TestNativeDateConversionFailureAborts(t *testing.T) {
	var prior = embeddedCompilerMode
	embeddedCompilerMode = true
	defer func() { embeddedCompilerMode = prior }()
	defer func() {
		var recovered = recover()
		if recovered == nil || !strings.Contains(embeddedErrorMessage(recovered), "PLIST_DATE_PRECISION") {
			t.Fatalf("precision failure did not abort conversion: %v", recovered)
		}
	}()
	var destination map[string]any
	mapToStruct(map[string]any{"Date": time.Date(2026, 11, 30, 0, 0, 0, 1, time.UTC)}, &destination)
}
