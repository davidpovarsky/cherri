package service

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func TestNextFunctionPreviewExactSourceEdit(t *testing.T) {
	const text = "// שלום café 🍒\r\nfunction helper() -> Void {\r\n\tif true { wait(11) } // keep\r\n}\r\nhelper()\r\nif true { wait(9) }"
	var declarationStart = strings.Index(text, "function helper")
	var declarationEnd = strings.Index(text, "\r\nhelper()")
	var callStart = strings.Index(text, "wait(11)")
	var owner = &VisualSourceFunctionOwner{Name: "helper", DeclarationStart: declarationStart, DeclarationEnd: declarationEnd}
	var service = NewService(schema.DefaultRegistry())
	var updated, err = service.ApplyFunctionVisualSourceArgument(text, callStart, callStart+8, callStart+5, callStart+7, "  23  ", owner)
	var expected = text[:callStart+5] + "23" + text[callStart+7:]
	if err != nil || updated != expected {
		t.Fatalf("exact original UTF8/CRLF/EOF edit failed: %v\ngot=%q\nwant=%q", err, updated, expected)
	}
	var top = strings.Index(text, "wait(9)")
	updated, err = service.ApplyFunctionVisualSourceArgument(text, top, top+7, top+5, top+6, "8", nil)
	if err != nil || updated != text[:top+5]+"8"+text[top+6:] {
		t.Fatalf("v3 top-level/control compatibility failed: %v", err)
	}
}

func TestNextFunctionPreviewOwnerRefusals(t *testing.T) {
	const text = "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\n"
	var start = strings.Index(text, "wait(11)")
	var end = strings.Index(text, "\nhelper()")
	var correct = VisualSourceFunctionOwner{Name: "helper", DeclarationStart: 0, DeclarationEnd: end}
	var cases = []struct {
		name       string
		owner      *VisualSourceFunctionOwner
		callStart  int
		callEnd    int
		argStart   int
		argEnd     int
		expression string
	}{
		{"missing_owner", nil, start, start + 8, start + 5, start + 7, "23"},
		{"wrong_name", &VisualSourceFunctionOwner{Name: "other", DeclarationStart: 0, DeclarationEnd: end}, start, start + 8, start + 5, start + 7, "23"},
		{"wrong_start", &VisualSourceFunctionOwner{Name: "helper", DeclarationStart: 1, DeclarationEnd: end}, start, start + 8, start + 5, start + 7, "23"},
		{"wrong_end", &VisualSourceFunctionOwner{Name: "helper", DeclarationStart: 0, DeclarationEnd: end - 1}, start, start + 8, start + 5, start + 7, "23"},
		{"owner_on_top_level", &correct, strings.Index(text, "wait(9)"), strings.Index(text, "wait(9)") + 7, strings.Index(text, "wait(9)") + 5, strings.Index(text, "wait(9)") + 6, "23"},
		{"partial_argument", &correct, start, start + 8, start + 5, start + 6, "23"},
		{"partial_call", &correct, start + 1, start + 8, start + 5, start + 7, "23"},
		{"invalid_range", &correct, -1, start + 8, start + 5, start + 7, "23"},
		{"empty_expression", &correct, start, start + 8, start + 5, start + 7, " "},
		{"multiple_expressions", &correct, start, start + 8, start + 5, start + 7, "23\nwait(8)"},
		{"declaration_expression", &correct, start, start + 8, start + 5, start + 7, "let value = 23"},
		{"broken_expression", &correct, start, start + 8, start + 5, start + 7, "("},
	}
	var service = NewService(schema.DefaultRegistry())
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var updated, err = service.ApplyFunctionVisualSourceArgument(text, test.callStart, test.callEnd,
				test.argStart, test.argEnd, test.expression, test.owner)
			if err == nil || updated != text {
				t.Fatal("invalid owner/range/expression changed original source")
			}
		})
	}
}

func TestNextFunctionPreviewExcludedSourceContexts(t *testing.T) {
	var cases = []struct {
		name, text, call string
	}{
		{"default", "function helper(value: Text = text(\"hidden\")) -> Void { wait(11) }\nhelper()\n", "text(\"hidden\")"},
		{"argument_nested", "function helper() -> Text { return text(text(\"hidden\")) }\nhelper()\n", "text(\"hidden\")"},
		{"callback", "function helper() -> Number { return measure(\"scope\") { wait(11)\nyield 1 } }\nhelper()\n", "wait(11)"},
		{"copy_body", "function helper() -> Void { copy hidden { wait(11) }\npaste hidden }\nhelper()\n", "wait(11)"},
		{"duplicate_declaration", "function helper() -> Void { wait(11) }\nfunction helper() -> Void { wait(12) }\nhelper()\n", "wait(11)"},
	}
	var service = NewService(schema.DefaultRegistry())
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var start = strings.Index(test.text, test.call)
			var parser = syntax.NewParser(source.NewFile("fixture", "fixture", 1, test.text))
			var program = parser.ParseProgram()
			if len(parser.Errors()) != 0 {
				t.Fatal(parser.Errors())
			}
			var function = program.Declarations[0].(*syntax.FunctionDecl)
			var owner = &VisualSourceFunctionOwner{Name: function.Name, DeclarationStart: function.Span.Start.ByteOffset, DeclarationEnd: function.Span.End.ByteOffset}
			// The exact existing argument remains valid on its own. Rejection must
			// occur because the surrounding original function ownership is ineligible.
			var argStart = start + strings.Index(test.call, "(") + 1
			var argEnd = start + len(test.call) - 1
			var updated, err = service.ApplyFunctionVisualSourceArgument(test.text, start, start+len(test.call), argStart, argEnd, "23", owner)
			if err == nil || updated != test.text {
				t.Fatal("excluded authored context acquired parameter edit authority")
			}
		})
	}
}
