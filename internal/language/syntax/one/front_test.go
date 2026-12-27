package one

import (
	"strings"
	"testing"
)

func valid(t testing.TB, s string) *Program {
	t.Helper()
	var p = parse(s)
	if len(p.Diagnostics) != 0 {
		t.Fatalf("%q: %v", s, p.Diagnostics)
	}
	return p
}

func stable(t testing.TB, p *Program) string {
	t.Helper()
	result, err := Format(p)
	if err != nil {
		t.Fatal(err)
	}
	var q = valid(t, result)
	if !sameTokens(p, q) {
		t.Fatalf("token change: %q", result)
	}
	again, err := Format(q)
	if err != nil || again != result {
		t.Fatalf("unstable: %q then %q (%v)", result, again, err)
	}
	return result
}

func TestRanges(t *testing.T) {
	var p = valid(t, "// x\r\nshow(\"🧭 {שם}\\n\r\nX\") /* end */")
	var call = p.Body[0].(*Call)
	var s = call.Args[0].Value.(*String)
	var hole = s.Parts[1].(*Hole)
	var r = hole.Value.NodeSpan()
	if r.Start.ByteOffset != 18 || r.End.ByteOffset != 22 || r.Start.Line != 2 || r.Start.Column != 10 || r.Start.LSPCharacterColumn() != 10 || r.Start.UTF16Offset != 16 || p.File.Slice(r) != "שם" {
		t.Fatalf("%+v %+v", r.Start, r.End)
	}
	if p.File.Slice(hole.Span) != "{שם}" || s.Parts[0].(Token).Value != "🧭 " || s.Parts[2].(Token).Value != "\n\nX" || len(p.Comments) != 2 || p.Comments[0].Text != "// x" || p.Comments[1].Text != "/* end */" {
		t.Fatal(s, p.Comments)
	}
	for _, tkn := range p.Tokens {
		if tkn.Span != p.File.SpanForOffsets(tkn.Span.Start.ByteOffset, tkn.Span.End.ByteOffset) || tkn.Text != p.File.Slice(tkn.Span) {
			t.Fatalf("%+v", tkn)
		}
	}
	stable(t, p)
}
func TestPrecedence(t *testing.T) {
	var p = valid(t, "const x = -xs[1] * 3 - 2 - 1 == 0 && a || b ?? c ?? d ? y : f ? g : h")
	var cond = p.Body[0].(*Binding).Value.(*Conditional)
	var fallback = cond.Condition.(*Binary)
	var or = fallback.Left.(*Binary)
	var and = or.Left.(*Binary)
	var eq = and.Left.(*Binary)
	var sub = eq.Left.(*Binary)
	var prev = sub.Left.(*Binary)
	var product = prev.Left.(*Binary)
	if cond.Else.(*Conditional).Then.(*Path).Parts[0].Text != "g" || fallback.Op.Kind != "??" || fallback.Right.(*Binary).Op.Kind != "??" || or.Op.Kind != "||" || and.Op.Kind != "&&" || eq.Op.Kind != "==" || sub.Op.Kind != "-" || prev.Op.Kind != "-" || product.Op.Kind != "*" || product.Left.(*Unary).Value.(*Index).Key.(Token).Text != "1" {
		t.Fatal(cond)
	}
	stable(t, p)
}

func TestGrammar(t *testing.T) {
	var p = valid(t, `import 'shared.cherri' as common
export type Data = { field?: common.T?, items: List<Map<Text, Text | Number>>, } | Bool
export enum Tone { soft = "low", loud = 'high', }
export function render(item: Data, title: Text = "hi",) -> Text {
    return "{title}: {item["field"] ?? "x"}"
}
export action note(x: Text) -> Text {
    "identifier": "x",
    "bindings": {"x": {"key": "k", "codec": "text"}}
}`)
	var typ = p.Body[1].(*Definition)
	var props = typ.Type.Units[0].Properties
	if !typ.Exported || len(typ.Type.Units) != 2 || !props[0].Optional || !props[0].Type.Units[0].Optional || len(props[1].Type.Units[0].Args[0].Units[0].Args[1].Units) != 2 {
		t.Fatal(typ)
	}
	if p.Body[2].(*Definition).Members[1].Name.Text != "loud" || p.Body[3].(*Definition).Params[1].Default == nil || len(p.Body[4].(*Definition).Descriptor.Pairs) != 2 {
		t.Fatal(p.Body)
	}
	stable(t, p)
	p = valid(t, `shortcut "Test" {
    from: ["finder"]
    trigger battery(comparison: .falls_below, level: 20)
    trigger charging(event: .connect)
}
setup key: Text { prompt: "API key" }
const rows = common.for([1,2], if: true) do item, i in {
    yield item[i]
}
cache() do { stop() }
menu "Pick" {
    item "a": item("A")
    item "b": item = 1
}`)
	var call = p.Body[2].(*Binding).Value.(*Call)
	if len(p.Body[0].(*Header).Fields) != 3 || call.Args[1].Label.Text != "if" || call.Callback.Names[1].Text != "i" || len(p.Body[4].(*Menu).Arms) != 2 {
		t.Fatal(p.Body)
	}
	stable(t, p)
}

func TestFormatGolden(t *testing.T) {
	var input = "  const   a:List<List<Text>> =[[ 'don''t' ]] // note\r\nmenu \"Choose\"{\r\nitem \"A\":\nshow( a [ 1 ][1] )\nitem 'B':\nif !x{show(\"{ 1+2 }\")}else{show( -1 )}\n}\n"
	var want = `const a: List<List<Text>> = [['don''t']] // note
menu "Choose" {
    item "A":
        show(a[1][1])
    item 'B':
        if !x { show("{1 + 2}") } else { show(-1) }
}
`
	if got := stable(t, valid(t, input)); got != want {
		t.Fatalf("%q", got)
	}
}

