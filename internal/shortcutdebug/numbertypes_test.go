package shortcutdebug

import (
	"os"
	"strings"
	"testing"
)

// The original compilers are modules of their own and cannot import this one.
func TestNumberTypesCopiesAreCurrent(t *testing.T) {
	var source, err = os.ReadFile("numbertypes.go")
	if err != nil {
		t.Fatal(err)
	}
	var want = strings.Replace(string(source), "package shortcutdebug", "package main", 1)
	for _, module := range []string{"cherri-3.0", "cherri-2.4"} {
		var copied, copyErr = os.ReadFile("../../compat/" + module + "/numbertypes.go")
		if copyErr != nil {
			t.Fatal(copyErr)
		}
		if string(copied) != want {
			t.Errorf("compat/%s/numbertypes.go is behind. Copy internal/shortcutdebug/numbertypes.go and change its package to main.", module)
		}
	}
}

// Every row was compared with 4 in Apple's engine on macOS 27.3. "ignored" gave
// a wrong answer, and "stops" ended the Shortcut.
func TestNumericConditionsWithoutANumberType(t *testing.T) {
	var four = act("number", map[string]any{"UUID": "N", "WFNumberActionNumber": 4})
	var set = func(name string, value any) map[string]any {
		return act("setvariable", map[string]any{"WFVariableName": name, "WFInput": value})
	}
	var dictionary = act("dictionary", map[string]any{"UUID": "D", "WFItems": map[string]any{"WFSerializationType": "WFDictionaryFieldValue",
		"Value": map[string]any{"WFDictionaryFieldValueItems": []any{map[string]any{"WFItemType": 3, "WFKey": "n", "WFValue": "4"}}}}})
	var converted = ref("G")
	converted["Value"].(map[string]any)["Aggrandizements"] = []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem"}}
	var get = act("getvariable", map[string]any{"UUID": "G", "WFVariable": variable("v")})
	for name, row := range map[string]struct {
		before  []map[string]any
		input   any
		is      string
		greater string
	}{
		"number":                     {[]map[string]any{four}, ref("N"), "yes", "no"},
		"variable":                   {[]map[string]any{four, set("v", ref("N")), set("w", variable("v"))}, variable("w"), "yes", "no"},
		"Get Variable":               {[]map[string]any{four, set("v", ref("N")), get}, ref("G"), "ignored", "stops"},
		"variable from Get Variable": {[]map[string]any{four, set("v", ref("N")), get, set("w", ref("G"))}, variable("w"), "ignored", "stops"},
		"converted Get Variable":     {[]map[string]any{four, set("v", ref("N")), get}, converted, "yes", "no"},
		"text":                       {[]map[string]any{act("gettext", map[string]any{"UUID": "T", "WFTextActionText": "4"})}, ref("T"), "ignored", "stops"},
		"dictionary value":           {[]map[string]any{dictionary, act("getvalueforkey", map[string]any{"UUID": "V", "WFInput": ref("D"), "WFDictionaryKey": "n"})}, ref("V"), "stops", "stops"},
		"different types":            {[]map[string]any{act("gettext", map[string]any{"UUID": "T", "WFTextActionText": "x"}), set("v", ref("T")), four, set("v", ref("N"))}, variable("v"), "stops", "stops"},
		"variable without a value":   {nil, variable("v"), "stops", "stops"},
	} {
		for code, want := range map[int]string{4: row.is, 2: row.greater} {
			var condition = control("conditional", "C", 0, map[string]any{"WFCondition": code, "WFNumberValue": 4,
				"WFInput": map[string]any{"Type": "Variable", "Variable": row.input}})
			var actions = append(append([]map[string]any{}, row.before...), condition, act("showresult", map[string]any{"Text": "yes"}),
				control("conditional", "C", 1, nil), act("showresult", map[string]any{"Text": "no"}), control("conditional", "C", 2, nil))
			var report = debug(t, Options{}, actions...)
			var got = strings.TrimPrefix(strings.Join(report.Runs[0].Shown, ","), "Show: ")
			for _, finding := range report.Findings {
				switch finding.Code {
				case "E_NUMBER_IGNORED", "W_TEXT_NUMBER":
					got = "ignored"
				case "E_NUMBER_UNKNOWN":
					got = "stops"
				}
			}
			if got != want {
				t.Errorf("%s, comparison %d: %s, want %s: %+v", name, code, got, want, report.Findings)
			}
		}
	}
}

