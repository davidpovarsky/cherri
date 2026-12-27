package one

import (
	"maps"
	"strings"

	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

type scope map[string]s.Token

func (c *checker) declare(env scope, t s.Token) {
	valid(t)
	if _, ok := env[t.Text]; ok || c.mod.imports[t.Text] != nil {
		fail(t, "SHADOW", "Choose a fresh name. %q is already in scope.", t.Text)
	}
	env[t.Text] = t
}

func (c *checker) bindModule() {
	env := scope{"ShortcutInput": {Text: "ShortcutInput"}}
	if c.Imported {
		for _, n := range []string{"Clipboard", "CurrentDate", "Device"} {
			env[n] = s.Token{Text: n}
		}
	}
	for _, n := range c.mod.Tree.Body {
		switch x := n.(type) {
		case *s.Definition:
			c.fn = x
			local := scope{}
			// The self-invocation has its own extension input and globals.
			if c.Imported {
				local = maps.Clone(env)
			}
			for _, p := range x.Params {
				if p.Default != nil {
					c.walk(scope{}, p.Default)
				}
				c.declare(local, p.Name)
			}
			if x.Body != nil {
				c.walk(local, x.Body)
			}
			c.fn = nil
		case *s.Setup:
			c.declare(env, x.Name)
		case *s.Header, *s.Import:
		default:
			c.walk(env, n)
		}
	}
}

func (c *checker) sequence(env scope, body []s.Node) {
	for _, n := range body {
		c.walk(env, n)
	}
}

// Native action outputs have workflow scope, even when the action only
// executes in one arm. A missing output stays an empty magic variable.
func (c *checker) arm(env scope) scope {
	if c.Imported {
		return env
	}
	return maps.Clone(env)
}

func (c *checker) walk(env scope, n s.Node) {
	walk := func(n s.Node) { c.walk(env, n) }
	switch x := n.(type) {
	case *s.Block:
		c.sequence(c.arm(env), x.Body)
	case *s.Binding:
		walk(x.Value)
		c.declare(env, x.Name)
	case *s.Assignment:
		t, ok := env[x.Name.Text]
		if !ok {
			fail(x.Name, "UNBOUND", "Declare var %s before assigning.", x.Name.Text)
		}
		c.Symbols[x] = t
		walk(x.Value)
	case *s.Path:
		name := Name(x)
		if t, ok := env[name]; ok {
			c.Symbols[x] = t
			return
		}
		if i := strings.LastIndex(name, "."); i > 0 {
			if d := c.mod.lookup(name[:i]); d != nil && d.Kind.Text == "enum" {
				for _, m := range d.Members {
					if m.Name.Text == name[i+1:] {
						c.Literals[x] = Literal(m.Value)
						return
					}
				}
			}
		}
		fail(x, "UNBOUND", "Unknown value %q. Declare it in this scope or name a loop binder.", name)
	case *s.Call:
		r := c.resolve(x)
		for _, a := range x.Args {
			walk(a.Value)
		}
		if b := x.Callback; b != nil {
			if len(b.Names) != len(r.Action.BlockSignature.Inputs) {
				fail(b, "CALLBACK", "Bind %d callback inputs.", len(r.Action.BlockSignature.Inputs))
			}
			inner := maps.Clone(env)
			for _, t := range b.Names {
				c.declare(inner, t)
			}
			c.walk(inner, b.Body)
		}
	case *s.Exit:
		walk(x.Value)
	case *s.If:
		walk(x.Condition)
		walk(x.Then)
		walk(x.Else)
	case *s.Loop:
		walk(x.Input)
		inner := c.arm(env)
		for _, t := range x.Names {
			if t.Text != "_" {
				c.declare(inner, t)
			}
		}
		c.walk(inner, x.Body)
		if c.Imported {
			for _, t := range x.Names {
				delete(inner, t.Text)
			}
		}
	case *s.Menu:
		walk(x.Prompt)
		for _, a := range x.Arms {
			if c.Imported {
				walk(a.Label)
			}
			c.sequence(c.arm(env), a.Body)
		}
	case *s.Group:
		walk(x.Value)
	case *s.Unary:
		walk(x.Value)
	case *s.Binary:
		walk(x.Left)
		walk(x.Right)
	case *s.Conditional:
		walk(x.Condition)
		walk(x.Then)
		walk(x.Else)
	case *s.Index:
		walk(x.Base)
		walk(x.Key)
	case *s.List:
		for _, v := range x.Elements {
			walk(v)
		}
	case *s.Map:
		for _, v := range x.Pairs {
			walk(v.Value)
		}
	case *s.String:
		for _, v := range x.Parts {
			if h, ok := v.(*s.Hole); ok {
				walk(h.Value)
			}
		}
	}
}
