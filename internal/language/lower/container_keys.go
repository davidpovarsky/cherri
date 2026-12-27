package lower

import (
	"fmt"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// Key and value expressions share one authored evaluation order. A key must be
// captured before its own value can write it; an earlier value must also be
// captured before a later key can write it.
func (l *Lowerer) lowerSemanticMap(expr *syntax.MapExpr) (backend.SemanticValue, error) {
	if value, kind := markedContainer(expr); value != nil {
		field, err := l.lowerSemanticValue(value)
		if err == nil && field.Kind == backend.ValReference {
			field.ReferenceFieldKind = kind
		}
		return field, err
	}
	if types.PrivateValueTransport(l.transportType(expr)) {
		return l.lowerTaggedMapSemantic(expr)
	}
	expressions := make([]syntax.Expression, 0, len(expr.Entries)*2)
	for _, entry := range expr.Entries {
		expressions = append(expressions, entry.Key, entry.Value)
	}
	laterWrites := l.semanticSiblingWrites(expressions)
	entries := make([]backend.DictEntry, 0, len(expr.Entries))
	for index, entry := range expr.Entries {
		if err := l.requirePresentTransport(entry.Key, "Dictionary key"); err != nil {
			return backend.SemanticValue{}, err
		}
		key, err := l.lowerSemanticMapKey(entry.Key)
		if err != nil {
			return backend.SemanticValue{}, err
		}
		key = l.captureCallSemanticValue(key, laterWrites[index*2])
		if err := l.requirePresentTransport(entry.Value, "Dictionary value"); err != nil {
			return backend.SemanticValue{}, err
		}
		value, err := l.lowerTypedInlineValue(entry.Value, l.transportType(entry.Value))
		if err != nil {
			return backend.SemanticValue{}, err
		}
		entries = append(entries, backend.DictEntry{
			Key: key.StrVal, KeySegments: key.Segments,
			Value: l.containerField(entry.Value, l.captureCallSemanticValue(value, laterWrites[index*2+1])),
		})
	}
	return backend.SemanticValue{Kind: backend.ValDict, DictVal: entries}, nil
}

// markedContainer reads {"$dictionary": x} and {"$list": x}, which imports write
// for a whole value whose type is known only in the original Shortcut.
func markedContainer(expr *syntax.MapExpr) (syntax.Expression, backend.ReferenceFieldKind) {
	if len(expr.Entries) != 1 {
		return nil, backend.ReferenceFieldDefault
	}
	key, literal := expr.Entries[0].Key.(*syntax.LiteralExpr)
	if !literal {
		return nil, backend.ReferenceFieldDefault
	}
	value := expr.Entries[0].Value
	if text, interpolated := value.(*syntax.FStringExpr); interpolated && len(text.Parts) == 1 && text.Parts[0].IsExpr {
		value = text.Parts[0].Expr
	}
	switch key.Value {
	case "$dictionary":
		return value, backend.ReferenceFieldDictionary
	case "$list":
		return value, backend.ReferenceFieldList
	}
	return nil, backend.ReferenceFieldDefault
}

// containerField keeps a whole dictionary or list that a key receives. Without
// the kind, Apple writes the reference into a text field and the value turns
// into text.
func (l *Lowerer) containerField(expr syntax.Expression, value backend.SemanticValue) backend.SemanticValue {
	if list, literal := expr.(*syntax.ListExpr); literal && value.Kind == backend.ValList && len(list.Elements) == len(value.ListVal) {
		for index, element := range list.Elements {
			value.ListVal[index] = l.containerField(element, value.ListVal[index])
		}
		return value
	}
	if value.Kind != backend.ValReference || value.ReferenceFieldKind != backend.ReferenceFieldDefault {
		return value
	}
	logical := l.transportType(expr)
	if _, checked := l.coalesced[expr]; checked {
		logical = presentType(logical)
	}
	// A computed Bool uses a Number action, unlike a native Boolean literal.
	if logical != nil && (logical.Equals(types.Number) || logical.Equals(types.Bool)) {
		value.ReferenceFieldKind = backend.ReferenceFieldNumber
	} else {
		value.ReferenceFieldKind = containerFieldKind(logical)
	}
	return value
}

func containerFieldKind(logical types.Type) backend.ReferenceFieldKind {
	switch presentType(logical).(type) {
	case types.MapType, types.RecordType:
		return backend.ReferenceFieldDictionary
	case types.ListType:
		return backend.ReferenceFieldList
	}
	return backend.ReferenceFieldDefault
}

// A single native item in a list field survives Get Dictionary Value
// without a text round trip, date formatting or a Boolean-to-number cast.
func (l *Lowerer) optionalPayload(value any, logical ...types.Type) any {
	field := l.toSemanticValue(value)
	if field.Kind == backend.ValReference && field.ReferenceFieldKind == backend.ReferenceFieldDefault {
		for _, candidate := range logical {
			t := presentType(candidate)
			if t != nil && (t.Equals(types.Number) || t.Equals(types.Bool) || t.Equals(types.Date)) {
				field.ReferenceFieldKind = backend.ReferenceFieldList
				return field
			}
		}
	}
	return l.carrierContainer(value, logical...)
}

// carrierContainer does the same for a value that the compiler carries in a
// dictionary of its own, such as a function argument. The first type that names
// a dictionary or a list decides.
func (l *Lowerer) carrierContainer(value any, logical ...types.Type) any {
	semantic := l.toSemanticValue(value)
	if semantic.Kind != backend.ValReference || semantic.ReferenceFieldKind != backend.ReferenceFieldDefault {
		return value
	}
	for _, candidate := range logical {
		if kind := containerFieldKind(candidate); kind != backend.ReferenceFieldDefault {
			semantic.ReferenceFieldKind = kind
			return semantic
		}
	}
	return value
}

// Computed Text keys use the same explicit text/reference contract as other
// text parameters. Ordinary scalar/literal key spelling remains unchanged.
// This does not reinterpret literal braces through the Legacy interpolator.
func (l *Lowerer) lowerSemanticMapKey(expr syntax.Expression) (backend.SemanticValue, error) {
	if _, interpolated := expr.(*syntax.FStringExpr); interpolated {
		return l.lowerSemanticValue(expr)
	}
	value, err := l.lowerExpression(expr)
	if err != nil {
		return backend.SemanticValue{}, err
	}
	semantic := l.toSemanticValue(value)
	if semantic.Kind == backend.ValReference {
		return backend.SemanticValue{
			Kind:     backend.ValTextSegments,
			Segments: []backend.TextSegment{{IsExpr: true, Reference: semantic.Ref}},
		}, nil
	}
	return backend.SemanticValue{Kind: backend.ValString, StrVal: fmt.Sprint(value)}, nil
}
