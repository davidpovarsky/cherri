package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

func TestNativeTriggerNaturalMetadataValidation(t *testing.T) {
	var cases = []struct{ family, arguments string }{
		{"app", `{"apps":{"bundleIdentifier":"com.example.app","name":true}}`},
		{"app", `{"apps":{"bundleIdentifier":"com.example.app","teamIdentifier":42}}`},
		{"app", `{"apps":{"bundleIdentifier":"com.example.app","unknown":"Synthetic"}}`},
		{"app", `{"apps":{"name":"Synthetic"}}`},
		{"app", `{"apps":["com.example.app",{"bundleIdentifier":"com.example.app","name":"Same app"}]}`},
		{"timeOfDay", `{"time":"08:30","recurrence":{"frequency":3,"interval":1,"calendar":{"timezone":"UTC","current":1}}}`},
		{"timeOfDay", `{"time":"08:30","recurrence":{"frequency":3,"interval":1,"calendar":{"timezone":"UTC","localeCurrent":"yes"}}}`},
		{"timeOfDay", `{"time":"08:30","recurrence":{"frequency":3,"interval":1,"calendar":{"timezone":"UTC","localePreferences":{"languages":"en-US"}}}}`},
		{"timeOfDay", `{"time":"08:30","recurrence":{"frequency":3,"interval":1,"calendar":{"timezone":"UTC","localePreferences":{"languages":[1]}}}}`},
		{"timeOfDay", `{"time":"08:30","recurrence":{"frequency":3,"interval":1,"calendar":{"timezone":"UTC","localePreferences":{"unknown":true}}}}`},
	}
	for index, test := range cases {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			if _, err := schema.DecodeNativeTriggerArguments(test.family, test.arguments); err == nil {
				t.Fatal("untyped or unknown native metadata was accepted as natural source")
			}
		})
	}
}

func TestNativeTriggerNaturalEnrichedMetadataEdits(t *testing.T) {
	var original, _ = nativeTriggerNaturalFixture(t)
	var raw, readErr = os.ReadFile("docs/apple-runtime/triggers-27/parameter-witness.json")
	if readErr != nil {
		t.Fatal(readErr)
	}
	var report struct {
		Rows []struct {
			ID         string         `json:"id"`
			Serialized map[string]any `json:"serialized"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{15, 17} {
		var witness = report.Rows[index]
		var row = restoreNaturalTriggerWitness(t, witness.Serialized).(map[string]any)
		var sourceRoot = deepClonePlistMap(original.RawRoot)
		sourceRoot["WFWorkflowTriggers"] = []any{row}
		var native, encodeErr = plist.Marshal(sourceRoot, plist.BinaryFormat)
		if encodeErr != nil {
			t.Fatal(encodeErr)
		}
		var doc, decodeErr = DecodeNativeShortcutDocument(native)
		if decodeErr != nil {
			t.Fatal(decodeErr)
		}
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy=%v", witness.ID, legacy), func(t *testing.T) {
				var plan, planErr = PlanHybridImport(doc)
				if planErr != nil {
					t.Fatal(planErr)
				}
				var source, renderErr = RenderAndVerifyHybrid(doc, plan, legacy)
				if renderErr != nil {
					t.Fatal(renderErr)
				}
				var expected = deepClonePlistMap(doc.RawRoot)
				var parameters = naturalTriggerRows(t, expected)[0].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any)
				var before, after string
				if witness.ID == "WFNotificationTrigger" {
					for _, field := range []string{"bundleIdentifier", "name", "teamIdentifier"} {
						if !strings.Contains(source, field) {
							t.Fatalf("native app metadata missing natural field %s", field)
						}
					}
					before, after = "Notebook Hebrew", "Edited Native App"
					parameters["SelectedApps"].(map[string]any)["Name"] = after
				} else {
					for _, field := range []string{"current", "localeCurrent", "localePreferences", "languages"} {
						if !strings.Contains(source, field) {
							t.Fatalf("native calendar metadata missing natural field %s", field)
						}
					}
					before, after = "en-FR", "he-IL"
					var recurrence = parameters["WFRecurrence"].(map[string]any)
					recurrence["calendar"] = bytes.ReplaceAll(recurrence["calendar"].([]byte), []byte(before), []byte(after))
				}
				var edited = strings.Replace(source, before, after, 1)
				if edited == source {
					t.Fatal("missing natural metadata edit target")
				}
				var actual, compileErr = compileHybridSource(edited, legacy)
				if compileErr != nil {
					t.Fatal(compileErr)
				}
				if !plistValuesStrictlyEqual(expected, actual) {
					t.Fatal("native metadata edit was overwritten or changed unrelated wire values")
				}
			})
		}
	}
}
