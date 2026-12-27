package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/convert"
	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/service"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

func TestOneSecondReview(t *testing.T) {
	for _, tc := range []struct{ id, src, expected string }{
		{"H1", `for row in [{"v":[1,2]},{"v":[3]}] { show(row["v"][2] ?? 99) }`, "Show: 2|Show: 99"},
		{"H2", `show([[[[1,2]]]][1][1][1][2])`, "Show: 2"},
		{"M8", `const xs: JSON = []
const obj: JSON = {}
const label: JSON = ""
show(empty(xs) && empty(obj) && empty(label) ? "yes":"no")`, "Show: yes"},
		{"L5", `show([[1,2],[3]][1][2])
show(getFirstItem([[4,5],[6]])[2])`, "Show: 2|Show: 5"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			_, r := oneRun(t, tc.src)
			if got := strings.Join(r.Runs[0].Shown, "|"); got != tc.expected {
				t.Fatal(got)
			}
		})
	}
	t.Run("H1Dynamic", func(t *testing.T) {
		for _, tc := range []struct{ answer, want string }{{"n", "99"}, {"y", "2"}} {
			_, r := oneRun(t, `const x = Ask("long") == "y" ? [[1,2]] : [[3]]
show(x[1][2] ?? 99)`, shortcutdebug.Scenario{Answers: map[string]json.RawMessage{"long": json.RawMessage(fmt.Sprintf("%q", tc.answer))}})
			if strings.Join(r.Runs[0].Shown, "|") != "Ask: long|Show: "+tc.want {
				t.Fatal(r.Runs[0])
			}
		}
	})
	for _, tc := range []struct {
		id, src, out string
		n            int
	}{
		{"zero", "const xs: List<Text> = []\noutput(xs)", "[]", 0},
		{"one", `output(["a"])`, `["a"]`, 1},
		{"row", `output([["a"]][1])`, `["a"]`, 1},
		{"many", `output(["a","b"])`, `["a","b"]`, 2},
	} {
		t.Run("M5"+tc.id, func(t *testing.T) {
			_, r := oneRun(t, tc.src)
			if r.Runs[0].Output != tc.out || r.Runs[0].OutputType != fmt.Sprintf("list of %d", tc.n) {
				t.Fatal(r.Runs[0])
			}
		})
	}
	t.Run("M6", func(t *testing.T) {
		_, r := oneRun(t, `show(getBatteryLevel())
show(isCharging())
show(connectedToCharger())
show(getChargeLimit())`)
		steps := r.Runs[0].Steps
		for i, want := range []string{"getBatteryLevel", "isCharging", "connectedToCharger", "getChargeLimit"} {
			if steps[i*2].Do != want || i == 0 && steps[0].Type == "bool" {
				t.Fatal(steps)
			}
		}
	})
	t.Run("M7", func(t *testing.T) {
		for _, name := range []string{"selectFile", "selectFolder", "selectPhotos", "selectContact"} {
			_, cancelled := oneRun(t, "for f in "+name+"(selectMultiple: true) {show(f)}\nshow(1)", shortcutdebug.Scenario{CancelAt: name})
			if !cancelled.Runs[0].Cancelled || len(cancelled.Runs[0].Shown) != 0 {
				t.Fatal(name, cancelled.Runs[0])
			}
			for n, sample := range []string{`[]`, `["one"]`, `["one","two"]`} {
				_, r := oneRun(t, "for f in "+name+"(selectMultiple: true) {show(f)}", shortcutdebug.Scenario{Mocks: []shortcutdebug.Mock{{Action: "1", Output: json.RawMessage(sample)}}})
				if len(r.Runs[0].Shown) != n {
					t.Fatal(name, r.Runs[0])
				}
			}
		}
	})
	t.Run("M9", func(t *testing.T) {
		data, _ := oneRun(t, `quickLook(makeQRCode("A",foregroundColor:color(1,0,0,1),backgroundColor:color(0,0,1,1)))`)
		var obj map[string]any
		if _, err := plist.Unmarshal(data, &obj); err != nil {
			t.Fatal(err)
		}
		params := obj["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
		for key, channel := range map[string]string{"WFQRForegroundColor": "redComponent", "WFQRBackgroundColor": "blueComponent"} {
			c, _ := params[key].(map[string]any)
			if c[channel] != 1.0 || c["alphaComponent"] != 1.0 || c["WFColorRepresentationType"] != "WFColorRepresentationTypeCGColor" {
				t.Fatal(params)
			}
		}
	})
	t.Run("L1", func(t *testing.T) {
		doc, _ := service.OneActionDocs("saveFile")
		if !strings.Contains(doc, "[to: Text]") || !strings.Contains(doc, "prompt") {
			t.Fatal(doc)
		}
	})
	for _, tc := range []struct{ id, src, code string }{
		{"L2", `output([[1]])`, "E_ONE_UNAVAILABLE"},
		{"L4", `shortcut "Clock" {trigger time(hour: 21, minute: 0)}
show(1)`, "E_ONE_TRIGGER"},
		{"H1keys", `const d = false ? {"o": getDictionary('{"a":1}')} : {"o": getDictionary('{}')}
show(d["o"]["a"])`, "E_ONE_OPTIONAL"},
		{"M7single", `for v in selectFile() {show(v)}`, "E_ONE_LIST"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			_, _, ds := compileOne(s.Parse(source.NewFile("m", "m", 1, tc.src)), BuildProfileRelease)
			if len(ds) == 0 || ds[0].Code != tc.code || strings.Contains(ds[0].Message, "Try "+tc.src) || tc.id == "L4" && !strings.Contains(ds[0].Message, `timeOfDay(event: .time, time: "21:00")`) {
				t.Fatal(ds)
			}
		})
	}
	t.Run("L3", func(t *testing.T) {
		data, r := oneRun(t, `const xs: List<Text> = []
show(combineText(xs ?? ["ok"],separator:","))`)
		var doc map[string]any
		if _, err := plist.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		actions := doc["WFWorkflowActions"].([]any)
		if len(actions) != 4 || actions[3].(map[string]any)["WFWorkflowActionIdentifier"] != "is.workflow.actions.nothing" || r.Runs[0].Shown[0] != "Show: ok" {
			t.Fatal(r)
		}
	})
}

