package main

import (
	"fmt"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/shortcutcompare"
)

func (ctx *semanticImportContext) variableAssignmentKeys(rec NativeActionRecord) bool {
	return ctx.hasOnlyAllowedExtraKeys(rec.Parameters, map[string]bool{
		"WFVariableName": true, "WFInput": true,
		"WFSerializationType": ctx.v2Only && rec.Parameters["WFSerializationType"] == "WFTextTokenAttachment",
	})
}

// Native variable declarations carry no type. Only infer Number when every
// assignment is a direct reference to a preceding, known numeric producer.
func (ctx *semanticImportContext) inferImportedNumberVariables() {
	var numeric = make(map[string]bool)
	for index, rec := range ctx.Doc.Actions {
		if rec.Identifier != "is.workflow.actions.setvariable" && rec.Identifier != "is.workflow.actions.appendvariable" {
			continue
		}
		var name = strVal(rec.Parameters["WFVariableName"])
		if yes, seen := numeric[name]; seen && !yes {
			continue
		}
		var input, _ = rec.Parameters["WFInput"].(map[string]any)
		var ref, _ = input["Value"].(map[string]any)
		var producer, found = ctx.Doc.ProducerUUIDIndex[strVal(ref["OutputUUID"])]
		numeric[name] = rec.Identifier == "is.workflow.actions.setvariable" &&
			input["WFSerializationType"] == "WFTextTokenAttachment" && ref["Type"] == "ActionOutput" &&
			ref["Aggrandizements"] == nil && found && producer >= 0 && producer < index &&
			inferValueTypeForAction(ctx.Doc.Actions[producer].Identifier, nil) == "Number"
	}
	for name, yes := range numeric {
		var meta = ctx.Symbols[ctx.VarToSymbol[name]]
		if yes && meta != nil && meta["ValueType"] == nil && meta["DictAggrandizement"] == nil {
			meta["ValueType"] = "Number"
		}
	}
}

// A V2 expression can preserve a native Calculate without taking a detour
// through Legacy's expression parser. The whole graph still has to match.
func (ctx *semanticImportContext) importCalculation(rec NativeActionRecord) (string, string, bool) {
	if !ctx.UsedProducerUUIDs[rec.UUID] || !ctx.hasOnlyAllowedExtraKeys(rec.Parameters, map[string]bool{
		"WFInput": true, "WFMathOperation": true, "WFMathOperand": true,
	}) {
		return "", "", false
	}
	var op = strVal(rec.Parameters["WFMathOperation"])
	switch op {
	case "×":
		op = "*"
	case "÷":
		op = "/"
	case "+", "-", "*", "/":
	default:
		return "", "", false
	}
	var left, leftOK = ctx.renderNumberOrAttachmentPair(rec.Parameters["WFInput"])
	var right, rightOK = ctx.renderNumberOrAttachmentPair(rec.Parameters["WFMathOperand"])
	if !leftOK || !rightOK {
		return "", "", false
	}
	return left.Legacy + " " + op + " " + right.Legacy, left.V2 + " " + op + " " + right.V2, true
}

// A V2-only plan must never lose a valid candidate merely because the Legacy
// serializer uses a different carrier, type, or control-flow representation.
func (ctx *semanticImportContext) verifyV2Import(plan *HybridImportPlan) (*HybridImportPlan, error) {
	retriedInputs := false
	for pass := 0; pass <= len(plan.Decisions)+1; pass++ {
		var compiled, err = ctx.ensureDialectCompilesCleanly(plan, false)
		if err != nil {
			return nil, err
		}
		if plistValuesStrictlyEqual(ctx.Doc.RawRoot, compiled) {
			ctx.promoteVerifiedCandidatesAndBuildLifecycle(plan)
			return plan, nil
		}
		if !retriedInputs && ctx.retryConditionInputs(plan, compiled) {
			retriedInputs = true
			continue
		}
		if !demoteMismatchedHybridActionsWithStage(ctx.Doc, plan, compiled, "WIRE_VERIFY_V2") {
			return nil, fmt.Errorf("hybrid V2 verification could not preserve the native workflow")
		}
		ctx.enforceAtomicRegions(plan)
	}
	return nil, fmt.Errorf("hybrid V2 verification did not converge")
}

// A polymorphic lookup can gain a coercion when used as a comparison
// operand. Try the existing native reference spelling before giving up
// the entire editable branch. The next pass verifies every action again.
func (ctx *semanticImportContext) retryConditionInputs(plan *HybridImportPlan, compiled map[string]any) bool {
	actions, _ := compiled["WFWorkflowActions"].([]any)
	if len(actions) != len(plan.Decisions) {
		return false
	}
	ctx.explicitConditionInput = true
	defer func() { ctx.explicitConditionInput = false }()
	changed := false
	for i, decision := range plan.Decisions {
		region := ctx.RegionsByIndex[i]
		if region == nil || region.Start != i || region.Kind != "conditional" || !isHybridNaturalClassification(decision.Classification) {
			continue
		}
		row, _ := actions[i].(map[string]any)
		params, _ := row["WFWorkflowActionParameters"].(map[string]any)
		original := ctx.Doc.Actions[i].Parameters
		if !plistValuesStrictlyEqual(params["WFInput"], original["WFInput"]) || !plistValuesStrictlyEqual(params["WFConditions"], original["WFConditions"]) {
			ctx.trySynthesizeConditionalRegion(region, plan)
			changed = changed || decision.V2Call != plan.Decisions[i].V2Call
		}
	}
	return changed
}

