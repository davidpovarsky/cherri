package convert

import (
	"maps"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	s "github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

var operators = map[s.TokenType]string{
	s.TokenPlus: "+", s.TokenMinus: "-", s.TokenStar: "*", s.TokenSlash: "/", s.TokenPercent: "%", s.TokenBang: "!",
	s.TokenEqual: "==", s.TokenNotEqual: "!=", s.TokenLess: "<", s.TokenLessEqual: "<=", s.TokenGreater: ">", s.TokenGreaterEqual: ">=",
	s.TokenAnd: "&&", s.TokenOr: "||", s.TokenAssign: "=", s.TokenPlusAssign: "+=", s.TokenMinusAssign: "-=", s.TokenStarAssign: "*=", s.TokenSlashAssign: "/=",
	s.TokenContains: "contains", s.TokenBeginsWith: "beginsWith", s.TokenEndsWith: "endsWith",
}
var escape = strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n", "\t", "\\t", "\r", "\\r", "{", "\\{", "}", "\\}")

func quote(text string) string { return "\"" + escape.Replace(text) + "\"" }

type frame struct {
	names map[string]string
	zero  map[string]bool
}

func (w *writer) loop(index, item string, modern bool, b *s.BlockStmt) (string, string) {
	w.frames = append(w.frames, frame{w.names, w.zero})
	w.names = maps.Clone(w.names)
	w.zero = maps.Clone(w.zero)
	kind := s.CountLoop
	if item != "" {
		kind = s.EachLoop
	}
	w.loops = w.loops.Enter(kind)
	bind := func(name, global, base string, zero bool) string {
		out := name
		if out == "" || out == "_" {
			if !strings.Contains(w.raw(b), global) {
				return "_"
			}
			out = base
		}
		if w.names[out] != "" || out != name {
			for i := 2; strings.Contains(w.input, out) || w.names[out] != ""; i++ {
				out = base + strconv.Itoa(i)
			}
		}
		if name != "" && name != "_" {
			w.names[name] = out
			w.zero[name] = zero
		}
		w.names[global] = out
		return out
	}
	idx := bind(index, w.loops.Index(), "index", modern)
	if item != "" {
		item = bind(item, w.loops.Item(), "item", false)
	}
	return idx, item
}

func (w *writer) leave() {
	i := len(w.frames) - 1
	w.names, w.zero = w.frames[i].names, w.frames[i].zero
	w.frames = w.frames[:i]
	w.loops = w.loops[:i]
}

func (w *writer) condition(e s.Expression) string {
	if neg, ok := e.(*s.UnaryExpr); ok && neg.Op == s.TokenBang {
		return "!(" + w.condition(neg.Operand) + ")"
	}
	if t := w.facts[e.NodeSpan()]; t != nil && t.Kind() == types.KindList {
		return "!empty(" + w.expr(e) + ")"
	}
	if t := w.facts[e.NodeSpan()]; t != nil && t.Kind() == types.KindOptional {
		return "present(" + w.expr(e) + ")"
	}
	return w.expr(e)
}

func (w *writer) operand(e s.Expression) string {
	v := w.expr(e)
	switch e.(type) {
	case *s.BinaryExpr, *s.IfStmt:
		return "(" + v + ")"
	}
	return v
}

func (w *writer) expr(e s.Expression) string {
	switch x := e.(type) {
	case *s.IdentExpr:
		if x.Name == "CurrentDate" {
			return "currentDate()"
		}
		if name := w.names[x.Name]; name != "" {
			if w.zero[x.Name] {
				return "(" + name + " - 1)"
			}
			return name
		}
		if x.Name == "Ask" {
			return `Ask("")`
		}
		return x.Name
	case *s.LiteralExpr:
		switch x.Type {
		case s.TokenRawString:
			return "'" + strings.ReplaceAll(x.Value, "'", "''") + "'"
		case s.TokenString:
			if strings.ContainsAny(x.Value, "{}") {
				return "'" + strings.ReplaceAll(x.Value, "'", "''") + "'"
			}
			return quote(x.Value)
		}
		return x.Value
	case *s.FStringExpr:
		var text strings.Builder
		text.WriteByte('"')
		for i, p := range x.Parts {
			if p.IsExpr {
				if lit, ok := p.Expr.(*s.LiteralExpr); !w.legacy && ok && (lit.Type == s.TokenTrue || lit.Type == s.TokenFalse) {
					text.WriteString(lit.Value)
					continue
				}
				text.WriteString("{" + w.expr(p.Expr) + "}")
				continue
			}
			part := escape.Replace(p.Text)
			if strings.HasSuffix(part, "$") && i+1 < len(x.Parts) && x.Parts[i+1].IsExpr {
				part = strings.TrimSuffix(part, "$") + "\\$"
			}
			text.WriteString(part)
		}
		text.WriteByte('"')
		return text.String()
	case *s.MemberExpr:
		if w.raw(x) == "system.input" {
			return "ShortcutInput"
		}
		if x.Property == "text" {
			return "getText(" + w.expr(x.Target) + ")"
		}
		return w.operand(x.Target) + "." + x.Property
	case *s.EnumMemberExpr:
		return x.TypeName + "." + x.Member
	case *s.ListExpr:
		var values []string
		for _, v := range x.Elements {
			values = append(values, w.expr(v))
		}
		return "[" + strings.Join(values, ", ") + "]"
	case *s.MapExpr:
		var values []string
		for _, v := range x.Entries {
			values = append(values, w.expr(v.Key)+": "+w.fieldValue(v.Key, v.Value))
		}
		return "{" + strings.Join(values, ", ") + "}"
	case *s.RecordExpr:
		var values []string
		for _, v := range x.Fields {
			values = append(values, quote(v.Name)+": "+w.expr(v.Value))
		}
		return "{" + strings.Join(values, ", ") + "}"
	case *s.UnaryExpr:
		return operators[x.Op] + w.operand(x.Operand)
	case *s.BinaryExpr:
		op := operators[x.Op]
		if x.Op == s.TokenContains || x.Op == s.TokenBeginsWith || x.Op == s.TokenEndsWith {
			return op + "(" + w.expr(x.Left) + ", text: " + w.expr(x.Right) + ")"
		}
		if x.Op == s.TokenPlus {
			if id, ok := x.Left.(*s.IdentExpr); ok && w.zero[id.Name] {
				if one, ok := x.Right.(*s.LiteralExpr); ok && one.Type == s.TokenNumber && one.Value == "1" {
					return w.names[id.Name]
				}
			}
		}
		return w.operand(x.Left) + " " + op + " " + w.operand(x.Right)
	case *s.IndexExpr:
		base, idx := w.operand(x.Target), w.expr(x.Index)
		// Classic interpolation can request a content property, not a dictionary key.
		if w.legacy && w.namedFiles[w.raw(x.Target)] {
			if key, ok := x.Index.(*s.LiteralExpr); ok && key.Value == "Name" {
				return "getName(" + base + ")"
			}
			w.fail(x, "file property requires a verified One accessor")
		}
		if !w.legacy {
			t := w.facts[x.Index.NodeSpan()]
			switch v := x.Index.(type) {
			case *s.LiteralExpr:
				if v.Type == s.TokenNumber {
					i, err := strconv.ParseUint(v.Value, 10, 53)
					if err != nil {
						w.fail(v, "nonintegral or unrepresentable zero-based position")
					}
					idx = strconv.FormatUint(i+1, 10)
				}
			case *s.IdentExpr:
				if w.zero[v.Name] {
					idx = w.names[v.Name]
				} else if w.positions[v.Name] {
					idx += " + 1"
				} else if t != types.Text {
					w.fail(v, "cannot prove a nonnegative integral zero-based position")
				}
			default:
				if t != types.Text {
					w.fail(x.Index, "dynamic zero-based position needs a checked integral lower bound")
				}
			}
		}
		return base + "[" + idx + "]"
	case *s.IfStmt:
		if other, ok := x.ElseBlock.(*s.BlockStmt); ok {
			switch x.Inline {
			case s.CoalesceIf:
				return w.operand(x.Condition) + " ?? " + w.expr(s.BlockResultExpression(other))
			case s.TernaryIf:
				return w.operand(x.Condition) + " ? " + w.expr(s.BlockResultExpression(x.ThenBlock)) + " : " + w.expr(s.BlockResultExpression(other))
			}
		}
	case *s.CallExpr:
		return w.call(x)
	}
	w.fail(e, "expression has no checked One spelling")
	return ""
}

func (w *writer) call(x *s.CallExpr) string {
	name := w.raw(x.Callee)
	if x.Block != nil {
		w.fail(x, "callback needs a registered One schedule")
	}
	if name == "number" && w.legacy {
		if x.PrimaryArg != nil && w.raw(x.PrimaryArg) == "Ask" {
			return `Ask("")`
		}
		if len(x.NamedArgs) == 1 && x.NamedArgs[0].Label == "Ask" {
			return "Ask(" + w.expr(x.NamedArgs[0].Value) + ")"
		}
	}
	if name == "native.ref" && len(x.NamedArgs) > 0 {
		w.fail(x, "imported native reference needs its exact identity")
	}
	if name == "rawAction" {
		name = "native.action"
	}
	params := []schema.ParameterSchema{}
	primary := 0
	var view *schema.OneAction
	if f := w.functions[name]; f != nil {
		for _, p := range f.Parameters {
			params = append(params, schema.ParameterSchema{Label: p.Name})
		}
	} else if w.legacy && name == "isBetween" {
		name = "between"
		params = []schema.ParameterSchema{{Label: "value"}, {Label: "low"}, {Label: "high"}}
	} else if name == "native.action" {
		params = []schema.ParameterSchema{{Label: "identifier"}, {Label: "parameters"}}
	} else if a, ok := w.reg.LookupAction(name); ok && name != "qty" && name != "color" {
		view, _ = w.catalog.Lookup(a.CallableName)
		// CompilerMacros returns copies. Match the stable record ID, including
		// when a reserved spelling prevents a direct lookup.
		if view == nil || view.Action.ID != a.ID {
			view = nil
			// The physical print action has no unqualified One spelling.
			for _, candidate := range w.catalog.Actions {
				if candidate.Action.ID == a.ID {
					view = candidate
					break
				}
			}
		}
		if view == nil || view.Structured {
			w.fail(x, "no callable One projection for "+name)
		}
		name = view.Name
		params = a.Parameters
		primary = -1
		p, _ := a.PrimaryParameter()
		for i := range params {
			if p == &params[i] {
				primary = i
			}
		}
	}
	args := x.NamedArgs
	if x.PrimaryArg != nil {
		args = append([]s.NamedArg{{Value: x.PrimaryArg}}, args...)
	}
	if w.legacy && name == "number" && len(args) == 1 && w.facts[args[0].Value.NodeSpan()] == types.Number {
		return w.expr(args[0].Value)
	}
	if name == "getValue" && len(args) == 2 && w.shapes[w.raw(args[0].Value)] {
		return w.expr(args[0].Value) + "[" + w.expr(args[1].Value) + "]"
	}
	remove := w.legacy && view != nil && w.classicRemoval(view.Action.AppleIdentifier, view.Labels, args)
	if remove {
		args[2].Label = "mode"
	}
	var order []int
	if w.original3 && view != nil {
		order = originalSlots[view.Action.CallableName]
	}
	var values []string
	move := -1
	used := map[int]bool{}
	for i, arg := range args {
		label := arg.Label
		if name == "qty" || name == "color" {
			if label != "" {
				labels := []string{"value", "unit"}
				if name == "color" {
					labels = []string{"red", "green", "blue", "alpha"}
				}
				if i >= len(labels) || label != labels[i] {
					w.fail(arg.Value, "constructor arguments need their declared order")
				}
			}
			label = ""
		}
		prompt := w.legacy && label == "Ask"
		if prompt {
			label = ""
		}
		if len(params) > 0 || order != nil {
			slot := -1
			if order != nil && label == "" {
				// Bind in the original order before projecting the One primary.
				if i >= len(order) || order[i] < 0 || order[i] >= len(params) {
					w.fail(arg.Value, "no matching 3.0 parameter in "+name)
				}
				slot = order[i]
			}
			if i == 0 && x.PrimaryArg != nil && !w.legacy {
				slot = primary
			}
			if slot < 0 {
				for j, p := range params {
					if !used[j] && (label == "" || p.Label == label || p.ID == label) {
						slot = j
						break
					}
				}
			}
			if slot < 0 && len(params) > 0 && params[len(params)-1].Variadic {
				slot = len(params) - 1
			}
			if slot < 0 {
				w.fail(arg.Value, "no catalog slot for argument to "+name)
			}
			used[slot] = true
			if w.legacy && w.raw(arg.Value) == "nil" && (params[slot].Optional || params[slot].DefaultValue != nil) {
				if order != nil {
					delete(used, slot)
				}
				continue
			}
			label = params[slot].Label
			positional := primary
			if view != nil {
				label = view.Labels[slot]
				positional = view.Primary
			}
			if slot == positional {
				if len(values) > 0 && !params[slot].Variadic {
					// A literal primary has no effects. Otherwise snapshot earlier
					// arguments only when this call starts its statement.
					_, literal := arg.Value.(*s.LiteralExpr)
					safePrefix := true
					for _, earlier := range args[:i] {
						if _, safe := earlier.Value.(*s.LiteralExpr); !safe || earlier.Label == "Ask" {
							safePrefix = false
						}
					}
					if !safePrefix && (!literal || prompt || w.raw(arg.Value) == "Ask") {
						if w.outer != x {
							w.fail(arg.Value, "nested primary would change evaluation order")
						}
						for j, v := range values {
							label, value, ok := strings.Cut(v, ": ")
							if !ok {
								w.fail(arg.Value, "cannot capture earlier argument")
							}
							temp := w.fresh(label)
							w.put(x.Span.Start.Line, "const "+temp+" = "+value)
							values[j] = label + ": " + temp
						}
					}
					move = len(values)
				}
				label = ""
			}
		}
		val := w.expr(arg.Value)
		if remove && i == 2 {
			val = quote("Remove")
		}
		if prompt {
			val = "Ask(" + val + ")"
		}
		if label != "" {
			val = label + ": " + val
		}
		values = append(values, val)
	}
	if w.original3 && view != nil {
		for _, d := range originalDefaults[view.Action.CallableName] {
			if !used[d.slot] {
				values = append(values, view.Labels[d.slot]+": "+d.value)
			}
		}
	}
	if move > 0 {
		first := values[move]
		copy(values[1:move+1], values[:move])
		values[0] = first
	}
	return renderCall(name, view, params, values, len(args) == 1 && args[0].Label != "")
}

func renderCall(name string, view *schema.OneAction, params []schema.ParameterSchema, values []string, namedList bool) string {
	// Fold only an exact operation literal paired with a quantity. A
	// dynamic operation or a different quantity must retain its source slots.
	if view != nil && len(view.Operations) > 0 && len(values) == 3 {
		for _, op := range view.Operations {
			for i := 1; i < 3; i++ {
				j := 3 - i
				if strings.EqualFold(values[i], "operation: "+quote(op)) && strings.HasPrefix(values[j], "unit: qty(") {
					values = []string{values[0], op + ": " + strings.TrimPrefix(values[j], "unit: ")}
					break
				}
			}
			if len(values) == 2 {
				break
			}
		}
	}
	if len(params) == 1 && params[0].Variadic {
		if !namedList || len(values) == 0 || !strings.HasPrefix(values[0], "[") {
			values = []string{"[" + strings.Join(values, ", ") + "]"}
		}
		if name == "list" {
			return values[0]
		}
	}
	return name + "(" + strings.Join(values, ", ") + ")"
}

func (w *writer) fresh(base string) string {
	for {
		w.serial++
		name := base + "Value" + strconv.Itoa(w.serial)
		if !strings.Contains(w.input, name) {
			return name
		}
	}
}
