package one

import (
	b "github.com/electrikmilk/cherri/internal/language/backend"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

// Only non-tail exits need state. Native Stop would terminate the caller too.
// Guard later effects, including subsequent visits to enclosing loop bodies.
type exitFrame struct{ done, output string }

func scalarSlot(name string) bool {
	switch name {
	case "Text", "Number", "Bool", "Date":
		return true
	}
	return false
}

func (l *lowerer) set(name string, v val) {
	// An explicit Nothing prevents an omitted input from inheriting the
	// previous action. Empty text, false and zero still have real producers.
	if v.Kind == b.ValNil {
		v = l.raw("nothing", nil, true)
	}
	l.raw("setvariable", params{"WFVariableName": name, "WFInput": l.material(v)}, false)
}

func (l *lowerer) active() string {
	return l.begin(condition{left: ref(b.RefMutableBinding, l.frame.done), code: 4, right: 0, kind: b.OperandNumber})
}

func (l *lowerer) function(d *s.Definition) val {
	outer := l.frame
	l.frame = nil
	defer func() { l.frame = outer }()
	if inlineable(d.Body.Body) {
		return l.seq(d.Body.Body, d.Type != nil)
	}
	if d.Type != nil && l.Types[d.Type].Optional && !scalarSlot(l.Types[d.Type].Name) {
		l.fail(d.Name, "Use a tail return for an optional function result.")
	}
	id := l.uuid()
	l.frame = &exitFrame{done: "returned-" + id, output: "result-" + id}
	l.set(l.frame.done, num(0))
	l.seq(d.Body.Body, false)
	if d.Type == nil {
		return val{}
	}
	return l.get(ref(b.RefMutableBinding, l.frame.output))
}
