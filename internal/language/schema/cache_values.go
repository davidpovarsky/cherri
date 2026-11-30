package schema

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// Presence is supplied by the checked Optional cell, never inferred from native
// content. Inline Dictionary arrays and native Lists retain their own layouts.
// File, Date collection leaves, untagged unions and unknown native values still
// require an independent codec/provenance contract.
func CacheValueShape(value types.Type) *backend.CacheValueShape {
	var child func(types.Type, bool) *backend.CacheValueShape
	child = func(value types.Type, inline bool) *backend.CacheValueShape {
		if value == nil {
			return nil
		}
		switch {
		case types.Text.Equals(value):
			return &backend.CacheValueShape{Kind: "text"}
		case types.Number.Equals(value):
			return &backend.CacheValueShape{Kind: "number"}
		case types.Bool.Equals(value):
			return &backend.CacheValueShape{Kind: "bool"}
		case types.JsonNull.Equals(value):
			return &backend.CacheValueShape{Kind: "null"}
		}
		switch typed := value.(type) {
		case types.OptionalType:
			var element = child(typed.Inner, false)
			if element != nil {
				return &backend.CacheValueShape{Kind: "optional", Element: element}
			}
		case types.ListType:
			// Absence/null-bearing inline lists use the shared cell constructors.
			// A cell payload starts a native, rather than inline, layout.
			var cells = types.TaggedListElements(typed) && (!inline || types.InlineDataNeedsCells(typed))
			var element = child(typed.Element, inline && !cells)
			if element != nil {
				if typed.ExplicitValueCells() {
					return &backend.CacheValueShape{Kind: "list", Element: element, ValueCells: true}
				}
				return &backend.CacheValueShape{Kind: "list", Element: element,
					CellElements: cells && element.Kind == "list", Inline: !cells && element.Kind == "list"}
			}
		case types.MapType:
			if !types.Text.Equals(typed.Key) {
				return nil
			}
			var element = child(typed.Value, !types.TaggedMapValues(typed))
			if element != nil {
				return &backend.CacheValueShape{Kind: "map", Element: element}
			}
		}
		return nil
	}
	var shape = child(value, false)
	if shape == nil || shape.Identity() == "" {
		return nil
	}
	return shape
}
