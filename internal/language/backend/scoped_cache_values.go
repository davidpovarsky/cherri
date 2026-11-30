package backend

// A structural node is c2|full-type|count|payload. Every metadata token is Text;
// native Boolean/Number type-label aliasing cannot turn true into a count or a
// Number. Child nodes and keys are independently prefixed, canonical UTF-8
// Base64 records. Delimiters never occur in their Base64 alphabet.
type cacheDecodedValue struct {
	json, count *Reference
}

func (b *scopedCacheEmitter) encodeValueNode(shape *CacheValueShape, value *Reference) *Reference {
	var out = b.valueName("node")
	b.set(out, b.valueText(""))
	var node = func(count, payload *Reference) {
		b.valueValid(func() {
			b.set(out, b.valueText("c2|", shape.childIdentity(), "|", count, "|", payload))
		})
	}
	if shape.Kind == "optional" {
		b.encodeOptionalNode(shape, value, node)
		return b.get(out)
	}
	if shape.Kind == "list" || shape.Kind == "map" {
		var values = value
		if shape.Kind == "map" {
			b.rejectIf(b.count(value), 5, 1, OperandNumber)
			b.valueValid(func() { b.valueType(value, b.dictionaryType) })
			b.valueValid(func() {
				values = b.produce("getvalueforkey", map[string]any{
					"WFInput": cacheReference(value), "WFGetDictionaryValueType": "All Keys",
				})
			})
		}
		b.valueValid(func() {
			var count = b.count(values)
			var countText = b.valueCountText(count)
			var records = b.valueName("records")
			var visited = b.valueName("visited")
			b.set(records, b.valueText(""))
			b.set(visited, b.zero)
			b.valueEach(values, func(item *Reference) {
				var child = item
				if shape.CellElements {
					child = b.readPresentListCell(item)
				}
				if shape.ValueCells && shape.Element.Kind != "optional" && shape.Element.Kind != "null" {
					child = b.readSelectedValueCell(item, shape.Element.Kind)
				}
				var key *Reference
				if shape.Kind == "map" {
					key = item
					b.rejectIf(b.count(key), 5, 1, OperandNumber)
					b.valueValid(func() {
						b.valueType(key, b.textType)
						b.valueKey(key)
					})
					b.valueValid(func() {
						child = b.produce("getvalueforkey", map[string]any{
							"WFInput": cacheReference(value), "WFGetDictionaryValueType": "Value",
							"WFDictionaryKey": cacheText(key),
						})
					})
				}
				b.valueValid(func() {
					var childNode = b.encodeValueNode(shape.Element, child)
					b.valueValid(func() {
						var encoded = b.valueEncodeBase64("", childNode)
						var record = encoded
						if key != nil {
							record = b.valueText(b.valueEncodeBase64("k:", key), ".", encoded)
						}
						b.valueAppend(records, record, ";")
						b.set(visited, b.math(b.get(visited), "+", 1))
					})
				})
			})
			b.rejectIf(b.get(visited), 5, cacheText(count), OperandNumber)
			node(countText, b.valueText("c:", b.get(records)))
		})
		return b.get(out)
	}

	if shape.Kind == "text" {
		var count = b.count(value)
		b.rejectIf(count, 2, 1, OperandNumber)
		b.when(count, 4, 1, OperandNumber, func() { b.valueType(value, b.textType) })
		b.valueValid(func() { node(b.valueText("1"), b.valueText("s:", b.valueEncodeBase64("t:", value))) })
		return b.get(out)
	}

	b.rejectIf(b.count(value), 5, 1, OperandNumber)
	b.valueValid(func() {
		switch shape.Kind {
		case "number":
			b.valueType(value, b.numberType)
			b.valueValid(func() {
				var fragment = b.valueNumberFragment(value)
				var restored = b.valueParseNumber(fragment)
				b.rejectIf(restored, 5, cacheText(value), OperandNumber)
				node(b.valueText("1"), b.valueText("n:", fragment))
			})
		case "bool":
			// A source-proven Bool can be a standalone Number 0/1 or a
			// native Boolean dictionary field. This never classifies unknown
			// or Number source types as Boolean.
			var actual = b.produce("getitemtype", map[string]any{"WFInput": cacheReference(value)})
			var recognized = b.valueName("boolean_type")
			b.set(recognized, b.zero)
			for _, witness := range []*Reference{b.numberType, b.booleanType} {
				b.when(actual, 4, cacheText(witness), OperandString, func() { b.set(recognized, b.one) })
			}
			b.rejectIf(b.get(recognized), 5, 1, OperandNumber)
			b.valueValid(func() {
				var payload = b.valueName("boolean")
				b.set(payload, b.valueText("b:0"))
				b.when(value, 5, 0, OperandNumber, func() {
					b.rejectIf(value, 5, 1, OperandNumber)
					b.set(payload, b.valueText("b:1"))
				})
				node(b.valueText("1"), b.get(payload))
			})
		case "null":
			b.valueType(value, b.dictionaryType)
			b.valueValid(func() {
				var fields = b.valueFields(value, []string{"_cherri_value_cell_v1", "kind", "has_value"})
				b.valueValid(func() {
					b.valueLiteral(fields["_cherri_value_cell_v1"], "1")
					b.valueLiteral(fields["kind"], "null")
					b.valueLiteral(fields["has_value"], "1")
					node(b.valueText("1"), b.valueText("null"))
				})
			})
		}
	})
	return b.get(out)
}

