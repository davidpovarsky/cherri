package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// Follow the actual call dictionary through Run Self, the matching branch
// and the result conversion. An unrelated output in the header proves nothing.
func requireDispatch(t *testing.T, a []plistMap, name string) []plistMap {
	t.Helper()
	n := len(a)
	call := requireAction(t, a[n-4], "dictionary")
	fields := fieldsOf(t, call)
	if fields["function"]["WFValue"].(plistMap)["Value"].(plistMap)["string"] != name {
		t.Fatalf("wrong callee: %v", fields)
	}
	run := requireAction(t, a[n-3], "runworkflow")
	if run["WFWorkflow"].(plistMap)["isSelf"] != true {
		t.Fatal(run)
	}
	requireLink(t, call, run["WFInput"].(plistMap)["Value"].(plistMap))
	result := requireAction(t, a[n-2], "gettext")
	requireLink(t, run, textRef(result["WFTextActionText"], 0))
	requireLink(t, result, textRef(requireAction(t, a[n-1], "showresult")["Text"], 0))
	var key, selector plistMap
	for i, action := range a {
		p := paramsOf(action)
		if p["WFDictionaryKey"] == "function" {
			key = requireAction(t, action, "getvalueforkey")
		}
		if p["CustomOutputName"] == "_cherri_function_name" {
			selector = requireAction(t, action, "gettext")
			requireLink(t, key, textRef(selector["WFTextActionText"], 0))
		}
		if p["WFConditionalActionString"] != name || p["WFCondition"] != uint64(4) {
			continue
		}
		requireLink(t, selector, p["WFInput"].(plistMap)["Variable"].(plistMap)["Value"].(plistMap))
		for j := i + 1; j < n; j++ {
			if paramsOf(a[j])["GroupingIdentifier"] == p["GroupingIdentifier"] {
				return a[i+1 : j]
			}
		}
	}
	t.Fatalf("no dispatch branch for invoked function %q", name)
	return nil
}

func TestIndexArithmetic(t *testing.T) {
	for _, tc := range []struct{ body, index string }{
		{"@v += i", "Repeat Index"}, {"@v += RepeatIndex", "Repeat Index"},
		{"repeat n for 1 {\n@v += n\n}", "Repeat Index 2"},
	} {
		a := compiledActions(t, "@xs = [7,8]\n@v = 0\nfor n,i in @xs {\n"+tc.body+"\n@v += n\n}\nshow(\"{@v}\")\n")
		var operands []any
		for i, x := range a {
			if x["WFWorkflowActionIdentifier"] != "is.workflow.actions.math" {
				continue
			}
			p := paramsOf(x)
			if p["WFMathOperation"] != "+" {
				t.Fatal(p)
			}
			requireVariable(t, p["WFInput"].(plistMap)["Value"].(plistMap), "v")
			operands = append(operands, p["WFMathOperand"].(plistMap)["Value"].(plistMap)["VariableName"])
			set := requireAction(t, a[i+1], "setvariable")
			if set["WFVariableName"] != "v" {
				t.Fatal(set)
			}
			requireLink(t, p, set["WFInput"].(plistMap)["Value"].(plistMap))
		}
		if !reflect.DeepEqual(operands, []any{tc.index, "Repeat Item"}) {
			t.Errorf("%s: %v", tc.body, operands)
		}
		requireVariable(t, textRef(paramsOf(a[len(a)-1])["Text"], 0), "v")
	}
}

func TestTextAttachmentRoundTrip(t *testing.T) {
	src := `show("\{Clipboard\}{CurrentDate}")
show("\{Clipboard\}")
show("😄\\{CurrentDate}\{x\}")
`
	for _, a := range [][]plistMap{compiledActions(t, src), recompiledActions(t, src)} {
		for i, want := range []string{"{Clipboard}￼", "{Clipboard}", "😄\\￼{x}"} {
			value := requireAction(t, a[i], "showresult")["Text"].(plistMap)["Value"].(plistMap)
			refs, _ := value["attachmentsByRange"].(plistMap)
			offset := []string{"{11, 1}", "", "{3, 1}"}[i]
			if value["string"] != want || offset == "" && len(refs) != 0 || offset != "" && (len(refs) != 1 || !reflect.DeepEqual(refs[offset], plistMap{"Type": "CurrentDate"})) {
				t.Fatal(value)
			}
		}
	}
}