// A variable fills a whole dictionary or list field only in the state that
// Apple gives it.
func TestVariablesFillWholeFields(t *testing.T) {
	var field = func(kind int, state string, value any) map[string]any {
		return map[string]any{"WFItemType": kind, "WFKey": "k", "WFValue": map[string]any{"WFSerializationType": state, "Value": value}}
	}
	var dictionary = func(id string, item map[string]any) map[string]any {
		return act("dictionary", map[string]any{"UUID": id, "WFItems": map[string]any{"WFSerializationType": "WFDictionaryFieldValue",
			"Value": map[string]any{"WFDictionaryFieldValueItems": []any{item}}}})
	}
	var inner = dictionary("A", map[string]any{"WFItemType": 0, "WFKey": "a", "WFValue": "x"})
	var list = act("list", map[string]any{"UUID": "A", "WFItems": []any{"x"}})
	for name, row := range map[string]struct {
		source, item map[string]any
		want         string
	}{
		"dictionary":           {inner, field(1, "WFDictionarySubstitutableParameterState", ref("A")), `{"k":{"a":"x"}}`},
		"list of one":          {list, field(2, "WFArraySubstitutableParameterState", ref("A")), `{"k":["x"]}`},
		"list as a dictionary": {list, field(1, "WFDictionarySubstitutableParameterState", ref("A")), `{"k":{}}`},
		"bare list":            {list, map[string]any{"WFItemType": 2, "WFKey": "k", "WFValue": ref("A")}, `{"k":[]}`},
	} {
		var report = debug(t, Options{}, row.source, dictionary("B", row.item), act("output", map[string]any{"WFOutput": outputToken(ref("B"))}))
		if got := report.Runs[0].Output; got != row.want {
			t.Errorf("%s: %s, want %s", name, got, row.want)
		}
	}
}

// Preserve the measured macOS legacy behavior of Text and Get Variable.
func TestOlderNumericConditions(t *testing.T) {
	var number = []map[string]any{act("number", map[string]any{"UUID": "N", "WFNumberActionNumber": 4}),
		act("setvariable", map[string]any{"WFVariableName": "v", "WFInput": ref("N")}), act("getvariable", map[string]any{"UUID": "G", "WFVariable": variable("v")})}
	var text = []map[string]any{act("gettext", map[string]any{"UUID": "G", "WFTextActionText": "4"})}
	for name, row := range map[string]struct {
		before []map[string]any
		code   int
		want   string
	}{
		"number is": {number, 4, ""}, "number is above": {number, 2, ""}, "number is not": {number, 5, "E_NUMBER_IGNORED"},
		"text is": {text, 4, "W_TEXT_NUMBER"}, "text is above": {text, 2, ""},
	} {
		var condition = control("conditional", "C", 0, map[string]any{"WFCondition": row.code, "WFNumberValue": 4, "WFConditionalLegacyComparisonBehavior": true,
			"WFInput": map[string]any{"Type": "Variable", "Variable": ref("G")}})
		var report = debug(t, Options{}, append(append([]map[string]any{}, row.before...), condition, control("conditional", "C", 2, nil))...)
		var got string
		for _, finding := range report.Findings {
			if strings.HasPrefix(finding.Code, "E_NUMBER") || finding.Code == "W_TEXT_NUMBER" {
				got = finding.Code
			}
		}
		if got != row.want {
			t.Errorf("%s: %q, want %q: %+v", name, got, row.want, report.Findings)
		}
	}
}

