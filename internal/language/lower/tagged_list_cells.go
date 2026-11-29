package lower

import (
	"fmt"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/ir"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// Only a direct present List chain owns this representation. Optional, union,
// Map and other layouts continue through their existing constructors.
func presentListCellTarget(value types.Type) (types.ListType, bool) {
	var list, okay = value.(types.ListType)
	if !okay {
		return types.ListType{}, false
	}
	var leaf = list.Element
	for {
		var child, nested = leaf.(types.ListType)
		if !nested {
			break
		}
		leaf = child.Element
	}
	return list, leaf != nil && (leaf.Equals(types.Text) || leaf.Equals(types.Number) || leaf.Equals(types.Bool))
}

func (l *Lowerer) finishTypedListCell(expr syntax.Expression, value any, target types.ListType) (*ir.AttachmentToken, error) {
	var presence, err = l.optionalValuePresence(expr, value)
	if err != nil {
		return nil, err
	}
	var emit = func() (*ir.AttachmentToken, error) {
		var payload = l.toSemanticValue(l.functionEnvelopeValue(value))
		switch payload.Kind {
		case backend.ValList:
			payload.ListVal = append([]backend.SemanticValue(nil), payload.ListVal...)
			for index := range payload.ListVal {
				payload.ListVal[index] = l.listCellItemValue(payload.ListVal[index], target.Element)
			}
			return l.emitTypedListCell(payload), nil
		case backend.ValReference:
			return l.emitDynamicListCell(payload, target.Element), nil
		default:
			return nil, fmt.Errorf("E_TARGET_VALUE_SHAPE: checked List cell has no native List payload at %s", expr.NodeSpan())
		}
	}
	if flag, known := presence.(string); known {
		if flag != "1" {
			return l.emitValueCell("none", nil, "0"), nil
		}
		return emit()
	}
	var group, result = l.GenerateUUID(), l.GenerateUUID()
	l.emitIfStart(group, l.materializeToAttachment(presence), 4, "1", true)
	if _, err := emit(); err != nil {
		return nil, err
	}
	l.emitIfElse(group)
	l.emitValueCell("none", nil, "0")
	l.emitIfEnd(group, result, "ValueCell")
	var cell = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: result, OutputName: "ValueCell"}
	l.rememberTaggedRuntimeValue(cell, types.JsonValue)
	return cell, nil
}

func (l *Lowerer) emitTypedListCell(payload backend.SemanticValue) *ir.AttachmentToken {
	var fields = backend.SemanticValue{Kind: backend.ValDict, DictVal: []backend.DictEntry{
		{Key: valueCellMarker, Value: backend.SemanticValue{Kind: backend.ValString, StrVal: "1"}},
		{Key: valueCellKind, Value: backend.SemanticValue{Kind: backend.ValString, StrVal: "list"}},
		{Key: valueCellPresence, Value: backend.SemanticValue{Kind: backend.ValString, StrVal: "1"}},
		{Key: valueCellPayload, Value: payload},
	}}
	var id = l.GenerateUUID()
	l.emitAction(&ir.NativeActionNode{NodeID: id, AppleIdentifier: "is.workflow.actions.dictionary",
		OutputUUID: id, OutputName: "ValueCell", Parameters: map[string]any{"WFItems": fields}})
	var cell = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: id, OutputName: "ValueCell"}
	l.rememberTaggedRuntimeValue(cell, types.JsonValue)
	return cell
}

func (l *Lowerer) listCellItemValue(value backend.SemanticValue, element types.Type) backend.SemanticValue {
	if value.Kind != backend.ValReference {
		return value
	}
	if _, nested := element.(types.ListType); nested {
		value.ReferenceFieldKind = backend.ReferenceFieldDictionary
	} else if element.Equals(types.Bool) {
		value = l.toSemanticValue(l.listCellBooleanNumber(value))
		value.ReferenceFieldKind = backend.ReferenceFieldNumber
	} else if element.Equals(types.Number) {
		value.ReferenceFieldKind = backend.ReferenceFieldNumber
	}
	return value
}

