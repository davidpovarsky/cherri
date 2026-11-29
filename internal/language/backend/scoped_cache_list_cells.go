package backend

// A checked source List edge grants cell ownership. Validate its exact fields
// before looking up the payload: an empty present array and a missing key both
// yield no native content, but only the former is a valid List cell.
func (b *scopedCacheEmitter) readPresentListCell(cell *Reference) *Reference {
	var payload *Reference
	b.rejectIf(b.count(cell), 5, 1, OperandNumber)
	b.valueValid(func() { b.valueType(cell, b.dictionaryType) })
	b.valueValid(func() {
		var keys = b.produce("getvalueforkey", map[string]any{
			"WFInput": cacheReference(cell), "WFGetDictionaryValueType": "All Keys",
		})
		b.rejectIf(b.count(keys), 5, 4, OperandNumber)
		var known = b.valueName("cell_keys")
		b.set(known, b.zero)
		b.valueEach(keys, func(key *Reference) {
			for _, name := range []string{"_cherri_value_cell_v1", "kind", "has_value", "value"} {
				b.when(b.hash(key), 4, cacheText(b.hash(b.valueText(name))), OperandString, func() {
					b.set(known, b.math(b.get(known), "+", 1))
				})
			}
		})
		b.rejectIf(b.get(known), 5, 4, OperandNumber)
		b.valueValid(func() {
			for _, field := range []struct{ name, expected string }{
				{"_cherri_value_cell_v1", "1"}, {"kind", "list"}, {"has_value", "1"},
			} {
				var value = b.lookup(cell, field.name)
				b.rejectIf(b.count(value), 5, 1, OperandNumber)
				b.valueValid(func() { b.valueType(value, b.textType) })
				b.valueValid(func() { b.valueLiteral(value, field.expected) })
			}
			b.valueValid(func() { payload = b.lookup(cell, "value") })
		})
	})
	return payload
}

// The payload is already independently validated JSON from the recursive node.
// This creates a fresh source-owned cell and preserves an explicit empty array.
func (b *scopedCacheEmitter) listCellJSON(payload *Reference) *Reference {
	return b.valueText(`{"_cherri_value_cell_v1":"1","kind":"list","has_value":"1","value":`, payload, "}")
}
