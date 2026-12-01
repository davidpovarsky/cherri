package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
)

// These are requirement-routing constraints, not a native execution oracle.
// The separately authenticated immutable parsers/replayers supply every case,
// source, owner, workflow, registry and semantic binding before routing.
const finalNativeRoutingSchema = "cherri-final-native-requirements/1"
const finalNativeEvidenceSchema = "cherri-final-native-evidence/1"
const finalNativeGateObservationLimit = 4 << 20

var finalNativeCaseCounts = map[string]int{
	"BRG08": 1, "BRG10": 1, "BRG11": 1, "BRG12": 1, "BRG13": 1,
	"BRG14": 8, "BRG15": 1, "BRG16": 15, "BRG26": 10, "F02": 1,
	"RP12": 50, "RP14": 1, "RP15": 1, "RP17": 1, "RP18": 1,
	"RP19": 1, "RP21": 18, "RP22": 1, "RP24": 1, "RP25": 13, "RP26": 21,
}
var finalNativeDedicatedCounts = map[string]int{"T01": 23, "FN04": 3, "M02": 27}

func finalNativeRequirementKind(id string) string {
	if _, okay := finalNativeCaseCounts[id]; okay {
		return "case"
	}
	if _, okay := finalNativeDedicatedCounts[id]; okay {
		return "dedicated53"
	}
	if id == "CI02" || id == "RP48" {
		return "aggregate"
	}
	return ""
}

func finalNativeRequirementTestID(id string) string {
	switch finalNativeRequirementKind(id) {
	case "case":
		return "native-complete149:" + id
	case "dedicated53":
		return "native-dedicated53:" + id
	case "aggregate":
		return "native-complete-safe-runtime:" + id
	}
	return ""
}

func finalNativeRequirementIDs(includeAggregates bool) []string {
	var ids []string
	for id := range finalNativeCaseCounts {
		ids = append(ids, id)
	}
	for id := range finalNativeDedicatedCounts {
		ids = append(ids, id)
	}
	if includeAggregates {
		ids = append(ids, "CI02", "RP48")
	}
	sort.Strings(ids)
	return ids
}

func finalNativeSameSet(actual, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	want := map[string]bool{}
	for _, value := range expected {
		if value == "" || want[value] {
			return false
		}
		want[value] = true
	}
	for _, value := range actual {
		if !want[value] {
			return false
		}
		delete(want, value)
	}
	return len(want) == 0
}

func finalNativeOriginalPin(pin completeNativeOriginal) bool {
	return pin.Path != "" && pin.Bytes > 0 && pin.Bytes <= completeNativeMemberLimit && finalProvenanceHex(pin.SHA256, 64)
}

