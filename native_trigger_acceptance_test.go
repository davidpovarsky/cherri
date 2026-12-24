package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"howett.net/plist"
)

// The app picker dictionary and the enum values were observed in the iOS
// 27.2 WorkflowKit WFNewTrigger parameter-state serializer.
const extendedNativeLegacy = `#trigger app {"event":"closed","apps":["com.apple.mobilenotes"]}
#trigger app {"event":"opened","apps":"com.example.notebook"}
#trigger notification {"apps":"com.example.notebook"}
#trigger airplaneMode {"event":"off"}
#trigger lowPowerMode {"event":"both"}
#trigger carPlay {"event":"disconnect"}
#trigger keyboard {"event":"both"}
#trigger sleep {"event":"wake_up"}
text("SYNTHETIC_TRIGGER_CONTROL")
`

func extendedTriggerRows(t *testing.T, root map[string]any) {
	t.Helper()
	want := []struct {
		id     string
		params map[string]any
	}{
		{"WFAppInFocusTrigger", map[string]any{"WFAppState": "closed", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}}},
		{"WFAppInFocusTrigger", map[string]any{"WFAppState": "opened", "WFSelectedApps": map[string]any{"BundleIdentifier": "com.example.notebook"}}},
		{"WFNotificationTrigger", map[string]any{"SelectedApps": map[string]any{"BundleIdentifier": "com.example.notebook"}}},
		{"WFAirplaneModeTrigger", map[string]any{"WFAirplaneModeType": "off"}},
		{"WFLowPowerModeTrigger", map[string]any{"WFLowPowerModeType": "both"}},
		{"WFCarPlayConnectionTrigger", map[string]any{"WFCarPlayConnectionType": "disconnect"}},
		{"WFKeyboardTrigger", map[string]any{"WFConnectionType": "both"}},
		{"WFSleepTrigger", map[string]any{"WFSleepMode": "wake_up"}},
	}
	rows, ok := root["WFWorkflowTriggers"].([]any)
	if !ok || len(rows) != len(want) {
		t.Fatalf("unexpected trigger rows: %#v", root["WFWorkflowTriggers"])
	}
	seen := map[string]bool{}
	for i, expected := range want {
		row, ok := rows[i].(map[string]any)
		if !ok || row["WFTriggerIdentifier"] != expected.id || !plistValuesStrictlyEqual(row["WFTriggerSerializedParameters"], expected.params) {
			t.Fatalf("unexpected trigger %d: %#v; want %#v", i, rows[i], expected)
		}
		id, ok := row["WFTriggerUUID"].(string)
		if !ok || id == "" || seen[id] {
			t.Fatalf("missing or duplicate trigger UUID at %d", i)
		}
		seen[id] = true
	}
}

func TestNativeExtendedTriggerAcceptance(t *testing.T) {
	migrated, diagnostics, err := migrate.MigrateSourceWithDiagnostics(extendedNativeLegacy)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("migration: %v %v", err, diagnostics)
	}
	file := source.NewFile(source.DocumentID("extended_triggers"), "extended_triggers", 1, migrated)
	parser := syntax.NewParser(file)
	parsed := parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}
	formatted := syntax.Format(parsed)
	native := p15MetadataNative(t, "extended-triggers", formatted)
	extendedTriggerRows(t, native)
	p15NativeImportRoundTrip(t, "extended-trigger-native-preservation", native, plist.XMLFormat, plist.BinaryFormat)

	dir := t.TempDir()
	input, output := filepath.Join(dir, "extended.cherri"), filepath.Join(dir, "extended.shortcut")
	if err := os.WriteFile(input, []byte(extendedNativeLegacy), 0600); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := p15RunCLI(t, p15AcceptanceCLI(t), dir, nil, "compile", input, "--mode=legacy", "--skip-sign", "--output="+output)
	if err != nil {
		t.Fatalf("legacy compile: %v %s %s", err, stdout, stderr)
	}
	b, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := decodeShortcutRawMap(b)
	if err != nil {
		t.Fatal(err)
	}
	extendedTriggerRows(t, legacy)
}

