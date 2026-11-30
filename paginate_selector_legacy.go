package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// These facts belong to an actual parsed producer/binding. Neither a native
// Dictionary key nor a coarse Legacy array declaration grants this layout.
// Cell means the binding holds the complete item cell; Type is still its
// logical value type. A List value can independently contain element cells.
type legacySelectedValue struct {
	Type  types.Type
	Cell  bool
	Owner *legacyScopedBlock
}

type legacySelectedOperation struct {
	Kind      string
	Source    actionArgument
	Arguments []actionArgument
	Output    *legacySelectedValue
}

func legacySelectedInfo(argument actionArgument, environment map[string]varValue) *legacySelectedValue {
	seen := map[string]bool{}
	for {
		switch argument.valueType {
		case Action:
			call, okay := argument.value.(action)
			if !okay {
				return nil
			}
			if call.selectedValue != nil {
				return call.selectedValue
			}
			if call.selected != nil {
				return call.selected.Output
			}
			if call.block != nil && call.block.selector {
				return &legacySelectedValue{Type: types.NewCellList(call.block.selectorType), Owner: call.block}
			}
			if call.block != nil && call.block.selectedResult != nil {
				return call.block.selectedResult
			}
			return nil
		case Variable:
			reference, okay := argument.value.(varValue)
			if !okay {
				return nil
			}
			name, named := reference.value.(string)
			if !named || seen[name] {
				return reference.selected
			}
			seen[name] = true
			definition, found := environment[name]
			info := reference.selected
			if info == nil && found {
				info = definition.selected
			}
			if info != nil {
				if reference.getAs != "" || reference.coerce != "" || reference.coerceFirst || reference.descriptor != nil {
					if info.Cell || types.PrivateValueTransport(info.Type) {
						parserError("E_PAGINATE_SELECTOR_ESCAPE: a selected value requires its typed consumer before native property/coercion access")
					}
					return nil // An ordinary native input keeps the original property/type rules.
				}
				return info
			}
			if !found {
				return nil
			}
			argument = actionArgument{valueType: definition.valueType, value: definition.value}
		default:
			return nil
		}
	}
}

func legacySelectedTokenType(value types.Type) tokenType {
	if optional, okay := value.(types.OptionalType); okay {
		value = optional.Inner
	}
	if value == nil {
		return Variable
	}
	switch {
	case value.Equals(types.Text):
		return String
	case value.Equals(types.Number):
		return Float
	case value.Equals(types.Bool):
		return Bool
	}
	switch value.Kind() {
	case types.KindList:
		return Arr
	case types.KindMap:
		return Dict
	}
	return Variable
}

func legacySelectedResultAllowed(value types.Type) bool {
	if !schema.PaginateSelectorValueType(value) {
		return false
	}
	if union, okay := value.(types.UnionType); okay {
		for i, left := range union.Members {
			for _, right := range union.Members[i+1:] {
				if left.Equals(right) && !types.SameValueCellLayout(left, right) {
					return false
				}
			}
		}
	}
	return true
}

func legacySelectedJoinType(values ...types.Type) types.Type {
	return schema.PaginateSelectorJoinType(types.NewUnion(values...))
}

func legacySelectedPresentType(value types.Type) types.Type {
	if optional, okay := value.(types.OptionalType); okay {
		return legacySelectedPresentType(optional.Inner)
	}
	return value
}

func legacySelectedKind(value types.Type) string {
	value = legacySelectedPresentType(value)
	switch {
	case value.Equals(types.Text):
		return "text"
	case value.Equals(types.Number):
		return "number"
	case value.Equals(types.Bool):
		return "bool"
	}
	switch value.Kind() {
	case types.KindList:
		return "list"
	case types.KindMap:
		return "map"
	case types.KindJsonNull:
		return "null"
	case types.KindJsonValue:
		return "json"
	}
	return "value"
}

