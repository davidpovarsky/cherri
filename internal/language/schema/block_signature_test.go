package schema

import (
	"reflect"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestBlockSignatureMetadataIsIsolatedAndFingerprintBound(t *testing.T) {
	var registry = DefaultRegistry()
	var baseline = registry.CompilerMacroFingerprint()
	var native = registry.Fingerprint()
	nativeIdentitiesBefore := nativeCatalogTestIdentities(t, registry.AllActions())
	for _, mutation := range []string{"invocation", "result", "input", "reference"} {
		t.Run(mutation, func(t *testing.T) {
			var macros = registry.CompilerMacros()
			var changed = false
			for _, action := range macros {
				if action.CallableName != "paginate" {
					continue
				}
				var signature = action.BlockSignature
				if signature == nil || len(signature.Inputs) != 1 {
					t.Fatal("actual page signature is absent")
				}
				switch mutation {
				case "invocation":
					signature.Invocation = "once"
				case "result":
					signature.Result = "value"
				case "input":
					signature.Inputs[0].TypeName = "Text"
				case "reference":
					signature.Inputs[0].NativeReference = false
				}
				changed = true
			}
			if !changed || compilerMacroFingerprint(macros) == baseline {
				t.Fatal("changed block invocation contract escaped the fingerprint")
			}
			if registry.CompilerMacroFingerprint() != baseline || registry.Fingerprint() != native {
				t.Fatal("public descriptors mutated the canonical macro or native catalogue")
			}
		})
	}
	if !reflect.DeepEqual(nativeIdentitiesBefore, nativeCatalogTestIdentities(t, registry.AllActions())) {
		t.Fatal("block signature polluted the native catalogue identities")
	}
}

func TestBlockSignatureBindsOriginalDeclarationsBeforeEffects(t *testing.T) {
	var action = &ActionSchema{CompilerConstruct: true, ScopedBlock: true, BlockSignature: &ScopedBlockSignature{
		Inputs:     []ScopedBlockInput{{Type: types.Text, TypeName: types.Text.String()}, {Type: types.Number, TypeName: types.Number.String()}},
		Invocation: "once", Result: "void",
	}}
	var first = &syntax.ParameterDecl{Name: "first"}
	var second = &syntax.ParameterDecl{Name: "second"}
	var call = &syntax.CallExpr{Block: &syntax.ScopedBlock{Parameters: []*syntax.ParameterDecl{first, second}, Body: &syntax.BlockStmt{}}}
	var bindings, err = BindScopedBlockParameters(call, action, nil)
	if err != nil || len(bindings) != 2 || bindings[0].Declaration != first || bindings[1].Declaration != second {
		t.Fatalf("the reusable signature lost its original declaration nodes: %v", err)
	}
	second.Name = first.Name
	if _, err = BindScopedBlockParameters(call, action, nil); err == nil {
		t.Fatal("duplicate local parameter accepted")
	}
	second.Name = "second"
	second.Optional = true
	if _, err = BindScopedBlockParameters(call, action, nil); err == nil {
		t.Fatal("an always-supplied parameter became optional")
	}
	second.Optional = false
	first.TypeExpr = &syntax.NamedTypeAnnotation{Name: "Text"}
	if _, err = BindScopedBlockParameters(call, action, nil); err == nil {
		t.Fatal("unanalyzed annotation supplied native type authority")
	}
}
