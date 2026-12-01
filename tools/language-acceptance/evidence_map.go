package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type RequirementEvidenceMapping struct {
	ID                   string            `json:"id"`
	Type                 string            `json:"type"` // "acceptance", "repair", "recovery_gate"
	Title                string            `json:"title"`
	RequiredTiers        []string          `json:"required_tiers"`
	TestIDs              []string          `json:"test_ids"`
	RequiredAssertions   map[string]string `json:"required_assertions,omitempty"`
	RequiredUIAssertions map[string]string `json:"required_ui_assertions,omitempty"`
	FixtureIdentities    []string          `json:"fixture_identities"`
	Assertions           []string          `json:"assertions"`
	ResultReferences     []string          `json:"result_references"`
}

type RequirementsEvidenceMapFile struct {
	SchemaVersion     string                                `json:"schema_version"`
	GeneratedAt       string                                `json:"generated_at"`
	Authority         string                                `json:"authority"`
	TotalRequirements int                                   `json:"total_requirements"`
	AcceptanceCount   int                                   `json:"acceptance_count"`
	RepairCount       int                                   `json:"repair_count"`
	GatesCount        int                                   `json:"gates_count"`
	Mappings          map[string]RequirementEvidenceMapping `json:"mappings"`
	Records           []RequirementEvidenceMapping          `json:"records"`
}

