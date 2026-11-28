package schema

import (
	"fmt"
	"reflect"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// ScopedBlockSignature describes actual inputs and normal completion of an
// inline lexical body in the existing registry. It is not a callable value,
// an escaping closure, or a completion guarantee after a native abort.
type ScopedBlockSignature struct {
	Inputs     []ScopedBlockInput `json:"inputs"`
	Invocation string             `json:"invocation"`
	Result     string             `json:"result"`
}

type ScopedBlockInput struct {
	Type            types.Type `json:"-"`
	TypeName        string     `json:"type"`
	NativeReference bool       `json:"nativeReference,omitempty"`
}

// CanonicalScopedBlockSignature keeps runtime lifecycle metadata attached to
// the compiler-owned construct that implements it. A copied action cannot
// acquire a different input, result or invocation policy by changing metadata.
func CanonicalScopedBlockSignature(action *ActionSchema) bool {
	if action == nil || action.BlockSignature == nil {
		return false
	}
	var canonical = compilerMacroSchemas[action.CallableName]
	return canonical != nil && canonical.BlockSignature != nil &&
		action.ScopedBlock == canonical.ScopedBlock &&
		action.ScopedBlockOptional == canonical.ScopedBlockOptional &&
		reflect.DeepEqual(action.BlockSignature, canonical.BlockSignature)
}

type ScopedBlockBinding struct {
	Declaration     *syntax.ParameterDecl
	Type            types.Type
	NativeReference bool
}

type ScopedBlockBindingError struct {
	Code    string
	Span    source.Span
	Message string
}

func (e *ScopedBlockBindingError) Error() string {
	return fmt.Sprintf("%s at %s: %s", e.Code, e.Span, e.Message)
}

// BindScopedBlockParameters validates the original header before body effects.
// Current inputs are required, immutable and always supplied. Optional markers
// and defaults cannot change that invocation protocol. Aliases are resolved by
// their owning analyzer, never reinterpreted inside the registry.
func BindScopedBlockParameters(call *syntax.CallExpr, action *ActionSchema, resolve func(syntax.TypeAnnotation) types.Type) ([]ScopedBlockBinding, *ScopedBlockBindingError) {
	var fail = func(code string, span source.Span, message string) ([]ScopedBlockBinding, *ScopedBlockBindingError) {
		return nil, &ScopedBlockBindingError{Code: code, Span: span, Message: message}
	}
	if call == nil {
		return fail("E_BLOCK_REQUIRED", source.Span{}, "missing scoped call")
	}
	if action == nil || !action.CompilerConstruct || !action.ScopedBlock || action.BlockSignature == nil {
		return fail("E_BLOCK_UNSUPPORTED", call.Span, "a declared scoped signature is required")
	}
	if call.Block == nil || call.Block.Body == nil {
		return fail("E_BLOCK_REQUIRED", call.Span, "the scoped body is missing")
	}
	var inputs = action.BlockSignature.Inputs
	if len(call.Block.Parameters) != len(inputs) {
		return fail("E_BLOCK_PARAMETERS", call.Block.Span, fmt.Sprintf("this scoped body receives %d parameter(s), got %d", len(inputs), len(call.Block.Parameters)))
	}
	var bindings []ScopedBlockBinding
	var names = map[string]bool{}
	for index, declaration := range call.Block.Parameters {
		if declaration == nil || declaration.Name == "" {
			return fail("E_BLOCK_PARAMETERS", call.Block.Span, "each block parameter requires a name")
		}
		if names[declaration.Name] {
			return fail("E_BLOCK_PARAMETERS", declaration.Span, "duplicate block parameter "+declaration.Name)
		}
		names[declaration.Name] = true
		if declaration.Optional || declaration.DefaultExpr != nil {
			return fail("E_BLOCK_PARAMETERS", declaration.Span, "this input is always supplied; optional parameters and defaults do not match its invocation contract")
		}
		var input = inputs[index]
		if input.Type == nil || input.Type.Equals(types.Unknown) || input.TypeName != input.Type.String() {
			return fail("E_BLOCK_UNSUPPORTED", declaration.Span, "the supplied block input has no canonical type")
		}
		if declaration.TypeExpr != nil {
			if resolve == nil {
				return fail("E_BLOCK_PARAMETER_TYPE", declaration.TypeExpr.NodeSpan(), "the authored annotation has not been analyzed")
			}
			var annotated = resolve(declaration.TypeExpr)
			if annotated == nil || !input.Type.Equals(annotated) {
				return fail("E_BLOCK_PARAMETER_TYPE", declaration.TypeExpr.NodeSpan(), "the annotation must match the supplied "+input.Type.String()+" value")
			}
		}
		bindings = append(bindings, ScopedBlockBinding{Declaration: declaration, Type: input.Type, NativeReference: input.NativeReference})
	}
	return bindings, nil
}
