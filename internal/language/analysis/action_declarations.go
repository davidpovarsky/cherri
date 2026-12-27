package analysis

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// Validate declaration facts before publishing a document-local schema. An
// unused malformed declaration is still an error, and a bad wire mapping must
// never silently fall back to the source parameter's name.
func (a *Analyzer) validateActionDeclaration(declaration *syntax.ActionDecl) bool {
	valid := true
	schemaError := func(message string) {
		a.error(CodeSchemaMismatch, declaration.Span, message)
		valid = false
	}
	parameters := map[string]bool{}
	for _, parameter := range declaration.Parameters {
		if parameters[parameter.Name] {
			a.error(CodeDuplicateName, parameter.Span, fmt.Sprintf("duplicate action parameter %q", parameter.Name))
			valid = false
		}
		parameters[parameter.Name] = true
	}
	if strings.TrimSpace(declaration.AppleIdentifier) == "" {
		schemaError("custom action identifier must be nonempty")
	}
	if declaration.PrimaryParam != "" && !parameters[declaration.PrimaryParam] {
		schemaError(fmt.Sprintf("primary parameter %q is not declared", declaration.PrimaryParam))
	}
	var names []string
	for name := range declaration.Bindings {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		binding := declaration.Bindings[name]
		if !parameters[name] {
			schemaError(fmt.Sprintf("action binding %q references an undeclared parameter", name))
		}
		if strings.TrimSpace(binding.WireKey) == "" {
			schemaError(fmt.Sprintf("action binding %q requires a nonempty wire key", name))
		}
		if binding.Codec != "" && !backend.IsRegisteredParameterCodec(binding.Codec) {
			schemaError(fmt.Sprintf("action binding %q uses unregistered codec %q", name, binding.Codec))
		}
	}
	wireOwners := map[string]string{}
	for _, parameter := range declaration.Parameters {
		key := parameter.Name
		if binding, present := declaration.Bindings[parameter.Name]; present {
			key = binding.WireKey
		}
		if key == "" {
			continue
		}
		if owner, duplicate := wireOwners[key]; duplicate && owner != parameter.Name {
			schemaError(fmt.Sprintf("action parameters %q and %q share wire key %q", owner, parameter.Name, key))
		}
		wireOwners[key] = parameter.Name
	}
	var fixedKeys []string
	for key := range declaration.FixedText {
		fixedKeys = append(fixedKeys, key)
	}
	sort.Strings(fixedKeys)
	for _, key := range fixedKeys {
		span, found := declaration.FixedKeySpans[key]
		if !found {
			span = declaration.Span
		}
		if name, conflict := wireOwners[key]; conflict {
			a.error(CodeSchemaMismatch, span, fmt.Sprintf("wire key %q is already supplied by %q; remove its fixed field", key, name))
			valid = false
		} else if !a.acceptsFixedText(declaration.AppleIdentifier, key, declaration.FixedText[key]) {
			a.error(CodeSchemaMismatch, span, fmt.Sprintf("unknown fixed field or unsupported text value for %q; use a declared text field or native.action with typed parameters", key))
			valid = false
		}
	}
	return valid
}

// The emitter copies fixed strings directly. Document-local actions cannot
// grant other declarations a wire key or a different parameter codec.
func (a *Analyzer) acceptsFixedText(identifier, key, value string) bool {
	if key == "" || a.baseRegistry == nil {
		return false
	}
	for _, action := range a.baseRegistry.LookupByIdentifier(identifier) {
		if fixed, ok := action.StaticParameters[key].(string); ok && fixed == value {
			return true
		}
		for _, p := range action.Parameters {
			if p.WireKey == key && acceptsLiteralText(p, value) {
				return true
			}
		}
	}
	return false
}

func acceptsLiteralText(p schema.ParameterSchema, value string) bool {
	if p.Reference || p.Variadic || len(p.AcceptedForms) > 0 && !slices.Contains(p.AcceptedForms, "literal") && !slices.Contains(p.AcceptedForms, "string") {
		return false
	}
	if len(p.EnumValues) > 0 && !slices.Contains(p.EnumValues, value) {
		return false
	}
	switch p.Codec {
	case backend.CodecText, backend.CodecTextToken:
		return p.Type != nil && p.Type.Equals(types.Text)
	case backend.CodecNumber, backend.CodecToken:
		// Number accepts a decimal string on its token input. Other opaque
		// token parameters do not establish a numeric contract.
		if p.Codec == backend.CodecToken && p.WireKey != "WFNumberActionNumber" {
			return false
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		return err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) && !strings.ContainsAny(value, "xX_")
	case backend.CodecEnum:
		return len(p.EnumValues) > 0
	}
	return false
}