// Hydration/authentication is deliberately outside this pure projection. A
// status, count, ID list or synthetic invocation of this helper is not evidence.
func finalNativeValidateSuiteShape(suite *completeNativeSuiteObservation, source string) error {
	if suite == nil || suite.Schema != completeNativeSuiteSchema ||
		suite.Source.SHA != source || !finalProvenanceHex(source, 40) ||
		!finalProvenanceHex(suite.Source.Tree, 40) || suite.Source.Repository == "" ||
		suite.CasesVerified != 202 || !suite.RuntimeVerified || suite.FormalAcceptanceGranted ||
		!finalNativeSameSet(suite.RequirementsVerified, finalNativeRequirementIDs(false)) ||
		len(suite.CohortReceipts) != 2 {
		return fmt.Errorf("FINAL_NATIVE_SUITE_SUMMARY")
	}
	for _, kind := range []string{"case", "dedicated53"} {
		if !finalNativeOriginalPin(suite.CohortReceipts[kind]) {
			return fmt.Errorf("FINAL_NATIVE_COHORT_RECEIPT")
		}
		cohort, counts, total := suite.Complete149, finalNativeCaseCounts, 149
		if kind == "dedicated53" {
			cohort, counts, total = suite.Dedicated53, finalNativeDedicatedCounts, 53
		}
		if cohort == nil || cohort.Schema != completeNativeCohortSchema || cohort.Kind != kind ||
			cohort.CaseCount != total || len(cohort.Cases) != total || len(cohort.Source) == 0 ||
			len(cohort.Originals) == 0 || len(cohort.NativeIdentity) == 0 || len(cohort.ReplayResult) == 0 ||
			!finalNativeOriginalPin(cohort.CustodyReceipt) || !finalNativeOriginalPin(cohort.MaterialsOriginal) ||
			!finalNativeOriginalPin(cohort.ReplayOriginal) {
			return fmt.Errorf("FINAL_NATIVE_COHORT_SUMMARY")
		}
		var requirements []string
		for id := range counts {
			requirements = append(requirements, id)
		}
		if !finalNativeSameSet(cohort.Requirements, requirements) {
			return fmt.Errorf("FINAL_NATIVE_REQUIREMENT_INVENTORY")
		}
		seen, tuples := map[string]int{}, map[string]bool{}
		for key, item := range cohort.Cases {
			if key == "" || item.Key != key || item.CaseID == "" || finalNativeRequirementKind(item.Requirement) != kind ||
				len(item.Semantics) == 0 || !finalNativeOriginalPin(item.Observation) ||
				!finalNativeOriginalPin(item.Packet) || !finalNativeOriginalPin(item.SourceReceipt) {
				return fmt.Errorf("FINAL_NATIVE_CASE_BINDING")
			}
			tuple := item.Requirement + "\x00" + item.CaseID + "\x00" + item.VariantID
			if tuples[tuple] {
				return fmt.Errorf("FINAL_NATIVE_DUPLICATE_CASE_TUPLE")
			}
			tuples[tuple] = true
			seen[item.Requirement]++
		}
		if !reflect.DeepEqual(seen, counts) {
			return fmt.Errorf("FINAL_NATIVE_REQUIREMENT_CASE_COVERAGE")
		}
	}
	return nil
}

func finalNativeJoin(ctx context.Context, in *finalProvenanceInputs, expected *finalGateNativeExpected, out *finalGateNativeObservation, directory string) error {
	if expected == nil || expected.Complete == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if in == nil || out == nil {
		return fmt.Errorf("FINAL_NATIVE_PARENT_CONTEXT")
	}
	// The old validators have already independently replayed these originals.
	if out.EncodingRequiredCases != 23 || out.EncodingPositiveExit != 0 || out.EncodingCorruptExit == 0 ||
		out.EncodingRestoredExit != 0 || out.EncodingRun == "" || out.EncodingAttempt < 1 ||
		out.RuntimeRun == "" || out.RuntimeAttempt < 1 || len(out.RuntimeDiagnosticIDs) != 17 ||
		len(out.RuntimeSourceFiles) != 5 || len(out.RuntimeOriginals) == 0 ||
		!reflect.DeepEqual(out.RuntimeNegativeControls, []string{"computed_output_changed", "missing_reset", "wrong_menu_terminal"}) {
		return fmt.Errorf("FINAL_NATIVE_ORIGINAL_POC_ENCODING_PREREQUISITES")
	}
	// Both producer and file-only revalidation receive a new private child.
	// Empty directory is the established record-revalidation route, not an
	// original artifact locator. Retain failed children for diagnosis.
	owned, err := os.MkdirTemp(directory, "complete-native-gate-")
	if err != nil {
		return err
	}
	owned, err = filepath.EvalSymlinks(owned)
	if err != nil {
		return err
	}
	if err = completeNativeBridgeCanonicalDirectory(owned); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	suite, err := completeNativeValidateSuite(ctx, in, expected.Complete, owned)
	out.Complete = &suite
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(suite.Source, in.Expected.Sources["implementation"]) {
		return fmt.Errorf("FINAL_NATIVE_FULL_SOURCE_JOIN")
	}
	if err = finalNativeValidateSuiteShape(&suite, in.Expected.Sources["implementation"].SHA); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	out.FullRuntimeContractVerified = true
	out.RelatedRequirementsGranted = finalNativeRequirementIDs(true)
	out.RuntimeCoverageBoundary = "The original encoding positive/corrupt/restored triplet and five source-bound PoCs/17 computed rows are joined to all 149 complete cases and 53 dedicated cases, with every original owner/source/workflow/library/dispatch/semantic receipt revalidated. Only the 24 exact cohort runtime tiers and CI02/RP48 runtime aggregates are routed; local tiers and failures remain independent. No global179 acceptance is granted."
	return nil
}