func TestUnclosedRanges(t *testing.T) {
	for src, want := range map[string]string{`show("open`: `"`, `show('open`: "'", `/* unclosed`: "/*"} {
		var p = parse(src)
		var found bool
		for _, d := range p.Diagnostics {
			if d.Stage == "lex" && p.File.Slice(d.Span) == want {
				found = true
			}
		}
		if !found {
			t.Fatal(src, p.Diagnostics)
		}
	}
}

func TestRecovery(t *testing.T) {
	var p = parse("const a = )\nshow(1)\nlet b = 2\nshow(3)")
	if len(p.Diagnostics) != 2 || len(p.Body) != 2 || p.File.Slice(p.Body[1].NodeSpan()) != "show(3)" {
		t.Fatal(p.Diagnostics, p.Body)
	}
	if _, err := Format(p); err == nil {
		t.Fatal("formatted recovered program")
	}
	for input, hint := range map[string]string{
		"@x = 1": "bare name", "show(1);": "new line", "show(f\"{x}\")": "prefix", "show(r\"x\")": "single quotes", "if true:": "braces", "repeat 2 as i {}": "repeat i for", "for (i, x) in xs {}": "for item", "if a and b {}": "&&", "let x = 1": "const", "def f():": "function", "show(\"\u0024{x}\")": "currency", "show({a: 2})": "map key", "const a: List<T>=[]": "space", "menu \"M\" { case \"a\" {} }": "item",
	} {
		var found bool
		for _, d := range parse(input).Diagnostics {
			if strings.Contains(d.Message, hint) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing %q in %s: %v", hint, input, parse(input).Diagnostics)
		}
	}
}

func TestBoundaries(t *testing.T) {
	for _, s := range []string{"\ufeffshow(1)", "show(\xff)", "show(1)\r", "// \u200f\nshow(1)", "show('x\u0000')", "show(01)", "show(1e2)", "show(3.)", "show(1א)", "show(\u1c89)", "show(1 +\n2)", "show\n(1)", "if true\n{}", "show() /* no */ show()", "show(1 2)", "show(-)", "show(1 < 2 == true)", "type T = List<Text,>", "const a = ()", "action a() { x: true }", "enum X {}", "setup x: Text {}", "export const x = 1", "menu \"x\" {}", "show(\"{1 2}\")", "show('''') extra", "show(\"a\\u1234\")", "show(1)\n}", "/* comment */"} {
		if p := parse(s); len(p.Diagnostics) == 0 {
			t.Errorf("accepted %q", s)
		}
	}
	for _, s := range []string{"show(1)/*\n*/show(2)", "show(\n1,\n2,\n)", "show(\"{ /* } */ {\"x\": 1} }\")", "show('don''t')", "show(\"\\\\\\\"\\n\\t\\r\\{\\}\\$\")", "show(\n\"שלום\",\n)", "var colors = 1\ncolors %= 2", "if true {}\nelse {}", "show(\u05d0\u05b7)"} {
		stable(t, valid(t, s))
	}
}
func TestDepth(t *testing.T) {
	for _, pair := range [][2]string{{"(", ")"}, {"[", "]"}, {"!", ""}, {`"{`, `}"`}, {"f(", ")"}, {"x ?? ", ""}} {
		stable(t, valid(t, "show("+strings.Repeat(pair[0], 80)+"1"+strings.Repeat(pair[1], 80)+")"))
		var p = parse("show(" + strings.Repeat(pair[0], 1024) + "1" + strings.Repeat(pair[1], 1024) + ")")
		if len(p.Diagnostics) == 0 {
			t.Fatal(pair)
		}
	}
	for _, s := range []string{strings.Repeat("if true {", 2048) + strings.Repeat("}", 2048), "type X = " + strings.Repeat("List<", 2048) + "Text" + strings.Repeat(">", 2048)} {
		if len(parse(s).Diagnostics) == 0 {
			t.Fatal("missing depth diagnostic")
		}
	}
}
func FuzzFront(f *testing.F) {
	for _, c := range programs(f) {
		f.Add(c.Source)
	}
	f.Add("\xff")
	f.Fuzz(func(t *testing.T, s string) {
		p := parse(s)
		for _, d := range p.Diagnostics {
			if d.Span.Start.ByteOffset < 0 || d.Span.End.ByteOffset > len(s) || d.Span.Start.ByteOffset > d.Span.End.ByteOffset {
				t.Fatal(d)
			}
		}
		if len(p.Diagnostics) == 0 {
			stable(t, p)
		}
	})
}

func TestMenuSeparator(t *testing.T) {
	src := `menu "Route" { item "Bus": show("B"); item "Walk": show("W") }`
	p := valid(t, src)
	if got, err := Format(p); err != nil || got != src+"\n" {
		t.Fatal(got, err)
	}
	missing := parse(strings.Replace(src, ";", "", 1))
	if len(missing.Diagnostics) == 0 || !strings.Contains(missing.Diagnostics[0].Message, ";") {
		t.Fatal(missing.Diagnostics)
	}
	for _, bad := range []string{strings.Replace(src, ";", "; show(1)", 1), strings.Replace(src, ";", ";;", 1), `show(1); show(2)`} {
		if len(parse(bad).Diagnostics) == 0 {
			t.Fatal(bad)
		}
	}
}