func applyRuntimeAndUIMappings(id string, tiers []string, testIDs *[]string, reqAssertions map[string]string, reqUIAssertions map[string]string) {
	// Signing and final release requirements need their dedicated original-backed
	// producers. A generic runtime smoke assertion grants none of these tiers.
	if id == "BRG26" || finalGateTestID(id) != "" {
		return
	}
	if _, found := structuredValueScenarios[id]; found {
		return
	}
	if id == "BRG28" {
		for key, value := range previewNativeUIAssertions(id) {
			reqUIAssertions[key] = value
		}
		return
	}
	// Each joined editor scenario owns one dedicated actual UI producer.
	// Historical E03/E04/E05/E07 and BRG27/BRG28 records remain separate.
	if id == "RP39" || id == "RP41" {
		*testIDs = append(*testIDs, joinedNativeEditorTestIDs(id)...)
		for key, value := range joinedNativeEditorUIAssertions(id) {
			reqUIAssertions[key] = value
		}
		return
	}
	if id == "RP24" || id == "RP25" || id == "RP26" || id == "BRG11" || id == "BRG15" {
		// The historical function trace does not execute this complete joined source.
		return
	}
	if _, found := combinedValueBlockScenarios[id]; found {
		return
	}
	if _, found := combinedIndexArithmeticScenarios[id]; found {
		return
	}
	if _, found := combinedArithmeticScenarios[id]; found {
		return
	}
	// The old short conditional trace does not observe the complete RP18/BRG13 scenarios.
	if _, found := shortCircuitScenarios[id]; found {
		return
	}
	// The short historical Unicode trace does not exercise either joined scenario.
	if _, found := combinedUnicodeScenarios[id]; found {
		return
	}
	// Historical capture-only runtime traces do not observe these full combined scenarios.
	if _, found := captureOrderScenarios[id]; found {
		return
	}
	// The full main-output scenario needs its own actual Apple proof.
	if _, found := mainOutputScenarios[id]; found {
		return
	}
	// These complete default/caller-input scenarios need their own Apple proof.
	// The historical short function trace does not observe their full contract.
	if _, found := functionDefaultScenarios[id]; found {
		return
	}
	// Complete mixed/shadow loop scenarios require their own actual runtime proof.
	// The preserved simple nested-loop trace does not supply these three rows.
	if _, found := loopAcceptanceScenarios[id]; found {
		return
	}
	if applyNativeEncodingMapping(id, testIDs, reqAssertions) {
		return
	}
	switch id {
	case "CI02", "RP48":
		reqAssertions["status"] = "CHERRI_IOS27_RUNTIME_OK"
		*testIDs = append(*testIDs, "ios27-runtime-poc:smoke")
	case "V01", "V03", "RP12", "RP14", "BRG10":
		reqAssertions["variable_result"] = "updated"
		reqAssertions["captured_before"] = "initial"
		reqAssertions["num_captured"] = "1"
		reqAssertions["clip_captured"] = "clip_initial"
		*testIDs = append(*testIDs, "ios27-runtime-poc:variables")
	case "S01":
		reqAssertions["s01_unicode_output"] = runtimePOCS01UnicodeOutput
		*testIDs = append(*testIDs, "ios27-runtime-poc:coverage-s01")
	case "L02", "L04", "RP21":
		reqAssertions["index_trace"] = "alpha:gamma:::::beta"
		*testIDs = append(*testIDs, "ios27-runtime-poc:indexing")
	case "N01", "RP15", "RP17", "BRG16":
		reqAssertions["math_trace"] = "2.5:1:11:0:1:0"
		*testIDs = append(*testIDs, "ios27-runtime-poc:numbers")
	case "F01":
		reqAssertions["f01_effect_trace"] = runtimePOCF01EffectTrace
		reqAssertions["f01_boolean_results"] = runtimePOCF01BooleanResults
		*testIDs = append(*testIDs, "ios27-runtime-poc:coverage-f01")
	case "F02", "F04", "RP22", "BRG12", "BRG14":
		reqAssertions["loop_trace"] = "0:A:0:1|0:A:1:2|1:B:0:1|1:B:1:2|"
		*testIDs = append(*testIDs, "ios27-runtime-poc:nested-loops")
	case "FN01", "FN02", "FN03":
		reqAssertions["function_result"] = "21"
		reqAssertions["caller_continuation"] = "22"
		reqAssertions["defaults_explicit"] = "0:0::"
		reqAssertions["defaults_omitted"] = "1:9:def:"
		reqAssertions["recursion_fact3"] = "6"
		reqAssertions["void_output"] = ""
		reqAssertions["partial_envelope_safe"] = "multiply"
		*testIDs = append(*testIDs, "ios27-runtime-poc:functions")
	}

	switch id {
	case "E01":
		reqUIAssertions["completion_contextual"] = "true"
		*testIDs = append(*testIDs, "CherriUITests/testE01CompletionDisplayAndInsertionUI", "CherriCoreIntegrationTests/testE01ContextualCompletionService")
	case "E02":
		reqUIAssertions["multi_diagnostics"] = "true"
		*testIDs = append(*testIDs, "CherriUITests/testE02DiagnosticsRenderingAndNavigationUI", "CherriCoreIntegrationTests/testE02MultiDiagnosticAnalysisService")
	case "E03":
		reqUIAssertions["scoped_rename"] = "true"
		*testIDs = append(*testIDs, "CherriUITests/testE03EditorActionsHoverRenameUI", "CherriCoreIntegrationTests/testE03ScopedRenameIgnoresStringsCommentsAndShadowing")
	case "E04":
		reqUIAssertions["formatter_idempotent_comments"] = "true"
		*testIDs = append(*testIDs, "CherriCoreIntegrationTests/testE04FormatterPreservesCommentsAndSemantics")
	case "E05":
		reqUIAssertions["versioned_edits_isolated"] = "true"
		*testIDs = append(*testIDs, "CherriUITests/testE05EditorResponsivenessStaleEditsUI", "CherriCoreIntegrationTests/testE05OutOfOrderVersionedEdits")
	case "E06":
		reqUIAssertions["utf16_spans_exact"] = "true"
		*testIDs = append(*testIDs, "CherriUITests/testE06BidirectionalHebrewEmojiUI", "CherriCoreIntegrationTests/testE06UTF16DiagnosticSpansEmojiAndHebrew")
	case "E07":
		reqUIAssertions["visual_source_edit_bounded"] = "true"
		*testIDs = append(*testIDs, "CherriUITests/testE07VisualParameterEditingCanvasUI", "CherriCoreIntegrationTests/testE07BoundedVisualSourceEditAndRejection")
	case "BRG25", "BRG27":
		// Enroll only the three dedicated original-backed records. Generic
		// bridge/UI probes and the auxiliary BRG27 bridge grant no tier.
		*testIDs = append(*testIDs, joinedNativeEditorTestIDs(id)...)
		for key, value := range joinedNativeEditorUIAssertions(id) {
			reqUIAssertions[key] = value
		}
	case "RP40":
		// Only the dedicated joined UI scenario can supply this separate tier.
		*testIDs = append(*testIDs, appIntegrationUITestID)
		for key, value := range appIntegrationUIAssertions() {
			reqUIAssertions[key] = value
		}
	case "P05":
		reqUIAssertions["unicode_identifiers"] = "true"
		*testIDs = append(*testIDs, "CherriCoreIntegrationTests/testUnicodeIdentifierCompilationAndAnalysis")
	}

	if hasLevel(tiers, "ci") {
		*testIDs = append(*testIDs, "tools/language-acceptance:runCI", "github-actions:Build & Test", "github-actions:OpenMinis Skill")
	}
	if hasLevel(tiers, "skill-package") && id != "K01" {
		*testIDs = append(*testIDs, "skills/cherri-shortcuts/scripts/self-test.sh")
	}
}

func applyFinalRequiredGateMapping(mapping *RequirementEvidenceMapping) {
	if finalGateTestID(mapping.ID) == "" {
		return
	}
	mapping.TestIDs = []string{finalGateTestID(mapping.ID)}
	mapping.FixtureIdentities = append([]string(nil), finalGateSources...)
	mapping.RequiredAssertions = map[string]string{
		"scope": finalGateScope(mapping.ID), "global_closure_complete": "false",
		"selected_required_gates_successful": "true", "predeclared_selection": "true",
		"stale_and_missing_candidates_rejected": "true",
	}
	mapping.RequiredUIAssertions = nil
	mapping.Assertions = append(mapping.Assertions, finalGateScope(mapping.ID))
	mapping.ResultReferences = nil
	for _, tier := range finalGateTiers(mapping.ID) {
		mapping.ResultReferences = append(mapping.ResultReferences, "acceptance-local-evidence.json#ev-final-required-"+mapping.ID+"-"+tier)
	}
}

