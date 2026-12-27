package one

import (
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	b "github.com/electrikmilk/cherri/internal/language/backend"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

// Skip only pure predicates with a known answer. In particular a known
// result type alone never licenses dropping an effectful call.
func (l *lowerer) known(n s.Node) (bool, bool) {
	if v, ok := l.Literals[n].(bool); ok {
		return v, true
	}
	switch x := n.(type) {
	case *s.Group:
		return l.known(x.Value)
	case *s.Unary:
		if x.Op.Text == "!" {
			v, ok := l.known(x.Value)
			return !v, ok
		}
	case *s.Binary:
		if x.Op.Text == "&&" || x.Op.Text == "||" {
			if left, ok := l.known(x.Left); ok {
				if left == (x.Op.Text == "||") {
					return left, true
				}
				return l.known(x.Right)
			}
		}
	case *s.Call:
		if l.Calls[x].Name == "present" {
			arg := x.Args[0].Value
			if v, ok := l.values[l.Symbols[arg]]; ok {
				if v.Kind == b.ValNil {
					return false, true
				}
				if v.Ref == nil || !l.Types[arg].Optional || l.Types[arg].Supplied {
					return true, true
				}
			}
		}
	}
	return false, false
}

// A single immediately consumed position can share its upper-bound test
// with the branch selecting the fallback. Never move index effects.
func (l *lowerer) fuse(binding *s.Binding, next s.Node) bool {
	idx, ok := binding.Value.(*s.Index)
	if !ok || binding.Kind.Text != "const" || !l.Types[idx].Optional || l.Types[idx.Base].Name != "List" {
		return false
	}
	call, ok := next.(*s.Call)
	if !ok || len(call.Args) != 1 || l.Calls[call].Name != "show" {
		return false
	}
	branch, ok := call.Args[0].Value.(*s.Conditional)
	if !ok {
		return false
	}
	test, ok := branch.Condition.(*s.Call)
	if !ok || l.Calls[test].Name != "present" || l.Symbols[test.Args[0].Value] != binding.Name || l.Symbols[branch.Then] != binding.Name {
		return false
	}
	var uses int
	for _, t := range l.Symbols {
		if t == binding.Name {
			uses++
		}
	}
	if uses != 2 {
		return false
	}
	v := l.indexOr(idx, idx.Base, idx.Key, func() val { return l.expr(branch.Else) }, false)
	l.fused[branch] = v
	return true
}

func (l *lowerer) optionalText(v val) condition {
	text := *v.Ref
	text.Transformations = append(text.Transformations, b.Transformation{Type: "WFCoercionVariableAggrandizement", CoercionItemClass: "WFStringContentItem"})
	operand := func(v val) any { return params{"Type": "Variable", "Variable": v} }
	asText := v
	asText.Ref = &text
	return condition{table: params{"WFSerializationType": "WFContentPredicateTableTemplate", "Value": params{
		"WFActionParameterFilterPrefix": 1, "WFContentPredicateBoundedDate": false,
		"WFActionParameterFilterTemplates": []any{
			params{"WFCondition": 100, "WFInput": operand(v)},
			params{"WFCondition": 5, "WFInput": operand(asText), "WFConditionalActionString": ""},
		},
	}}}
}

// A Repeat result flattens lists. A dictionary cell retains the boundary of
// each produced list, including a single item and an empty sequence.
func (l *lowerer) cell(v val) val {
	// A raw array inside a dictionary would bypass the row encoder.
	for _, item := range v.ListVal {
		if item.Kind == b.ValList {
			v = l.material(v)
			break
		}
	}
	if v.Ref != nil {
		v.ReferenceFieldKind = b.ReferenceFieldList
	}
	return l.material(val{Kind: b.ValDict, DictVal: []b.DictEntry{{Key: "items", Value: v}}})
}

func (l *lowerer) payload(v val, t a.Type) val {
	if t.Name != "List" {
		return v
	}
	return l.raw("getvalueforkey", params{"WFInput": v, "WFDictionaryKey": "items", "WFGetDictionaryValueType": "Value"}, true)
}

// Shortcuts dereferences mutable variables at the consuming action. Snapshot
// an earlier operand only if a later sibling could overwrite its value.
func (l *lowerer) writtenAfter(v val, operand, parent s.Node) bool {
	if v.Ref == nil || v.Ref.Kind != b.RefMutableBinding {
		return false
	}
	start, end := operand.NodeSpan().End.ByteOffset, parent.NodeSpan()
	for node, key := range l.Symbols {
		if _, ok := node.(*s.Assignment); !ok || l.values[key].Ref != v.Ref {
			continue
		}
		pos := node.NodeSpan()
		if pos.Document == end.Document && pos.Start.ByteOffset >= start && pos.End.ByteOffset <= end.End.ByteOffset {
			return true
		}
	}
	return false
}

func (l *lowerer) before(operand, parent s.Node) val {
	v := l.expr(operand)
	if l.writtenAfter(v, operand, parent) {
		return l.capture(v)
	}
	for _, seg := range v.Segments {
		if l.writtenAfter(val{Ref: seg.Reference}, operand, parent) {
			return l.capture(v)
		}
	}
	return v
}

// Preserve the catalog type. Only remove the runtime guard for literal,
// printable ASCII fields separated by one character with no empty fields.
func simpleSplitSize(text, sep string) int {
	if len(sep) != 1 || sep[0] < 33 || sep[0] > 126 || text == "" {
		return 0
	}
	for _, r := range text {
		if r < 33 || r > 126 {
			return 0
		}
	}
	if strings.HasPrefix(text, sep) || strings.HasSuffix(text, sep) || strings.Contains(text, sep+sep) {
		return 0
	}
	return strings.Count(text, sep) + 1
}

func (l *lowerer) emptyFallback(x *s.Binding) bool {
	if x.Kind.Text != "const" {
		return false
	}
	switch v := x.Value.(type) {
	case *s.List:
		if len(v.Elements) != 0 {
			return false
		}
	case *s.Map:
		if len(v.Pairs) != 0 {
			return false
		}
	default:
		return false
	}
	uses := 0
	for _, key := range l.Symbols {
		if key == x.Name {
			uses++
		}
	}
	if uses != 1 {
		return false
	}
	for n := range l.Types {
		if op, ok := n.(*s.Binary); ok && op.Op.Text == "??" && l.Symbols[op.Left] == x.Name {
			return true
		}
	}
	return false
}
