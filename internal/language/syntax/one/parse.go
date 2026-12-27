package one

import (
	"github.com/electrikmilk/cherri/internal/language/source"
	"strings"
)

type parser struct {
	*Program
	i, depth int
	failed   bool
}

func Parse(f *source.File) *Program {
	var p = parser{Program: Scan(f)}
	if p.at("EOF") && !strings.HasPrefix(f.Content, "// cherri-import-v1 ") {
		p.fail("EMPTY", "Write a statement or an exported definition.")
	}
	p.Body = p.sequence("file")
	p.order()
	return p.Program
}
func (p *parser) token() Token     { return p.Tokens[p.i] }
func (p *parser) kind() string     { return p.Tokens[p.i].Kind }
func (p *parser) at(k string) bool { return p.kind() == k }
func (p *parser) next() string {
	if p.at("EOF") {
		return "EOF"
	}
	return p.Tokens[p.i+1].Kind
}
func (p *parser) take() Token {
	var t = p.token()
	if !p.at("EOF") {
		p.i++
	}
	return t
}
func (p *parser) style(role string) { p.Tokens[p.i].style = role }
func (p *parser) eat(k string) bool {
	if p.at(k) {
		p.take()
		return true
	}
	return false
}
func (p *parser) need(k string) Token {
	if p.at(k) {
		return p.take()
	}
	p.fail("EXPECTED", "Write "+k+" here.")
	return Token{}
}
func (p *parser) span(from int) Range {
	var s = p.Tokens[from].Span
	if from < p.i {
		s.End = p.Tokens[p.i-1].Span.End
	}
	return Range{s}
}
func (p *parser) fail(code, msg string) {
	if p.failed {
		return
	}
	p.failed = true
	if len(p.Diagnostics) >= maxErrors {
		return
	}
	var t = p.token()
	switch {
	case t.Kind == ">=" && code == "GENERIC":
		msg = "Separate the generic close and assignment with a space, as in List<Text> = []."
	case t.Kind == ":" && code == "BLOCK":
		msg = "Use braces, as in if ready { show(1) }."
	case t.Kind == "NL" && code == "BLOCK":
		msg = "Put { on the header line."
	case t.Kind == "=" && code == "BLOCK":
		msg = "Use == for comparison."
	case t.Text == "and" || t.Text == "or" || t.Text == "not":
		msg = "Use &&, || or ! for Boolean operations."
	case t.Kind == "OPEN" && p.i > 0:
		switch p.Tokens[p.i-1].Text {
		case "f":
			msg = `Drop the f prefix. Write "Hello {name}".`
		case "r":
			msg = "Use single quotes for a raw string."
		default:
			if p.Tokens[p.i-1].Kind == "CLOSE" {
				msg = "Use one pair of quotes for multiline text."
			}
		}
	}
	p.Diagnostics = append(p.Diagnostics, Diagnostic{"parse", "E_ONE_" + code, t.Span, msg})
}
func (p *parser) enter() bool {
	if p.depth >= MaxDepth {
		p.fail("DEPTH", "Split deeply nested code into smaller bindings.")
		return false
	}
	p.depth++
	return true
}
func (p *parser) leave() { p.depth-- }
func (p *parser) name() Token {
	if p.at("ID") || p.at("item") {
		return p.take()
	}
	p.fail("NAME", "Write an identifier such as name.")
	return Token{}
}
func (p *parser) path() *Path {
	var a = p.i
	var parts = []Token{p.name()}
	for !p.failed && p.eat(".") {
		if !word(p.kind()) {
			p.fail("SELECTOR", "Write a name after the dot.")
			break
		}
		parts = append(parts, p.take())
	}
	return &Path{p.span(a), parts}
}
func (p *parser) armStart() bool { return p.at("item") && (p.next() == "OPEN" || p.next() == "RAW") }

const HeaderHint = `Use inputs, outputs, quickActions, from, icon, nativeClientVersion, noInput or trigger. Read ShortcutInput with this share header
shortcut "Clip" {
    from: ["sharesheet"]
    inputs: ["text"]
}
if present(ShortcutInput) { show(getText(ShortcutInput)) }`
const SetupHint = `Open the setup block with { and use the answer directly once. Example
setup location: Text {
    prompt: "Studio"
    default: "Loft"
}
const studio = text(location)`

