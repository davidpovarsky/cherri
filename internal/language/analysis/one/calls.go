package one

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode"

	"github.com/electrikmilk/cherri/internal/language/schema"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func member(value string) string {
	parts := strings.FieldsFunc(value, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if len(parts) == 0 {
		return ""
	}
	r := []rune(parts[0])
	if strings.ToUpper(parts[0]) == parts[0] {
		r = []rune(strings.ToLower(parts[0]))
	}
	r[0] = unicode.ToLower(r[0])
	return string(r) + strings.Join(parts[1:], "")
}

func (c *check) argument(n s.Node, p schema.ParameterSchema) Type {
	w := typ(p.TypeName)
	if p.RawType == "color" {
		w = typ("Color")
	}
	if p.Variadic {
		w = list(w, -1)
	}
	if p.EnumName != "" || len(p.EnumValues) > 0 {
		domain := p.EnumValues
		if len(domain) == 0 {
			domain, _ = c.Registry.LookupEnum(p.EnumName)
		}
		if w.Name == "Quantity" {
			t := c.expr(n, w)
			if t.Unit == "" || !slices.Contains(domain, t.Unit) {
				where := n
				if q, ok := n.(*s.Call); ok && Name(q.Path) == "qty" {
					where = q.Args[1].Value
				}
				fail(where, "UNIT", "Choose a unit from %v.", domain)
			}
			return t
		}
		if v, ok := n.(*s.EnumValue); ok {
			var found []string
			for _, wire := range domain {
				if member(wire) == v.Name.Text || wire == v.Name.Text {
					found = append(found, wire)
				}
			}
			if len(found) != 1 {
				fail(n, "ENUM", "Select one of %v.", domain)
			}
			c.Literals[n] = found[0]
			c.Types[n] = w
			return w
		}
		if v, ok := Text(n); ok && !slices.Contains(domain, v) {
			fail(n, "ENUM", "Choose a value from %v.", domain)
		}
	}
	if p.Literal {
		// WFJSONValues requires a literal object, but its Boolean fields
		// can substitute a value at runtime. Keep other literal slots strict.
		if obj, ok := n.(*s.Map); ok && p.WireKey == "WFJSONValues" {
			c.direct[n] = true
			t := c.expr(n, w)
			c.jsonFields(obj)
			return t
		}
		constant(n)
	}
	if p.Reference {
		switch n.(type) {
		case *s.Path, *s.Call, *s.Index:
		default:
			fail(n, "REFERENCE", "Pass a bound action result.")
		}
	}
	c.direct[n] = true
	return c.expr(n, w)
}

func (c *check) jsonFields(obj *s.Map) {
	for _, pair := range obj.Pairs {
		if nested, ok := pair.Value.(*s.Map); ok {
			c.jsonFields(nested)
		} else if t := c.Types[pair.Value]; t.Name != "Bool" || t.Optional {
			constant(pair.Value)
		}
	}
}

func (c *check) call(x *s.Call, w Type, statement bool) Type {
	r := c.Calls[x]
	defer c.explain(x, r)
	name := r.Name
	arg := func(i int) s.Node { return x.Args[i].Value }
	if d := r.Decl; d != nil {
		m := c.Owner[d]
		previous := c.callPayload
		c.callPayload = c.Imported
		defer func() { c.callPayload = previous }()
		for i, k := range r.Slots {
			c.expr(arg(i), c.annotation(m, d.Params[k].Type))
		}
		if d.Type == nil {
			return typ("Void")
		}
		return c.annotation(m, d.Type)
	}
	switch name {
	case "calculateExpression":
		c.expr(arg(0), typ("Text"))
		return typ("Number")
	case "getVariable":
		return c.expr(arg(0), Type{})
	case "append":
		var key s.Token
		for i, k := range r.Slots {
			c.expr(arg(i), Type{})
			if k == 1 {
				key = c.Symbols[arg(i)]
			}
		}
		if !statement && !c.Imported || !c.mutable[key] || !c.Imported && c.vars[key].Name != "AnyContent" {
			fail(x, "TYPE", "Append to a mutable AnyContent binding.")
		}
		delete(c.present, key)
		if c.Imported {
			return typ("AnyContent")
		}
		return typ("Void")
	case "empty", "present", "require":
		t := c.expr(arg(0), Type{})
		if name == "require" {
			if tok, ok := arg(0).(s.Token); ok && tok.Kind == "none" && !c.dead {
				fail(tok, "ABSENT", "Supply a present value.")
			}
			return t.Present()
		}
		if name == "empty" && (t.Optional || !slices.Contains([]string{"Text", "List", "Map", "Record"}, t.PayloadName())) {
			fail(arg(0), "EMPTY", "Use empty on present text, lists or objects.")
		}
		return typ("Bool")
	case "number":
		if _, ok := arg(0).(*s.Binary); ok && c.Imported {
			return c.expr(arg(0), typ("Number"))
		}
		c.expr(arg(0), typ("Text"))
		if c.Imported {
			if _, ok := arg(0).(*s.Path); ok {
				return typ("Number")
			}
		}
		v, ok := c.Literals[arg(0)].(string)
		if !ok || !decimal.MatchString(v) {
			fail(arg(0), "NUMBER", "Supply one complete decimal literal. Dynamic conversion is unavailable.")
		}
		c.Literals[x] = c.numeric(x, v)
		return typ("Number")
	case "Ask":
		c.expr(arg(0), typ("Text"))
		if w.Name == "Number" {
			return w.Present()
		}
		return typ("Text")
	case "qty":
		c.expr(arg(0), typ("Number"))
		c.expr(arg(1), typ("Text"))
		unit := Literal(arg(1))
		if normalized, ok := c.Literals[x].(string); ok {
			unit = normalized
		}
		for _, a := range c.Registry.AllActions() {
			for _, p := range a.Parameters {
				if p.TypeName == "Quantity" {
					values, _ := c.Registry.LookupEnum(p.EnumName)
					if slices.Contains(values, unit) || slices.Contains(p.EnumValues, unit) {
						t := typ("Quantity")
						t.Unit = unit
						return t
					}
				}
			}
		}
		if calendar, ok := c.Catalog.Lookup("adjustDate"); ok {
			if alias := calendar.UnitAliases[strings.TrimSuffix(unit, "s")]; alias != "" {
				fail(arg(1), "UNIT", "The calendar spelling for %q is %q. Check the receiving action’s allowed units.", unit, alias)
			}
		}
		fail(arg(1), "UNIT", "Use an exact catalog unit. Check the receiving action with cherri docs NAME --edition=one.")
	case "color":
		for _, a := range x.Args {
			c.expr(a.Value, typ("Number"))
			if v, ok := c.Literals[a.Value].(float64); !ok || v < 0 || v > 1 {
				fail(a.Value, "COLOR", "Choose a constant channel from 0 through 1.")
			}
		}
		return typ("Color")
	case "getListItem":
		if c.Imported {
			c.expr(arg(0), Type{})
			c.expr(arg(1), Type{})
			return typ("AnyContent")
		}
		return c.index(x, arg(0), arg(1), c.expr(arg(0), Type{}))
	case "output", "stop":
		if c.fn != nil && !c.Imported || c.callback || !statement {
			fail(x, "EXIT", "Use %s only as a workflow statement.", name)
		}
		if name == "output" && len(x.Args) > 0 {
			c.checkOutput(arg(0), c.expr(arg(0), typ("AnyContent")))
		}
		return typ("Void")
	case "native.action":
		if _, ok := arg(1).(*s.Map); !ok {
			fail(arg(1), "WIRE", "Supply a wire map for parameters.")
		}
		return c.native(x, statement)
	case "native.workflow":
		if len(c.Root.Tree.Body) != 1 || c.Root.Tree.Body[0] != x {
			fail(x, "ARCHIVE", "Keep native.workflow alone in its file.")
		}
		c.Archive, _ = decode(arg(0))
		return typ("Void")
	case "native.plist", "native.ref":
		fail(x, "WIRE", "Use this only inside a compatible native parameter map.")
	case "contains", "beginsWith", "endsWith":
		c.expr(arg(0), typ("Text"))
		c.expr(arg(1), typ("Text"))
		return typ("Bool")
	case "between", "isToday":
		a := c.expr(arg(0), Type{})
		if !c.Imported && a.Name != "Date" && (name == "isToday" || a.Name != "Number") {
			fail(arg(0), "TYPE", "Use dates or numeric bounds.")
		}
		if c.Imported {
			a = Type{}
		}
		for _, v := range x.Args[1:] {
			c.expr(v.Value, a)
		}
		return typ("Bool")
	}
	if r.Action == nil {
		fail(x, "UNAVAILABLE", "No signature for %s.", name)
	}
	var first Type
	for i, k := range r.Slots {
		p := r.Action.Parameters[k]
		if slices.Contains(r.View.Materialize, p.Label) {
			p.Reference = false
		}
		if q, ok := arg(i).(*s.Call); ok && p.TypeName == "Quantity" && Name(q.Path) == "qty" {
			if unit := r.View.UnitAliases[Literal(q.Args[1].Value)]; unit != "" {
				c.Literals[q] = unit
			}
		}
		var t Type
		switch {
		case r.Magnitude == i:
			t = c.expr(arg(i), typ("Number"))
		case r.Magnitude >= 0 && p.Label == "unit":
			enum, ok := arg(i).(*s.EnumValue)
			if !ok {
				fail(arg(i), "UNIT", "Use a dot before a calendar unit from %v.", p.EnumValues)
			}
			r.Unit = enum.Name.Text
			if unit := r.View.UnitAliases[r.Unit]; unit != "" {
				r.Unit = unit
			}
			if !slices.Contains(p.EnumValues, r.Unit) {
				fail(enum, "UNIT", "Choose a unit from %v.", p.EnumValues)
			}
			t = typ("Quantity")
			c.Types[arg(i)] = t
		case r.View.TextFilterKey != "" && k == r.View.Primary:
			t = c.expr(arg(i), typ("AnyContent"))
			r.FilterText = t.Name == "Text"
		default:
			t = c.argument(arg(i), p)
		}
		if i == 0 {
			first = t
		}
	}
	if item, slot := r.View.PickerItem(); slot >= 0 {
		for i, k := range r.Slots {
			if k == slot {
				multiple, known := c.Literals[arg(i)].(bool)
				if !known {
					return typ("AnyContent")
				}
				if multiple {
					return list(typ(item), -1)
				}
			}
		}
		return typ(item)
	}
	var pageResult Type
	if name == "paginate" || name == "cache" {
		options := map[string]any{}
		for i, k := range r.Slots {
			slot := r.Action.Parameters[k]
			key := slot.WireKey
			if name == "cache" {
				key = slot.ID
			}
			options[key] = constant(arg(i))
		}
		if name == "paginate" {
			config, err := schema.ResolvePaginateOptions(options)
			if err != nil {
				fail(x, "PAGINATE", "%v", err)
			}
			pageResult = typ(config.ResultType().String())
			if x.Callback == nil {
				return pageResult
			}
		} else {
			config, err := schema.ResolveCacheOptions(options)
			if err != nil {
				fail(x, "CACHE", "%v", err)
			}
			r.Cache = config
		}
	}
	if b := x.Callback; b != nil {
		for i, t := range b.Names {
			c.vars[t] = typ(r.Action.BlockSignature.Inputs[i].TypeName)
		}
		if name != "measure" && name != "cache" && name != "paginate" {
			fail(b, "UNAVAILABLE", "No verified One schedule for %s.", name)
		}
		if name == "measure" && strings.TrimSpace(Literal(arg(0))) == "" {
			fail(arg(0), "CALLBACK", "Use a nonempty measurement label.")
		}
		old, target, fn, callback := c.yield, c.target, c.fn, c.callback
		c.callback = true
		c.fn = nil
		c.target = w
		c.yield = nil
		var result Type
		if name == "cache" || !statement && name != "paginate" {
			c.yield = &result
		}
		complete := c.seq(b.Body.Body)
		c.yield, c.target, c.fn, c.callback = old, target, fn, callback
		if name == "paginate" {
			return pageResult
		}
		if statement && name != "cache" {
			return typ("Void")
		}
		if !complete || result.Name == "" {
			fail(b, "YIELD", "Yield a value on every callback path.")
		}
		if name == "cache" && (result.Optional || !slices.Contains([]string{"Text", "Number", "Date", "Bool"}, result.Name)) {
			fail(b, "UNAVAILABLE", "Cache a present scalar or Date. Structural cache cells need a verified layout.")
		}
		return result
	}
	// Parametric signatures follow producer identity, independently of aliases.
	switch r.Action.AppleIdentifier {
	case "is.workflow.actions.detect.dictionary":
		if name == "getDictionary" {
			t := typ(r.Action.OutputTypeName)
			switch first.Name {
			case "Text":
				if raw, ok := c.Literals[arg(0)].(string); ok {
					var obj map[string]json.RawMessage
					if json.Unmarshal([]byte(raw), &obj) != nil || obj == nil {
						fail(arg(0), "OBJECT", "Supply a JSON object, not a scalar or array.")
					}
					t.Guaranteed = map[string]bool{}
					t.Fields = map[string]Type{}
					for k, v := range obj {
						if string(v) == "null" {
							fail(arg(0), "OBJECT", "Use a dictionary with present values.")
						}
						t.Guaranteed[k] = true
						var shape string
						switch v[0] {
						case '"':
							shape = "Text"
						case '[':
							shape = "List"
						case '{':
							shape = "Map"
						case 't', 'f':
							shape = "Bool"
						default:
							shape = "Number"
						}
						field := typ("AnyContent")
						field.Shape = shape
						field.Supplied = true
						t.Fields[k] = field
					}
				}
			case "AnyContent", "Record", "Map", "JSON", "File":
			default:
				fail(arg(0), "OBJECT", "Supply an object or encoded dictionary.")
			}
			return t
		}
	case "is.workflow.actions.text.split", "is.workflow.actions.text.match":
		return list(typ("Text"), -1)
	case "is.workflow.actions.getitemfromlist":
		if name == "getFirstItem" || name == "getLastItem" || name == "getRandomItem" {
			if c.Imported && first.Name != "List" {
				return typ("AnyContent")
			}
			if first.Name != "List" {
				fail(x, "TYPE", "Pass a list.")
			}
			if len(first.Rows) > 0 {
				if name == "getFirstItem" {
					return first.Rows[0]
				}
				if name == "getLastItem" {
					return first.Rows[len(first.Rows)-1]
				}
			}
			if first.Length > 0 {
				return *first.Elem
			}
			return first.Elem.Maybe()
		}
	case "is.workflow.actions.date":
		if name == "date" {
			v, ok := c.Literals[arg(0)].(string)
			if !ok || !c.Imported && !validDate(v) {
				fail(arg(0), "DATE", "Use a valid YYYY-MM-DD HH:mm or UTC instant.")
			}
		}
	}
	return typ(r.Action.OutputTypeName)
}
