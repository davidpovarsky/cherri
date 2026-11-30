package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"howett.net/plist"
)

const advancedTriggerLegacy = `#trigger notification {"apps":["com.davidpovarsky.NotebookHebrew"],"conditions":{"match":"all","rows":[{"field":"title","value":"Synthetic"},{"field":"subtitle","value":"Sub"},{"field":"body","value":"Body"}]}}
#trigger email {"conditions":{"match":"any","rows":[{"field":"sender","value":["test@example.invalid"]},{"field":"subject","value":"Synthetic"},{"field":"account","value":{"accountIdentifier":"synthetic","cachedDescription":"Synthetic"}},{"field":"recipient","value":["test@example.invalid"]}]}}
#trigger message {"conditions":{"match":"all","rows":[{"field":"sender","value":["+12025550100"]},{"field":"message","value":"Synthetic"}]}}
#trigger wifi {"event":"joined","networks":["Synthetic A","Synthetic B"],"runAfterInterruption":true}
#trigger bluetooth {"event":"both","devices":["10000000-0000-4000-8000-000000000001","10000000-0000-4000-8000-000000000002"]}
#trigger battery {"level":65,"comparison":"rises_above"}
#trigger screenshot {"locations":["photos","files","clipboard"]}
#trigger timeOfDay {"event":"time","time":"08:30","recurrence":{"frequency":5,"interval":2,"weekdays":["mon",{"day":"tue","ordinal":2}],"months":[1,4],"daysOfTheMonth":[1,15],"hours":[8],"minutes":[30],"seconds":[0],"setPositions":[1],"end":{"count":5},"matchingPolicy":"nextTime","repeatedTimePolicy":"last","calendar":{"timezone":"UTC","identifier":"gregorian","firstWeekday":1,"minimumDaysInFirstWeek":1}}}
text("SYNTHETIC_TRIGGER_ADVANCED")
`