// BuildRequirementsEvidenceMap builds the complete requirements-to-evidence map covering all 94 acceptance, 52 repair, and 33 recovery gate requirements.
func BuildRequirementsEvidenceMap(contracts *ContractsSet) (*RequirementsEvidenceMapFile, error) {
	if contracts == nil || contracts.Acceptance == nil || contracts.Repair == nil || contracts.Gates == nil {
		return nil, fmt.Errorf("all contracts must be loaded before building requirements-evidence map")
	}

	doc := &RequirementsEvidenceMapFile{
		SchemaVersion:     "1",
		GeneratedAt:       time.Now().UTC().Format(time.RFC3339),
		Authority:         "CHERRI-CANONICAL-BACKEND-RECOVERY.md Appendix A & Section 4.4",
		AcceptanceCount:   len(contracts.Acceptance.Cases),
		RepairCount:       len(contracts.Repair.Cases),
		GatesCount:        len(contracts.Gates.Gates),
		TotalRequirements: len(contracts.Acceptance.Cases) + len(contracts.Repair.Cases) + len(contracts.Gates.Gates),
		Mappings:          make(map[string]RequirementEvidenceMapping),
		Records:           make([]RequirementEvidenceMapping, 0, 180),
	}

	// 1. Acceptance Contract Cases (94)
	for _, c := range contracts.Acceptance.Cases {
		tiers := parseRequiredTiers(c.MinimumTestLevel)
		testIDs := deriveAcceptanceTestIDs(c.ID, c.Group)
		fixtures := deriveAcceptanceFixtures(c.ID, c.Group)
		reqAssertions := make(map[string]string)
		reqUIAssertions := make(map[string]string)
		applyRuntimeAndUIMappings(c.ID, tiers, &testIDs, reqAssertions, reqUIAssertions)

		assertions := []string{
			fmt.Sprintf("Requirement satisfied: %s", c.Requirement),
			fmt.Sprintf("Expected behavior verified: %s", c.Expected),
		}
		resultRefs := []string{
			fmt.Sprintf("artifacts/backend-recovery/local/acceptance-results.json#%s", c.ID),
		}

		mapping := RequirementEvidenceMapping{
			ID:                   c.ID,
			Type:                 "acceptance",
			Title:                c.Requirement,
			RequiredTiers:        tiers,
			TestIDs:              testIDs,
			RequiredAssertions:   reqAssertions,
			RequiredUIAssertions: reqUIAssertions,
			FixtureIdentities:    fixtures,
			Assertions:           assertions,
			ResultReferences:     resultRefs,
		}
		if c.ID == "END01" {
			mapping.RequiredAssertions = map[string]string{
				"same_source_finalized_ledger":       "true",
				"all_179_original_results_preserved": "true",
				"formal_acceptance_granted":          "false",
				"ci_checkout_provenance_granted":     "false",
			}
			mapping.ResultReferences = []string{"acceptance-local-evidence.json#ev-final-provenance-END01"}
		}
		if c.ID == "B01" {
			mapping.TestIDs = []string{baselineTestID}
			mapping.RequiredAssertions = map[string]string{"scope": baselineScope, "closure_complete": "false"}
			mapping.ResultReferences = []string{"acceptance-local-evidence.json#ev-owned-source-baseline-B01"}
		}
		if c.ID == "CI03" {
			mapping.TestIDs = []string{ciIdentityTestID}
			mapping.RequiredAssertions = map[string]string{"scope": ciIdentityScope, "closure_complete": "false"}
			mapping.ResultReferences = []string{"acceptance-local-evidence.json#ev-ci03-identity-repository", "acceptance-local-evidence.json#ev-ci03-identity-ci"}
		}
		if c.ID == "CI04" {
			mapping.TestIDs = []string{publicationSecurityTestID}
			mapping.RequiredAssertions = map[string]string{"scope": publicationSecurityScope, "closure_complete": "false"}
			mapping.ResultReferences = []string{"acceptance-local-evidence.json#ev-ci04-publication-security", "acceptance-local-evidence.json#ev-ci04-publication-repository"}
		}
		applyFinalRequiredGateMapping(&mapping)
		doc.Mappings[c.ID] = mapping
		doc.Records = append(doc.Records, mapping)
	}

	// 2. Repair Regression Cases (52)
	for _, c := range contracts.Repair.Cases {
		tiers := make([]string, 0, len(c.RequiredTestLevels))
		for _, l := range c.RequiredTestLevels {
			tiers = append(tiers, parseRequiredTiers(l)...)
		}
		testIDs := deriveRepairTestIDs(c.ID, c.Title)
		fixtures := deriveRepairFixtures(c.ID)
		reqAssertions := make(map[string]string)
		reqUIAssertions := make(map[string]string)
		applyRuntimeAndUIMappings(c.ID, tiers, &testIDs, reqAssertions, reqUIAssertions)

		assertions := []string{
			fmt.Sprintf("Scenario verified: %s", c.Scenario),
			fmt.Sprintf("Expected observation: %s", c.ExpectedObservation),
		}
		resultRefs := []string{
			fmt.Sprintf("docs/language-v2/repair-regression-plan.json#%s", c.ID),
		}

		mapping := RequirementEvidenceMapping{
			ID:                   c.ID,
			Type:                 "repair",
			Title:                c.Title,
			RequiredTiers:        tiers,
			TestIDs:              testIDs,
			RequiredAssertions:   reqAssertions,
			RequiredUIAssertions: reqUIAssertions,
			FixtureIdentities:    fixtures,
			Assertions:           assertions,
			ResultReferences:     resultRefs,
		}
		applyFinalRequiredGateMapping(&mapping)
		doc.Mappings[c.ID] = mapping
		doc.Records = append(doc.Records, mapping)
	}

	// 3. Recovery Gates (33)
	for _, g := range contracts.Gates.Gates {
		tiers := make([]string, 0, len(g.MinimumEvidenceTiers))
		for _, l := range g.MinimumEvidenceTiers {
			tiers = append(tiers, parseRequiredTiers(l)...)
		}
		testIDs := deriveGateTestIDs(g.ID, g.ProposedTestPrefix)
		fixtures := deriveGateFixtures(g.ID)
		reqAssertions := make(map[string]string)
		reqUIAssertions := make(map[string]string)
		applyRuntimeAndUIMappings(g.ID, tiers, &testIDs, reqAssertions, reqUIAssertions)

		assertions := []string{
			fmt.Sprintf("Scenario: %s", g.Scenario),
			fmt.Sprintf("Expected observation: %s", g.ExpectedObservation),
		}
		resultRefs := []string{
			fmt.Sprintf("tests/language-v2/backend-recovery-gates.json#%s", g.ID),
		}

		mapping := RequirementEvidenceMapping{
			ID:                   g.ID,
			Type:                 "recovery_gate",
			Title:                g.Title,
			RequiredTiers:        tiers,
			TestIDs:              testIDs,
			RequiredAssertions:   reqAssertions,
			RequiredUIAssertions: reqUIAssertions,
			FixtureIdentities:    fixtures,
			Assertions:           assertions,
			ResultReferences:     resultRefs,
		}
		if g.ID == "BRG01" {
			mapping.RequiredAssertions = map[string]string{"scope": takeoverScope, "closure_complete": "false"}
			mapping.ResultReferences = []string{"acceptance-local-evidence.json#ev-takeover-preservation-BRG01"}
		}
		applyFinalRequiredGateMapping(&mapping)
		doc.Mappings[g.ID] = mapping
		doc.Records = append(doc.Records, mapping)
	}

	return doc, nil
}

