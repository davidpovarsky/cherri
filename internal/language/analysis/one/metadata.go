package one

import (
	"bytes"
	"encoding/base64"
	"slices"
	"strings"

	b "github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"howett.net/plist"
)

func fields(nodes []s.Node) map[string]s.Node {
	result := map[string]s.Node{}
	for _, n := range nodes {
		if f, ok := n.(*s.Field); ok {
			if result[f.Name.Text] != nil {
				fail(f.Name, "DUPLICATE", "Supply this field once.")
			}
			result[f.Name.Text] = f.Value
		}
	}
	return result
}

func (c *check) setup(x *s.Setup) {
	f := fields(x.Fields)
	for k, n := range f {
		if k != "prompt" && k != "default" {
			fail(n, "SETUP", s.SetupHint)
		}
	}
	if f["prompt"] == nil || Literal(f["prompt"]) == "" {
		fail(x.Name, "SETUP", "Supply a nonempty prompt.")
	}
	if c.vars[x.Name].Name != "Text" || c.vars[x.Name].Optional {
		fail(x.Type, "UNAVAILABLE", "Only Text questions have a verified import codec.")
	}
	if n := f["default"]; n != nil {
		Literal(n)
	}
}

func (c *check) header(h *s.Header) {
	if strings.TrimSpace(Literal(h.Name)) == "" {
		fail(h.Name, "HEADER", "Name the shortcut.")
	}
	m := c.Metadata
	var surfaces []string
	f := fields(h.Fields)
	for _, n := range h.Fields {
		field, ok := n.(*s.Field)
		if !ok {
			continue
		}
		k := field.Name.Text
		v := f[k]
		switch k {
		case "inputs", "outputs", "quickActions", "from":
			xs, ok := v.(*s.List)
			if !ok || k == "quickActions" && len(xs.Elements) == 0 {
				fail(v, "HEADER", "Supply a list of distinct surface or content names. %s", s.HeaderHint)
			}
			values := []string{}
			for _, item := range xs.Elements {
				key := Literal(item)
				var value string
				switch k {
				case "quickActions":
					value = map[string]string{"finder": "Finder", "services": "Services"}[key]
				case "from":
					if key != "quickactions" {
						value = schema.WorkflowTypes[key]
					}
				default:
					value = schema.LookupContentItemClassValue(key)
				}
				if value == "" || slices.Contains(values, value) {
					fail(item, "HEADER", "Use a supported, distinct name. Choose quick action surfaces via quickActions.")
				}
				values = append(values, value)
			}
			switch k {
			case "from":
				surfaces = values
			case "quickActions":
				m["quickActionSurfaces"] = values
			default:
				m[strings.TrimSuffix(k, "s")+"ContentItemClasses"] = values
			}
		case "icon":
			icon, ok := constant(v).(map[string]any)
			if !ok || len(icon) != 2 {
				fail(v, "ICON", "Supply glyph and color.")
			}
			for _, key := range []string{"glyph", "color"} {
				value, ok := icon[key].(int)
				if str, isText := icon[key].(string); isText {
					if key == "color" {
						value, ok = schema.Colors[str]
					} else {
						value, ok = schema.Glyphs[str]
					}
				}
				if !ok || value < 0 || value > 4294967295 {
					fail(v, "ICON", "Choose an exact %s name or unsigned native integer.", key)
				}
				if key == "color" {
					m["iconColor"] = value
				} else {
					m["iconGlyph"] = value
				}
			}
		case "nativeClientVersion":
			if Literal(v) != schema.Versions["27"] {
				fail(v, "VERSION", "Supply the pinned target client string %q.", schema.Versions["27"])
			}
			m["clientVersion"] = Literal(v)
		case "noInput":
			call, ok := v.(*s.Call)
			if !ok {
				fail(v, "HEADER", "Use askFor, stopWith or clipboard.")
			}
			name := Name(call.Path)
			if name == "clipboard" && len(call.Args) == 0 {
				m["noInputBehavior"] = "clipboard"
				continue
			}
			if len(call.Args) != 1 || call.Args[0].Label.Text != "" {
				fail(v, "HEADER", "Supply one positional argument.")
			}
			arg := call.Args[0].Value
			var text string
			if name == "askFor" {
				enum, ok := arg.(*s.EnumValue)
				if !ok {
					fail(arg, "HEADER", "Use a content class such as .text.")
				}
				text = enum.Name.Text
			} else if name == "stopWith" {
				text = Literal(arg)
			} else {
				fail(call.Path, "HEADER", "Use askFor, stopWith or clipboard.")
			}
			behavior, err := schema.NoInputBehavior(name + " " + text)
			if err != nil {
				fail(arg, "HEADER", "%v", err)
			}
			m["noInputBehavior"] = behavior
		default:
			fail(field.Name, "HEADER", "Unknown shortcut field %q. %s", k, s.HeaderHint)
		}
	}
	if f["quickActions"] != nil {
		surfaces = append(surfaces, "QuickActions")
	}
	m["workflowTypes"] = surfaces
}