func (b *scopedCacheEmitter) decodeValueNode(shape *CacheValueShape, text *Reference) cacheDecodedValue {
	var out = b.valueName("json")
	var countOut = b.valueName("count")
	b.set(out, b.valueText(""))
	b.set(countOut, b.valueText(""))
	var fields = b.valueSplit(text, "|")
	b.rejectIf(b.count(fields), 5, 4, OperandNumber)
	b.valueValid(func() {
		var version = b.valueIndex(fields, 1)
		var kind = b.valueIndex(fields, 2)
		var count = b.valueIndex(fields, 3)
		var payload = b.valueIndex(fields, 4)
		b.valueLiteral(version, "c2")
		b.valueLiteral(kind, shape.childIdentity())
		b.valueRegex(count, "(?:0|[1-9][0-9]*)")
		b.set(countOut, count)
		if shape.Kind != "list" && shape.Kind != "map" {
			b.valueLiteral(count, "1")
		}
		b.valueValid(func() {
			switch shape.Kind {
			case "text":
				b.valueRegex(payload, "s:"+cacheBase64Pattern)
				b.valueValid(func() {
					var decoded = b.valueDecodeBase64(b.valueReplace(payload, "^s:"), "t:", true)
					b.valueValid(func() { b.set(out, b.valueJSONFragment(decoded, 0)) })
				})
			case "number":
				b.valueRegex(payload, "n:"+cacheJSONNumberPattern)
				b.valueValid(func() {
					var parsed = b.valueParseNumber(b.valueReplace(payload, "^n:"))
					b.valueValid(func() { b.set(out, b.valueNumberFragment(parsed)) })
				})
			case "bool":
				b.valueRegex(payload, "b:[01]")
				b.set(out, b.valueText("false"))
				b.when(payload, 4, "b:1", OperandString, func() { b.set(out, b.valueText("true")) })
			case "null":
				b.valueLiteral(payload, "null")
				// The top-level caller reconstructs the private cell directly.
				b.set(out, b.valueText("null"))
			case "optional":
				b.decodeOptionalNode(shape, payload, out)
			case "list", "map":
				b.decodeValueCollection(shape, count, payload, out)
			}
		})
	})
	return cacheDecodedValue{json: b.get(out), count: b.get(countOut)}
}

func (b *scopedCacheEmitter) decodeValueCollection(shape *CacheValueShape, count, payload *Reference, out string) {
	b.rejectIf(b.count(b.valueMatch(payload, "^c:")), 5, 1, OperandNumber)
	var open, close = "[", "]"
	if shape.Kind == "map" {
		open, close = "{", "}"
	}
	b.valueValid(func() {
		b.when(count, 4, "0", OperandString, func() {
			b.valueLiteral(payload, "c:")
			b.set(out, b.valueText(open, close))
		})
		b.when(count, 5, "0", OperandString, func() {
			var recordText = b.valueReplace(payload, "^c:")
			b.rejectIf(b.valueCharacters(recordText), 4, 0, OperandNumber)
			b.valueValid(func() {
				var records = b.valueSplit(recordText, ";")
				// Comparing canonical Text counts avoids any conversion of an
				// untrusted count or reliance on Boolean/Number type categories.
				b.valueEqual(count, b.valueCountText(b.count(records)))
				var fragments = b.valueName("fragments")
				var seenKeys = b.valueName("keys")
				b.set(fragments, b.valueText(""))
				b.set(seenKeys, b.valueText("|"))
				b.valueEach(records, func(record *Reference) {
					var encoded = record
					var keyJSON *Reference
					if shape.Kind == "map" {
						var pair = b.valueSplit(record, ".")
						b.rejectIf(b.count(pair), 5, 2, OperandNumber)
						b.valueValid(func() {
							var key = b.valueDecodeBase64(b.valueIndex(pair, 1), "k:", true)
							encoded = b.valueIndex(pair, 2)
							b.valueKey(key)
							b.valueValid(func() {
								var digest = b.hash(key)
								var matches = b.valueMatch(b.get(seenKeys), cacheText("\\|", digest, "\\|"))
								b.rejectIf(b.count(matches), 2, 0, OperandNumber)
								b.set(seenKeys, b.valueText(b.get(seenKeys), digest, "|"))
								keyJSON = b.valueJSONFragment(key, 0)
							})
						})
					}
					b.valueValid(func() {
						var child = b.valueDecodeBase64(encoded, "c2|", false)
						b.valueValid(func() {
							var decoded = b.decodeValueNode(shape.Element, child)
							b.valueValid(func() {
								var fragment = decoded.json
								if shape.CellElements {
									fragment = b.listCellJSON(fragment)
								} else if shape.ValueCells && shape.Element.Kind != "optional" {
									fragment = b.cacheCellJSON(shape.Element.Kind, fragment)
								} else if shape.Element.Kind == "null" {
									fragment = b.cacheCellJSON("null", nil)
								}
								if keyJSON != nil {
									fragment = b.valueText(keyJSON, ":", fragment)
								}
								b.valueAppend(fragments, fragment, ",")
							})
						})
					})
				})
				b.valueValid(func() { b.set(out, b.valueText(open, b.get(fragments), close)) })
			})
		})
	})
}

