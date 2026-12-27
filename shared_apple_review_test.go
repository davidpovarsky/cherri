package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

// These checks use the macOS 27 ToolKit, built-in definitions and parameter
// encodings independently of the two compilers' shared declaration tables.
func checkAppleReview(t *testing.T, official string, categories map[string]string) {
	var registry struct {
		Tools []struct {
			Identifier  string
			OutputTypes []string
			Parameters  []struct {
				Key  string
				Type struct{ Cases []struct{ ID, Title string } }
			}
		}
	}
	data, err := os.ReadFile("docs/apple-runtime/macos-27/toolkit-registry.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &registry); err != nil {
		t.Fatal(err)
	}
	choices := map[string]map[string]map[string]string{}
	outputs := map[string][]string{}
	for _, r := range registry.Tools {
		outputs[r.Identifier] = r.OutputTypes
		fields := map[string]map[string]string{}
		for _, p := range r.Parameters {
			fields[p.Key] = map[string]string{}
			for _, v := range p.Type.Cases {
				fields[p.Key][v.Title] = v.ID
			}
		}
		choices[r.Identifier] = fields
	}
	for id, want := range map[string]string{"com.apple.Notes.ICNotesFolderIntent": "com.apple.Notes.IntentNotesFolder", "com.apple.weather.WeatherIntent": "string", "com.apple.reminders.TTRCreateListAppIntent": "com.apple.reminders.ListEntity"} {
		if !reflect.DeepEqual(outputs[id], []string{want}) {
			t.Errorf("%s result = %v", id, outputs[id])
		}
	}
	ids := map[string]string{}
	for _, entry := range apple27Actions {
		n, _, _ := strings.Cut(entry.source, "(")
		ids[n] = entry.identifier
	}
	header := func(name string) string {
		if cat := categories[name]; cat != "" && cat != "basic" {
			return "#include 'actions/" + cat + "'\n"
		}
		return ""
	}
	for _, name := range []string{"openBook", "playAudiobook"} {
		result := compileForMobileMode("shortcut \"Books\" {}\n"+name+"(target: ShortcutInput)\n", "Books", "v2", false)
		if !result.OK {
			t.Fatalf("V2 target-only %s: %s", name, result.Error)
		}
		d, _ := base64.StdEncoding.DecodeString(result.PlistBase64)
		var w map[string]any
		if _, err := plist.Unmarshal(d, &w); err != nil {
			t.Fatal(err)
		}
		row := w["WFWorkflowActions"].([]any)[0].(map[string]any)
		params := row["WFWorkflowActionParameters"].(map[string]any)
		assertAppleKeys(t, params, "AppIntentDescriptor UUID target mode")
		if params["mode"] != "specific" {
			t.Errorf("V2 %s: wrong mode %v", name, params)
		}
	}
	for _, compiler := range []string{"legacy", "official"} {
		t.Run(compiler, func(t *testing.T) {
			compile := func(source string) ([]byte, error) {
				if compiler == "official" {
					return compileOfficial(official, filepath.Join(t.TempDir(), "check.cherri"), source)
				}
				r := compileForMobileMode(source, "AppleReview", "legacy", false)
				if !r.OK {
					return nil, fmt.Errorf("%s", r.Error)
				}
				return base64.StdEncoding.DecodeString(r.PlistBase64)
			}
			for _, source := range []string{
				`deletePhotos(nil)`, `sendMessage(nil, "hello", false)`, `sendMessage(ShortcutInput, nil, false)`, `sendMessage(nil, nil, false)`,
				`openBook()`, `openBook(nil, "specific")`, `openBook(ShortcutInput, nil)`, `playAudiobook()`, `playAudiobook(nil, "specific")`,
				`searchShortcuts("A")`, `searchShortcuts("A", nil)`,
				`encodeVideo(ShortcutInput, nil, nil, false, 0)`, `encodeVideo(ShortcutInput, nil, "Custom")`,
				`encodeVideo(ShortcutInput, nil, "2X", false, 0.5)`,
				`findMessage("not a predicate")`, `findMessage("Library", ShortcutInput)`, `findMessage("Library", {"compound":"bad","subject":"x"})`,
				`findConversation("Library",nil,"body")`, `getAlarms("Library", nil, "hours", "Ascending", 0)`,
				`getUpcomingEvents(2, "Specified Day")`, `setBackgroundSoundsTimer("duration", 15)`, `setBackgroundSoundsTimer("endInterval", nil, "tomorrow")`,
				`deleteMessages(nil, ShortcutInput)`, `deleteConversations(nil)`, `sendTapback(ShortcutInput, nil)`,
				`sendTapback(ShortcutInput, ShortcutInput, ShortcutInput)`, `deleteMessages(ShortcutInput)`, `deleteConversations(ShortcutInput)`,
				`editRemindersList(ShortcutInput, "color", nil, nil, ShortcutInput)`, `openMessagesInbox("8")`,
				`setConversationRead(ShortcutInput, "mark", false, false)`, `searchMessages("sample")`, `printDocuments(ShortcutInput, ShortcutInput)`,
			} {
				name, _, _ := strings.Cut(source, "(")
				if _, err := compile(header(name) + source + "\n"); err == nil || strings.Contains(strings.ToLower(err.Error()), "panic:") {
					t.Errorf("expected diagnostic for %s, got %v", source, err)
				}
			}
			for _, tc := range appleReviewExamples() {
				name, _, _ := strings.Cut(tc.source, "(")
				t.Run(name, func(t *testing.T) {
					inspect := func(data []byte) {
						t.Helper()
						var w map[string]any
						if _, err := plist.Unmarshal(data, &w); err != nil {
							t.Fatal(err)
						}
						rows, _ := w["WFWorkflowActions"].([]any)
						if len(rows) != 1 {
							t.Fatalf("%s: got %d actions", tc.source, len(rows))
						}
						row := rows[0].(map[string]any)
						if row["WFWorkflowActionIdentifier"] != ids[name] {
							t.Fatalf("wrong identifier for %s: %s", name, row["WFWorkflowActionIdentifier"])
						}
						params := row["WFWorkflowActionParameters"].(map[string]any)
						assertAppleKeys(t, params, tc.keys)
						for path, want := range tc.values {
							var got any = params
							for _, k := range strings.Split(path, ".") {
								obj, _ := got.(map[string]any)
								got = obj[k]
							}
							if !reflect.DeepEqual(got, want) {
								t.Errorf("%s: %s=%#v (%T), want %#v (%T)", tc.source, path, got, got, want, want)
							}
						}
						if tc.compound != "" {
							id := ids[name]
							if got, want := params["WFCompoundType"], choices[id]["WFCompoundType"][tc.compound]; want == "" || got != want {
								t.Errorf("%s %s = %v, want %q", id, tc.compound, got, want)
							}
							for k := range params {
								if k != "AppIntentDescriptor" && choices[id][k] == nil {
									t.Errorf("unknown %s key %s", id, k)
								}
							}
							filter := params["WFContentItemFilter"].(map[string]any)
							preds := filter["Value"].(map[string]any)["WFActionParameterFilterTemplates"].([]any)
							if len(preds) != 2 {
								t.Errorf("lost predicate: %v", preds)
							}
						}
					}
					data, err := compile(header(name) + tc.source + "\n")
					if err != nil {
						t.Fatalf("%s: %v", tc.source, err)
					}
					inspect(data)
					if !tc.roundTrip {
						return
					}
					var source string
					if compiler == "legacy" {
						r := decompileForMobile(data, "AppleReview")
						if !r.OK {
							t.Fatal(r.Error)
						}
						source = r.Source
					} else {
						dir := t.TempDir()
						input := filepath.Join(dir, "input.shortcut")
						output := filepath.Join(dir, "out.cherri")
						if err := os.WriteFile(input, data, 0600); err != nil {
							t.Fatal(err)
						}
						cmd := exec.Command(official, "--import="+filepath.ToSlash(input), "--output="+filepath.ToSlash(output), "--no-ansi", "--no-toolkit")
						cmd.Dir = dir
						if msg, err := cmd.CombinedOutput(); err != nil {
							t.Fatalf("%s: %v %s", tc.source, err, msg)
						}
						code, err := os.ReadFile(output)
						if err != nil {
							t.Fatal(err)
						}
						source = string(code)
					}
					if !strings.Contains(source, name+"(") {
						t.Fatalf("missing typed call in %s", source)
					}
					rebuilt, err := compile(source)
					if err != nil {
						t.Fatalf("import %s: %v", source, err)
					}
					inspect(rebuilt)
				})
			}
		})
	}
}

