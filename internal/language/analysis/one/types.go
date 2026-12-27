package one

import (
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

const MaxPosition = 9007199254740991

// Shape and exact length are producer facts. A mutable slot loses both on a write.
type Type struct {
	Rows       []Type          // Per-position facts for a fixed list.
	Shape      string          // Concrete producer before erasure into JSON, a union or AnyContent.
	Supplied   bool            // Optional injection of a known present payload.
	Guaranteed map[string]bool // Literal decoder keys, independent of the open map type.
	Nonempty   bool
	Unit       string
	Name       string
	Optional   bool
	Elem       *Type
	Length     int
	Fields     map[string]Type
	Keys       map[string]bool
	Members    []Type
	Enum       *s.Definition
}

func typ(name string) Type {
	name = strings.ReplaceAll(name, " ", "")
	switch name {
	case "Unknown", "any", "Any":
		name = "AnyContent"
	case "bool":
		name = "Bool"
	case "text":
		name = "Text"
	case "number":
		name = "Number"
	}
	if strings.HasPrefix(name, "List<") && strings.HasSuffix(name, ">") {
		return list(typ(name[5:len(name)-1]), -1)
	}
	if strings.HasPrefix(name, "Map<Text,") && strings.HasSuffix(name, ">") {
		v := typ(name[9 : len(name)-1])
		return Type{Name: "Map", Elem: &v, Length: -1}
	}
	return Type{Name: name, Length: -1}
}

func list(el Type, n int) Type { return Type{Name: "List", Elem: &el, Length: n} }

func (t Type) Present() Type { t.Optional = false; return t }

func (t Type) Maybe() Type { t.Optional = true; return t }

func (t Type) String() string {
	n := t.Name
	if t.Elem != nil {
		n += "<" + t.Elem.String() + ">"
	}
	if t.Optional {
		n += "?"
	}
	return n
}

func compatible(t, w Type) bool {
	if w.Name == "" {
		return true
	}
	if t.Optional && !w.Optional {
		return false
	}
	if t.Name == "none" {
		return w.Optional
	}
	if len(t.Members) > 0 {
		for _, m := range t.Members {
			if !compatible(m, w) {
				return false
			}
		}
		return true
	}
	if len(w.Members) > 0 {
		for _, m := range w.Members {
			if compatible(t.Present(), m) {
				return true
			}
		}
		return false
	}
	if w.Name == "AnyContent" {
		return t.Name != "Void"
	}
	if w.Name == "JSON" {
		return slices.Contains([]string{"JSON", "Number", "Bool", "Text", "Map", "List", "Record"}, t.Name)
	}
	if w.Name != t.Name || w.Enum != t.Enum {
		return false
	}
	if w.Elem != nil {
		return t.Elem != nil && compatible(*t.Elem, *w.Elem) && compatible(*w.Elem, *t.Elem)
	}
	if w.Name == "Record" {
		for k, v := range w.Fields {
			u, ok := t.Fields[k]
			if !ok && !w.Keys[k] || ok && !compatible(u, v) {
				return false
			}
		}
		for k := range t.Fields {
			if _, ok := w.Fields[k]; !ok {
				return false
			}
		}
	}
	return true
}

func expect(n s.Node, t, w Type) {
	if !compatible(t, w) {
		if t.Optional && !w.Optional {
			fail(n, "OPTIONAL", "Expected %s, got %s. Test present, use require or supply ?? a fallback.", w, t)
		}
		fail(n, "TYPE", "Expected %s, got %s. Convert explicitly.", w, t)
	}
}

func join(n s.Node, a, b, w Type) Type {
	if w.Name != "" {
		expect(n, a, w)
		expect(n, b, w)
		return w
	}
	if a.Name == "none" {
		return b.Maybe()
	}
	if b.Name == "none" {
		return a.Maybe()
	}
	expect(n, a.Present(), b.Present())
	return intersect(a, b)
}

// Keep only facts shared by every possible producer. Never mutate the
// original descriptor, which may still be used on another branch.
func intersect(a, b Type) Type {
	if a.Name != b.Name {
		return forget(a)
	}
	if a.Elem != nil && b.Elem != nil {
		el := intersect(*a.Elem, *b.Elem)
		a.Elem = &el
	}
	if len(a.Rows) != len(b.Rows) {
		a.Rows = nil
	} else if len(a.Rows) > 0 {
		a.Rows = slices.Clone(a.Rows)
		for i, t := range a.Rows {
			a.Rows[i] = intersect(t, b.Rows[i])
		}
	}
	if a.Fields != nil {
		fields := map[string]Type{}
		keys := map[string]bool{}
		for k, t := range a.Fields {
			if u, ok := b.Fields[k]; ok {
				fields[k] = intersect(t, u)
				if a.Guaranteed[k] && b.Guaranteed[k] {
					keys[k] = true
				}
			} else if a.Name == "Record" {
				fields[k] = forget(t)
			}
		}
		a.Fields = fields
		a.Guaranteed = keys
	}
	if a.Unit != b.Unit {
		a.Unit = ""
	}
	if a.Shape != b.Shape {
		a.Shape = ""
	}
	a.Supplied = a.Supplied && b.Supplied
	a.Optional = a.Optional || b.Optional
	a.Nonempty = a.Nonempty && b.Nonempty
	if a.Length != b.Length {
		a.Length = -1
	}
	return a
}

func (c *check) annotation(m *Module, x *s.Type) Type {
	if x == nil {
		return Type{}
	}
	if t, ok := c.Types[x]; ok {
		if t.Name == "" {
			fail(x, "CYCLE", "Remove the recursive type alias.")
		}
		return t
	}
	c.Types[x] = Type{}
	var result Type
	for _, u := range x.Units {
		var t Type
		if u.Name == nil {
			t = typ("Record")
			t.Fields = map[string]Type{}
			t.Keys = map[string]bool{}
			for _, p := range u.Properties {
				k := p.Name.Text
				if _, ok := t.Fields[k]; ok {
					fail(p.Name, "DUPLICATE", "Declare property %s once.", k)
				}
				t.Fields[k] = c.annotation(m, p.Type)
				t.Keys[k] = p.Optional
			}
		} else {
			name := Name(u.Name)
			t = typ(name)
			switch name {
			case "List":
				if len(u.Args) != 1 {
					fail(u, "TYPE", "Use List<T>.")
				}
				t = list(c.annotation(m, u.Args[0]), -1)
			case "Map":
				if len(u.Args) != 2 || c.annotation(m, u.Args[0]).Name != "Text" {
					fail(u, "TYPE", "Use Map<Text, T>.")
				}
				v := c.annotation(m, u.Args[1])
				t.Elem = &v
			case "Void":
				fail(u, "TYPE", "Omit the result annotation for an effect.")
			default:
				if len(u.Args) > 0 {
					fail(u, "TYPE", "This type does not accept type arguments.")
				}
				if d := m.lookup(name); d != nil && d.Kind.Text == "type" {
					t = c.annotation(c.Owner[d], d.Type)
				} else if d != nil && d.Kind.Text == "enum" {
					t.Enum = d
					t.Name = d.Name.Text
				} else if !c.names[name] {
					fail(u, "TYPE", "Unknown type %s. Use an exact type name.", name)
				}
			}
		}
		t.Optional = t.Optional || u.Optional
		if result.Name == "" {
			result = t
		} else {
			if result.Members == nil {
				result = Type{Name: "Union", Members: []Type{result.Present()}, Optional: result.Optional}
			}
			result.Members = append(result.Members, t.Present())
			result.Optional = result.Optional || t.Optional
		}
	}
	c.Types[x] = result
	return result
}

var decimal = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

func (c *check) numeric(n s.Node, text string) float64 {
	v, e := strconv.ParseFloat(text, 64)
	exact, _ := new(big.Rat).SetString(text)
	after, _ := new(big.Rat).SetString(strconv.FormatFloat(v, 'f', -1, 64))
	if !c.dead && (e != nil || exact == nil || after == nil || exact.Cmp(after) != 0 || math.Trunc(v) == v && math.Abs(v) > 9007199254740991) {
		fail(n, "NUMBER", "Use a finite, exactly representable decimal. Quote large identifiers.")
	}
	if v == 0 {
		return 0
	}
	return v
}

func (c *check) position(n s.Node, length int, min float64) {
	if v, ok := c.Literals[n].(float64); ok && !c.dead && (v > MaxPosition || v < min || v != math.Trunc(v) || length >= 0 && v > float64(length)) {
		fail(n, "POSITION", "Use a whole number from %g through 9007199254740991 within the known length.", min)
	}
}

func (c *check) index(n, base, key s.Node, t Type) Type {
	if t.Optional {
		fail(base, "OPTIONAL", "Unwrap the container with require or ?? first.")
	}
	if t.Name == "List" {
		c.expr(key, typ("Number"))
		c.position(key, t.Length, 1)
		pos, fixed := c.Literals[key].(float64)
		if fixed && pos >= 1 && pos <= float64(len(t.Rows)) && pos == math.Trunc(pos) {
			return t.Rows[int(pos)-1]
		}
		if fixed && (t.Length >= 0 || pos >= 1 && pos <= c.minimum[c.Symbols[base]]) || c.proved(base, key) {
			return *t.Elem
		}
		if t.Elem.Optional {
			fail(n, "OPTIONAL", "Separate missing items from optional payloads.")
		}
		return t.Elem.Maybe()
	}
	c.expr(key, typ("Text"))
	if t.Name == "Map" {
		if key, ok := c.Literals[key].(string); ok && t.Guaranteed[key] {
			return t.Fields[key]
		}
		if t.Elem.Optional {
			fail(n, "OPTIONAL", "Use a present map element type.")
		}
		return t.Elem.Maybe()
	}
	if t.Name != "Record" {
		fail(base, "INDEX", "Index a list or map. Convert opaque objects with getDictionary.")
	}
	if k, ok := c.Literals[key].(string); ok {
		v, found := t.Fields[k]
		if !found {
			fail(key, "KEY", "No key %q in this record. Use an exact declared key.", k)
		}
		if t.Keys[k] {
			if v.Optional {
				fail(key, "OPTIONAL", "Cannot distinguish two missing states.")
			}
			v.Optional = true
		}
		return v
	}
	var v Type
	for _, f := range t.Fields {
		if v.Name != "" && !compatible(f, v) {
			return typ("AnyContent").Maybe()
		}
		if v.Name == "" {
			v = f
		} else {
			v = intersect(v, f)
		}
	}
	return v.Maybe()
}

// M1-040/M2-022: only a native array field loses the Date type.
// An ordinary list, including a direct indexed read, remains legal.
const DateArrayMessage = "An array field turns Dates into localized text. Keep dates as formatted text with formatDate, or index the list directly."

func (t Type) IsDateList() bool {
	return t.Name == "List" && t.Elem != nil && t.Elem.Name == "Date"
}

func (c *check) mapType(x *s.Map, w Type) Type {
	t := typ("Record")
	t.Fields = map[string]Type{}
	t.Length = len(x.Pairs)
	if !c.Imported && len(x.Pairs) == 0 && w.Name != "Map" && w.Name != "JSON" && w.Name != "Record" {
		fail(x, "CONTEXT", "Annotate the empty map with Map<Text, T>.")
	}
	for _, p := range x.Pairs {
		k := Literal(p.Key)
		if _, ok := t.Fields[k]; ok {
			fail(p.Key, "DUPLICATE", "Keep one value for key %q.", k)
		}
		v := w.Fields[k]
		if w.Name == "Map" {
			v = *w.Elem
		}
		if w.Name == "JSON" {
			v = w
		}
		t.Fields[k] = c.expr(p.Value, v)
		if t.Fields[k].IsDateList() {
			fail(p.Value, "DATE_ARRAY", DateArrayMessage)
		}
	}
	if w.Name == "Map" {
		w.Length = t.Length
		return w
	}
	return t
}

func (c *check) expr(n s.Node, w Type) Type {
	t := c.infer(n, w)
	if !c.callPayload && t.Name == "List" && t.Elem != nil && t.Elem.Name == "List" && !c.direct[n] && (w.Name == "AnyContent" || w.Name == "Union" || w.Name == "JSON") {
		fail(n, "UNAVAILABLE", "Nested lists cannot be erased losslessly. Project a typed row first.")
	}
	if t.Name == "Void" {
		fail(n, "VOID", "Use an effect as a statement.")
	}
	// Imported attachment slots already have a native conversion policy.
	// Do not synthesize a cast action or change the producer type.
	_, path := n.(*s.Path)
	if !(c.Imported && path && (c.direct[n] || w.Name == "Number" || w.Name == "Text" || w.Name == "AnyContent")) {
		expect(n, t, w)
	}
	c.Types[n] = t
	return t
}

func (c *check) infer(n s.Node, w Type) Type {
	switch x := n.(type) {
	case s.Token:
		switch x.Kind {
		case "true", "false":
			c.Literals[n] = x.Kind == "true"
			return typ("Bool")
		case "NUM":
			c.Literals[n] = c.numeric(n, x.Text)
			return typ("Number")
		case "null":
			if w.Name != "JSON" {
				fail(n, "JSON", "Use null only in JSON.")
			}
			return typ("JSON")
		case "none":
			if c.Imported && w.Name == "" {
				return typ("AnyContent").Maybe()
			}
			if !w.Optional {
				fail(n, "CONTEXT", "Give none an optional type such as Text?.")
			}
			return w
		}
	case *s.String:
		result := typ("Text")
		if v, ok := Text(n); ok {
			c.Literals[n] = v
		}
		for _, p := range x.Parts {
			if chunk, ok := p.(s.Token); ok && chunk.Value != "" {
				result.Nonempty = true
			}
			if h, ok := p.(*s.Hole); ok {
				t := c.expr(h.Value, Type{})
				if !c.Imported && t.Optional && t.Name != "AnyContent" && t.Name != "JSON" {
					expect(h.Value, t, t.Present())
				}
				if !c.Imported && (t.Elem != nil || t.Name == "Record") {
					fail(h, "DISPLAY", "Format this collection explicitly.")
				}
			}
		}
		return result
	case *s.Path:
		if _, bound := c.Symbols[n]; !bound {
			a := Name(x)
			d := c.mod.lookup(a[:strings.LastIndex(a, ".")])
			return Type{Name: d.Name.Text, Enum: d, Length: -1}
		}
		key := c.Symbols[x]
		if inputs, explicit := c.Metadata["inputContentItemClasses"].([]string); key.Text == "ShortcutInput" && explicit && len(inputs) == 0 {
			fail(n, "INPUT", "Declare the accepted input classes before using ShortcutInput.")
		}
		if q := c.Setups[key]; q != nil {
			if !c.direct[x] {
				fail(n, "SETUP", "Pass the setup name directly to one action slot.")
			}
			c.uses[key]++
			if c.uses[key] > 1 {
				fail(n, "SETUP", "Create a separate setup question for this slot.")
			}
		}
		t := c.vars[key]
		if c.present[key] {
			t.Optional = false
		}
		if v, ok := c.Literals[key]; ok {
			c.Literals[n] = v
		}
		return t
	case *s.EnumValue:
		if w.Enum != nil {
			for _, member := range w.Enum.Members {
				if member.Name.Text == x.Name.Text {
					c.Literals[n] = Literal(member.Value)
					return w.Present()
				}
			}
		}
		fail(n, "ENUM", "Use a member of a known enum.")
	case *s.Group:
		t := c.expr(x.Value, w)
		c.copy(n, x.Value)
		return t
	case *s.Unary:
		if x.Op.Text == "!" {
			c.expr(x.Value, typ("Bool"))
			if v, ok := c.Literals[x.Value].(bool); ok {
				c.Literals[n] = !v
			}
			return typ("Bool")
		}
		c.expr(x.Value, typ("Number"))
		if v, ok := c.Literals[x.Value].(float64); ok {
			c.Literals[n] = -v
		}
		return typ("Number")
	case *s.Binary:
		return c.binary(x, w)
	case *s.Conditional:
		c.expr(x.Condition, typ("Bool"))
		a := c.edge(x.Condition, true, func() Type { return c.expr(x.Then, w) })
		b := c.edge(x.Condition, false, func() Type { return c.expr(x.Else, w) })
		if c.Imported && (!compatible(a, b) || !compatible(b, a)) {
			return typ("AnyContent")
		}
		return join(x, a, b, w)
	case *s.Index:
		base := c.expr(x.Base, Type{})
		if _, ok := Text(x.Key); ok && c.Imported && base.Name != "List" {
			c.expr(x.Key, typ("Text"))
			return typ("AnyContent")
		}
		return c.index(n, x.Base, x.Key, base)
	case *s.List:
		var el Type
		if w.Name == "List" {
			el = *w.Elem
		}
		if w.Name == "JSON" {
			el = w
		}
		// Imported function payloads are native arrays of independently
		// typed fields. Do not impose the first element's type on later ones.
		if c.callPayload && el.Name == "" {
			el = typ("AnyContent")
		}
		inferElements := el.Name == ""
		var rows []Type
		for _, v := range x.Elements {
			a := c.expr(v, forget(el))
			if a.IsDateList() {
				fail(v, "DATE_ARRAY", DateArrayMessage)
			}
			if inferElements || el.Name == "List" {
				rows = append(rows, a)
			}
			if !c.callPayload && (a.Name == "List" || a.Shape == "List") && el.Name != "" && el.Name != "List" {
				fail(v, "UNAVAILABLE", "Nested lists need typed rows. Project a row before erasing its type.")
			}
			if el.Name == "" {
				el = a
			} else if inferElements {
				el = join(v, el, a, Type{})
			}
		}
		if c.Imported && el.Name == "" {
			el = typ("AnyContent")
		}
		if el.Name == "" {
			fail(n, "CONTEXT", "Annotate the empty list with List<T>.")
		}
		t := list(el, len(x.Elements))
		t.Rows = rows
		return t
	case *s.Map:
		return c.mapType(x, w)
	case *s.Call:
		return c.call(x, w, false)
	case *s.If, *s.Menu, *s.Loop:
		return c.result(n, w)
	}
	fail(n, "UNAVAILABLE", "Cannot type %T.", n)
	return Type{}
}

func (c *check) copy(n, from s.Node) {
	if v, ok := c.Literals[from]; ok {
		c.Literals[n] = v
	}
}

func needsContext(n s.Node) bool {
	switch v := n.(type) {
	case s.Token:
		return v.Kind == "none"
	case *s.List:
		return len(v.Elements) == 0
	case *s.Map:
		return len(v.Pairs) == 0
	case *s.Group:
		return needsContext(v.Value)
	case *s.EnumValue:
		return true
	}
	return false
}
func fallbackContext(w Type, n s.Node) Type {
	if w.Name == "AnyContent" && !needsContext(n) {
		return Type{}
	}
	return w
}
func (c *check) binary(x *s.Binary, w Type) Type {
	op := x.Op.Text
	if op == "??" {
		var a, b Type
		if needsContext(x.Left) {
			b = c.expr(x.Right, fallbackContext(w, x.Right))
			a = c.expr(x.Left, b.Maybe())
		} else {
			hint := fallbackContext(w, x.Left)
			if hint.Name != "" {
				hint.Optional = true
			}
			a = c.expr(x.Left, hint)
			old := c.dead
			if v, ok := c.Literals[x.Left]; ok && v != "" {
				c.dead = true
			}
			b = c.expr(x.Right, a.Present())
			c.dead = old
		}
		if b.Optional {
			fail(x.Right, "OPTIONAL", "Supply a present fallback.")
		}
		target := intersect(a.Present(), b)
		if target.Name == "List" || target.Name == "Map" || target.Name == "Record" {
			target.Length = -1
		}
		target.Nonempty = false
		target.Guaranteed = nil
		if target.Shape != b.Shape {
			target.Shape = ""
		}
		return target
	}
	if op == "&&" || op == "||" {
		c.expr(x.Left, typ("Bool"))
		return c.edge(x.Left, op == "&&", func() Type { return c.expr(x.Right, typ("Bool")) })
	}
	if slices.Contains([]string{"+", "-", "*", "/", "%"}, op) {
		c.expr(x.Left, typ("Number"))
		c.expr(x.Right, typ("Number"))
		a, ka := c.Literals[x.Left].(float64)
		b, kb := c.Literals[x.Right].(float64)
		if !c.dead && kb && b == 0 && (op == "/" || op == "%") {
			fail(x.Right, "ZERO", "Guard division or remainder with a nonzero divisor.")
		}
		if ka && kb {
			v := map[string]float64{"+": a + b, "-": a - b, "*": a * b, "/": a / b, "%": math.Mod(a, b)}[op]
			if !c.dead && (math.IsInf(v, 0) || math.IsNaN(v)) {
				fail(x, "NUMBER", "Avoid nonfinite results.")
			}
			c.Literals[x] = v
		}
		return typ("Number")
	}
	a := c.expr(x.Left, Type{})
	hint := Type{}
	if !c.Imported && needsContext(x.Right) {
		hint = a
	}
	b := c.expr(x.Right, hint)
	unknown := func(t Type) bool { return t.Name == "AnyContent" || t.Name == "JSON" }
	scalar := func(t Type) bool {
		return t.Name == "Number" || t.Name == "Date" || t.Name == "Text" || t.Name == "Bool" || t.Enum != nil || unknown(t)
	}
	if !c.Imported {
		if !scalar(a) || !scalar(b) {
			fail(x.Op, "COMPARE", "Compare scalar values or native content.")
		}
		if !unknown(a) && !unknown(b) {
			expect(x.Right, b, a)
			if a.Optional || op != "==" && op != "!=" && a.Name != "Number" && a.Name != "Date" {
				fail(x.Op, "COMPARE", "Order only numbers or dates.")
			}
		}
	}
	if l, ok := c.Literals[x.Left].(float64); ok {
		if r, ok := c.Literals[x.Right].(float64); ok {
			c.Literals[x] = map[string]bool{"==": l == r, "!=": l != r, "<": l < r, ">": l > r, ">=": l >= r, "<=": l <= r}[op]
		}
	}
	return typ("Bool")
}

func validDate(v string) bool {
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02T15:04:05Z"} {
		if d, e := time.Parse(layout, v); e == nil && d.Year() > 0 && d.Format(layout) == v {
			return true
		}
	}
	return false
}

// PayloadName exposes the proved shape of a value in an erased slot.
func (t Type) PayloadName() string {
	switch t.Name {
	case "JSON", "AnyContent", "Union":
		if t.Shape != "" {
			return t.Shape
		}
	}
	return t.Name
}