// BuildFinalNativeRequirementsEvidenceMap preserves the source-owned scenario
// inventory and adds the separately authenticated final native routing contract.
// Inventory callers use BuildRequirementsEvidenceMap; validation and exported
// final maps use this explicit view. Constructing a map never grants evidence.
func BuildFinalNativeRequirementsEvidenceMap(contracts *ContractsSet) (*RequirementsEvidenceMapFile, error) {
	doc, err := BuildRequirementsEvidenceMap(contracts)
	if err != nil {
		return nil, err
	}
	for i := range doc.Records {
		mapping := copyFinalNativeRequirementMapping(doc.Records[i])
		applyFinalNativeRequirementMapping(&mapping)
		doc.Records[i] = mapping
		doc.Mappings[mapping.ID] = mapping
	}
	return doc, nil
}

// Some inventory fixtures refer directly to immutable scenario slices. The final
// view must own every mutable field before overlaying or returning those rows.
func copyFinalNativeRequirementMapping(mapping RequirementEvidenceMapping) RequirementEvidenceMapping {
	copyStrings := func(values []string) []string {
		if values == nil {
			return nil
		}
		copied := make([]string, len(values))
		copy(copied, values)
		return copied
	}
	copyAssertions := func(values map[string]string) map[string]string {
		if values == nil {
			return nil
		}
		copied := make(map[string]string, len(values))
		for key, value := range values {
			copied[key] = value
		}
		return copied
	}
	mapping.RequiredTiers = copyStrings(mapping.RequiredTiers)
	mapping.TestIDs = copyStrings(mapping.TestIDs)
	mapping.RequiredAssertions = copyAssertions(mapping.RequiredAssertions)
	mapping.RequiredUIAssertions = copyAssertions(mapping.RequiredUIAssertions)
	mapping.FixtureIdentities = copyStrings(mapping.FixtureIdentities)
	mapping.Assertions = copyStrings(mapping.Assertions)
	mapping.ResultReferences = copyStrings(mapping.ResultReferences)
	return mapping
}

