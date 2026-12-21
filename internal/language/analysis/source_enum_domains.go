package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// SourceEnumDomain returns the domain already proved for an original expression.
// Imported expressions retain the defining analyzer's namespace; a caller's
// same-spelled enum can never replace that identity. This accessor is read-only.
func (a *Analyzer) SourceEnumDomain(expression syntax.Expression, name string) (EnumDomainSnapshot, bool) {
	if a == nil {
		return EnumDomainSnapshot{}, false
	}
	var owner = a
	for _, child := range a.moduleAnalyses {
		if _, owned := child.exprTypes[expression]; owned {
			owner = child
			break
		}
	}
	if _, proven := owner.enumValues[expression]; !proven {
		return EnumDomainSnapshot{}, false
	}
	if name == "" {
		name = owner.enumContexts[expression]
	}
	return owner.EnumDomainForName(name)
}
