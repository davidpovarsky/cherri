package lower

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/ir"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func compactWorkflow(t *testing.T, text string, expected ...string) []*ir.NativeActionNode {
	t.Helper()
	var p = syntax.NewParser(source.NewFile("compact", "compact.cherri", 1, text))
	var program = p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	var a = analysis.NewAnalyzer(schema.DefaultRegistry())
	a.Analyze(program)
	if len(expected) != 0 {
		if diagnostics := a.Diagnostics(); len(diagnostics) != 1 || diagnostics[0].Code != expected[0] || diagnostics[0].Severity != analysis.SeverityWarning {
			t.Fatal("lost shadowing diagnostic", diagnostics)
		}
	} else if len(a.Diagnostics()) != 0 {
		t.Fatal(a.Diagnostics())
	}
	var l = NewLowerer(a.Registry())
	l.SetExprTypes(a.ExprTypes())
	var n int
	l.SetUUIDGenerator(func() string {
		n++
		return fmt.Sprintf("id-%d", n)
	})
	var workflow, err = l.LowerProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	return workflow.Actions
}

func TestExactIntegerChainPreservesProducerIdentities(t *testing.T) {
	const code = "let x = 3\nlet y = x * 2 + 5\nlet z = 9\nreturn y"
	var nodes = compactWorkflow(t, code)
	if len(nodes) != 4 || nodes[1].AppleIdentifier != "is.workflow.actions.number" ||
		nodes[1].Parameters["WFNumberActionNumber"] != int64(11) || nodes[1].OutputName != "y" ||
		nodes[1].OutputUUID != "id-3" || nodes[2].OutputUUID != "id-4" ||
		nodes[3].Parameters["WFOutput"].(*ir.AttachmentToken).OutputUUID != nodes[1].OutputUUID {
		t.Fatal("lost the original result or downstream identity", nodes)
	}
	if !reflect.DeepEqual(nodes, compactWorkflow(t, code)) {
		t.Fatal("nondeterministic lowering")
	}
	for _, tc := range []struct {
		expression string
		want       int64
	}{{"5 + 2 * x", 11}, {"(5 + 2) * x", 21}, {"3 - (4 - 5)", 4}, {"x - x * 2", -3}} {
		var result = compactWorkflow(t, "let x = 3\nreturn "+tc.expression)
		if len(result) != 3 || result[1].Parameters["WFNumberActionNumber"] != tc.want {
			t.Errorf("wrong result for %s", tc.expression)
		}
	}
}

func TestExactIntegerChainRejectsUnprovenInputs(t *testing.T) {
	var shadowed = compactWorkflow(t, "let x = 3\nif true { var x = 4\nreturn x * 2 + 5 }", analysis.CodeShadowing)
	var mathActions int
	for _, action := range shadowed {
		if action.AppleIdentifier == "is.workflow.actions.math" {
			mathActions++
		}
	}
	if mathActions != 2 {
		t.Fatal("outer literal escaped into the shadowing scope")
	}
	for _, program := range []string{
		"var x = 3\nreturn x * 2 + 5",
		"let x = 1.2\nreturn x * 2 + 5",
		"let x = 2147483647\nreturn x * 2 - 2",
		"let x = 3\nreturn x / 2 + 5",
		"let x = 3\nreturn x % 2 + 5",
	} {
		var count int
		for _, action := range compactWorkflow(t, program) {
			if action.AppleIdentifier == "is.workflow.actions.math" {
				count++
			}
		}
		if count != 2 {
			t.Errorf("changed unproven operations in %s", program)
		}
	}
}

func TestDirectTextOutputRetainsRequiredConversions(t *testing.T) {
	const migrated = "shortcut \"test\" { outputMode: \"legacy\" }\n"
	if len(compactWorkflow(t, `return "003"`)) != 2 {
		t.Fatal("explicit main return lost its typed text producer")
	}
	for _, tc := range []struct {
		code    string
		actions int
	}{
		{`return "003"`, 1},
		{`return ""`, 2},
		{"let n = 3\nreturn f\"value={n}\"", 2},
		{"let n = 3\nreturn f\"{n}\"", 3},
		{"let items = [\"a\", \"b\"]\nreturn f\"{items}\"", 3},
		{"return none", 2},
	} {
		var nodes = compactWorkflow(t, migrated+tc.code)
		if len(nodes) != tc.actions {
			t.Errorf("got %d actions for %q, want %d", len(nodes), tc.code, tc.actions)
		}
	}
	var output = compactWorkflow(t, migrated+`return "003"`)[0]
	if output.NodeID != "id-2" || output.Parameters["WFOutput"] != "003" {
		t.Fatal("text became numeric or lost the terminal identity", output)
	}
}
