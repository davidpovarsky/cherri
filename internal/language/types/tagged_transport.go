package types

// TaggedListElements describes a private, source-owned List of value cells.
// An ordinary scalar/Dictionary List keeps its existing native representation.
func TaggedListElements(value Type) bool {
	if optional, ok := value.(OptionalType); ok {
		return TaggedListElements(optional.Inner)
	}
	list, ok := value.(ListType)
	return ok && (list.ExplicitValueCells() || RequiresValueCell(list.Element))
}

// A Dictionary needs cells only for values with independent absence/null.
// Existing native Dictionary arrays retain their established typed codec.
func TaggedMapValues(value Type) bool {
	if optional, ok := value.(OptionalType); ok {
		return TaggedMapValues(optional.Inner)
	}
	dictionary, ok := value.(MapType)
	return ok && valueHasAbsenceOrNull(dictionary.Value)
}

func valueHasAbsenceOrNull(value Type) bool {
	if value == nil {
		return false
	}
	switch typed := value.(type) {
	case OptionalType:
		return true
	case UnionType:
		for _, member := range typed.Members {
			if valueHasAbsenceOrNull(member) {
				return true
			}
		}
	}
	return value.Kind() == KindJsonNull || value.Kind() == KindJsonValue
}

func RequiresValueCell(value Type) bool {
	if valueHasAbsenceOrNull(value) {
		return true
	}
	if value == nil {
		return false
	}
	if union, ok := value.(UnionType); ok {
		for _, member := range union.Members {
			if RequiresValueCell(member) {
				return true
			}
		}
	}
	return value.Kind() == KindList
}

// PrivateValueTransport is not permission to pass compiler cells to Apple.
// Callers at native/JSON boundaries must provide a real conversion or reject.
func PrivateValueTransport(value Type) bool {
	if value == nil {
		return false
	}
	if TaggedListElements(value) || TaggedMapValues(value) {
		return true
	}
	switch typed := value.(type) {
	case OptionalType:
		return PrivateValueTransport(typed.Inner)
	case UnionType:
		for _, member := range typed.Members {
			if PrivateValueTransport(member) {
				return true
			}
		}
	case ListType:
		return PrivateValueTransport(typed.Element)
	case MapType:
		return InlineDataNeedsCells(typed.Value)
	}
	return value.Kind() == KindJsonNull || value.Kind() == KindJsonValue
}

// InlineDataNeedsCells preserves the established native Dictionary-array
// codec for ordinary nested literals. Absence/null is the new private boundary.
func InlineDataNeedsCells(value Type) bool {
	if valueHasAbsenceOrNull(value) {
		return true
	}
	switch typed := value.(type) {
	case ListType:
		return typed.ExplicitValueCells() || InlineDataNeedsCells(typed.Element)
	case MapType:
		return InlineDataNeedsCells(typed.Value)
	case UnionType:
		for _, member := range typed.Members {
			if InlineDataNeedsCells(member) {
				return true
			}
		}
	}
	return false
}

func ContainsJSONValue(value Type) bool {
	if value == nil {
		return false
	}
	switch typed := value.(type) {
	case OptionalType:
		return ContainsJSONValue(typed.Inner)
	case UnionType:
		for _, member := range typed.Members {
			if ContainsJSONValue(member) {
				return true
			}
		}
	}
	return value.Kind() == KindJsonNull || value.Kind() == KindJsonValue
}

// Semantic equality does not convert storage. Preserve distinct explicit
// selector layouts at a control join so an ordinary List branch cannot erase
// the other branch's compiler-cell authority merely by appearing first.
func SameValueCellLayout(left, right Type) bool {
	switch a := left.(type) {
	case ListType:
		b, okay := right.(ListType)
		return okay && a.ExplicitValueCells() == b.ExplicitValueCells() && SameValueCellLayout(a.Element, b.Element)
	case MapType:
		b, okay := right.(MapType)
		return okay && SameValueCellLayout(a.Key, b.Key) && SameValueCellLayout(a.Value, b.Value)
	case OptionalType:
		b, okay := right.(OptionalType)
		return okay && SameValueCellLayout(a.Inner, b.Inner)
	case UnionType:
		b, okay := right.(UnionType)
		if !okay || len(a.Members) != len(b.Members) {
			return false
		}
		for _, member := range a.Members {
			found := false
			for _, other := range b.Members {
				if member.Equals(other) && SameValueCellLayout(member, other) {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}
	return true
}

// WithValueCellLayout preserves a declaration's known cell layout when an
// annotation or a flow refinement supplies its logical read type. It changes
// no scalar type, Optional decision or semantic assignability rule.
func WithValueCellLayout(logical, storage Type) Type {
	if logical == nil || storage == nil {
		return logical
	}
	if optional, okay := storage.(OptionalType); okay {
		if value, optionalRead := logical.(OptionalType); optionalRead {
			value.Inner = WithValueCellLayout(value.Inner, optional.Inner)
			return value
		}
		return WithValueCellLayout(logical, optional.Inner)
	}
	if value, okay := logical.(OptionalType); okay {
		value.Inner = WithValueCellLayout(value.Inner, storage)
		return value
	}
	if value, okay := logical.(UnionType); okay {
		var members []Type
		for _, member := range value.Members {
			members = append(members, WithValueCellLayout(member, storage))
		}
		return NewUnion(members...)
	}
	if actual, okay := storage.(UnionType); okay {
		// Semantic equality alone cannot pick one storage alternative. A
		// narrowed read must retain every compatible layout, so ambiguity
		// remains visible to the existing private-value boundary checks.
		var alternatives []Type
		for _, stored := range actual.Members {
			if valueCellStorageCanDescribe(logical, stored) {
				alternatives = append(alternatives, WithValueCellLayout(logical, stored))
			}
		}
		if len(alternatives) != 0 {
			return NewUnion(alternatives...)
		}
		return logical
	}
	switch value := logical.(type) {
	case ListType:
		if actual, okay := storage.(ListType); okay {
			value.valueCells = actual.valueCells
			value.Element = WithValueCellLayout(value.Element, actual.Element)
		}
		return value
	case MapType:
		if actual, okay := storage.(MapType); okay {
			value.Value = WithValueCellLayout(value.Value, actual.Value)
		}
		return value
	}
	return logical
}

// Optional flow refinement changes logical presence, not the stored layout.
// Only compatible stored alternatives may contribute a layout; an unrelated
// member must not manufacture a native-list alternative for a narrowed read.
func valueCellStorageCanDescribe(logical, storage Type) bool {
	if logical == nil || storage == nil {
		return false
	}
	if optional, okay := logical.(OptionalType); okay {
		return valueCellStorageCanDescribe(optional.Inner, storage)
	}
	if optional, okay := storage.(OptionalType); okay {
		return valueCellStorageCanDescribe(logical, optional.Inner)
	}
	if union, okay := storage.(UnionType); okay {
		for _, member := range union.Members {
			if valueCellStorageCanDescribe(logical, member) {
				return true
			}
		}
		return false
	}
	return storage.AssignableTo(logical)
}
