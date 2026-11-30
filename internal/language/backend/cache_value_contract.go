package backend

// CacheValueShape records both the source-proven value type and its private
// List-cell layout. A cell bit is compiler authority, never runtime key inference.
type CacheValueShape struct {
	Kind         string
	Element      *CacheValueShape
	CellElements bool
	// ValueCells is the explicit per-item selector layout. It is distinct
	// from the historical nested-List CellElements bit and has a distinct tag.
	ValueCells bool
	Inline     bool
}

func (shape *CacheValueShape) Identity() string {
	var seen = map[*CacheValueShape]bool{}
	var identity func(*CacheValueShape, bool) string
	identity = func(value *CacheValueShape, root bool) string {
		if value == nil || seen[value] {
			return ""
		}
		if value.Inline && (value.Kind != "list" || value.Element == nil || value.Element.Kind != "list") {
			return ""
		}
		if value.ValueCells && (value.Kind != "list" || value.Element == nil || value.CellElements || value.Inline) {
			return ""
		}
		seen[value] = true
		defer delete(seen, value)
		if value.CellElements && (value.Kind != "list" || value.Element == nil || value.Element.Kind != "list") {
			return ""
		}
		switch value.Kind {
		case "text", "number", "bool":
			if !root && value.Element == nil {
				return value.Kind
			}
		case "null":
			if value.Element == nil && !value.CellElements && !value.Inline {
				return "null"
			}
		case "optional":
			if value.CellElements || value.Inline || value.Element == nil || value.Element.Kind == "optional" {
				return ""
			}
			if child := identity(value.Element, false); child != "" {
				return "optional<" + child + ">"
			}
		case "list", "map":
			if value.Element == nil || value.Kind == "map" && value.Inline ||
				value.Kind == "list" && !value.ValueCells && (value.Element.Kind == "list" && !value.Inline) != value.CellElements {
				return ""
			}
			var child = identity(value.Element, false)
			if child != "" {
				if value.CellElements {
					child = "cell<" + child + ">"
				}
				if value.ValueCells {
					child = "value-cell<" + child + ">"
				}
				return value.Kind + "<" + child + ">"
			}
		}
		return ""
	}
	return identity(shape, true)
}

// Cells at any depth must survive native reconstruction before a hit can be
// published. Inline arrays retain their distinct source-selected layout.
func (shape *CacheValueShape) requiresReconstructionCheck() bool {
	return shape != nil && (shape.CellElements || shape.ValueCells || shape.Inline || shape.Kind == "optional" ||
		shape.Element != nil && (shape.Element.Kind == "null" || shape.Element.requiresReconstructionCheck()))
}

// childIdentity is used only after the complete root contract was validated.
func (shape *CacheValueShape) childIdentity() string {
	if shape.Element == nil {
		return shape.Kind
	}
	var child = shape.Element.childIdentity()
	if shape.CellElements {
		child = "cell<" + child + ">"
	}
	if shape.ValueCells {
		child = "value-cell<" + child + ">"
	}
	return shape.Kind + "<" + child + ">"
}
