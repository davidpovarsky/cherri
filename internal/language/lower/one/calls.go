package one

import (
	"slices"
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	b "github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func (l *lowerer) recordAction(x *s.Call, identifier string) {
	if trace, ok := l.session.(interface{ RecordOneAction(string, string) }); ok {
		trace.RecordOneAction(a.Name(x.Path), identifier)
	}
}

func (l *lowerer) call(x *s.Call, out bool) val {
	l.at(x)
	defer l.at(x)
	r := l.Calls[x]
	if d := r.Decl; d != nil {
		if l.Dispatch != nil {
			if token, ok := l.Dispatch.Selectors[d.Name.Text]; ok {
				return l.selfCall(x, token, out)
			}
		}
		if x.Span.Document == l.Root.Tree.File.ID {
			parent := l.callsite
			l.callsite = x
			defer func() { l.callsite = parent }()
		}
		args := make([]val, len(d.Params))
		supplied := make([]bool, len(args))
		for i, k := range r.Slots {
			args[k] = l.capture(l.expr(x.Args[i].Value))
			supplied[k] = true
		}
		for i, p := range d.Params {
			if !supplied[i] {
				args[i] = l.expr(p.Default)
			}
			l.values[p.Name] = args[i]
		}
		if d.Descriptor != nil {
			return l.custom(d, args, out)
		}
		return l.function(d)
	}
	for _, arg := range x.Args {
		t := l.Types[arg.Value]
		if t.Name == "List" && t.Elem != nil && t.Elem.Name == "List" {
			switch r.Name {
			case "count", "getFirstItem", "getLastItem", "getRandomItem", "getListItem", "empty", "require", "present":
			default:
				l.fail(arg.Value, "Nested lists cannot cross this native boundary losslessly. Project a row first.")
			}
		}
	}
	arg := func(i int) val { return l.before(x.Args[i].Value, x) }
	rawCall := func(id string, p params, result bool) val {
		v := l.raw(id, p, result)
		l.recordAction(x, "is.workflow.actions."+id)
		return v
	}
	switch r.Name {
	case "append":
		var value, target val
		for i, k := range r.Slots {
			if k == 1 {
				target = arg(i)
			} else {
				value = arg(i)
			}
		}
		return l.raw("appendvariable", params{"WFVariableName": target.Ref.ProducerName, "WFInput": l.material(value)}, out)
	case "calculateExpression":
		return l.raw("calculateexpression", params{"Input": wire(arg(0))}, out)
	case "date":
		if l.Imported {
			return l.raw("date", params{"WFDateActionMode": "Specified Date", "WFDateActionDate": wire(arg(0))}, out)
		}
	case "getVariable":
		return l.get(l.material(arg(0)))
	case "output":
		if len(x.Args) == 0 {
			return l.raw("output", nil, false)
		}
		v := arg(0)
		if v.Kind != b.ValString && v.Kind != b.ValTextSegments {
			v = l.material(v)
		}
		return rawCall("output", params{"WFOutput": wire(v)}, false)
	case "stop":
		return rawCall("exit", nil, false)
	case "qty":
		m, u := arg(0), arg(1)
		if unit, ok := l.Literals[x].(string); ok {
			u = str(unit)
		}
		return val{Kind: b.ValRawNative, RawNativeVal: &b.QuantityValue{Magnitude: m, Unit: u}}
	case "color":
		color := params{"WFColorRepresentationType": "WFColorRepresentationTypeCGColor"}
		for i, k := range []string{"redComponent", "greenComponent", "blueComponent", "alphaComponent"} {
			color[k] = l.Literals[x.Args[i].Value]
		}
		return val{Kind: b.ValRawNative, RawNativeVal: color}
	case "number":
		if l.Imported {
			if _, ok := x.Args[0].Value.(*s.Binary); ok {
				return arg(0)
			}
			if _, ok := l.Literals[x]; !ok {
				return l.raw("number", params{"WFNumberActionNumber": arg(0)}, true)
			}
			return l.raw("number", params{"WFNumberActionNumber": wire(num(l.Literals[x].(float64)))}, true)
		}
		return num(l.Literals[x].(float64))
	case "Ask":
		return rawCall("ask", params{"WFAskActionPrompt": wire(arg(0)), "WFInputType": l.Types[x].Name}, true)
	case "getListItem":
		if l.Imported {
			return l.raw("getitemfromlist", params{"WFInput": arg(0), "WFItemSpecifier": "Item At Index", "WFItemIndex": wire(arg(1))}, true)
		}
		return l.index(x, x.Args[0].Value, x.Args[1].Value)
	case "require":
		if idx, ok := x.Args[0].Value.(*s.Index); ok && l.Types[idx.Base].Name == "List" {
			return l.indexOr(idx, idx.Base, idx.Key, nil, true)
		}
		v := arg(0)
		if v.Kind == b.ValNil {
			l.fail(x, "Cannot require an absent value.")
		}
		if idx, ok := x.Args[0].Value.(*s.Index); ok {
			if key, lit := l.Literals[idx.Key].(string); lit && l.Types[idx.Base].Guaranteed[key] {
				return v
			}
		}
		if t := l.Types[x.Args[0].Value]; t.Optional && !t.Supplied {
			if t.Name == "List" {
				l.guard(condition{left: l.listPresence(x.Args[0].Value), code: 4, right: 0, kind: b.OperandNumber}, "Required value is missing.")
				return v
			}
			l.guard(condition{left: v, code: 101}, "Required value is missing.")
		}
		return v
	case "present", "empty", "isToday", "between", "contains", "beginsWith", "endsWith":
		return l.predicateValue(x)
	case "native.action", "native.plist", "native.ref", "native.workflow":
		return l.native(x, out)
	}
	if x.Callback != nil && r.Name != "paginate" {
		return l.callback(x, out)
	}
	call := b.ResolvedCall{DefinitionID: r.Action.ID, VariantID: r.Action.Variant, AppleIdentifier: r.Action.AppleIdentifier, NodeID: l.uuid(), SourceDocument: string(x.Span.Document)}
	if out {
		call.OutputUUID = call.NodeID
	}
	if r.DateOp != "" {
		k := r.View.LabelAliases["operation"]
		p := r.Action.Parameters[k]
		call.Arguments = append(call.Arguments, b.CallArgument{ParameterID: p.ID, Position: k, StaticType: "Text", Value: str(strings.ToUpper(r.DateOp[:1]) + r.DateOp[1:])})
	}
	for i, k := range r.Slots {
		if r.Magnitude >= 0 {
			if i == r.Magnitude {
				k = r.View.LabelAliases["unit"]
			} else if k == r.View.LabelAliases["unit"] {
				continue
			}
		}
		p := r.Action.Parameters[k]
		n := x.Args[i].Value
		v := arg(i)
		if i == r.Magnitude {
			v = val{Kind: b.ValRawNative, RawNativeVal: &b.QuantityValue{Magnitude: v, Unit: str(r.Unit)}}
		}
		filter := r.View.TextFilterKey != "" && k == r.View.Primary
		if filter && r.FilterText {
			v = val{Kind: b.ValDict, DictVal: []b.DictEntry{{Key: r.View.TextFilterKey, Value: v}}}
		}
		if p.Variadic {
			if v.Kind != b.ValList {
				l.fail(n, "Pass a list literal for this variadic slot.")
			}
			for _, item := range v.ListVal {
				call.Arguments = append(call.Arguments, b.CallArgument{ParameterID: p.ID, Position: k, Value: item})
			}
			continue
		}
		// A legacy property setter can carry an inline date, quantity or collection, with
		// no preceding Text action. Keep dynamic references as attachments.
		inlineProperty := l.Imported && (r.Action.ID == "editEvent" || r.Action.ID == "editReminder") && p.Label == "newValue"
		if quantity, ok := v.RawNativeVal.(*b.QuantityValue); inlineProperty && ok {
			v.RawNativeVal = (*b.InlineQuantity)(quantity)
		}
		if !inlineProperty && !(l.Imported && p.RawType == "array" && p.WireKey == "" && v.Kind == b.ValList) && !filter && !(p.RawType == "color" && v.Kind == b.ValRawNative) && (slices.Contains(r.View.Materialize, p.Label) || b.ParameterRequiresReference(p.Codec, p.WireKey, p.AcceptedForms, v.Kind == b.ValTextSegments) || v.Kind == b.ValList || v.Kind == b.ValDict && p.TypeName == "AnyContent") {
			v = l.material(v)
		}
		call.Arguments = append(call.Arguments, b.CallArgument{StaticType: l.Types[n].Name, ParameterID: p.ID, Position: k, Value: v})
	}
	for k, p := range r.Action.Parameters {
		// The native travel action represents an omitted start explicitly.
		// Keep the 3.0 marker without evaluating a second location action.
		if r.Name == "getTravelTime" && p.WireKey == "WFGetDirectionsCustomLocation" && !slices.Contains(r.Slots, k) {
			call.Arguments = append(call.Arguments, b.CallArgument{ParameterID: p.ID, Position: k, StaticType: p.TypeName, Value: val{Kind: b.ValRawNative, RawNativeVal: params{"isCurrentLocation": true}}})
		}
		if def, ok := r.View.Defaults[p.Label]; ok && !slices.Contains(r.Slots, k) {
			call.Arguments = append(call.Arguments, b.CallArgument{ParameterID: p.ID, Position: k, StaticType: p.TypeName, Value: boolean(def)})
		}
	}
	// A model-less Shortcuts action predates the explicit provider
	// variants. Selecting a provider here would silently change the request.
	if l.Imported && r.Action.ID == "askLLM" {
		m := params{}
		for _, arg := range call.Arguments {
			key := r.Action.Parameters[arg.Position].WireKey
			if key == "" {
				l.fail(x, "Unmapped model parameter.")
			}
			m[key] = wire(arg.Value)
		}
		if m["WFLLMModel"] == nil {
			return l.raw("askllm", m, out)
		}
	}
	var id string
	var e error
	if x.Callback != nil {
		id, e = l.paginate(x, call)
	} else {
		id, e = l.session.EmitResolvedCall(call)
		if e == nil {
			l.recordAction(x, call.AppleIdentifier)
		}
	}
	l.must(e)
	for i, k := range r.Slots {
		if q := l.Setups[l.Symbols[x.Args[i].Value]]; q != nil {
			l.bound[q.Name] = true
			l.must(l.session.BindImportQuestion(q.Name.Text, r.Action.Parameters[k].WireKey, call.NodeID))
		}
	}
	// M2-032..036: this exact pattern must yield a nonempty first match
	// if the literal subject has an ASCII digit. Keep the Text Match itself.
	if out && r.Name == "matchText" && len(x.Args) == 2 {
		var pattern, subject string
		for i, k := range r.Slots {
			text, _ := l.Literals[x.Args[i].Value].(string)
			switch r.Action.Parameters[k].WireKey {
			case "WFMatchTextPattern":
				pattern = text
			case "text", "WFInput":
				subject = text
			}
		}
		if pattern == "[0-9]+" && strings.ContainsAny(subject, "0123456789") {
			l.splitSizes[id] = 1
		}
	}
	if out && r.Name == "splitText" && len(x.Args) == 2 {
		text, _ := l.Literals[x.Args[0].Value].(string)
		sep, _ := l.Literals[x.Args[1].Value].(string)
		if n := simpleSplitSize(text, sep); n > 0 {
			l.splitSizes[id] = n
		}
	}
	l.lastID = id
	l.lastAction = strings.TrimPrefix(call.AppleIdentifier, "is.workflow.actions.")
	if out {
		v := ref(b.RefActionResult, id)
		if r.Name == "getFirstItem" || r.Name == "getLastItem" || r.Name == "getRandomItem" {
			return l.payload(v, l.Types[x])
		}
		return v
	}
	return val{}
}