func legacySelectedLiteralType(value any) types.Type {
	switch value := value.(type) {
	case nil:
		return types.JsonNull
	case bool:
		return types.Bool
	case string:
		if checkInlineVarRegex.MatchString(value) {
			return nil
		}
		return types.Text
	case int, int64, float64:
		return types.Number
	case []any:
		var members []types.Type
		for _, element := range value {
			typed := legacySelectedLiteralType(element)
			if typed == nil {
				return nil
			}
			members = append(members, typed)
		}
		if len(members) == 0 {
			return types.NewList(types.JsonValue)
		}
		return types.NewList(types.NewUnion(members...))
	case map[string]any:
		var members []types.Type
		for key, element := range value {
			if checkInlineVarRegex.MatchString(key) {
				return nil
			}
			typed := legacySelectedLiteralType(element)
			if typed == nil {
				return nil
			}
			members = append(members, typed)
		}
		if len(members) == 0 {
			return types.NewMap(types.Text, types.JsonValue)
		}
		return types.NewMap(types.Text, types.NewUnion(members...))
	}
	return nil
}

func legacySelectedResultType(argument actionArgument, environment map[string]varValue) types.Type {
	if info := legacySelectedInfo(argument, environment); info != nil {
		return info.Type
	}
	seen := map[string]bool{}
	for argument.valueType == Variable {
		reference, okay := argument.value.(varValue)
		if !okay || reference.getAs != "" || reference.coerce != "" || reference.descriptor != nil {
			return nil
		}
		name, okay := reference.value.(string)
		definition, found := environment[name]
		if !okay || !found || seen[name] || definition.repeatItem {
			return nil
		}
		seen[name] = true
		if definition.selected != nil {
			return definition.selected.Type
		}
		argument = actionArgument{valueType: definition.valueType, value: definition.value}
		if !definition.constant && (argument.valueType == Arr || argument.valueType == Dict) {
			return nil
		}
	}
	switch argument.valueType {
	case Nil:
		return types.OptionalType{Inner: types.Unknown}
	case String, RawString:
		return types.Text
	case Integer, Float, Expression:
		return types.Number
	case Bool:
		return types.Bool
	case Arr, Dict:
		return legacySelectedLiteralType(argument.value)
	case Action:
		call, okay := argument.value.(action)
		if !okay || call.def == nil {
			return nil
		}
		switch call.def.outputType {
		case String, RawString:
			return types.Text
		case Integer, Float:
			return types.Number
		case Bool:
			return types.Bool
		case Dict:
			return types.NewMap(types.Text, types.AnyContent)
		}
	}
	return nil
}

// Complete literal graphs may be reconstructed without reevaluating an action
// or a mutable source. An authored JSON null is present JsonNull, unlike a
// top-level Legacy none token. Empty literals choose the JSON-value domain;
// that choice creates no element and proves nothing about a native array.
func legacySelectedLiteral(argument actionArgument, environment map[string]varValue) (any, bool) {
	seen := map[string]bool{}
	for argument.valueType == Variable {
		reference, okay := argument.value.(varValue)
		if !okay || reference.getAs != "" || reference.coerce != "" || reference.descriptor != nil {
			return nil, false
		}
		name, okay := reference.value.(string)
		definition, found := environment[name]
		if !okay || !found || !definition.constant || definition.repeatItem || definition.selected != nil || seen[name] {
			return nil, false
		}
		seen[name] = true
		argument = actionArgument{valueType: definition.valueType, value: definition.value}
	}
	if argument.valueType != Arr && argument.valueType != Dict {
		return nil, false
	}
	return argument.value, legacySelectedLiteralType(argument.value) != nil
}

func legacySelectedCellValue(kind string, payload *backend.SemanticValue) backend.SemanticValue {
	presence := "1"
	if kind == "none" {
		presence = "0"
	}
	fields := []backend.DictEntry{
		{Key: "_cherri_value_cell_v1", Value: backend.SemanticValue{Kind: backend.ValString, StrVal: "1"}},
		{Key: "kind", Value: backend.SemanticValue{Kind: backend.ValString, StrVal: kind}},
		{Key: "has_value", Value: backend.SemanticValue{Kind: backend.ValString, StrVal: presence}},
	}
	if payload != nil && kind != "none" && kind != "null" {
		fields = append(fields, backend.DictEntry{Key: "value", Value: *payload})
	}
	return backend.SemanticValue{Kind: backend.ValDict, DictVal: fields}
}

