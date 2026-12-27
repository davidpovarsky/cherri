package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestV2AuditDuplicateBindings(t *testing.T) {
	t.Run("parameter", func(t *testing.T) {
		reviewError(t, `function f(x: Number,
x: Text) -> Number { return x+1 }
return f(1,"abc")`, "E_DUPLICATE_NAME", "review.cherri:2:")
	})
	t.Run("loop", func(t *testing.T) {
		reviewError(t, `let xs=["a"]
for (x,x) in xs { return x+1 }`, "E_DUPLICATE_NAME", "review.cherri:2:")
	})
	t.Run("discards", func(t *testing.T) {
		reviewValue(t, `for (_,_) in ["a"] { return "ok" }`, "ok", "text")
	})
}

func TestV2AuditShadowStorage(t *testing.T) {
	for _, body := range []string{
		`var __cherri_scope_1_x="oops"; return x`,
		`for __cherri_scope_1_x in ["oops"] { return x }`,
	} {
		t.Run(body, func(t *testing.T) {
			reviewValue(t, `var x="outer"
if true { var x="inner"; `+body+` }`, "inner", "text")
		})
	}
}

func TestV2AuditMenuReadOrder(t *testing.T) {
	const src = `var s="A"
menu "outer" {case "in" {
  menu f"🙂אב{s}" {
    case f"{s}" {return s}
    case f"{if true {s="X";yield "B"} else {yield "C"}}" {return "other"}
  }
}}
`
	run := debugV2Source(t, src, BuildProfileDebug).Runs[0]
	if !run.OK || len(run.Shown) != 2 || !strings.HasPrefix(run.Shown[1], "Menu: 🙂אבA [") || run.Output != "X" {
		t.Errorf("shown %q, output %q", run.Shown, run.Output)
	}
	var previous any
	for i := 0; i < 2; i++ {
		data, err := CompileSourceToPlistWithOptions("menu.cherri", src, CompileOptions{DeriveUUIDs: true})
		if err != nil {
			t.Fatal(err)
		}
		workflow, err := decodeShortcutRawMap(data)
		if err != nil {
			t.Fatal(err)
		}
		if previous != nil && !reflect.DeepEqual(previous, workflow) {
			t.Fatal("unstable menu workflow")
		}
		previous = workflow
	}
	for _, action := range compileDebugFixture(t, src, false) {
		if title := debugParamMap(action.WFWorkflowActionParameters["WFMenuItemAttributedTitle"]); title != nil {
			ref := debugParamMap(debugParamMap(title["attachmentsByRange"])["{0, 1}"])
			if ref["Type"] != "ActionOutput" || ref["OutputUUID"] == nil {
				t.Fatalf("first label still reads mutable storage: %v", title)
			}
			return
		}
	}
	t.Fatal("missing attributed label")
}

func TestV2AuditNativeWriteAfterShadow(t *testing.T) {
	reviewValue(t, `var x="outer"
if true { var x="inner" }
var __cherri_scope_1_x="before"
rawAction("is.workflow.actions.setvariable", {"WFVariableName":"__cherri_scope_1_x","WFInput":"after"})
return __cherri_scope_1_x`, "after", "text")
}
