package schema

import (
	"fmt"
	"reflect"

	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func PaginateSelectorNativeInput(call *syntax.CallExpr) (types.Type, error) {
	kind := "dictionary"
	arguments, okay := bindSelectorArguments(call, compilerMacroSchemas["paginateSelect"])
	if !okay {
		return nil, fmt.Errorf("E_PAGINATE_ITEM_TYPE: complete original argument binding required")
	}
	if argument := arguments["WFPaginateItemType"]; argument != nil {
		literal, okay := argument.(*syntax.LiteralExpr)
		if !okay {
			return nil, fmt.Errorf("E_PAGINATE_ITEM_TYPE: itemType must be literal")
		}
		if literal.Type != syntax.TokenNone && literal.Type != syntax.TokenString && literal.Type != syntax.TokenRawString {
			return nil, fmt.Errorf("E_PAGINATE_ITEM_TYPE: itemType must be literal Text")
		}
		if literal.Type != syntax.TokenNone {
			kind = literal.Value
		}
	}
	options := PaginateOptions{ItemType: "dictionary"}
	if err := resolvePaginateItemOptions(&options, map[string]any{"WFPaginateItemType": kind}); err != nil {
		return nil, err
	}
	return options.ResultType().(types.ListType).Element, nil
}

// These finite non-variadic contracts reuse the original parameter IDs and
// declaration order. No AST is copied or reordered. Both positional and named
// arguments bind the same slot; duplicates and omissions cannot change which
// authored expression supplies the input or a native index.
func bindSelectorArguments(call *syntax.CallExpr, action *ActionSchema) (map[string]syntax.Expression, bool) {
	if call == nil || action == nil {
		return nil, false
	}
	bound := map[int]bool{}
	values := map[string]syntax.Expression{}
	if call.PrimaryArg != nil {
		primary, found := action.PrimaryParameter()
		if !found {
			return nil, false
		}
		for index := range action.Parameters {
			if &action.Parameters[index] == primary {
				bound[index] = true
			}
		}
		values[primary.WireKey] = call.PrimaryArg
	}
	for _, argument := range call.NamedArgs {
		index := -1
		for candidate, parameter := range action.Parameters {
			if argument.Label == "" && !bound[candidate] || argument.Label != "" && (parameter.ID == argument.Label || parameter.Label == argument.Label) {
				index = candidate
				break
			}
		}
		if index < 0 || bound[index] || argument.Value == nil || action.Parameters[index].Variadic {
			return nil, false
		}
		bound[index] = true
		values[action.Parameters[index].WireKey] = argument.Value
	}
	for index, parameter := range action.Parameters {
		if parameter.Variadic || !parameter.Optional && !bound[index] {
			return nil, false
		}
	}
	return values, true
}

// Only the existing canonical one-based native Item/Range calls can consume
// the private outer sequence. Their original argument evaluation, bounds/error
// behavior and action fields remain owned by the ordinary binder and emitter.
// Selection adds the known logical result type and decodes one returned cell;
// it grants no permission to a copied/overridden action or native raw call.
func PaginateSelectorListConsumer(call *syntax.CallExpr, action *ActionSchema) (string, map[string]syntax.Expression, bool) {
	if call == nil || call.Block != nil || action == nil {
		return "", nil, false
	}
	name, okay := call.Callee.(*syntax.IdentExpr)
	if !okay || name.Name != "getListItem" && name.Name != "getListItems" {
		return "", nil, false
	}
	canonical, found := DefaultRegistry().LookupAction(name.Name)
	if !found || !reflect.DeepEqual(action, canonical) || action.CompilerConstruct || action.ScopedBlock ||
		action.AppleIdentifier != "is.workflow.actions.getitemfromlist" || action.PrimaryParameterID != "list" || action.AppIntent != nil {
		return "", nil, false
	}
	kind, specifier, length := "item", "Item At Index", 2
	if name.Name == "getListItems" {
		kind, specifier, length = "range", "Items in Range", 3
	}
	if len(action.Parameters) != length || len(action.StaticParameters) != 1 || action.StaticParameters["WFItemSpecifier"] != specifier {
		return "", nil, false
	}
	values, bound := bindSelectorArguments(call, action)
	return kind, values, bound && values["WFInput"] != nil
}

// Registration is called after the original paginator has been constructed;
// it does not depend on cross-file init ordering or mutate the old descriptor.
func registerPaginateSelectorSchema(original *ActionSchema) {
	selector := *original
	selector.ID, selector.CallableName = "paginateSelect", "paginateSelect"
	selector.ScopedBlockOptional = false
	selector.BlockSignature = &ScopedBlockSignature{
		Inputs:     append([]ScopedBlockInput(nil), original.BlockSignature.Inputs...),
		Invocation: "once-per-selected-item", Result: "typed-value",
	}
	selector.OutputType = types.NewCellList(types.Unknown)
	selector.OutputTypeName = selector.OutputType.String()
	selector.Docs.Title = "Paginate With a Typed Item Selector"
	selector.Docs.Description = "Legacy and V2 scoped block with one immutable validated item parameter and a required { item in ... yield value } selector. Reuse the original bounded GET traversal, input guards and four traversal modes; either zero cap emits no GET and evaluates no selector. Each admitted item evaluates the selector exactly once and retains one logical result, including None, false, zero, empty Text and nested empty Lists. The result is List<T>, with T inferred from the authored selector; compiler-owned value cells preserve presence and recursive layout without changing logical element types. Authored nested loops retain their effects and parameter shadowing; a selector cannot return from its enclosing invocation or escape its parameter. Supported List consumers and cache codecs must retain the actual source-owned layout; ambiguous mixed layouts do not acquire a codec through an annotation. Arbitrary native, File and escaping-closure conversion require a separate contract. The optional Void page callback belongs to paginate and is unchanged. Link parsing, HTTP status verification, retry and transport timeout remain separate contracts. Native runtime acceptance remains required."
	selector.Docs.InsertionSnippet = "paginateSelect(\"https://example.invalid/pages/one.json\") { item in\n    yield item\n}"
	compilerMacroSchemas[selector.CallableName] = &selector
}

func PaginateSelectorBody(call *syntax.CallExpr, action *ActionSchema) *syntax.BlockStmt {
	if PaginatePageParameter(call) == nil || action == nil {
		return nil
	}
	name, okay := call.Callee.(*syntax.IdentExpr)
	if !okay || name.Name != "paginateSelect" ||
		!reflect.DeepEqual(action, compilerMacroSchemas["paginateSelect"]) {
		return nil
	}
	return call.Block.Body
}

func (plan *LoopResultLocalPlan) ItemSelectorSourceMatches(call *syntax.CallExpr) bool {
	if plan == nil || call == nil {
		return false
	}
	original, found := plan.ItemSelectors[call]
	parameter := PaginatePageParameter(call)
	return found && parameter != nil && original.Block == call.Block && original.Body == call.Block.Body &&
		original.Parameter == parameter && original.Name == parameter.Name && original.Annotation == parameter.TypeExpr &&
		plan.ScopedBodies[call] == call.Block.Body
}

// Only the already validated itemType changes the supplied parameter type.
// The complete original descriptor is authenticated before deriving this
// per-call signature; a copied registry row cannot enroll a different body.
func PaginateSelectorInputContract(call *syntax.CallExpr, action *ActionSchema, input types.Type) *ActionSchema {
	if PaginateSelectorBody(call, action) == nil || input == nil {
		return nil
	}
	derived := *action
	derived.BlockSignature = &ScopedBlockSignature{
		Inputs:     []ScopedBlockInput{{Type: input, TypeName: input.String(), NativeReference: true}},
		Invocation: action.BlockSignature.Invocation, Result: action.BlockSignature.Result,
	}
	return &derived
}

// A source branch with None contributes absence, not an Unknown native member.
// Preserve the present members and their layouts, then put presence outside
// the join. This also gives Bool/None the same Optional<Bool> consumer contract
// as an explicitly annotated Optional binding.
func PaginateSelectorJoinType(value types.Type) types.Type {
	union, okay := value.(types.UnionType)
	if !okay {
		return value
	}
	absent := false
	var present []types.Type
	for _, member := range union.Members {
		if optional, okay := member.(types.OptionalType); okay {
			absent = true
			if !optional.Inner.Equals(types.Unknown) {
				present = append(present, optional.Inner)
			}
		} else {
			present = append(present, member)
		}
	}
	if !absent {
		return value
	}
	return types.NewOptional(types.NewUnion(present...))
}

// The semantic result algebra is intentionally separate from native item
// admission. Optional<Unknown> is the existing source-authenticated None type;
// an untyped native value is Unknown/AnyContent and cannot acquire cell identity.
// A native Dictionary keeps its existing opaque field payload. No recursive
// File provenance or persistence claim is inferred for that Dictionary.
func PaginateSelectorValueType(value types.Type) bool {
	if value == nil {
		return false
	}
	switch typed := value.(type) {
	case types.OptionalType:
		return typed.Inner != nil && (typed.Inner.Equals(types.Unknown) || PaginateSelectorValueType(typed.Inner))
	case types.ListType:
		return PaginateSelectorValueType(typed.Element)
	case types.MapType:
		return typed.Key.Equals(types.Text) && (typed.Value.Equals(types.AnyContent) || PaginateSelectorValueType(typed.Value))
	case types.UnionType:
		if len(typed.Members) == 0 {
			return false
		}
		for _, member := range typed.Members {
			if !PaginateSelectorValueType(member) {
				return false
			}
		}
		return true
	}
	return value.Equals(types.Text) || value.Equals(types.Number) || value.Equals(types.Bool) ||
		value.Equals(types.JsonNull) || value.Equals(types.JsonValue)
}
