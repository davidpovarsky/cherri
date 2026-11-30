package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// These controls exercise source admission and formatting through the actual
// parser and compiler. They do not install an automation or claim native events.
func nativeTriggerAdmissionSource(declaration string, nested bool) string {
	if nested {
		return "shortcut \"Trigger admission\" {\n" + declaration + "\n}\nquicklook(\"synthetic\")"
	}
	return declaration + "\nquicklook(\"synthetic\")"
}

func nativeTriggerAdmissionFormat(t *testing.T, code string) string {
	t.Helper()
	p := syntax.NewParser(source.NewFile(source.DocumentID("trigger-admission"), "trigger-admission", 1, code))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("valid trigger syntax rejected: %v", p.Errors())
	}
	formatted := syntax.Format(program)
	reparsed := syntax.NewParser(source.NewFile(source.DocumentID("trigger-formatted"), "trigger-formatted", 1, formatted))
	reparsed.ParseProgram()
	if len(reparsed.Errors()) != 0 {
		t.Fatalf("formatter produced invalid syntax: %v\n%s", reparsed.Errors(), formatted)
	}
	return formatted
}

// A separate compilation legitimately allocates fresh trigger UUIDs. Require
// each original UUID to exist and be unique, then compare every other row field.
func nativeTriggerAdmissionStableRows(t *testing.T, root map[string]any) []any {
	t.Helper()
	rows, ok := root["WFWorkflowTriggers"].([]any)
	if !ok || len(rows) == 0 {
		t.Fatalf("missing trigger rows: %#v", root["WFWorkflowTriggers"])
	}
	stable := make([]any, len(rows))
	seen := map[string]bool{}
	for i, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("invalid trigger row %d: %#v", i, raw)
		}
		uuid, ok := row["WFTriggerUUID"].(string)
		if !ok || uuid == "" || seen[uuid] {
			t.Fatalf("missing or duplicate trigger UUID in row %d", i)
		}
		seen[uuid] = true
		copy := map[string]any{}
		for key, value := range row {
			if key != "WFTriggerUUID" {
				copy[key] = value
			}
		}
		stable[i] = copy
	}
	return stable
}

func TestNativeTriggerArgumentAdmission(t *testing.T) {
	cases := []struct {
		name, declaration, diagnostic string
	}{
		{"named_then_dot", `trigger app(event: .opened, .closed, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"dot_then_named", `trigger app(.opened, event: .closed, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"named_then_bare", `trigger app(event: .opened, closed, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"bare_then_named", `trigger app(opened, event: .closed, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"named_then_string", `trigger app(event: .opened, "closed", apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"string_then_named", `trigger app("opened", event: .closed, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"named_then_same", `trigger app(event: .opened, .opened, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"dot_then_dot", `trigger app(.opened, .closed, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"bare_then_string", `trigger app(opened, "closed", apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"string_then_dot", `trigger app("opened", .closed, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"named_then_named", `trigger app(event: .opened, event: .closed, apps: "com.apple.mobilenotes")`, "duplicate trigger parameter event"},
		{"event_before_comma", `trigger app(event:, apps: "com.apple.mobilenotes")`, "expected trigger parameter value for event"},
		{"event_before_close", `trigger airplaneMode(event:)`, "expected trigger parameter value for event"},
		{"level_before_comma", `trigger battery(level:, event: .above)`, "expected trigger parameter value for level"},
		{"level_before_close", `trigger battery(level:)`, "expected trigger parameter value for level"},
		{"locations_before_comma", `trigger screenshot(locations:, "photos")`, "expected trigger parameter value for locations"},
		{"locations_before_close", `trigger screenshot(locations:)`, "expected trigger parameter value for locations"},
		{"named_then_positional_level", `trigger battery(level: 0, 20)`, "duplicate trigger parameter level"},
		{"positional_then_named_level", `trigger battery(0, level: 20)`, "duplicate trigger parameter level"},
		{"repeated_positional_level", `trigger battery(0, 20)`, "duplicate trigger parameter level"},
		{"positional_boolean", `trigger airplaneMode(true)`, "unexpected trigger argument"},
		{"leading_comma", `trigger airplaneMode(,)`, "unexpected trigger argument"},
		{"named_locations_duplicate", `trigger screenshot(locations: ["photos"], locations: ["files"])`, "duplicate trigger parameter locations"},
		{"positional_then_named_locations", `trigger screenshot(["photos"], locations: ["files"])`, "duplicate trigger parameter locations"},
		{"named_location_hole", `trigger screenshot(locations: ["photos", , "files"])`, "expected trigger location value"},
		{"positional_location_hole", `trigger screenshot([,])`, "expected trigger location value"},
	}
	for _, context := range []struct {
		name   string
		nested bool
	}{{"header", true}, {"standalone", false}} {
		t.Run(context.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					code := nativeTriggerAdmissionSource(tc.declaration, context.nested)
					p := syntax.NewParser(source.NewFile(source.DocumentID("bad-trigger"), "bad-trigger", 1, code))
					p.ParseProgram()
					if len(p.Errors()) == 0 || !strings.Contains(fmt.Sprint(p.Errors()), tc.diagnostic) {
						t.Fatalf("missing precise admission error %q: %v", tc.diagnostic, p.Errors())
					}
					if err := compileMetaSourceExpectingError(t, "bad-trigger", code); err == nil {
						t.Fatal("compiler accepted ambiguous or missing trigger argument")
					}
				})
			}
		})
	}
}

func TestNativeTriggerFormattingPresence(t *testing.T) {
	cases := []struct {
		name, declaration string
		fields            []string
	}{
		{"empty_event_app", `trigger app(event: "", apps: "com.apple.mobilenotes")`, []string{`event: ""`}},
		{"empty_event_notification", `trigger notification(event: "", apps: "com.apple.mobilenotes")`, []string{`event: ""`}},
		{"empty_locations_app", `trigger app(apps: "com.apple.mobilenotes", locations: [])`, []string{"locations: []"}},
		{"both_empty", `trigger app(event: "", apps: "com.apple.mobilenotes", locations: [])`, []string{`event: ""`, "locations: []"}},
	}
	for _, context := range []struct {
		name   string
		nested bool
	}{{"header", true}, {"standalone", false}} {
		t.Run(context.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					code := nativeTriggerAdmissionSource(tc.declaration, context.nested)
					formatted := nativeTriggerAdmissionFormat(t, code)
					for _, field := range tc.fields {
						if !strings.Contains(formatted, field) {
							t.Fatalf("formatter dropped explicit field %q:\n%s", field, formatted)
						}
					}
					if err := compileMetaSourceExpectingError(t, "explicit-empty-original", code); err == nil {
						t.Fatal("original invalid explicit field was accepted")
					}
					if err := compileMetaSourceExpectingError(t, "explicit-empty-formatted", formatted); err == nil {
						t.Fatal("formatting converted an invalid explicit field into an accepted default")
					}
					if twice := nativeTriggerAdmissionFormat(t, formatted); twice != formatted {
						t.Fatalf("formatting is not stable:\n%s\n%s", formatted, twice)
					}
				})
			}
		})
	}
}