func legacySelectedLiteralValue(value any, target types.Type, inline bool) backend.SemanticValue {
	switch value := value.(type) {
	case nil:
		return legacySelectedCellValue("null", nil)
	case bool:
		return backend.SemanticValue{Kind: backend.ValBool, BoolVal: value}
	case string:
		return backend.SemanticValue{Kind: backend.ValString, StrVal: value}
	case int:
		return backend.SemanticValue{Kind: backend.ValInt, IntVal: int64(value)}
	case int64:
		return backend.SemanticValue{Kind: backend.ValInt, IntVal: value}
	case float64:
		return backend.SemanticValue{Kind: backend.ValFloat, FloatVal: value}
	case []any:
		list, okay := target.(types.ListType)
		if !okay {
			panic("selected literal List lost its source type")
		}
		cells := types.TaggedListElements(list) && (!inline || types.InlineDataNeedsCells(list))
		items := make([]backend.SemanticValue, 0, len(value))
		for _, item := range value {
			actual := legacySelectedLiteralType(item)
			payload := legacySelectedLiteralValue(item, actual, inline && !cells)
			if cells && actual.Kind() != types.KindJsonNull {
				payload = legacySelectedCellValue(legacySelectedKind(actual), &payload)
			}
			items = append(items, payload)
		}
		return backend.SemanticValue{Kind: backend.ValList, ListVal: items}
	case map[string]any:
		dictionary, okay := target.(types.MapType)
		if !okay {
			panic("selected literal Dictionary lost its source type")
		}
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		entries := make([]backend.DictEntry, 0, len(keys))
		for _, key := range keys {
			actual := legacySelectedLiteralType(value[key])
			payload := legacySelectedLiteralValue(value[key], actual, !types.TaggedMapValues(dictionary))
			if types.TaggedMapValues(dictionary) && actual.Kind() != types.KindJsonNull {
				payload = legacySelectedCellValue(legacySelectedKind(actual), &payload)
			}
			entries = append(entries, backend.DictEntry{Key: key, Value: payload})
		}
		return backend.SemanticValue{Kind: backend.ValDict, DictVal: entries}
	}
	panic("unproved selected literal")
}

func legacySelectedEmitDictionary(value backend.SemanticValue, reference *WFActionReference) WFTextTokenAttachment {
	name := "SelectedValue"
	id := strings.ToUpper(nextGeneratedUUID("paginate-selector-cell"))
	if reference != nil {
		if reference.UUID != "" {
			id = reference.UUID
		}
		if reference.CustomOutputName != "" {
			name = reference.CustomOutputName
		}
	}
	addStdAction("dictionary", map[string]any{"WFItems": encodeTypedLiteralParam(value), "UUID": id, "CustomOutputName": name})
	return debugOutputRefNamed(id, name)
}

func legacySelectedRawValue(argument actionArgument) WFTextTokenAttachment {
	if argument.valueType == Variable {
		value, okay := variableValue(argument.value.(varValue)).(WFTextTokenAttachment)
		if !okay {
			exit("E_PAGINATE_SELECTOR_REFERENCE: missing original attachment")
		}
		if value.Value.Type != "ActionOutput" {
			id := strings.ToUpper(nextGeneratedUUID("paginate-selector-snapshot"))
			addStdAction("getvariable", map[string]any{"WFVariable": value, "UUID": id})
			return debugOutputRefNamed(id, "")
		}
		return value
	}
	name := "__cherri_selected_" + strings.ReplaceAll(nextGeneratedUUID("paginate-selector-value"), "-", "")
	id := createUUIDReference(name)
	if argument.valueType == Action {
		value := argument.value
		makeVariableValue(&WFActionReference{UUID: id, CustomOutputName: name}, Action, &value)
		return debugOutputRefNamed(id, name)
	}
	value := argument.value
	makeVariableValue(&WFActionReference{UUID: id, CustomOutputName: name}, argument.valueType, &value)
	return debugOutputRefNamed(id, name)
}

func legacySelectedReferenceValue(value WFTextTokenAttachment, logical types.Type, elementCell bool) backend.SemanticValue {
	if !elementCell && legacySelectedKind(logical) == "bool" {
		value = legacySelectedBooleanNumber(value)
	}
	ref := backend.SemanticValue{Kind: backend.ValReference, Ref: &backend.Reference{
		Kind: backend.RefActionResult, ProducerID: value.Value.OutputUUID, ProducerName: value.Value.OutputName,
	}}
	kind := legacySelectedKind(logical)
	if elementCell || kind == "map" || kind == "null" || kind == "json" {
		ref.ReferenceFieldKind = backend.ReferenceFieldDictionary
	} else if kind == "number" || kind == "bool" {
		ref.ReferenceFieldKind = backend.ReferenceFieldNumber
	}
	return ref
}