// Inlining is safe when no return can bypass a continuation or leave a loop.
func inlineable(body []s.Node) bool {
	for i, n := range body {
		if returns(n) && i != len(body)-1 {
			return false
		}
		switch x := n.(type) {
		case *s.Loop:
			if returns(x.Body) {
				return false
			}
		case *s.If:
			if !inlineable(x.Then.Body) || x.Else != nil && !inlineable([]s.Node{x.Else}) {
				return false
			}
		case *s.Block:
			if !inlineable(x.Body) {
				return false
			}
		case *s.Menu:
			for _, arm := range x.Arms {
				if !inlineable(arm.Body) {
					return false
				}
			}
		}
	}
	return true
}

func returns(n s.Node) bool {
	switch x := n.(type) {
	case *s.Exit:
		return x.Kind.Text == "return"
	case *s.If:
		return returns(x.Then) || returns(x.Else)
	case *s.Loop:
		return returns(x.Body)
	case *s.Block:
		for _, v := range x.Body {
			if returns(v) {
				return true
			}
		}
	case *s.Menu:
		for _, arm := range x.Arms {
			for _, v := range arm.Body {
				if returns(v) {
					return true
				}
			}
		}
	case *s.Binding:
		return returns(x.Value)
	case *s.Assignment:
		return returns(x.Value)
	}
	return false
}

