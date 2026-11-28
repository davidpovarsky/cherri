package backend

// CacheValueShape describes the source-proven native layout, not a runtime
// classification of arbitrary content. A List directly containing Lists uses
// private cells in the source language and is deliberately outside this codec.
type CacheValueShape struct {
	Kind    string
	Element *CacheValueShape
}

func (shape *CacheValueShape) Identity() string {
	var seen = map[*CacheValueShape]bool{}
	var identity func(*CacheValueShape, bool) string
	identity = func(value *CacheValueShape, root bool) string {
		if value == nil || seen[value] {
			return ""
		}
		seen[value] = true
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
			if value.Element == nil || value.Kind == "list" && value.Element.Kind == "list" {
				return ""
			}
			var child = identity(value.Element, false)
			if child != "" {
				return value.Kind + "<" + child + ">"
			}
		}
		return ""
	}
	return identity(shape, true)
}

// childIdentity is used only after the complete root contract was validated.
func (shape *CacheValueShape) childIdentity() string {
	if shape.Element == nil {
		return shape.Kind
	}
	return shape.Kind + "<" + shape.Element.childIdentity() + ">"
}