// Match the existing shared value-cell Bool carrier: native Boolean and
// Number 0/1 satisfy the same numeric predicate, then a real Number producer
// supplies the Dictionary Number field. Presence never depends on that value.
func legacySelectedBooleanNumber(value WFTextTokenAttachment) WFTextTokenAttachment {
	zero := strings.ToUpper(nextGeneratedUUID("paginate-selector-bool"))
	one := strings.ToUpper(nextGeneratedUUID("paginate-selector-bool"))
	oneResult := strings.ToUpper(nextGeneratedUUID("paginate-selector-bool"))
	result := strings.ToUpper(nextGeneratedUUID("paginate-selector-bool"))
	input := map[string]any{"Type": "Variable", "Variable": value}
	addStdAction("conditional", backend.BuildIfStartTyped(zero, input, 4, float64(0), nil, backend.OperandNumber, true))
	addStdAction("number", map[string]any{"WFNumberActionNumber": 0})
	addStdAction("conditional", backend.BuildIfElse(zero))
	addStdAction("conditional", backend.BuildIfStartTyped(one, input, 4, float64(1), nil, backend.OperandNumber, true))
	addStdAction("number", map[string]any{"WFNumberActionNumber": 1})
	addStdAction("conditional", backend.BuildIfElse(one))
	addStdAction("getvariable", map[string]any{"WFVariable": value})
	addStdAction("conditional", backend.BuildIfEnd(one, oneResult))
	addStdAction("conditional", backend.BuildIfEnd(zero, result))
	return debugOutputRefNamed(result, "")
}

// Native List outputs can be empty or collapse to one content item. Encode an
// explicit Array field in those two cases and the complete captured List for
// larger values, using the same typed native Dictionary encoder as V2.
func legacySelectedDynamicListCell(source WFTextTokenAttachment, logical types.ListType) WFTextTokenAttachment {
	b := &paginateExpansion{prefix: "__cherri_selected_list_" + strings.ReplaceAll(nextGeneratedUUID("paginate-selector-list"), "-", "")}
	snapshot := b.produce("getvariable", map[string]any{"WFVariable": source})
	count := b.count(snapshot, "Items")
	// Helpers in this local builder are forwarded at each boundary before
	// the canonical typed cell is emitted, preserving exact action order.
	flush := func() {
		for _, item := range b.actions {
			addStdAction(strings.TrimPrefix(item.WFWorkflowActionIdentifier, "is.workflow.actions."), item.WFWorkflowActionParameters)
		}
		b.actions = nil
	}
	empty := b.begin(count, 4, 0, backend.OperandNumber)
	flush()
	zero := backend.SemanticValue{Kind: backend.ValList, ListVal: []backend.SemanticValue{}}
	legacySelectedEmitDictionary(legacySelectedCellValue("list", &zero), nil)
	b.otherwise(empty)
	single := b.begin(count, 4, 1, backend.OperandNumber)
	item := b.produce("getitemfromlist", map[string]any{"WFInput": snapshot, "WFItemSpecifier": "Item At Index", "WFItemIndex": 1})
	flush()
	itemValue := legacySelectedReferenceValue(item, logical.Element, types.TaggedListElements(logical))
	one := backend.SemanticValue{Kind: backend.ValList, ListVal: []backend.SemanticValue{itemValue}}
	legacySelectedEmitDictionary(legacySelectedCellValue("list", &one), nil)
	b.otherwise(single)
	flush()
	all := legacySelectedReferenceValue(snapshot, logical, false)
	all.ReferenceFieldKind = backend.ReferenceFieldList
	legacySelectedEmitDictionary(legacySelectedCellValue("list", &all), nil)
	singleID := strings.ToUpper(nextGeneratedUUID("paginate-selector-list"))
	addStdAction("conditional", backend.BuildIfEnd(single, singleID))
	result := strings.ToUpper(nextGeneratedUUID("paginate-selector-list"))
	addStdAction("conditional", backend.BuildIfEnd(empty, result))
	return debugOutputRefNamed(result, "SelectedValue")
}

