package main

import "testing"

func TestJSONBraces(t *testing.T) {
	for input, want := range map[string]string{
		`"{\"model\":\"test\"}"`:          `{"model":"test"}`,
		`"{}"`:                            "{}",
		`"{ }"`:                           "{ }",
		`'{"key":"{Clipboard}"}'`:         `{"key":"{Clipboard}"}`,
		`"\{\"key\":\"\{Clipboard\}\"\}"`: `{"key":"{Clipboard}"}`,
		`"{ \"a\": [{\"b\":[{},\"שלום🍒\"]}]}"`: `{ "a": [{"b":[{},"שלום🍒"]}]}`,
	} {
		t.Run(input, func(t *testing.T) {
			var a = compiledActions(t, "getDictionary("+input+")\n")
			var producer = requireAction(t, a[0], "gettext")
			var input = requireAction(t, a[1], "detect.dictionary")["WFInput"]
			requireLink(t, producer, input.(plistMap)["Value"].(plistMap))
			var value = producer["WFTextActionText"]
			if token, ok := value.(plistMap); ok {
				var body = token["Value"].(plistMap)
				if refs, _ := body["attachmentsByRange"].(plistMap); len(refs) != 0 {
					t.Fatal(body)
				}
				value = body["string"]
			}
			if value != want {
				t.Fatalf("got %v, want %s", value, want)
			}
		})
	}
	rejectSource(t, `show("{\"x\":\"{missing}\"}")`, "Undefined inline reference 'missing'")
	rejectSource(t, `show("{\"x\":{}}{@missing}")`, "Undefined inline variable reference 'missing'")
}

func TestJSONBracesRoundTrip(t *testing.T) {
	const src = `@s = "ok"
show("🍒אב{}{@s} {\"a\":[{\"b\":\"{@s}\"}]} x{2,4}y{3}")
`
	for _, a := range [][]plistMap{compiledActions(t, src), recompiledActions(t, src)} {
		var text = requireAction(t, a[2], "showresult")["Text"]
		var body = text.(plistMap)["Value"].(plistMap)
		if body["string"] != "🍒אב{}\ufffc {\"a\":[{\"b\":\"\ufffc\"}]} x{2,4}y{3}" || len(body["attachmentsByRange"].(plistMap)) != 2 {
			t.Fatal(body)
		}
		requireVariable(t, textRef(text, 6), "s")
		requireVariable(t, textRef(text, 20), "s")
	}
}

func TestJSONBracesNumericNames(t *testing.T) {
	// Both compatibility grammars allow digits at the start of a name.
	var a = compiledActions(t, `const 2way = text("a")
@3 = "b"
const 4 = text("c")
show("{2way} {@3} {4} x{5}")
`)
	type dict = map[string]any
	var body = a[len(a)-1]["WFWorkflowActionParameters"].(dict)["Text"].(dict)["Value"].(dict)
	if body["string"] != "\ufffc \ufffc \ufffc x{5}" {
		t.Fatal(body)
	}
}

func TestJSONBracesBeforeNumericBinding(t *testing.T) {
	var a = compiledActions(t, `show("x{4}y{5}")
const 4 = text("c")
@5 = "d"
show("{4}{@5}")
`)
	type dict = map[string]any
	var before = a[0]["WFWorkflowActionParameters"].(dict)["Text"].(dict)["Value"].(dict)
	var after = a[len(a)-1]["WFWorkflowActionParameters"].(dict)["Text"].(dict)["Value"].(dict)
	var refs = after["attachmentsByRange"].(dict)
	var uuid = a[1]["WFWorkflowActionParameters"].(dict)["UUID"]
	if before["string"] != "x{4}y{5}" || after["string"] != "\ufffc\ufffc" ||
		uuid == nil || refs["{0, 1}"].(dict)["OutputUUID"] != uuid || refs["{1, 1}"].(dict)["VariableName"] != "5" {
		t.Fatalf("before %v, after %v", before, after)
	}
}
