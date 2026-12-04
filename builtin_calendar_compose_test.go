package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

// This fixture is original provider metadata, not a Calendar execution or a
// Shortcut assembled by Apple's action serializer. The emitted Boolean and
// omission checks below exercise the existing Cherri compiler and importer.
type appleBuiltinCalendarFixture struct {
	Source struct {
		NativeJSONSHA256            string
		RuntimeExecuted             bool
		ActionSerializationObserved bool
	}
	NativeDefinition struct {
		ActionClass string
		Parameters  []struct {
			Class        string
			Key          string
			DefaultValue any
		}
	}
	PreviousCatalog struct {
		SourceCommit string
		SHA256       string
		Action       struct {
			Name               string
			ShortcutIdentifier string
			Parameters         []map[string]any
		}
	}
}

func appleBuiltinCalendarMetadata(t *testing.T) appleBuiltinCalendarFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-builtin-calendar-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleBuiltinCalendarFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source.NativeJSONSHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" ||
		fixture.Source.RuntimeExecuted || fixture.Source.ActionSerializationObserved {
		t.Fatal("provider metadata was changed or promoted to native action execution/serialization")
	}
	if fixture.PreviousCatalog.SourceCommit != "ffa37ee1a03047ed5a904e563d04485cecc147f4" ||
		fixture.PreviousCatalog.SHA256 != "ae688ec325c5e61d24f6917d59d3cc6dd3c1d5d43c781ca1894084d77f2ce7f3" {
		t.Fatal("previous canonical parameter evidence changed")
	}
	return fixture
}

func TestAppleBuiltinCalendarComposeCatalog(t *testing.T) {
	fixture := appleBuiltinCalendarMetadata(t)
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	action, ok := catalog["addEvent"]
	if !ok || action.ShortcutIdentifier != "is.workflow.actions.addnewevent" ||
		fixture.NativeDefinition.ActionClass != "WFAddNewEventAction" {
		t.Fatal("original Calendar identity changed")
	}
	if len(action.Parameters) != 10 || len(fixture.PreviousCatalog.Action.Parameters) != 9 {
		t.Fatal("expected exactly one trailing parameter extension")
	}
	raw, err := json.Marshal(action.Parameters[:9])
	if err != nil {
		t.Fatal(err)
	}
	var unchanged []map[string]any
	if err := json.Unmarshal(raw, &unchanged); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(unchanged, fixture.PreviousCatalog.Action.Parameters) {
		t.Fatal("an existing parameter position, type, default or wire key changed")
	}
	last := action.Parameters[9]
	if last.Name != "showWhenRun" || last.Key != "ShowWhenRun" ||
		last.Type != "bool" || !last.Optional || last.Default != nil {
		t.Fatal("trailing native Boolean must be optional with no compiler-inserted default")
	}
	found := false
	for _, p := range fixture.NativeDefinition.Parameters {
		if p.Key == "ShowWhenRun" {
			found = true
			if p.Class != "WFSwitchParameter" || p.DefaultValue != true {
				t.Fatal("observed Apple key, Boolean class or native default changed")
			}
		}
	}
	if !found {
		t.Fatal("missing independent native parameter evidence")
	}
	if action.AppIntent != nil || action.MacOnly || action.NonMacOnly ||
		action.MinVersion != 0 || action.MaxVersion != 0 ||
		len(action.PlatformVersions) != 0 || action.OutputType != "" {
		t.Fatal("unrelated descriptor, availability or return contract changed")
	}
}