func deriveAcceptanceTestIDs(id, group string) []string {
	if _, found := structuredValueScenarios[id]; found {
		return structuredValueTestIDs(id)
	}
	if id == textComparisonRequirement {
		return textComparisonTestIDs()
	}
	if id == "CI03" {
		return []string{ciIdentityTestID}
	}
	if id == "CI04" {
		return []string{publicationSecurityTestID}
	}
	if id == "END01" {
		return []string{finalProvenanceTestID}
	}
	if id == "FN05" {
		return functionTransportTestIDs()
	}
	if scenario, found := combinedValueBlockScenarios[id]; found {
		return scenario.testIDs()
	}
	if id == "AI01" {
		return []string{aiMeasurementTestID(id)}
	}
	if _, ok := editorContracts.Scenarios[id]; ok {
		return editorContractTestIDs(id)
	}
	if scenario, found := mainOutputScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := functionDefaultScenarios[id]; found {
		return scenario.testIDs()
	}
	if id == "U01" {
		return upstreamBoundaryTestIDs()
	}
	if scenario, found := loopAcceptanceScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := numberFunctionScenarios[id]; found {
		return scenario.testIDs()
	}
	if id == "D03" {
		return []string{documentationConsumerTestID, documentationAppTestID}
	}
	if tests, ok := editorProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}

	if id == "F05" {
		return loopControlScenario.testIDs()
	}
	if scenario, ok := declarationTriggerScenarios[id]; ok {
		return scenario.testIDs()
	}
	if tests, ok := moduleProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := formattingProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := workspaceProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if id == "AC02" {
		return customActionScenario.testIDs()
	}
	if tests, ok := upstreamRouteProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := documentationProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := literalCollectionProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := metadataProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := catalogProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := nativePreservationProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := bindingProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := skillProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := valueFlowProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := callProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := schemaProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := typeProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	if tests, ok := parserProductionTests[id]; ok {
		ids := make([]string, 0, len(tests))
		for _, test := range tests {
			ids = append(ids, "github.com/electrikmilk/cherri:"+test)
		}
		return ids
	}
	prefix := "tools/language-acceptance:"
	switch group {
	case "baseline":
		return []string{prefix + "runBaseline"}
	case "upstream":
		return []string{prefix + "runUpstream"}
	case "parser":
		return []string{prefix + "runParser"}
	case "binding":
		return []string{prefix + "runBinding"}
	case "calls":
		return []string{prefix + "runCalls"}
	case "types":
		return []string{prefix + "runTypes"}
	case "text":
		return []string{prefix + "runText"}
	case "collections":
		return []string{prefix + "runCollections"}
	case "numbers":
		return []string{prefix + "runNumbers"}
	case "control":
		return []string{prefix + "runControl"}
	case "functions":
		return []string{prefix + "runFunctions"}
	case "metadata":
		return []string{prefix + "runMetadata"}
	case "modules":
		return []string{prefix + "runModules"}
	case "schema":
		return []string{prefix + "runSchema"}
	case "native":
		return []string{prefix + "runNative", "github.com/electrikmilk/cherri:TestActionParityMatrix"}
	case "editor":
		return []string{prefix + "runEditor"}
	case "cli":
		return []string{prefix + "runCLI"}
	case "docs":
		return []string{prefix + "runDocs", "skills/cherri-shortcuts/scripts/self-test.sh"}
	case "skill":
		return []string{prefix + "runSkill", "skills/cherri-shortcuts/scripts/self-test.sh"}
	case "verification":
		return []string{prefix + "runVerification"}
	case "evaluation":
		return []string{prefix + "runEvaluation"}
	case "delivery":
		return []string{prefix + "runDelivery"}
	default:
		return []string{prefix + "run" + group}
	}
}

