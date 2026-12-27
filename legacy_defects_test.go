package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestLegacyInvalidSource(t *testing.T) {
	for _, tc := range []struct{ id, src, want string }{
		{"B05/digit", "const 2x = \"ok\"\noutput(\"{2x}\")", "identifier"},
		{"B07/nil", "const x = nil ?? \"x\"\noutput(\"{x}\")", "nil"},
		{"B07/list", "const xs = [\"a\",\"b\"] // note\noutput(\"{xs}\")", "cannot be constants"},
		{"B07/block", "const xs = [] /* note */", "cannot be constants"},
		{"B12/type", "rawAction(\"test\", 3)", "dictionary"},
		{"B12/dynamic", "const args = getDictionary(ShortcutInput)\nrawAction(\"is.workflow.actions.nothing\", args)", "dictionary"},
		{"B19/fallthrough", "function greet(text a): text {\ntext(\"ignored\")\n}\noutput(greet(\"hi\"))", "output"},
		{"B19/partial", "function greet(text a): text {\nif @a {\noutput(\"yes\")\n}\n}\noutput(greet(\"hi\"))", "output"},
		{"B19/loop", "function greet(text a): text {\nrepeat _ for 0 {\noutput(@a)\n}\n}\noutput(greet(\"hi\"))", "output"},
		{"B19/fake", "function greet(text a): text {\n// output(@a)\ntext(\"output(@a)\")\n}\noutput(greet(\"hi\"))", "output"},
		{"B19/nil", "function greet(text a): text {\noutput(nil)\n}\noutput(greet(\"hi\"))", "output"},
		{"B21/zero", "const x = 1 / 0\noutput(\"{x}\")", "zero"},
		{"B21/float", "const x = 2 / 0.0", "zero"},
		{"B21/compound", "@x = 3\n@x /= 0", "zero"},
		{"B22/bound", "@a = [\"a\",\"b\"]\nconst x = getListItem(@a, 0)", "1"},
		{"B22/inline", "const x = getListItem([\"a\",\"b\"], 0)", "1"},
		{"B22/past", "@a = [\"a\",\"b\"]\nconst x = getListItem(@a, 3)", "2"},
		{"B22/constant", "const pos = 0\nconst x = getListItem([\"a\"], pos)", "1"},
		{"B22/call", "const xs = list(\"a\",\"b\")\noutput(getListItem(xs, 3))", "length 2"},
		{"B22/position", "@a = [\"a\"]\n@i = 0\noutput(getListItem(@a, @i))", "start at 1"},
		{"B23/bare", "#declare x\noutput(\"{x}\")", "assign"},
		{"B23/unset", "#declare x\noutput(@x)", "assign"},
		{"B23/inline", "#declare x\noutput(\"{@x}\")", "assign"},
		{"B23/partial", "#declare x\nif ShortcutInput {\n@x = \"ok\"\n}\noutput(@x)", "assign"},
		{"B28/duplicate", `const x = {"k":"v","k":"w"}`, "duplicate"},
		{"B28/escaped", `const x = {"k":1,"\u006b":2}`, "duplicate"},
		{"B28/nested", `@x = [{"a":{"k":1,"k":2}}]`, "duplicate"},
		{"B28/raw", `rawAction("test", {"k":1,"k":2})`, "duplicate"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			switch tc.id {
			case "B19/fallthrough", "B19/partial", "B19/loop", "B19/fake", "B19/nil", "B22/past", "B22/constant", "B22/call", "B22/position", "B23/partial", "B23/bare", "B23/unset", "B23/inline":
				read := captureStdout(t)
				workflow, err := compileLegacySourceToRawMapInMemory(tc.src + "\n")
				msg := read()
				if err != nil || len(workflow) == 0 || !strings.Contains(msg, "Warning:") || !strings.Contains(strings.ToLower(msg), tc.want) {
					t.Fatalf("expected workflow and %q warning, got %v %q", tc.want, err, msg)
				}
				return
			}
			_, err := compileLegacySourceToRawMapInMemory(tc.src + "\n")
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.want) || strings.Contains(err.Error(), "interface conversion") {
				t.Fatalf("expected %q diagnostic, got %v", tc.want, err)
			}
		})
	}
}

