package schema

import "github.com/electrikmilk/cherri/internal/language/types"

// JoinCacheLiteralTypes unifies homogeneous authored literal containers. Each
// caller must first prove that every Unknown came from an empty literal, never
// from a runtime value, symbol, native action or an AnyContent annotation.
// The final CacheValueShape check still rejects unresolved leaves and layouts.
func JoinCacheLiteralTypes(left, right types.Type) types.Type {
	if left == nil || right == nil {
		return nil
	}
	if left.Kind() == types.KindUnknown {
		return right
	}
	if right.Kind() == types.KindUnknown || left.Equals(right) && types.SameValueCellLayout(left, right) {
		return left
	}
	if a, okay := left.(types.ListType); okay {
		if b, okay := right.(types.ListType); okay && !a.ExplicitValueCells() && !b.ExplicitValueCells() {
			if element := JoinCacheLiteralTypes(a.Element, b.Element); element != nil {
				return types.NewList(element)
			}
		}
	}
	if a, okay := left.(types.MapType); okay && types.Text.Equals(a.Key) {
		if b, okay := right.(types.MapType); okay && types.Text.Equals(b.Key) {
			if element := JoinCacheLiteralTypes(a.Value, b.Value); element != nil {
				return types.NewMap(types.Text, element)
			}
		}
	}
	return nil
}
