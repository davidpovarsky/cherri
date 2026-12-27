package main

import (
	"fmt"
	"reflect"
	"strings"
)

// A request for V2 can use constructs that do not have an exact Legacy spelling.
// The shared, dual-verified entry point remains available to both-dialect callers.
func PlanHybridImportForMode(doc *NativeShortcutDocument, mode string) (*HybridImportPlan, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "legacy" && mode != "v2" {
		return nil, fmt.Errorf("invalid hybrid import mode %q: expected 'legacy' or 'v2'", mode)
	}
	if mode == "v2" && doc != nil {
		for _, rec := range doc.Actions {
			if rec.ControlFlowMode != nil || !rec.HadParametersKey || rec.Identifier == "is.workflow.actions.math" ||
				rec.Identifier == "is.workflow.actions.setvariable" || rec.Identifier == "is.workflow.actions.appendvariable" {
				return planSemanticImport(doc, nil, false, true)
			}
		}
	}
	var baseline, err = PlanHybridImport(doc)
	if err != nil || mode == "legacy" {
		return baseline, err
	}
	for _, decision := range baseline.Decisions {
		if decision.DemotionStage == "LEGACY_COMPILE" {
			// Availability and argument rules can differ by dialect.
			// Keep every natural action that already has a dual proof.
			candidate, err := planSemanticImport(doc, nil, false, true)
			if err == nil && candidate.NaturalVerifiedCount > baseline.NaturalVerifiedCount && preservesVerifiedHybridDecisions(baseline, candidate) {
				return candidate, nil
			}
			break
		}
	}
	return promoteV2NestedContainerImports(doc, baseline)
}

func promoteV2NestedContainerImports(doc *NativeShortcutDocument, baseline *HybridImportPlan) (*HybridImportPlan, error) {
	var indices []int
	for i, decision := range baseline.Decisions {
		if decision.Classification == "EXACT_NATIVE_FALLBACK" && hasNestedDictionaryField(doc.Actions[i].Parameters) {
			indices = append(indices, i)
		}
	}
	if len(indices) == 0 {
		return baseline, nil
	}

	var ctx, err = buildSemanticImportContext(doc, DefaultReverseActionRegistry(), false)
	if err != nil {
		return nil, err
	}
	// A second interpretation must agree with the original verified symbol graph.
	// An extension must never replace its already accepted identity bindings.
	if !reflect.DeepEqual(ctx.Symbols, baseline.Symbols) || !reflect.DeepEqual(ctx.SymbolProducers, baseline.SymbolProducers) {
		return baseline, nil
	}
	ctx.v2NestedContainers = true
	var candidate = cloneHybridPlan(baseline)
	candidate.VerificationMode = "v2"
	var additions = 0
	for _, index := range indices {
		if !ctx.nestedDictionaryNameIsEditable(doc.Actions[index]) {
			continue
		}
		ctx.trySynthesizeSingleAction(index, doc.Actions[index], candidate)
		if candidate.Decisions[index].Classification == "NATURAL_CANDIDATE" {
			// This expression has no Legacy natural proof. Keep its exact original
			// fallback in the paired field, and reject Legacy rendering of this plan.
			candidate.Decisions[index].LegacyCall = baseline.Decisions[index].LegacyCall
			additions++
		}
	}
	if additions == 0 {
		return baseline, nil
	}

	ctx.rejectUnseededForwardActionOutputCandidates(candidate)
	ctx.captureCandidateSnapshot(candidate)
	ctx.enforceAtomicRegionsWithStage(candidate, "ATOMIC_REGION", "V2_EXTENSION_ATOMIC_REGION")
	ctx.postAtomicActionCnt = countActiveNaturalCandidates(candidate)
	if !preservesVerifiedHybridDecisions(baseline, candidate) {
		return baseline, nil
	}
	recountHybridPlanStats(candidate)

	// The existing renderer compiles the complete workflow and compares its exact
	// typed native tree. No carrier, scalar, order or header normalization is added.
	if _, err = RenderAndVerifyHybrid(doc, candidate, false); err != nil {
		return baseline, nil
	}
	if !preservesVerifiedHybridDecisions(baseline, candidate) {
		return baseline, nil
	}
	additions = 0
	for _, index := range indices {
		if isHybridNaturalClassification(candidate.Decisions[index].Classification) {
			additions++
		}
	}
	if additions == 0 {
		return baseline, nil
	}

	ctx.promoteVerifiedCandidatesAndBuildLifecycle(candidate)
	return candidate, nil
}

