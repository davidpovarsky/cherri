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
				`embedFile(nil)`, `rawAction(nil)`, `getFileFromFolder(nil, Ask)`, `labelFile(Ask, nil)`, `splitApps(nil, Ask)`,
				`editEvent(nil, Ask)`, `editReminder(nil, Ask)`,
				`openBook(Ask, "mostRecent")`, `playAudiobook(Ask, "mostRecent")`, `getAlarms("Library", Ask)`,
				`openBook()`, `openBook(nil, "specific")`, `openBook(ShortcutInput, nil)`, `playAudiobook()`, `playAudiobook(nil, "specific")`,
				`searchShortcuts()`, `searchShortcuts(nil, ShortcutInput)`,
				`encodeVideo(ShortcutInput, nil, nil, false, 0)`, `encodeVideo(ShortcutInput, nil, "Custom")`,
				`encodeVideo(ShortcutInput, nil, "2X", false, 0.5)`,
				`findMessage("not a predicate", {"body":"test"})`, `findConversation("bad", nil, "displayName")`, `findMessage("Library", ShortcutInput)`, `findMessage("Library", {"compound":"bad","subject":"x"})`,
				`findConversation("Library",nil,"body")`, `getAlarms("Library", nil, "hours", "Ascending", 0)`,
				`getUpcomingEvents("two", "Specified Day")`, `setBackgroundSoundsTimer("duration", 15)`, `setBackgroundSoundsTimer("endInterval", nil, "tomorrow")`,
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
			t.Run("dynamic alarm filter", func(t *testing.T) {
				source := header("getAlarms") + `@dynVar = {"k":"v"}
getAlarms("Library", @dynVar)
`
				if _, err := compile(source); err == nil || !strings.Contains(err.Error(), "compile-time dictionary or array") {
					t.Errorf("expected finder predicate diagnostic, got %v", err)
				}
			})
			t.Run("omitted native fields", func(t *testing.T) {
				data, err := compile(header("runSelf") + "runSelf(nil)\ngetListItem(list(\"a\"), nil)\noutput(nil)\n")
				if err != nil {
					t.Fatal(err)
				}
				var w map[string]any
				if _, err := plist.Unmarshal(data, &w); err != nil {
					t.Fatal(err)
				}
				rows := w["WFWorkflowActions"].([]any)
				if len(rows) != 4 {
					t.Fatal(rows)
				}
				params := func(i int, action string) map[string]any {
					row := rows[i].(map[string]any)
					if row["WFWorkflowActionIdentifier"] != "is.workflow.actions."+action {
						t.Fatal(row)
					}
					p, _ := row["WFWorkflowActionParameters"].(map[string]any)
					return p
				}
				self := params(0, "runworkflow")
				if _, ok := self["WFInput"]; ok || self["WFWorkflow"].(map[string]any)["isSelf"] != true {
					t.Fatal(self)
				}
				list := params(1, "list")
				read := params(2, "getitemfromlist")
				assertAppleKeys(t, read, "WFInput WFItemSpecifier")
				ref := read["WFInput"].(map[string]any)["Value"].(map[string]any)
				if read["WFItemSpecifier"] != "Item At Index" || list["UUID"] == nil || ref["OutputUUID"] != list["UUID"] {
					t.Fatal(list, read)
				}
				if out := params(3, "output"); len(out) != 0 {
					t.Fatal(out)
				}
			})
			// A query must produce exactly the same Library predicate as its
			// explicit form, including its provider-specific compound setting.
			for _, tc := range []struct{ name, property, query string }{
				{"findMessage", "body", "Cherri"}, {"findMessage", "body", "not a predicate"},
				{"findConversation", "displayName", "Cherri"},
			} {
				t.Run(tc.name+" query", func(t *testing.T) {
					decode := func(call string) map[string]any {
						data, err := compile(header(tc.name) + tc.name + call + "\n")
						if err != nil {
							t.Fatal(err)
						}
						var w map[string]any
						if _, err := plist.Unmarshal(data, &w); err != nil {
							t.Fatal(err)
						}
						rows := w["WFWorkflowActions"].([]any)
						if len(rows) != 1 {
							t.Fatal(rows)
						}
						row := rows[0].(map[string]any)
						if row["WFWorkflowActionIdentifier"] != ids[tc.name] {
							t.Fatal(row)
						}
						return row["WFWorkflowActionParameters"].(map[string]any)
					}
					plain := decode(fmt.Sprintf("(%q)", tc.query))
					explicit := decode(fmt.Sprintf(`("Library", {%q:%q})`, tc.property, tc.query))
					if !reflect.DeepEqual(plain, explicit) {
						t.Fatalf("query %v differs from explicit %v", plain, explicit)
					}
					assertAppleKeys(t, plain, "AppIntentDescriptor WFContentItemInputParameter WFContentItemFilter WFCompoundType")
					if plain["WFContentItemInputParameter"] != "Library" || plain["WFCompoundType"] != "1" {
						t.Fatal(plain)
					}
					predicates := plain["WFContentItemFilter"].(map[string]any)["Value"].(map[string]any)["WFActionParameterFilterTemplates"].([]any)
					if len(predicates) != 1 {
						t.Fatal(predicates)
					}
					pred := predicates[0].(map[string]any)
					if pred["Property"] != tc.property || pred["Operator"] != uint64(4) || pred["Values"].(map[string]any)["String"] != tc.query {
						t.Fatal(pred)
					}
				})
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
		{source: `openBook(nil)`, keys: "AppIntentDescriptor UUID"},
		{source: `playAudiobook(nil)`, keys: "AppIntentDescriptor UUID"},
		{source: `encodeVideo(ShortcutInput, "640×480", "Normal", false, "2X")`, keys: "WFMedia WFMediaSize WFMediaSpeed WFMediaCustomSpeed WFMediaPreserveTransparency", values: map[string]any{"WFMediaSize": "640×480", "WFMediaSpeed": "2X", "WFMediaCustomSpeed": "Normal"}},
		{source: `encodeVideo(ShortcutInput, nil, "2X", false, Ask)`, keys: "WFMedia WFMediaSpeed WFMediaCustomSpeed WFMediaPreserveTransparency", values: map[string]any{"WFMediaSpeed.WFSerializationType": "WFTextTokenString", "WFMediaCustomSpeed": "2X"}},
		{source: `searchShortcuts("A")`, keys: "AppIntentDescriptor searchPhrase", values: map[string]any{"searchPhrase": "A"}, roundTrip: true},
		{source: `searchShortcuts("A", nil)`, keys: "AppIntentDescriptor searchPhrase", values: map[string]any{"searchPhrase": "A"}},
		{source: `getUpcomingEvents(2, "Specified Day")`, keys: "WFGetUpcomingItemCount WFDateSpecifier", values: map[string]any{"WFGetUpcomingItemCount": uint64(2), "WFDateSpecifier": "Specified Day"}},
		{source: `findMessage("Library")`, keys: "AppIntentDescriptor WFContentItemInputParameter", values: map[string]any{"WFContentItemInputParameter": "Library"}},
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

func TestFinderSetupQuestionTarget(t *testing.T) {
	for _, name := range []string{"findMessage", "findConversation"} {
		for mode, header := range map[string]string{
			"legacy": "#include 'actions/sharing'\n#question q \"Q\" \"test\"\n",
			"v2":     "setup q: Text {prompt:\"Q\" default:\"test\"}\n",
		} {
			var result = compileForMobileMode(header+name+"(q)\n", "Search", mode, false)
			if !result.OK {
				t.Fatal(name, mode, result.Error)
			}
			var raw, err = base64.StdEncoding.DecodeString(result.PlistBase64)
			if err != nil {
				t.Fatal(err)
			}
			workflow, err := decodeShortcutRawMap(raw)
			if err != nil {
				t.Fatal(err)
			}
			if err = p15SetupQuestionError(workflow, "Q", "is.workflow.actions.gettext", "WFTextActionText", "test"); err != nil {
				t.Fatal(name, mode, err)
			}
			var actions = workflow["WFWorkflowActions"].([]any)
			var params = actions[1].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
			var pred = params["WFContentItemFilter"].(map[string]any)["Value"].(map[string]any)["WFActionParameterFilterTemplates"].([]any)[0].(map[string]any)
			var text = pred["Values"].(map[string]any)["String"].(map[string]any)["Value"].(map[string]any)
			var link = text["attachmentsByRange"].(map[string]any)["{0, 1}"].(map[string]any)
			var id = actions[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["UUID"]
			if params["WFContentItemInputParameter"] != "Library" || text["string"] != "\uFFFC" || id == nil || link["OutputUUID"] != id {
				t.Fatal(actions)
			}
		}
	}
}

func TestSharedFinderRawPredicate(t *testing.T) {
	for _, mode := range []string{"legacy", "v2"} {
		for _, name := range []string{"findMessage", "findConversation"} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				props := []string{"subject", "body"}
				id := "com.apple.MobileSMS.MessageEntity"
				if name == "findConversation" {
					props = []string{"displayName", "dateLastActive"}
					id = "com.apple.MobileSMS.ConversationEntity"
				}
				compile := func(src string) []byte {
					t.Helper()
					r := compileForMobileMode(src, "RawFilter", mode, false)
					if !r.OK {
						t.Fatalf("%v\n%s", r.Error, src)
					}
					data, err := base64.StdEncoding.DecodeString(r.PlistBase64)
					if err != nil {
						t.Fatal(err)
					}
					return data
				}
				for _, compound := range []string{"0", "1"} {
					filter := map[string]any{
						"WFSerializationType": "WFContentPredicateTableTemplate",
						"WFCompoundType":      compound,
						"Value": map[string]any{
							"WFActionParameterFilterPrefix": uint64(1),
							"WFActionParameterFilterTemplates": []any{
								map[string]any{"Property": props[0]}, map[string]any{"Property": props[1]},
							},
						},
					}
					raw, err := json.Marshal(filter)
					if err != nil {
						t.Fatal(err)
					}
					check := func(data []byte) any {
						t.Helper()
						var w struct{ WFWorkflowActions []map[string]any }
						if _, err := plist.Unmarshal(data, &w); err != nil || len(w.WFWorkflowActions) == 0 {
							t.Fatalf("expected one finder: %v %v", err, w)
						}
						if len(w.WFWorkflowActions) > 1 && (mode != "v2" || len(w.WFWorkflowActions) != 2 || w.WFWorkflowActions[1]["WFWorkflowActionIdentifier"] != "is.workflow.actions.nothing") {
							t.Fatal(w)
						}
						params := w.WFWorkflowActions[0]["WFWorkflowActionParameters"].(map[string]any)
						got, err := json.Marshal(params["WFContentItemFilter"])
						if err != nil || w.WFWorkflowActions[0]["WFWorkflowActionIdentifier"] != id ||
							params["WFCompoundType"] != compound || string(got) != string(raw) {
							t.Fatalf("expected %v with sibling %s, got %v", filter, compound, params)
						}
						return params["WFContentItemFilter"]
					}
					header, label := "#include 'actions/sharing'\n", ""
					if mode == "v2" {
						header, label = "", "filter: "
					}
					data := compile(fmt.Sprintf("%s%s(\"Library\", %s%s)\n", header, name, label, raw))
					before := check(data)
					imported := decompileForMobileWithOptions(data, "RawFilter", mode, "semantic")
					if !imported.OK {
						t.Fatal(imported.Error)
					}
					if after := check(compile(imported.Source)); !reflect.DeepEqual(before, after) {
						t.Fatalf("predicate changed on import: %#v -> %#v\n%s", before, after, imported.Source)
					}
				}
			})
		}
	}
}
