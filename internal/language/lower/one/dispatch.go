package one

import (
	"fmt"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	b "github.com/electrikmilk/cherri/internal/language/backend"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

// Keep the original self-invocation boundary. Inlining a recovered function
// would change ShortcutInput, exit behaviour and variable isolation.
func (l *lowerer) dispatch() {
	input := ref(b.RefExtensionInput, "")
	l.session.SetMetadata("hasShortcutInputVariables", true)
	get := func(dict val, key string) val {
		m := params{"WFInput": dict, "WFDictionaryKey": key}
		if l.Dispatch.Modern || l.Dispatch.ExplicitLookups {
			m["WFGetDictionaryValueType"] = "Value"
		}
		return l.raw("getvalueforkey", m, true)
	}
	nothing := func() { l.raw("nothing", nil, false) }
	end := func(id string) { l.raw("conditional", b.BuildIfEnd(id, ""), false) }
	eq := func(v val, rhs any) string {
		return l.begin(condition{left: v, code: 4, right: rhs, kind: b.OperandString})
	}
	var selector, args, dict val
	var first, second, third string
	if l.Dispatch.Modern {
		flag := "_cherri_is_fn"
		l.set(flag, str("0"))
		l.set(l.Dispatch.Caller, input)
		first = l.begin(condition{left: input, code: 100})
		dict = l.raw("detect.dictionary", params{"WFInput": input}, true)
		marker := get(dict, "cherri_functions")
		second = eq(get(dict, "_cherri_magic"), "__cherri_fn_envelope_v2__")
		third = eq(marker, "1")
		l.set(flag, str("1"))
		l.set(l.Dispatch.Caller, get(dict, "_cherri_caller_input"))
		end(third)
		end(second)
		end(first)
		first = eq(ref(b.RefMutableBinding, flag), "1")
		dict = l.raw("detect.dictionary", params{"WFInput": input}, true)
		selector = get(dict, "function")
		args = get(dict, "arguments")
	} else {
		first = l.begin(condition{left: input, code: 100})
		empty := l.material(val{Kind: b.ValDict})
		kind := l.raw("getitemtype", params{"WFInput": empty}, true)
		actual := l.raw("getitemtype", params{"WFInput": input}, true)
		second = eq(actual, kind)
		dict = l.raw("detect.dictionary", params{"WFInput": input}, true)
		marker := l.raw("number", params{"WFNumberActionNumber": get(dict, "cherri_functions")}, true)
		third = l.begin(condition{left: marker, code: 4, right: 1, kind: b.OperandNumber})
		name := get(dict, "function")
		selector = l.material(val{Kind: b.ValTextSegments, Segments: []b.TextSegment{{IsExpr: true, Reference: name.Ref}}})
		args = get(dict, "arguments")
	}
	for _, node := range l.Root.Tree.Body {
		d, ok := node.(*s.Definition)
		if !ok || d.Body == nil {
			continue
		}
		token, ok := l.Dispatch.Selectors[d.Name.Text]
		if !ok {
			continue
		}
		l.at(d)
		group := eq(selector, token)
		for i, p := range d.Params {
			if _, packed := l.Dispatch.Packed[d.Name.Text]; packed {
				if len(d.Params) != 1 {
					l.fail(d, "Keep the imported argument container.")
				}
				l.values[p.Name] = args
				if l.Dispatch.Modern {
					l.values[p.Name] = dict
				}
				continue
			}
			if l.Dispatch.Modern {
				l.values[p.Name] = get(dict, fmt.Sprintf("arg_%d", i))
			} else {
				l.values[p.Name] = l.raw("getitemfromlist", params{"WFInput": args, "WFItemSpecifier": "Item At Index", "WFItemIndex": i + 1}, true)
			}
		}
		// A terminal branch already performs its own output on each path.
		v := l.seq(d.Body.Body, d.Type != nil && !l.Dispatch.Terminal[d.Name.Text])
		if d.Type != nil && !l.Dispatch.Terminal[d.Name.Text] {
			l.raw("output", params{"WFOutput": wire(v)}, false)
		}
		if l.Dispatch.Compact && d.Type == nil {
			l.raw("output", nil, false)
		} else if !l.Dispatch.Modern && !l.Dispatch.Compact {
			nothing()
		}
		end(group)
		if !l.Dispatch.Modern && !l.Dispatch.Compact {
			nothing()
		}
	}
	if l.Dispatch.Modern {
		l.raw("exit", nil, false)
		l.raw("conditional", b.BuildIfElse(first), false)
		l.seq(l.Root.Tree.Body, false)
		end(first)
		if l.Dispatch.TrailingNothing {
			nothing()
		}
	} else {
		l.raw("output", nil, false)
		for _, id := range []string{third, second, first} {
			if !l.Dispatch.Compact {
				nothing()
			}
			end(id)
		}
		if !l.Dispatch.Compact {
			nothing()
		}
		l.seq(l.Root.Tree.Body, false)
	}
}

func (l *lowerer) selfCall(x *s.Call, token string, out bool) val {
	r := l.Calls[x]
	args := make([]val, len(r.Decl.Params))
	for i, k := range r.Slots {
		// An inline Ask token on a legacy function argument is evaluated
		// by the call dictionary, without an extra Ask for Input action.
		if q, ok := x.Args[i].Value.(*s.Call); ok && !l.Dispatch.Modern && l.Calls[q].Name == "Ask" {
			if prompt, ok := a.Text(q.Args[0].Value); ok {
				args[k] = val{Kind: b.ValTextSegments, Segments: []b.TextSegment{{IsExpr: true, Reference: ref(b.RefAskEachTime, prompt).Ref}}}
				continue
			}
		}
		args[k] = l.expr(x.Args[i].Value)
	}
	if slots, packed := l.Dispatch.Packed[r.Decl.Name.Text]; packed {
		if len(args) != 1 || slots > len(l.Root.Tree.Tokens) || slots < 0 {
			l.fail(x, "Invalid dispatcher argument count.")
		}
		if l.Dispatch.Modern {
			if args[0].Kind != b.ValDict {
				l.fail(x, "Pass an argument map literal.")
			}
			fields := args[0].DictVal
			args = make([]val, slots)
			for _, field := range fields {
				var k int
				if _, err := fmt.Sscanf(field.Key, "arg_%d", &k); err != nil || k < 0 || k >= slots || fmt.Sprintf("arg_%d", k) != field.Key {
					l.fail(x, "Unknown function argument field %s.", field.Key)
				}
				args[k] = field.Value
			}
		} else {
			if args[0].Kind != b.ValList {
				l.fail(x, "Pass an argument list literal.")
			}
			args = args[0].ListVal
		}
	}
	payload := params{"function": token, "cherri_functions": 1}
	values := make([]any, len(args))
	for i, v := range args {
		values[i] = wire(v)
	}
	if l.Dispatch.Modern {
		payload["_cherri_magic"] = "__cherri_fn_envelope_v2__"
		payload["cherri_functions"] = "1"
		payload["_cherri_caller_input"] = ref(b.RefMutableBinding, l.Dispatch.Caller)
		for i, v := range values {
			if v == nil {
				payload[fmt.Sprintf("has_arg_%d", i)] = "0"
				continue
			}
			payload[fmt.Sprintf("arg_%d", i)] = v
			payload[fmt.Sprintf("has_arg_%d", i)] = "1"
		}
	}
	payload["arguments"] = values
	value := l.raw("dictionary", params{"WFItems": payload}, true)
	return l.raw("runworkflow", params{"WFInput": value, "WFWorkflow": params{"isSelf": true}}, out)
}