// Only a complete catalog variant may supply the wire contract. Combining
// keys from different variants can silently select a different operation.
type Descriptor struct {
	Action *schema.ActionSchema
	Slots  []schema.ParameterSchema
	Fixed  map[string]any
}

func (c *check) variant(id string, n s.Node) *schema.ActionSchema {
	var match *schema.ActionSchema
	for _, a := range c.Registry.LookupByIdentifier(id) {
		if len(a.EmittedKeys) > 0 || a.AppIntent != nil || a.CompilerConstruct || len(a.StaticParameters) > 0 || a.MacOnly || a.NonMacOnly || a.MaxVersion != 0 || a.MinVersion > 27 {
			continue
		}
		if match != nil {
			fail(n, "UNAVAILABLE", "Use the named action for this multi-variant identifier.")
		}
		match = a
	}
	if match == nil {
		fail(n, "UNAVAILABLE", "Use a catalog identifier with a verified direct wire schema.")
	}
	return match
}

func slot(a *schema.ActionSchema, key string, n s.Node) schema.ParameterSchema {
	for _, p := range a.Parameters {
		if key != "" && p.WireKey == key && b.IsRegisteredParameterCodec(p.Codec) {
			return p
		}
	}
	fail(n, "WIRE", "Use a registered wire key of %s.", a.CallableName)
	return schema.ParameterSchema{}
}

func (c *check) descriptor(d *s.Definition) {
	config := constant(d.Descriptor).(map[string]any)
	for key := range config {
		if !slices.Contains([]string{"identifier", "bindings", "primary", "fixed"}, key) {
			fail(d.Descriptor, "UNAVAILABLE", "Unsupported descriptor key %s.", key)
		}
	}
	id, _ := config["identifier"].(string)
	action := c.variant(id, d.Descriptor)
	if d.Type != nil && (c.Types[d.Type].Optional || c.Types[d.Type].Name != action.OutputTypeName) || d.Type == nil && action.OutputTypeName != "Void" {
		fail(d.Name, "WIRE", "Match the catalog result %s.", action.OutputTypeName)
	}
	bindings, ok := config["bindings"].(map[string]any)
	if !ok || len(bindings) != len(d.Params) {
		fail(d.Descriptor, "WIRE", "Bind each parameter exactly once.")
	}
	fixed, ok := config["fixed"].(map[string]any)
	if _, exists := config["fixed"]; exists && !ok {
		fail(d.Descriptor, "WIRE", "Use a fixed wire map.")
	}
	spec := Descriptor{Action: action, Fixed: fixed}
	used := map[string]bool{}
	primary, hasPrimary := config["primary"]
	for _, param := range d.Params {
		tuple, ok := bindings[param.Name.Text].(map[string]any)
		if !ok || len(tuple) != 2 {
			fail(param, "WIRE", "Give this parameter one key and codec.")
		}
		key, _ := tuple["key"].(string)
		p := slot(action, key, param)
		if used[key] || tuple["codec"] != p.Codec || p.TypeName != c.Types[param.Type].Name || p.Variadic {
			fail(param, "WIRE", "Match the unique catalog key, type and codec.")
		}
		if c.Types[param.Type].Optional && !p.Optional {
			fail(param, "WIRE", "A required wire slot cannot be absent.")
		}
		if primary == param.Name.Text {
			hasPrimary = false
		}
		spec.Slots = append(spec.Slots, p)
		used[key] = true
	}
	if hasPrimary {
		fail(d.Descriptor, "WIRE", "Name an existing primary parameter.")
	}
	for key, v := range fixed {
		p := slot(action, key, d.Descriptor)
		if used[key] || !c.literalSlot(p, v) {
			fail(d.Descriptor, "WIRE", "Use a compatible fixed literal for %s and supply it once.", key)
		}
		used[key] = true
	}
	for _, p := range action.Parameters {
		if !p.Optional && !used[p.WireKey] {
			fail(d.Descriptor, "WIRE", "Supply required key %s.", p.WireKey)
		}
	}
	c.Descriptors[d] = spec
}

