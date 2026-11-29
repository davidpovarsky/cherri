package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"howett.net/plist"
)

const remainingTriggerLegacy = `#trigger alarm {"event":"stopped","alarms":{"alarmID":"10000000-0000-4000-8000-000000000001","cachedDescription":"Synthetic","isSleepAlarm":false}}
#trigger arrive {"location":{"name":"Synthetic","latitude":0,"longitude":0}}
#trigger leave {"location":{"name":"Synthetic","latitude":0,"longitude":0},"start":"08:30","end":"17:00"}
#trigger email {"senders":["test@example.invalid"],"subject":"Synthetic","accounts":{"accountIdentifier":"synthetic","cachedDescription":"Synthetic"}}
#trigger message {"senders":["+12025550100"],"contains":"Synthetic"}
#trigger nfc {"tag":{"identifier":"synthetic-test","name":"Synthetic"}}
#trigger focus {"event":"both","mode":{"identifier":"synthetic-test","name":"Synthetic"}}
#trigger soundRecognition {"sounds":["dog","doorbell"]}
#trigger timeOfDay {"event":"time","time":"08:30","recurrence":{"frequency":3,"interval":1}}
#trigger wallet {"cards":{"passUniqueID":"synthetic","cachedDescription":"Synthetic"},"merchantTypes":[1],"merchants":{"displayName":"Synthetic","uniqueIdentifier":"synthetic","logoURL":"","merchantType":1}}
#trigger workout {"event":"both","types":[13,37]}
#trigger file {"configureOnDevice":true}
#trigger folder {"configureOnDevice":true}
#trigger diskMount {"configureOnDevice":true}
text("SYNTHETIC_TRIGGER_CONTROL")
`

