// Package one lowers checked One nodes directly into the shared backend session.
package one

import (
	"fmt"
	"math"
	"slices"
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	b "github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/ir"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

type params = map[string]any
type val = b.SemanticValue
type lowerer struct {
	presence     map[s.Token]string
	bound        map[s.Token]bool
	callsite     s.Node
	splitSizes   map[string]int
	nonemptyText map[string]bool
	frame        *exitFrame
	*a.Program
	fused              map[s.Node]val
	session            b.Session
	uuid               func() string
	values             map[s.Token]val
	lastID, lastAction string
	loops              syntax.LoopScope
	source             s.Node
	steps              int
}
type failure struct{ d s.Diagnostic }

func (l *lowerer) fail(n s.Node, format string, args ...any) {
	panic(failure{s.Diagnostic{Stage: "lower", Span: n.NodeSpan(), Code: "E_ONE_UNAVAILABLE", Message: fmt.Sprintf(format, args...)}})
}

func (l *lowerer) must(err error) {
	if err != nil {
		l.fail(l.source, "%v", err)
	}
}

func (l *lowerer) at(n s.Node) {
	l.steps++
	if l.steps > 100000 {
		l.fail(n, "Reduce expanded workflow size.")
	}
	l.source = n
	if target, ok := l.session.(b.StatementSourceSession); ok {
		span := n.NodeSpan()
		if span.Document != l.Root.Tree.File.ID && l.callsite != nil {
			span = l.callsite.NodeSpan()
		}
		target.SetStatementSource(span)
	}
}

func Lower(p *a.Program, session b.Session, uuid func() string) (diagnostics []s.Diagnostic) {
	if len(p.Diagnostics) > 0 {
		return p.Diagnostics
	}
	l := &lowerer{Program: p, splitSizes: map[string]int{}, nonemptyText: map[string]bool{}, bound: map[s.Token]bool{}, fused: map[s.Node]val{}, session: session, uuid: uuid, values: map[s.Token]val{}}
	defer func() {
		if e := recover(); e != nil {
			if f, ok := e.(failure); ok {
				diagnostics = []s.Diagnostic{f.d}
			} else {
				panic(e)
			}
		}
	}()
	// A recovered recursive call must cross the native self-call boundary.
	// Never recursively inline an edited or detached definition.
	for _, x := range p.Recursive {
		if p.Dispatch == nil || p.Dispatch.Selectors[p.Calls[x].Decl.Name.Text] == "" {
			l.fail(x, "A recursive imported function needs its original dispatcher.")
		}
	}
	// Empty and absent have the same list transport. Pay for a bit
	// only when an observed mutable read lacks a dominating proof.
	l.presence = map[s.Token]string{}
	for x, r := range p.Calls {
		if r.Name != "present" && r.Name != "require" {
			continue
		}
		arg := x.Args[0].Value
		t := p.Types[arg]
		if t.Name == "List" && t.Optional && !t.Supplied {
			if key, ok := p.Symbols[arg]; ok {
				l.presence[key] = ""
			}
		}
	}
	l.at(p.Root.Tree)
	l.metadata()
	if p.Dispatch != nil {
		l.dispatch()
	} else {
		l.seq(p.Root.Tree.Body, false)
	}
	for k := range p.Setups {
		if !l.bound[k] {
			l.fail(k, "Bind this setup question to a reachable catalog action.")
		}
	}
	// Even display actions can pass through a value to the caller.
	if !p.Imported && !p.Terminates && l.lastAction != "" && l.lastAction != "exit" && l.lastAction != "output" && l.lastAction != "nothing" {
		l.raw("nothing", nil, false)
	}
	return nil
}

func ref(kind b.ReferenceKind, id string) val {
	r := &b.Reference{Kind: kind, ProducerID: id, OmitOutputName: true}
	if kind != b.RefActionResult {
		r.ProducerName = id
	}
	return val{Kind: b.ValReference, Ref: r}
}

func str(v string) val { return val{Kind: b.ValString, StrVal: v} }

func num(v float64) val {
	if math.Trunc(v) == v && math.Abs(v) <= 9007199254740991 {
		return val{Kind: b.ValInt, IntVal: int64(v)}
	}
	return val{Kind: b.ValFloat, FloatVal: v}
}

func boolean(v bool) val { return val{Kind: b.ValBool, BoolVal: v} }

func wire(v val) any {
	switch v.Kind {
	case b.ValInt:
		return v.IntVal
	case b.ValFloat:
		return v.FloatVal
	case b.ValString:
		return v.StrVal
	case b.ValBool:
		return v.BoolVal
	case b.ValNil:
		return nil
	}
	return v
}

func (l *lowerer) raw(id string, p params, out bool) val {
	var u string
	if out {
		u = l.uuid()
	}
	node := ir.NativeActionNode{AppleIdentifier: "is.workflow.actions." + id, Parameters: p, OutputUUID: u}
	l.must(l.session.EmitRawAction(node.AppleIdentifier, node.Parameters, u, "", ""))
	l.lastID, l.lastAction = u, id
	if out {
		return ref(b.RefActionResult, u)
	}
	return val{}
}

func (l *lowerer) material(v val) val {
	switch v.Kind {
	case b.ValReference:
		return v
	case b.ValBool:
		if v.BoolVal {
			return l.material(num(1))
		}
		return l.material(num(0))
	case b.ValInt, b.ValFloat:
		return l.raw("number", params{"WFNumberActionNumber": wire(v)}, true)
	case b.ValString, b.ValTextSegments:
		return l.raw("gettext", params{"WFTextActionText": wire(v)}, true)
	case b.ValDict:
		return l.raw("dictionary", params{"WFItems": v}, true)
	case b.ValList:
		if len(v.ListVal) == 0 {
			name := "empty-" + l.uuid()
			l.raw("nothing", nil, false)
			l.raw("setvariable", params{"WFVariableName": name}, false)
			return ref(b.RefMutableBinding, name)
		}
		rows := make([]any, len(v.ListVal))
		for i, item := range v.ListVal {
			if item.Kind == b.ValList {
				item = l.cell(item)
			}
			if item.Kind != b.ValString && item.Kind != b.ValTextSegments {
				item = l.material(item)
			}
			rows[i] = params{"WFItemType": 0, "WFValue": wire(item)}
		}
		return l.raw("list", params{"WFItems": rows}, true)
	}
	l.fail(l.source, "No verified producer for this value. Use a supported typed slot.")
	return val{}
}

func (l *lowerer) get(v val) val { return l.raw("getvariable", params{"WFVariable": v}, true) }

func (l *lowerer) forward(v val) val {
	if v.Kind == b.ValNil {
		return l.raw("nothing", nil, false)
	}
	v = l.material(v)
	if v.Ref.Kind != b.RefActionResult || v.Ref.ProducerID != l.lastID || len(v.Ref.Transformations) > 0 {
		return l.get(v)
	}
	return v
}

func (l *lowerer) capture(v val) val {
	if v.Ref != nil && v.Ref.Kind == b.RefMutableBinding {
		return l.get(v)
	}
	if v.Kind == b.ValTextSegments || v.Kind == b.ValList || v.Kind == b.ValDict {
		return l.material(v)
	}
	return v
}

func (l *lowerer) field(n, parent s.Node) val {
	if t := l.Types[n]; t.Name == "List" && t.Elem != nil && t.Elem.Name == "List" {
		l.fail(n, "Nested lists cannot cross a dictionary boundary losslessly. Project a row first.")
	}
	v := l.before(n, parent)
	if v.Kind == b.ValNil {
		l.fail(n, "A missing payload has no dictionary field codec.")
	}
	if v.Ref != nil {
		switch l.Types[n].Name {
		case "Number":
			v.ReferenceFieldKind = b.ReferenceFieldNumber
		case "List":
			v.ReferenceFieldKind = b.ReferenceFieldList
		case "Map", "Record":
			v.ReferenceFieldKind = b.ReferenceFieldDictionary
		case "Bool":
			l.fail(n, "Dynamic Boolean dictionary fields need a verified codec.")
		}
	}
	return v
}

func (l *lowerer) expr(n s.Node) val {
	if n == nil {
		return val{}
	}
	prev := l.source
	l.at(n)
	defer l.at(prev)
	switch x := n.(type) {
	case s.Token:
		switch x.Kind {
		case "null":
			l.fail(n, "JSON null needs a lossless native codec. It is distinct from none and text.")
		case "none":
			return val{}
		case "true", "false":
			return boolean(x.Kind == "true")
		case "NUM":
			return num(l.Literals[n].(float64))
		}
	case *s.String:
		if t, ok := a.Text(n); ok {
			return str(t)
		}
		v := val{Kind: b.ValTextSegments}
		var literal strings.Builder
		var attached bool
		for _, part := range x.Parts {
			switch y := part.(type) {
			case s.Token:
				literal.WriteString(y.Value)
				v.Segments = append(v.Segments, b.TextSegment{Text: y.Value})
			case *s.Hole:
				h := l.before(y.Value, x)
				if h.Kind == b.ValString {
					literal.WriteString(h.StrVal)
					v.Segments = append(v.Segments, b.TextSegment{Text: h.StrVal})
				} else {
					attached = true
					v.Segments = append(v.Segments, b.TextSegment{IsExpr: true, Reference: l.material(h).Ref})
				}
			}
		}
		// A reference-free template is literal text. Re-entering the Legacy
		// attachment parser would turn quoted JSON braces into variables.
		if !attached {
			return str(literal.String())
		}
		return v
	case *s.EnumValue:
		return str(l.Literals[n].(string))
	case *s.Path:
		if t, ok := l.Symbols[x]; ok {
			if l.Imported && t.Text == "Device" {
				return ref(b.RefSystemValue, "DeviceDetails")
			}
			if l.Imported && (t.Text == "CurrentDate" || t.Text == "Clipboard") {
				return ref(b.RefSystemValue, t.Text)
			}
			if t.Text == "ShortcutInput" {
				l.session.SetMetadata("hasShortcutInputVariables", true)
				return ref(b.RefExtensionInput, "")
			}
			if v, found := l.values[t]; found {
				return v
			}
		} else if wire, ok := l.Literals[n].(string); ok {
			return str(wire)
		}
	case *s.Group:
		return l.expr(x.Value)
	case *s.List:
		v := val{Kind: b.ValList}
		for _, item := range x.Elements {
			el := l.before(item, x)
			if l.Types[item].Name == "List" && el.Kind != b.ValList {
				el = l.cell(el)
			}
			v.ListVal = append(v.ListVal, el)
		}
		return v
	case *s.Map:
		v := val{Kind: b.ValDict}
		for _, p := range x.Pairs {
			v.DictVal = append(v.DictVal, b.DictEntry{Key: a.Literal(p.Key), Value: l.field(p.Value, x)})
		}
		return v
	case *s.Index:
		if key, ok := a.Text(x.Key); l.Imported && ok && key != "" && l.Types[x.Base].Name != "List" {
			base := l.material(l.expr(x.Base))
			ref := *base.Ref
			step := b.Transformation{Type: "WFDictionaryValueVariableAggrandizement", DictionaryKey: key}
			if ref.Kind == b.RefSystemValue && ref.ProducerName == "DeviceDetails" && len(ref.Transformations) == 0 {
				step = b.Transformation{Type: "WFPropertyVariableAggrandizement", PropertyName: key}
			}
			ref.Transformations = append(slices.Clone(ref.Transformations), step)
			base.Ref = &ref
			return base
		}
		return l.index(n, x.Base, x.Key)
	case *s.Call:
		return l.call(x, true)
	case *s.Unary:
		if x.Op.Text == "-" {
			if f, ok := l.Literals[n].(float64); ok {
				return num(f)
			}
			return l.math("-", num(0), l.expr(x.Value))
		}
		return l.predicateValue(x)
	case *s.Binary:
		switch x.Op.Text {
		case "??":
			left := l.expr(x.Left)
			if l.Imported && left.Ref != nil && (l.Types[x.Left].Name == "Text" || l.Types[x.Left].Name == "AnyContent") {
				return l.choose(l.optionalText(left), func() val { return left }, func() val { return l.expr(x.Right) })
			}
			if left.Kind == b.ValList && len(left.ListVal) == 0 || left.Kind == b.ValDict && len(left.DictVal) == 0 || left.Kind == b.ValNil || left.Kind == b.ValString && left.StrVal == "" {
				return l.expr(x.Right)
			}
			if left.Kind == b.ValString || left.Kind == b.ValBool || left.Kind == b.ValInt || left.Kind == b.ValFloat {
				return left
			}
			t := l.Types[x.Left]
			if t.Name == "AnyContent" || t.Name == "Union" || t.Name == "JSON" {
				if t.Shape == "" {
					l.fail(x.Left, "The shape of %s (opaque AnyContent) is unknown. ?? tests both absence and emptiness. Use a field with a known type, or handle a missing key separately with present(...).", l.SourceText(x.Left))
				}
				t.Name = t.PayloadName()
			}
			if left.Ref != nil && l.nonemptyText[left.Ref.ProducerID] || !t.Optional && (!container(t) || t.Nonempty) {
				return left
			}
			left = l.material(left)
			test := l.nonempty(left, t)
			return l.choose(test, func() val { return left }, func() val { return l.expr(x.Right) })
		case "+", "-", "*", "/", "%":
			return l.math(x.Op.Text, l.before(x.Left, x), l.expr(x.Right))
		case "&&":
			if v, ok := l.known(x.Left); ok {
				if !v {
					return boolean(false)
				}
				return l.expr(x.Right)
			}
			return l.choose(l.predicate(x.Left), func() val { return l.expr(x.Right) }, func() val { return boolean(false) })
		case "||":
			if v, ok := l.known(x.Left); ok {
				if v {
					return boolean(true)
				}
				return l.expr(x.Right)
			}
			return l.choose(l.predicate(x.Left), func() val { return boolean(true) }, func() val { return l.expr(x.Right) })
		default:
			return l.predicateValue(x)
		}
	case *s.Conditional:
		if v, ok := l.fused[x]; ok {
			return v
		}
		if truth, ok := l.known(x.Condition); ok && !l.Imported {
			if truth {
				return l.expr(x.Then)
			}
			return l.expr(x.Else)
		}
		return l.choose(l.predicate(x.Condition), func() val { return l.expr(x.Then) }, func() val { return l.expr(x.Else) })
	case *s.If, *s.Loop, *s.Menu:
		return l.control(n, true)
	}
	l.fail(n, "No verified lowering for %T.", n)
	return val{}
}

func (l *lowerer) math(op string, left, right val) val {
	var p params
	if l.Imported && (left.Kind == b.ValInt || left.Kind == b.ValFloat) {
		p = params{"WFInput": wire(left)}
	} else {
		p = params{"WFInput": l.material(left)}
	}
	if op == "%" {
		p["WFMathOperation"] = "…"
		p["WFScientificMathOperation"] = "Modulus"
		p["WFScientificMathOperand"] = wire(right)
	} else {
		p["WFMathOperation"] = strings.NewReplacer("*", "×", "/", "÷").Replace(op)
		p["WFMathOperand"] = wire(right)
	}
	return l.raw("math", p, true)
}

func (l *lowerer) seq(body []s.Node, result bool) val {
	for i, n := range body {
		l.at(n)
		switch x := n.(type) {
		case *s.Binding:
			if i+1 < len(body) && l.fuse(x, body[i+1]) {
				continue
			}
			v := l.expr(x.Value)
			// Keep a pure empty literal lazy only for a sole fallback read.
			if !l.emptyFallback(x) && !(l.Imported && x.Kind.Text == "var") {
				v = l.capture(v)
			}
			if x.Kind.Text == "var" {
				if l.Imported && v.Kind == b.ValNil {
					l.values[x.Name] = ref(b.RefMutableBinding, x.Name.Text)
					continue
				}
				if !l.Imported && l.Types[x].Optional && l.Types[x].Name != "List" && !scalarSlot(l.Types[x].Name) {
					l.fail(x.Name, "Use a scalar optional here. Collection slots need a separate presence discriminator.")
				}
				name := x.Name.Text + "-" + l.uuid()
				if l.Imported {
					name = x.Name.Text
				}
				if _, ok := l.presence[x.Name]; ok {
					l.presence[x.Name] = "present-" + name
					l.writePresence(x.Name, x.Value, v)
				}
				l.set(name, v)
				v = ref(b.RefMutableBinding, name)
			}
			l.values[x.Name] = v
		case *s.Assignment:
			old := l.values[l.Symbols[x]]
			lhs := old
			if x.Op.Text != "=" && l.writtenAfter(old, x.Name, x) {
				lhs = l.capture(old)
			}
			rhs := l.expr(x.Value)
			if x.Op.Text != "=" {
				rhs = l.math(x.Op.Text[:1], lhs, rhs)
			}
			l.writePresence(l.Symbols[x], x.Value, rhs)
			if l.Imported && rhs.Kind == b.ValNil {
				l.raw("nothing", nil, false)
				l.raw("setvariable", params{"WFVariableName": old.Ref.ProducerName}, false)
			} else {
				l.set(old.Ref.ProducerName, rhs)
			}
		case *s.Call:
			l.call(x, false)
		case *s.Exit:
			v := l.expr(x.Value)
			if x.Kind.Text == "return" && l.frame != nil {
				if x.Value != nil {
					l.set(l.frame.output, v)
				}
				l.set(l.frame.done, num(1))
				return val{}
			}
			return v
		case *s.If, *s.Loop, *s.Menu:
			if result && i == len(body)-1 {
				return l.control(n, true)
			}
			l.control(n, false)
			if l.frame != nil && returns(n) && i+1 < len(body) {
				id := l.active()
				l.seq(body[i+1:], false)
				l.raw("conditional", b.BuildIfEnd(id, ""), false)
				return val{}
			}
		}
	}
	return val{}
}

// Compute the presence bit from the source before overwriting the payload.
// Reading the contents back cannot distinguish none from a supplied [].
func (l *lowerer) writePresence(key s.Token, source s.Node, v val) {
	name := l.presence[key]
	if name == "" {
		return
	}
	t := l.Types[source]
	switch {
	case v.Kind == b.ValNil:
		l.set(name, num(0))
	case !t.Optional || t.Supplied:
		l.set(name, num(1))
	case l.presence[l.Symbols[source]] != "":
		l.set(name, ref(b.RefMutableBinding, l.presence[l.Symbols[source]]))
	default:
		l.fail(source, "Cannot determine optional list presence here. Test the source position before assigning.")
	}
}
func (l *lowerer) listPresence(n s.Node) val {
	name := l.presence[l.Symbols[n]]
	if name == "" {
		l.fail(n, "Cannot distinguish absent and empty list here. Test the source position before reading.")
	}
	return ref(b.RefMutableBinding, name)
}
