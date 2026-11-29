package lower

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/ir"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// Reuse the existing native scalar producers and shared reference encoder.
// This consumes an already evaluated value and never evaluates an expression
// again or converts an existing reference into a second producer.
func (l *Lowerer) materializeCodecScalar(value backend.SemanticValue) *ir.AttachmentToken {
	switch value.Kind {
	case backend.ValBool:
		return l.materializeToAttachment(value.BoolVal)
	case backend.ValInt:
		return l.materializeToAttachment(value.IntVal)
	case backend.ValFloat:
		return l.materializeToAttachment(value.FloatVal)
	case backend.ValString:
		return l.materializeToAttachment(value.StrVal)
	case backend.ValTextSegments:
		// Keep the evaluated semantic segments intact. The ordinary Text node
		// reuses the shared reference/UTF-16 encoder, including aggrandizements.
		var uuid = l.GenerateUUID()
		l.emitAction(&ir.NativeActionNode{
			NodeID: uuid, AppleIdentifier: "is.workflow.actions.gettext",
			OutputUUID: uuid, OutputName: "Text",
			Parameters: map[string]interface{}{"WFTextActionText": value},
		})
		return &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: uuid, OutputName: "Text"}
	default:
		return nil
	}
}

func (l *Lowerer) lowerCodecSemanticValue(expr syntax.Expression, codec, wireKey string, forms []string, consumesRuntimeValue bool) (backend.SemanticValue, error) {
	value, err := l.lowerSemanticValue(expr)
	if err != nil {
		return backend.SemanticValue{}, err
	}
	if consumesRuntimeValue && backend.ParameterRequiresReference(codec, wireKey, forms, value.Kind == backend.ValTextSegments) {
		if token := l.materializeCodecScalar(value); token != nil {
			return l.toSemanticValue(token), nil
		}
	}
	return value, nil
}

func (l *Lowerer) lowerCustomCodecValue(declaration *syntax.ActionDecl, parameter string, value interface{}, expression syntax.Expression) interface{} {
	binding := declaration.Bindings[parameter]
	if binding.Codec == backend.CodecToken {
		// Custom declarations use the evaluated ordinary-expression path.
		// Only an authored FString owns this template: native.plist and opaque
		// native maps must not be inferred to be semantic text from their keys.
		if _, authored := expression.(*syntax.FStringExpr); authored {
			if text, okay := value.(map[string]interface{}); okay && text["WFSerializationType"] == "WFTextTokenString" {
				return l.materializeToAttachment(text)
			}
		}
		if token := l.materializeCodecScalar(l.toSemanticValue(value)); token != nil {
			return token
		}
	}
	return value
}