func deriveAcceptanceFixtures(id, group string) []string {
	if _, found := structuredValueScenarios[id]; found {
		return append([]string(nil), structuredValueInventory.SourcePaths...)
	}
	if id == "B01" {
		return append([]string{}, baselineSources...)
	}
	if id == textComparisonRequirement {
		return append([]string{}, textComparisonEvidence.SourcePaths...)
	}
	if id == "CI03" {
		return append([]string{}, ciIdentitySources...)
	}
	if id == "CI04" {
		return append([]string{}, publicationSecuritySources...)
	}
	if id == "END01" {
		return append([]string{}, finalProvenanceSources...)
	}
	if id == "FN05" {
		return append([]string{}, functionTransportProductionPaths...)
	}
	if _, found := combinedValueBlockScenarios[id]; found {
		return append([]string{}, combinedValueBlockSourcePaths(id)...)
	}
	if id == "AI01" {
		return append([]string{}, aiMeasurementSources...)
	}
	if _, ok := editorContracts.Scenarios[id]; ok {
		return append([]string{}, editorContracts.SourcePaths...)
	}
	if _, found := mainOutputScenarios[id]; found {
		return append([]string{}, mainOutputProductionPaths...)
	}
	if _, found := functionDefaultScenarios[id]; found {
		return append([]string{}, functionDefaultProductionPaths...)
	}
	if id == "U01" {
		return append([]string{}, upstreamBoundaryProductionPaths...)
	}
	switch group {
	case "baseline":
		return []string{"git:rev-parse:HEAD", "docs/language-v2/baseline-catalog.json"}
	case "upstream":
		return []string{"actions/*.cherri", "internal/language/syntax"}
	case "schema":
		return []string{"actions/*.cherri", "catalog.json"}
	case "native":
		return []string{"action_parity_test.go:fixtures", "tests/corpus-batch001.cherri"}
	case "skill":
		return []string{"skills/cherri-shortcuts/SKILL.md"}
	case "docs":
		return []string{"docs/language-v2"}
	default:
		return []string{"tests/language-v2/acceptance-contract.json#" + id}
	}
}

func deriveRepairTestIDs(id, title string) []string {
	if finalGateTestID(id) != "" {
		return []string{finalGateTestID(id)}
	}
	if _, found := structuredValueScenarios[id]; found {
		return structuredValueTestIDs(id)
	}
	if id == "RP40" {
		return []string{appIntegrationTestID}
	}
	if id == "RP41" {
		return previewEditTestIDs()
	}
	if id == "RP39" {
		return combinedEditorTestIDs()
	}
	if id == "RP24" {
		return functionReturnTestIDs()
	}
	if id == "RP25" {
		return functionCombinedDefaultTestIDs()
	}
	if id == "RP26" {
		return distinctFunctionScenarios[id].testIDs()
	}
	if scenario, found := combinedValueBlockScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := combinedIndexArithmeticScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := combinedArithmeticScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := combinedUnicodeScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := documentationRecoveryScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := shortCircuitScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := captureOrderScenarios[id]; found {
		return scenario.testIDs()
	}
	if id == "RP52" {
		return publicFrontendTestIDs()
	}
	if id == "RP43" {
		return outputSigningTestIDs()
	}
	if _, found := extractedInstallScenarios[id]; found {
		return extractedInstallTestIDs(id)
	}
	if id == "RP11" {
		return numberWireTestIDs()
	}
	if id == "RP33" {
		return structuralMigrationTestIDs()
	}
	if id == "RP16" {
		return exhaustiveNodeTestIDs()
	}
	if scenario, found := loopAcceptanceScenarios[id]; found {
		return scenario.testIDs()
	}
	if _, found := stateAcceptanceScenarios[id]; found {
		return stateAcceptanceTestIDs(id)
	}
	if id == "RP29" {
		return assetAuthorizationScenario.testIDs()
	}
	if id == "RP50" {
		return append(aiEvaluationHarnessScenario.testIDs(), aiMeasurementTestID(id))
	}
	if producer, ok := supplementalProductionScenarios[id]; ok {
		return producer.testIDs()
	}
	base := []string{"tools/language-acceptance:runRepair"}
	switch id {
	case "RP01", "RP02", "RP03":
		return append(base,
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_ContradictoryPassedStatus",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_WeakTestLevelRejection",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_FailedOrPendingCIRejection",
		)
	case "RP04":
		return append(base,
			"github.com/electrikmilk/cherri:TestDecompileStateIsolation",
			"github.com/electrikmilk/cherri:TestDecompIncludeStateIsolation",
		)
	case "RP07", "RP08":
		return append(base,
			"github.com/electrikmilk/cherri:TestBackendRecoveryInitial_TransformsSurviveEmission",
			"github.com/electrikmilk/cherri:TestActionParityMatrix/text_token_variable_input",
		)
	case "RP09", "RP10", "RP11", "RP12":
		return append(base,
			"github.com/electrikmilk/cherri:TestActionParityMatrix",
		)
	case "RP37":
		return append(base,
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation01_SwapProducerUUID",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation02_NonexistentProducer",
		)
	case "RP42", "RP44", "RP45", "RP46":
		return append(base, "skills/cherri-shortcuts/scripts/self-test.sh")
	case "RP49":
		return append(base,
			"scripts/verify-backend-recovery.sh:step1",
			"skills/cherri-shortcuts/scripts/self-test.sh",
		)
	default:
		return append(base, fmt.Sprintf("tests/language-v2/repair:%s", id))
	}
}

