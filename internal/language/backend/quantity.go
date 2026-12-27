package backend

// InlineQuantity is a property's complete value. A quantity parameter,
// by contrast, passes a pair of arguments to the action's own builder.
type InlineQuantity QuantityValue

// QuantityValue retains evaluated magnitude references until the canonical
// quantity builder chooses their bare native representation.
type QuantityValue struct {
	Magnitude SemanticValue
	Unit      SemanticValue
}
