package schema

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strconv"
	"testing"
)

func TestDefaultRegistry(t *testing.T) {
	reg := DefaultRegistry()
	if reg == nil {
		t.Fatalf("DefaultRegistry returned nil")
	}

	actions := reg.AllActions()
	expected := generatedNativeCatalogTestIdentities(t)
	actual := nativeCatalogTestIdentities(t, actions)
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("default registry identities differ from generated source: got %d, want %d", len(actual), len(expected))
	}
	for i, action := range actions {
		if i > 0 && actions[i-1].CallableName >= action.CallableName {
			t.Fatal("default registry names are not unique and sorted")
		}
	}

	fp := reg.Fingerprint()
	if len(fp) != 64 {
		t.Fatalf("expected 64-char hex fingerprint, got %q", fp)
	}
	t.Logf("CURRENT_FINGERPRINT: %s", fp)

	// Verify resizeImage
	resize, ok := reg.LookupAction("resizeImage")
	if !ok {
		t.Fatalf("action resizeImage not found")
	}
	if resize.PrimaryParameterID != "image" {
		t.Errorf("expected primaryParameterId 'image', got %q", resize.PrimaryParameterID)
	}
	if resize.OutputTypeName != "Image" {
		t.Errorf("expected output type 'Image', got %q", resize.OutputTypeName)
	}

	// Verify enums
	langs, ok := reg.LookupEnum("translationLanguage")
	if !ok || len(langs) == 0 {
		t.Errorf("expected translationLanguage enum to have values")
	}
}

type nativeCatalogTestIdentity struct {
	AppleIdentifier   string
	CompilerConstruct bool
}

func nativeCatalogTestIdentities(t *testing.T, actions []*ActionSchema) map[string]nativeCatalogTestIdentity {
	t.Helper()
	if len(actions) == 0 {
		t.Fatal("native catalog is empty")
	}
	identities := make(map[string]nativeCatalogTestIdentity, len(actions))
	for _, action := range actions {
		if action == nil || action.CallableName == "" {
			t.Fatal("native catalog has a nil or unnamed entry")
		}
		if _, exists := identities[action.CallableName]; exists {
			t.Fatalf("duplicate native callable %s", action.CallableName)
		}
		identities[action.CallableName] = nativeCatalogTestIdentity{action.AppleIdentifier, action.CompilerConstruct}
	}
	return identities
}

func generatedNativeCatalogTestIdentities(t *testing.T) map[string]nativeCatalogTestIdentity {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "generated_registry.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var table *ast.CompositeLit
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Name.Name != "initDefaultRegistry" || function.Body == nil {
			continue
		}
		for _, statement := range function.Body.List {
			assignment, ok := statement.(*ast.AssignStmt)
			if !ok || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 {
				continue
			}
			name, ok := assignment.Lhs[0].(*ast.Ident)
			if !ok || name.Name != "actions" {
				continue
			}
			candidate, ok := assignment.Rhs[0].(*ast.CompositeLit)
			if !ok || table != nil || assignment.Tok != token.DEFINE {
				t.Fatal("generated native catalog must have one literal actions table")
			}
			table = candidate
		}
	}
	if table == nil || len(table.Elts) == 0 {
		t.Fatal("generated native catalog table is absent or empty")
	}
	identities := make(map[string]nativeCatalogTestIdentity, len(table.Elts))
	for _, element := range table.Elts {
		entry, ok := element.(*ast.CompositeLit)
		if !ok {
			t.Fatal("generated native catalog entry is not a literal")
		}
		fields := make(map[string]ast.Expr)
		for _, element := range entry.Elts {
			field, ok := element.(*ast.KeyValueExpr)
			if !ok {
				t.Fatal("generated native catalog field is not keyed")
			}
			key, ok := field.Key.(*ast.Ident)
			if !ok || fields[key.Name] != nil {
				t.Fatal("generated native catalog field is invalid or repeated")
			}
			fields[key.Name] = field.Value
		}
		text := func(name string) string {
			literal, ok := fields[name].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				t.Fatalf("generated catalog %s is not a literal string", name)
			}
			value, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			return value
		}
		name := text("CallableName")
		identifier := text("AppleIdentifier")
		construct, ok := fields["CompilerConstruct"].(*ast.Ident)
		if name == "" || !ok || (construct.Name != "true" && construct.Name != "false") {
			t.Fatal("generated catalog callable or compiler-construct identity is invalid")
		}
		if _, exists := identities[name]; exists {
			t.Fatalf("duplicate generated native callable %s", name)
		}
		identities[name] = nativeCatalogTestIdentity{identifier, construct.Name == "true"}
	}
	return identities
}
