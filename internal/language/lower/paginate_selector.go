package lower

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/ir"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func (l *Lowerer) paginateSelectorConsumer(call *syntax.CallExpr) (string, map[string]syntax.Expression, types.ListType, bool) {
	if call == nil {
		return "", nil, types.ListType{}, false
	}
	name, okay := call.Callee.(*syntax.IdentExpr)
	if !okay || l.functions[name.Name] != nil || l.actions[name.Name] != nil {
		return "", nil, types.ListType{}, false
	}
	if _, shadowed := l.bindings[name.Name]; shadowed {
		return "", nil, types.ListType{}, false
	}
	action, found := l.registry.LookupAction(name.Name)
	if !found {
		return "", nil, types.ListType{}, false
	}
	kind, inputs, accepted := schema.PaginateSelectorListConsumer(call, action)
	if !accepted {
		return "", nil, types.ListType{}, false
	}
	list, typed := l.transportType(inputs["WFInput"]).(types.ListType)
	return kind, inputs, list, typed && list.ExplicitValueCells()
}

func (l *Lowerer) paginateSelectorOwnsResult(call *syntax.CallExpr) bool {
	if call == nil || l.actions["paginateSelect"] != nil || l.functions["paginateSelect"] != nil {
		return false
	}
	action, found := l.registry.LookupAction("paginateSelect")
	return found && schema.PaginateSelectorBody(call, action) != nil
}

func (l *Lowerer) lowerPaginateSelector(call *syntax.CallExpr) (any, error) {
	action, found := l.registry.LookupAction("paginateSelect")
	body := schema.PaginateSelectorBody(call, action)
	if !found || body == nil || l.functions["paginateSelect"] != nil {
		return nil, fmt.Errorf("E_PAGINATE_SELECTOR_CONTRACT: original selector call, parameter and body required")
	}
	if _, shadowed := l.bindings["paginateSelect"]; shadowed {
		return nil, fmt.Errorf("E_PAGINATE_SELECTOR_CONTRACT: a lexical binding cannot acquire selector semantics")
	}
	result, okay := l.exprTypes[call].(types.ListType)
	if !okay || !result.ExplicitValueCells() || !schema.PaginateSelectorValueType(result.Element) {
		return nil, fmt.Errorf("E_PAGINATE_SELECTOR_RESULT: source-owned List<T> layout and a supported item result are required")
	}
	input, err := schema.PaginateSelectorNativeInput(call)
	if err != nil {
		return nil, err
	}
	derived := schema.PaginateSelectorInputContract(call, action, input)
	bindings, bindingError := schema.BindScopedBlockParameters(call, derived, func(annotation syntax.TypeAnnotation) types.Type {
		return l.typeAnnotations[annotation]
	})
	if bindingError != nil {
		return nil, bindingError
	}
	if err := validateScopedBlockSyntax(body); err != nil {
		return nil, err
	}
	resultExpr := syntax.BlockResultExpression(body)
	if resultExpr == nil || !syntax.MayCompleteNormally(body) {
		return nil, fmt.Errorf("E_PAGINATE_SELECTOR_RESULT: each selected item requires a normal final value")
	}
	if l.loopResultLocalPlan != nil && !l.loopResultLocalPlan.ItemSelectorSourceMatches(call) {
		return nil, fmt.Errorf("E_TARGET_VALUE_SHAPE: selector loop cells require their actual call, parameter and body identities")
	}
	prefix := "__cherri_selector_" + strings.ReplaceAll(l.GenerateUUID(), "-", "")
	parameter := bindings[0].Declaration
	callback := backend.ScopedPageCallback{
		InputName: prefix + "_selector_input", RepeatDepth: len(l.loops),
		EmitAction: func(identifier string, parameters map[string]any) error {
			id, _ := parameters["UUID"].(string)
			name, _ := parameters["CustomOutputName"].(string)
			nodeID := id
			if nodeID == "" {
				nodeID = l.GenerateUUID()
			}
			l.emitAction(&ir.NativeActionNode{NodeID: nodeID, AppleIdentifier: identifier,
				OutputUUID: id, OutputName: name, Parameters: parameters,
				ExactRawParameters: true, HasExactRawParameters: true})
			return l.emitErr
		},
		Select: func(item backend.Reference) (backend.Reference, error) {
			if item.Kind != backend.RefActionResult || item.ProducerID == "" || item.ProducerName != prefix+"_selector_input" {
				return backend.Reference{}, fmt.Errorf("E_PAGINATE_SELECTOR_INPUT: the captured validated item is required")
			}
			restore, err := l.beginScopedBlockScope(body, prefix)
			if err != nil {
				return backend.Reference{}, err
			}
			defer restore()
			old, existed := l.bindings[parameter.Name]
			l.rememberLexicalBinding(parameter.Name, old, existed)
			delete(l.provenanceSymbols, parameter.Name)
			l.bindings[parameter.Name] = BindingRef{ExplicitNative: true, OutputUUID: item.ProducerID,
				OutputName: item.ProducerName, Type: input}
			previousName, previousStatement := l.currentBindingName, l.inExprStmt
			l.currentBindingName, l.inExprStmt = "", false
			// The shared emitter has the original page Repeat and selected-item
			// Repeat open here. Nested authored loops retain their real depth.
			outer := l.loops
			l.loops = outer.Enter(syntax.SelectorLoop)
			defer func() { l.currentBindingName, l.inExprStmt = previousName, previousStatement; l.loops = outer }()
			for _, statement := range body.Statements[:len(body.Statements)-1] {
				if err := l.lowerStatement(statement); err != nil {
					return backend.Reference{}, err
				}
			}
			cell, err := l.lowerPaginateSelectorCell(resultExpr, result.Element)
			if err != nil {
				return backend.Reference{}, err
			}
			if cell == nil || cell.OutputUUID == "" {
				return backend.Reference{}, fmt.Errorf("E_PAGINATE_SELECTOR_CELL: missing result cell")
			}
			return backend.Reference{Kind: backend.RefActionResult, ProducerID: cell.OutputUUID, ProducerName: cell.OutputName}, nil
		},
	}
	return l.lowerCallArguments(call, &callback)
}