func (c *check) literalSlot(p schema.ParameterSchema, v any) bool {
	if len(p.EnumValues) == 0 && p.EnumName != "" {
		p.EnumValues, _ = c.Registry.LookupEnum(p.EnumName)
		if len(p.EnumValues) == 0 {
			return false
		}
	}
	if p.Reference {
		return false
	}
	switch x := v.(type) {
	case string:
		return (p.Codec == b.CodecText || p.Codec == b.CodecTextToken || p.Codec == b.CodecEnum) && (len(p.EnumValues) == 0 || slices.Contains(p.EnumValues, x))
	case int, int64, uint64, float64:
		return p.Codec == b.CodecNumber
	case bool:
		return p.Codec == b.CodecBool
	}
	return false
}

func decode(n s.Node) ([]byte, any) {
	raw := Literal(n)
	if len(raw) > 8<<20 {
		fail(n, "LIMIT", "Use a smaller binary plist.")
	}
	data, e := base64.StdEncoding.Strict().DecodeString(raw)
	if e != nil || !bytes.HasPrefix(data, []byte("bplist00")) {
		fail(n, "PLIST", "Supply base64 binary plist data.")
	}
	var v any
	if _, err := plist.Unmarshal(data, &v); err != nil {
		fail(n, "PLIST", "Invalid binary plist.")
	}
	// The shared decoder normalizes duplicate keys. Accept only a byte-exact
	// round trip through its canonical binary encoder.
	encoded, err := plist.Marshal(v, plist.BinaryFormat)
	if err != nil || !bytes.Equal(encoded, data) {
		fail(n, "PLIST", "Use a canonical binary plist with no trailing data or duplicate keys.")
	}
	return data, v
}

func (c *check) checkOutput(n s.Node, t Type) {
	classes, explicit := c.Metadata["outputContentItemClasses"].([]string)
	if !explicit {
		return
	}
	if t.Name == "List" {
		t = *t.Elem
	}
	name := strings.ToLower(t.Name)
	if name == "map" || name == "record" {
		name = "dictionary"
	}
	class := schema.LookupContentItemClassValue(name)
	if !slices.Contains(classes, schema.LookupContentItemClassValue("contentitem")) && (class == "" || !slices.Contains(classes, class)) {
		fail(n, "OUTPUT", "Declare an output content class compatible with %s.", t)
	}
}