// Bool source values may use a native Boolean or the existing Number 0/1
// carrier. Numeric conditions accept both, while a numeric Dictionary field
// itself cannot consume a native Boolean. Preserve other numeric values so the
// cache's existing value validation can reject persistence instead of hiding it.
func (l *Lowerer) listCellBooleanNumber(value backend.SemanticValue) *ir.AttachmentToken {
	var zeroGroup, oneGroup = l.GenerateUUID(), l.GenerateUUID()
	var oneResult, result = l.GenerateUUID(), l.GenerateUUID()
	l.emitIfStartTyped(zeroGroup, value, 4, float64(0), nil, backend.OperandNumber, true)
	l.materializeToAttachment(float64(0))
	l.emitIfElse(zeroGroup)
	l.emitIfStartTyped(oneGroup, value, 4, float64(1), nil, backend.OperandNumber, true)
	l.materializeToAttachment(float64(1))
	l.emitIfElse(oneGroup)
	l.captureCallReference(value)
	l.emitIfEnd(oneGroup, oneResult, "ListCellBool")
	l.emitIfEnd(zeroGroup, result, "ListCellBool")
	return &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: result, OutputName: "ListCellBool"}
}

// Capture once before counting or branching, while this source element still
// precedes later siblings. Empty and singleton native action results may collapse;
// store explicit array data for those cases. A larger source remains an array,
// so its whole captured value can occupy one Array field without a wrapper row.
func (l *Lowerer) emitDynamicListCell(value backend.SemanticValue, element types.Type) *ir.AttachmentToken {
	var snapshot = l.captureCallReference(value)
	var source = l.toSemanticValue(snapshot)
	var countID = l.GenerateUUID()
	l.emitAction(&ir.NativeActionNode{NodeID: countID, AppleIdentifier: "is.workflow.actions.count",
		OutputUUID: countID, OutputName: "ListCellCount",
		Parameters: map[string]any{"Input": source, "WFCountType": "Items"}})
	var count = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: countID, OutputName: "ListCellCount"}
	var emptyGroup, singleGroup = l.GenerateUUID(), l.GenerateUUID()
	var singleResult, result = l.GenerateUUID(), l.GenerateUUID()
	l.emitIfStartTyped(emptyGroup, count, 4, float64(0), nil, backend.OperandNumber, true)
	l.emitTypedListCell(backend.SemanticValue{Kind: backend.ValList, ListVal: []backend.SemanticValue{}})
	l.emitIfElse(emptyGroup)
	l.emitIfStartTyped(singleGroup, count, 4, float64(1), nil, backend.OperandNumber, true)
	var itemID = l.GenerateUUID()
	l.emitAction(&ir.NativeActionNode{NodeID: itemID, AppleIdentifier: "is.workflow.actions.getitemfromlist",
		OutputUUID: itemID, OutputName: "ListCellItem",
		Parameters: map[string]any{"WFInput": source, "WFItemSpecifier": "Item At Index", "WFItemIndex": 1}})
	var item = l.listCellItemValue(l.toSemanticValue(&ir.AttachmentToken{Type: "ActionOutput",
		OutputUUID: itemID, OutputName: "ListCellItem"}), element)
	l.emitTypedListCell(backend.SemanticValue{Kind: backend.ValList, ListVal: []backend.SemanticValue{item}})
	l.emitIfElse(singleGroup)
	source.ReferenceFieldKind = backend.ReferenceFieldList
	l.emitTypedListCell(source)
	l.emitIfEnd(singleGroup, singleResult, "ValueCell")
	l.emitIfEnd(emptyGroup, result, "ValueCell")
	var cell = &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: result, OutputName: "ValueCell"}
	l.rememberTaggedRuntimeValue(cell, types.JsonValue)
	return cell
}
