package shortcutdebug

import (
	"strings"
	"testing"
	"time"
)

// IDs are the replay selectors in tools/shortcut-apple-run/probes.
// Require the continuation marker separately from the observed step.
func TestMeasuredListAndKeys(t *testing.T) {
	for _, tc := range []struct {
		id         string
		items      []any
		index      any
		want, code string
	}{
		{"m1-043", []any{"A"}, 2, "", "E_LIST_INDEX"},
		{"m1-045", []any{}, 1, "", ""},
		{"m1-046", []any{"A", "B"}, nil, "", "E_LIST_INDEX"},
		{"m1-047", []any{"A"}, 0, "", "E_LIST_INDEX"},
		{"m1-048", []any{"A", "B"}, 1.5, "A", ""},
		{"m1-049", []any{"A"}, -1, "", "E_LIST_INDEX"},
		{"m1-051", []any{"A", "B"}, 2, "B", ""},
	} {
		t.Run(tc.id, func(t *testing.T) {
			p := map[string]any{"WFInput": ref("A"), "WFItemSpecifier": "Item At Index"}
			if tc.index != nil {
				p["WFItemIndex"] = tc.index
			}
			report := debug(t, Options{}, act("list", map[string]any{"UUID": "A", "WFItems": tc.items}), act("getitemfromlist", p), act("gettext", map[string]any{"WFTextActionText": "continued"}))
			r := report.Runs[0]
			if tc.code != "" {
				if r.OK || !strings.Contains(codes(report), tc.code) || len(r.Steps) != 2 {
					t.Fatalf("%+v", report)
				}
			} else if !r.OK || r.Steps[1].Out != tc.want || r.Output != "continued" {
				t.Fatalf("%+v", r)
			}
		})
	}
	for _, tc := range []struct{ id, raw, key, want, code string }{
		{"m1-069", "{}", "name", "", ""},
		{"m1-072", `{"name":false}`, "name", "No", ""},
		{"m1-074", `{"name":null}`, "name", "", ""},
		{"m1-121", "bad", "id", "", "E_NOT_DICTIONARY"},
		{"m1-199", `{"a.b":1,"a":{"b":2}}`, "a.b", "1", ""},
		{"m1-200", `{"a":{"b":2}}`, "a.b", "2", ""},
		{"m1-201", `{"A.B":1}`, "a.b", "", "E_KEY_PATH"},
		{"m1-202", `{"a.b":1,"a.b":2}`, "a.b", "1", ""},
		{"m1-204", `{"a.b":[[""],["X","Y"]]}`, "a.b", `["","X","Y"]`, ""},
	} {
		t.Run(tc.id, func(t *testing.T) {
			report := debug(t, Options{}, act("getvalueforkey", map[string]any{"WFDictionaryKey": tc.key, "WFInput": tc.raw}), act("gettext", map[string]any{"WFTextActionText": "continued"}))
			r := report.Runs[0]
			if tc.code != "" {
				if r.OK || !strings.Contains(codes(report), tc.code) || len(r.Steps) != 1 {
					t.Fatalf("%+v", report)
				}
			} else if !r.OK || r.Steps[0].Out != tc.want || r.Output != "continued" {
				t.Fatalf("%+v", report)
			}
		})
	}
}

func TestMeasuredEmptyAndTypes(t *testing.T) {
	for id, raw := range map[string]string{"m1-206": "[1,2]", "m1-207": "oops", "m1-208": "7"} {
		r := debug(t, Options{}, act("detect.dictionary", map[string]any{"UUID": "D", "WFInput": raw}), act("getitemtype", map[string]any{"WFInput": ref("D")}), act("gettext", map[string]any{"WFTextActionText": "continued"})).Runs[0]
		if !r.OK || r.Steps[0].Type != "empty" || r.Steps[1].Type != "empty" || r.Output != "continued" {
			t.Errorf("%s: %+v", id, r)
		}
	}
	report := debug(t, Options{}, act("getvariable", map[string]any{"UUID": "V", "WFVariable": variable("unset")}), act("getitemtype", map[string]any{"WFInput": ref("V")}), act("gettext", map[string]any{"WFTextActionText": "continued"}))
	if r := report.Runs[0]; r.Output != "continued" || r.Steps[0].Type != "empty" || r.Steps[1].Type != "empty" || !strings.Contains(codes(report), "E_UNSET_VARIABLE") {
		t.Errorf("m1-188 runtime vs static: %+v", report)
	}
	for _, pattern := range []string{"[0-9]+", "^"} {
		r := debug(t, Options{}, act("text.match", map[string]any{"UUID": "M", "text": "order 123 shipped", "WFMatchTextPattern": pattern}), act("getitemtype", map[string]any{"WFInput": ref("M")})).Runs[0]
		if !r.OK || r.Output != "Text Match" {
			t.Errorf("m2-032/036: %+v", r)
		}
	}
}