func (l *lowerer) callback(x *s.Call, out bool) val {
	if l.Calls[x].Name == "cache" {
		return l.cache(x)
	}
	if l.Calls[x].Name != "measure" {
		l.fail(x.Callback, "No verified One schedule for this callback.")
	}
	key := a.Literal(x.Args[0].Value) + "-" + l.uuid()
	timer := func(name, label string) error {
		if !l.session.DiagnosticsEnabled() {
			return nil
		}
		action, _ := schema.DefaultRegistry().LookupAction(name)
		if action == nil {
			l.fail(x, "Timer contract unavailable.")
		}
		_, err := l.session.EmitResolvedCall(b.ResolvedCall{DefinitionID: name, Arguments: []b.CallArgument{{Position: 0, Value: str(label)}}})
		return err
	}
	if !out {
		l.must(b.EmitScopedMeasureVoid(key, timer, func() error { l.seq(x.Callback.Body.Body, false); return nil }, func() error { l.raw("nothing", nil, false); return nil }))
		return val{}
	}
	v, e := b.EmitScopedMeasure(key, timer, func() (val, error) { return l.seq(x.Callback.Body.Body, true), nil }, func(v val) bool { return v.Ref != nil && v.Ref.Kind == b.RefActionResult }, func(v val, final bool) (val, error) {
		if final && !l.session.DiagnosticsEnabled() {
			return v, nil
		}
		return l.forward(v), nil
	})
	l.must(e)
	return v
}