// Read tokens, not lines. Literal text mentioning a Legacy construct is data.
func usesLegacyImportSyntax(src string) bool {
	var lexer = syntax.NewLexer(source.NewFile("import", "import.cherri", 1, src))
	var prev, before syntax.Token
	for {
		var tok = lexer.NextToken()
		switch tok.Type {
		case syntax.TokenEOF:
			return false
		case syntax.TokenAtIdent, syntax.TokenError:
			return true
		case syntax.TokenFor:
			if before.Type == syntax.TokenRepeat && prev.Type == syntax.TokenIdent {
				return true
			}
		case syntax.TokenIdent:
			switch tok.Text {
			case "rawAction", "rawPlist", "rawRef", "const":
				return true
			}
		}
		before, prev = prev, tok
	}
}

// Only display labels and unused UUIDs can be discarded here. References
// still compare bijectively, including through containers and branch outputs.
func readableActionGraph(root map[string]any) map[string]any {
	var graph = deepClonePlistMap(root)
	var actions, _ = graph["WFWorkflowActions"].([]any)
	var used = make(map[string]struct{})
	collectActionReferencesRecursive(graph, used, make(map[string]struct{}))
	var stripLabels func(any)
	stripLabels = func(v any) {
		switch v := v.(type) {
		case []any:
			for _, child := range v {
				stripLabels(child)
			}
		case map[string]any:
			if v["Type"] == "ActionOutput" && v["OutputUUID"] != nil {
				delete(v, "OutputName")
			}
			for _, child := range v {
				stripLabels(child)
			}
		}
	}
	for _, row := range actions {
		var action, _ = row.(map[string]any)
		var params, _ = action["WFWorkflowActionParameters"].(map[string]any)
		delete(params, "CustomOutputName")
		if uuid, ok := params["UUID"].(string); ok {
			if _, referenced := used[uuid]; !referenced {
				delete(params, "UUID")
			}
		}
		stripLabels(params)
	}
	return graph
}

// Keep standalone text previews editable when compilation fills in a
// sparse editor header. Input surfaces and opaque fields still have to match.
func equivalentTextPreview(original, compiled map[string]any) bool {
	if original["WFWorkflowHasShortcutInputVariables"] == true {
		return false
	}
	types, _ := original["WFWorkflowTypes"].([]any)
	for _, surface := range types {
		if surface != "NCWidget" {
			return false
		}
	}
	for _, key := range []string{"WFWorkflowIcon", "WFWorkflowMinimumClientVersion", "WFWorkflowMinimumClientVersionString",
		"WFWorkflowHasShortcutInputVariables", "WFWorkflowHasOutputFallback", "WFWorkflowImportQuestions"} {
		if _, supplied := original[key]; !supplied {
			delete(compiled, key)
		}
	}
	for _, graph := range []map[string]any{original, compiled} {
		actions, _ := graph["WFWorkflowActions"].([]any)
		if len(actions) == 0 {
			return false
		}
		for _, row := range actions {
			action, _ := row.(map[string]any)
			switch action["WFWorkflowActionIdentifier"] {
			case "is.workflow.actions.gettext":
			case "is.workflow.actions.showresult":
				// Show Result converts a single output token to text. Keep
				// the entire reference, including any aggrandizements.
				params, _ := action["WFWorkflowActionParameters"].(map[string]any)
				token, _ := params["Text"].(map[string]any)
				value, _ := token["Value"].(map[string]any)
				if len(token) == 2 && token["WFSerializationType"] == "WFTextTokenAttachment" && value["Type"] == "ActionOutput" {
					params["Text"] = map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{
						"string": "\ufffc", "attachmentsByRange": map[string]any{"{0, 1}": value},
					}}
				}
			default:
				return false
			}
		}
		// The same ARGB value can be serialized as a signed 32-bit color.
		if icon, ok := graph["WFWorkflowIcon"].(map[string]any); ok {
			if n, ok := asSignedOrUnsignedInt(icon["WFWorkflowIconStartColor"]); ok && n.signed && n.sVal >= -1<<31 && n.sVal < 0 {
				icon["WFWorkflowIconStartColor"] = uint64(uint32(n.sVal))
			}
		}
		for _, key := range []string{"WFWorkflowTypes", "WFWorkflowInputContentItemClasses", "WFWorkflowName"} {
			delete(graph, key)
		}
	}
	return shortcutcompare.CompareDocumentsStrict(original, compiled).Equal
}

func readableV2Import(doc *NativeShortcutDocument, legacy string) (string, error) {
	// Prefer ordinary source without a provenance header when the compiler
	// reproduces the same graph. Parsing alone cannot detect a lost binding.
	if legacy != "" {
		if migrated, err := MigrateSemanticLegacySourceToV2Strict(legacy); err == nil && !usesLegacyImportSyntax(migrated) {
			if compiled, err := compileHybridSource(migrated, false); err == nil {
				original, rebuilt := readableActionGraph(doc.RawRoot), readableActionGraph(compiled)
				if shortcutcompare.CompareDocumentsStrict(original, rebuilt).Equal || equivalentTextPreview(original, rebuilt) {
					return migrated, nil
				}
			}
		}
	}
	var plan, err = PlanHybridImportForMode(doc, "v2")
	if err != nil {
		return "", err
	}
	return RenderHybridV2Source(doc, plan)
}