func nativeWitnessInput(t *testing.T, file, id, requiredKey string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("docs/apple-runtime/triggers-27", file))
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Rows []struct {
			ID    string         `json:"id"`
			Input map[string]any `json:"input"`
			OK    int            `json:"ok"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	for _, r := range report.Rows {
		if r.ID == id && r.OK == 1 && (requiredKey == "" || r.Input[requiredKey] != nil) {
			return r.Input
		}
	}
	t.Fatalf("missing successful native sample %s %s %s", file, id, requiredKey)
	return nil
}

// Restore JSON evidence tags to the corresponding native plist scalar types.
// Numeric JSON literals in witness files are integer or real depending on
// field class; location coordinates are checked separately below.
func restoreTriggerWitness(t *testing.T, v any) any {
	t.Helper()
	switch x := v.(type) {
	case map[string]any:
		if n, ok := x["$date"].(float64); ok && len(x) == 1 {
			return time.Unix(int64(n), int64((n-float64(int64(n)))*1e9)).UTC()
		}
		out := map[string]any{}
		for k, item := range x {
			out[k] = restoreTriggerWitness(t, item)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = restoreTriggerWitness(t, item)
		}
		return out
	case float64:
		if x == float64(int64(x)) {
			return int64(x)
		}
		return x
	default:
		return x
	}
}
func assertTriggerSubset(t *testing.T, actual map[string]any, witness map[string]any) {
	t.Helper()
	for k, v := range witness {
		if k == "WFWorkoutTypes" {
			continue
		} // separate multi-picker witness below
		if k == "WFArriveLocation" || k == "WFLeaveLocation" {
			continue
		} // coordinate and native date check below
		if !plistValuesStrictlyEqual(actual[k], restoreTriggerWitness(t, v)) {
			t.Fatalf("%s: compiler %#v != native witness %#v", k, actual[k], v)
		}
	}
}
func TestNativeRemainingTriggerFamilies(t *testing.T) {
	if len(schema.TriggerFamilies) != 28 {
		t.Fatalf("named families: %d", len(schema.TriggerFamilies))
	}
	migrated, diags, err := migrate.MigrateSourceWithDiagnostics(remainingTriggerLegacy)
	if err != nil || len(diags) != 0 {
		t.Fatalf("migration %v %v", err, diags)
	}
	p := syntax.NewParser(source.NewFile(source.DocumentID("remaining"), "remaining", 1, migrated))
	formatted := syntax.Format(p.ParseProgram())
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	v2 := p15MetadataNative(t, "remaining", formatted)
	ids := []string{"WFAlarmTrigger", "WFArriveLocationTrigger", "WFLeaveLocationTrigger", "WFEmailTrigger", "WFMessageTrigger", "WFNFCTrigger", "WFUserFocusActivityTrigger", "WFSoundRecognitionTrigger", "WFTimeOfDayTrigger", "WFWalletTransactionTrigger", "WFWorkoutTrigger", "WFFileTrigger", "WFFolderTrigger", "WFDiskMountTrigger"}
	rows, ok := v2["WFWorkflowTriggers"].([]any)
	if !ok || len(rows) != len(ids) {
		t.Fatalf("wrong rows: %#v", v2["WFWorkflowTriggers"])
	}
	byID := map[string]map[string]any{}
	seen := map[string]bool{}
	for i, r := range rows {
		row := r.(map[string]any)
		id := row["WFTriggerIdentifier"].(string)
		if id != ids[i] {
			t.Fatalf("%d: %s != %s", i, id, ids[i])
		}
		u := row["WFTriggerUUID"].(string)
		if u == "" || seen[u] {
			t.Fatalf("invalid UUID %s", u)
		}
		seen[u] = true
		params := row["WFTriggerSerializedParameters"].(map[string]any)
		byID[id] = params
		ver := row["WFTriggerMinimumClientVersion"]
		if id == "WFLeaveLocationTrigger" || id == "WFTimeOfDayTrigger" {
			if ver != "5114" {
				t.Fatalf("missing date-components version for %s: %v", id, ver)
			}
		} else if ver != nil {
			t.Fatalf("unexpected min version for %s", id)
		}
	}
	for _, tc := range []struct{ file, id, key string }{
		{"parameter-witness.json", "WFAlarmTrigger", "WFAlarms"},
		{"parameter-witness.json", "WFNFCTrigger", "WFNFCTag"},
		{"parameter-witness.json", "WFUserFocusActivityTrigger", "WFFocusMode"},
		{"parameter-witness.json", "WFSoundRecognitionTrigger", "WFSounds"},
		{"parameter-witness.json", "WFTimeOfDayTrigger", "WFTimeComponents"},
		{"parameter-witness.json", "WFWalletTransactionTrigger", "WFWalletCards"},
		{"parameter-witness.json", "WFWalletTransactionTrigger", "WFWalletMerchantTypes"},
		{"parameter-witness.json", "WFWalletTransactionTrigger", "WFWalletMerchants"},
		{"location-contact-witness.json", "WFEmailTrigger", "WFEmailSender"},
		{"location-contact-witness.json", "WFMessageTrigger", "WFMessageSender"},
		{"extra-witness.json", "WFEmailTrigger", "WFEmailAccount"},
		{"extra-witness.json", "WFArriveLocationTrigger", "WFArriveLocation"},
		{"location-contact-witness.json", "WFLeaveLocationTrigger", "WFLeaveStartTimeComponents"},
	} {
		assertTriggerSubset(t, byID[tc.id], nativeWitnessInput(t, tc.file, tc.id, tc.key))
	}
	wantTypes := []any{map[string]any{"activityType": int64(13)}, map[string]any{"activityType": int64(37)}}
	if !plistValuesStrictlyEqual(byID["WFWorkoutTrigger"]["WFWorkoutTypes"], wantTypes) {
		t.Fatal("workout picker shape")
	}
	for _, id := range []string{"WFArriveLocationTrigger", "WFLeaveLocationTrigger"} {
		k := "WFArriveLocation"
		if id == "WFLeaveLocationTrigger" {
			k = "WFLeaveLocation"
		}
		v := byID[id][k].(map[string]any)
		coord := v["placemark"].(map[string]any)["location"].(map[string]any)
		if v["locationName"] != "Synthetic" || coord["latitude"] != float64(0) || coord["longitude"] != float64(0) || !plistValuesStrictlyEqual(coord["timestamp"], time.Unix(0, 0).UTC()) {
			t.Fatalf("location codec %s %#v", id, v)
		}
	}
	for _, id := range []string{"WFFileTrigger", "WFFolderTrigger", "WFDiskMountTrigger"} {
		if len(byID[id]) != 0 {
			t.Fatal("fabricated portable resource binding", id)
		}
	}
	dir := t.TempDir()
	src, out := filepath.Join(dir, "remaining.cherri"), filepath.Join(dir, "remaining.shortcut")
	if err := os.WriteFile(src, []byte(remainingTriggerLegacy), 0600); err != nil {
		t.Fatal(err)
	}
	a, b, err := p15RunCLI(t, p15AcceptanceCLI(t), dir, nil, "compile", src, "--mode=legacy", "--skip-sign", "--output="+out)
	if err != nil {
		t.Fatalf("Legacy compile %v %s %s", err, a, b)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := decodeShortcutRawMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	lrows := legacy["WFWorkflowTriggers"].([]any)
	if len(lrows) != len(rows) {
		t.Fatal("legacy row count")
	}
	for i, r := range lrows {
		a := r.(map[string]any)
		b := rows[i].(map[string]any)
		if a["WFTriggerIdentifier"] != b["WFTriggerIdentifier"] || a["WFTriggerMinimumClientVersion"] != b["WFTriggerMinimumClientVersion"] || !plistValuesStrictlyEqual(a["WFTriggerSerializedParameters"], b["WFTriggerSerializedParameters"]) {
			t.Fatalf("legacy/v2 discrepancy %d", i)
		}
	}
	p15NativeImportRoundTrip(t, "remaining-14-exact-native", v2, plist.XMLFormat, plist.BinaryFormat)
	// Optional explicitly requested delivery of a synthetic compiler output
	// for the native Apple validator; never uses user-provided shortcut data.
	if path := os.Getenv("CHERRI_TRIGGER_NATIVE_WITNESS_OUTPUT"); path != "" {
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNativeRemainingTriggerNegative(t *testing.T) {
	for i, c := range []string{
		`trigger arrive(location: {name:"X",latitude:91,longitude:0})`,
		`trigger leave(location: {name:"X",latitude:0,longitude:0}, start:"08:30")`,
		`trigger timeOfDay(event:.time,time:"25:00")`,
		`trigger timeOfDay(event:.sunset,time:"08:30")`,
		`trigger timeOfDay(event:.time,time:"08:30",recurrence:{frequency:99,interval:1})`,
		`trigger email()`, `trigger message(senders:["invalid"])`,
		`trigger wallet()`, `trigger wallet(all:true,merchantTypes:[1])`,
		`trigger nfc(tag:{identifier:"",name:"Synthetic"})`,
		`trigger focus(event:.both)`, `trigger soundRecognition(sounds:[])`,
		`trigger alarm(alarms:{alarmID:"not-uuid",cachedDescription:"X",isSleepAlarm:false})`,
		`trigger workout(types:[0])`,
		`trigger diskMount(configureOnDevice:false)`,
		`trigger file(configureOnDevice:true,path:"/tmp/X")`,
		`trigger notification(apps:["com.example.app"],title:makeText("X"))`,
		`trigger arrive(location:{name:"X",latitude:0,latitude:1,longitude:0})`,
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			src := "shortcut \"Bad\" {\n" + c + "\n}\nquicklook(\"x\")"
			if err := compileMetaSourceExpectingError(t, "bad-remaining", src); err == nil {
				t.Fatal("accepted invalid trigger", c)
			}
		})
	}
	for _, c := range []string{`#trigger arrive {"location":{"name":"X","latitude":0,"latitude":1,"longitude":0}}`, `#trigger wallet {"all":null}`, `#trigger file {"configureOnDevice":true,"path":"/tmp/x"}`} {
		if _, d, e := migrate.MigrateSourceWithDiagnostics(c + "\ntext(\"x\")"); e == nil || len(d) == 0 {
			t.Fatal("invalid migration accepted", c)
		}
	}
	for _, c := range []string{`trigger wallet(all: true)`, `trigger file(configureOnDevice: true)`, `trigger folder(configureOnDevice: true)`, `trigger diskMount(configureOnDevice: true)`} {
		p := syntax.NewParser(source.NewFile(source.DocumentID("valid"), "valid", 1, "shortcut \"Valid\" {\n"+c+"\n}\nquicklook(\"x\")"))
		f := syntax.Format(p.ParseProgram())
		if len(p.Errors()) != 0 || !strings.Contains(f, "true") {
			t.Fatalf("formatter lost boolean: %s %v", f, p.Errors())
		}
		s := compileMetaSourceToSession(t, "valid", f)
		s.Close()
	}
}