func finalNativeReady(observed *finalGateObservation) error {
	if observed == nil || observed.Schema != finalGateSchema || observed.GlobalClosureComplete ||
		observed.Statuses["RP49"] != "PASSED" || observed.Statuses["BRG31"] != "PASSED" ||
		observed.Failures["RP49"] != "" || observed.Failures["BRG31"] != "" ||
		observed.Identity == nil || observed.Identity.Status != "PASSED" ||
		observed.Publication == nil || observed.Publication.Status != "PASSED" || observed.Closure == nil ||
		observed.Native == nil || !observed.Native.FullRuntimeContractVerified ||
		!finalNativeSameSet(observed.Native.RelatedRequirementsGranted, finalNativeRequirementIDs(true)) {
		return fmt.Errorf("FINAL_NATIVE_FULL_GATE_PREREQUISITES")
	}
	return finalNativeValidateSuiteShape(observed.Native.Complete, observed.ImplementationSHA)
}

func finalNativeRoutingAssertions(id string) map[string]string {
	kind := finalNativeRequirementKind(id)
	if kind == "" {
		return nil
	}
	return map[string]string{
		"native_routing_schema": finalNativeRoutingSchema,
		"native_requirement":    id, "native_cohort": kind,
		"source_bound_originals_revalidated":                  "true",
		"complete_202_and_original_pocs_encoding_ci_verified": "true",
		"local_tiers_granted":                                 "false", "formal_acceptance_granted": "false",
	}
}

func applyFinalNativeRequirementMapping(mapping *RequirementEvidenceMapping) {
	id := finalNativeRequirementTestID(mapping.ID)
	if id == "" {
		return
	}
	mapping.TestIDs = appendUniqueAudit(mapping.TestIDs, id)
	// The original generic mapping function and its rejection controls are
	// unchanged. CI02/RP48 acquire this distinct aggregate contract; historical
	// smoke names cannot pass validateFinalNativeRecord.
	if finalNativeRequirementKind(mapping.ID) == "aggregate" {
		mapping.RequiredAssertions = map[string]string{}
	}
	if mapping.RequiredAssertions == nil {
		mapping.RequiredAssertions = map[string]string{}
	}
	for key, value := range finalNativeRoutingAssertions(mapping.ID) {
		mapping.RequiredAssertions[key] = value
	}
	mapping.FixtureIdentities = appendUniqueAudit(mapping.FixtureIdentities, "tools/language-acceptance/final_gate_native_routing.go")
	mapping.Assertions = append(mapping.Assertions, "The exact per-requirement immutable native case/variant originals and semantic replay are revalidated after all202 cases, original PoCs/encoding and current CI/publication close; no local tier or global179 grant.")
	mapping.ResultReferences = append(mapping.ResultReferences, "final-native-runtime-evidence.original.json#ev-final-native-"+mapping.ID+"-ios-runtime")
}