func legacySelectedEncode(argument actionArgument, logical types.Type) WFTextTokenAttachment {
	if info := legacySelectedInfo(argument, variables); info != nil && info.Cell {
		return legacySelectedRawValue(argument)
	}
	if argument.valueType == Nil {
		return legacySelectedEmitDictionary(legacySelectedCellValue("none", nil), nil)
	}
	if value, okay := legacySelectedLiteral(argument, variables); okay {
		payload := legacySelectedLiteralValue(value, logical, false)
		return legacySelectedEmitDictionary(legacySelectedCellValue(legacySelectedKind(logical), &payload), nil)
	}
	value := legacySelectedRawValue(argument)
	if list, okay := legacySelectedPresentType(logical).(types.ListType); okay {
		return legacySelectedDynamicListCell(value, list)
	}
	if types.MayBeAbsent(logical) || legacySelectedKind(logical) == "value" {
		exit("E_PAGINATE_SELECTOR_PRESENCE: a nullable or mixed native result requires its original selected cell")
	}
	payload := legacySelectedReferenceValue(value, logical, false)
	return legacySelectedEmitDictionary(legacySelectedCellValue(legacySelectedKind(logical), &payload), nil)
}

func legacySelectedAlias(value WFTextTokenAttachment, reference *WFActionReference) {
	addStdAction("getvariable", attachReferenceToParams(map[string]any{"WFVariable": value}, reference))
}

func emitLegacySelectedOperation(operation *legacySelectedOperation, reference *WFActionReference) {
	if operation == nil || operation.Output == nil || operation.Output.Owner == nil {
		exit("E_PAGINATE_SELECTOR_SOURCE: operation has no original selector")
	}
	if operation.Kind == "encode" {
		legacySelectedAlias(legacySelectedEncode(operation.Source, legacySelectedResultType(operation.Source, variables)), reference)
		return
	}
	source := legacySelectedRawValue(operation.Source)
	if operation.Kind == "presence" {
		addStdAction("getvalueforkey", attachReferenceToParams(map[string]any{"WFInput": source, "WFDictionaryKey": "has_value", "WFGetDictionaryValueType": "Value"}, reference))
		return
	}
	if operation.Kind == "read" {
		presenceID := strings.ToUpper(nextGeneratedUUID("paginate-selector-presence"))
		addStdAction("getvalueforkey", map[string]any{"WFInput": source, "WFDictionaryKey": "has_value", "WFGetDictionaryValueType": "Value", "UUID": presenceID})
		group := strings.ToUpper(nextGeneratedUUID("paginate-selector-read"))
		addStdAction("conditional", backend.BuildIfStartTyped(group, map[string]any{"Type": "Variable", "Variable": debugOutputRefNamed(presenceID, "")}, 4, "1", nil, backend.OperandString, true))
		kind := legacySelectedKind(operation.Output.Type)
		if kind == "null" || kind == "json" {
			addStdAction("getvariable", map[string]any{"WFVariable": source})
		} else {
			addStdAction("getvalueforkey", map[string]any{"WFInput": source, "WFDictionaryKey": "value", "WFGetDictionaryValueType": "Value"})
		}
		addStdAction("conditional", backend.BuildIfElse(group))
		addStdAction("nothing", map[string]any{})
		id := strings.ToUpper(nextGeneratedUUID("paginate-selector-read"))
		if reference != nil && reference.UUID != "" {
			id = reference.UUID
		}
		params := backend.BuildIfEnd(group, id)
		if reference != nil && reference.CustomOutputName != "" {
			params["CustomOutputName"] = reference.CustomOutputName
		}
		addStdAction("conditional", params)
		return
	}
	if operation.Kind == "repeat" || operation.Kind == "sequence" {
		legacySelectedAlias(source, reference)
		return
	}
	if info := legacySelectedInfo(operation.Source, variables); info != nil && info.Cell {
		read := legacySelectedRead(operation.Source, info)
		source = legacySelectedRawValue(actionArgument{valueType: Action, value: read})
	}
	params := map[string]any{"WFInput": source}
	switch operation.Kind {
	case "item":
		params["WFItemSpecifier"] = "Item At Index"
		// Admission has already checked the canonical Number parameter. Selected
		// operations bypass setCurrentAction, so encode from that known type
		// rather than an unrelated ambient action definition.
		params["WFItemIndex"] = paramValue(operation.Arguments[0], Integer)
	case "range":
		params["WFItemSpecifier"] = "Items in Range"
		params["WFItemRangeStart"], params["WFItemRangeEnd"] = paramValue(operation.Arguments[0], Integer), paramValue(operation.Arguments[1], Integer)
	default:
		exit("E_PAGINATE_SELECTOR_SOURCE: unknown selected operation")
	}
	addStdAction("getitemfromlist", attachReferenceToParams(params, reference))
}