func preservesVerifiedHybridDecisions(baseline, candidate *HybridImportPlan) bool {
	if len(baseline.Decisions) != len(candidate.Decisions) {
		return false
	}
	for i, decision := range baseline.Decisions {
		if decision.Classification == "NATURAL_VERIFIED" && !reflect.DeepEqual(decision, candidate.Decisions[i]) {
			return false
		}
	}
	return true
}

// Only a typed native Dictionary field activates this extension. An ordinary
// dictionary with similarly named data keys is not itself a container contract.
func hasNestedDictionaryField(value any) bool {
	switch value := value.(type) {
	case map[string]any:
		if kind, ok := provInt(value["WFItemType"]); ok && kind == 1 {
			if field, ok := value["WFValue"].(map[string]any); ok {
				if field["WFSerializationType"] == "WFDictionaryFieldValue" {
					return true
				}
			}
		}
		for _, child := range value {
			if hasNestedDictionaryField(child) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if hasNestedDictionaryField(child) {
				return true
			}
		}
	}
	return false
}

func (ctx *semanticImportContext) renderV2NestedDictionaryPair(value map[string]any) (semanticExprPair, bool) {
	if !ctx.v2NestedContainers || len(value) != 2 || value["WFSerializationType"] != "WFDictionaryFieldValue" {
		return semanticExprPair{}, false
	}
	var body, ok = value["Value"].(map[string]any)
	if !ok || len(body) != 1 {
		return semanticExprPair{}, false
	}
	var items, hasItems = body["WFDictionaryFieldValueItems"].([]any)
	if !hasItems {
		return semanticExprPair{}, false
	}
	for _, raw := range items {
		var item, ok = raw.(map[string]any)
		if !ok || len(item) != 3 {
			return semanticExprPair{}, false
		}
		if _, ok := item["WFKey"]; !ok {
			return semanticExprPair{}, false
		}
		if _, ok := item["WFValue"]; !ok {
			return semanticExprPair{}, false
		}
		if _, ok := item["WFItemType"]; !ok {
			return semanticExprPair{}, false
		}
	}
	return ctx.renderStrictSortedDictionaryPair(value)
}

func validateHybridPlanVerificationMode(plan *HybridImportPlan, legacy bool) error {
	switch plan.VerificationMode {
	case "":
		return nil
	case "v2":
		if !legacy {
			return nil
		}
		return fmt.Errorf("V2-specific hybrid plan cannot be rendered as Legacy; request a separate Legacy plan")
	default:
		return fmt.Errorf("unknown hybrid verification mode %q", plan.VerificationMode)
	}
}

func hybridFinalVerificationStage(plan *HybridImportPlan) string {
	if plan.VerificationMode == "v2" {
		return "FINAL_V2_VERIFY"
	}
	return "FINAL_DUAL_VERIFY"
}

// The native producer's name must survive a later literal edit without the
// action's semantic-hash overlay. The existing bound-name path can represent
// a nonempty custom name, or omission when the producer and consumers omit it.
// Explicit empty names and absent producers with named consumers stay exact.
func (ctx *semanticImportContext) nestedDictionaryNameIsEditable(rec NativeActionRecord) bool {
	if rec.Identifier != "is.workflow.actions.dictionary" {
		return true
	}
	var symbol, found = ctx.UUIDToSymbol[rec.UUID]
	if !found || symbol == "" {
		return false
	}
	var binding, foundBinding = ctx.Symbols[symbol]
	if !foundBinding {
		return false
	}
	var outputName, stringName = binding["OutputName"].(string)
	var hasOutputName, booleanPresence = binding["HasOutputName"].(bool)
	if !stringName || !booleanPresence {
		return false
	}
	if !hasOutputName {
		outputName = ""
	} else if outputName == "" {
		outputName = symbol
	}
	var rawCustomName, customPresent = rec.Parameters["CustomOutputName"]
	if !customPresent {
		return outputName == ""
	}
	var customName, validName = rawCustomName.(string)
	return validName && customName != "" && customName == outputName
}
