package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

func nativeTriggerNaturalFixture(t *testing.T) (*NativeShortcutDocument, []byte) {
	t.Helper()
	var source, err = os.ReadFile("tests/language-v2/native-trigger-natural-roundtrip.cherri")
	if err != nil {
		t.Fatal(err)
	}
	var compiled, compileErr = CompileSourceToPlist("native_trigger_natural.cherri", string(source))
	if compileErr != nil {
		t.Fatal(compileErr)
	}
	var doc, decodeErr = DecodeNativeShortcutDocument(compiled)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	return doc, compiled
}

func naturalTriggerRows(t *testing.T, root map[string]any) []any {
	t.Helper()
	var rows, ok = root["WFWorkflowTriggers"].([]any)
	if !ok {
		t.Fatalf("missing native trigger rows: %T", root["WFWorkflowTriggers"])
	}
	return rows
}

func TestNativeTriggerNaturalRoundTripAllFamilies(t *testing.T) {
	var doc, compiled = nativeTriggerNaturalFixture(t)
	var originalRows = naturalTriggerRows(t, doc.RawRoot)
	if len(originalRows) != 28 {
		t.Fatalf("expected 28 independent trigger families, got %d", len(originalRows))
	}
	var declarations, err = decodeNaturalTriggerDeclarations(doc.Header)
	if err != nil || len(declarations) != 28 {
		t.Fatalf("natural eligibility: %v (%d declarations)", err, len(declarations))
	}
	var families = map[string]bool{}
	for _, declaration := range declarations {
		families[declaration.family] = true
	}
	for family := range schema.NativeTriggerSpecs {
		if !families[family] {
			t.Errorf("missing family %s", family)
		}
	}
	for _, mode := range []string{"legacy", "v2"} {
		t.Run(mode, func(t *testing.T) {
			var response = decompileForMobileWithOptions(compiled, "Natural Trigger Round Trip", mode, "semantic")
			if !response.OK {
				t.Fatal(response.Error)
			}
			for _, escape := range []string{"rawPlist", "native.workflow", "native.plist", "#workflowheader"} {
				if strings.Contains(response.Source, escape) {
					t.Fatalf("semantic trigger source contains an opaque escape: %s", escape)
				}
			}
			var actual, compileErr = compileHybridSource(response.Source, mode == "legacy")
			if compileErr != nil {
				t.Fatalf("natural %s compile: %v\n%s", mode, compileErr, response.Source)
			}
			if !plistValuesStrictlyEqual(originalRows, naturalTriggerRows(t, actual)) {
				t.Fatalf("natural %s changed trigger parameters, order, identity or minimum version", mode)
			}
			var hybrid = decompileForMobileWithOptions(compiled, "Natural Trigger Round Trip", mode, "hybrid")
			if !hybrid.OK {
				t.Fatal(hybrid.Error)
			}
			var marker = "trigger "
			if mode == "legacy" {
				marker = "#trigger "
			}
			if strings.Count(hybrid.Source, marker) != 28 {
				t.Fatalf("hybrid did not expose every trigger: %s", hybrid.Source)
			}
			var verified = VerifyWholeWorkflowAgainstOriginal(doc, hybrid.Source, mode == "legacy")
			if verified.CompileErr != nil || !verified.Equal {
				t.Fatalf("hybrid full-tree parity: %v equal=%v", verified.CompileErr, verified.Equal)
			}
			// This edit must pass through the natural parameter codec rather than
			// being replaced by the original trigger in the opaque header.
			var before, after = `"closed"`, `"opened"`
			if mode == "v2" {
				before, after = ".closed", ".opened"
			}
			var edited = strings.Replace(hybrid.Source, before, after, 1)
			if edited == hybrid.Source {
				t.Fatal("missing editable app event")
			}
			var editedMap, editErr = compileHybridSource(edited, mode == "legacy")
			if editErr != nil {
				t.Fatal(editErr)
			}
			var expected = deepClonePlistMap(doc.RawRoot)
			var appRow = naturalTriggerRows(t, expected)[7].(map[string]any)
			appRow["WFTriggerSerializedParameters"].(map[string]any)["WFAppState"] = "opened"
			if !plistValuesStrictlyEqual(expected, editedMap) {
				t.Fatal("natural trigger edit changed unrelated metadata/actions or was overwritten by the header")
			}
		})
	}
}