func TestNativeTriggerValidFormsPreserved(t *testing.T) {
	cases := []struct {
		name, declaration, identifier string
		params                        map[string]any
	}{
		{"named_dot", `trigger app(event: .closed, apps: "com.apple.mobilenotes")`, "WFAppInFocusTrigger", map[string]any{"WFAppState": "closed", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}}},
		{"named_bare", `trigger app(event: closed, apps: "com.apple.mobilenotes")`, "WFAppInFocusTrigger", map[string]any{"WFAppState": "closed", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}}},
		{"named_string", `trigger app(event: "closed", apps: "com.apple.mobilenotes")`, "WFAppInFocusTrigger", map[string]any{"WFAppState": "closed", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}}},
		{"positional_dot", `trigger app(.closed, apps: "com.apple.mobilenotes")`, "WFAppInFocusTrigger", map[string]any{"WFAppState": "closed", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}}},
		{"positional_bare", `trigger app(closed, apps: "com.apple.mobilenotes")`, "WFAppInFocusTrigger", map[string]any{"WFAppState": "closed", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}}},
		{"positional_string", `trigger app("closed", apps: "com.apple.mobilenotes")`, "WFAppInFocusTrigger", map[string]any{"WFAppState": "closed", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}}},
		{"absent_event", `trigger app(apps: "com.apple.mobilenotes")`, "WFAppInFocusTrigger", map[string]any{"WFAppState": "opened", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}}},
		{"zero_named_level", `trigger battery(level: 0)`, "WFBatteryLevelTrigger", map[string]any{"WFBatteryLevel": float64(-0.01)}},
		{"zero_positional_level", `trigger battery(0)`, "WFBatteryLevelTrigger", map[string]any{"WFBatteryLevel": float64(-0.01)}},
		{"screenshot_positional_list", `trigger screenshot("photos", "clipboard")`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos", "clipboard"}}},
		{"old_empty_locations", `trigger screenshot(locations: [])`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos"}}},
		{"old_empty_event", `trigger bluetooth(event: "")`, "WFBluetoothTrigger", map[string]any{"WFBluetoothConnectionType": "connect"}},
		{"old_empty_wifi_event", `trigger wifi(event: "")`, "WFWifiTrigger", map[string]any{"WFConnectionType": "joined"}},
		{"old_empty_stage_event", `trigger stageManager(event: "")`, "WFStageManagerTrigger", map[string]any{"WFStageManagerType": "on"}},
		{"old_empty_display_event", `trigger display(event: "")`, "WFExternalDisplayTrigger", map[string]any{"WFConnectionType": "connect"}},
		{"old_empty_charging_event", `trigger charging(event: "")`, "WFPlugInTrigger", map[string]any{"WFConnectionType": "connect"}},
		{"screenshot_repeated_values", `trigger screenshot(locations: ["photos", "photos"])`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos", "photos"}}},
		{"screenshot_repeated_arrays", `trigger screenshot(["photos"], ["files"])`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos", "files"}}},
		{"screenshot_named_then_array", `trigger screenshot(locations: ["photos"], ["clipboard"])`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos", "clipboard"}}},
		{"screenshot_named_then_string", `trigger screenshot(locations: ["photos"], "files")`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos", "files"}}},
		{"screenshot_string_then_array", `trigger screenshot("photos", ["clipboard"])`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos", "clipboard"}}},
		{"screenshot_array_then_string", `trigger screenshot(["photos"], "files")`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos", "files"}}},
		{"screenshot_trailing_commas", `trigger screenshot(["photos",], "files",)`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos", "files"}}},
		{"screenshot_empty_positional_array", `trigger screenshot([])`, "WFScreenshotTrigger", map[string]any{"ScreenshotLocations": []any{"photos"}}},
	}
	for _, context := range []struct {
		name   string
		nested bool
	}{{"header", true}, {"standalone", false}} {
		t.Run(context.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					code := nativeTriggerAdmissionSource(tc.declaration, context.nested)
					formatted := nativeTriggerAdmissionFormat(t, code)
					before := nativeTriggerAdmissionStableRows(t, p15MetadataNative(t, "valid-before", code))
					after := nativeTriggerAdmissionStableRows(t, p15MetadataNative(t, "valid-after", formatted))
					if len(before) != 1 || !plistValuesStrictlyEqual(before, after) {
						t.Fatalf("formatting changed trigger metadata: %#v -> %#v", before, after)
					}
					row := after[0].(map[string]any)
					if row["WFTriggerIdentifier"] != tc.identifier || !plistValuesStrictlyEqual(row["WFTriggerSerializedParameters"], tc.params) {
						t.Fatalf("valid form changed payload: %#v, expected %s %#v", row, tc.identifier, tc.params)
					}
				})
			}
		})
	}
	// Reuse the complete authored inventories from the preserved original
	// acceptance tests. This is additional formatter coverage, not a replacement
	// for their Legacy CLI, import, native-witness or original M05 assertions.
	seenFamilies := map[string]bool{}
	for _, fixture := range []struct {
		name, legacy string
		count        int
	}{
		{"original_seven", p15SevenLegacyTriggers, 7},
		{"extended_seven", extendedNativeLegacy, 8},
		{"remaining_fourteen", remainingTriggerLegacy, 14},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			code, diagnostics, err := migrate.MigrateSourceWithDiagnostics(fixture.legacy)
			if err != nil || len(diagnostics) != 0 {
				t.Fatalf("original migration failed: %v %v", err, diagnostics)
			}
			formatted := nativeTriggerAdmissionFormat(t, code)
			beforeRoot := p15MetadataNative(t, fixture.name+"-before", code)
			afterRoot := p15MetadataNative(t, fixture.name+"-after", formatted)
			before := nativeTriggerAdmissionStableRows(t, beforeRoot)
			after := nativeTriggerAdmissionStableRows(t, afterRoot)
			if len(before) != fixture.count || !plistValuesStrictlyEqual(before, after) {
				t.Fatalf("original family inventory changed: %#v -> %#v", before, after)
			}
			if fixture.name == "original_seven" {
				if err := p15SevenTriggerRowsError(afterRoot); err != nil {
					t.Fatal("original seven-family oracle", err)
				}
			}
			if fixture.name == "extended_seven" {
				extendedTriggerRows(t, afterRoot)
			}
			for _, raw := range after {
				id, ok := raw.(map[string]any)["WFTriggerIdentifier"].(string)
				if !ok || id == "" {
					t.Fatal("missing trigger family identity")
				}
				seenFamilies[id] = true
			}
		})
	}
	if len(seenFamilies) != 28 || len(schema.TriggerFamilies) != 28 {
		t.Fatalf("named family inventory changed: executed=%d declared=%d", len(seenFamilies), len(schema.TriggerFamilies))
	}
	for family, identifier := range schema.TriggerFamilies {
		if !seenFamilies[identifier] {
			t.Fatalf("original authored family not covered: %s", family)
		}
	}
}