func TestAppleBuiltinCalendarComposeCompileAndRoundTrip(t *testing.T) {
	const title = "Calendar compose coverage"
	const prefix = "addEvent(\"Calendar compose coverage\", nil, nil, nil, nil, nil, nil, nil, nil, "
	cases := []appleBuiltinCompileCase{
		{name: "existing_minimal", legacy: "addEvent(\"Calendar compose coverage\")", v2: "addEvent(\"Calendar compose coverage\")",
			explicit: map[string]any{"WFCalendarItemTitle": title}},
		{name: "existing_nine_positions",
			legacy:   "addEvent(\"Calendar compose coverage\", nil, nil, true, \"Metadata fixture\", nil, \"No Calendar action was executed.\", \"None\", nil)",
			v2:       "addEvent(\"Calendar compose coverage\", allDay: true, location: \"Metadata fixture\", notes: \"No Calendar action was executed.\", alertTime: \"None\")",
			explicit: map[string]any{"WFCalendarItemTitle": title, "WFCalendarItemAllDay": true, "WFCalendarItemLocation": "Metadata fixture", "WFCalendarItemNotes": "No Calendar action was executed.", "WFAlertTime": "None"}},
		{name: "explicit_false", legacy: prefix + "false)", v2: "addEvent(\"Calendar compose coverage\", showWhenRun: false)",
			explicit: map[string]any{"WFCalendarItemTitle": title, "ShowWhenRun": false}},
		{name: "explicit_true", legacy: prefix + "true)", v2: "addEvent(\"Calendar compose coverage\", showWhenRun: true)",
			explicit: map[string]any{"WFCalendarItemTitle": title, "ShowWhenRun": true}},
		{name: "explicit_nil_preserves_absence", legacy: prefix + "nil)", v2: "addEvent(\"Calendar compose coverage\", showWhenRun: nil)",
			explicit: map[string]any{"WFCalendarItemTitle": title}},
	}
	for _, tc := range cases {
		tc.callable, tc.category, tc.identifier = "addEvent", "calendar", "is.workflow.actions.addnewevent"
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2 + "\n"
				if legacy {
					source = "#include 'actions/calendar'\n" + tc.legacy + "\n"
				}
				root, err := compileHybridSource(source, legacy)
				if err != nil {
					t.Fatal(err)
				}
				// The exact allowed-key oracle rejects a default ShowWhenRun=true
				// being introduced into any previously omitted or explicit-nil call.
				if err := appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				for _, observed := range p15NativeImportRoundTrip(t, "builtin-calendar-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if observed.fidelity == "hybrid" && !strings.Contains(observed.source, "addEvent(") {
						t.Fatalf("supported Calendar Boolean/absence variant lost named import:\n%s", observed.source)
					}
					if err := appleBuiltinGraphError(observed.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinCalendarComposeRejectsInvalidArguments(t *testing.T) {
	const prefix = "addEvent(\"Calendar compose coverage\", nil, nil, nil, nil, nil, nil, nil, nil, "
	cases := []struct{ name, legacy, v2 string }{
		{"string", prefix + "\"show\")", "addEvent(\"Calendar compose coverage\", showWhenRun: \"show\")"},
		{"number", prefix + "2)", "addEvent(\"Calendar compose coverage\", showWhenRun: 2)"},
		{"list", prefix + "[false])", "addEvent(\"Calendar compose coverage\", showWhenRun: [false])"},
		{"extra_argument", prefix + "false, true)", "addEvent(\"Calendar compose coverage\", showWhenRun: false, unobservedComposeOption: true)"},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2 + "\n"
				mode := string(MobileCompileModeV2)
				if legacy {
					source = "#include 'actions/calendar'\n" + tc.legacy + "\n"
					mode = string(MobileCompileModeLegacy)
				}
				response := compileForMobileMode(source, "Calendar compose rejection", mode, false)
				if response.OK || response.Mode != mode || response.Error == "" ||
					response.PlistBase64 != "" || response.SignedBase64 != "" {
					t.Fatalf("invalid source escaped embedded boundary: ok=%v mode=%q error=%q plistBytes=%d signedBytes=%d",
						response.OK, response.Mode, response.Error, len(response.PlistBase64), len(response.SignedBase64))
				}
			})
		}
	}
}
