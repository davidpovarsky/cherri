package main

import (
	"sort"

	"github.com/electrikmilk/cherri/internal/language/backend"
)

// encodeTypedLiteralParam carries authored semantic kinds through the canonical
// adapter. Ordinary text and keys never enter Legacy's inline-reference parser;
// f-strings and references already carry their explicit semantic identities.
func encodeTypedLiteralParam(value backend.SemanticValue) any {
	switch value.Kind {
	case backend.ValDict:
		return WFDictionaryFieldValue{
			WFSerializationType: "WFDictionaryFieldValue",
			Value: WFExplicitDictionaryFieldValueWrapper{
				WFDictionaryFieldValueItems: encodeTypedLiteralDictionaryItems(value.DictVal),
			},
		}
	case backend.ValList:
		items := make([]WFDictionaryFieldValueItem, 0, len(value.ListVal))
		for _, item := range value.ListVal {
			items = append(items, encodeTypedLiteralItem(item))
		}
		return makeArrayValue(items)
	case backend.ValString:
		return WFTextTokenString{
			WFSerializationType: "WFTextTokenString",
			Value:               WFTextTokenStringValue{String: value.StrVal},
		}
	case backend.ValReference:
		return EncodeReferenceAttachment(ReferenceToDescriptor(value.Ref), "WFTextTokenAttachment")
	case backend.ValTextSegments:
		return EncodeTextSegmentsShared(value.Segments)
	default:
		return ConvertSemanticValueToParam(value)
	}
}

// The checked cell constructor retains the native field kind of its captured
// references. Keep their actual object attachment; a List field references the
// complete array and must not add a one-element array around that reference.
func encodeTypedLiteralItem(value backend.SemanticValue) WFDictionaryFieldValueItem {
	var item = EncodeDictionaryItemShared("", encodeTypedLiteralParam(value))
	if value.ReferenceFieldKind == backend.ReferenceFieldDefault {
		return item
	}
	if value.Kind != backend.ValReference || value.Ref == nil {
		panic("typed field intent requires a compiler-owned reference")
	}
	switch value.ReferenceFieldKind {
	case backend.ReferenceFieldDictionary:
		item.WFItemType = 1
	case backend.ReferenceFieldList:
		item.WFItemType = 2
	case backend.ReferenceFieldNumber:
		item.WFItemType = 3
		item.WFValue = EncodeTextSegmentsShared([]backend.TextSegment{{IsExpr: true, Reference: value.Ref}})
	default:
		panic("unknown compiler-owned reference field kind")
	}
	return item
}

func dictionaryHasComputedKeys(entries []backend.DictEntry) bool {
	for _, entry := range entries {
		if len(entry.KeySegments) > 0 && !entry.KeyHasLiteralValue {
			return true
		}
	}
	return false
}

// Keep canonical sorted order for literal keys. Computed keys can collide with
// each other or a literal key, so their rows retain authored source order.
func encodeTypedLiteralDictionaryItems(entries []backend.DictEntry) []WFDictionaryFieldValueItem {
	ordered := append([]backend.DictEntry(nil), entries...)
	if !dictionaryHasComputedKeys(ordered) {
		sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Key < ordered[j].Key })
	}
	items := make([]WFDictionaryFieldValueItem, 0, len(ordered))
	for _, entry := range ordered {
		item := encodeTypedLiteralItem(entry.Value)
		key := entry.Key
		if len(entry.KeySegments) > 0 {
			encoded := EncodeTextSegmentsShared(entry.KeySegments)
			if literal, ok := encoded.(string); ok {
				key = literal
			} else {
				item.WFKey = encoded
			}
		}
		if item.WFKey == nil {
			item.WFKey = WFTextTokenString{
				WFSerializationType: "WFTextTokenString",
				Value:               WFTextTokenStringValue{String: key},
			}
		}
		items = append(items, item)
	}
	return items
}
