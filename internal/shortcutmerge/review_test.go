package shortcutmerge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestSharedInputPolicy(t *testing.T) {
	t.Chdir(t.TempDir())
	const child = "שלום [a-z].*($)"
	var docs = map[string]Input{
		"main":  doc("Main", call(child, "X", nil)),
		"child": doc(child, display("ran"), stop("done")),
		"other": doc("Other", stop(shortcutInput())),
	}
	for name := range docs {
		if err := os.WriteFile(name, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var check = func(want int, args ...string) {
		t.Helper()
		var out, stderr bytes.Buffer
		var status = CLI(args, func(path, edition string, raw []byte) (dict, error) { return docs[path].Root, nil }, &out, &stderr)
		var r Report
		if status != want || json.Unmarshal(out.Bytes(), &r) != nil {
			t.Fatalf("status %d: %s %s", status, out.String(), stderr.String())
		}
		if want == 0 && (!strings.Contains(r.String(), "bypass") || len(r.Warnings) == 0) {
			t.Fatalf("missing warning: %s", r)
		}
		if want == 1 && !strings.Contains(r.Error, "--allow-shared-input") {
			t.Fatal(r.Error)
		}
	}
	var permit = "--allow-shared-input=" + child
	check(1, "embed", "--check", "--json", "main", child+"=child")
	check(1, "embed", "--check", "--json", "--allow-shared-input=Main", "main", child+"=child")
	check(1, "embed", "--check", "--json", "--allow-shared-input=.*", "main", child+"=child")
	check(1, "insert", "--check", "--json", "--at=start", permit, "main=other", child+"=child", "Other=other")
	check(0, "insert", "--check", "--json", "--at=start", permit, "--allow-shared-input", "Other", "main=other", child+"=child", "Other=other")
	check(0, "embed", "--json", permit, "main", child+"=child")
	var data, err = os.ReadFile("Merged.shortcut")
	if err != nil {
		t.Fatal(err)
	}
	if got := simulate(t, data, nil, ""); got.Output != "done" || !slices.Equal(got.Shown, []string{"Show: ran"}) {
		t.Fatal(got)
	}
}

func TestMenuDeniesSharedInputByDefault(t *testing.T) {
	var child = doc("Child", display("ran"), stop(shortcutInput()))
	var data, _, err = Merge(Request{Mode: "menu", Name: "Together", Inputs: []Input{child}})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []any{"", "shared", []any{"text", "more"}} {
		if got := simulate(t, data, input, "Child"); len(got.Shown) != 1 || got.OutputType != "" {
			t.Errorf("ran with shared input: %+v", got.Shown)
		}
	}
	if got := simulate(t, data, nil, "Child"); len(got.Shown) != 2 {
		t.Fatal(got)
	}
}

func TestUntypedOperand(t *testing.T) {
	var child = doc("Child", action(prefix+"getvalueforkey", dict{"UUID": "D"}), action(prefix+"number", dict{"UUID": "N", "WFNumberActionNumber": 4}))
	var ref = func(id string) dict { return dict{"Type": "Variable", "Variable": output(id)} }
	for i, operand := range []any{true, 1, false} {
		var g = fmt.Sprint("g", i)
		var row = dict{"WFCondition": []int{4, 2, 4}[i], "WFInput": ref([]string{"D", "D", "N"}[i]), "WFNumberValue": operand}
		var f = dict{group: g, "WFControlFlowMode": 0}
		if i == 1 {
			f["WFConditions"] = dict{"Value": dict{"WFActionParameterFilterTemplates": []any{row}}}
		} else {
			for k, v := range row {
				f[k] = v
			}
		}
		child.Root[actions] = append(list(child.Root[actions]), action(condition, f), action(condition, dict{group: g, "WFControlFlowMode": 2}))
	}
	var data, r = join(t, "embed", child)
	if !equivalent(decode(t, data)[actions], child.Root[actions]) || len(r.Warnings) != 2 || !strings.Contains(r.Warnings[0], "input 1 action 3") || !strings.Contains(r.Warnings[1], "input 1 action 5") || !strings.Contains(r.String(), "WFNumberValue") {
		t.Fatal(r.String())
	}
}

func TestGeneratedComparisons(t *testing.T) {
	var main = doc("Main", marker("x"))
	var child = doc("Child", stop(shortcutInput()))
	for _, guard := range []string{"has-input", "no-input", "input-is=1", "input-is=true"} {
		var b, _ = inserted(t, Insertion{At: "after", Marker: "x", If: guard}, main, child)
		for _, a := range list(decode(t, b)[actions]) {
			var f = obj(obj(a)[params])
			if f["WFNumberValue"] != nil || f["WFCondition"] != nil && integer(f["WFCondition"]) < 100 && str(f["WFConditionalActionString"]) == "" {
				t.Fatal("generated non-text comparison")
			}
		}
	}
}

func TestNestedMenuIntegrity(t *testing.T) {
	var entry = func(g string, mode int, title string) dict {
		var f = dict{group: g, "WFControlFlowMode": mode}
		if mode == 0 {
			f["WFMenuItems"] = []any{dict{"WFValue": title}}
			f["WFMenuPrompt"] = g
		}
		if mode == 1 {
			f["WFMenuItemTitle"] = title
		}
		return action(menu, f)
	}
	var body = []any{entry("outer", 0, "א"), entry("outer", 1, "א"), entry("inner", 0, "ב"), entry("inner", 1, "ב"), literal("A", "שלום"), entry("inner", 2, ""), entry("outer", 2, "")}
	var b, _ = join(t, "menu", doc("One", body...), doc("Two", body...))
	if got := simulate(t, b, nil, "Two"); got.Output != "שלום" {
		t.Fatal(got)
	}
	for _, broken := range [][]any{slices.Delete(slices.Clone(body), 3, 4), slices.Replace(slices.Clone(body), 3, 4, any(entry("inner", 1, "wrong"))), slices.Insert(slices.Clone(body), 3, any(marker("unreachable")))} {
		if data, _, err := Merge(Request{Mode: "menu", Name: "Together", Inputs: []Input{doc("One", broken...)}}); err == nil || data != nil {
			t.Error("accepted malformed menu")
		}
	}
}

func TestInvalidNativeValues(t *testing.T) {
	for _, bad := range []dict{
		action("app.Intent", dict{"AppIntentDescriptor": dict{"invalid": nil}}),
		stop(dict{"WFSerializationType": "WFTextTokenString", "Value": dict{"string": true}}),
		stop(dict{"WFSerializationType": "WFTextTokenAttachment", "Value": "not a reference"}),
	} {
		if data, _, err := Merge(Request{Mode: "embed", Name: "Merged", Inputs: []Input{doc("Main", bad)}}); err == nil || data != nil {
			t.Errorf("accepted %v", bad)
		}
	}
}

func TestLargeInput(t *testing.T) {
	var body []any
	for i := 0; i < 10000; i++ {
		body = append(body, literal(fmt.Sprintf("id-%d", i), "עברית"))
	}
	var _, r = join(t, "embed", doc("Main", body...))
	if r.Actions != len(body) || len(r.Inputs[0].Origins) != len(body)+1 {
		t.Fatal("missing actions")
	}
}

func TestOversizeRefusedBeforeLoading(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("big.shortcut", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate("big.shortcut", (64<<20)+1); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	var status = CLI([]string{"menu", "--check", "big.shortcut"}, func(string, string, []byte) (dict, error) { t.Fatal("decoded oversized input"); return nil, nil }, &out, &out)
	if status != 1 || !strings.Contains(out.String(), "64 MiB") {
		t.Fatal(out.String())
	}
}

func TestBranchAfterElse(t *testing.T) {
	var block = func(mode int) dict { return action(condition, dict{group: "C", "WFControlFlowMode": mode}) }
	var main = doc("Main", block(0), block(1), block(1), block(2))
	if data, _, err := Merge(Request{Mode: "embed", Name: "Together", Inputs: []Input{main}}); err == nil || data != nil {
		t.Error("accepted two unconditional else branches")
	}
}

func TestSharedInputApprovalIsLocal(t *testing.T) {
	var a = doc("First", stop(shortcutInput()))
	var b = doc("Second", display("unexpected"), stop(shortcutInput()))
	var req = Request{Mode: "menu", Name: "Together", Inputs: []Input{a, b}, AllowSharedInput: []string{"First"}}
	var data, r, err = Merge(req)
	if err != nil || len(r.Warnings) != 1 {
		t.Fatal(r)
	}
	if got := simulate(t, data, "שלום", "First"); got.Output != "שלום" {
		t.Fatal(got)
	}
	if got := simulate(t, data, "שלום", "Second"); len(got.Shown) != 1 || got.OutputType != "" {
		t.Fatal(got)
	}

	var main = doc("Main", call("Middle", "A", nil))
	var middle = doc("Middle", call("First", "B", nil))
	req = Request{Mode: "embed", Name: "Together", Inputs: []Input{main, middle, a}}
	for _, names := range [][]string{{"Middle"}, {"First"}, {"Middle", "first"}, {"Middle", "Middle", "First"}} {
		req.AllowSharedInput = names
		if data, r, err = Merge(req); err == nil || data != nil || !strings.Contains(r.Error, "--allow-shared-input") {
			t.Fatal(r)
		}
	}
}

func TestAuditRejectsGeneratedNumber(t *testing.T) {
	var p = plan{Request: Request{Mode: "menu", Name: "Together", Inputs: []Input{doc("One", stop("one"))}}}
	if err := p.prepare(); err != nil {
		t.Fatal(err)
	}
	var root, err = p.header()
	if err != nil {
		t.Fatal(err)
	}
	var b = p.emit(root)
	for _, a := range b.generated {
		if a[identifier] == condition && integer(obj(a[params])["WFControlFlowMode"]) == 0 {
			obj(a[params])["WFCondition"] = 4
			obj(a[params])["WFNumberValue"] = true
			if err := p.audit(b, decode(t, encode(t, Input{Root: root}))); err == nil || !strings.Contains(err.Error(), "numeric comparison") {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("missing generated input guard")
}

func TestNumericComparisonVariants(t *testing.T) {
	for _, k := range []string{"WFNumberValue", "WFBooleanValue", "WFBoolValue", "WFAnotherNumber", "WFConditionalActionString"} {
		var f = dict{group: "G", "WFControlFlowMode": 0, "WFInput": output("D"), "WFCondition": 4, k: false}
		var source = doc("Source", action(prefix+"getvalueforkey", dict{"UUID": "D"}), action(condition, f), action(condition, dict{group: "G", "WFControlFlowMode": 2}))
		var _, r = join(t, "embed", source)
		if len(r.Warnings) != 1 {
			t.Fatal(k, r)
		}
		obj(obj(f["WFInput"])["Value"])["Aggrandizements"] = []any{dict{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem"}}
		_, r = join(t, "embed", source)
		if len(r.Warnings) != 0 {
			t.Fatal(k, r)
		}
		if k == "WFNumberValue" {
			f[k] = output("D")
			_, r = join(t, "embed", source)
			if len(r.Warnings) != 1 {
				t.Fatal("untypeable right-hand side")
			}
		}
	}
}

func TestUntypedTextComparisonWarnings(t *testing.T) {
	for _, code := range []int{4, 5, 99, 999, 8, 9, 100, 101} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			child := doc("Child", action(prefix+"getvalueforkey", dict{"UUID": "D"}), action(prefix+"getitemfromlist", dict{"UUID": "L"}), action(prefix+"gettext", dict{"UUID": "T", "WFTextActionText": "abc"}))
			typed := output("D")
			obj(typed["Value"])["Aggrandizements"] = []any{dict{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"}}
			for i, input := range []dict{output("D"), output("L"), output("T"), typed} {
				g := fmt.Sprint("group", i)
				f := dict{group: g, "WFControlFlowMode": 0}
				row := dict{"WFCondition": code, "WFInput": dict{"Type": "Variable", "Variable": input}}
				if code != 100 && code != 101 {
					row["WFConditionalActionString"] = "abc"
				}
				if i%2 == 0 {
					for k, v := range row {
						f[k] = v
					}
				} else {
					f["WFConditions"] = dict{"Value": dict{"WFActionParameterFilterTemplates": []any{row}}}
				}
				child.Root[actions] = append(list(child.Root[actions]), action(condition, f), action(condition, dict{group: g, "WFControlFlowMode": 2}))
			}
			data, r := join(t, "embed", child)
			if !equivalent(decode(t, data)[actions], child.Root[actions]) {
				t.Fatal("source comparisons changed")
			}
			if code == 100 || code == 101 {
				if len(r.Warnings) != 0 {
					t.Fatal(r.Warnings)
				}
				return
			}
			if len(r.Warnings) != 2 {
				t.Fatal(r.Warnings)
			}
			for i, w := range r.Warnings {
				if !strings.Contains(w, fmt.Sprintf("input 1 action %d", 4+2*i)) || !strings.Contains(w, "to Text") {
					t.Fatal(w)
				}
			}
		})
	}
}