func TestNativeTriggerAdvancedTypedFields(t *testing.T) {
	migrated, diags, err := migrate.MigrateSourceWithDiagnostics(advancedTriggerLegacy)
	if err != nil || len(diags) != 0 {
		t.Fatalf("migration %v %v", err, diags)
	}
	parser := syntax.NewParser(source.NewFile(source.DocumentID("adv"), "adv", 1, migrated))
	formatted := syntax.Format(parser.ParseProgram())
	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}
	root := p15MetadataNative(t, "advanced-triggers", formatted)
	rows := root["WFWorkflowTriggers"].([]any)
	ids := []string{"WFNotificationTrigger", "WFEmailTrigger", "WFMessageTrigger", "WFWifiTrigger", "WFBluetoothTrigger", "WFBatteryLevelTrigger", "WFScreenshotTrigger", "WFTimeOfDayTrigger"}
	if len(rows) != len(ids) {
		t.Fatalf("rows %d", len(rows))
	}
	for i, row := range rows {
		r := row.(map[string]any)
		if r["WFTriggerIdentifier"] != ids[i] {
			t.Fatalf("row %d %v", i, r)
		}
		p := r["WFTriggerSerializedParameters"].(map[string]any)
		switch i {
		case 0, 1, 2:
			k := []string{"Conditions", "WFEmailConditions", "WFMessageConditions"}[i]
			expected := nativeWitnessInput(t, "advanced-witness.json", ids[i], k)[k]
			// Both logical prefixes were observed; select the correct source prefix.
			body := expected.(map[string]any)["Value"].(map[string]any)
			if i != 1 {
				body["WFActionParameterFilterPrefix"] = float64(1)
			}
			if !plistValuesStrictlyEqual(p[k], restoreTriggerWitness(t, expected)) {
				t.Fatalf("typed predicate %s mismatch %#v", ids[i], p[k])
			}
		case 3, 4:
			assertTriggerSubset(t, p, nativeWitnessInput(t, "advanced-witness.json", ids[i], ""))
		case 5:
			if p["WFBatteryLevel"] != float64(65) || p["WFBatteryLevelComparison"] != "rises_above" {
				t.Fatalf("battery %#v", p)
			}
		case 7:
			rr := p["WFRecurrence"].(map[string]any)
			if !plistValuesStrictlyEqual(rr["weekdays"], []any{map[string]any{"every": "mon"}, map[string]any{"nth": int64(2), "weekDay": "tue"}}) || !plistValuesStrictlyEqual(rr["months"], []any{map[string]any{"index": int64(1), "isLeapMonth": false}, map[string]any{"index": int64(4), "isLeapMonth": false}}) || !plistValuesStrictlyEqual(rr["end"], map[string]any{"occurrences": int64(5)}) {
				t.Fatalf("recurrence %#v", rr)
			}
			if _, ok := rr["calendar"].([]byte); !ok {
				t.Fatalf("calendar type %T", rr["calendar"])
			}
		}
	}
	dir := t.TempDir()
	src, out := filepath.Join(dir, "advanced.cherri"), filepath.Join(dir, "advanced.shortcut")
	if e := os.WriteFile(src, []byte(advancedTriggerLegacy), 0600); e != nil {
		t.Fatal(e)
	}
	stdout, stderr, err := p15RunCLI(t, p15AcceptanceCLI(t), dir, nil, "compile", src, "--mode=legacy", "--skip-sign", "--output="+out)
	if err != nil {
		t.Fatalf("Legacy compile %v %s %s", err, stdout, stderr)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := decodeShortcutRawMap(b)
	if err != nil {
		t.Fatal(err)
	}
	lr := legacy["WFWorkflowTriggers"].([]any)
	if len(lr) != len(rows) {
		t.Fatal("Legacy row count")
	}
	for i, x := range lr {
		a := x.(map[string]any)
		b := rows[i].(map[string]any)
		if a["WFTriggerIdentifier"] != b["WFTriggerIdentifier"] || a["WFTriggerMinimumClientVersion"] != b["WFTriggerMinimumClientVersion"] || !plistValuesStrictlyEqual(a["WFTriggerSerializedParameters"], b["WFTriggerSerializedParameters"]) {
			t.Fatalf("Legacy parity row %d: %#v != %#v", i, a, b)
		}
	}
	p15NativeImportRoundTrip(t, "advanced-trigger-typed", root, plist.XMLFormat, plist.BinaryFormat)
	if path := os.Getenv("CHERRI_ADVANCED_TRIGGER_OUTPUT"); path != "" {
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNativeTriggerAdvancedRejectsWrongFields(t *testing.T) {
	cases := []string{
		`trigger wifi(event:.both,networks:["Synthetic"])`,
		`trigger bluetooth(devices:["not-uuid"])`,
		`trigger battery(level:101,comparison:"equals")`,
		`trigger battery(comparison:"equals")`,
		`trigger screenshot(locations:["photos","invalid-location"])`,
		`trigger notification(apps:["com.example.app"],conditions:{match:"all",rows:[{field:"sender",value:"X"}]})`,
		`trigger message(conditions:{match:"all",rows:[{field:"message",value:"X"}]},contains:"Y")`,
		`trigger email(conditions:{match:"all",rows:[{field:"account",value:"X"}]})`,
		`trigger timeOfDay(time:"08:00",recurrence:{frequency:4,interval:1,weekdays:["funday"]})`,
		`trigger timeOfDay(time:"08:00",recurrence:{frequency:4,interval:1,weekdays:[{day:"mon",ordinal:0}]})`,
		`trigger timeOfDay(time:"08:00",recurrence:{frequency:5,interval:1,months:[0]})`,
		`trigger timeOfDay(time:"08:00",recurrence:{frequency:3,interval:1,calendar:{timezone:"Not/A/Zone"}})`,
	}
	for i, c := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if err := compileMetaSourceExpectingError(t, "bad-advanced", "shortcut \"Bad\" {\n"+c+"\n}\nquicklook(\"x\")"); err == nil {
				t.Fatal("invalid advanced trigger accepted", c)
			}
		})
	}
	for _, c := range []string{`#trigger wifi {"event":"joined","networks":[]}`, `#trigger battery {"level":99,"comparison":"unknown"}`, `#trigger message {"conditions":{"match":"all","rows":[]}}`} {
		if _, d, e := migrate.MigrateSourceWithDiagnostics(c + "\ntext(\"x\")"); e == nil || len(d) == 0 {
			t.Fatal("bad legacy migration", c)
		}
	}
	if strings.Contains(advancedTriggerLegacy, "rawPlist") || strings.Contains(advancedTriggerLegacy, "native.workflow") {
		t.Fatal("fixture is not named authoring")
	}
}
