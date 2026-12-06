package analysis

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/enums"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// Names are source spellings; declaration pointers are the identity retained by
// the original authorized module graph. Private names are unspellable in source,
// contain no filesystem path and never enter emitted native values.
type moduleEnumState struct {
	declarations map[string]*syntax.EnumDecl
	preferred    map[*syntax.EnumDecl]string
	functions    map[*syntax.FunctionDecl]*Analyzer
	foreign      map[*Analyzer]map[string]string
	nativeNames  map[string]string
	display      map[string]string
}

func (a *Analyzer) prepareModuleEnums(program *syntax.Program) {
	a.moduleEnums = &moduleEnumState{
		declarations: map[string]*syntax.EnumDecl{}, preferred: map[*syntax.EnumDecl]string{},
		functions: map[*syntax.FunctionDecl]*Analyzer{}, foreign: map[*Analyzer]map[string]string{},
		nativeNames: map[string]string{}, display: map[string]string{},
	}
	for _, declaration := range program.Declarations {
		if declaration, ok := declaration.(*syntax.EnumDecl); ok {
			a.addModuleEnumDomain(declaration.Name, declaration)
		}
	}
	if a.moduleGraph == nil || a.moduleNode == nil {
		return
	}
	// Also retain domains used by an imported function's own dependencies.
	// They are contexts only, not a re-exported source namespace.
	for _, module := range a.moduleGraph.Modules {
		child := a.moduleAnalyses[module]
		if child == nil || module.Program == nil {
			continue
		}
		for _, declaration := range module.Program.Declarations {
			switch declaration := declaration.(type) {
			case *syntax.EnumDecl:
				key := fmt.Sprintf("\x00module-enum:%d", len(a.moduleEnums.declarations))
				a.addModuleEnumDomain(key, declaration)
				a.moduleEnums.display[key] = declaration.Name + " (imported)"
			case *syntax.FunctionDecl:
				a.moduleEnums.functions[declaration] = child
			}
		}
	}
	for _, declaration := range program.Declarations {
		imported, ok := declaration.(*syntax.ImportDecl)
		if !ok {
			continue
		}
		module := a.moduleNode.Imports[imported]
		if module == nil || module.Program == nil || a.moduleAnalyses[module] == nil {
			continue
		}
		for _, exported := range module.Program.Declarations {
			if exported, ok := exported.(*syntax.EnumDecl); ok {
				a.addModuleEnumDomain(imported.Alias+"."+exported.Name, exported)
			}
		}
	}
}

func (a *Analyzer) addModuleEnumDomain(name string, declaration *syntax.EnumDecl) {
	a.moduleEnums.declarations[name] = declaration
	previous := a.moduleEnums.preferred[declaration]
	if previous == "" || strings.HasPrefix(previous, "\x00") && !strings.HasPrefix(name, "\x00") {
		a.moduleEnums.preferred[declaration] = name
	}
	members := make([]enums.Member, 0, len(declaration.Members))
	for _, member := range declaration.Members {
		members = append(members, enums.Member{Name: member.Name, WireValue: member.WireValue})
	}
	a.enumCatalog[name] = members
}

// Existing unqualified and optional enum behavior is unchanged. Qualified
// annotations gain Text representation only for a real imported declaration;
// existing type aliases still resolve first in resolveType.
func (a *Analyzer) enumTypeName(annotation syntax.TypeAnnotation) string {
	switch annotation := annotation.(type) {
	case *syntax.OptionalTypeAnnotation:
		return a.enumTypeName(annotation.Inner)
	case *syntax.NamedTypeAnnotation:
		if annotation.Namespace != "" && a.moduleEnums != nil {
			name := annotation.Namespace + "." + annotation.Name
			if a.moduleEnums.declarations[name] != nil {
				return name
			}
			return ""
		}
	}
	return a.enumCatalog.TypeName(annotation)
}

func (a *Analyzer) functionEnumTypeName(function *syntax.FunctionDecl, annotation syntax.TypeAnnotation) string {
	if a.moduleEnums != nil {
		if owner := a.moduleEnums.functions[function]; owner != nil {
			return a.importEnumDomain(owner, owner.enumTypeName(annotation))
		}
	}
	return a.enumTypeName(annotation)
}

// The defining analyzer owns the parameter's catalog. Never reinterpret its
// local name using a same-named enum declared by the caller.
func (a *Analyzer) importEnumDomain(owner *Analyzer, name string) string {
	if owner == nil || owner == a || name == "" {
		return name
	}
	if owner.moduleEnums != nil {
		if declaration := owner.moduleEnums.declarations[name]; declaration != nil {
			if preferred := a.moduleEnums.preferred[declaration]; preferred != "" {
				return preferred
			}
			// An incomplete semantic graph must not silently remove validation.
			return "\x00unresolved-imported-enum"
		}
	}
	if a.moduleEnums.foreign[owner] == nil {
		a.moduleEnums.foreign[owner] = map[string]string{}
	}
	if key := a.moduleEnums.foreign[owner][name]; key != "" {
		return key
	}
	key := fmt.Sprintf("\x00native-enum:%d", len(a.moduleEnums.nativeNames))
	a.moduleEnums.foreign[owner][name] = key
	a.moduleEnums.nativeNames[key] = name
	a.moduleEnums.display[key] = name + " (imported)"
	a.enumCatalog[key] = append([]enums.Member(nil), owner.enumCatalog[name]...)
	return key
}

func (a *Analyzer) sameEnumDomain(actual, expected string) bool {
	if actual == expected {
		return true
	}
	if a.moduleEnums == nil {
		return false
	}
	left, right := a.moduleEnums.declarations[actual], a.moduleEnums.declarations[expected]
	if left != nil || right != nil {
		return left != nil && left == right
	}
	if name := a.moduleEnums.nativeNames[actual]; name != "" {
		actual = name
	}
	if name := a.moduleEnums.nativeNames[expected]; name != "" {
		expected = name
	}
	return actual == expected
}