func legacySelectedRead(argument actionArgument, info *legacySelectedValue) action {
	output := &legacySelectedValue{Type: info.Type, Owner: info.Owner}
	return action{ident: "__selected_read", def: &actionDefinition{outputType: legacySelectedTokenType(info.Type)},
		selected: &legacySelectedOperation{Kind: "read", Source: argument, Output: output}}
}

func legacySelectedCanonicalConsumer(name string, definition *actionDefinition) bool {
	contract, found := schema.DefaultRegistry().LookupAction(name)
	if !found || definition == nil || definition != actions[name] || definition.overrideIdentifier != "" || definition.appIdentifier != "" || definition.makeParams != nil || definition.check != nil {
		return false
	}
	expected := map[string]string{"count": "count", "getListItem": "getitemfromlist", "getListItems": "getitemfromlist"}[name]
	return expected != "" && definition.identifier == expected && contract.AppleIdentifier == "is.workflow.actions."+expected && !contract.CompilerConstruct
}

// Admission occurs on the original arguments before ordinary native binding.
// Only canonical Items Count, one-based Item and Range consume the outer cell
// sequence. Other actions receive an explicitly decoded scalar/Dictionary or
// fail closed; they never see private cell keys as user content.
func prepareLegacySelectedCall(name string, arguments []actionArgument) ([]actionArgument, *legacySelectedOperation) {
	if len(arguments) > 0 && legacySelectedCanonicalConsumer(name, actions[name]) {
		info := legacySelectedInfo(arguments[0], variables)
		if info != nil {
			list, listValue := legacySelectedPresentType(info.Type).(types.ListType)
			if listValue && types.TaggedListElements(list) {
				switch name {
				case "getListItem", "getListItems":
					need := 2
					if name == "getListItems" {
						need = 3
					}
					if len(arguments) != need {
						parserError("E_PAGINATE_SELECTOR_INDEX: complete original index/range arguments required")
					}
					for index := 1; index < len(arguments); index++ {
						if value := legacySelectedInfo(arguments[index], variables); value != nil && value.Cell {
							if !value.Type.Equals(types.Number) {
								parserError("E_PAGINATE_SELECTOR_INDEX: a selected index must be a present Number")
							}
							arguments[index] = materializeLegacyActionArgument(actionArgument{valueType: Action, value: legacySelectedRead(arguments[index], value)})
						}
					}
					kind := "item"
					output := &legacySelectedValue{Type: list.Element, Cell: true, Owner: info.Owner}
					if name == "getListItems" {
						kind = "range"
						output = &legacySelectedValue{Type: list, Owner: info.Owner}
					}
					return arguments, &legacySelectedOperation{Kind: kind, Source: arguments[0], Arguments: arguments[1:], Output: output}
				case "count":
					if len(arguments) > 2 || len(arguments) == 2 && arguments[1].valueType != Nil && arguments[1].value != "Items" {
						parserError("E_PAGINATE_SELECTOR_COUNT: only the original Items count consumes a cell sequence")
					}
					if info.Cell {
						arguments[0] = materializeLegacyActionArgument(actionArgument{valueType: Action, value: legacySelectedRead(arguments[0], info)})
					}
					return arguments, nil
				}
			}
		}
	}
	for i, argument := range arguments {
		if info := legacySelectedInfo(argument, variables); info != nil {
			if types.PrivateValueTransport(info.Type) {
				parserError("E_PAGINATE_SELECTOR_ESCAPE: a private selected container requires a typed count/index/iteration or an explicit external codec")
			}
			if info.Cell {
				arguments[i] = materializeLegacyActionArgument(actionArgument{valueType: Action, value: legacySelectedRead(argument, info)})
			}
		}
	}
	return arguments, nil
}

