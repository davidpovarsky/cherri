package main

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// Legacy has no recursive Optional annotation. Admit containers only from the
// original immutable literal graph; a coarse array/dictionary action result or
// mutable binding is not authority to reinterpret a native object as that type.
func legacyCacheValueShape(argument actionArgument, environment map[string]varValue) *backend.CacheValueShape {
	var seen = map[string]bool{}
	for argument.valueType == Variable {
		var ref, okay = argument.value.(varValue)
		if !okay || ref.getAs != "" || ref.coerce != "" || ref.coerceFirst || ref.descriptor != nil {
			return nil
		}
		var name, named = ref.value.(string)
		var value, found = environment[name]
		if !named || !found || !value.constant || value.repeatItem || seen[name] {
			return nil
		}
		seen[name] = true
		argument = actionArgument{valueType: value.valueType, value: value.value}
	}
	if argument.valueType != Arr && argument.valueType != Dict {
		return nil
	}
	var kind = legacyCacheLiteralType(argument.value)
	if kind == nil {
		return nil
	}
	var shape = schema.CacheValueShape(kind)
	var hasPrivateCell func(*backend.CacheValueShape) bool
	hasPrivateCell = func(value *backend.CacheValueShape) bool {
		return value != nil && (value.CellElements || value.Kind == "optional" || value.Kind == "null" || hasPrivateCell(value.Element))
	}
	if hasPrivateCell(shape) {
		return nil
	}
	return shape
}

// Unknown here means an authored empty literal only. It never represents an
// action, variable, null or native payload, and cannot escape as a cache shape.
func legacyCacheLiteralType(value any) types.Type {
	switch value := value.(type) {
	case string:
		if checkInlineVarRegex.MatchString(value) {
			return nil
		}
		return types.Text
	case bool:
		return types.Bool
	case int, int64, float64:
		return types.Number
	case []any:
		var element types.Type = types.Unknown
		for _, item := range value {
			element = schema.JoinCacheLiteralTypes(element, legacyCacheLiteralType(item))
			if element == nil {
				return nil
			}
		}
		return types.NewList(element)
	case map[string]any:
		var element types.Type = types.Unknown
		for key, item := range value {
			if checkInlineVarRegex.MatchString(key) {
				return nil
			}
			element = schema.JoinCacheLiteralTypes(element, legacyCacheLiteralType(item))
			if element == nil {
				return nil
			}
		}
		return types.NewMap(types.Text, element)
	}
	return nil
}
