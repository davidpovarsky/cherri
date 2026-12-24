package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

// sharedTriggerSources has a source for every trigger family, so a family added without one fails the test.
var sharedTriggerSources = map[string][]string{
	"airplaneMode":     {`airplaneMode {"event":"off"}`, `airplaneMode on`},
	"alarm":            {`alarm {"event":"stopped","alarms":{"alarmID":"10000000-0000-4000-8000-000000000001","cachedDescription":"Synthetic","isSleepAlarm":false}}`},
	"app":              {`app {"event":"opened","apps":"com.example.notebook"}`, `app {"event":"closed","apps":["com.apple.mobilenotes","com.example.notebook"]}`},
	"arrive":           {`arrive {"location":{"name":"Synthetic","latitude":32.1,"longitude":34.8,"timestamp":"2026-11-30T12:34:56Z"}}`},
	"battery":          {`battery 50`, `battery >50`, `battery <20`, `battery {"level":65,"comparison":"rises_above"}`},
	"bluetooth":        {`bluetooth connect`, `bluetooth {"event":"both","devices":["10000000-0000-4000-8000-000000000001"]}`},
	"carPlay":          {`carPlay {"event":"disconnect"}`, `carplay connect`, `carPlay both`},
	"charging":         {`charging connect`, `charger disconnect`, `charging {"event":"both"}`},
	"diskMount":        {`diskMount {"configureOnDevice":true}`},
	"display":          {`display connect`, `display {"event":"both"}`},
	"duo":              {`duo open`, `duo closed`, `duo either`, `duo {"event":"both"}`},
	"email":            {`email {"senders":["test@example.invalid"],"subject":"Synthetic","accounts":{"accountIdentifier":"synthetic","cachedDescription":"Synthetic"}}`},
	"file":             {`file {"configureOnDevice":true}`},
	"focus":            {`focus {"event":"both","mode":{"identifier":"synthetic-test","name":"Synthetic"}}`},
	"folder":           {`folder {"configureOnDevice":true}`},
	"keyboard":         {`keyboard {"event":"both"}`, `keyboard connect`},
	"leave":            {`leave {"location":{"name":"Synthetic","latitude":1,"longitude":2,"timestamp":"2026-11-30T12:34:56Z"},"start":"08:30","end":"17:00"}`},
	"lowPowerMode":     {`lowPowerMode {"event":"both"}`, `lowPowerMode off`},
	"message":          {`message {"conditions":{"match":"all","rows":[{"field":"sender","value":["+12025550100"]},{"field":"message","value":"Synthetic"}]}}`},
	"nfc":              {`nfc {"tag":{"identifier":"synthetic-test","name":"Synthetic"}}`},
	"notification":     {`notification {"apps":["com.example.notebook"],"conditions":{"match":"all","rows":[{"field":"title","value":"Synthetic"}]}}`},
	"screenshot":       {`screenshot photos, files`, `screenshot {"locations":["clipboard"]}`},
	"sleep":            {`sleep {"event":"wake_up"}`},
	"soundRecognition": {`soundRecognition {"sounds":["dog","doorbell"]}`},
	"stageManager":     {`stageManager on`, `stageManager {"event":"both"}`},
	"timeOfDay":        {`timeOfDay {"event":"time","time":"08:30","recurrence":{"frequency":3,"interval":1}}`, `timeOfDay {"event":"sunrise"}`, `timeOfDay {"platform":"macos","time":"08:30"}`},
	"wallet":           {`wallet {"cards":{"passUniqueID":"synthetic","cachedDescription":"Synthetic"},"merchantTypes":[1]}`, `wallet {"all":true}`},
	"wifi":             {`wifi joined`, `wifi {"event":"joined","networks":["Synthetic A"],"runAfterInterruption":true,"uuid":"10000000-0000-4000-8000-000000000009"}`},
	"workout":          {`workout {"event":"both","types":[13,37]}`},
}

// TestSharedCompilerTriggerParity compiles every trigger, with its input, with both compilers and compares what is written.
func TestSharedCompilerTriggerParity(t *testing.T) {
	for family := range sharedTriggerSources {
		if schema.TriggerFamilies[family] == "" {
			t.Errorf("%s is not a trigger", family)
		}
	}

	var sources []string
	for family := range schema.TriggerFamilies {
		var examples = sharedTriggerSources[family]
		if len(examples) == 0 {
			t.Errorf("%s has no source to compare", family)
		}
		var body = "show(\"Synthetic\")\n"
		if name := schema.NativeTriggerSpecs[family].InputName; name != "" {
			body += "setClipboard(" + name + ")\nshow(\"Input: {" + name + "}\")\n"
		}
		for _, example := range examples {
			sources = append(sources, "#include 'actions/sharing'\n#trigger "+example+"\n"+body)
		}
	}
	// The official compiler's own test of its triggers has to compile here too.
	if officialTest, err := os.ReadFile(filepath.Join(sharedCompilerModule, "tests", "automations.cherri")); err != nil {
		t.Error(err)
	} else {
		sources = append(sources, string(officialTest))
	}

	var official = buildOfficialCompiler(t)
	for _, source := range sources {
		var response = compileForMobileMode(source, "Parity", "legacy", false)
		if !response.OK {
			t.Errorf("this compiler fails: %s\n%s", response.Error, source)
			continue
		}
		var data, _ = base64.StdEncoding.DecodeString(response.PlistBase64)
		var expected = sharedParityActions(t, data)
		if len(expected.(map[string]any)["triggers"].([]any)) != strings.Count(source, "#trigger ") {
			t.Errorf("this compiler does not write every trigger\n%s", source)
		}

		var written, err = compileOfficial(official, filepath.Join(t.TempDir(), "parity.cherri"), source)
		if err != nil {
			t.Errorf("the official compiler fails: %v\n%s", err, source)
			continue
		}
		if actual := sharedParityActions(t, written); !reflect.DeepEqual(expected, actual) {
			t.Errorf("written differently: %s\n%s", sharedParityDifference("", expected, actual), source)
		}

		// The readable syntax goes through its own translation of the triggers.
		var v2, diagnostics, migrateErr = migrate.MigrateSourceWithDiagnostics(source)
		if migrateErr != nil {
			t.Errorf("V2 migration fails: %v %v\n%s", migrateErr, diagnostics, source)
			continue
		}
		if response = compileForMobileMode(v2, "Parity", "v2", false); !response.OK {
			t.Errorf("V2 fails: %s\n%s", response.Error, v2)
			continue
		}
		data, _ = base64.StdEncoding.DecodeString(response.PlistBase64)
		var v2Triggers = sharedParityTriggers(sharedParityActions(t, data))
		if triggers := sharedParityTriggers(expected); !reflect.DeepEqual(triggers, v2Triggers) {
			t.Errorf("V2 differs: %s\n%s", sharedParityDifference("", triggers, v2Triggers), source)
		}
	}
}

// sharedParityTriggers returns the triggers without their generated UUIDs, which are numbered with those of the actions.
func sharedParityTriggers(stored any) []any {
	var triggers, _ = stored.(map[string]any)["triggers"].([]any)
	for _, trigger := range triggers {
		delete(trigger.(map[string]any), "WFTriggerUUID")
	}
	return triggers
}
