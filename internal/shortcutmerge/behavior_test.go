package shortcutmerge

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	debug "github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

func doc(name string, body ...any) Input { return Input{Name: name, Root: dict{actions: body}} }
func call(name, id string, input any) dict {
	var f = dict{"WFWorkflowName": name, "WFWorkflow": dict{"workflowName": name, "isSelf": false}, "UUID": id}
	if input != nil {
		f["WFInput"] = input
	}
	return action(run, f)
}
func literal(id string, s any) dict { return action(text, dict{"UUID": id, "WFTextActionText": s}) }
func stop(v any) dict               { return action(prefix+"output", dict{"WFOutput": v}) }
func set(v any) dict {
	return action(prefix+"setvariable", dict{"WFVariableName": "shared", "WFInput": v})
}
func variable(name string) dict { return attachment(dict{"Type": "Variable", "VariableName": name}) }
func token(head string, refs ...dict) dict {
	var ranges = dict{}
	for _, ref := range refs {
		ranges[fmt.Sprintf("{%d, 1}", len(utf16.Encode([]rune(head))))] = ref["Value"]
		head += "\uFFFC|"
	}
	return dict{"WFSerializationType": "WFTextTokenString", "Value": dict{"string": head, "attachmentsByRange": ranges}}
}
func join(t *testing.T, mode string, in ...Input) ([]byte, Report) {
	t.Helper()
	var allowed []string
	for i, m := range in {
		if i > 0 || mode == "menu" {
			allowed = append(allowed, m.Name)
		}
	}
	var b, r, err = Merge(Request{Mode: mode, Name: "Together", Inputs: in, AllowSharedInput: allowed})
	if err != nil || r.Bytes != len(b) {
		t.Fatalf("merge: %s", r.String())
	}
	return b, r
}
func encode(t *testing.T, in Input) []byte {
	t.Helper()
	var data, err = plist.Marshal(in.Root, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
func simulate(t *testing.T, b []byte, input any, choice string, mocks ...debug.Mock) debug.Run {
	t.Helper()
	var raw, _ = json.Marshal(input)
	var scenario = debug.Scenario{Name: "test", Input: raw, Mocks: mocks}
	if choice != "" {
		scenario.Choices = map[string]string{"Together": choice}
	}
	var r, err = debug.Debug(debug.Options{Plist: b, Scenarios: []debug.Scenario{scenario}})
	if err != nil || len(r.Runs) == 0 || !r.Runs[0].OK || len(r.NeedsReal) > 0 {
		t.Fatalf("simulation failed: %v %+v %+v", err, r.Findings, r.NeedsReal)
	}
	for _, f := range r.Findings {
		if f.Severity == debug.SeverityError && (f.Scenario == "" || f.Scenario == "test") {
			t.Fatalf("structure or run: %+v", f)
		}
	}
	return r.Runs[0]
}

// The debugger only executes isSelf natively. Run each external callee as
// its own program and supply that run's typed result to the original call.
// Generated calls use known scalar inputs and short, untruncated outputs.
func sample(t *testing.T, index int, r debug.Run) debug.Mock {
	t.Helper()
	var m = debug.Mock{Action: strconv.Itoa(index + 1)}
	switch r.OutputType {
	case "text":
		m.Output, _ = json.Marshal(r.Output)
	case "":
		m.Output = json.RawMessage("[]")
	default:
		if !strings.HasPrefix(r.OutputType, "list of ") && r.OutputType != "number" {
			t.Fatalf("unsupported baseline type %s", r.OutputType)
		}
		m.Output = json.RawMessage(r.Output)
	}
	return m
}

func equalRun(t *testing.T, want, got debug.Run) {
	t.Helper()
	if want.Output != got.Output || want.OutputType != got.OutputType || want.Cancelled != got.Cancelled || !slices.Equal(want.Shown, got.Shown) {
		t.Fatalf("want %s %q %v, got %s %q %v", want.OutputType, want.Output, want.Shown, got.OutputType, got.Output, got.Shown)
	}
}

func TestGenerated(t *testing.T) {
	for _, seed := range []int64{27, 1227, 20261227} {
		var rng = rand.New(rand.NewSource(seed))
		for k := 0; k < 40; k++ {
			var value = fmt.Sprintf("🍒%dשלום\n%d", rng.Intn(1000), k)
			var arg any = value
			if k%4 == 0 {
				arg = nil
			} else if k%4 == 1 {
				arg = ""
			}
			var child = doc("Child", literal("A", value))
			var shared = variable("shared")
			switch k % 8 {
			case 0: // literal splice
			case 1, 2, 3:
				child = doc("Child", literal("A", token("before:", shared)), set(value), stop(token("CH:", output("A"), shared, shortcutInput())), literal("B", "never"))
			case 4:
				child = doc("Child", set("inside"), action(prefix+"exit", dict{}), literal("A", "never"))
			case 5:
				child = doc("Child", literal("A", ""), stop(output("A")))
				child.Root[questions] = []any{dict{"ActionIndex": 0, "ParameterKey": "WFTextActionText", "DefaultValue": value, "Text": "Setup"}}
			case 6:
				child = doc("Child", set(value), literal("A", token("last:", shared, shortcutInput())))
			case 7:
				child = doc("Child", action(prefix+"repeat.count", dict{group: "G", "WFControlFlowMode": 0, "WFRepeatCount": 2 + rng.Intn(3)}), literal("A", token("loop:", variable("Repeat Index"))), action(prefix+"repeat.count", dict{group: "G", "WFControlFlowMode": 2, "UUID": "L"}))
			}
			var supplied = arg
			if k%8 == 6 {
				supplied = output("A")
			}
			var main = doc("Main", literal("A", value), set("outside"), call("Child", "B", supplied), stop(token("after:", shared, output("B"), shortcutInput())))
			var original = simulate(t, encode(t, child), arg, "")
			var expected = simulate(t, encode(t, main), "parent", "", sample(t, 2, original))
			var data, report = join(t, "embed", main, child)
			if (report.Inputs[1].Method == "SPLICE") != (k%8 == 0) {
				t.Fatal(report)
			}
			equalRun(t, expected, simulate(t, data, "parent", ""))
			var other = doc("Other", literal("A", "other"))
			var combined, _ = join(t, "menu", other, child)
			var selected = simulate(t, combined, arg, "Child")
			if len(selected.Shown) == 0 || selected.Shown[0] != "Menu: Together [Other | Child]" {
				t.Fatal(selected.Shown)
			}
			selected.Shown = selected.Shown[1:]
			equalRun(t, original, selected)
		}
	}
}

func TestNestedFrames(t *testing.T) {
	var leaf = doc("Leaf", literal("A", "leaf"))
	var middle = doc("Mid", call("Leaf", "A", nil), set(output("A")), stop(token("inside:", variable("shared"), shortcutInput())))
	var main = doc("Main", call("Mid", "A", "first"), call("Mid", "B", "second"), stop(token("pair:", output("A"), output("B"))))
	var value = simulate(t, encode(t, leaf), nil, "")
	var first = simulate(t, encode(t, middle), "first", "", sample(t, 0, value))
	var second = simulate(t, encode(t, middle), "second", "", sample(t, 0, value))
	var original = simulate(t, encode(t, main), nil, "", sample(t, 0, first), sample(t, 1, second))
	var data, r = join(t, "embed", main, middle, leaf)
	if r.Inputs[1].Calls != 2 || r.Inputs[2].Calls != 1 {
		t.Fatal(r)
	}
	equalRun(t, original, simulate(t, data, nil, ""))
}

func TestRepeatDepthAndInnerStop(t *testing.T) {
	var begin = func(g string) dict {
		return action(prefix+"repeat.each", dict{group: g, "WFControlFlowMode": 0, "WFInput": []any{"α", "β"}})
	}
	var end = func(g string) dict {
		return action(prefix+"repeat.each", dict{group: g, "WFControlFlowMode": 2, "UUID": g + "end"})
	}
	var child = doc("Child", begin("G"), begin("H"), stop(token("inner:", variable("Repeat Item"), variable("Repeat Item 2"), variable("Repeat Index 2"))), end("H"), end("G"))
	var parent = doc("Main", begin("G"), call("Child", "A", nil), literal("B", token("", output("A"), variable("Repeat Index"))), end("G"), stop(output("Gend")))
	var value = simulate(t, encode(t, child), nil, "")
	var original = simulate(t, encode(t, parent), nil, "", sample(t, 1, value))
	var b, _ = join(t, "embed", parent, child)
	equalRun(t, original, simulate(t, b, nil, ""))
}

func TestEnvelopePresenceAndForgedInput(t *testing.T) {
	var child = doc("Child", stop(shortcutInput()))
	var parent = doc("Main", call("Child", "X", nil), call("Child", "Y", ""), stop(token("main:", output("X"), output("Y"))))
	var data, _ = join(t, "embed", parent, child)
	var original = simulate(t, encode(t, parent), "normal", "", sample(t, 0, simulate(t, encode(t, child), nil, "")), sample(t, 1, simulate(t, encode(t, child), "", "")))
	equalRun(t, original, simulate(t, data, "normal", ""))
	var marker string
	for _, a := range list(decode(t, data)[actions]) {
		var s = str(obj(obj(a)[params])["WFTextActionText"])
		if strings.HasPrefix(s, "cherri-merge-") && strings.HasSuffix(s, "1") {
			marker = s
		}
	}
	if marker == "" {
		t.Fatal("missing envelope")
	}
	if got := simulate(t, data, marker+"forged", ""); got.Output != "forged" {
		t.Fatal("expected documented forged dispatch")
	}
	if got := simulate(t, data, marker, ""); got.OutputType != "text" || got.Output != "" {
		t.Fatal("empty text lost")
	}
	if got := simulate(t, data, strings.TrimSuffix(marker, "1")+"0", ""); got.OutputType != "" {
		t.Fatal("absent became present")
	}
}

func TestNaiveSpliceChangesBehavior(t *testing.T) {
	var child = doc("Child", set("inside"), stop(variable("shared")))
	var parent = doc("Main", set("outside"), call("Child", "X", nil), stop(variable("shared")))
	var original = simulate(t, encode(t, parent), nil, "", sample(t, 1, simulate(t, encode(t, child), nil, "")))
	var naive = doc("Naive", set("outside"), set("inside"), stop(variable("shared")), stop(variable("shared")))
	if got := simulate(t, encode(t, naive), nil, ""); got.Output == original.Output || got.Output != "inside" {
		t.Fatal("faulty splice was not detected")
	}
	var merged, _ = join(t, "embed", parent, child)
	equalRun(t, original, simulate(t, merged, nil, ""))
}

func TestNestedSelfCallsAndSharedSetup(t *testing.T) {
	var leaf = doc("Leaf", literal("A", ""), stop(output("A")))
	leaf.Root[questions] = []any{dict{"ActionIndex": 0, "ParameterKey": "WFTextActionText", "DefaultValue": "leaf"}}
	var mid = doc("Middle", call("Leaf", "A", nil), call("Leaf", "B", nil), stop(token("", output("A"), output("B"))))
	var parent = doc("Main", call("Middle", "B", nil), stop(output("B")))
	var data, r = join(t, "embed", parent, mid, leaf)
	if len(list(decode(t, data)[questions])) != 1 || r.Inputs[2].Calls != 2 {
		t.Fatal("setup duplicated")
	}
	var originalLeaf = simulate(t, encode(t, leaf), nil, "")
	var originalMid = simulate(t, encode(t, mid), nil, "", sample(t, 0, originalLeaf), sample(t, 1, originalLeaf))
	var original = simulate(t, encode(t, parent), nil, "", sample(t, 0, originalMid))
	equalRun(t, original, simulate(t, data, nil, ""))
}

func TestOrderedDisplaysAndClipboardEffect(t *testing.T) {
	var show = func(v any) dict { return action(prefix+"showresult", dict{"Text": v}) }
	var child = doc("Child", show(shortcutInput()), action(prefix+"setclipboard", dict{"WFInput": "sample"}), stop("done"), show("unreachable"))
	var main = doc("Main", show("first"), call("Child", "A", "inside"), show(output("A")), stop(output("A")))
	var baseline = simulate(t, encode(t, child), "inside", "")
	var original = simulate(t, encode(t, main), nil, "", sample(t, 1, baseline))
	original.Shown = slices.Insert(original.Shown, 1, baseline.Shown...)
	var data, _ = join(t, "embed", main, child)
	var got = simulate(t, data, nil, "")
	equalRun(t, original, got)
	if len(baseline.Effects) != 1 || len(got.Effects) != 1 || baseline.Effects[0].Do != got.Effects[0].Do || baseline.Effects[0].Details != got.Effects[0].Details {
		t.Fatal("clipboard effect changed")
	}
}

func TestMenuOrderAndCancellation(t *testing.T) {
	var a = doc("Alpha", stop("first"))
	var b = doc("Beta", stop("second"))
	a.Title = "א"
	b.Title = "ב"
	var data, _ = join(t, "menu", b, a)
	if got := simulate(t, data, nil, "א"); got.Output != "first" || got.Shown[0] != "Menu: Together [ב | א]" {
		t.Fatal(got)
	}
	var report, err = debug.Debug(debug.Options{Plist: data, Scenarios: []debug.Scenario{{CancelAt: "Together"}}})
	if err != nil || len(report.Runs) == 0 || !report.Runs[0].Cancelled || report.Runs[0].Output != "" {
		t.Fatal("menu cancellation changed")
	}
}