func TestConvertSecondReview(t *testing.T) {
	for _, tc := range []struct{ id, src, want string }{
		{"H3", `const e = "event"
editEvent(e,"Title","Remove")`, `editEvent(e, detail: "Title", mode: "Remove")`},
		{"H4", `getTravelTime("Walking",workLocation(),homeLocation(),true,false)`, `mode: "Walking"`},
	} {
		t.Run(tc.id, func(t *testing.T) {
			d, err := convert.Write("m.cherri", tc.src, edition.Original, nil)
			if err != nil || !strings.Contains(d.Text, tc.want) {
				t.Fatal(err, d.Text)
			}
			data, _ := oneRun(t, d.Text)
			var obj map[string]any
			if _, err := plist.Unmarshal(data, &obj); err != nil {
				t.Fatal(err)
			}
			actions := obj["WFWorkflowActions"].([]any)
			for _, a := range actions {
				p, _ := a.(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
				if tc.id == "H3" && p["Mode"] == "Remove" && p["ValueLabel"] == nil && p["WFCalendarEventContentItemTitle"] == nil {
					return
				}
				if tc.id == "H4" && p["WFGetDirectionsActionMode"] == "Walking" && p["WFAvoidTolls"] == true && p["WFAvoidHighways"] != true {
					for k, i := range map[string]int{"WFDestination": 0, "WFGetDirectionsCustomLocation": 1} {
						id := actions[i].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["UUID"].(string)
						if !strings.Contains(fmt.Sprint(p[k]), id) {
							t.Fatal(p)
						}
					}
					return
				}
			}
			t.Fatal(actions)
		})
	}
	t.Run("M2", func(t *testing.T) {
		r := runConversion(conversionFixture(t, `return f"{42}{false}αב{true}"`), nil, "", false)
		_, trace := oneRun(t, r.Preview)
		if trace.Runs[0].Output != "42falseαבtrue" {
			t.Fatal(r, trace)
		}
	})
	t.Run("M4", func(t *testing.T) {
		r := runConversion(conversionFixture(t, `let d = getDictionary("{}")
show(d["name"])
show("after")`), nil, "", false)
		if r.Preview == "" || strings.Contains(r.Preview, "require(") {
			t.Fatal(r)
		}
		_, trace := oneRun(t, r.Preview)
		if strings.Join(trace.Runs[0].Shown, "|") != "Show: |Show: after" {
			t.Fatal(trace)
		}
	})
}

func TestConvertSecondReviewM1(t *testing.T) {
	doc := func(id string) map[string]any {
		return map[string]any{"WFWorkflowActions": []any{map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions." + id}}}
	}
	for _, ed := range []edition.ID{edition.Original, edition.Legacy, edition.V2} {
		for _, last := range []string{"showresult", "output", "exit", "nothing"} {
			r := conversion{Edition: ed}
			r.noteFallthrough(doc(last), doc("nothing"))
			if strings.Contains(r.Note, "result may differ") != (last == "showresult" && ed != edition.V2) {
				t.Fatal(ed, last, r.Note)
			}
		}
	}
}

func TestConvertSecondReviewM3(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(`{"WFWorkflowActions":[{"WFItemType":0,"WFKey":{"Value":{"string":"n"}},"WFValue":{"Value":{"attachmentsByRange":{"{0, 1}":{"OutputUUID":"rounded"}}}}}]}`), &doc); err != nil {
		t.Fatal(err)
	}
	d, err := convert.Write("m.cherri", `@d = {"n": round(4.2), "literal": 42}`, edition.Original, doc)
	if err != nil {
		t.Fatal(err)
	}
	_, r := oneRun(t, d.Text)
	var result map[string]any
	if json.Unmarshal([]byte(r.Runs[0].Output), &result) != nil || result["n"] != "4" || result["literal"] != float64(42) {
		t.Fatal(d.Text, r.Runs[0].Output)
	}
}

func TestConvertSecondReviewTravelDefault(t *testing.T) {
	d, err := convert.Write("travel.cherri", `getTravelTime("Driving",workLocation())`, edition.Original, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := oneRun(t, d.Text)
	var doc map[string]any
	if _, err := plist.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var actions = doc["WFWorkflowActions"].([]any)
	if len(actions) != 3 {
		t.Fatal(actions)
	}
	params := func(i int) map[string]any {
		return actions[i].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	}
	p := params(1)
	start, _ := p["WFGetDirectionsCustomLocation"].(map[string]any)
	if len(start) != 1 || start["isCurrentLocation"] != true || p["WFGetDirectionsActionMode"] != "Driving" || !strings.Contains(fmt.Sprint(p["WFDestination"]), params(0)["UUID"].(string)) {
		t.Fatal(actions)
	}
}

func TestOneSecondReviewEffectfulFallback(t *testing.T) {
	_, r := oneRun(t, `const xs = splitText(Ask("Input"), separator: ",")
show(combineText(xs ?? [Ask("Fallback")], separator: ","))`, shortcutdebug.Scenario{Answers: map[string]json.RawMessage{"Input": json.RawMessage(`"keep"`)}})
	if strings.Join(r.Runs[0].Shown, "|") != "Ask: Input|Show: keep" {
		t.Fatal(r.Runs[0])
	}
}

func TestOneSecondReviewNativeMockAndVariant(t *testing.T) {
	_, r := oneRun(t, `show(jsonRequest("https://example.invalid",method:"POST",body:{"n":1}))`, shortcutdebug.Scenario{Mocks: []shortcutdebug.Mock{{Action: "downloadURL", Output: json.RawMessage(`"saved"`)}}})
	if r.Runs[0].Steps[0].Do != "jsonRequest" || strings.Join(r.Runs[0].Shown, "|") != "Show: saved" {
		t.Fatal(r.Runs[0])
	}
}