func TestNativeTriggerNaturalAdvancedVariants(t *testing.T) {
	var source, err = MigrateSemanticLegacySourceToV2Strict(advancedTriggerLegacy)
	if err != nil {
		t.Fatal(err)
	}
	var compiled, compileErr = CompileSourceToPlist("advanced_natural.cherri", source)
	if compileErr != nil {
		t.Fatal(compileErr)
	}
	var doc, decodeErr = DecodeNativeShortcutDocument(compiled)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	var declarations, naturalErr = decodeNaturalTriggerDeclarations(doc.Header)
	if naturalErr != nil {
		t.Fatal(naturalErr)
	}
	for _, legacy := range []bool{true, false} {
		var rendered, renderErr = renderNaturalTriggerDeclarations(declarations, legacy)
		if renderErr != nil {
			t.Fatal(renderErr)
		}
		var rebuilt, rebuildErr = compileHybridSource(rendered, legacy)
		if rebuildErr != nil {
			t.Fatal(rebuildErr)
		}
		if !plistValuesStrictlyEqual(naturalTriggerRows(t, doc.RawRoot), naturalTriggerRows(t, rebuilt)) {
			t.Fatalf("advanced condition/recurrence round trip failed in legacy=%v", legacy)
		}
	}
}

func TestNativeTriggerNaturalUnknownsFailClosed(t *testing.T) {
	var original, _ = nativeTriggerNaturalFixture(t)
	var cases = []struct {
		name   string
		mutate func([]any)
	}{
		{"row_metadata", func(rows []any) { rows[1].(map[string]any)["FutureTriggerMetadata"] = true }},
		{"unknown_family", func(rows []any) { rows[1].(map[string]any)["WFTriggerIdentifier"] = "WFFutureTrigger" }},
		{"unknown_parameter", func(rows []any) {
			rows[1].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)["FutureParameter"] = "Synthetic"
		}},
		{"unknown_app_descriptor_field", func(rows []any) {
			rows[8].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)["SelectedApps"].(map[string]any)["FutureDescriptorField"] = "Synthetic"
		}},
		{"unknown_predicate", func(rows []any) {
			var p = rows[8].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)
			p["Conditions"].(map[string]any)["Value"].(map[string]any)["WFContentPredicateBoundedDate"] = true
		}},
		{"coordinate_metadata", func(rows []any) {
			var p = rows[15].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)
			p["WFArriveLocation"].(map[string]any)["placemark"].(map[string]any)["location"].(map[string]any)["altitude"] = float64(10)
		}},
		{"negative_zero_location_metadata", func(rows []any) {
			var p = rows[15].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)
			p["WFArriveLocation"].(map[string]any)["placemark"].(map[string]any)["location"].(map[string]any)["altitude"] = math.Copysign(0, -1)
		}},
		{"integer_instead_of_real", func(rows []any) {
			rows[6].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)["WFBatteryLevel"] = int64(65)
		}},
		{"minimum_version", func(rows []any) { rows[22].(map[string]any)["WFTriggerMinimumClientVersion"] = "9999" }},
		{"empty_minimum_version", func(rows []any) { rows[1].(map[string]any)["WFTriggerMinimumClientVersion"] = "" }},
		{"missing_uuid", func(rows []any) { delete(rows[1].(map[string]any), "WFTriggerUUID") }},
		{"duplicate_uuid", func(rows []any) {
			rows[1].(map[string]any)["WFTriggerUUID"] = rows[0].(map[string]any)["WFTriggerUUID"]
		}},
		{"local_resource", func(rows []any) {
			rows[25].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)["__legacy_parameter__"] = []byte("synthetic local resource")
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var mutated = deepClonePlistMap(original.RawRoot)
			test.mutate(naturalTriggerRows(t, mutated))
			var compiled, encodeErr = plist.Marshal(mutated, plist.BinaryFormat)
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			var doc, decodeErr = DecodeNativeShortcutDocument(compiled)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			// These original boundary stimuli now have explicit source fields.
			// Keep their exactness checks across both dialects and the hybrid path.
			if test.name == "coordinate_metadata" || test.name == "negative_zero_location_metadata" {
				assertNaturalTriggerLocationRoundTrip(t, doc, compiled)
				return
			}
			if declarations, err := decodeNaturalTriggerDeclarations(doc.Header); err == nil || declarations != nil {
				t.Fatal("unknown trigger data was partially naturalized")
			}
			var response = decompileForMobileWithOptions(compiled, "Unknown", "legacy", "semantic")
			if response.OK || !strings.Contains(response.Error, "natural trigger import") {
				t.Fatalf("semantic import did not fail closed: %#v", response)
			}
			for _, legacy := range []bool{true, false} {
				var plan, planErr = PlanHybridImport(doc)
				if planErr != nil {
					t.Fatal(planErr)
				}
				var rendered, renderErr = RenderAndVerifyHybrid(doc, plan, legacy)
				if renderErr != nil {
					t.Fatal(renderErr)
				}
				if strings.Contains(rendered, "#trigger ") || strings.Contains(rendered, "    trigger ") {
					t.Fatal("mixed list was partially emitted as natural triggers")
				}
				var verification = VerifyWholeWorkflowAgainstOriginal(doc, rendered, legacy)
				if verification.CompileErr != nil || !verification.Equal {
					t.Fatalf("unknown trigger data changed on separate hybrid path: %v", verification.CompileErr)
				}
			}
		})
	}
}