func TestInvalidIfStopsBeforeEitherBranch(t *testing.T) {
	var dict = act("dictionary", map[string]any{"UUID": "D", "WFItems": map[string]any{"WFSerializationType": "WFDictionaryFieldValue", "Value": map[string]any{"WFDictionaryFieldValueItems": []any{map[string]any{"WFItemType": 3, "WFKey": "n", "WFValue": "4"}}}}})
	var read = act("getvalueforkey", map[string]any{"UUID": "V", "WFInput": ref("D"), "WFDictionaryKey": "n"})
	for _, params := range []map[string]any{
		{"WFCondition": 4, "WFNumberValue": 4},
		{"WFCondition": 2, "WFNumberValue": 3},
		{"WFCondition": 5, "WFNumberValue": 0},
		{"WFCondition": 0, "WFNumberValue": 5},
		{"WFCondition": 1003, "WFNumberValue": 1, "WFAnotherNumber": 8},
		{"WFCondition": 99, "WFNumberValue": 4},
		{"WFCondition": 4, "WFConditionalActionString": "4"},
		{"WFCondition": 5, "WFConditionalActionString": "4"},
		{"WFCondition": 8, "WFConditionalActionString": "4"},
		{"WFCondition": 9, "WFConditionalActionString": "4"},
		{"WFCondition": 99, "WFConditionalActionString": "4"},
		{"WFCondition": 999, "WFConditionalActionString": "4"},
		{"WFCondition": 2},
	} {
		params["WFInput"] = map[string]any{"Type": "Variable", "Variable": ref("V")}
		for _, legacy := range []bool{false, true} {
			params["WFConditionalLegacyComparisonBehavior"] = legacy
			var report = debug(t, Options{}, dict, read, control("conditional", "G", 0, params),
				act("showresult", map[string]any{"Text": "yes"}), control("conditional", "G", 1, nil),
				act("showresult", map[string]any{"Text": "no"}), control("conditional", "G", 2, nil),
				act("showresult", map[string]any{"Text": "after"}))
			var found bool
			for _, finding := range report.Findings {
				if finding.Action == 3 && finding.Severity == SeverityError && strings.Contains(finding.Message, "If") &&
					strings.Contains(strings.ToLower(finding.Message), "please choose a value for each parameter") {
					found = true
				}
			}
			if len(report.Runs) == 0 {
				t.Fatal("missing run")
			}
			if legacy && params["WFCondition"] == 4 && params["WFNumberValue"] != nil {
				// M3-037: legacy equality also accepts a native dictionary key.
				if !report.OK || found || strings.Join(report.Runs[0].Shown, ",") != "Show: yes,Show: after" {
					t.Errorf("legacy equality: %+v", report)
				}
			} else if report.OK || !found || len(report.Runs[0].Shown) != 0 {
				t.Errorf("condition %v, legacy %t: %+v, shown %v", params["WFCondition"], legacy, report.Findings, report.Runs[0].Shown)
			}
		}
	}
}

func TestUncertainPredicateWarnsAndContinues(t *testing.T) {
	for _, p := range []map[string]any{
		{"WFCondition": 4, "WFDate": "2026-12-27"},
		{"WFCondition": 1002},
		{"WFCondition": 4},
		{"WFCondition": 5},
	} {
		p["WFInput"] = map[string]any{"Type": "Variable", "Variable": ref("T")}
		report := debug(t, Options{}, act("gettext", map[string]any{"UUID": "T", "WFTextActionText": "1"}),
			control("conditional", "G", 0, p), control("conditional", "G", 2, nil),
			act("showresult", map[string]any{"Text": "after"}))
		var warned bool
		for _, f := range report.Findings {
			if f.Action == 2 && f.Code == "W_CONDITION_INPUT" && f.Severity == SeverityWarning {
				warned = true
			}
		}
		if !warned || !report.OK || len(report.Runs) == 0 || !strings.Contains(strings.Join(report.Runs[0].Shown, ","), "after") {
			t.Errorf("condition %v: %+v, runs %v", p, report.Findings, report.Runs)
		}
	}
}

func TestKnownTextNumberWarning(t *testing.T) {
	for _, input := range []any{ref("T"), variable("s")} {
		report := debug(t, Options{},
			act("gettext", map[string]any{"UUID": "T", "WFTextActionText": "1"}),
			act("setvariable", map[string]any{"WFVariableName": "s", "WFInput": ref("T")}),
			control("conditional", "G", 0, map[string]any{"WFCondition": 4, "WFNumberValue": 1, "WFInput": map[string]any{"Type": "Variable", "Variable": input}}),
			act("showresult", map[string]any{"Text": "yes"}), control("conditional", "G", 1, nil),
			act("showresult", map[string]any{"Text": "no"}), control("conditional", "G", 2, nil))
		if !report.OK || !strings.Contains(codes(report), "W_TEXT_NUMBER") || len(report.Runs) == 0 || strings.Join(report.Runs[0].Shown, ",") != "Show: no" {
			t.Errorf("Text == Number: %+v %+v", report.Findings, report.Runs)
		}
	}
}
