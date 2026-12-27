package one

import (
	"maps"
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	b "github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func (l *lowerer) metadata() {
	l.session.SetMetadata("workflowTypes", []string{})
	for key, value := range l.Metadata {
		l.session.SetMetadata(key, value)
	}
	var ids []string
	for _, n := range l.Root.Tree.Body {
		l.at(n)
		switch x := n.(type) {
		case *s.Header:
			for _, field := range x.Fields {
				if t, ok := field.(*s.Trigger); ok {
					l.at(t)
					trigger := maps.Clone(l.Triggers[t])
					id := trigger["UUID"].(string)
					if id == "" {
						id = l.uuid()
						trigger["UUID"] = id
					}
					ids = append(ids, id)
					l.must(schema.ValidateNativeTriggerIdentities(ids))
					l.session.SetMetadata("trigger", trigger)
				}
			}
		case *s.Setup:
			q := params{"Category": "Parameter", "ParameterKey": x.Name.Text}
			var def string
			for _, f := range x.Fields {
				field := f.(*s.Field)
				if field.Name.Text == "prompt" {
					q["Text"] = a.Literal(field.Value)
				} else {
					def = a.Literal(field.Value)
					q["DefaultValue"] = def
				}
			}
			l.session.AddImportQuestion(q)
			l.values[x.Name] = str(def)
		}
	}
}

func (l *lowerer) emitWire(id string, p params, out bool) val {
	var u string
	if out {
		u = l.uuid()
	}
	l.must(l.session.EmitRawAction(id, p, u, "", ""))
	l.lastID = u
	l.lastAction = strings.TrimPrefix(id, "is.workflow.actions.")
	if out {
		return ref(b.RefActionResult, u)
	}
	return val{}
}

func (l *lowerer) native(x *s.Call, out bool) val {
	if l.Calls[x].Name != "native.action" {
		l.fail(x, "Use this native value inside a wire map.")
	}
	id := a.Literal(x.Args[0].Value)
	if l.Imported || len(l.Registry.LookupByIdentifier(id)) == 0 {
		p := l.wireValue(x.Args[1].Value, "").(params)
		u, _ := p["UUID"].(string)
		if out && u == "" {
			u = l.uuid()
			p["UUID"] = u
		}
		target, ok := l.session.(interface {
			EmitOneWire(string, map[string]any) error
		})
		if !ok {
			l.fail(x, "Backend cannot preserve exact native rows.")
		}
		l.must(target.EmitOneWire(id, p))
		l.lastAction = strings.TrimPrefix(id, "is.workflow.actions.")
		l.lastID = u
		if out {
			return ref(b.RefActionResult, u)
		}
		return val{}
	}
	p := params{}
	for _, pair := range x.Args[1].Value.(*s.Map).Pairs {
		k := a.Literal(pair.Key)
		if _, ok := pair.Value.(*s.Map); ok {
			p[k] = l.wireValue(pair.Value, k)
			continue
		}
		if v, ok := l.Literals[pair.Value]; ok {
			p[k] = v
			continue
		}
		if call, ok := pair.Value.(*s.Call); ok && l.Calls[call].Name == "native.ref" {
			v := l.expr(call.Args[0].Value)
			if v.Ref == nil {
				l.fail(call, "Reference an action result, not an inline literal.")
			}
			p[k] = v
		} else {
			p[k] = wire(l.expr(pair.Value))
		}
	}
	return l.emitWire(id, p, out)
}

func (l *lowerer) custom(d *s.Definition, args []val, out bool) val {
	spec := l.Descriptors[d]
	p := params{}
	maps.Copy(p, spec.Fixed)
	for i, slot := range spec.Slots {
		v := args[i]
		if v.Kind == b.ValNil && slot.Optional {
			continue
		}
		if b.ParameterRequiresReference(slot.Codec, slot.WireKey, slot.AcceptedForms, v.Kind == b.ValTextSegments) {
			v = l.material(v)
		}
		p[slot.WireKey] = wire(v)
	}
	return l.emitWire(spec.Action.AppleIdentifier, p, out)
}

func (l *lowerer) wireValue(n s.Node, key string) any {
	switch x := n.(type) {
	case *s.Map:
		m := params{}
		for _, p := range x.Pairs {
			k := a.Literal(p.Key)
			m[k] = l.wireValue(p.Value, k)
		}
		return m
	case *s.List:
		v := make([]any, len(x.Elements))
		for i, item := range x.Elements {
			v[i] = l.wireValue(item, "")
		}
		return v
	case *s.Call:
		if a.Name(x.Path) == "native.ref" {
			v := l.expr(x.Args[0].Value)
			if v.Ref == nil {
				l.fail(x, "Reference a bound producer.")
			}
			if key == "OutputUUID" {
				if v.Ref.Kind != b.RefActionResult || v.Ref.ProducerID == "" {
					l.fail(x, "OutputUUID requires an action result.")
				}
				return v.Ref.ProducerID
			}
			return v
		}
	}
	return l.Literals[n]
}