func TestAppendEscapes(t *testing.T) {
	a := compiledActions(t, `@s = "p"
@s += "\\\\"
@s += "😄\\\\{CurrentDate}"
show("{@s}")
`)
	for i, want := range []string{"￼\\\\", "￼😄\\\\￼"} {
		p := requireAction(t, a[2+i*2], "gettext")
		value := p["WFTextActionText"].(plistMap)["Value"].(plistMap)
		requireVariable(t, textRef(p["WFTextActionText"], 0), "s")
		if value["string"] != want || len(value["attachmentsByRange"].(plistMap)) != i+1 {
			t.Fatal(value)
		}
		if i == 1 && textRef(p["WFTextActionText"], 5)["Type"] != "CurrentDate" {
			t.Fatal(value)
		}
		requireLink(t, p, paramsOf(a[3+i*2])["WFInput"].(plistMap)["Value"].(plistMap))
	}
}

func TestGuardedListRead(t *testing.T) {
	const head = "const n = 0\nif "
	const read = " {\ngetListItem(list(\"x\"),n)\n}\n"
	for _, expr := range []string{"n == 0 && n < 1", "n > 0 || n == 0", "n == 0 || ShortcutInput"} {
		warnAt(t, head+expr+read, "List index starts at 1", "3:23")
	}
	for _, expr := range []string{"n != 0 && n < 1", "n > 0 || n != 0", "n == 0 && ShortcutInput", "ShortcutInput"} {
		a := compiledActions(t, head+expr+read)
		var got bool
		for _, x := range a {
			if x["WFWorkflowActionIdentifier"] == "is.workflow.actions.getitemfromlist" {
				requireLink(t, paramsOf(a[0]), paramsOf(x)["WFItemIndex"].(plistMap)["Value"].(plistMap))
				got = true
			}
		}
		if !got {
			t.Fatal(expr)
		}
	}
}

func TestLiteralEachExit(t *testing.T) {
	const src = "function f(): text {\nfor x in list(\"ok\") {\noutput(x)\n}\n}\nconst r = f()\nshow(\"{r}\")\n"
	body := requireDispatch(t, compiledActions(t, src), "f")
	list := requireAction(t, body[0], "list")
	if !reflect.DeepEqual(list["WFItems"], []any{plistMap{"WFItemType": uint64(0), "WFValue": "ok"}}) {
		t.Fatal(list)
	}
	loop := requireAction(t, body[1], "repeat.each")
	requireLink(t, list, loop["WFInput"].(plistMap)["Value"].(plistMap))
	requireVariable(t, textRef(requireAction(t, body[2], "output")["WFOutput"], 0), "Repeat Item")
	warnAt(t, strings.Replace(src, `list("ok")`, "ShortcutInput", 1), "output(value)", "1:1")
}

func TestRunSelfOptionalInput(t *testing.T) {
	a := compiledActions(t, "runSelf(nil)\nrunSelf(ShortcutInput)\n")
	p := requireAction(t, a[0], "runworkflow")
	if _, has := p["WFInput"]; has || p["WFWorkflow"].(plistMap)["isSelf"] != true {
		t.Fatal(p)
	}
	if paramsOf(a[1])["WFInput"].(plistMap)["Value"].(plistMap)["Type"] != "ExtensionInput" {
		t.Fatal(a[1])
	}
}

func TestSharingPredicates(t *testing.T) {
	src, err := os.ReadFile("tests/sharing.cherri")
	if err != nil {
		t.Fatal(err)
	}
	a := compiledActions(t, string(src))
	for i, key := range []string{"displayName", "body"} {
		p := paramsOf(a[i])
		if a[i]["WFWorkflowActionIdentifier"] != "com.apple.MobileSMS."+[]string{"ConversationEntity", "MessageEntity"}[i] || p["WFContentItemInputParameter"] != "Library" {
			t.Fatal(p)
		}
		predicates := p["WFContentItemFilter"].(plistMap)["Value"].(plistMap)["WFActionParameterFilterTemplates"].([]any)
		if len(predicates) != 1 || predicates[0].(plistMap)["Property"] != key || predicates[0].(plistMap)["Values"].(plistMap)["String"] != "Cherri" || predicates[0].(plistMap)["Operator"] != uint64(4) {
			t.Fatal(predicates)
		}
	}
	for _, name := range []string{"findMessage", "findConversation"} {
		rejectSource(t, name+"(\"Cherri\", nil)\n", "Library")
	}
}

