package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

const p15DateHeader = "#include 'actions/calendar'\n#include 'actions/sharing'\n#include 'actions/settings'\n#include 'actions/a11y'\n"

func p15DateCases(legacy bool) []struct{ call, key string } {
	return []struct{ call, key string }{
		{`getTimeBetweenDates(X)`, "WFTimeUntilFromDate"},
		{`getTimeBetweenDates(nil, X)`, "WFInput"},
		{`addEvent("test", X)`, "WFCalendarItemStartDate"},
		{`addEvent("test", nil, X)`, "WFCalendarItemEndDate"},
		{`addEvent("test", nil, nil, nil, nil, nil, nil, "Custom", X)`, "WFAlertCustomTime"},
		{`addReminder("test", true, nil, "At Time", nil, nil, nil, X)`, "WFAlertCustomTime"},
		{`convertTimeZone(X, "UTC", "UTC")`, "Date"},
		{`setBackgroundSoundsTimer("endInterval", nil, X)`, "endInterval"},
		{`editEvent(ShortcutInput, "Start Date", X)`, "WFCalendarEventContentItemStartDate"},
		{`editEvent(ShortcutInput, "End Date", X)`, "WFCalendarEventContentItemEndDate"},
		{`editReminder(ShortcutInput, "Due Date", X)`, "WFReminderContentItemDueDate"},
		{`date(X)`, "WFDateActionDate"},
		{`adjustDate(X, "Get Start of Day")`, "WFDate"},
		{`formatDate(X)`, "WFDate"},
		{`formatTimestamp(X)`, "WFDate"},
		{`formatTime(X)`, "WFDate"},
		{`getUpcomingEvents(2, "Specified Day", X)`, "WFSpecifiedDate"},
		{`prompt("test", "Date", X)`, "WFAskActionDefaultAnswerDate"},
		{`prompt("test", "Time", X)`, "WFAskActionDefaultAnswerTime"},
		{`prompt("test", "Date and Time", X)`, "WFAskActionDefaultAnswerDateAndTime"},
		{`setClipboard(ShortcutInput, false, X)`, "WFExpirationDate"},
		{`DNDOn("Time", X)`, "Time"},
		{`setFocusMode(nil, "Time", X)`, "Time"},
		{`addTrelloCard("test", ShortcutInput, ShortcutInput, X)`, "WFTrelloDueDate"},
		{wordpressTestCall(legacy, "date", "X"), "Date"},
		{`createJournalEntry("test", nil, nil, nil, nil, nil, X)`, "entryDate"},
		{`sendMailDraft(ShortcutInput, X)`, "sendLaterDate"},
	}
}

// Check every exception against the captured parameter class, including
// identically named keys on actions that use different states.
func TestP15DateFieldBindings(t *testing.T) {
	data, err := os.ReadFile("docs/apple-runtime/macos-27/parameter-encodings.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		ActionParameters map[string][]struct{ Key, SingleStateClass string }
	}
	if err = json.Unmarshal(data, &native); err != nil {
		t.Fatal(err)
	}
	for id, keys := range dateTokenFields {
		for _, key := range keys {
			want := "WFDateFieldParameterState"
			if id == "is.workflow.actions.addnewevent" && key == "WFAlertCustomTime" {
				want = "WFVariableStringParameterState"
			}
			found := false
			for _, field := range native.ActionParameters[id] {
				if field.Key == key && field.SingleStateClass == want {
					found = true
				}
			}
			if !found {
				t.Errorf("%s.%s lacks %s evidence", id, key, want)
			}
		}
	}
}

func p15DateGraphError(actions []map[string]any, kind string, keys []string) error {
	want := map[string]any{"Type": "CurrentDate"}
	if kind == "variable" || kind == "output" {
		if len(actions) == 0 {
			return fmt.Errorf("missing %s producer", kind)
		}
		p := p15Param(actions[0])
		if kind == "variable" {
			input := map[string]any{"Value": want, "WFSerializationType": "WFTextTokenAttachment"}
			if actions[0]["WFWorkflowActionIdentifier"] != "is.workflow.actions.setvariable" || p["WFVariableName"] != "chosen" || !reflect.DeepEqual(p["WFInput"], input) {
				return fmt.Errorf("invalid CurrentDate assignment: %#v", actions[0])
			}
			want = map[string]any{"Type": "Variable", "VariableName": "chosen"}
		} else {
			if actions[0]["WFWorkflowActionIdentifier"] != "is.workflow.actions.date" || p["WFDateActionDate"] != "2001-02-03" || p["UUID"] == nil {
				return fmt.Errorf("invalid specified date: %#v", actions[0])
			}
			want = map[string]any{"Type": "ActionOutput", "OutputName": p["CustomOutputName"], "OutputUUID": p["UUID"]}
		}
		actions = actions[1:]
	}
	for _, key := range keys {
		// Some Variable slots lift a literal to a Text action.
		var lifted bool
		if kind == "literal" && len(actions) > 0 && actions[0]["WFWorkflowActionIdentifier"] == "is.workflow.actions.gettext" {
			p := p15Param(actions[0])
			if p["WFTextActionText"] != "2001-02-03" || p["UUID"] == nil {
				return fmt.Errorf("invalid text producer for %s", key)
			}
			want = map[string]any{"Type": "ActionOutput", "OutputName": p["CustomOutputName"], "OutputUUID": p["UUID"]}
			actions = actions[1:]
			lifted = true
		}
		if len(actions) == 0 {
			return fmt.Errorf("missing consumer for %s", key)
		}
		value := p15Param(actions[0])[key]
		if kind == "literal" && !lifted {
			if s, ok := p15DateFieldLiteral(value); !ok || s != "2001-02-03" {
				return fmt.Errorf("%s lost literal: %#v", key, value)
			}
		} else if err := p15DateFieldReferenceError(value, want); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		actions = actions[1:]
	}
	if len(actions) != 0 {
		return fmt.Errorf("%d unexpected actions", len(actions))
	}
	return nil
}

