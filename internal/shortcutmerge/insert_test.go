package shortcutmerge

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func marker(s string) dict { return action(comment, dict{"WFCommentActionText": s}) }
func display(v any) dict   { return action(prefix+"showresult", dict{"Text": v}) }
func inserted(t *testing.T, where Insertion, docs ...Input) ([]byte, Report) {
	t.Helper()
	var allowed []string
	for _, child := range docs[1:] {
		allowed = append(allowed, child.Name)
	}
	var data, r, err = Merge(Request{Mode: "insert", Name: "Together", Inputs: docs, Insert: where, AllowSharedInput: allowed})
	if err != nil || r.Completeness == "" {
		t.Fatalf("insert: %v %v", err, r)
	}
	return data, r
}

func TestInsertOrderGuardAndResult(t *testing.T) {
	var main = doc("Main", set("outer"), display("before"), literal("previous", "keep"), marker("here"), display(variable("shared")), literal("T", "main result"))
	var first = doc("First", set("inner"), display(variable("shared")), action(prefix+"exit", dict{}), display("never"))
	var second = doc("Second", display(token("absent:", shortcutInput())), stop("ignored"))
	var leaf = doc("Leaf", literal("T", "also ignored"))
	for _, where := range []Insertion{{At: "start"}, {At: "after", Marker: "here"}, {At: "end"}} {
		for _, guard := range []string{"", "has-input", "no-input", "input-is=yes"} {
			where.If = guard
			var data, r = inserted(t, where, main, first, second, leaf)
			if r.Inputs[1].Method != "SELF-CALL" || r.Inputs[2].Method != "SELF-CALL" || r.Inputs[3].Method != "SPLICE" {
				t.Fatal(r)
			}
			for _, input := range []any{nil, "", "yes", "no"} {
				var want = simulate(t, encode(t, main), input, "")
				if guard == "" || guard == "has-input" && input != nil || guard == "no-input" && input == nil || guard == "input-is=yes" && input == "yes" {
					var pos = map[string]int{"start": 0, "after": 1, "end": 2}[where.At]
					var displays []string
					for _, child := range []Input{first, second, leaf} {
						displays = append(displays, simulate(t, encode(t, child), nil, "").Shown...)
					}
					want.Shown = slices.Insert(want.Shown, pos, displays...)
				}
				equalRun(t, want, simulate(t, data, input, ""))
			}
		}
	}
}

func TestInsertQuestionLossCounterexample(t *testing.T) {
	var question = func(i int, s string) dict {
		return dict{"ParameterKey": "WFTextActionText", "ActionIndex": i, "DefaultValue": s}
	}
	var parent = doc("Parent", marker("join"), literal("X", ""), display(output("X")))
	parent.Root[questions] = []any{question(1, "parent")}
	var child = doc("Child", literal("Y", ""), display(output("Y")))
	child.Root[questions] = []any{question(0, "module")}
	// A direct action insertion shifts the parent's question but lacks
	// the child's setup. The display is empty even with a valid default.
	var naive = doc("Naive", marker("join"), literal("Y", ""), display(output("Y")), literal("X", ""), display(output("X")))
	naive.Root[questions] = []any{question(3, "parent")}
	var wrong = simulate(t, encode(t, naive), nil, "")
	if !slices.Equal(wrong.Shown, []string{"Show: ", "Show: parent"}) {
		t.Fatal(wrong.Shown)
	}
	var data, r = inserted(t, Insertion{At: "after", Marker: "join"}, parent, child)
	var got = simulate(t, data, nil, "")
	if !slices.Equal(got.Shown, []string{"Show: module", "Show: parent"}) || len(list(decode(t, data)[questions])) != 2 {
		t.Fatal(got.Shown)
	}
	t.Logf("direct insertion %q; isolated insertion %q. %s", wrong.Shown, got.Shown, r.Completeness)
}

func TestInsertionRefusals(t *testing.T) {
	var a = doc("Main", marker("here"), marker("here"))
	var b = doc("Module", stop("ignored"))
	var trigger = doc("Auto", stop("ignored"))
	trigger.Root["WFWorkflowTriggers"] = []any{dict{"trigger": "sample"}}
	var asks = doc("Asks", stop(shortcutInput()))
	asks.Root["WFWorkflowNoInputBehavior"] = dict{"Name": "WFWorkflowNoInputBehaviorAskForInput"}
	var setup = doc("Setup", marker("here"))
	setup.Root[questions] = []any{dict{"ActionIndex": 0, "ParameterKey": "WFCommentActionText"}}
	for _, tc := range []struct {
		main, child Input
		w           Insertion
		why         string
	}{
		{a, b, Insertion{At: "after", Marker: "Here"}, "found 0"},
		{a, b, Insertion{At: "after", Marker: "here"}, "found 2"},
		{a, b, Insertion{At: "bad"}, "--at"},
		{a, b, Insertion{At: "start", If: "maybe"}, "condition"},
		{a, trigger, Insertion{At: "end"}, "triggers"},
		{a, asks, Insertion{At: "start"}, "no-input"},
		{a, a, Insertion{At: "end"}, "duplicate"},
		{doc("Main", stop("already done")), b, Insertion{At: "end"}, "Stop"},
		{doc("Main", action("org.example.unknown", dict{})), b, Insertion{At: "end"}, "restore"},
		{setup, b, Insertion{At: "after", Marker: "here"}, "question"},
	} {
		var data, r, err = Merge(Request{Mode: "insert", Name: "Combined", Inputs: []Input{tc.main, tc.child}, Insert: tc.w})
		if err == nil || data != nil || !strings.Contains(r.Error, tc.why) {
			t.Fatalf("%s: %v", tc.why, r)
		}
	}
}