// Synchronize at the nearest statement boundary. The enclosing list owns its closing brace.
func (p *parser) sequence(context string) []Node {
	var body []Node
	for !p.at("EOF") && (context == "file" || !p.at("}")) && !p.failed {
		if context == "arm" && p.armStart() {
			break
		}
		var a = p.i
		var n Node
		switch context {
		case "file":
			n = p.top()
		case "header", "setup":
			if context == "header" && p.eat("trigger") {
				var name = p.name()
				var args = p.arguments()
				n = &Trigger{p.span(a), name, args}
			} else {
				var name = p.name()
				if !p.at(":") {
					if context == "header" {
						p.fail("HEADER", HeaderHint)
					} else {
						p.fail("SETUP", SetupHint)
					}
				}
				p.need(":")
				var v = p.expr(0)
				n = &Field{p.span(a), name, v}
			}
		default:
			n = p.statement()
		}
		// Only the menu parser owns the optional same-line arm separator.
		if !p.failed && context == "arm" && p.at(";") && p.next() == "item" && p.i+2 < len(p.Tokens) && (p.Tokens[p.i+2].Kind == "OPEN" || p.Tokens[p.i+2].Kind == "RAW") {
			body = append(body, n)
			break
		}
		if !p.failed && !p.at("NL") && !p.at("EOF") && !(context != "file" && p.at("}")) {
			if context == "arm" && p.armStart() {
				p.fail("BREAK", "Separate menu items with ; or start each item on a new line.")
			} else {
				p.fail("BREAK", "Start the next statement on a new line.")
			}
		}
		if p.failed {
			for !p.at("EOF") && !p.at("NL") && !(context != "file" && p.at("}")) {
				p.take()
			}
			p.failed = false
		} else {
			body = append(body, n)
		}
		if context == "arm" && p.at("NL") && p.next() == "item" && p.i+2 < len(p.Tokens) {
			var k = p.Tokens[p.i+2].Kind
			if k == "OPEN" || k == "RAW" {
				break
			}
		}
		p.eat("NL")
	}
	return body
}
func (p *parser) top() Node {
	var a = p.i
	switch p.kind() {
	case "import":
		p.take()
		var path = p.text()
		p.need("as")
		var alias = p.name()
		return &Import{p.span(a), path, alias}
	case "shortcut":
		p.take()
		var name = p.text()
		p.openBlock()
		var fields = p.sequence("header")
		p.style("close")
		p.need("}")
		return &Header{p.span(a), name, fields}
	case "setup":
		p.take()
		var name = p.name()
		p.need(":")
		var typ = p.typ()
		if !p.at("{") {
			p.fail("SETUP", SetupHint)
		}
		p.openBlock()
		if p.at("}") {
			p.fail("SETUP", "Write a prompt field.")
		}
		var fields = p.sequence("setup")
		p.style("close")
		p.need("}")
		return &Setup{p.span(a), name, typ, fields}
	case "export", "function", "enum", "type", "action":
		return p.definition()
	default:
		return p.statement()
	}
}
func (p *parser) definition() *Definition {
	var a = p.i
	var d = Definition{Exported: p.eat("export")}
	switch p.kind() {
	case "type", "enum", "function", "action":
	default:
		p.fail("EXPORT", "Export a type, enum, function or action.")
		return &d
	}
	d.Kind = p.take()
	d.Name = p.name()
	switch d.Kind.Kind {
	case "type":
		p.need("=")
		d.Type = p.typ()
	case "enum":
		p.openBlock()
		if p.at("}") {
			p.fail("MEMBER", `Write a member such as red = "Red".`)
		}
		p.commas("}", func() {
			var at = p.i
			var name = p.name()
			p.need("=")
			var v = p.text()
			d.Members = append(d.Members, Field{p.span(at), name, v})
		})
		if p.i > 0 {
			p.Tokens[p.i-1].style = "close"
		}
	default:
		p.style("call")
		p.need("(")
		p.commas(")", func() {
			var at = p.i
			var param = Parameter{Name: p.name()}
			if !p.eat(":") {
				p.fail("PARAM", "Write parameters as name: Type.")
			}
			param.Type = p.typ()
			if p.eat("=") {
				param.Default = p.expr(0)
			}
			param.Range = p.span(at)
			d.Params = append(d.Params, param)
		})
		if p.eat("->") {
			d.Type = p.typ()
		} else if p.at(":") {
			p.fail("RESULT", "Write -> Type before the body.")
		}
		if d.Kind.Kind == "function" {
			d.Body = p.block()
		} else {
			d.Descriptor = p.dictionary()
		}
	}
	d.Range = p.span(a)
	return &d
}
func (p *parser) typ() *Type {
	if p.failed || !p.enter() {
		return nil
	}
	defer p.leave()
	var a = p.i
	var t Type
	for !p.failed {
		var b = p.i
		var u Unit
		if p.eat("{") {
			if p.at("}") {
				p.fail("PROPERTY", "Write a property such as name: Text.")
			}
			p.commas("}", func() {
				var at = p.i
				var name = p.name()
				var optional = p.optional()
				p.need(":")
				var typ = p.typ()
				u.Properties = append(u.Properties, Property{p.span(at), name, optional, typ})
			})
		} else {
			u.Name = p.path()
			if p.at("<") {
				p.style("generic")
				p.take()
				for {
					u.Args = append(u.Args, p.typ())
					if p.failed || !p.eat(",") {
						break
					}
				}
				if !p.at(">") {
					p.fail("GENERIC", "Close the type arguments with >.")
				} else {
					p.style("generic")
					p.take()
				}
			}
		}
		u.Optional = p.optional()
		u.Range = p.span(b)
		t.Units = append(t.Units, u)
		if !p.eat("|") {
			break
		}
	}
	t.Range = p.span(a)
	return &t
}
func (p *parser) optional() bool {
	if !p.at("?") {
		return false
	}
	p.style("optional")
	p.take()
	return true
}
func (p *parser) statement() Node {
	var a = p.i
	switch p.kind() {
	case "const", "var":
		var b = Binding{Kind: p.take(), Name: p.name()}
		if p.eat(":") {
			b.Type = p.typ()
		}
		p.need("=")
		b.Value = p.rhs()
		b.Range = p.span(a)
		return &b
	case "return", "yield":
		var k = p.take()
		var v Node
		if k.Kind == "yield" || !(p.at("NL") || p.at("}") || p.at("EOF")) {
			v = p.expr(0)
		}
		return &Exit{p.span(a), k, v}
	case "if", "repeat", "for", "menu":
		return p.rhs()
	case "ID", "item":
		switch p.next() {
		case "=", "+=", "-=", "*=", "/=", "%=":
			var name = p.take()
			var op = p.take()
			var v = p.rhs()
			return &Assignment{p.span(a), name, op, v}
		}
		if p.next() != "(" && p.next() != "." {
			switch p.token().Text {
			case "let":
				p.fail("BINDING", "Write const for a fixed value or var for a mutable one.")
			case "def", "func":
				p.fail("FUNCTION", "Write function name(value: Text) { ... }.")
			case "while":
				p.fail("LOOP", "Use repeat i for count or for item in items.")
			case "case":
				p.fail("ARM", `Write item "Name": in a menu.`)
			default:
				p.fail("STATEMENT", "Call an action or write yield before a result.")
			}
			return nil
		}
		var path = p.path()
		return p.call(a, path)
	default:
		p.fail("STATEMENT", "Write a binding, call or control statement. Use yield for a result.")
		return nil
	}
}
func (p *parser) openBlock() {
	if !p.at("{") {
		p.fail("BLOCK", "Write { on the header line.")
		return
	}
	p.style("block")
	p.take()
}
func (p *parser) block() *Block {
	var a = p.i
	p.openBlock()
	var body = p.sequence("block")
	p.style("close")
	p.need("}")
	return &Block{p.span(a), body}
}
func (p *parser) rhs() Node {
	if p.failed || !p.enter() {
		return nil
	}
	defer p.leave()
	var a = p.i
	switch p.kind() {
	case "if":
		p.take()
		var cond = p.expr(0)
		var then = p.block()
		var other Node
		if !p.failed && p.eat("else") {
			if p.at("if") {
				other = p.rhs()
			} else {
				other = p.block()
			}
		}
		return &If{p.span(a), cond, then, other}
	case "repeat", "for":
		var k = p.take()
		if k.Kind == "repeat" && (p.at("NUM") || p.next() == "as") {
			p.fail("REPEAT", "Write repeat i for 3 { ... }.")
		}
		if k.Kind == "for" && p.at("(") {
			p.fail("FOR", "Write for item, index in items { ... }.")
		}
		var names = []Token{p.name()}
		if k.Kind == "repeat" {
			p.need("for")
		} else {
			if p.eat(",") {
				names = append(names, p.name())
			}
			p.need("in")
		}
		var input = p.expr(0)
		var body = p.block()
		return &Loop{p.span(a), k, names, input, body}
	case "menu":
		p.take()
		var m = Menu{Prompt: p.expr(0)}
		p.openBlock()
		for !p.failed {
			var at = p.i
			if !p.armStart() {
				p.fail("ARM", `Write item "Name": followed by a statement.`)
				break
			}
			if len(m.Arms) > 0 {
				p.style("arm")
			}
			p.take()
			var label = p.text()
			p.style("armColon")
			p.need(":")
			var body = p.sequence("arm")
			if len(body) == 0 && !strings.HasPrefix(p.File.Content, "// cherri-import-v1 ") {
				p.fail("ARM", "Write a statement after the menu label.")
				break
			}
			m.Arms = append(m.Arms, Arm{p.span(at), label, body})
			if !p.eat("NL") && !p.eat(";") {
				break
			}
		}
		p.style("menuEnd")
		p.need("}")
		m.Range = p.span(a)
		return &m
	default:
		return p.expr(0)
	}
}
