package backend

// The caller's source-owned shape grants cell identity. This validates the
// complete key set before any payload lookup; an arbitrary Map is never enrolled
// by the presence of a marker-looking key.
func (b *scopedCacheEmitter) optionalCellMetadata(cell *Reference) map[string]*Reference {
	b.rejectIf(b.count(cell), 5, 1, OperandNumber)
	b.valueValid(func() { b.valueType(cell, b.dictionaryType) })
	var fields = map[string]*Reference{}
	b.valueValid(func() {
		var keys = b.produce("getvalueforkey", map[string]any{
			"WFInput": cacheReference(cell), "WFGetDictionaryValueType": "All Keys",
		})
		fields["key_count"] = b.count(keys)
		var known, payload = b.valueName("cell_headers"), b.valueName("cell_payload_key")
		b.set(known, b.zero)
		b.set(payload, b.zero)
		b.valueEach(keys, func(key *Reference) {
			for _, name := range []string{"_cherri_value_cell_v1", "kind", "has_value"} {
				b.when(b.hash(key), 4, cacheText(b.hash(b.valueText(name))), OperandString, func() {
					b.set(known, b.math(b.get(known), "+", 1))
				})
			}
			b.when(b.hash(key), 4, cacheText(b.hash(b.valueText("value"))), OperandString, func() {
				b.set(payload, b.math(b.get(payload), "+", 1))
			})
		})
		b.rejectIf(b.get(known), 5, 3, OperandNumber)
		b.rejectIf(b.get(payload), 2, 1, OperandNumber)
		b.rejectIf(fields["key_count"], 5, cacheText(b.math(b.get(payload), "+", 3)), OperandNumber)
		b.valueValid(func() {
			for _, name := range []string{"_cherri_value_cell_v1", "kind", "has_value"} {
				fields[name] = b.lookup(cell, name)
				b.rejectIf(b.count(fields[name]), 5, 1, OperandNumber)
				b.valueValid(func() { b.valueType(fields[name], b.textType) })
			}
			b.valueValid(func() {
				b.valueLiteral(fields["_cherri_value_cell_v1"], "1")
				b.valueRegex(fields["has_value"], "[01]")
			})
		})
	})
	return fields
}

// The reviewed selector edge, not a key pattern, grants ownership. A present
// scalar/container must retain the complete four-field cell and exact kind.
// Optional and JsonNull edges continue through their existing complete readers.
func (b *scopedCacheEmitter) readSelectedValueCell(cell *Reference, kind string) *Reference {
	fields := b.optionalCellMetadata(cell)
	var payload *Reference
	b.valueValid(func() {
		b.rejectIf(fields["key_count"], 5, 4, OperandNumber)
		b.valueLiteral(fields["has_value"], "1")
		b.valueLiteral(fields["kind"], kind)
		b.valueValid(func() { payload = b.lookup(cell, "value") })
	})
	return payload
}

func (b *scopedCacheEmitter) encodeOptionalNode(shape *CacheValueShape, value *Reference, node func(*Reference, *Reference)) {
	var fields = b.optionalCellMetadata(value)
	b.valueValid(func() {
		b.when(fields["has_value"], 4, "0", OperandString, func() {
			b.rejectIf(fields["key_count"], 5, 3, OperandNumber)
			b.valueLiteral(fields["kind"], "none")
			node(b.valueText("1"), b.valueText("p:0"))
		})
		b.when(fields["has_value"], 4, "1", OperandString, func() {
			var keys = 4
			if shape.Element.Kind == "null" {
				keys = 3
			}
			b.rejectIf(fields["key_count"], 5, keys, OperandNumber)
			b.valueLiteral(fields["kind"], shape.Element.Kind)
			b.valueValid(func() {
				var payload = value
				if shape.Element.Kind != "null" {
					payload = b.lookup(value, "value")
				}
				var child = b.encodeValueNode(shape.Element, payload)
				b.valueValid(func() { node(b.valueText("1"), b.valueText("p:1:", b.valueEncodeBase64("", child))) })
			})
		})
	})
}

func (b *scopedCacheEmitter) cacheCellJSON(kind string, payload *Reference) *Reference {
	if kind == "none" {
		return b.valueText(`{"_cherri_value_cell_v1":"1","kind":"none","has_value":"0"}`)
	}
	if kind == "null" {
		return b.valueText(`{"_cherri_value_cell_v1":"1","kind":"null","has_value":"1"}`)
	}
	return b.valueText(`{"_cherri_value_cell_v1":"1","kind":"`, kind, `","has_value":"1","value":`, payload, "}")
}

func (b *scopedCacheEmitter) decodeOptionalNode(shape *CacheValueShape, payload *Reference, out string) {
	b.valueRegex(payload, "p:(?:0|1:"+cacheBase64Pattern+")")
	b.valueValid(func() {
		b.when(payload, 4, "p:0", OperandString, func() {
			b.set(out, b.cacheCellJSON("none", nil))
		})
		b.when(payload, 5, "p:0", OperandString, func() {
			var child = b.valueDecodeBase64(b.valueReplace(payload, "^p:1:"), "c2|", false)
			b.valueValid(func() {
				var decoded = b.decodeValueNode(shape.Element, child)
				b.valueValid(func() { b.set(out, b.cacheCellJSON(shape.Element.Kind, decoded.json)) })
			})
		})
	})
}