// A mixed/Optional control chooses its kind and presence on the original
// branch, before a native If/Menu result could discard an empty value or its
// type. The ordinary condition/menu lowering and each authored leaf are used
// once; no rendered source, cloned AST, truthiness test or re-evaluation occurs.
func (l *Lowerer) lowerPaginateSelectorCell(expr syntax.Expression, expected types.Type) (*ir.AttachmentToken, error) {
	switch control := expr.(type) {
	case *syntax.IfStmt, *syntax.MenuStmt:
		leaves := map[*syntax.YieldStmt]bool{}
		if err := collectOptionalJoinYields(expr, leaves); err != nil {
			return nil, err
		}
		if len(leaves) == 0 {
			return nil, fmt.Errorf("E_PAGINATE_SELECTOR_RESULT: control has no normal selected value")
		}
		previous := l.selectorCellYields
		l.selectorCellYields = make(map[*syntax.YieldStmt]types.Type, len(previous)+len(leaves))
		for leaf, target := range previous {
			l.selectorCellYields[leaf] = target
		}
		for leaf := range leaves {
			l.selectorCellYields[leaf] = expected
		}
		defer func() { l.selectorCellYields = previous }()
		switch node := control.(type) {
		case *syntax.IfStmt:
			return l.lowerIfWithOutput(node, true)
		case *syntax.MenuStmt:
			return l.lowerMenuWithOutput(node, true)
		}
	}
	if literal, okay := expr.(*syntax.LiteralExpr); okay && literal.Type == syntax.TokenNone {
		return l.emitValueCell("none", nil, "0"), nil
	}
	target, err := taggedPayloadTarget(expected, l.transportType(expr))
	if err != nil {
		return nil, err
	}
	if _, mixed := presentType(l.transportType(expr)).(types.UnionType); mixed && !types.ContainsJSONValue(l.transportType(expr)) {
		return nil, fmt.Errorf("E_PAGINATE_SELECTOR_RESULT: an already merged mixed native value has no source-owned member tag; select each original branch directly")
	}
	value, err := l.lowerTypedRuntimeValue(expr, target)
	if err != nil {
		return nil, err
	}
	if list, okay := presentType(target).(types.ListType); okay {
		return l.finishTypedListCell(expr, value, list)
	}
	return l.finishValueCell(expr, value)
}
