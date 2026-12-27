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
				if name, isWritten := RawVariableName(node); isWritten && !found[name] {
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

// NativeCallField reads only statically named native actions and literal parameter maps.
func NativeCallField(call *CallExpr, key string) (string, Expression) {
	switch c := call.Callee.(type) {
	case *IdentExpr:
		if c.Name != "rawAction" && c.Name != "action" {
			return "", nil
		}
	case *MemberExpr:
		target, ok := c.Target.(*IdentExpr)
		if !ok || target.Name != "native" || c.Property != "action" {
			return "", nil
		}
	default:
		return "", nil
	}
	var id = literalText(call.PrimaryArg)
	var params Expression
	for _, arg := range call.NamedArgs {
		switch arg.Label {
		case "identifier":
			id = literalText(arg.Value)
		case "parameters", "":
			if params == nil {
				params = arg.Value
			}
		}
	}
	switch value := params.(type) {
	case *MapExpr:
		for _, entry := range value.Entries {
			if literalText(entry.Key) == key {
				return id, entry.Value
			}
		}
	case *RecordExpr:
		for _, field := range value.Fields {
			if field.Name == key {
				return id, field.Value
			}
		}
	}
	return id, nil
}

// RawVariableName identifies the same writes for declaration discovery and snapshots.
func RawVariableName(call *CallExpr) (string, bool) {
	var id, value = NativeCallField(call, "WFVariableName")
	var name = literalText(value)
	return name, name != "" && (id == "is.workflow.actions.setvariable" || id == "is.workflow.actions.appendvariable")
}

func literalText(expression Expression) string {
	if literal, isLiteral := expression.(*LiteralExpr); isLiteral && (literal.Type == TokenString || literal.Type == TokenRawString) {
		return literal.Value
	}
	return ""
}