func TestNativeExtendedTriggerNegativeAndMultiApp(t *testing.T) {
	cases := []string{
		`trigger app(event: .nonsense, apps: ["com.apple.mobilenotes"])`,
		`trigger app(event: .closed, apps: [])`,
		`trigger notification(apps: ["bad"])`,
		`trigger notification(apps: ["com.example.notebook","com.example.notebook"])`,
		`trigger notification(apps: ["com.example.notebook"], Conditions: "not-verified")`,
		`trigger notification(apps: ["com.example.notebook"], apps: ["com.apple.Preferences"])`,
		`trigger file()`,
	}
	for i, c := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			src := "shortcut \"Bad\" {\n" + c + "\n}\nquicklook(\"x\")"
			if err := compileMetaSourceExpectingError(t, "bad", src); err == nil {
				t.Fatal("invalid trigger accepted", c)
			}
		})
	}
	for _, c := range []string{
		`#trigger app {"event":"opened","event":"closed","apps":"com.example.notebook"}`,
		`#trigger notification {"apps":[]}`,
		`#trigger app {"apps":"bad"}`,
	} {
		if _, d, e := migrate.MigrateSourceWithDiagnostics(c + "\ntext(\"x\")"); e == nil || len(d) == 0 {
			t.Fatal("invalid migration accepted", c)
		}
	}
	src := `shortcut "Test" {
	trigger app(event: .both, apps: ["com.apple.mobilenotes", "com.example.notebook"])
}
quicklook("x")`
	f := source.NewFile(source.DocumentID("multi"), "multi", 1, src)
	p := syntax.NewParser(f)
	formatted := syntax.Format(p.ParseProgram())
	if !strings.Contains(formatted, "apps: [") {
		t.Fatal("formatter dropped apps")
	}
	session := compileMetaSourceToSession(t, "multi", formatted)
	defer session.Close()
	params := session.shortcut.WFWorkflowTriggers[0].WFTriggerSerializedParameters
	want := []any{map[string]any{"BundleIdentifier": "com.apple.mobilenotes"}, map[string]any{"BundleIdentifier": "com.example.notebook"}}
	if !plistValuesStrictlyEqual(params["WFSelectedApps"], want) {
		t.Fatalf("multi-app picker %#v", params)
	}
}

// Every discovered native ID is accounted for; discovery-only IDs are not
// silently advertised as authorable. Raw round trips preserve their metadata
// without claiming that the empty synthetic parameter states can execute.
//
// The device this was discovered on has no trigger for duo. It is taken from
// the official compiler, so nothing on a device confirms it yet.
var undiscoveredTriggerFamilies = map[string]bool{"duo": true}

func TestNativeTriggerDiscoveryCoverage(t *testing.T) {
	b, err := os.ReadFile("docs/apple-runtime/triggers-27/native-discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Platforms map[string][]struct {
			ID     string            `json:"id"`
			Kind   string            `json:"kind"`
			Params []json.RawMessage `json:"params"`
		} `json:"platforms"`
	}
	if err := json.Unmarshal(b, &report); err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, rows := range report.Platforms {
		count := 0
		for _, row := range rows {
			if row.Kind == "definition" && len(row.Params) > 0 {
				ids[row.ID] = true
				count++
			}
		}
		if count != 28 {
			t.Fatalf("expected 28 discovered definitions, got %d", count)
		}
	}
	if len(report.Platforms) != 2 || len(ids) != 28 {
		t.Fatalf("unexpected discovery coverage %d/%d", len(report.Platforms), len(ids))
	}
	accounted := map[string]bool{}
	for family, id := range schema.TriggerFamilies {
		if !undiscoveredTriggerFamilies[family] {
			accounted[id] = true
		}
	}
	for family, spec := range schema.NativeTriggerSpecs {
		if undiscoveredTriggerFamilies[family] {
			continue
		}
		accounted[spec.Identifier] = true
		if !spec.Authorable {
			if _, ok := schema.LookupTriggerFamily(family); ok {
				t.Fatalf("discovery-only family advertised: %s", family)
			}
		}
	}
	if len(accounted) != len(ids) {
		t.Fatalf("accounted %d != discovered %d", len(accounted), len(ids))
	}
	var sorted []string
	for id := range ids {
		if !accounted[id] {
			t.Fatalf("unaccounted: %s", id)
		}
		sorted = append(sorted, id)
	}
	sort.Strings(sorted)
	root := p15MetadataNative(t, "native-discovery-raw", "shortcut \"Inventory\" {\n}\nquicklook(\"synthetic\")")
	var triggers []any
	for i, id := range sorted {
		triggers = append(triggers, map[string]any{"WFTriggerIdentifier": id, "WFTriggerSerializedParameters": map[string]any{}, "WFTriggerUUID": fmt.Sprintf("10000000-0000-4000-8000-%012d", i+1)})
	}
	root["WFWorkflowTriggers"] = triggers
	p15NativeImportRoundTrip(t, "all-discovered-trigger-ids-structural", root, plist.XMLFormat, plist.BinaryFormat)
}

func TestNativeTriggerCaseFold(t *testing.T) {
	params, err := schema.BuildNativeTriggerParameters("APP", map[string]any{"event": "closed", "apps": "com.apple.mobilenotes"})
	if err != nil || params["WFAppState"] != "closed" || !schema.IsNativeTriggerFamily("APP") {
		t.Fatalf("case-insensitive schema lookup: %v %v", params, err)
	}
}
