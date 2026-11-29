package main

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

// Automatic variable parameters consume native references. Literal-capable
// canonical fields and custom builders keep their own wire contracts; a public
// Legacy variable declaration otherwise opts into the same token contract as V2.
func materializeLegacyContentInput(parameter parameterDefinition, argument actionArgument) actionArgument {
	if parameter.validType != Variable || parameter.literal ||
		currentAction.definition.makeParams != nil || isDebugStdlibMacro(currentAction.identifier) ||
		!canonicalParameterUsesAutomaticEncoding(currentAction.identifier, parameter) {
		return argument
	}
	switch argument.valueType {
	case String, RawString, Integer, Float, Bool, Expression:
	default:
		return argument
	}
	if argument.value == nil {
		return argument
	}
	var codec = backend.CodecToken
	var forms []string
	if action, found := schema.DefaultRegistry().LookupAction(currentAction.identifier); found &&
		action.AppleIdentifier == getFullActionIdentifier() {
		for _, candidate := range action.Parameters {
			if candidate.ID == parameter.name && candidate.WireKey == parameter.key {
				codec, forms = candidate.Codec, candidate.AcceptedForms
				break
			}
		}
	}
	// The parsed Legacy String grammar owns interpolation. RawString and all
	// other scalar kinds cannot borrow the tokenString permission.
	var composedText bool
	if argument.valueType == String {
		if value, okay := argument.value.(string); okay {
			composedText = checkInlineVarRegex.MatchString(value)
		}
	}
	if !backend.ParameterRequiresReference(codec, parameter.key, forms, composedText) {
		return argument
	}
	// Conditions and content inputs require the same typed constant producer.
	// Its existing scoped binding, UUID, and generation paths evaluate once at
	// the written argument position, before any later argument can mutate it.
	return materializeLegacyConditionalInput(argument)
}
