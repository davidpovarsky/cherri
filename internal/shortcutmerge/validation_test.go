package shortcutmerge

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"howett.net/plist"
)

func decode(t *testing.T, b []byte) dict {
	t.Helper()
	var root dict
	if _, err := plist.Unmarshal(b, &root); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRefusals(t *testing.T) {
	var main = func() Input { return doc("Main", call("Child", "U", nil)) }
	var child = func() Input { return doc("Child", literal("U", "ok"), stop(output("U"))) }
	var block = func(id string, mode int) dict { return action(condition, dict{group: id, "WFControlFlowMode": mode}) }
	var question = func(i int) []any {
		return []any{dict{"ActionIndex": i, "ParameterKey": "WFTextActionText", "DefaultValue": "ok"}}
	}
	var cases = []struct {
		reason string
		change func(*Input, *Input)
	}{
		{"duplicate UUID", func(_, b *Input) { *b = doc("Child", literal("A", "x"), literal("a", "y")) }},
		{"duplicate GroupingIdentifier", func(_, b *Input) { *b = doc("Child", block("G", 0), block("G", 2), block("G", 0), block("G", 2)) }},
		{"mismatched GroupingIdentifier", func(_, b *Input) { *b = doc("Child", block("G", 0), block("H", 2)) }},
		{"unclosed", func(_, b *Input) { *b = doc("Child", block("G", 0)) }},
		{"OutputUUID", func(_, b *Input) { *b = doc("Child", stop(token("🍒", output("lost")))) }},
		{"UTF-16", func(_, b *Input) {
			var v = token("🍒", shortcutInput())
			obj(v["Value"])["string"] = "x\uFFFC"
			*b = doc("Child", stop(v))
		}},
		{"loop depth", func(_, b *Input) { *b = doc("Child", stop(variable("Repeat Index 2"))) }},
		{"ActionIndex", func(_, b *Input) { b.Root[questions] = question(2) }},
		{"replaced call", func(a, _ *Input) { a.Root[questions] = question(0) }},
		{"duplicate import", func(_, b *Input) { b.Root[questions] = append(question(0), question(0)...) }},
		{"triggers", func(_, b *Input) { b.Root["WFWorkflowTriggers"] = []any{dict{}} }},
		{"no-input", func(_, b *Input) {
			b.Root["WFWorkflowNoInputBehavior"] = dict{"Name": "WFWorkflowNoInputBehaviorGetClipboard"}
		}},
		{"input types", func(a, b *Input) {
			*a = doc("Main", call("Child", "X", "arg"))
			b.Root[inputs] = []any{"WFImageContentItem"}
		}},
		{"main input", func(a, _ *Input) { a.Root[inputs] = []any{"WFGenericFileContentItem"} }},
		{"unproved call input", func(a, _ *Input) { *a = doc("Main", call("Child", "X", shortcutInput())) }},
		{"output classes", func(_, b *Input) { b.Root[outputs] = []any{"WFStringContentItem"} }},
		{"conflicting opaque", func(a, b *Input) { a.Root["Custom"] = true; b.Root["Custom"] = false }},
		{"client version", func(a, b *Input) {
			a.Root["WFWorkflowClientVersion"] = "2"
			b.Root["WFWorkflowClientVersion"] = "later"
		}},
		{"cycle", func(_, b *Input) { *b = doc("Child", call("Main", "X", nil)) }},
		{"cycle", func(_, b *Input) { *b = doc("Child", call("Child", "X", nil)) }},
		{"Run Self", func(_, b *Input) { *b = doc("Child", action(run, dict{"WFWorkflow": dict{"isSelf": true}})) }},
		{"dynamic", func(_, b *Input) { *b = doc("Child", action(run, dict{"WFWorkflowName": variable("name")})) }},
		{"duplicate shortcut", func(_, b *Input) { b.Name = "MAIN" }},
		{"recursive", func(_, b *Input) { *b = doc("Child", call("Together", "A", nil)) }},
		{"unknown run options", func(a, _ *Input) { obj(obj(list(a.Root[actions])[0])[params])["Extra"] = true }},
		{"not reachable", func(_, b *Input) { b.Name = "Other" }},
	}
	for _, tc := range cases {
		t.Run(tc.reason, func(t *testing.T) {
			var a, b = main(), child()
			tc.change(&a, &b)
			var data, r, err = Merge(Request{Mode: "embed", Name: "Together", Inputs: []Input{a, b}})
			if data != nil || err == nil || !strings.Contains(r.Error, tc.reason) {
				t.Fatalf("expected %q, got %s", tc.reason, r)
			}
		})
	}
}

func TestOpaqueValuesMetadataAndPrivacy(t *testing.T) {
	var descriptor = dict{"BundleIdentifier": "org.example.app", "UUID": "same", "OutputUUID": "not a reference", "Data": []byte{0, 0xff, 4}}
	var secretText = "sk-syntheticPrivateValue12345678"
	var ref = output("same")
	obj(ref["Value"])["Aggrandizements"] = []any{dict{"Type": "WFDictionaryValueVariableAggrandizement", "DictionaryKey": "same", "Extra": output("same")}}
	var app = action("org.example.app.Intent", dict{"AppIntentDescriptor": descriptor, "URL": "https://person:pass@example.org/path?token=" + secretText, "Opaque": token("🍒", ref), "Literal": "same", "Nested": []any{dict{group: "block"}}})
	app["Future"] = []byte{0, 1, 0xff}
	var child = doc("Child", literal("same", "x"), action(condition, dict{group: "block", "WFControlFlowMode": 0, "WFCondition": 100, "WFInput": ref}), app, action(condition, dict{group: "block", "WFControlFlowMode": 2}), call("External", "next", nil))
	var main = doc("Main", literal("block", "collision"), call("Child", "same", nil))
	main.Root["WFWorkflowIcon"] = dict{"Icon": 1}
	main.Root["WFWorkflowClientVersion"] = "9.1"
	main.Root["WFWorkflowTriggers"] = []any{dict{"Trigger": "example"}}
	child.Root["WFWorkflowClientVersion"] = "10.0"
	child.Root["WFWorkflowIcon"] = dict{"Icon": 2}
	child.Root["FutureHeader"] = []byte{1, 2}
	var data, r = join(t, "embed", main, child)
	var root = decode(t, data)
	if root["WFWorkflowClientVersion"] != "10.0" || !equivalent(root["WFWorkflowIcon"], main.Root["WFWorkflowIcon"]) || !equivalent(root["WFWorkflowTriggers"], main.Root["WFWorkflowTriggers"]) || !equivalent(root["FutureHeader"], child.Root["FutureHeader"]) {
		t.Fatal("metadata lost")
	}
	var d = r.Inputs[1]
	var report, _ = json.Marshal(r)
	if !d.PossibleKey || strings.Contains(r.String()+string(report), secretText) || !slices.Equal(d.Hosts, []string{"example.org"}) || !slices.Contains(d.Apps, "org.example.app") || !slices.Contains(d.Sensitive, run) || !slices.Equal(d.External, []string{"External"}) {
		t.Fatal("privacy or dependencies")
	}
	var found, external bool
	var newID, newGroup string
	for _, v := range list(root[actions]) {
		var a = obj(v)
		var f = obj(a[params])
		if f["WFTextActionText"] == "x" {
			newID = str(f["UUID"])
		}
		if f["WFWorkflowName"] == "External" {
			external = equivalent(a, list(child.Root[actions])[4])
		}
		if a[identifier] == condition && integer(f["WFControlFlowMode"]) == 0 {
			newGroup = str(f[group])
		}
		if a[identifier] != app[identifier] {
			continue
		}
		found = true
		if newID == "" || newID == "same" || newGroup == "block" || !equivalent(f["AppIntentDescriptor"], descriptor) || !equivalent(a["Future"], app["Future"]) || f["Literal"] != "same" || obj(list(f["Nested"])[0])[group] != newGroup {
			t.Fatal("opaque field or group changed")
		}
		var attachment = obj(obj(obj(obj(f["Opaque"])["Value"])["attachmentsByRange"])["{2, 1}"])
		var ag = obj(list(attachment["Aggrandizements"])[0])
		if attachment["OutputUUID"] != newID || obj(obj(ag["Extra"])["Value"])["OutputUUID"] != newID || ag["DictionaryKey"] != "same" {
			t.Fatal("deep reference changed")
		}
	}
	if !found || !external || obj(ref["Value"])["OutputUUID"] != "same" {
		t.Fatal("lost action or modified input")
	}
}

func TestRepositoryFixture(t *testing.T) {
	var raw, err = os.ReadFile("../../tests/decomp-me.plist")
	if err != nil {
		t.Fatal(err)
	}
	var root = decode(t, raw)
	var data, _ = join(t, "menu", Input{Name: "First", Root: root}, Input{Name: "Second", Root: root})
	var m = module{Input: Input{Root: decode(t, data)}, detail: &Detail{}, slots: map[int][]dict{}, producers: map[string]int{}}
	m.body = list(m.Root[actions])
	if err := m.validate(); err != nil {
		t.Fatal(err)
	}
}

func TestSkillCommands(t *testing.T) {
	var file, err = os.ReadFile("../../skills/cherri-shortcuts/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	for _, name := range []string{"one.cherri", "two.plist", "main.cherri", "child.json"} {
		if err := os.WriteFile(name, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var loader = func(path, edition string, raw []byte) (dict, error) {
		if path == "main.cherri" {
			return doc("Main", call("Child", "X", nil)).Root, nil
		}
		return doc(path, literal("A", "x")).Root, nil
	}
	var count int
	for _, line := range strings.Split(string(file), "\n") {
		if !strings.HasPrefix(line, `"$CHERRI_BIN" merge `) {
			continue
		}
		count++
		var stdout, stderr bytes.Buffer
		if status := CLI(strings.Fields(line)[2:], loader, &stdout, &stderr); status != 0 {
			t.Fatalf("invalid skill command %q: %s %s", line, stdout.String(), stderr.String())
		}
		if strings.Contains(line, "--check") {
			if !json.Valid(stdout.Bytes()) {
				t.Fatal("expected a machine-readable check")
			}
			if _, err := os.Stat("Library.shortcut"); !os.IsNotExist(err) {
				t.Fatal("check wrote output")
			}
		}
	}
	if count != 5 {
		t.Fatalf("expected five skill commands, got %d", count)
	}
	for _, suffix := range []string{"", ".txt", ".json"} {
		if _, err := os.Stat("Library.shortcut" + suffix); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMenuRefusals(t *testing.T) {
	var a, b = doc("A", literal("X", "a")), doc("B", literal("X", "b"))
	for _, tc := range []struct {
		field  string
		value  any
		reason string
	}{
		{inputs, []any{"WFImageContentItem"}, "accepted types"},
		{"WFWorkflowNoInputBehavior", dict{"Name": "WFWorkflowNoInputBehaviorGetClipboard"}, "no-input"},
		{"WFWorkflowTriggers", []any{dict{}}, "triggers"},
	} {
		b.Root[tc.field] = tc.value
		if data, r, err := Merge(Request{Mode: "menu", Name: "Together", Inputs: []Input{a, b}}); err == nil || data != nil || !strings.Contains(r.Error, tc.reason) {
			t.Fatal(tc.reason)
		}
		delete(b.Root, tc.field)
	}
	b.Title = "A"
	if _, r, err := Merge(Request{Mode: "menu", Name: "Together", Inputs: []Input{a, b}}); err == nil || !strings.Contains(r.Error, "duplicate menu") {
		t.Fatal("duplicate title")
	}
}

func TestImportQuestionOrder(t *testing.T) {
	var child = doc("Child", literal("A", "a"), literal("B", "b"))
	child.Root[questions] = []any{dict{"ActionIndex": 1, "ParameterKey": "WFTextActionText", "DefaultValue": "second"}, dict{"ActionIndex": 0, "ParameterKey": "WFTextActionText", "DefaultValue": "first"}}
	var main = doc("Main", call("Child", "C", nil), literal("A", "parent"))
	main.Root[questions] = []any{dict{"ActionIndex": 1, "ParameterKey": "WFTextActionText", "DefaultValue": "parent default"}}
	var data, _ = join(t, "embed", main, child)
	var root = decode(t, data)
	var qs = list(root[questions])
	if len(qs) != 3 {
		t.Fatal("lost setup slots")
	}
	for i, want := range []string{"parent", "b", "a"} {
		var q = obj(qs[i])
		var pos = integer(q["ActionIndex"])
		if obj(obj(list(root[actions])[pos])[params])["WFTextActionText"] != want || q["DefaultValue"] != []string{"parent default", "second", "first"}[i] {
			t.Fatal("question order or target changed")
		}
	}
}
