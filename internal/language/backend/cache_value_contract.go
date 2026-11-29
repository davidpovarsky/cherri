package backend

// CacheValueShape records both the source-proven value type and its private
// List-cell layout. A cell bit is compiler authority, never runtime key inference.
type CacheValueShape struct {
	Kind         string
	Element      *CacheValueShape
	CellElements bool
}

func (shape *CacheValueShape) Identity() string {
	var seen = map[*CacheValueShape]bool{}
	var hasCells, hasMap bool
	var identity func(*CacheValueShape, bool) string
	identity = func(value *CacheValueShape, root bool) string {
		if value == nil || seen[value] {
			return ""
		}
		seen[value] = true
		if value.CellElements && (value.Kind != "list" || value.Element == nil || value.Element.Kind != "list") {
			return ""
		}
		switch value.Kind {
		case "text", "number", "bool":
			if !root && value.Element == nil {
				return value.Kind
			}
		case "null":
			if root && value.Element == nil {
				return "null"
			}
		case "list", "map":
			if value.Element == nil || value.Kind == "list" && (value.Element.Kind == "list") != value.CellElements {
				return ""
			}
			hasCells = hasCells || value.CellElements
			hasMap = hasMap || value.Kind == "map"
			var child = identity(value.Element, false)
			if child != "" {
				if value.CellElements {
					child = "cell<" + child + ">"
				}
				return value.Kind + "<" + child + ">"
			}
		}
		return ""
	}
	var result = identity(shape, true)
	// Inline Dictionary arrays have a different recursive storage layout. Only
	// pure List chains own the new native List-cell reconstruction contract.
	if hasCells && hasMap {
		return ""
	}
	return result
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
	return shape.Kind + "<" + child + ">"
}