func TestInsertInsideRepeatAndAtLastComment(t *testing.T) {
	var a = doc("Main", action(prefix+"repeat.count", dict{group: "same", "WFControlFlowMode": 0, "WFRepeatCount": 2}), action(text, dict{"WFTextActionText": "original"}), marker("x"), action(prefix+"repeat.count", dict{group: "same", "WFControlFlowMode": 2, "UUID": "R"}))
	var b = doc("Child", action(prefix+"repeat.count", dict{group: "same", "WFControlFlowMode": 0, "WFRepeatCount": 1}), display(variable("Repeat Index")), action(prefix+"repeat.count", dict{group: "same", "WFControlFlowMode": 2, "UUID": "R"}))
	var data, _ = inserted(t, Insertion{At: "after", Marker: "x"}, a, b)
	var want = simulate(t, encode(t, a), nil, "")
	want.Shown = []string{"Show: 1", "Show: 1"}
	equalRun(t, want, simulate(t, data, nil, ""))
}

func TestAuditFailsClosed(t *testing.T) {
	for _, fault := range []string{"action", "destination", "question", "trigger", "header", "generated", "extra"} {
		t.Run(fault, func(t *testing.T) {
			var parent = doc("Main", call("Child", "A", nil))
			parent.Root["WFWorkflowTriggers"] = []any{dict{"Name": "test"}}
			parent.Root["Opaque"] = []byte{1, 2}
			var child = doc("Child", literal("A", ""), stop(output("A")))
			child.Root[questions] = []any{dict{"ActionIndex": 0, "ParameterKey": "WFTextActionText", "DefaultValue": "answer"}}
			var p = plan{Request: Request{Mode: "embed", Name: "Both", AllowSharedInput: []string{"Child"}, Inputs: []Input{parent, child}}}
			if err := p.prepare(); err != nil {
				t.Fatal(err)
			}
			var root, err = p.header()
			if err != nil {
				t.Fatal(err)
			}
			var b = p.emit(root)
			var decoded = decode(t, encode(t, Input{Root: root}))
			if err := p.audit(b, decoded); err != nil {
				t.Fatal(err)
			}
			switch fault {
			case "action":
				list(decoded[actions])[b.indices[p.modules[1]][0]] = marker("lost")
			case "destination":
				delete(b.indices[p.modules[1]], 0)
			case "question":
				obj(list(decoded[questions])[0])["DefaultValue"] = "bad"
			case "trigger":
				delete(decoded, "WFWorkflowTriggers")
			case "header":
				delete(decoded, "Opaque")
			case "generated":
				list(decoded[actions])[0] = marker("bad guard")
			case "extra":
				decoded[actions] = append(list(decoded[actions]), marker("extra"))
			}
			if err := p.audit(b, decoded); err == nil || p.report.Completeness != "" {
				t.Fatal("audit missed", fault)
			}
		})
	}
}

func TestOriginAccounting(t *testing.T) {
	var main = doc("Main", call("Child", "X", nil), call("Child", "Y", nil))
	main.Root["WFWorkflowTriggers"] = []any{dict{"Name": "t"}}
	var child = doc("Child", literal("X", "sk-syntheticPrivateValue12345678"))
	child.Root["WFWorkflowIcon"] = dict{"glyph": 3}
	var _, r = join(t, "embed", main, child)
	if !strings.Contains(r.String(), "source actions 3, questions 0, triggers 1, top-level keys 4") || strings.Count(r.String(), "Complete:") != 1 {
		t.Fatal(r)
	}
	var a, b = r.Inputs[0].Origins, r.Inputs[1].Origins
	if len(a) != 5 || len(b) != 3 || a[0].Status != "replaced" || !slices.Equal(b[0].Targets, []int{1, 2}) || b[2].Status != "replaced" {
		t.Fatal(a, b)
	}
	var raw, _ = json.Marshal(r)
	if strings.Contains(fmt.Sprint(r, string(raw)), "syntheticPrivate") {
		t.Fatal("report leaked value")
	}
}

func TestRedactedKeyOrigins(t *testing.T) {
	var main = doc("Main", literal("A", "value"))
	main.Root[strings.Repeat("a", 36)] = "first"
	main.Root[strings.Repeat("b", 36)] = "second"
	var _, report = join(t, "embed", main)
	var positions []int
	for _, o := range report.Inputs[0].Origins {
		if o.Kind == "key" && o.Key == "[redacted]" {
			positions = append(positions, o.Index)
		}
	}
	if !slices.Equal(positions, []int{2, 3}) {
		t.Fatal(positions)
	}
}