func TestP15DateFieldMatrix(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		header, mode := "", "v2"
		if legacy {
			header, mode = p15DateHeader, "legacy"
		}
		for _, kind := range []string{"CurrentDate", "literal", "variable", "output"} {
			t.Run(mode+"/"+kind, func(t *testing.T) {
				prefix, x := "", kind
				switch kind {
				case "literal":
					x = `"2001-02-03"`
				case "variable":
					prefix = "var chosen = CurrentDate\n"
					x = "chosen"
					if legacy {
						prefix = "@chosen = CurrentDate\n"
						x = "@chosen"
					}
				case "output":
					prefix = "let chosen = date(\"2001-02-03\")\n"
					x = "chosen"
					if legacy {
						prefix = strings.Replace(prefix, "let ", "const ", 1)
					}
				}
				source := header + prefix
				var keys []string
				for _, c := range p15DateCases(legacy) {
					call := strings.ReplaceAll(c.call, "X", x) + "\n"
					// Preserve reference-only slots and the narrower Mail and Journal profiles.
					var reject string
					switch {
					case kind == "CurrentDate" && (c.key == "entryDate" || c.key == "sendLaterDate"):
						reject = "CurrentDate"
					case kind == "literal" && !legacy:
						switch {
						case c.key == "WFTimeUntilFromDate", c.key == "WFCalendarItemStartDate", c.key == "WFCalendarItemEndDate",
							c.key == "endInterval", c.key == "sendLaterDate", strings.HasPrefix(call, "convertTimeZone("), strings.HasPrefix(call, "addReminder("):
							reject = "E_ARGUMENT_TYPE"
						}
					case kind == "literal" && (c.key == "endInterval" || c.key == "sendLaterDate"):
						reject = "reference"
					}
					if reject != "" {
						result := compileForMobileMode(header+call, "Date", mode, false)
						if result.OK || !strings.Contains(result.Error, reject) {
							t.Errorf("%s expected %s, got %s", call, reject, result.Error)
						}
						continue
					}
					source += call
					keys = append(keys, c.key)
				}
				root, err := compileHybridSource(source, legacy)
				if err != nil {
					t.Fatal(err)
				}
				actions := p15SetterDocumentActions(t, root)
				if !legacy {
					if err := p15M02MainVoidBoundaryError(actions); err != nil {
						t.Fatal(err)
					}
					actions = actions[:len(actions)-1]
				}
				if err := p15DateGraphError(actions, kind, keys); err != nil {
					t.Error(err)
				}
				doc, _ := semBuildDocFromActions(t, root["WFWorkflowActions"].([]any), plist.XMLFormat)
				if _, _, _, _, err = verifyCorpusDualHybridWithPreOverlay(doc, "dates", true); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15DateFieldRejectsNeedlessDate(t *testing.T) {
	actions := p15DateFieldActions(t, "@chosen = CurrentDate\n", true)
	if err := p15DateGraphError(actions, "variable", nil); err != nil {
		t.Fatal(err)
	}
	extra := map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.date", "WFWorkflowActionParameters": map[string]any{"WFDateActionMode": "Current Date"}}
	if p15DateGraphError(append(actions, extra), "variable", nil) == nil {
		t.Fatal("accepted unnecessary Date action")
	}
	p15Param(actions[0])["WFInput"] = trelloTestText("CurrentDate")
	if p15DateGraphError(actions, "variable", nil) == nil {
		t.Fatal("accepted text wrapper in Set Variable")
	}
}

func TestP15DateFieldPreservesAskPrompt(t *testing.T) {
	var source = p15DateHeader + `addEvent("test", Ask: "When?")
editReminder(ShortcutInput, "Due Date", Ask: "Due?")
`
	var actions = p15DateFieldActions(t, source, true)
	if len(actions) != 2 {
		t.Fatalf("expected two consumers, got %d actions", len(actions))
	}
	for i, field := range []struct{ key, prompt string }{
		{"WFCalendarItemStartDate", "When?"},
		{"WFReminderContentItemDueDate", "Due?"},
	} {
		var want = map[string]any{"Type": "Ask", "Prompt": field.prompt}
		if err := p15DateFieldReferenceError(p15Param(actions[i])[field.key], want); err != nil {
			t.Errorf("%s: %v", field.key, err)
		}
	}
}