func finalNativeRequirementAssertions(observed *finalGateObservation, id string) (map[string]string, string, error) {
	if err := finalNativeReady(observed); err != nil {
		return nil, "", err
	}
	assertions := finalNativeRoutingAssertions(id)
	if assertions == nil {
		return nil, "", fmt.Errorf("FINAL_NATIVE_UNRELATED_REQUIREMENT")
	}
	kind := finalNativeRequirementKind(id)
	cases := map[string]completeNativeCaseReceipt{}
	var receipts []completeNativeOriginal
	for _, cohort := range []*completeNativeCohortObservation{observed.Native.Complete.Complete149, observed.Native.Complete.Dedicated53} {
		if kind != "aggregate" && cohort.Kind != kind {
			continue
		}
		for key, item := range cohort.Cases {
			if kind == "aggregate" || item.Requirement == id {
				cases[key] = item
			}
		}
		receipts = append(receipts, cohort.CustodyReceipt, cohort.MaterialsOriginal, cohort.ReplayOriginal)
	}
	expectedCount := 202
	if kind == "case" {
		expectedCount = finalNativeCaseCounts[id]
	}
	if kind == "dedicated53" {
		expectedCount = finalNativeDedicatedCounts[id]
	}
	if len(cases) != expectedCount {
		return nil, "", fmt.Errorf("FINAL_NATIVE_REQUIREMENT_CASE_KEY_COLLISION")
	}
	// These full per-case receipts contain the immutable source-derived tuple,
	// actual packet/observation/owner/workflow/registry and replay semantics.
	// ID strings and a total alone cannot reproduce this binding.
	body, err := json.Marshal(cases)
	if err != nil {
		return nil, "", err
	}
	digest := ciIdentityDigest(body)
	pins := make([]map[string]any, 0, len(receipts))
	for _, pin := range receipts {
		pins = append(pins, map[string]any{"bytes": pin.Bytes, "sha256": pin.SHA256})
	}
	pinBytes, err := json.Marshal(pins)
	if err != nil {
		return nil, "", err
	}
	assertions["native_case_count"] = strconv.Itoa(len(cases))
	assertions["native_case_bindings_sha256"] = digest
	assertions["native_replay_receipts_sha256"] = ciIdentityDigest(pinBytes)
	assertions["expected_context_sha256"] = observed.ExpectedSHA256
	assertions["manifest_sha256"] = observed.ManifestSHA256
	assertions["source_sha"] = observed.ImplementationSHA
	return assertions, digest, nil
}

func finalNativeRecordShape(id string, record EvidenceRecord) bool {
	return finalNativeRequirementTestID(id) != "" && record.TestID == finalNativeRequirementTestID(id) &&
		record.Tier == "ios-runtime" && reflect.DeepEqual(record.Requirements, []string{id})
}

// The existing BRG31 runtime record describes an independently revalidated
// native gate, not a GitHub run. This only selects its generic ingress route;
// validateFinalRequiredGateRecordWithReplay still authenticates every original.
func finalNativeGateRecordCandidate(record EvidenceRecord) bool {
	return record.Tier == "ios-runtime" &&
		reflect.DeepEqual(record.Requirements, []string{"BRG31"}) &&
		record.TestID == finalGateTestID("BRG31") && record.Result == "passed" && record.ExitCode == 0 &&
		reflect.DeepEqual(record.Command, []string{"internal", finalGateSchema, "BRG31"}) &&
		len(record.Artifacts) == 1 && record.Artifacts[0].RunID == "" &&
		filepath.Base(record.Artifacts[0].Path) == "final-required-gates.original.json" &&
		finalProvenanceHex(record.Artifacts[0].SHA256, 64)
}

func finalNativeRecordCandidate(record EvidenceRecord) bool {
	return len(record.Requirements) == 1 && finalNativeRecordShape(record.Requirements[0], record)
}

func finalNativeRecords(observed *finalGateObservation, artifact EvidenceArtifact) ([]EvidenceRecord, error) {
	if err := finalNativeReady(observed); err != nil {
		return nil, err
	}
	if artifact.Path == "" || filepath.Base(artifact.Path) != "final-required-gates.original.json" ||
		!finalProvenanceHex(artifact.SHA256, 64) || artifact.RunID != "" {
		return nil, fmt.Errorf("FINAL_NATIVE_ORIGINAL_ARTIFACT")
	}
	var records []EvidenceRecord
	for _, id := range finalNativeRequirementIDs(true) {
		assertions, fixture, err := finalNativeRequirementAssertions(observed, id)
		if err != nil {
			return nil, err
		}
		records = append(records, EvidenceRecord{
			EvidenceID: "ev-final-native-" + id + "-ios-runtime", Requirements: []string{id},
			Tier: "ios-runtime", ImplementationSHA: observed.ImplementationSHA, FixtureSHA256: fixture,
			TestID: finalNativeRequirementTestID(id), Command: []string{"internal", finalNativeRoutingSchema, id},
			ExitCode: 0, Result: "passed", Assertions: assertions, Artifacts: []EvidenceArtifact{artifact},
			Detail: "Exact source-bound native runtime evidence only; every independent local tier and failed local result remains mandatory.",
		})
	}
	return records, nil
}

