package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"howett.net/plist"
)

func TestNativeTriggerNaturalMacDates(t *testing.T) {
	var source = `shortcut "Natural Mac Dates" {
trigger timeOfDay(platform: "macos", time: "08:30", uuid: "abcdef01-0000-4000-8000-000000000001")
trigger arrive(platform: "macos", location: {name: "Synthetic", latitude: 0, longitude: 0}, start: "2026-11-30T08:30:15.25+02:00", end: "17:00", uuid: "abcdef01-0000-4000-8000-000000000002")
trigger leave(platform: "macos", location: {name: "Synthetic", latitude: 0, longitude: 0}, start: "08:30", end: "17:00", uuid: "abcdef01-0000-4000-8000-000000000003")
}
quicklook("SYNTHETIC_MAC_TRIGGER_CONTROL")
`
	var compiled, compileErr = CompileSourceToPlist("native_mac_trigger.cherri", source)
	if compileErr != nil {
		t.Fatal(compileErr)
	}
	var doc, decodeErr = DecodeNativeShortcutDocument(compiled)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	var originalRows = naturalTriggerRows(t, doc.RawRoot)
	var declarations, naturalErr = decodeNaturalTriggerDeclarations(doc.Header)
	if naturalErr != nil || len(declarations) != 3 {
		t.Fatalf("Mac natural eligibility: %v", naturalErr)
	}
	for _, declaration := range declarations {
		if declaration.args["platform"] != "macos" {
			t.Fatal("inferred native platform was not explicit in source")
		}
	}
	if declarations[1].args["start"] != "2026-11-30T06:30:15.25Z" {
		t.Fatalf("nonanchor native Date lost its instant or fractional seconds: %v", declarations[1].args["start"])
	}
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%v", legacy), func(t *testing.T) {
			var naturalSource, renderErr = renderNaturalTriggerDeclarations(declarations, legacy)
			if renderErr != nil {
				t.Fatal(renderErr)
			}
			var natural, naturalCompileErr = compileHybridSource(naturalSource, legacy)
			if naturalCompileErr != nil || !plistValuesStrictlyEqual(originalRows, natural["WFWorkflowTriggers"]) {
				t.Fatalf("Mac native natural round trip changed dates or identities: %v", naturalCompileErr)
			}
			var plan, planErr = PlanHybridImport(doc)
			if planErr != nil {
				t.Fatal(planErr)
			}
			var hybrid, hybridErr = RenderAndVerifyHybrid(doc, plan, legacy)
			if hybridErr != nil {
				t.Fatal(hybridErr)
			}
			var edited = strings.Replace(hybrid, "08:30", "09:45", 1)
			if edited == hybrid {
				t.Fatal("missing natural Mac clock edit target")
			}
			var actual, editedErr = compileHybridSource(edited, legacy)
			if editedErr != nil {
				t.Fatal(editedErr)
			}
			var expected = deepClonePlistMap(doc.RawRoot)
			naturalTriggerRows(t, expected)[0].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)["WFTime"] = time.Date(2001, time.January, 1, 9, 45, 0, 0, time.UTC)
			if !plistValuesStrictlyEqual(expected, actual) {
				t.Fatal("Mac clock edit changed an unrelated trigger, Date, UUID or workflow value")
			}
		})
	}
}

func TestNativeTriggerNaturalMacNativeExport(t *testing.T) {
	var original, _ = nativeTriggerNaturalFixture(t)
	var file, err = os.Open("docs/apple-runtime/triggers-27/platform-date-witness.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var scanner = bufio.NewScanner(file)
	var checked bool
	for scanner.Scan() {
		var witness struct {
			ID  string `json:"id"`
			XML string `json:"nativePlistXML"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &witness); err != nil {
			t.Fatal(err)
		}
		if witness.ID != "WFTimeOfDayTrigger" {
			continue
		}
		var nativeRow map[string]any
		if _, err := plist.Unmarshal([]byte(witness.XML), &nativeRow); err != nil {
			t.Fatal(err)
		}
		var root = deepClonePlistMap(original.RawRoot)
		root["WFWorkflowTriggers"] = []any{nativeRow}
		var encoded, encodeErr = plist.Marshal(root, plist.BinaryFormat)
		if encodeErr != nil {
			t.Fatal(encodeErr)
		}
		var doc, decodeErr = DecodeNativeShortcutDocument(encoded)
		if decodeErr != nil {
			t.Fatal(decodeErr)
		}
		var declarations, naturalErr = decodeNaturalTriggerDeclarations(doc.Header)
		if naturalErr != nil {
			t.Fatal(naturalErr)
		}
		for _, legacy := range []bool{true, false} {
			var source, renderErr = renderNaturalTriggerDeclarations(declarations, legacy)
			if renderErr != nil {
				t.Fatal(renderErr)
			}
			if !strings.Contains(source, "macos") || strings.Contains(source, "recurrence") {
				t.Fatal("native Mac export gained a recurrence or lost platform identity")
			}
			var compiled, compileErr = compileHybridSource(source, legacy)
			if compileErr != nil || !plistValuesStrictlyEqual(root["WFWorkflowTriggers"], compiled["WFWorkflowTriggers"]) {
				t.Fatalf("actual Mac exported trigger did not round trip naturally: %v", compileErr)
			}
		}
		checked = true
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if !checked {
		t.Fatal("missing actual Mac timeOfDay exported witness")
	}
}