func TestNativeTriggerNaturalAuthoredIdentity(t *testing.T) {
	var identity = "aBcDeF01-0000-4000-8000-aBcDeF012345"
	var legacy = fmt.Sprintf("#trigger wifi {\"event\":\"joined\",\"uuid\":%q}\n#trigger wifi {\"event\":\"joined\"}\n#trigger wifi {\"event\":\"joined\"}\n", identity)
	var v2, err = MigrateSemanticLegacySourceToV2Strict(legacy)
	if err != nil {
		t.Fatal(err)
	}
	for index, source := range []string{legacy, v2} {
		var actual, compileErr = compileHybridSource(source, index == 0)
		if compileErr != nil {
			t.Fatal(compileErr)
		}
		var rows = naturalTriggerRows(t, actual)
		if rows[0].(map[string]any)["WFTriggerUUID"] != identity {
			t.Fatal("explicit UUID spelling changed")
		}
		if rows[1].(map[string]any)["WFTriggerUUID"] == rows[2].(map[string]any)["WFTriggerUUID"] {
			t.Fatal("omitted UUIDs did not use the existing unique allocator")
		}
		for _, row := range rows {
			if _, leaked := row.(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)["uuid"]; leaked {
				t.Fatal("trigger identity leaked into parameter metadata")
			}
		}
	}
	for _, value := range []string{`""`, `"not-a-uuid"`, `"00000000000040008000000000000001"`, `"urn:uuid:00000000-0000-4000-8000-000000000001"`, `1`, `true`, `[]`, `{}`} {
		t.Run(value, func(t *testing.T) {
			var legacy = "#trigger wifi {\"uuid\":" + value + "}\n"
			if _, err := compileHybridSource(legacy, true); err == nil {
				t.Fatal("invalid Legacy UUID accepted")
			}
			var v2 = "shortcut \"Invalid\" {\ntrigger wifi(uuid: " + value + ")\n}\n"
			if _, err := compileHybridSource(v2, false); err == nil {
				t.Fatal("invalid V2 UUID accepted")
			}
		})
	}
}

