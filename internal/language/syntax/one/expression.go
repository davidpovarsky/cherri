package one

// Precedence increases from conditional to prefix. The comparison tier is non-associative.
func precedence(k string) int {
	switch k {
	case "?":
		return 1
	case "??":
		return 2
	case "||":
		return 3
	case "&&":
		return 4
	case "==", "!=", "<", ">", "<=", ">=":
		return 5
	case "+", "-":
		return 6
	case "*", "/", "%":
		return 7
	}
	return -1
}
func (p *parser) expr(minimum int) Node {
	if p.failed || !p.enter() {
		return nil
	}
	defer p.leave()
	var a = p.i
	var left Node
	if p.at("!") || p.at("-") {
		p.style("prefix")
		var op = p.take()
		var value = p.expr(8)
		left = &Unary{p.span(a), op, value}
	} else {
		left = p.primary()
		for !p.failed && p.at("[") {
			p.style("index")
			p.take()
			var key = p.expr(0)
			p.need("]")
			left = &Index{p.span(a), left, key}
		}
	}
	var compared bool
	for !p.failed {
		var level = precedence(p.kind())
		if level < minimum {
			break
		}
		if level == 5 {
			if compared {
				p.fail("COMPARE", "Join two comparisons with &&.")
				break
			}
			compared = true
		}
		var op = p.take()
		if op.Kind == "?" {
			var then = p.expr(0)
			p.style("conditional")
			p.need(":")
			var other = p.expr(0)
			return &Conditional{p.span(a), left, then, other}
		}
		var next = level + 1
		if op.Kind == "??" {
			next = level
		}
		var right = p.expr(next)
		left = &Binary{p.span(a), left, op, right}
	}
	return left
}
func (p *parser) primary() Node {
	var a = p.i
	switch p.kind() {
	case "NUM", "true", "false", "none", "null":
		return p.take()
	case "RAW", "OPEN":
		return p.text()
	case ".":
		p.style("member")
		p.take()
		if !word(p.kind()) {
			p.fail("MEMBER", "Write an enum member after the dot.")
			return nil
		}
		var name = p.take()
		return &EnumValue{p.span(a), name}
	case "ID", "item":
		if title := p.titlePath(); title != nil {
			return p.call(a, title)
		}
		var path = p.path()
		if p.at("(") {
			return p.call(a, path)
		}
		return path
	case "[":
		p.take()
		var elements []Node
		p.commas("]", func() { elements = append(elements, p.expr(0)) })
		return &List{p.span(a), elements}
	case "{":
		return p.dictionary()
	case "(":
		p.take()
		var v = p.expr(0)
		p.need(")")
		return &Group{p.span(a), v}
	case "END":
		p.fail("HOLE", `Put an expression inside { } or write \{\} for literal braces.`)
	case "if", "menu", "for", "repeat":
		p.fail("RHS", "Bind the control result first with const name = ...")
	default:
		p.fail("EXPR", "Write a value such as a name, number or quoted text.")
	}
	return nil
}
func (p *parser) text() *String {
	var a = p.i
	var parts []Node
	if p.at("RAW") {
		parts = append(parts, p.take())
	} else {
		if !p.eat("OPEN") {
			p.fail("TEXT", "Write a quoted string.")
			return nil
		}
		for !p.failed && !p.at("CLOSE") && !p.at("EOF") {
			if p.at("CHUNK") {
				parts = append(parts, p.take())
				continue
			}
			var b = p.i
			p.need("HOLE")
			var value = p.expr(0)
			p.need("END")
			parts = append(parts, &Hole{p.span(b), value})
		}
		p.need("CLOSE")
	}
	return &String{p.span(a), parts}
}
func (p *parser) commas(close string, element func()) {
	for !p.failed && !p.at(close) {
		element()
		if !p.eat(",") {
			break
		}
	}
	if !p.eat(close) {
		p.fail("DELIMITER", "Separate entries with a comma or close with "+close+".")
	}
}
func (p *parser) dictionary() *Map {
	var a = p.i
	p.need("{")
	var pairs []Pair
	p.commas("}", func() {
		var at = p.i
		if p.at("ID") || p.at("item") {
			p.fail("KEY", `Quote the map key, as in {"name": value}.`)
		}
		var key = p.text()
		p.need(":")
		var value = p.expr(0)
		pairs = append(pairs, Pair{p.span(at), key, value})
	})
	return &Map{p.span(a), pairs}
}
func (p *parser) arguments() []Argument {
	p.style("call")
	p.need("(")
	var args []Argument
	p.commas(")", func() {
		var at = p.i
		var label Token
		if word(p.kind()) && p.next() == ":" {
			label = p.take()
			p.take()
		}
		var v = p.expr(0)
		args = append(args, Argument{p.span(at), label, v})
	})
	return args
}
func (p *parser) call(a int, path *Path) *Call {
	if !p.enter() {
		return nil
	}
	defer p.leave()
	var c = Call{Path: path, Args: p.arguments()}
	var b = p.i
	if !p.failed && p.eat("do") {
		var names []Token
		if !p.at("{") {
			for {
				names = append(names, p.name())
				if p.failed || !p.eat(",") {
					break
				}
			}
			p.need("in")
		}
		var body = p.block()
		c.Callback = &Callback{p.span(b), names, body}
	}
	c.Range = p.span(a)
	return &c
}
