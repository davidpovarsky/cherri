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
		if t, ok := l.predicateTable(x); ok {
			return t
		}
		// The presence condition tests item count, including a single empty string.
		if call, ok := x.Left.(*s.Call); ok && x.Op.Text == ">" && l.Literals[x.Right] == float64(0) && l.Calls[call].Name == "count" && len(call.Args) == 1 && l.Types[call.Args[0].Value].Name == "List" {
			return condition{left: l.expr(call.Args[0].Value), code: 100}
		}
		if code, ok := map[string]int{"==": 4, "!=": 5, "<": 0, "<=": 1, ">": 2, ">=": 3}[x.Op.Text]; ok {
			left, right := l.before(x.Left, x), l.expr(x.Right)
			if l.Imported && right.Kind == b.ValNil && (code == 4 || code == 5) {
				return condition{left: left, code: code, right: params{}, kind: b.OperandString}
			}
			kind := b.OperandNumber
			kindName := l.Types[x.Left].Name
			// The native test requires an input attachment. Reverse a pure
			// literal comparison instead of inserting a Text/Number action.
			if right.Ref != nil && left.Ref == nil && (l.Types[x.Right].Name == "AnyContent" || l.Types[x.Right].Name == "JSON") {
				if _, literal := l.Literals[x.Left]; literal {
					left, right = right, left
					code = [...]int{2, 3, 0, 1, 4, 5}[code]
				}
			}
			if kindName == "AnyContent" || kindName == "JSON" || l.Imported && l.Types[x.Right].Name != "AnyContent" {
				kindName = l.Types[x.Right].Name
			}
			switch kindName {
			case "Number", "Bool":
			case "Date":
				kind = b.OperandDate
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
				if l.Imported && v.Ref != nil {
					return condition{left: v, code: 100}
				}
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
			if call, ok := x.Value.(*s.Call); ok && l.Calls[call].Name == "contains" {
				test := l.predicate(call)
				test.code = 999
				return test
			}
			if call, ok := x.Value.(*s.Call); ok && l.Calls[call].Name == "present" && l.Imported {
				return condition{left: l.expr(call.Args[0].Value), code: 101}
			}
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
	switch t.PayloadName() {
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
				// A nested loop result requires the same array field as a dictionary.
				if l.Types[n].Elem.IsDateList() {
					l.fail(n, a.DateArrayMessage)
				}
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
		// Older Shortcuts encode else-if directly on a middle marker.
		for l.Imported {
			next, ok := x.Else.(*s.If)
			if !ok {
				break
			}
			test := l.predicate(next.Condition)
			var m params
			if test.table != nil {
				m = b.BuildConditionalStart(b.ConditionSpec{GroupingIdentifier: id, IsLegacy: true, Conditions: test.table})
			} else {
				m = b.BuildIfStartTyped(id, l.material(test.left), test.code, test.right, test.other, test.kind, true)
			}
			m["WFControlFlowMode"] = 1
			l.raw("conditional", m, false)
			run(next.Then.Body)
			x = next
		}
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
		prompt := wire(l.expr(x.Prompt))
		labels := make([]string, len(x.Arms))
		titles := make([]any, len(x.Arms))
		for i, arm := range x.Arms {
			if literal, ok := a.Text(arm.Label); ok {
				labels[i], titles[i] = literal, literal
				continue
			}
			value := l.expr(arm.Label)
			titles[i] = wire(value)
			for _, segment := range value.Segments {
				if segment.IsExpr {
					labels[i] += segment.Reference.ProducerName
				} else {
					labels[i] += segment.Text
				}
			}
		}
		l.raw("choosefrommenu", b.BuildMenuStartItems(id, prompt, titles), false)
		for i, arm := range x.Arms {
			l.raw("choosefrommenu", b.BuildMenuCaseWithTitle(id, labels[i], titles[i]), false)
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
			if _, ok := l.Literals[x.Input]; !ok && !l.Imported {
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

// A single native predicate table is safe only when every clause already
// has its operands. Calls, reads with guards and mixed Boolean trees stay lazy.
func (l *lowerer) predicateTable(root *s.Binary) (condition, bool) {
	op := root.Op.Text
	if op != "&&" && op != "||" {
		return condition{}, false
	}
	var clauses []s.Node
	var collect func(s.Node) bool
	collect = func(n s.Node) bool {
		if g, ok := n.(*s.Group); ok {
			return collect(g.Value)
		}
		// Imported presence tests of an existing attachment use one native
		// predicate, including on the middle marker of an else-if.
		if l.Imported {
			v := n
			if neg, ok := v.(*s.Unary); ok && neg.Op.Text == "!" {
				v = neg.Value
			}
			if call, ok := v.(*s.Call); ok && l.Calls[call].Name == "present" {
				path, ok := call.Args[0].Value.(*s.Path)
				if !ok || l.values[l.Symbols[path]].Ref == nil && l.Symbols[path].Text != "ShortcutInput" {
					return false
				}
				clauses = append(clauses, n)
				return true
			}
		}
		x, ok := n.(*s.Binary)
		if !ok {
			return false
		}
		if x.Op.Text == op {
			return collect(x.Left) && collect(x.Right)
		}
		switch x.Op.Text {
		case "==", "!=", "<", ">", "<=", ">=":
		default:
			return false
		}
		path, ok := x.Left.(*s.Path)
		if !ok || (l.values[l.Symbols[path]].Ref == nil && l.Symbols[path].Text != "ShortcutInput") {
			return false
		}
		switch v := x.Right.(type) {
		case *s.Path, s.Token:
		case *s.String:
			// A variable-only text token is data in the predicate table.
			// Evaluating a call in a hole would break short-circuiting.
			for _, part := range v.Parts {
				if hole, ok := part.(*s.Hole); ok {
					path, ok := hole.Value.(*s.Path)
					if !ok || !l.Imported || l.values[l.Symbols[path]].Ref == nil {
						return false
					}
				}
			}
		default:
			return false
		}
		clauses = append(clauses, x)
		return true
	}
	if !collect(root) {
		return condition{}, false
	}
	var items []any
	for _, clause := range clauses {
		test := l.predicate(clause)
		m := b.BuildIfStartTyped("", params{"Type": "Variable", "Variable": test.left}, test.code, test.right, test.other, test.kind, false)
		delete(m, "GroupingIdentifier")
		delete(m, "WFControlFlowMode")
		items = append(items, m)
	}
	prefix := 0
	if op == "&&" {
		prefix = 1
	}
	return condition{table: params{"WFSerializationType": "WFContentPredicateTableTemplate", "Value": params{"WFActionParameterFilterPrefix": prefix, "WFActionParameterFilterTemplates": items, "WFContentPredicateBoundedDate": false}}}, true
}