func (c *check) native(x *s.Call, statement bool) Type {
	id := Literal(x.Args[0].Value)
	if strings.TrimSpace(id) == "" {
		fail(x, "WIRE", "Supply a nonempty identifier.")
	}
	unknown := len(c.Registry.LookupByIdentifier(id)) == 0
	if unknown {
		c.Warnings = append(c.Warnings, s.Diagnostic{Stage: "analysis", Code: "W_ONE_UNVERIFIED", Span: x.Span, Message: "Unknown native action " + id + " needs device verification."})
	}
	if c.Imported || unknown {
		if c.Imported {
			for _, pair := range x.Args[1].Value.(*s.Map).Pairs {
				switch Literal(pair.Key) {
				case "UUID", "GroupingIdentifier", "CustomOutputName":
					fail(pair.Key, "WIRE", "Import identities belong to the sidecar.")
				}
			}
		}
		c.checkWire(x.Args[1].Value)
		if statement {
			return typ("Void")
		}
		return typ("AnyContent")
	}
	action := c.variant(id, x.Path)
	m, ok := x.Args[1].Value.(*s.Map)
	if !ok {
		fail(x.Args[1].Value, "WIRE", "Supply a wire map for parameters.")
	}
	seen := map[string]bool{}
slots:
	for _, pair := range m.Pairs {
		key := Literal(pair.Key)
		if seen[key] {
			fail(pair.Key, "WIRE", "Supply each key once.")
		}
		seen[key] = true
		p := slot(action, key, pair.Key)
		if envelope, ok := pair.Value.(*s.Map); ok && !p.Literal {
			for _, field := range envelope.Pairs {
				if Literal(field.Key) == "WFSerializationType" {
					c.checkWire(envelope)
					continue slots
				}
			}
		}
		if call, ok := pair.Value.(*s.Call); ok {
			switch Name(call.Path) {
			case "native.plist":
				_, v := decode(call.Args[0].Value)
				if hidesRef(v) || !c.literalSlot(p, v) {
					fail(call, "WIRE", "Use a value compatible with %s.", p.Codec)
				}
				c.Literals[call] = v
			case "native.ref":
				if _, ok := call.Args[0].Value.(*s.Path); !ok || p.Literal {
					fail(call, "WIRE", "Reference a dominating producer in a reference slot.")
				}
				c.expr(call.Args[0].Value, typ(p.TypeName))
			default:
				c.argument(call, p)
			}
		} else if _, ok := pair.Value.(*s.Path); ok {
			c.argument(pair.Value, p)
		} else {
			v := constant(pair.Value)
			if hidesRef(v) || !c.literalSlot(p, v) {
				fail(pair.Value, "WIRE", "Use a value compatible with %s.", p.Codec)
			}
			c.Literals[pair.Value] = v
		}
	}
	for _, p := range action.Parameters {
		if !p.Optional && p.DefaultValue == nil && !seen[p.WireKey] {
			fail(m, "WIRE", "Supply required key %s.", p.WireKey)
		}
	}
	if statement {
		return typ("Void")
	}
	if action.OutputTypeName == "Unknown" || action.OutputTypeName == "Void" {
		fail(x, "WIRE", "Only bind a known native output.")
	}
	return typ(action.OutputTypeName)
}

// Walk the wire tree in source order. A plist blob cannot hide an unbound
// producer from the dominance checks used by native.ref.
func (c *check) checkWire(n s.Node) {
	switch x := n.(type) {
	case *s.Map:
		seen := map[string]bool{}
		for _, p := range x.Pairs {
			k := Literal(p.Key)
			if seen[k] {
				fail(p.Key, "WIRE", "Duplicate wire key %s.", k)
			}
			seen[k] = true
			if k == "OutputUUID" {
				call, ok := p.Value.(*s.Call)
				if !ok || Name(call.Path) != "native.ref" {
					fail(p.Value, "WIRE", "Use native.ref for OutputUUID.")
				}
			}
			c.checkWire(p.Value)
		}
	case *s.List:
		for _, v := range x.Elements {
			c.checkWire(v)
		}
	case *s.Call:
		switch Name(x.Path) {
		case "native.ref":
			if _, ok := x.Args[0].Value.(*s.Path); !ok {
				fail(n, "WIRE", "Use a dominating producer.")
			}
			c.expr(x.Args[0].Value, Type{})
		case "native.plist":
			_, v := decode(x.Args[0].Value)
			if hidesRef(v) {
				fail(n, "WIRE", "Expose action references with native.ref.")
			}
			c.Literals[n] = v
		default:
			fail(n, "WIRE", "Use a plist constant or native.ref.")
		}
	default:
		v := constant(n)
		if v == nil {
			fail(n, "WIRE", "A plist cannot contain none.")
		}
		c.Literals[n] = v
	}
}
func hidesRef(v any) bool {
	switch x := v.(type) {
	case map[string]any:
		for k, z := range x {
			if k == "OutputUUID" || hidesRef(z) {
				return true
			}
		}
	case []any:
		for _, z := range x {
			if hidesRef(z) {
				return true
			}
		}
	}
	return false
}