func (b *scopedCacheEmitter) readStructuralEnvelope(envelope, now *Reference) {
	b.set("valid", b.one)
	var fields = b.valueFields(envelope, []string{"version", "typeTag", "created", "expires", "ttl", "value", "namespace"})
	b.valueValid(func() {
		b.valueLiteral(fields["version"], "2")
		b.valueLiteral(fields["typeTag"], b.config.Kind)
		b.valueLiteral(fields["namespace"], b.config.Namespace)
		b.valueValid(func() {
			var created = b.valueParseNumber(fields["created"])
			var expires = b.valueParseNumber(fields["expires"])
			var ttl = b.valueParseNumber(fields["ttl"])
			b.valueValid(func() {
				b.rejectIf(ttl, 5, b.config.TTL, OperandNumber)
				b.rejectIf(now, 0, cacheText(created), OperandNumber)
				b.rejectIf(now, 3, cacheText(expires), OperandNumber)
				b.rejectIf(expires, 5, cacheText(b.math(created, "+", b.config.TTL)), OperandNumber)
				b.valueValid(func() {
					var decoded = b.decodeValueNode(b.config.Shape, fields["value"])
					b.valueValid(func() {
						var result *Reference
						if b.config.Shape.Kind == "null" {
							// No plist null or nil-to-empty-Text substitution.
							result = b.valueDictionary([]any{
								cacheField("_cherri_value_cell_v1", 0, "1"),
								cacheField("kind", 0, "null"),
								cacheField("has_value", 0, "1"),
							})
						} else {
							var json = b.valueText("{\""+cacheJSONField+"\":", decoded.json, "}")
							var wrapper = b.produce("detect.dictionary", map[string]any{"WFInput": cacheReference(json)})
							b.rejectIf(b.count(wrapper), 5, 1, OperandNumber)
							b.valueValid(func() {
								b.valueType(wrapper, b.dictionaryType)
								b.valueValid(func() {
									// Preserve the entire array. Never select First Item.
									result = b.lookup(wrapper, cacheJSONField)
									var actualCount = b.count(result)
									if b.config.Shape.Kind == "map" {
										b.rejectIf(actualCount, 5, 1, OperandNumber)
										b.valueValid(func() {
											b.valueType(result, b.dictionaryType)
											b.valueValid(func() {
												var keys = b.produce("getvalueforkey", map[string]any{
													"WFInput": cacheReference(result), "WFGetDictionaryValueType": "All Keys",
												})
												actualCount = b.count(keys)
											})
										})
									}
									b.valueValid(func() { b.valueEqual(decoded.count, b.valueCountText(actualCount)) })
								})
							})
						}
						if b.config.Shape.requiresReconstructionCheck() {
							// Native reconstruction must preserve every cell and payload,
							// including empty inner Lists, before this can become a hit.
							b.valueValid(func() {
								var roundtrip = b.encodeValueNode(b.config.Shape, result)
								b.valueValid(func() { b.valueEqual(roundtrip, fields["value"]) })
							})
						}
						b.valueValid(func() {
							b.set("result", result)
							b.set("hit", b.one)
						})
					})
				})
			})
		})
	})
}

func (b *scopedCacheEmitter) storeStructuralEnvelope(value *Reference) {
	// A well-typed result can still lie outside the path-free key or native
	// leaf domain. Preserve the actual body result and simply skip the write.
	b.set("valid", b.one)
	var node = b.encodeValueNode(b.config.Shape, value)
	b.valueValid(func() {
		var created = b.now()
		var expires = b.math(created, "+", b.config.TTL)
		var createdText = b.valueNumberFragment(created)
		var expiresText = b.valueNumberFragment(expires)
		var ttlText = b.valueNumberFragment(b.number(b.config.TTL))
		b.valueValid(func() {
			var envelope = b.valueDictionary([]any{
				cacheField("version", 0, "2"),
				cacheField("typeTag", 0, b.config.Kind),
				cacheField("created", 0, cacheText(createdText)),
				cacheField("expires", 0, cacheText(expiresText)),
				cacheField("ttl", 0, cacheText(ttlText)),
				cacheField("namespace", 0, b.config.Namespace),
				cacheField("value", 0, cacheText(node)),
			})
			var archive = b.valueText(envelope)
			b.when(expires, 2, cacheText(created), OperandNumber, func() {
				b.add("setstoredcontent", map[string]any{
					"WFStoredContentKey": b.config.Namespace, "WFStoredContentGlobalValue": b.config.Global,
					"WFInput": cacheReference(archive),
				})
			})
		})
	})
}