// One manifest-call context. No global, persistent or cross-call cache exists.
// Every original observation is still read, hashed and compared independently.
type finalGateRecordReplay struct {
	loaded     bool
	config     finalGateConfig
	source     string
	components []EvidenceRecord
	current    finalGateObservation
	artifacts  map[string]EvidenceArtifact
	cohorts    map[string]completeNativeOriginal
	verified   map[string]finalGateObservation
}

func (replay *finalGateRecordReplay) observe(config finalGateConfig, source string, original *finalGateObservation) (finalGateObservation, error) {
	var components []EvidenceRecord
	if original.Publication != nil && original.Publication.RP43 != nil {
		components = append(components, *original.Publication.RP43)
	}
	if replay.loaded {
		if replay.config != config || replay.source != source || !reflect.DeepEqual(replay.components, components) {
			return finalGateObservation{}, fmt.Errorf("FINAL_NATIVE_REPLAY_CONTEXT_DISAGREES")
		}
		return replay.current, nil
	}
	replay.loaded, replay.config, replay.source, replay.components = true, config, source, components
	replay.current, _ = executeFinalRequiredGates(config, source, "", components)
	return replay.current, nil
}

// Reuse only an exact already-hashed gate original within this call. Its complete
// cohort originals were freshly hydrated and compared to the current suite;
// all original/current receipt files are re-read again at call closure.
func (replay *finalGateRecordReplay) compareOriginal(original, current finalGateObservation, digest string) (finalGateObservation, error) {
	if !finalProvenanceHex(digest, 64) {
		return original, fmt.Errorf("FINAL_NATIVE_ORIGINAL_DIGEST")
	}
	if replay.verified == nil {
		replay.verified = map[string]finalGateObservation{}
	}
	if previous, found := replay.verified[digest]; found {
		return previous, nil
	}
	if err := finalGateCompareObservations(original, current); err != nil {
		return original, err
	}
	if err := replay.retain(nil, &current); err != nil {
		return original, err
	}
	replay.verified[digest] = original
	return original, nil
}

func (replay *finalGateRecordReplay) retain(artifacts []EvidenceArtifact, original *finalGateObservation) error {
	if replay.artifacts == nil {
		replay.artifacts = map[string]EvidenceArtifact{}
	}
	if replay.cohorts == nil {
		replay.cohorts = map[string]completeNativeOriginal{}
	}
	for _, pin := range artifacts {
		if old, exists := replay.artifacts[pin.Path]; exists && old != pin {
			return fmt.Errorf("FINAL_NATIVE_ARTIFACT_REBOUND")
		}
		replay.artifacts[pin.Path] = pin
	}
	if original.Native != nil && original.Native.Complete != nil {
		for _, pin := range original.Native.Complete.CohortReceipts {
			if old, exists := replay.cohorts[pin.Path]; exists && old != pin {
				return fmt.Errorf("FINAL_NATIVE_RECEIPT_REBOUND")
			}
			replay.cohorts[pin.Path] = pin
		}
	}
	return nil
}

func (replay *finalGateRecordReplay) recheck() error {
	for _, pin := range replay.artifacts {
		if _, err := stateReadArtifacts([]EvidenceArtifact{pin}, []string{"final-required-gates.original.json"}); err != nil {
			return err
		}
	}
	for _, pin := range replay.cohorts {
		if _, err := completeNativeReadPinned(pin.Path, finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256}, completeNativeMemberLimit); err != nil {
			return err
		}
	}
	return nil
}

