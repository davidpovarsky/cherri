package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/edition"
)

// M1-026/030: a substituted type 4 retains Bool alongside Number and Text.
func TestPackThreeOneBoolean(t *testing.T) {
	for _, want := range []bool{false, true} {
		data, r := oneRun(t, fmt.Sprintf(`var flag = %t
const row = {"ok":flag,"number":0,"string":"0"}
output(getText(row))`, want))
		doc, err := DecodeNativeShortcutDocument(data)
		if err != nil {
			t.Fatal(err)
		}
		var fields int
		for _, a := range doc.Actions {
			if a.Identifier != "is.workflow.actions.dictionary" {
				continue
			}
			for _, v := range a.Parameters["WFItems"].(map[string]any)["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any) {
				field := v.(map[string]any)
				if p15Int(field["WFItemType"]) != 4 {
					continue
				}
				state := field["WFValue"].(map[string]any)
				if state["WFSerializationType"] != "WFNumberSubstitutableState" || state["Value"].(map[string]any)["WFSerializationType"] != "WFTextTokenAttachment" {
					t.Fatal(field)
				}
				fields++
			}
		}
		var got map[string]any
		if fields != 1 || json.Unmarshal([]byte(r.Runs[0].Output), &got) != nil || !reflect.DeepEqual(got, map[string]any{"ok": want, "number": float64(0), "string": "0"}) {
			t.Fatalf("fields %d, got %q", fields, r.Runs[0].Output)
		}
	}
}

// Inspect the request body without performing network I/O.
func TestOneBooleanJSONRequest(t *testing.T) {
	for _, flag := range []bool{true, false} {
		data, err := compileOld("payload.cherri", fmt.Sprintf(`var flag = %t
jsonRequest("https://example.invalid", method: .post, body: {"flag": flag})`, flag), edition.One)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := DecodeNativeShortcutDocument(data)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		for _, a := range doc.Actions {
			if a.Identifier == "is.workflow.actions.downloadurl" && a.Parameters["WFHTTPBodyType"] == "JSON" {
				body = oneMap(a.Parameters["WFJSONValues"])
			}
		}
		fields, _ := oneMap(body["Value"])["WFDictionaryFieldValueItems"].([]any)
		if len(fields) != 1 {
			t.Fatalf("unexpected JSON fields: %v", doc.Actions)
		}
		field := oneMap(fields[0])
		state := oneMap(field["WFValue"])
		if p15Int(field["WFItemType"]) != 4 || state["WFSerializationType"] != "WFNumberSubstitutableState" || oneMap(state["Value"])["WFSerializationType"] != "WFTextTokenAttachment" {
			t.Fatal(field)
		}
	}
}

func TestOneBooleanJSONLiteralBoundaries(t *testing.T) {
	for _, arg := range []string{`headers: {"flag":flag}`, `body: flag`, `body: {"flag": flag, "flag": false}`} {
		_, err := compileOld("body.cherri", "var flag = false\njsonRequest(\"https://example.invalid\", method: .post, "+arg+")", edition.One)
		if err == nil {
			t.Errorf("accepted %s", arg)
		}
	}
}
