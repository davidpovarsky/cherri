package schema

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestScopedCanonicalLifecycleMetadataCannotBeForged(t *testing.T) {
	for _, name := range []string{"measure", "cache"} {
		var code = "measure(\"one\") { 1 }"
		var bodyFor = LoopResultScopedMeasureBody
		if name == "cache" {
			code = "cache(key: \"one\", ttl: 0) { 1 }"
			bodyFor = LoopResultScopedCacheBody
		}
		var program = scopedPlanProgram(t, code)
		var call = program.Statements[0].(*syntax.ExprStmt).Expr.(*syntax.CallExpr)
		var original, found = DefaultRegistry().LookupAction(name)
		if !found || bodyFor(call, original) != call.Block.Body || !CanonicalScopedBlockSignature(original) {
			t.Fatal("canonical inline body was rejected")
		}
		for _, fault := range []string{"signature", "invocation", "result", "input", "optional_body"} {
			t.Run(name+"/"+fault, func(t *testing.T) {
				var changed = cloneCompilerMacro(original)
				switch fault {
				case "signature":
					changed.BlockSignature = nil
				case "invocation":
					changed.BlockSignature.Invocation = "never"
				case "result":
					changed.BlockSignature.Result = "void"
				case "input":
					changed.BlockSignature.Inputs = []ScopedBlockInput{{Type: types.Text, TypeName: types.Text.String()}}
				case "optional_body":
					changed.ScopedBlockOptional = !changed.ScopedBlockOptional
				}
				if CanonicalScopedBlockSignature(changed) || bodyFor(call, changed) != nil {
					t.Fatal("forged lifecycle metadata acquired canonical body authority")
				}
			})
		}
	}
}

func TestScopedPageAnnotationIdentityIsPartOfPlan(t *testing.T) {
	var program, call, plan = pagePlanFixture(t)
	var typedSource = strings.Replace(syntax.Format(program), "{ page in", "{ page: Map<Text, AnyContent> in", 1)
	var typedProgram = scopedPlanProgram(t, typedSource)
	var typedCall = typedProgram.Statements[1].(*syntax.BindingStmt).Value.(*syntax.CallExpr)
	var typedPlan = PlanLoopResultLocals(typedProgram, DefaultRegistry())
	if typedPlan == nil || !typedPlan.PageCallbackSourceMatches(typedCall) {
		t.Fatal("original typed header was not enrolled")
	}
	call.Block.Parameters[0].TypeExpr = typedCall.Block.Parameters[0].TypeExpr
	if plan.PageCallbackSourceMatches(call) {
		t.Fatal("an annotation added after planning acquired source authority")
	}
	var annotation = typedCall.Block.Parameters[0].TypeExpr.(*syntax.GenericTypeAnnotation)
	var copied = *annotation
	typedCall.Block.Parameters[0].TypeExpr = &copied
	if typedPlan.PageCallbackSourceMatches(typedCall) {
		t.Fatal("a copied annotation acquired original source authority")
	}
}
