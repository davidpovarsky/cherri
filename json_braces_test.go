package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func TestJSONBraces(t *testing.T) {
	const common = `getDictionary("{\"model\":\"test\"}")
getDictionary("{}")
getDictionary("{ }")
getDictionary("{\"a\":[{}, {\"b\":[\"🍒שלום\"]}]}")
`
	for _, tc := range []struct{ mode, more, invalid string }{
		{"legacy", `getDictionary('{"x":"{Clipboard}"}')
getDictionary("\{\"model\":\"test\"\}")
const name = text("ok")
show("🍒אב{}{name} {\"a\":[{\"b\":\"{name}\"}]} x{2,4}y{3}")
`, `show("{\"k\":\"{missing}\"}")`},
		{"v2", `getDictionary(r"""{"x":"{Clipboard}"}""")
getDictionary("""{"model":"test"}""")
let name = text("ok")
show(f"🍒אב{{}}{name} {{\"a\":[{{\"b\":\"{name}\"}}]}} x{{2,4}}y{{3}}")
`, `show(f"{{}}{missing}")`},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			var legacy = tc.mode == "legacy"
			var root, err = compileHybridSource(common+tc.more, legacy)
			if err != nil {
				t.Fatal(err)
			}
			var inputs []string
			var producer string
			var texts = make(map[string]any)
			var shown map[string]any
			for _, raw := range root["WFWorkflowActions"].([]any) {
				var action = raw.(map[string]any)
				var params = p15Param(action)
				switch action["WFWorkflowActionIdentifier"] {
				case "is.workflow.actions.detect.dictionary":
					var ref = params["WFInput"].(map[string]any)["Value"].(map[string]any)
					var input, err = p15LiteralText(texts[ref["OutputUUID"].(string)])
					if err != nil {
						t.Fatal(err)
					}
					inputs = append(inputs, input)
				case "is.workflow.actions.gettext":
					producer, _ = params["UUID"].(string)
					texts[producer] = params["WFTextActionText"]
				case "is.workflow.actions.showresult":
					shown = params["Text"].(map[string]any)["Value"].(map[string]any)
				}
			}
			var want = []string{`{"model":"test"}`, "{}", "{ }", `{"a":[{}, {"b":["🍒שלום"]}]}`, `{"x":"{Clipboard}"}`, `{"model":"test"}`}
			if !reflect.DeepEqual(inputs, want) {
				t.Fatalf("got %q, want %q", inputs, want)
			}
			var refs, _ = shown["attachmentsByRange"].(map[string]any)
			if shown["string"] != "🍒אב{}\ufffc {\"a\":[{\"b\":\"\ufffc\"}]} x{2,4}y{3}" || len(refs) != 2 || producer == "" {
				t.Fatal(shown)
			}
			for _, key := range []string{"{6, 1}", "{20, 1}"} {
				if ref, ok := refs[key].(map[string]any); !ok || ref["Type"] != "ActionOutput" || ref["OutputUUID"] != producer {
					t.Fatal(refs)
				}
			}
			if _, err := compileHybridSource(tc.invalid+"\n", legacy); err == nil || !strings.Contains(err.Error(), "missing") {
				t.Fatalf("undefined reference: %v", err)
			}
			p15NativeImportRoundTrip(t, tc.mode+"-braces", root)
		})
	}
}

func TestOneJSONBraces(t *testing.T) {
	var data, report = oneRun(t, `const a = getDictionary('{"model":"test"}')
const b = getDictionary("\{\"a\":[\{\}, \{\"b\":[\"🍒שלום\"]\}]\}")
show(getText(require(a["model"])))
show(present(b["a"]))
const name = "ok"
show("🍒אב\{\}{name} \{\"x\":\"{name}\"\} x\{2,4\}")
show('{"x":"{missing}"} {} { } y{3}')`)
	var want = []string{"Show: test", "Show: 1", `Show: 🍒אב{}ok {"x":"ok"} x{2,4}`, `Show: {"x":"{missing}"} {} { } y{3}`}
	if !reflect.DeepEqual(report.Runs[0].Shown, want) {
		t.Fatal(report.Runs[0].Shown)
	}
	var root, err = decodeShortcutRawMap(data)
	if err != nil {
		t.Fatal(err)
	}
	p15NativeImportRoundTrip(t, "one-braces", root)

	// Unescaped braces in One require an expression, even in a JSON argument.
	for _, src := range []string{`getDictionary("{}")`, `getDictionary("{ }")`, `getDictionary("{\"model\":\"test\"}")`, `show("\{\}{missing}")`} {
		var tree = one.Parse(source.NewFile("main.cherri", "main.cherri", 1, src))
		if data, _, issues := compileOne(tree, BuildProfileRelease); len(data) != 0 || len(issues) == 0 {
			t.Errorf("expected rejection of %s", src)
		}
	}
}

func TestJSONBracesLiteralMarker(t *testing.T) {
	var actions = compileDebugFixture(t, "@s = \"ok\"\nshow(\"🍒{}\ufffc{@s}\")\n", true)
	var body = actions[2].WFWorkflowActionParameters["Text"].(map[string]any)["Value"].(map[string]any)
	var refs = body["attachmentsByRange"].(map[string]any)
	if body["string"] != "🍒{}\ufffc\ufffc" || len(refs) != 1 || refs["{5, 1}"] == nil {
		t.Fatal(body)
	}
}
