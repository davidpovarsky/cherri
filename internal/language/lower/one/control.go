package one

import (
	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	b "github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

type condition struct {
	table        any
	left         val
	code         int
	right, other any
	kind         b.ConditionOperandType
}

func (l *lowerer) begin(test condition) string {
	id := l.uuid()
	if test.table != nil {
		l.raw("conditional", b.BuildConditionalStart(b.ConditionSpec{GroupingIdentifier: id, IsLegacy: true, Conditions: test.table}), false)
		return id
	}
	l.raw("conditional", b.BuildIfStartTyped(id, l.material(test.left), test.code, test.right, test.other, test.kind, true), false)
	return id
}

func (l *lowerer) choose(test condition, yes, no func() val) val {
	id := l.begin(test)
	l.forward(yes())
	l.raw("conditional", b.BuildIfElse(id), false)
	l.forward(no())
	return l.raw("conditional", b.BuildIfEnd(id, ""), true)
}

func (l *lowerer) predicateValue(n s.Node) val {
	return l.choose(l.predicate(n), func() val { return boolean(true) }, func() val { return boolean(false) })
}

func (l *lowerer) predicate(n s.Node) condition {
	switch x := n.(type) {
	case *s.Group:
		return l.predicate(x.Value)
	case *s.Binary:
		// The presence condition tests item count, including a single empty string.
		if call, ok := x.Left.(*s.Call); ok && x.Op.Text == ">" && l.Literals[x.Right] == float64(0) && l.Calls[call].Name == "count" && len(call.Args) == 1 && l.Types[call.Args[0].Value].Name == "List" {
			return condition{left: l.expr(call.Args[0].Value), code: 100}
		}
		if code, ok := map[string]int{"==": 4, "!=": 5, "<": 0, "<=": 1, ">": 2, ">=": 3}[x.Op.Text]; ok {
			left, right := l.before(x.Left, x), l.expr(x.Right)
			kind := b.OperandNumber
			switch l.Types[x.Left].Name {
			case "Number", "Bool":
			case "Date":
				kind = b.OperandDate
				if code == 0 {
					code = 1001
				} else if code == 2 {
					code = 1000
				}
			default:
				kind = b.OperandString
			}
			return condition{left: left, code: code, right: wire(right), kind: kind}
		}
	case *s.Call:
		name := l.Calls[x].Name
		switch name {
		case "present", "empty":
			arg := x.Args[0].Value
			v := l.expr(arg)
			if name == "present" {
				if v.Kind == b.ValNil {
					return truth(boolean(false))
				}
				if !l.Types[arg].Optional || l.Types[arg].Supplied {
					return truth(boolean(true))
				}
				if l.Types[arg].Name == "List" {
					return truth(l.listPresence(arg))
				}
				return condition{left: v, code: 100}
			}
			test := l.nonempty(v, l.Types[arg])
			test.code = map[int]int{100: 101, 5: 4, 2: 4}[test.code]
			return test
		case "between", "isToday", "contains", "beginsWith", "endsWith":
			args := make([]val, len(x.Args))
			for i, arg := range x.Args {
				args[l.Calls[x].Slots[i]] = l.before(arg.Value, x)
			}
			test := condition{left: args[0], code: map[string]int{"between": 1003, "isToday": 1002, "contains": 99, "beginsWith": 8, "endsWith": 9}[name], kind: b.OperandString}
			if len(args) > 1 {
				test.right = wire(args[1])
			}
			if len(args) > 2 {
				test.other = wire(args[2])
				test.kind = b.OperandNumber
				if l.Types[x.Args[0].Value].Name == "Date" {
					test.kind = b.OperandDate
				}
			}
			return test
		}
	case *s.Unary:
		if x.Op.Text == "!" {
			return condition{left: l.expr(x.Value), code: 5, right: 1, kind: b.OperandNumber}
		}
	}
	return truth(l.expr(n))
}

func truth(v val) condition { return condition{left: v, code: 4, right: 1, kind: b.OperandNumber} }

func container(t a.Type) bool {
	return t.Name == "Text" || t.Name == "List" || t.Name == "Record" || t.Name == "Map"
}

func (l *lowerer) nonempty(v val, t a.Type) condition {
	switch t.Name {
	case "Text":
		v = l.material(v)
		if t.Optional {
			return l.optionalText(v)
		}
		return condition{left: v, code: 5, right: "", kind: b.OperandString}
	case "Record", "Map":
		v = l.raw("getvalueforkey", params{"WFInput": l.material(v), "WFGetDictionaryValueType": "All Keys"}, true)
	case "AnyContent", "JSON", "Union":
		l.fail(l.source, "Convert the opaque payload to a known type before testing emptiness.")
	}
	return condition{left: v, code: 100}
}

func (l *lowerer) guard(bad condition, message string) {
	id := l.begin(bad)
	l.raw("alert", params{"WFAlertActionMessage": message, "WFAlertActionCancelButtonShown": false}, false)
	l.raw("exit", nil, false)
	l.raw("conditional", b.BuildIfEnd(id, ""), false)
}

func (l *lowerer) index(n, base, key s.Node) val {
	return l.indexOr(n, base, key, func() val { return val{} }, false)
}

func (l *lowerer) indexOr(n, base, key s.Node, missing func() val, required bool) val {
	v := l.material(l.before(base, n))
	k := l.expr(key)
	if l.Types[base].Name != "List" {
		return l.raw("getvalueforkey", params{"WFInput": v, "WFGetDictionaryValueType": "Value", "WFDictionaryKey": wire(k)}, true)
	}
	read := func() val {
		item := l.raw("getitemfromlist", params{"WFInput": v, "WFItemSpecifier": "Item At Index", "WFItemIndex": wire(k)}, true)
		return l.payload(item, *l.Types[base].Elem)
	}
	if pos, ok := l.Literals[key].(float64); ok && pos >= 1 && pos <= float64(l.splitSizes[v.Ref.ProducerID]) {
		item := read()
		l.nonemptyText[item.Ref.ProducerID] = true
		return item
	}
	if !l.Types[n].Optional {
		return read()
	}
	if _, fixed := l.Literals[key]; !fixed {
		l.guard(condition{left: k, code: 2, right: a.MaxPosition, kind: b.OperandNumber}, "List position exceeds the exact integer limit.")
		l.guard(condition{left: k, code: 0, right: 1, kind: b.OperandNumber}, "List positions start at one.")
		l.guard(condition{left: l.math("%", k, num(1)), code: 5, right: 0, kind: b.OperandNumber}, "Use an integral position.")
	}
	count := l.raw("count", params{"Input": v, "WFCountType": "Items"}, true)
	if required {
		l.guard(condition{left: count, code: 0, right: wire(k), kind: b.OperandNumber}, "Required list item is missing.")
		return read()
	}
	return l.choose(condition{left: count, code: 3, right: wire(k), kind: b.OperandNumber}, read, missing)
}

func (l *lowerer) control(n s.Node, result bool) val {
	run := func(body []s.Node) {
		v := l.seq(body, result)
		if result {
			if _, loop := n.(*s.Loop); loop && l.Types[n].Elem != nil && l.Types[n].Elem.Name == "List" {
				v = l.cell(v)
			}
			l.forward(v)
		}
		l.at(n)
	}
	switch x := n.(type) {
	case *s.If:
		if v, known := l.known(x.Condition); known && !l.Imported {

			if v {
				return l.seq(x.Then.Body, result)
			}
			if block, ok := x.Else.(*s.Block); ok {
				return l.seq(block.Body, result)
			}
			if x.Else != nil {
				return l.control(x.Else, result)
			}
			return val{}
		}
		id := l.begin(l.predicate(x.Condition))
		run(x.Then.Body)
		if x.Else != nil {
			l.raw("conditional", b.BuildIfElse(id), false)
			if block, ok := x.Else.(*s.Block); ok {
				run(block.Body)
			} else {
				nested := l.control(x.Else, result)
				if result {
					l.forward(nested)
				}
			}
		}
		return l.raw("conditional", b.BuildIfEnd(id, ""), result)
	case *s.Menu:
		id := l.uuid()
		var labels []string
		for _, arm := range x.Arms {
			labels = append(labels, a.Literal(arm.Label))
		}
		l.raw("choosefrommenu", b.BuildMenuStart(id, wire(l.expr(x.Prompt)), labels), false)
		for i, arm := range x.Arms {
			l.raw("choosefrommenu", b.BuildMenuCase(id, labels[i]), false)
			run(arm.Body)
		}
		return l.raw("choosefrommenu", b.BuildMenuEnd(id, ""), result)
	case *s.Loop:
		id := l.uuid()
		v := l.expr(x.Input)
		action := "repeat.count"
		old := l.loops
		defer func() { l.loops = old }()
		if x.Kind.Text == "repeat" {
			if _, ok := l.Literals[x.Input]; !ok {
				if call, ok := x.Input.(*s.Call); !ok || l.Calls[call].Name != "count" {
					l.guard(condition{left: v, code: 2, right: a.MaxPosition, kind: b.OperandNumber}, "Repeat count exceeds the exact integer limit.")
					l.guard(condition{left: v, code: 0, right: 0, kind: b.OperandNumber}, "Negative repeat count.")
					l.guard(condition{left: l.math("%", v, num(1)), code: 5, right: 0, kind: b.OperandNumber}, "Fractional repeat count.")
				}
			}
			l.raw(action, b.BuildRepeatCountStart(id, wire(v)), false)
			l.loops = l.loops.Enter(syntax.CountLoop)
		} else {
			action = "repeat.each"
			l.raw(action, b.BuildRepeatEachStart(id, l.material(v)), false)
			l.loops = l.loops.Enter(syntax.EachLoop)
			name, _ := l.loops.NativeName(l.loops.Item())
			l.values[x.Names[0]] = l.payload(ref(b.RefLoopItem, name), *l.Types[x.Input].Elem)
		}
		if x.Kind.Text == "repeat" || len(x.Names) > 1 {
			name, _ := l.loops.NativeName(l.loops.Index())
			l.values[x.Names[len(x.Names)-1]] = ref(b.RefLoopIndex, name)
		}
		if l.frame != nil && returns(x.Body) {
			guard := l.active()
			run(x.Body.Body)
			l.raw("conditional", b.BuildIfEnd(guard, ""), false)
		} else {
			run(x.Body.Body)
		}
		return l.raw(action, b.BuildLoopEnd(id, ""), result)
	}
	l.fail(n, "Unsupported control result.")
	return val{}
}