func validateFinalNativeRecord(id string, record EvidenceRecord, replay *finalGateRecordReplay) error {
	if !finalNativeRecordShape(id, record) || record.Result != "passed" || record.ExitCode != 0 ||
		!reflect.DeepEqual(record.Command, []string{"internal", finalNativeRoutingSchema, id}) ||
		len(record.Artifacts) != 1 || record.Artifacts[0].RunID != "" {
		return fmt.Errorf("FINAL_NATIVE_RECORD_NOT_DEDICATED")
	}
	config, configured, err := finalGateEnvironment()
	if err != nil || !configured || config.ExpectedSHA256 != record.Assertions["expected_context_sha256"] {
		return fmt.Errorf("FINAL_NATIVE_INDEPENDENT_CONTEXT_UNAVAILABLE")
	}
	data, err := stateReadArtifacts(record.Artifacts, []string{"final-required-gates.original.json"})
	if err != nil {
		return err
	}
	var original finalGateObservation
	if decodeEditorJSON(data["final-required-gates.original.json"], &original) != nil ||
		original.ImplementationSHA != record.ImplementationSHA || original.ExpectedSHA256 != config.ExpectedSHA256 ||
		original.ManifestSHA256 != record.Assertions["manifest_sha256"] {
		return fmt.Errorf("FINAL_NATIVE_ORIGINAL_OBSERVATION")
	}
	if err = stateTiming(original.StartedUTC, original.FinishedUTC, original.ElapsedSeconds, finalGateTimeout.Seconds()); err != nil {
		return err
	}
	if original.Native == nil || original.Native.Complete == nil {
		return fmt.Errorf("FINAL_NATIVE_ORIGINAL_SUITE_MISSING")
	}
	standalone := replay == nil
	if standalone {
		replay = &finalGateRecordReplay{}
	}
	current, err := replay.observe(config, record.ImplementationSHA, &original)
	if err != nil {
		return err
	}
	original, err = replay.compareOriginal(original, current, record.Artifacts[0].SHA256)
	if err != nil {
		return err
	}
	want, fixture, err := finalNativeRequirementAssertions(&original, id)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(record.Assertions, want) || record.FixtureSHA256 != fixture {
		return fmt.Errorf("FINAL_NATIVE_REQUIREMENT_ORIGINAL_BINDING")
	}
	if err = replay.retain(record.Artifacts, &original); err != nil {
		return err
	}
	if standalone {
		return replay.recheck()
	}
	return nil
}

type finalNativeEvidenceEnvelope struct {
	Schema                  string           `json:"schema"`
	ImplementationSHA       string           `json:"implementationSha"`
	ExpectedContextSHA256   string           `json:"expectedContextSha256"`
	FormalAcceptanceGranted bool             `json:"formalAcceptanceGranted"`
	Records                 []EvidenceRecord `json:"records"`
}

func finalNativeEvidenceEnvironment() (string, string, bool, error) {
	name, hash := os.Getenv("CHERRI_FINAL_NATIVE_EVIDENCE"), os.Getenv("CHERRI_FINAL_NATIVE_EVIDENCE_SHA256")
	if name == "" && hash == "" {
		return "", "", false, nil
	}
	if !filepath.IsAbs(name) || filepath.Clean(name) != name || !finalProvenanceHex(hash, 64) {
		return name, hash, true, fmt.Errorf("FINAL_NATIVE_EVIDENCE_INDEPENDENT_PIN_REQUIRED")
	}
	return name, hash, true, nil
}

