package syntax

import (
	"reflect"

	"github.com/electrikmilk/cherri/internal/language/source"
)

// RawVariableNames lists the variables that only raw actions write, such as
// rawAction("is.workflow.actions.appendvariable", {"WFVariableName": "names"}).
// Shortcuts creates a variable at its first Add to Variable, so an imported
// shortcut can read one that no declaration in its source introduces.
func RawVariableNames(program *Program) (names []string) {
	var declared = make(map[string]bool)
	var found = make(map[string]bool)
	var visit func(value reflect.Value)
	visit = func(value reflect.Value) {
		switch value.Kind() {
		case reflect.Interface:
			visit(value.Elem())
		case reflect.Pointer:
			if value.IsNil() {
				return
			}
			switch node := value.Interface().(type) {
			case *BindingStmt:
				declared[node.Name] = true
			case *CallExpr:
				if name, isWritten := rawVariableName(node); isWritten && !found[name] {
					found[name] = true
					names = append(names, name)
				}
			}
			visit(value.Elem())
		case reflect.Struct:
			if value.Type() == reflect.TypeFor[source.Span]() {
				return
			}
			for i := range value.NumField() {
				if value.Type().Field(i).IsExported() {
					visit(value.Field(i))
				}
			}
		case reflect.Slice:
			for i := range value.Len() {
				visit(value.Index(i))
			}
		}
	}
	visit(reflect.ValueOf(program.Statements))

	var undeclared = names[:0]
	for _, name := range names {
		if !declared[name] {
			undeclared = append(undeclared, name)
		}
	}
	return undeclared
}

func rawVariableName(call *CallExpr) (name string, isWritten bool) {
	var callee, isNamed = call.Callee.(*IdentExpr)
	if !isNamed || callee.Name != "rawAction" {
		return "", false
	}
	var identifier = literalText(call.PrimaryArg)
	if identifier != "is.workflow.actions.setvariable" && identifier != "is.workflow.actions.appendvariable" {
		return "", false
	}
	for _, argument := range call.NamedArgs {
		var parameters, isMap = argument.Value.(*MapExpr)
		if !isMap {
			continue
		}
		for _, entry := range parameters.Entries {
			if literalText(entry.Key) == "WFVariableName" {
				name = literalText(entry.Value)
				return name, name != ""
			}
		}
	}
	return "", false
}

func literalText(expression Expression) string {
	if literal, isLiteral := expression.(*LiteralExpr); isLiteral && (literal.Type == TokenString || literal.Type == TokenRawString) {
		return literal.Value
	}
	return ""
}