func TestLegacyNeighbourForms(t *testing.T) {
	for name, src := range map[string]string{
		"B07/mutable":       "@xs = [\"a\",\"b\"] // note\noutput(@xs)",
		"B07/empty":         "@x = nil\nif !@x {\noutput(\"empty\")\n}",
		"B19/early":         "function greet(text a): text {\nif @a {\noutput(\"yes\")\n}\noutput(\"no\")\n}\noutput(greet(\"hi\"))",
		"B19/default":       "function greet(text a = \"guest\"): text {\noutput(\"{@a}\")\n}\noutput(greet())",
		"B19/void":          "function greet(text a) {\ntext(\"hi\")\n}\ngreet(\"hi\")",
		"B19/both":          "function greet(text a): text {\nif @a {\noutput(\"yes\")\n} else {\noutput(\"no\")\n}\n}\noutput(greet(\"hi\"))",
		"B21/nonzero":       "const x = 2 / 0.5\noutput(x)",
		"B21/guard":         "@n = 2\nif @n != 0 {\nconst x = 2 / @n\noutput(x)\n}",
		"B22/append":        "@a = [\"a\",\"b\"]\n@a += \"c\"\noutput(getListItem(@a, 3))",
		"B22/reassign":      "@a = [\"a\"]\n@a = [\"a\",\"b\"]\noutput(getListItem(@a, 2))",
		"B22/index_mutated": "@a = [\"a\"]\n@i = 0\n@i += 1\noutput(getListItem(@a, @i))",
		"B23/write":         "#declare x\n@x = \"ok\"\noutput(@x)",
		"B23/both":          "#declare x\nif ShortcutInput {\n@x = \"yes\"\n} else {\n@x = \"no\"\n}\noutput(@x)",
		"B23/native":        "#declare x\nrawAction(\"is.workflow.actions.setvariable\", {\"WFVariableName\":\"x\",\"WFInput\":\"ok\"})\noutput(@x)",
		"B28/distinct":      `const x = {"k":1,"K":2,"nested":{"k":3}}`,
	} {
		t.Run(name, func(t *testing.T) { compileDebugFixture(t, src+"\n", true) })
	}
}

func TestLegacyRawNilMap(t *testing.T) {
	for _, arg := range []string{"", ", nil", ", {}"} {
		t.Run(arg, func(t *testing.T) {
			a := compileDebugFixture(t, `rawAction("is.workflow.actions.nothing"`+arg+")\n", true)
			if len(a) != 1 || len(a[0].WFWorkflowActionParameters) != 0 {
				t.Fatal(a)
			}
		})
	}
}

func TestLegacyReferenceScannerAgreement(t *testing.T) {
	for _, name := range []string{"שלום", "café", "世界", "a_2"} {
		for _, use := range []string{name, "\"🍒{" + name + "}\""} {
			t.Run(use, func(t *testing.T) {
				a := compileDebugFixture(t, "const "+name+" = \"ok\"\noutput("+use+")\n", true)
				p := a[1].WFWorkflowActionParameters
				wire := fmt.Sprint(p)
				if !strings.Contains(wire, "OutputUUID:"+fmt.Sprint(a[0].WFWorkflowActionParameters["UUID"])) || strings.HasPrefix(use, "\"") && !strings.Contains(wire, "{2, 1}") {
					t.Fatal(wire)
				}
			})
		}
	}
	a := compileDebugFixture(t, "@שלום = \"ok\"\noutput(@שלום)\n", true)
	if !strings.Contains(fmt.Sprint(a[len(a)-1].WFWorkflowActionParameters), "VariableName:שלום") {
		t.Fatal(a)
	}
}

func TestLegacyCoercionOrder(t *testing.T) {
	for _, tc := range []struct {
		expr  string
		first bool
	}{{"@d.dictionary['k']", true}, {"@d['k'].number", false}} {
		a := compileDebugFixture(t, "@d = {\"k\":\"7\"}\noutput("+tc.expr+")\n", true)
		p := fmt.Sprint(a[len(a)-1].WFWorkflowActionParameters)
		c, k := strings.Index(p, "WFCoercionVariableAggrandizement"), strings.Index(p, "DictionaryKey:k")
		if c < 0 || k < 0 || (c < k) != tc.first {
			t.Errorf("%s: %s", tc.expr, p)
		}
	}
}