func legacySelectorInputType(arguments []actionArgument) types.Type {
	kind := "dictionary"
	if len(arguments) > 9 && arguments[9].valueType != Nil {
		if arguments[9].valueType != String && arguments[9].valueType != RawString {
			parserError("E_PAGINATE_ITEM_TYPE: literal itemType required")
		}
		var okay bool
		kind, okay = arguments[9].value.(string)
		if !okay {
			parserError("E_PAGINATE_ITEM_TYPE: literal itemType required")
		}
	}
	switch kind {
	case "dictionary":
		return types.NewMap(types.Text, types.AnyContent)
	case "text":
		return types.Text
	case "number":
		return types.Number
	case "bool":
		return types.Bool
	default:
		parserError("E_PAGINATE_ITEM_TYPE: dictionary, text, number or bool required")
	}
	return types.Unknown
}

func legacySelectedBinding(name string, operation tokenType, argument actionArgument, environment map[string]varValue) *legacySelectedValue {
	info := legacySelectedInfo(argument, environment)
	previous, exists := environment[name]
	if operation != Variable && (info != nil || previous.selected != nil) {
		parserError("E_PAGINATE_SELECTOR_ASSIGNMENT: modifying a selected cell sequence requires an explicit typed operation")
	}
	if exists && previous.selected != nil {
		if info == nil || previous.selected.Cell != info.Cell || !previous.selected.Type.Equals(info.Type) || !types.SameValueCellLayout(previous.selected.Type, info.Type) {
			parserError("E_PAGINATE_SELECTOR_ASSIGNMENT: assignment cannot change the original binding's presence or recursive cell layout")
		}
		return previous.selected
	}
	if exists && info != nil && !previous.constant {
		parserError("E_PAGINATE_SELECTOR_ASSIGNMENT: an existing native slot cannot silently become a selected-cell slot")
	}
	return info
}

func legacySelectedAssignmentArgument(name string, operation tokenType, argument actionArgument, environment map[string]varValue) actionArgument {
	previous, exists := environment[name]
	if !exists || previous.selected == nil || !previous.selected.Cell || operation != Variable {
		return argument
	}
	if info := legacySelectedInfo(argument, environment); info != nil && info.Cell {
		return argument
	}
	actual := legacySelectedResultType(argument, environment)
	if !legacySelectedResultAllowed(actual) || !actual.AssignableTo(previous.selected.Type) {
		parserError("E_PAGINATE_SELECTOR_ASSIGNMENT: the new value must satisfy the original cell's logical type")
	}
	if actual.Equals(previous.selected.Type) && !types.SameValueCellLayout(actual, previous.selected.Type) {
		parserError("E_PAGINATE_SELECTOR_ASSIGNMENT: assignment cannot change a selected container's stored layout")
	}
	return actionArgument{valueType: Action, value: action{ident: "__selected_assignment", def: &actionDefinition{outputType: Dict},
		selected: &legacySelectedOperation{Kind: "encode", Source: argument, Output: previous.selected}}}
}

func legacySelectedLoop(iterable actionArgument, nativeName string) (actionArgument, *action, *legacySelectedValue) {
	info := legacySelectedInfo(iterable, variables)
	if info == nil {
		return iterable, nil, nil
	}
	list, okay := legacySelectedPresentType(info.Type).(types.ListType)
	if !okay || !types.TaggedListElements(list) {
		return iterable, nil, nil
	}
	if info.Cell {
		iterable = materializeLegacyActionArgument(actionArgument{valueType: Action, value: legacySelectedRead(iterable, info)})
	}
	output := &legacySelectedValue{Type: list.Element, Cell: true, Owner: info.Owner}
	item := action{ident: "__selected_repeat", def: &actionDefinition{outputType: legacySelectedTokenType(list.Element)},
		selected: &legacySelectedOperation{Kind: "repeat", Output: output,
			Source: actionArgument{valueType: Variable, value: varValue{variableType: "Variable", valueType: Variable, value: nativeName}}}}
	return iterable, &item, output
}