func finalNativeReadEvidence(name, hash, source string) ([]EvidenceRecord, error) {
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > finalNativeGateObservationLimit {
		return nil, fmt.Errorf("FINAL_NATIVE_EVIDENCE_FILE")
	}
	raw, err := completeNativeReadPinned(name, finalProvenanceFile{Bytes: info.Size(), SHA256: hash}, finalNativeGateObservationLimit)
	if err != nil {
		return nil, err
	}
	var envelope finalNativeEvidenceEnvelope
	if decodeEditorJSON(raw, &envelope) != nil || envelope.Schema != finalNativeEvidenceSchema ||
		envelope.ImplementationSHA != source || envelope.FormalAcceptanceGranted || len(envelope.Records) != 26 {
		return nil, fmt.Errorf("FINAL_NATIVE_EVIDENCE_ENVELOPE")
	}
	config, configured, err := finalGateEnvironment()
	if err != nil || !configured || envelope.ExpectedContextSHA256 != config.ExpectedSHA256 {
		return nil, fmt.Errorf("FINAL_NATIVE_EVIDENCE_CONTEXT")
	}
	seen := map[string]bool{}
	for _, record := range envelope.Records {
		if !finalNativeRecordCandidate(record) || record.ImplementationSHA != source ||
			record.Assertions["expected_context_sha256"] != envelope.ExpectedContextSHA256 ||
			seen[record.Requirements[0]] {
			return nil, fmt.Errorf("FINAL_NATIVE_EVIDENCE_RECORD_INVENTORY")
		}
		seen[record.Requirements[0]] = true
	}
	return envelope.Records, nil
}

func finalNativeAppendRuntime(r *Runner, records []EvidenceRecord) {
	for _, record := range records {
		r.records = append(r.records, record)
		id := record.Requirements[0]
		result, exists := r.results[id]
		if !exists {
			continue
		}
		failed := result.Status == "FAILED"
		for _, prior := range r.records {
			for _, requirement := range prior.Requirements {
				if requirement == id && (prior.Result == "failed" || prior.Result == "FAILED" || prior.ExitCode != 0) {
					failed = true
				}
			}
		}
		if failed {
			result.Passed, result.Status = false, "FAILED"
			r.results[id] = result
			continue
		}
		// Preserve all local results and add only this authenticated tier. A
		// NOT_RUN local obligation cannot become satisfied by native execution.
		if !hasLevel(result.ExecutedLevels, "ios-runtime") {
			result.ExecutedLevels = append(result.ExecutedLevels, "ios-runtime")
		}
		complete := true
		for _, tier := range parseRequiredTiers(result.TestLevel) {
			if !hasLevel(result.ExecutedLevels, tier) {
				complete = false
			}
		}
		if complete {
			result.Passed, result.Status = true, "PASSED"
			result.Detail += "; separately authenticated exact native runtime originals joined"
		}
		r.results[id] = result
	}
}

type finalNativeRequirementAudit struct {
	TestID                  string             `json:"testId"`
	Cohort                  string             `json:"cohort"`
	CaseCount               string             `json:"caseCount"`
	CaseBindingsSHA256      string             `json:"caseBindingsSha256"`
	ReplayReceiptsSHA256    string             `json:"replayReceiptsSha256"`
	Artifacts               []EvidenceArtifact `json:"artifacts"`
	LocalTiersGranted       bool               `json:"localTiersGranted"`
	FormalAcceptanceGranted bool               `json:"formalAcceptanceGranted"`
}

func applyFinalNativeRuntimeAudit(row *ExecutionAuditRow, runner *Runner) {
	for _, record := range runner.records {
		if !finalNativeRecordShape(row.ID, record) || record.Result != "passed" || record.ExitCode != 0 {
			continue
		}
		row.NativeRuntime = &finalNativeRequirementAudit{
			TestID: record.TestID, Cohort: record.Assertions["native_cohort"], CaseCount: record.Assertions["native_case_count"],
			CaseBindingsSHA256: record.Assertions["native_case_bindings_sha256"], ReplayReceiptsSHA256: record.Assertions["native_replay_receipts_sha256"],
			Artifacts: append([]EvidenceArtifact(nil), record.Artifacts...),
		}
		row.TestNames = appendUniqueAudit(row.TestNames, record.TestID)
		row.ProductionPath = appendUniqueAudit(row.ProductionPath, "tools/language-acceptance/final_gate_native_routing.go")
		for _, artifact := range record.Artifacts {
			row.Evidence = appendUniqueAudit(row.Evidence, artifact.Path)
		}
	}
}
