package syntax

import (
	"reflect"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
)

func TestNextFunctionPreviewSyntaxMembership(t *testing.T) {
	const text = `wait(1)
copy expanded { wait(90) }
function first(value: Text = text("default")) -> Text {
	wait(2)
	let bound = text("bound")
	text(text("argument"))
	if true { wait(3) } else if false { wait(4) } else { wait(5) }
	repeat 2 { wait(6) }
	for item in ["a"] { wait(7) }
	menu("Pick") { case "A" { wait(8) } case "B" { wait(9) } }
	paste expanded
	measure("callback") { wait(91)
		yield 1 }
	return text("result")
}
function second() -> Void { wait(10) }
`
	var parser = NewParser(source.NewFile("main", "main", 1, text))
	var program = parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}
	var calls []string
	var owners []*FunctionDecl
	VisitFunctionVisualSourceCalls(program, func(owner *FunctionDecl, call *CallExpr) {
		calls = append(calls, text[call.Span.Start.ByteOffset:call.Span.End.ByteOffset])
		owners = append(owners, owner)
	})
	var expected = []string{"wait(2)", "text(\"bound\")", "text(text(\"argument\"))", "wait(3)", "wait(4)", "wait(5)", "wait(6)", "wait(7)", "wait(8)", "wait(9)", "text(\"result\")", "wait(10)"}
	if !reflect.DeepEqual(calls, expected) {
		t.Fatalf("direct body traversal changed eligibility/order:\ngot=%q\nwant=%q", calls, expected)
	}
	var functions []*FunctionDecl
	for _, declaration := range program.Declarations {
		if function, okay := declaration.(*FunctionDecl); okay {
			functions = append(functions, function)
		}
	}
	if len(functions) != 2 {
		t.Fatal("fixture function declarations changed")
	}
	var first, second = functions[0], functions[1]
	for index, owner := range owners {
		var expectedOwner = first
		if index == len(owners)-1 {
			expectedOwner = second
		}
		if owner != expectedOwner {
			t.Fatal("visitor replaced the actual declaration identity")
		}
	}
}

func TestNextFunctionPreviewSyntaxNilAndReturnControls(t *testing.T) {
	VisitFunctionVisualSourceCalls(nil, func(_ *FunctionDecl, _ *CallExpr) { t.Fatal("nil program visited") })
	VisitFunctionVisualSourceCalls(&Program{}, nil)
	const text = "function choose() -> Text { return if true { wait(1)\nyield \"a\" } else { wait(2)\nyield \"b\" } }\n"
	var parser = NewParser(source.NewFile("main", "main", 1, text))
	var program = parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}
	var calls []string
	VisitFunctionVisualSourceCalls(program, func(_ *FunctionDecl, call *CallExpr) {
		calls = append(calls, text[call.Span.Start.ByteOffset:call.Span.End.ByteOffset])
	})
	if !reflect.DeepEqual(calls, []string{"wait(1)", "wait(2)"}) {
		t.Fatalf("direct return control body missing: %q", calls)
	}
}