func TestNativeTriggerNaturalExactHeaderOwnership(t *testing.T) {
	var plain = map[string]any{"SyntheticHeader": "kept"}
	var empty, mergeErr = mergeWorkflowHeaderMapWithDialect("legacy", plain, nil, nil, Shortcut{}, false)
	if mergeErr != nil {
		t.Fatal(mergeErr)
	}
	if _, added := empty["WFWorkflowTriggers"]; added || empty["SyntheticHeader"] != "kept" {
		t.Fatal("header without authored triggers changed")
	}
	var trigger = AutomationTrigger{WFTriggerIdentifier: "WFWifiTrigger", WFTriggerUUID: "10000000-0000-4000-8000-000000000001", WFTriggerSerializedParameters: map[string]any{"WFConnectionType": "joined"}}
	for _, raw := range []any{"", []any{}, map[string]any{"Future": true}, []any{map[string]any{"Future": true}}} {
		var header = map[string]any{"WFWorkflowTriggers": raw}
		var result, mergeErr = mergeWorkflowHeaderMapWithDialect("legacy", header, nil, nil, Shortcut{WFWorkflowTriggers: []AutomationTrigger{trigger}}, false)
		if mergeErr != nil {
			t.Fatal(mergeErr)
		}
		if !plistValuesStrictlyEqual(raw, result["WFWorkflowTriggers"]) {
			t.Fatal("present unknown or empty raw trigger header was overwritten")
		}
	}
}

func restoreNaturalTriggerWitness(t *testing.T, value any) any {
	t.Helper()
	if m, ok := value.(map[string]any); ok {
		if data, dataOK := m["$data"].(string); dataOK && len(m) == 1 {
			var decoded, err = base64.StdEncoding.DecodeString(data)
			if err != nil {
				t.Fatal(err)
			}
			return decoded
		}
		var result = map[string]any{}
		for key, item := range m {
			result[key] = restoreNaturalTriggerWitness(t, item)
		}
		return result
	}
	if array, ok := value.([]any); ok {
		var result = make([]any, len(array))
		for index, item := range array {
			result[index] = restoreNaturalTriggerWitness(t, item)
		}
		return result
	}
	return restoreTriggerWitness(t, value)
}

func TestNativeTriggerNaturalAppleSerializedWitnesses(t *testing.T) {
	var data, err = os.ReadFile("docs/apple-runtime/triggers-27/parameter-witness.json")
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Rows []struct {
			ID         string         `json:"id"`
			Serialized map[string]any `json:"serialized"`
		} `json:"rows"`
	}
	if err = json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	for index, witness := range report.Rows {
		t.Run(fmt.Sprintf("%02d_%s", index, witness.ID), func(t *testing.T) {
			var row = restoreNaturalTriggerWitness(t, witness.Serialized).(map[string]any)
			var header = map[string]any{"WFWorkflowTriggers": []any{row}}
			var declarations, decodeErr = decodeNaturalTriggerDeclarations(header)
			// These exports have no location selected. Fabricating a location or
			// a local authorization would misrepresent the original trigger.
			var requiresFallback = witness.ID == "WFArriveLocationTrigger" || witness.ID == "WFLeaveLocationTrigger"
			if requiresFallback {
				if decodeErr == nil || declarations != nil {
					t.Fatal("unsupported Apple export was misclassified as naturally representable")
				}
				return
			}
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			for _, legacy := range []bool{true, false} {
				var rendered, renderErr = renderNaturalTriggerDeclarations(declarations, legacy)
				if renderErr != nil {
					t.Fatal(renderErr)
				}
				var compiled, compileErr = compileHybridSource(rendered, legacy)
				if compileErr != nil {
					t.Fatal(compileErr)
				}
				var expectedBytes, marshalErr = plist.Marshal(header["WFWorkflowTriggers"], plist.BinaryFormat)
				if marshalErr != nil {
					t.Fatal(marshalErr)
				}
				var expected any
				if _, err := plist.Unmarshal(expectedBytes, &expected); err != nil {
					t.Fatal(err)
				}
				if !plistValuesStrictlyEqual(expected, compiled["WFWorkflowTriggers"]) {
					t.Fatal("naturally recompiled trigger differs from the actual Apple serialized witness")
				}
			}
		})
	}
}