func TestMeasuredTransport(t *testing.T) {
	source := act("gettext", map[string]any{"UUID": "T", "WFTextActionText": "OK"})
	bad := debug(t, Options{}, source, act("output", map[string]any{"WFOutput": ref("T")}))
	if r := bad.Runs[0]; r.Output != "" || r.OutputType != "text" || !strings.Contains(codes(bad), "W_OUTPUT_DROPPED") {
		t.Errorf("m1-025: %+v", bad)
	}
	good := debug(t, Options{}, source, act("output", map[string]any{"WFOutput": outputToken(ref("T"))}))
	if r := good.Runs[0]; r.Output != "OK" || !good.OK {
		t.Errorf("m2-002: %+v", good)
	}
	for _, tc := range []struct {
		id, action, state, want string
		kind                    int
		params                  map[string]any
	}{
		{"m1-026", "number", "WFNumberSubstitutableState", `{"x":false}`, 4, map[string]any{"WFNumberActionNumber": 0}},
		{"m1-030", "number", "WFNumberSubstitutableState", `{"x":true}`, 4, map[string]any{"WFNumberActionNumber": 1}},
		{"m1-035", "list", "WFArraySubstitutableParameterState", `{"x":[""]}`, 2, map[string]any{"WFItems": []any{""}}},
		{"m1-040", "date", "WFArraySubstitutableParameterState", "{\"x\":[\"Jan 2, 2026 at 12:00\u202fPM\"]}", 2, map[string]any{"WFDateActionMode": "Specified Date", "WFDateActionDate": "2026-01-02 12:00"}},
	} {
		tc.params["UUID"] = "A"
		field := map[string]any{"WFItemType": tc.kind, "WFKey": "x", "WFValue": map[string]any{"WFSerializationType": tc.state, "Value": ref("A")}}
		r := debug(t, Options{}, act(tc.action, tc.params), act("dictionary", map[string]any{"WFItems": map[string]any{"WFSerializationType": "WFDictionaryFieldValue", "Value": map[string]any{"WFDictionaryFieldValueItems": []any{field}}}})).Runs[0]
		if !r.OK || r.Output != tc.want {
			t.Errorf("%s: %+v", tc.id, r)
		}
	}
}

func TestMeasuredNumbers(t *testing.T) {
	for _, tc := range []struct{ id, input, converted, detected string }{
		{"m1-209/215", "7", "7", "7"}, {"m1-210/216", "x7", "", "No"}, {"m1-211/217", "1,5", "15", "15"},
		{"m1-212/218", "1e3", "1000", "1000"}, {"m1-213/219", "-0", "0", "0"}, {"m1-214/220", "", "", "No"},
	} {
		r := debug(t, Options{}, act("number", map[string]any{"WFNumberActionNumber": tc.input})).Runs[0]
		if r.OK != (tc.converted != "") || r.Output != tc.converted {
			t.Errorf("%s Number: %+v", tc.id, r)
		}
		r = debug(t, Options{}, act("detect.number", map[string]any{"WFInput": tc.input})).Runs[0]
		if !r.OK || r.Output != tc.detected || (tc.detected == "No" && r.OutputType != "boolean") {
			t.Errorf("%s Extract: %+v", tc.id, r)
		}
	}
	for _, tc := range []struct {
		id                 string
		n                  any
		rounded, formatted string
	}{
		{"m1-137", 12345.625, "12345.63", "12,345.62"},
		{"m1-140", 1.005, "1.01", "1.00"},
		{"m1-132", int64(9007199254740993), "9007199254740993", "9,007,199,254,740,993.00"},
	} {
		r := debug(t, Options{}, act("number", map[string]any{"UUID": "A", "WFNumberActionNumber": tc.n}), act("round", map[string]any{"WFInput": ref("A"), "WFRoundTo": "Hundredths"}), act("format.number", map[string]any{"WFNumber": ref("A"), "WFNumberFormatDecimalPlaces": 2})).Runs[0]
		if !r.OK || r.Steps[1].Out != tc.rounded || r.Output != tc.formatted {
			t.Errorf("%s: %+v", tc.id, r)
		}
	}
	r := debug(t, Options{}, act("number", map[string]any{"UUID": "A", "WFNumberActionNumber": int64(9007199254740991)}), act("math", map[string]any{"UUID": "B", "WFInput": ref("A"), "WFMathOperation": "+", "WFMathOperand": 2}), act("gettext", map[string]any{"WFTextActionText": outputToken(ref("B"))})).Runs[0]
	if !r.OK || r.Steps[1].Out != "9007199254740993" || r.Output != "9007199254740990" {
		t.Errorf("m1-134: %+v", r)
	}
}

func TestMeasuredDate(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	gap, ok := dateOf(Text("2026-03-08 02:30"), zone)
	if !ok || gap.Format(time.RFC3339) != "2026-03-08T03:30:00-04:00" {
		t.Errorf("m2-030: %v", gap)
	}
	r := debug(t, Options{}, act("date", map[string]any{"WFDateActionMode": "Specified Date", "WFDateActionDate": "2026-03-07 12:00", "UUID": "A"}), act("format.date", map[string]any{"WFDate": ref("A")})).Runs[0]
	if !r.OK || r.Steps[1].Type != "empty" {
		t.Errorf("m1-195: %+v", r)
	}
}

// Preserve the localized display note independently
// of the value that was passed to the next action.
func TestMeasuredZeroAndTies(t *testing.T) {
	for _, tc := range []struct {
		left, right int
		want        string
	}{{-1, 0, "0.00"}, {0, -1, "0.00"}} {
		r := debug(t, Options{}, act("math", map[string]any{"UUID": "N", "WFMathOperation": "×", "WFInput": tc.left, "WFMathOperand": tc.right}), act("format.number", map[string]any{"WFNumber": ref("N")})).Runs[0]
		if !r.OK || r.Steps[0].Out != "0" || r.Output != tc.want || r.Steps[1].Note == "" {
			t.Errorf("m1-126/127: %+v", r)
		}
	}
	for n, want := range map[float64]string{2.5: "3", -2.5: "-3"} {
		r := debug(t, Options{}, act("round", map[string]any{"WFInput": n})).Runs[0]
		if !r.OK || r.Output != want {
			t.Errorf("m1-138/139: %+v", r)
		}
	}
}