func normalizeLegacySelectedCondition(conditional condition) condition {
	if len(conditional.arguments) == 0 {
		return conditional
	}
	left := conditional.arguments[0]
	info := legacySelectedInfo(left, variables)
	if info != nil && info.Cell {
		none := len(conditional.arguments) == 2 && conditional.arguments[1].valueType == Nil
		unary := len(conditional.arguments) == 1 && (conditional.condition == conditions[Any] || conditional.condition == conditions[Empty])
		if none || unary {
			if none && conditional.condition != conditions[Is] && conditional.condition != conditions[Not] {
				parserError("E_PAGINATE_SELECTOR_PRESENCE: None permits only equality or inequality")
			}
			expected := "0"
			if unary {
				if conditional.condition == conditions[Any] {
					expected = "1"
				}
				conditional.condition = conditions[Is]
			}
			op := action{ident: "__selected_presence", def: &actionDefinition{outputType: String},
				selected: &legacySelectedOperation{Kind: "presence", Source: left, Output: &legacySelectedValue{Type: types.Text, Owner: info.Owner}}}
			conditional.arguments = []actionArgument{materializeLegacyActionArgument(actionArgument{valueType: Action, value: op}), {valueType: RawString, value: expected}}
			return conditional
		}
		if types.PrivateValueTransport(info.Type) {
			parserError("E_PAGINATE_SELECTOR_CONDITION: a recursive selected value requires a typed consumer")
		}
		conditional.arguments[0] = materializeLegacyActionArgument(actionArgument{valueType: Action, value: legacySelectedRead(left, info)})
	}
	for i := 1; i < len(conditional.arguments); i++ {
		argument := conditional.arguments[i]
		if info := legacySelectedInfo(argument, variables); info != nil && info.Cell {
			if types.PrivateValueTransport(info.Type) {
				parserError("E_PAGINATE_SELECTOR_CONDITION: a recursive selected comparison requires an explicit codec")
			}
			conditional.arguments[i] = materializeLegacyActionArgument(actionArgument{valueType: Action, value: legacySelectedRead(argument, info)})
		}
	}
	return conditional
}

func legacySelectedNumber(value any) (float64, bool) {
	var result float64
	switch value := value.(type) {
	case float64:
		result = value
	case int:
		result = float64(value)
	case int64:
		result = float64(value)
	case string:
		var err error
		result, err = strconv.ParseFloat(value, 64)
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return result, !math.IsNaN(result) && !math.IsInf(result, 0)
}

func emitLegacyPaginateSelector(block *legacyScopedBlock, reference *WFActionReference) {
	if !block.selector || block.selectorType == nil || block.pageTarget == "" {
		exit("E_PAGINATE_SELECTOR_SOURCE: incomplete original selector")
	}
	previousTokens, previousAction := tokens, currentAction
	defer func() { tokens, currentAction = previousTokens, previousAction }()
	setCurrentAction("paginateSelect", actions["paginateSelect"])
	currentAction.arguments = block.paginateArguments
	params := getActionParameters(block.paginateArguments)
	callback := backend.ScopedPageCallback{InputName: block.pageTarget, RepeatDepth: block.selectorDepth,
		EmitAction: func(identifier string, parameters map[string]any) error {
			if !strings.HasPrefix(identifier, "is.workflow.actions.") {
				return fmt.Errorf("E_PAGINATE_NATIVE_ACTION: invalid helper")
			}
			addStdAction(strings.TrimPrefix(identifier, "is.workflow.actions."), parameters)
			return nil
		},
		Select: func(item backend.Reference) (backend.Reference, error) {
			if item.Kind != backend.RefActionResult || item.ProducerID == "" || item.ProducerName != block.pageTarget {
				return backend.Reference{}, fmt.Errorf("E_PAGINATE_SELECTOR_INPUT: original captured item required")
			}
			if uuids == nil {
				uuids = map[string]string{}
			}
			old, existed := uuids[block.pageTarget]
			uuids[block.pageTarget] = item.ProducerID
			defer func() {
				if existed {
					uuids[block.pageTarget] = old
				} else {
					delete(uuids, block.pageTarget)
				}
			}()
			for _, step := range block.steps {
				withLegacyScopedEnvironment(step, func() { tokens = step.tokens; generateActions() })
			}
			var cell WFTextTokenAttachment
			withLegacyScopedEnvironment(block.resultStep, func() { cell = legacySelectedEncode(block.result, block.selectorType) })
			return backend.Reference{Kind: backend.RefActionResult, ProducerID: cell.Value.OutputUUID, ProducerName: cell.Value.OutputName}, nil
		},
	}
	var id, name string
	if reference != nil {
		id, name = reference.UUID, reference.CustomOutputName
	}
	if _, err := buildScopedPaginateMacroActions(params, id, name, &callback); err != nil {
		exit(err.Error())
	}
	if id == "" {
		// A new statement-only selector retains its effects but cannot leak
		// private cell dictionaries as Legacy's incidental workflow output.
		addStdAction("nothing", map[string]any{})
	}
}
