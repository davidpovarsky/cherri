package shortcutdebug

import "testing"

func TestMeasuredTextOperators(t *testing.T) {
	e := new(engine)
	// macOS 27.3.1 en_US, m1-141..169. 999 is the negative counterpart
	// exercised separately by cmp/result4.
	for _, pair := range []struct {
		left, right string
		match       bool
	}{
		{"e\u0301", "é", true}, {"é", "e\u0301", true}, {"A", "a", false}, {"İ", "i", false},
		{"é", "e", false}, {"שָׁלוֹם", "שלום", false},
	} {
		for _, code := range []int{4, 5, 8, 9, 99, 999} {
			got, known := e.compareText(code, []Value{Text(pair.left)}, pair.right)
			if !known || got != (pair.match != (code == 5 || code == 999)) {
				t.Errorf("%q %d %q = %v, known %v", pair.left, code, pair.right, got, known)
			}
		}
	}
	// M1-037, M3-024/039: equality and containment apply to the collection.
	for code, want := range map[int]bool{4: false, 5: true, 99: true, 999: false} {
		got, known := e.compareText(code, []Value{Text(""), Text("B")}, "B")
		if !known || got != want {
			t.Errorf("mixed items, code %d = %t", code, got)
		}
	}
	if got, known := e.compareText(5, []Value{Text(""), Text("B")}, ""); !known || !got {
		t.Error("mixed text should not equal empty text")
	}
}

func TestMeasuredComparisonSources(t *testing.T) {
	// cmp/result4: compare identical text with different producer metadata.
	start := []map[string]any{
		act("gettext", map[string]any{"UUID": "T", "WFTextActionText": `{"k":["ab"]}`}),
		act("detect.dictionary", map[string]any{"UUID": "D", "WFInput": ref("T")}),
		act("getvalueforkey", map[string]any{"UUID": "K", "WFInput": ref("D"), "WFDictionaryKey": "k"}),
		act("list", map[string]any{"UUID": "L", "WFItems": []any{"ab"}}),
	}
	for _, id := range []string{"K", "L"} {
		for _, loop := range []bool{false, true} {
			steps := append([]map[string]any{}, start...)
			v := ref("F")
			if loop {
				steps = append(steps, control("repeat.each", "R", 0, map[string]any{"WFInput": ref(id)}))
				v = variable("Repeat Item")
			} else {
				steps = append(steps, act("getitemfromlist", map[string]any{"WFInput": ref(id), "WFItemSpecifier": "First Item", "UUID": "F"}))
			}
			steps = append(steps, when("C", v, 4, "ab"), act("output", map[string]any{"WFOutput": "yes"}), control("conditional", "C", 2, nil))
			if loop {
				steps = append(steps, control("repeat.each", "R", 2, nil))
			}
			r := debug(t, Options{}, steps...)
			if trace := r.Runs[0].Steps; id == "K" && (len(trace) == 0 || trace[len(trace)-1].Action != 6 || trace[len(trace)-1].Out != "") {
				t.Errorf("cmp result4 stopped at wrong action: %+v", r.Runs[0].Steps)
			}
			if id == "L" && r.Runs[0].Output != "yes" || id == "K" && (r.OK || r.Runs[0].Output != "") {
				t.Errorf("%s loop %v: %v %+v", id, loop, r.Findings, r.Runs)
			}
		}
	}
	// c3-07 and c2-17, adding a redundant numeric field doesn't rescue a
	// text comparison, and the untyped date comparison stops too.
	for _, p := range []map[string]any{{"WFCondition": 4, "WFConditionalActionString": "ab", "WFNumberValue": "0"}, {"WFCondition": 2, "WFDate": "2026-01-01"}} {
		p["WFInput"] = map[string]any{"Type": "Variable", "Variable": ref("K")}
		r := debug(t, Options{}, append(start, control("conditional", "C", 0, p), control("conditional", "C", 2, nil), act("output", map[string]any{"WFOutput": "after"}))...)
		if r.OK || r.Runs[0].Output != "" {
			t.Fatal(p, r.Findings)
		}
	}
}

func TestMeasuredLegacyJSONEquality(t *testing.T) {
	// m1-182..184: legacy equality distinguishes Number 4 from Text "4".
	for lit, want := range map[string]string{"4": "yes", `"4"`: "no", `"5"`: "no"} {
		r := debug(t, Options{}, act("gettext", map[string]any{"UUID": "T", "WFTextActionText": `{"x":` + lit + "}"}),
			act("detect.dictionary", map[string]any{"UUID": "D", "WFInput": ref("T")}),
			act("getvalueforkey", map[string]any{"UUID": "K", "WFInput": ref("D"), "WFDictionaryKey": "x"}),
			control("conditional", "C", 0, map[string]any{"WFInput": map[string]any{"Type": "Variable", "Variable": ref("K")}, "WFConditionalLegacyComparisonBehavior": true, "WFNumberValue": 4, "WFCondition": 4}),
			act("output", map[string]any{"WFOutput": "yes"}), control("conditional", "C", 1, nil),
			act("output", map[string]any{"WFOutput": "no"}), control("conditional", "C", 2, nil))
		if !r.OK || r.Runs[0].Output != want {
			t.Errorf("%s: %v %+v", lit, r.Findings, r.Runs)
		}
	}
}

func TestMeasuredSelfRunText(t *testing.T) {
	// cmp/result4: a self call returning literal text needs no cast.
	r := debug(t, Options{Scenarios: []Scenario{{Name: "parent", Input: []byte("[]")}}},
		control("conditional", "child", 0, map[string]any{"WFCondition": 100, "WFInput": map[string]any{"Type": "Variable", "Variable": input()}}),
		act("output", map[string]any{"WFOutput": "ab"}), control("conditional", "child", 2, nil),
		act("gettext", map[string]any{"UUID": "T", "WFTextActionText": "go"}),
		act("runworkflow", map[string]any{"UUID": "R", "WFWorkflow": map[string]any{"isSelf": true}, "WFInput": ref("T")}),
		when("C", ref("R"), 4, "ab"), act("output", map[string]any{"WFOutput": "yes"}), control("conditional", "C", 2, nil))
	if r.Runs[0].Output != "yes" {
		t.Fatalf("%v %+v", r.Findings, r.Runs)
	}
}