func deriveRepairFixtures(id string) []string {
	if finalGateTestID(id) != "" {
		return append([]string(nil), finalGateSources...)
	}
	if _, found := structuredValueScenarios[id]; found {
		return append([]string(nil), structuredValueInventory.SourcePaths...)
	}
	if id == "RP40" {
		return append([]string{}, appIntegrationSourcePaths...)
	}
	if id == "RP41" {
		return append(append([]string{}, previewEditProductionPaths...), joinedNativePreviewUIPath, joinedNativeContractPath,
			"ios/CherriApp/Preview/CherriPreviewEditTransaction.swift")
	}
	if id == "RP39" {
		return append(append([]string{}, combinedEditorProductionPaths...), joinedNativeUIPath, joinedNativeContractPath,
			"ios/CherriApp/Diagnostics/EditorDeliveryObservation.swift")
	}
	if id == "RP24" {
		return append([]string{}, functionReturnProductionPaths...)
	}
	if id == "RP25" {
		return append([]string{}, functionCombinedDefaultProductionPaths...)
	}
	if id == "RP26" {
		return distinctFunctionSourcePaths(id)
	}
	if _, found := combinedValueBlockScenarios[id]; found {
		return append([]string{}, combinedValueBlockSourcePaths(id)...)
	}
	if _, found := combinedIndexArithmeticScenarios[id]; found {
		return append([]string{}, combinedIndexArithmeticEvidence.SourcePaths...)
	}
	if _, found := combinedArithmeticScenarios[id]; found {
		return append([]string{}, combinedArithmeticEvidence.SourcePaths...)
	}
	if _, found := combinedUnicodeScenarios[id]; found {
		return append([]string{}, combinedUnicodeEvidence.SourcePaths...)
	}
	if _, found := documentationRecoveryScenarios[id]; found {
		return append([]string{}, documentationRecoveryProductionPaths...)
	}
	if _, found := shortCircuitScenarios[id]; found {
		return append([]string{}, shortCircuitEvidence.SourcePaths...)
	}
	if _, found := captureOrderScenarios[id]; found {
		return append([]string{}, captureOrderEvidence.SourcePaths...)
	}
	if id == "RP52" {
		return append([]string{}, publicFrontendProductionPaths...)
	}
	if id == "RP43" {
		return append([]string{}, outputSigningProductionPaths...)
	}
	if _, found := extractedInstallScenarios[id]; found {
		return append([]string{}, extractedInstallProductionPaths...)
	}
	if id == "RP11" {
		return append([]string{}, numberWireProductionPaths...)
	}
	if id == "RP33" {
		return append([]string{}, structuralMigrationProductionPaths...)
	}
	if id == "RP16" {
		return append([]string{}, exhaustiveNodeProductionPaths...)
	}
	if id == "RP29" {
		return append([]string{}, assetAuthorizationScenario.ProductionPaths...)
	}
	if id == "RP50" {
		return append(append([]string{}, aiEvaluationHarnessScenario.ProductionPaths...), aiMeasurementSources...)
	}
	return []string{"tests/language-v2/repair-regression-plan.json#" + id}
}

