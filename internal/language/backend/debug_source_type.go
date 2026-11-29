package backend

import "github.com/electrikmilk/cherri/internal/language/types"

// DebugSourceType is analyzed provenance, not a native content-class guess.
// It contains no authored identifiers, record fields, or payload. Value fields
// make each producer/event snapshot independent of later bindings.
type DebugSourceType struct {
	Kind    string
	Element string
}

// DebugSourceTypeFor deliberately admits only the native scalar and flat-list
// layouts whose event boundaries can be checked without opening private cells.
// Optional presence, JSON null, nested containers and File stay unqualified.
func DebugSourceTypeFor(t types.Type) DebugSourceType {
	if t == nil {
		return DebugSourceType{Kind: "Unknown"}
	}
	switch t.Kind() {
	case types.KindPrimitive:
		switch t.Name() {
		case "Bool", "Text", "Number":
			return DebugSourceType{Kind: t.Name()}
		}
	case types.KindContent:
		if t.Name() == "Date" {
			return DebugSourceType{Kind: "Date"}
		}
	case types.KindList:
		if list, ok := t.(types.ListType); ok {
			element := DebugSourceTypeFor(list.Element)
			if element.Element == "" && element.scalar() {
				return DebugSourceType{Kind: "List", Element: element.Kind}
			}
			if list.Element == nil || (list.Element.Kind() == types.KindUnknown || list.Element.Kind() == types.KindAnyContent) {
				return DebugSourceType{Kind: "List", Element: "Unknown"}
			}
		}
		return DebugSourceType{Kind: "UnsupportedList"}
	case types.KindOptional:
		return DebugSourceType{Kind: "Optional"}
	case types.KindJsonNull:
		return DebugSourceType{Kind: "JsonNull"}
	case types.KindJsonValue:
		return DebugSourceType{Kind: "JsonValue"}
	case types.KindMap, types.KindRecord:
		return DebugSourceType{Kind: "Dictionary"}
	case types.KindVoid:
		return DebugSourceType{Kind: "Void"}
	}
	return DebugSourceType{Kind: "Unknown"}
}

func (t DebugSourceType) scalar() bool {
	switch t.Kind {
	case "Bool", "Text", "Number", "Date":
		return t.Element == ""
	}
	return false
}

func (t DebugSourceType) Valid() bool {
	if t.scalar() {
		return true
	}
	if t.Kind == "List" {
		return (DebugSourceType{Kind: t.Element}).scalar() || t.Element == "Unknown"
	}
	if t.Element != "" {
		return false
	}
	switch t.Kind {
	case "Unknown", "UnsupportedList", "Optional", "JsonNull", "JsonValue", "Dictionary", "Void":
		return true
	}
	return false
}

// ExactCardinality is -1 for a supported flat list, 0 for the only safe
// List<Unknown> event (empty), 1 for a scalar, and -2 for unsupported layouts.
func (t DebugSourceType) ExactCardinality() int {
	if !t.Valid() {
		return -2
	}
	if t.scalar() {
		return 1
	}
	if t.Kind == "List" {
		if t.Element == "Unknown" {
			return 0
		}
		return -1
	}
	return -2
}

func (t DebugSourceType) NeedsEvents() bool {
	return t.Kind == "Bool" || t.Kind == "List" || t.Kind == "Optional" ||
		t.Kind == "JsonNull" || t.Kind == "JsonValue" || t.Kind == "UnsupportedList" || t.Kind == "Unknown"
}

// DebugSourceTypeSession records a checked source contract for one exact
// native producer. It is optional for noncanonical diagnostic backends.
type DebugSourceTypeSession interface {
	RecordDebugSourceType(outputUUID string, sourceType DebugSourceType)
}

// DebugFlatListSourceType describes a resolved canonical list constructor's
// authored elements. Heterogeneous or unproven elements are not guessed from
// the native WFArrayParameterState representation.
func DebugFlatListSourceType(elements []DebugSourceType) DebugSourceType {
	if len(elements) == 0 {
		return DebugSourceType{Kind: "List", Element: "Unknown"}
	}
	kind := elements[0]
	if !kind.scalar() {
		return DebugSourceType{Kind: "UnsupportedList"}
	}
	for _, element := range elements[1:] {
		if element != kind {
			return DebugSourceType{Kind: "UnsupportedList"}
		}
	}
	return DebugSourceType{Kind: "List", Element: kind.Kind}
}
