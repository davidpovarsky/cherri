package one

import (
	"maps"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

type check struct {
	*Program
	mod              *Module
	vars             map[s.Token]Type
	mutable, present map[s.Token]bool
	direct           map[s.Node]bool
	uses             map[s.Token]int
	minimum          map[s.Token]float64
	bounded          map[s.Token]s.Token
	names            map[string]bool
	dead, callback   bool
	callPayload      bool
	fn               *s.Definition
	yield            *Type
	target           Type
}

func Check(tree *s.Program) (p *Program) {
	return checkProgram(tree, false)
}

func checkProgram(tree *s.Program, validating bool) (p *Program) {
	p = bindTree(tree, validating)
	if len(p.Diagnostics) > 0 {
		return
	}
	defer p.catch()
	p.Types = map[s.Node]Type{}
	p.Setups = map[s.Token]*s.Setup{}
	p.Triggers = map[*s.Trigger]map[string]any{}
	p.Descriptors = map[*s.Definition]Descriptor{}
	p.Metadata = map[string]any{}
	c := &check{Program: p, vars: map[s.Token]Type{{Text: "ShortcutInput"}: typ("AnyContent").Maybe()}, mutable: map[s.Token]bool{}, present: map[s.Token]bool{}, bounded: map[s.Token]s.Token{}, direct: map[s.Node]bool{}, uses: map[s.Token]int{}, names: map[string]bool{}}
	if p.Imported {
		c.vars[s.Token{Text: "Device"}] = typ("AnyContent")
		c.vars[s.Token{Text: "Clipboard"}] = typ("AnyContent")
		c.vars[s.Token{Text: "CurrentDate"}] = typ("Date")
	}
	p.DeclarationTypes = c.vars
	for _, v := range strings.Fields("Text Number Bool Date Color Quantity JSON AnyContent Image File Folder URL Contact CalendarEvent") {
		c.names[v] = true
	}
	for _, a := range p.Registry.AllActions() {
		c.names[a.OutputTypeName] = true
		for _, param := range a.Parameters {
			c.names[param.TypeName] = true
		}
	}
	for _, m := range p.Modules {
		c.mod = m
		var body []s.Node
		for _, n := range m.Tree.Body {
			switch x := n.(type) {
			case *s.Definition:
				c.fn = x
				if c.names[x.Name.Text] {
					fail(x.Name, "TYPE", "Choose a name different from a built-in type.")
				}
				result := c.annotation(m, x.Type)
				if x.Kind.Text == "enum" {
					names, values := map[string]bool{}, map[string]bool{}
					for _, m := range x.Members {
						v := Literal(m.Value)
						if names[m.Name.Text] || values[v] {
							fail(m, "ENUM", "Give each member a distinct name and wire value.")
						}
						names[m.Name.Text] = true
						values[v] = true
					}
				}
				for _, param := range x.Params {
					t := c.annotation(m, param.Type)
					c.vars[param.Name] = t
					if param.Default != nil {
						constant(param.Default)
						c.expr(param.Default, t)
					}
				}
				if x.Descriptor != nil {
					c.descriptor(x)
				}
				if x.Body != nil && !c.seq(x.Body.Body) && result.Name != "" {
					fail(x.Name, "RETURN", "Return %s on every path.", result)
				}
				c.fn = nil
			case *s.Setup:
				c.vars[x.Name] = c.annotation(m, x.Type)
				p.Setups[x.Name] = x
				c.setup(x)
			case *s.Header:
				c.header(x)
				for _, f := range x.Fields {
					if t, ok := f.(*s.Trigger); ok {
						args := map[string]any{}
						for _, a := range t.Args {
							k := a.Label.Text
							val := constant(a.Value)
							if t.Name.Text == "battery" && k == "event" {
								k = "comparison"
								switch val {
								case "below":
									val = "falls_below"
								case "above":
									val = "rises_above"
								}
							}
							if k == "" || args[k] != nil {
								fail(a, "TRIGGER", "Use unique named trigger fields.")
							}
							args[k] = val
						}
						params, e := schema.BuildNativeTriggerParameters(t.Name.Text, args)
						if e != nil {
							if t.Name.Text == "time" || t.Name.Text == "timeOfDay" {
								hour, h := args["hour"].(int)
								minute, m := args["minute"].(int)
								if len(args) == 2 && h && m && hour >= 0 && hour < 24 && minute >= 0 && minute < 60 {
									fail(t, "TRIGGER", `%v. Use trigger timeOfDay(event: .time, time: "%02d:%02d")`, e, hour, minute)
								}
								fail(t, "TRIGGER", `%v. For a fixed clock time use timeOfDay with event: .time and time: "HH:MM".`, e)
							}
							for _, a := range t.Args {
								if strings.Contains(e.Error(), a.Label.Text) {
									fail(a.Label, "TRIGGER", "Check the trigger field. %v", e)
								}
							}
							fail(t, "TRIGGER", "Check the trigger fields. %v", e)
						}
						id, _ := schema.NativeTriggerUUID(args)
						p.Triggers[t] = map[string]any{"Identifier": schema.LookupTriggerFamilyValue(t.Name.Text), "UUID": id, "Parameters": params, "MinimumClientVersion": schema.NativeTriggerMinimumClientVersion(params)}
					}
				}
			case *s.Import:
			default:
				body = append(body, n)
			}
		}
		if c.seq(body) && m == p.Root {
			p.Terminates = true
		}
		if m == p.Root && len(body) == 0 && !p.Imported {
			fail(tree, "EMPTY", "Add a workflow statement.")
		}
	}
	for k := range p.Setups {
		if c.uses[k] != 1 {
			fail(k, "SETUP", "Bind the setup question to one compatible action slot.")
		}
	}
	return
}

func constant(n s.Node) any {
	switch x := n.(type) {
	case *s.String:
		return Literal(x)
	case s.Token:
		switch x.Kind {
		case "true", "false":
			return x.Kind == "true"
		case "none":
			return nil
		case "NUM":
			v := new(check).numeric(n, x.Text)
			if float64(int(v)) == v {
				return int(v)
			}
			return v
		}
	case *s.EnumValue:
		return x.Name.Text
	case *s.List:
		vs := []any{}
		for _, v := range x.Elements {
			vs = append(vs, constant(v))
		}
		return vs
	case *s.Map:
		m := map[string]any{}
		for _, p := range x.Pairs {
			k := Literal(p.Key)
			if _, ok := m[k]; ok {
				fail(p.Key, "DUPLICATE", "Supply %s once.", k)
			}
			m[k] = constant(p.Value)
		}
		return m
	case *s.Unary:
		if x.Op.Text == "-" {
			switch v := constant(x.Value).(type) {
			case int:
				return -v
			case float64:
				return -v
			}
		}
	}
	fail(n, "CONSTANT", "Supply a constant literal.")
	return nil
}

func forget(t Type) Type {
	t.Rows = nil
	if t.Elem != nil {
		el := forget(*t.Elem)
		t.Elem = &el
	}
	if t.Fields != nil {
		if t.Name == "Map" {
			t.Fields = nil
		} else {
			t.Fields = maps.Clone(t.Fields)
			for k, v := range t.Fields {
				t.Fields[k] = forget(v)
			}
		}
	}
	t.Length = -1
	t.Nonempty = false
	t.Unit = ""
	t.Guaranteed = nil
	t.Shape = ""
	t.Supplied = false
	return t
}

func within(n, container s.Node) bool {
	x, b := n.NodeSpan(), container.NodeSpan()
	return x.Document == b.Document && x.Start.ByteOffset >= b.Start.ByteOffset && x.End.ByteOffset <= b.End.ByteOffset
}

func (c *check) proved(base, key s.Node) bool {
	a, b := c.Symbols[base], c.Symbols[key]
	return a.Text != "" && c.bounded[b] == a
}

func (c *check) edge(cond s.Node, truth bool, body func() Type) Type {
	prev, dead := c.present, c.dead
	c.present = maps.Clone(prev)
	c.refine(cond, truth)
	t := body()
	// A conditional expression can run a callback which clears a slot.
	if !c.dead {
		for key := range prev {
			if !c.present[key] {
				delete(prev, key)
			}
		}
	}
	c.present, c.dead = prev, dead
	return t
}

func (c *check) refine(n s.Node, truth bool) {
	if v, ok := c.Literals[n].(bool); ok && v != truth {
		c.dead = true
	}
	switch x := n.(type) {
	case *s.Group:
		c.refine(x.Value, truth)
	case *s.Unary:
		if x.Op.Text == "!" {
			c.refine(x.Value, !truth)
		}
	case *s.Binary:
		if x.Op.Text == "&&" && truth || x.Op.Text == "||" && !truth {
			c.refine(x.Left, truth)
			// The right operand can run a callback after the left test.
			for node, key := range c.Symbols {
				if _, ok := node.(*s.Assignment); ok && within(node, x.Right) {
					delete(c.present, key)
				}
			}
			c.refine(x.Right, truth)
		}
	case *s.Call:
		if c.Calls[x].Name == "present" && truth {
			c.present[c.Symbols[x.Args[0].Value]] = true
		}
	}
}

func (c *check) result(n s.Node, w Type) Type {
	old, target := c.yield, c.target
	var out Type
	c.yield = &out
	c.target = w
	_, loop := n.(*s.Loop)
	if loop {
		c.target = Type{}
		if w.Name == "List" {
			c.target = *w.Elem
		}
	}
	ok := c.control(n, true)

	if !ok || out.Name == "" {
		fail(n, "YIELD", "End each normal path with yield and include an else.")
	}
	c.yield, c.target = old, target
	if loop {
		x := n.(*s.Loop)
		length := c.Types[x.Input].Length
		if count, ok := c.Literals[x.Input].(float64); ok {
			length = int(count)
		}
		return list(out, length)
	}
	return out
}

// Each arm starts from the same proof set. Only facts common to every
// continuing path can justify an unwrapped read after the branch.
func (c *check) branches(value bool) (finish func(bool), join func()) {
	entry, dead := c.present, c.dead
	var facts map[s.Token]bool
	c.present = maps.Clone(entry)
	return func(terminal bool) {
			if !c.dead && (!terminal || value || c.yield != nil) {
				if facts == nil {
					facts = c.present
				} else {
					for k := range facts {
						if !c.present[k] {
							delete(facts, k)
						}
					}
				}
			}
			c.present, c.dead = maps.Clone(entry), dead
		}, func() {
			if facts != nil {
				c.present = facts
			}
		}
}

func (c *check) control(n s.Node, value bool) bool {
	switch x := n.(type) {
	case *s.If:
		c.expr(x.Condition, typ("Bool"))
		var a, b bool
		finish, join := c.branches(value)
		c.refine(x.Condition, true)
		old := c.minimum
		if cmp, ok := x.Condition.(*s.Binary); ok && (cmp.Op.Text == ">" || cmp.Op.Text == ">=") {
			if call, ok := cmp.Left.(*s.Call); ok && c.Calls[call].Action != nil && c.Calls[call].Name == "count" && len(call.Args) == 1 {
				key := c.Symbols[call.Args[0].Value]
				if n, ok := c.Literals[cmp.Right].(float64); ok && key.Text != "" && !c.mutable[key] && c.Types[call.Args[0].Value].Name == "List" && n >= 0 && n <= MaxPosition && n == float64(int64(n)) {
					c.minimum = map[s.Token]float64{}
					maps.Copy(c.minimum, old)
					if cmp.Op.Text == ">" {
						n++
					}
					c.minimum[key] = max(n, old[key])
				}
			}
		}
		a = c.seq(x.Then.Body)
		c.minimum = old
		finish(a)
		c.refine(x.Condition, false)
		switch other := x.Else.(type) {
		case *s.Block:
			b = c.seq(other.Body)
		case *s.If:
			b = c.control(other, value)
		}
		finish(b)
		join()
		return a && (b || c.Imported && c.yield != nil && x.Else == nil)
	case *s.Menu:
		c.expr(x.Prompt, typ("Text"))
		seen := map[string]bool{}
		all := true
		if len(x.Arms) == 0 {
			fail(n, "MENU", "Add a menu item.")
		}
		finish, join := c.branches(value)
		for _, arm := range x.Arms {
			v, plain := Text(arm.Label)
			if !plain && c.Imported {
				c.expr(arm.Label, typ("Text"))
			} else if !plain || seen[v] || v == "" {
				fail(arm.Label, "MENU", "Choose a unique nonempty menu title.")
			}
			seen[v] = true
			if len(arm.Body) == 0 && !c.Imported {
				fail(arm.Label, "MENU", "Add an item body.")
			}
			done := c.seq(arm.Body)
			finish(done)
			all = done && all
		}
		join()
		return all
	case *s.Loop:
		t := c.expr(x.Input, Type{})
		index := x.Names[len(x.Names)-1]
		c.vars[index] = typ("Number")
		if x.Kind.Text == "repeat" {
			if !c.Imported {
				expect(x.Input, t, typ("Number"))
			}
			c.position(x.Input, -1, 0)
			if call, ok := x.Input.(*s.Call); ok && c.Calls[call].Action != nil && c.Calls[call].Name == "count" && len(call.Args) == 1 {
				c.bounded[index] = c.Symbols[call.Args[0].Value]
			}
		} else {
			if c.Imported && t.Name != "List" {
				t = list(typ("AnyContent"), -1)
				c.Types[x.Input] = t
			}
			if t.Name != "List" || t.Optional && !c.Imported {
				fail(x.Input, "LIST", "Iterate a present list.")
			}
			c.vars[x.Names[0]] = *t.Elem
			if len(x.Names) == 2 {
				c.bounded[index] = c.Symbols[x.Input]
			}
		}
		// Include writes on the back edge, even when the first read
		// precedes the write in source order.
		for node, key := range c.Symbols {
			if _, ok := node.(*s.Assignment); !ok || !within(node, x.Body) {
				continue
			}
			if c.bounded[index] == key {
				delete(c.bounded, index)
			}
			if t, ok := c.vars[key]; ok {
				c.vars[key] = forget(t)
				delete(c.present, key)
			}
		}
		prev := c.yield
		if !value {
			c.yield = nil
		}
		dead := c.dead
		if c.Literals[x.Input] == float64(0) || t.Length == 0 {
			c.dead = true
		}
		// A zero-iteration loop cannot establish a new proof.
		before := maps.Clone(c.present)
		all := c.seq(x.Body.Body)
		for k := range c.present {
			if !before[k] {
				delete(c.present, k)
			}
		}
		c.dead = dead
		c.yield = prev
		return value && all
	}
	return false
}

func (c *check) seq(body []s.Node) bool {
	var done bool
	var exited bool
	for _, n := range body {
		exited = exited || done
		if done && !c.Imported {
			fail(n, "UNREACHABLE", "Remove the statement after this exit.")
		}
		switch x := n.(type) {
		case *s.Binding:
			w := c.annotation(c.mod, x.Type)
			v := c.expr(x.Value, w)
			if w.Name != "" {
				w.Supplied = !v.Optional || v.Supplied
				if x.Kind.Text == "const" {
					w.Shape = v.Shape
					if w.Name == "JSON" || w.Name == "Union" || w.Name == "AnyContent" {
						if v.Name != "JSON" && v.Name != "Union" && v.Name != "AnyContent" {
							w.Shape = v.Name
						}
					}
				}
				w.Length = v.Length
				w.Rows = v.Rows
				w.Nonempty = v.Nonempty
				w.Unit = v.Unit
				v = w
			}
			c.vars[x.Name] = v
			c.Types[x] = v
			if x.Kind.Text == "var" {
				c.mutable[x.Name] = true
			} else {
				c.copy(x.Name, x.Value)
			}
		case *s.Assignment:
			k := c.Symbols[x]
			if !c.mutable[k] {
				fail(x.Name, "IMMUTABLE", "Declare %s with var to reassign it.", k.Text)
			}
			t := c.vars[k]
			if x.Op.Text != "=" {
				expect(x.Name, t, typ("Number"))
				switch x.Value.(type) {
				case *s.If, *s.Menu, *s.Loop:
					fail(x.Value, "CONTROL", "Capture the control result before updating.")
				}
			}
			if c.Imported && x.Op.Text == "=" {
				c.expr(x.Value, typ("AnyContent").Maybe())
			} else {
				c.expr(x.Value, forget(t))
			}
			if (x.Op.Text == "/=" || x.Op.Text == "%=") && c.Literals[x.Value] == float64(0) && !c.dead {
				fail(x.Value, "ZERO", "Use a nonzero divisor.")
			}
			c.vars[k] = forget(t)
			delete(c.present, k)
			for i, v := range c.bounded {
				if v == k {
					delete(c.bounded, i)
				}
			}
		case *s.If, *s.Menu, *s.Loop:
			done = c.control(x, false)
		case *s.Call:
			c.Types[n] = c.call(x, Type{}, true)
			name := c.Calls[x].Name
			done = name == "output" || name == "stop"
		case *s.Exit:
			done = true
			if x.Kind.Text == "yield" {
				if c.yield == nil {
					fail(x.Kind, "YIELD", "Use yield only in a value-producing block.")
				}
				t := c.expr(x.Value, c.target)
				if c.Imported && c.yield.Name != "" && (!compatible(t, *c.yield) || !compatible(*c.yield, t)) {
					*c.yield = typ("AnyContent")
				} else if c.yield.Name == "" {
					*c.yield = t
				} else {
					*c.yield = join(n, *c.yield, t, c.target)
				}
			} else {
				if c.yield != nil {
					fail(x.Kind, "UNAVAILABLE", "Return outside the value-producing block.")
				}
				if c.fn == nil {
					fail(x.Kind, "RETURN", "Use output or stop outside functions.")
				}
				t := c.annotation(c.mod, c.fn.Type)
				if (x.Value == nil) != (t.Name == "") {
					fail(n, "RETURN", "Match the declared function result.")
				}
				if x.Value != nil {
					c.expr(x.Value, t)
				}
			}
		}
	}
	return done || c.Imported && exited
}