func TestLegacyBooleanHelperTruthTable(t *testing.T) {
	for _, literal := range []string{"true", "false"} {
		for helper, op := range map[string]string{"isTrue": "==", "isFalse": "!="} {
			for _, pred := range []string{helper + "(x)", "x " + helper} {
				t.Run(literal+"/"+pred, func(t *testing.T) {
					graph := func(condition string) []map[string]any {
						a := compileDebugFixture(t, "const x = "+literal+"\nif "+condition+" {\noutput(\"yes\")\n} else {\noutput(\"no\")\n}\n", true)
						g, err := p15ConditionGraphIdentity(a)
						if err != nil {
							t.Fatal(err)
						}
						return g
					}
					got, want := graph(pred), graph("x "+op+" true")
					if !reflect.DeepEqual(got, want) || !strings.Contains(fmt.Sprint(got), "WFNumberValue:1") {
						t.Errorf("got %v want %v", got, want)
					}
				})
			}
		}
	}
}

func TestLegacyLiteralBraces(t *testing.T) {
	for _, literal := range []string{"v{x + 2}", "{text(x)}", "a{2,3}", "Hello {世界}"} {
		a := compileDebugFixture(t, "const x = 3\noutput(\""+literal+"\")\n", true)
		if !strings.Contains(fmt.Sprint(a[len(a)-1].WFWorkflowActionParameters), literal) {
			t.Fatal(a)
		}
	}
}

func TestLegacyCaseByProducer(t *testing.T) {
	var want []map[string]any
	for _, src := range []string{"const x = \"a\"\nif x", "if text(\"a\")", "if \"a\""} {
		g, err := p15ConditionGraphIdentity(compileDebugFixture(t, src+" == \"A\" {\noutput(\"yes\")\n} else {\noutput(\"no\")\n}\n", true))
		if err != nil {
			t.Fatal(err)
		}
		if want == nil {
			want = g
		} else if !reflect.DeepEqual(g, want) {
			t.Errorf("got %v want %v", g, want)
		}
	}
}

func TestLegacyReviewThree(t *testing.T) {
	for _, decl := range []string{`@猫 = "later"`, `const 猫 = "later"`} {
		actions := compileDebugFixture(t, "show(\"{猫}\")\n"+decl+"\nshow(\"{猫}\")\n", true)
		if actions[0].WFWorkflowActionParameters["Text"] != "{猫}" {
			t.Fatal(actions[0])
		}
		if !strings.Contains(fmt.Sprint(actions[len(actions)-1].WFWorkflowActionParameters), "attachmentsByRange") {
			t.Fatal(actions)
		}
	}
	actions := compileDebugFixture(t, `@p = {"WFOutput":"old"}
@p = {"WFOutput":"new"}
rawAction("is.workflow.actions.output", @p)
`, true)
	if actions[len(actions)-1].WFWorkflowActionParameters["WFOutput"] != "new" {
		t.Fatal(actions)
	}
	for _, src := range []string{`const d={"k":"{x}"}`, `@a=["{x}"]`, `rawAction("is.workflow.actions.output",{"WFOutput":"{x}"})`, `const d={"outer":[{"{x}":"value"}]}`} {
		read := captureStdout(t)
		workflow, err := compileLegacySourceToRawMapInMemory("#declare x\n" + src + "\n")
		msg := read()
		if err != nil || len(workflow) == 0 || !strings.Contains(msg, "Warning:") || !strings.Contains(msg, "Assign @x") {
			t.Fatalf("%s: %v", src, err)
		}
	}
	for _, expr := range []string{"(0)", "((0.0))"} {
		if _, err := compileLegacySourceToRawMapInMemory("const n = 5 / " + expr + "\n"); err == nil || !strings.Contains(err.Error(), "Division by zero") {
			t.Fatal(err)
		}
	}
	compileDebugFixture(t, "const n = 5 / (0 + 2)\n", true)
	for _, helper := range []string{"isTrue", "isFalse"} {
		actions := compileDebugFixture(t, "const b = true\nconst c = b\nconst d = c\nif "+helper+"(d) {\noutput(\"yes\")\n}\n", true)
		graph, err := p15ConditionGraphIdentity(actions)
		if err != nil || !strings.Contains(fmt.Sprint(graph), "WFNumberValue:1") {
			t.Fatalf("missing Boolean operand: %v %v", graph, err)
		}
	}
}
