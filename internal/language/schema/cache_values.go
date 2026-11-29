package schema

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// CacheValueShape admits only present source-proven layouts. The archive does
// not infer optional presence, recover an untagged union, or persist opaque
// private container cells as if they were ordinary native content.
func CacheValueShape(value types.Type) *backend.CacheValueShape {
	if value == nil || types.MayBeAbsent(value) {
		return nil
	}
	if shape := cacheNestedListShape(value); shape != nil {
		return shape
	}
	if types.JsonNull.Equals(value) {
		return &backend.CacheValueShape{Kind: "null"}
	}
	var child func(types.Type) *backend.CacheValueShape
	child = func(value types.Type) *backend.CacheValueShape {
		if value == nil || types.MayBeAbsent(value) {
			return nil
		}
		switch {
		case types.Text.Equals(value):
			return &backend.CacheValueShape{Kind: "text"}
		case types.Number.Equals(value):
			return &backend.CacheValueShape{Kind: "number"}
		case types.Bool.Equals(value):
			return &backend.CacheValueShape{Kind: "bool"}
		}
		switch value := value.(type) {
		case types.ListType:
			var element = child(value.Element)
			if element == nil || element.Kind == "list" {
				return nil
			}
			return &backend.CacheValueShape{Kind: "list", Element: element}
		case types.MapType:
			if !types.Text.Equals(value.Key) {
				return nil
			}
			var element = child(value.Value)
			if element == nil {
				return nil
			}
			return &backend.CacheValueShape{Kind: "map", Element: element}
		}
		return nil
	}
	var shape = child(value)
	if shape == nil || shape.Identity() == "" {
		return nil
	}
	return shape
}

// Native List-in-List values use cells at every direct List edge. Keep this
// admission separate from inline Map arrays, whose existing layout is unchanged.
func cacheNestedListShape(value types.Type) *backend.CacheValueShape {
	var root, ok = value.(types.ListType)
	if !ok {
		return nil
	}
	if _, nested := root.Element.(types.ListType); !nested {
		return nil
	}
	var chain func(types.Type) *backend.CacheValueShape
	chain = func(value types.Type) *backend.CacheValueShape {
		if value == nil || types.MayBeAbsent(value) {
			return nil
		}
		if list, ok := value.(types.ListType); ok {
			var element = chain(list.Element)
			if element == nil {
				return nil
			}
			return &backend.CacheValueShape{Kind: "list", Element: element, CellElements: element.Kind == "list"}
		}
		switch {
		case types.Text.Equals(value):
			return &backend.CacheValueShape{Kind: "text"}
		case types.Number.Equals(value):
			return &backend.CacheValueShape{Kind: "number"}
		case types.Bool.Equals(value):
			return &backend.CacheValueShape{Kind: "bool"}
		}
		return nil
	}
	var shape = chain(value)
	if shape == nil || shape.Identity() == "" {
		return nil
	}
	return shape
}