func TestShortcutSearchFolder(t *testing.T) {
	rejectSource(t, `searchShortcuts()`+"\n", "Missing required 1st argument 'query'")
	src, err := os.ReadFile("tests/shortcuts.cherri")
	if err != nil {
		t.Fatal(err)
	}
	a := compiledActions(t, string(src))
	search := a[len(a)-1]
	p := paramsOf(search)
	if _, has := p["folder"]; has || search["WFWorkflowActionIdentifier"] != "com.apple.shortcuts.SearchShortcutsAction" || p["searchPhrase"] != "Cherri" {
		t.Fatal(search)
	}
	explicit := compiledActions(t, `searchShortcuts("Cherri", ShortcutInput)`+"\n")
	if paramsOf(explicit[0])["folder"].(plistMap)["Value"].(plistMap)["Type"] != "ExtensionInput" {
		t.Fatal(explicit)
	}
}

func TestOmittedNativeParameters(t *testing.T) {
	a := compiledActions(t, `getListItem(list("a"), nil)
output(nil)
`)
	if len(a) != 3 {
		t.Fatal(a)
	}
	list := requireAction(t, a[0], "list")
	if !reflect.DeepEqual(list["WFItems"], []any{plistMap{"WFItemType": uint64(0), "WFValue": "a"}}) {
		t.Fatal(list)
	}
	read := requireAction(t, a[1], "getitemfromlist")
	if _, has := read["WFItemIndex"]; has || read["WFItemSpecifier"] != "Item At Index" {
		t.Fatal(read)
	}
	requireLink(t, list, read["WFInput"].(plistMap)["Value"].(plistMap))
	if _, has := requireAction(t, a[2], "output")["WFOutput"]; has {
		t.Fatal(a[2])
	}
	warnAt(t, "function f(): text {\noutput(nil)\n}\nconst r = f()\n", "output(value)", "1:1")
}

func TestFinderFilterRoundTrip(t *testing.T) {
	const src = `findMessage("cat")
findConversation("cat")
findMessage("Library", {"compound":"any","predicates":[{"property":"subject","operator":99,"value":"cat"}]})
findConversation("Library", {"compound":"all","displayName":"A","dateLastActive":"B"})
findMessage("Library", {"WFSerializationType":"WFContentPredicateTableTemplate","WFCompoundType":"0","Value":{"WFActionParameterFilterPrefix":1,"WFActionParameterFilterTemplates":[{"Property":"subject"},{"Property":"body"}]}})
findConversation("Library", {"WFSerializationType":"WFContentPredicateTableTemplate","WFCompoundType":"1","Value":{"WFActionParameterFilterPrefix":1,"WFActionParameterFilterTemplates":[{"Property":"displayName"},{"Property":"dateLastActive"}]}})
findConversation("Library", {"WFSerializationType":"WFContentPredicateTableTemplate","WFCompoundType":"0","Value":{"WFActionParameterFilterPrefix":1,"WFActionParameterFilterTemplates":[{"Property":"displayName"},{"Property":"dateLastActive"}]}})
findMessage("Library", {"WFSerializationType":"WFContentPredicateTableTemplate","WFCompoundType":"1","Value":{"WFActionParameterFilterPrefix":1,"WFActionParameterFilterTemplates":[{"Property":"subject"},{"Property":"body"}]}})
`
	var before, after = compiledActions(t, src), recompiledActions(t, src)
	if len(before) != 8 || !reflect.DeepEqual(before, after) {
		t.Fatalf("search changed on import: %#v -> %#v", before, after)
	}
	for i, mode := range []string{"0", "1"} {
		generated := paramsOf(before[2+i])
		if _, exists := generated["WFContentItemFilter"].(plistMap)["WFCompoundType"]; exists || generated["WFCompoundType"] != mode {
			t.Fatal(generated)
		}
		for _, index := range []int{4 + i, 6 + i} {
			raw := paramsOf(before[index])
			if raw["WFContentItemFilter"].(plistMap)["WFCompoundType"] != mode || raw["WFCompoundType"] != mode {
				t.Fatal(raw)
			}
		}
	}
}

func TestFinderSetupReference(t *testing.T) {
	for _, name := range []string{"findMessage", "findConversation"} {
		a := compiledActions(t, "#question q \"Q\" \"test\"\n"+name+"(q)\n")
		p := requireAction(t, a[0], "gettext")
		if p["WFTextActionText"] != "test" || paramsOf(a[1])["WFContentItemInputParameter"] != "Library" {
			t.Fatal(a)
		}
		pred := paramsOf(a[1])["WFContentItemFilter"].(plistMap)["Value"].(plistMap)["WFActionParameterFilterTemplates"].([]any)[0].(plistMap)
		requireLink(t, p, textRef(pred["Values"].(plistMap)["String"], 0))
	}
}