type appleReviewCase struct {
	source, keys string
	values       map[string]any
	roundTrip    bool
	compound     string
}

func appleReviewExamples() []appleReviewCase {
	cases := []appleReviewCase{
		{source: `findMessage("Library",{"WFSerializationType":"WFContentPredicateTableTemplate","WFCompoundType":"0","Value":{"WFActionParameterFilterPrefix":1,"WFActionParameterFilterTemplates":[{"Property":"subject"},{"Property":"body"}]}})`, keys: "AppIntentDescriptor WFContentItemInputParameter WFContentItemFilter WFCompoundType", values: map[string]any{"WFContentItemFilter.WFSerializationType": "WFContentPredicateTableTemplate", "WFContentItemFilter.WFCompoundType": "0"}, compound: "Any"},
		{source: `encodeVideo(ShortcutInput, "Passthrough", nil, false, "2X")`, keys: "WFMedia WFMediaSize WFMediaSpeed WFMediaPreserveTransparency", values: map[string]any{"WFMediaSpeed": "2X", "WFMediaPreserveTransparency": false}},
		{source: `encodeVideo(ShortcutInput, nil, nil, false, 0.5)`, keys: "WFMedia WFMediaSpeed WFMediaCustomSpeed WFMediaPreserveTransparency", values: map[string]any{"WFMediaSpeed": "Custom", "WFMediaCustomSpeed": 0.5}},
		{source: `makeGIF(ShortcutInput,nil,2)`, keys: "WFInput WFMakeGIFActionLoopEnabled WFMakeGIFActionLoopCount WFMakeGIFActionAutoSize", values: map[string]any{"WFMakeGIFActionLoopEnabled": false, "WFMakeGIFActionAutoSize": true}},
		{source: `makeGIF(ShortcutInput,nil,nil,"100","200")`, keys: "WFInput WFMakeGIFActionLoopEnabled WFMakeGIFActionAutoSize WFMakeGIFActionManualSizeWidth WFMakeGIFActionManualSizeHeight", values: map[string]any{"WFMakeGIFActionLoopEnabled": true, "WFMakeGIFActionAutoSize": false}},
		{source: `measurement("2","V Electric Resistance","ohm")`, keys: "WFMeasurementUnitType WFMeasurementUnit", values: map[string]any{"WFMeasurementUnitType": "Electric Resistance", "WFMeasurementUnit.Value.Unit": "ohm", "WFMeasurementUnit.WFSerializationType": "WFQuantityFieldValue"}},
		{source: `convertMeasurement(ShortcutInput,"V Electric Resistance","ohm")`, keys: "WFInput WFMeasurementUnitType WFMeasurementUnit", values: map[string]any{"WFMeasurementUnitType": "Electric Resistance", "WFMeasurementUnit.WFNSUnitType": "Electric Resistance", "WFMeasurementUnit.WFNSUnitSymbol": "ohm"}},
		{source: `createRemindersList("Tasks",nil,ShortcutInput)`, keys: "AppIntentDescriptor UUID name group", roundTrip: true},
		{source: `addReminder("Task",nil,nil,nil,nil,nil,nil,nil,"High")`, keys: "WFCalendarItemTitle WFPriority", values: map[string]any{"WFPriority": "High"}, roundTrip: true},
		{source: `openWeatherCondition(ShortcutInput,"humidity",nil,ShortcutInput)`, keys: "AppIntentDescriptor location specificCondition date", roundTrip: true},
		{source: `sendMessage(ShortcutInput,"Hello",nil,"prefix")`, keys: "WFSendMessageActionRecipients WFSendMessageContent WFSendMessagePrefix", roundTrip: true},
	}
	for _, name := range []string{"openBook", "playAudiobook"} {
		cases = append(cases, appleReviewCase{source: name + "(ShortcutInput)", keys: "AppIntentDescriptor UUID target mode", values: map[string]any{"mode": "specific"}}, appleReviewCase{source: name + `(nil,"mostRecent")`, keys: "AppIntentDescriptor UUID mode", values: map[string]any{"mode": "mostRecent"}})
	}
	for _, v := range []string{"nil", "true", "false"} {
		contact := appleReviewCase{source: `newContact("A","B","555","test@example.invalid","C","D",` + v + `,ShortcutInput)`, keys: "WFContactFirstName WFContactLastName WFContactPhoneNumbers WFContactEmails WFContactCompany WFContactNotes WFContactPhoto", roundTrip: true}
		if v != "nil" {
			contact.keys += " ShowWhenRun"
			contact.values = map[string]any{"ShowWhenRun": v == "true"}
			cases = append(cases, appleReviewCase{source: `addReminder("Task",` + v + ")", keys: "WFCalendarItemTitle WFAlertEnabled", values: map[string]any{"WFAlertEnabled": map[string]string{"true": "Alert", "false": "No Alert"}[v]}, roundTrip: true})
		}
		cases = append(cases, contact)
	}
	for _, x := range []struct{ name, sort, filter string }{{"findMessage", "date", `"subject":"A","body":"B"`}, {"findConversation", "displayName", `"displayName":"A","dateLastActive":"B"`}, {"getAlarms", "hours", `"hours":7,"label":"B"`}} {
		for _, mode := range []string{"All", "Any"} {
			cases = append(cases, appleReviewCase{source: fmt.Sprintf(`%s("Library",{"compound":"%s",%s},"%s","Ascending",2)`, x.name, mode, x.filter, x.sort), keys: "AppIntentDescriptor WFContentItemInputParameter WFContentItemFilter WFCompoundType WFContentItemSortProperty WFContentItemSortOrder WFContentItemLimitEnabled WFContentItemLimitNumber", values: map[string]any{"WFContentItemInputParameter": "Library", "WFContentItemLimitEnabled": true, "WFContentItemLimitNumber": uint64(2), "WFContentItemSortProperty": x.sort, "WFContentItemSortOrder": "Ascending"}, compound: mode})
		}
	}
	return cases
}