func (a *Analyzer) enumDisplayName(name string) string {
	if a.moduleEnums != nil {
		if display := a.moduleEnums.display[name]; display != "" {
			return display
		}
	}
	if strings.HasPrefix(name, "\x00") {
		return "imported enum"
	}
	return name
}

// The parser already retains both lowercase MemberExpr and uppercase
// EnumMemberExpr qualifiers. No capitalization heuristic can confer a module:
// the exact lexical symbol must still be the actual import.
func moduleEnumQualifier(expression syntax.Expression) (alias, enum string, ok bool) {
	switch expression := expression.(type) {
	case *syntax.MemberExpr:
		if target, found := expression.Target.(*syntax.IdentExpr); found {
			return target.Name, expression.Property, true
		}
	case *syntax.EnumMemberExpr:
		if expression.TypeName != "" {
			return expression.TypeName, expression.Member, true
		}
	}
	return "", "", false
}

func (a *Analyzer) resolveModuleEnumExpression(expression syntax.Expression, scope *Scope) bool {
	if a.moduleEnums == nil || a.moduleNode == nil {
		return false
	}
	var alias, name, member string
	var qualified bool
	if outer, ok := expression.(*syntax.MemberExpr); ok {
		alias, name, qualified = moduleEnumQualifier(outer.Target)
		if qualified {
			member = outer.Property
		}
	}
	bare := !qualified
	if bare {
		alias, name, qualified = moduleEnumQualifier(expression)
		if !qualified {
			return false
		}
	}
	symbol, found := scope.Lookup(alias)
	if !found || symbol.Module == nil {
		return false
	}
	qualifiedName := alias + "." + name
	declaration := a.moduleEnums.declarations[qualifiedName]
	// Binding the source spelling alone is not sufficient if the namespace was
	// shadowed or the source is already invalid: confirm the actual module.
	owned := false
	if declaration != nil && symbol.Module.Program != nil {
		for _, exported := range symbol.Module.Program.Declarations {
			if exported == declaration {
				owned = true
				break
			}
		}
	}
	if bare {
		if !owned {
			return false
		}
		a.enumDiagnostic(expression, fmt.Sprintf("enum %q is a type, not a value", qualifiedName))
		return true
	}
	if !owned {
		a.enumDiagnostic(expression, fmt.Sprintf("module %q does not export enum %q", alias, name))
		return true
	}
	if expected := a.enumContexts[expression]; expected != "" && !a.sameEnumDomain(qualifiedName, expected) {
		a.enumDiagnostic(expression, fmt.Sprintf("enum %q is not the expected enum %q", qualifiedName, a.enumDisplayName(expected)))
		return true
	}
	value, found := a.enumCatalog.Resolve(qualifiedName, member)
	if !found {
		a.enumDiagnostic(expression, fmt.Sprintf("enum %q has no member %q", qualifiedName, member))
		return true
	}
	a.enumValues[expression] = value
	return true
}

// EnumDomainSnapshot is an immutable view of an analyzed enum domain. Members
// are copied; Declaration is the original read-only source identity already
// retained by the authorized module graph. Private catalog keys are not exposed.
type EnumDomainSnapshot struct {
	Name        string
	NativeName  string
	Declaration *syntax.EnumDecl
	Members     []enums.Member
	Imported    bool
}

// EnumDomainForName reads an existing domain without extending the analyzer's
// catalog, resolving modules or changing an AST.
func (a *Analyzer) EnumDomainForName(name string) (EnumDomainSnapshot, bool) {
	if a == nil {
		return EnumDomainSnapshot{}, false
	}
	members, found := a.enumCatalog[name]
	if !found {
		return EnumDomainSnapshot{}, false
	}
	domain := EnumDomainSnapshot{Name: a.enumDisplayName(name), NativeName: name,
		Members: append([]enums.Member(nil), members...)}
	if a.moduleEnums != nil {
		domain.Declaration = a.moduleEnums.declarations[name]
		if domain.Declaration != nil {
			domain.NativeName = ""
			domain.Imported = strings.HasPrefix(name, "\x00") || strings.Contains(name, ".")
		} else if native := a.moduleEnums.nativeNames[name]; native != "" {
			domain.NativeName, domain.Imported = native, true
		}
	}
	return domain, true
}

// FunctionParameterEnumDomain keeps a foreign parameter in its defining
// analyzer's domain. It only reads prior analysis, including for incomplete
// editor calls which have not assigned a contextual member yet.
func (a *Analyzer) FunctionParameterEnumDomain(function *syntax.FunctionDecl, index int) (EnumDomainSnapshot, bool) {
	if a == nil || function == nil || index < 0 || index >= len(function.Parameters) {
		return EnumDomainSnapshot{}, false
	}
	owner := a
	if a.moduleEnums != nil && a.moduleEnums.functions[function] != nil {
		owner = a.moduleEnums.functions[function]
	}
	domain, found := owner.EnumDomainForName(owner.enumTypeName(function.Parameters[index].TypeExpr))
	if !found || owner == a {
		return domain, found
	}
	domain.Imported = true
	if domain.Declaration != nil && a.moduleEnums != nil {
		if name := a.moduleEnums.preferred[domain.Declaration]; name != "" {
			domain.Name = a.enumDisplayName(name)
			return domain, true
		}
	}
	domain.Name = owner.enumDisplayName(owner.enumTypeName(function.Parameters[index].TypeExpr)) + " (imported)"
	return domain, true
}