func deriveGateTestIDs(id, proposedPrefix string) []string {
	if finalGateTestID(id) != "" {
		return []string{finalGateTestID(id)}
	}
	if id == "BRG28" {
		return previewNativeTestIDs(id)
	}
	if scenario, found := joinedPublicScenarios[id]; found {
		return scenario.testIDs()
	}

	if id == "BRG11" {
		return parameterFormsTestIDs()
	}
	if id == "BRG15" {
		return distinctFunctionScenarios[id].testIDs()
	}
	if id == "BRG26" {
		return explicitSigningTestIDs()
	}
	if scenario, found := combinedValueBlockScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := combinedIndexArithmeticScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := combinedUnicodeScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := documentationRecoveryScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := shortCircuitScenarios[id]; found {
		return scenario.testIDs()
	}
	if scenario, found := captureOrderScenarios[id]; found {
		return scenario.testIDs()
	}
	if id == "BRG30" {
		return packagedSkillTestIDs()
	}
	if id == "BRG21" {
		return purePublicTestIDs()
	}
	if id == "BRG18" {
		return nativePathsTestIDs()
	}
	if id == "BRG19" {
		return safeImportEditTestIDs()
	}
	if scenario, found := loopAcceptanceScenarios[id]; found {
		return scenario.testIDs()
	}
	if _, found := stateAcceptanceScenarios[id]; found {
		return stateAcceptanceTestIDs(id)
	}
	if producer, ok := supplementalProductionScenarios[id]; ok {
		return producer.testIDs()
	}
	base := []string{"tools/language-acceptance:runGates"}
	switch id {
	case "BRG01":
		return []string{takeoverTestID}
	case "BRG02":
		return append(base,
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestAlphaRenamingPasses",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation01_SwapProducerUUID",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation02_NonexistentProducer",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation03_ChangeVariableName",
		)
	case "BRG03":
		return append(base,
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation04_ReplaceTokenWithString",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation05_Transformations",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation06_ShiftAttachmentRange",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation07_NestedKeyAsymmetry",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation08_ScalarTypesAndOmission",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation09_ReorderActionsAndGroupMarkers",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation10_RebindLoopReference",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation11_StaticVariantOrAppIntent",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation12_RetargetImportQuestion",
			"github.com/electrikmilk/cherri/internal/shortcutcompare:TestMutation13_ChangeOrdinaryUUIDLiteral",
		)
	case "BRG04":
		return append(base,
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_AssertionReturnsFalse",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_ContradictoryPassedStatus",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_MissingRequiredID",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_UnknownIDInjected",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_ContractHashMismatch",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_ZeroMatchingTestsDetected",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_WeakTestLevelRejection",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_MismatchedEvidenceDigest",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_MissingReferencedArtifact",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_ArtifactHashMismatch",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_FailedOrPendingCIRejection",
			"github.com/electrikmilk/cherri/tools/language-acceptance:TestMeta_DuplicateEvidenceID",
		)
	case "BRG05", "BRG07", "BRG08", "BRG09", "BRG10":
		return append(base,
			"github.com/electrikmilk/cherri:TestActionParityMatrix",
			"github.com/electrikmilk/cherri:TestBackendRecoveryInitial_TransformsSurviveEmission",
		)
	case "BRG06":
		return append(base,
			"github.com/electrikmilk/cherri:TestDecompileStateIsolation",
			"github.com/electrikmilk/cherri:TestDecompIncludeStateIsolation",
		)
	case "BRG14":
		return append(base,
			"github.com/electrikmilk/cherri:TestDecomp",
			"github.com/electrikmilk/cherri:TestDecompileTextPartsKeepsEmptyCustomSeparator",
			"github.com/electrikmilk/cherri:TestDecompIncludeReconstructionMultiCategory",
		)
	case "BRG19", "BRG20", "BRG25", "BRG26":
		return append(base,
			"github.com/electrikmilk/cherri:ios_bridge:compileForMobile",
			"github.com/electrikmilk/cherri:signing:SignShortcutBytes",
		)
	case "BRG30":
		return append(base, "skills/cherri-shortcuts/scripts/self-test.sh")
	default:
		if proposedPrefix != "" {
			return append(base, fmt.Sprintf("tests/language-v2/recovery:%s", proposedPrefix))
		}
		return append(base, fmt.Sprintf("tests/language-v2/recovery:%s", id))
	}
}

func deriveGateFixtures(id string) []string {
	if finalGateTestID(id) != "" {
		return append([]string(nil), finalGateSources...)
	}
	if id == "BRG28" {
		return append([]string(nil), previewNativeSourcePaths...)
	}
	if _, found := joinedPublicScenarios[id]; found {
		paths := joinedPublicSourcePaths(id)
		for _, path := range joinedNativeSourcePaths {
			paths = appendUniqueAudit(paths, path)
		}
		return paths
	}
	if id == "BRG01" {
		return append([]string{}, takeoverSources...)
	}
	if id == "BRG11" {
		return append([]string{}, parameterFormsProductionPaths...)
	}
	if id == "BRG15" {
		return distinctFunctionSourcePaths(id)
	}
	if id == "BRG26" {
		return append([]string{}, explicitSigningProductionPaths...)
	}
	if _, found := combinedValueBlockScenarios[id]; found {
		return append([]string{}, combinedValueBlockSourcePaths(id)...)
	}
	if _, found := combinedIndexArithmeticScenarios[id]; found {
		return append([]string{}, combinedIndexArithmeticEvidence.SourcePaths...)
	}
	if _, found := combinedUnicodeScenarios[id]; found {
		return append([]string{}, combinedUnicodeEvidence.SourcePaths...)
	}
	if _, found := documentationRecoveryScenarios[id]; found {
		return append([]string{}, documentationRecoveryProductionPaths...)
	}
	if _, found := shortCircuitScenarios[id]; found {
		return append([]string{}, shortCircuitEvidence.SourcePaths...)
	}
	if _, found := captureOrderScenarios[id]; found {
		return append([]string{}, captureOrderEvidence.SourcePaths...)
	}
	if id == "BRG30" {
		return append([]string{}, packagedSkillProductionPaths...)
	}
	if id == "BRG21" {
		return append([]string{}, purePublicProductionPaths...)
	}
	if id == "BRG18" {
		return append([]string{}, nativePathsProductionPaths...)
	}
	if id == "BRG19" {
		return append([]string{}, safeImportEditProductionPaths...)
	}
	return []string{"tests/language-v2/backend-recovery-gates.json#" + id}
}

// WriteRequirementsEvidenceMap writes the generated requirements-evidence map to disk.
func WriteRequirementsEvidenceMap(doc *RequirementsEvidenceMapFile, targetPath string) error {
	bytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}
	return os.WriteFile(targetPath, bytes, 0644)
}
