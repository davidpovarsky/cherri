package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"sort"
)

const completeNativeSuiteSchema = "cherri-complete-native-suite-observation/1"
const completeNativeCohortSchema = "cherri-complete-native-authenticated-cohort/1"
const completeNativeSuiteExpectedSchema = "cherri-complete-native-suite-expected/1"
const completeNativeSuiteReceiptLimit int64 = 64 * 1024 * 1024

// Large independently selected contexts and observations are separate pinned
// files. The existing four-MiB final-gate/context reader is not widened.
type completeNativeSuiteExpected struct {
	Schema                 string                                             `json:"schema"`
	SourceInventoryID      string                                             `json:"sourceInventoryId"`
	SourceTreeID           string                                             `json:"sourceTreeId"`
	ControllerSources      map[string]completeNativeControllerSourceSelection `json:"controllerSources"`
	Complete149SelectionID string                                             `json:"complete149SelectionId"`
	Dedicated53SelectionID string                                             `json:"dedicated53SelectionId"`
}
type completeNativeControllerSourceSelection struct {
	Source           finalProvenanceSource `json:"source"`
	CommitOriginalID string                `json:"commitOriginalId"`
	InventoryID      string                `json:"inventoryId"`
	TreeID           string                `json:"treeId"`
}
type completeNativeCohortAcquisitionSelection struct {
	Controller string                               `json:"controller"`
	Selection  completeNativeGoAcquisitionSelection `json:"selection"`
}
type completeNativeMaterialWorkflowSelection struct {
	Unsigned       completeNativeOriginal  `json:"unsigned"`
	OriginalSigned *completeNativeOriginal `json:"originalSigned"`
}
type completeNativeMaterialSelection struct {
	RunNonce          string                                             `json:"runNonce"`
	Packet            completeNativeOriginal                             `json:"packet"`
	CanonicalExport   *completeNativeOriginal                            `json:"canonicalExport"`
	CanonicalUnsigned *completeNativeOriginal                            `json:"canonicalUnsigned"`
	CanonicalSource   *completeNativeOriginal                            `json:"canonicalSource"`
	Workflows         map[string]completeNativeMaterialWorkflowSelection `json:"workflows"`
	Input             *completeNativeOriginal                            `json:"input"`
}
type completeNativeSuiteCaseSelection struct {
	Owner       completeNativeCaseSelection     `json:"owner"`
	Observation completeNativeOriginal          `json:"observation"`
	Materials   completeNativeMaterialSelection `json:"materials"`
}
type completeNativeCohortSelection struct {
	Schema            string                                              `json:"schema"`
	Kind              string                                              `json:"kind"`
	ArchiveFileID     string                                              `json:"archiveFileId"`
	Members           map[string]finalProvenanceFile                      `json:"members"`
	BundleManifest    completeNativeOriginal                              `json:"bundleManifest"`
	SourceReceipt     completeNativeOriginal                              `json:"sourceReceipt"`
	ExecutionProtocol string                                              `json:"executionProtocol"`
	PacketToken       string                                              `json:"packetToken"`
	Acquisitions      map[string]completeNativeCohortAcquisitionSelection `json:"acquisitions"`
	Canonical         map[string]completeNativeGoProducerSelection        `json:"canonical"`
	Packet            completeNativeGoProducerSelection                   `json:"packet"`
	LiveSigning       *completeNativeLiveSigningSelection                 `json:"liveSigning"`
	Build             completeNativeBuildSelection                        `json:"build"`
	Cases             map[string]completeNativeSuiteCaseSelection         `json:"cases"`
	Signer            completeNativeOriginal                              `json:"signer"`
	Xcrun             completeNativeOriginal                              `json:"xcrun"`
	Bridge            completeNativeBridgeConfiguration                   `json:"bridge"`
}
type completeNativeCaseReceipt struct {
	Key               string                            `json:"key"`
	Requirement       string                            `json:"requirement"`
	CaseID            string                            `json:"caseId"`
	VariantID         string                            `json:"variantId"`
	Dialect           string                            `json:"dialect"`
	BuildProfile      string                            `json:"buildProfile"`
	Observation       completeNativeOriginal            `json:"observation"`
	Packet            completeNativeOriginal            `json:"packet"`
	SourceReceipt     completeNativeOriginal            `json:"sourceReceipt"`
	Context           map[string]any                    `json:"context"`
	Dispatch          map[string]any                    `json:"dispatch"`
	Raw               map[string]completeNativeOriginal `json:"raw"`
	OwnerOriginals    map[string]any                    `json:"ownerOriginals"`
	WorkflowOriginals map[string]any                    `json:"workflowOriginals"`
	Registry          map[string]any                    `json:"registry"`
	LibraryBindings   map[string]any                    `json:"libraryBindings"`
	Semantics         map[string]any                    `json:"semantics"`
}
type completeNativeCohortObservation struct {
	Schema            string                                       `json:"schema"`
	Kind              string                                       `json:"kind"`
	Source            map[string]any                               `json:"source"`
	CaseCount         int                                          `json:"caseCount"`
	Requirements      []string                                     `json:"requirements"`
	Cases             map[string]completeNativeCaseReceipt         `json:"cases"`
	Originals         map[string]completeNativeOriginal            `json:"originals"`
	NativeIdentity    map[string]any                               `json:"nativeIdentity"`
	CustodyReceipt    completeNativeOriginal                       `json:"custodyReceipt"`
	MaterialsOriginal completeNativeOriginal                       `json:"materialsOriginal"`
	ReplayOriginal    completeNativeOriginal                       `json:"replayOriginal"`
	ReplayResult      map[string]any                               `json:"replayResult"`
	BridgeInvocations map[string]map[string]completeNativeOriginal `json:"bridgeInvocations"`
}
type completeNativeSuiteObservation struct {
	Schema                  string                            `json:"schema"`
	Source                  finalProvenanceSource             `json:"source"`
	Complete149             *completeNativeCohortObservation  `json:"-"`
	Dedicated53             *completeNativeCohortObservation  `json:"-"`
	CohortReceipts          map[string]completeNativeOriginal `json:"cohortReceipts"`
	RequirementsVerified    []string                          `json:"requirementsVerified"`
	CasesVerified           int                               `json:"casesVerified"`
	RuntimeVerified         bool                              `json:"runtimeVerified"`
	FormalAcceptanceGranted bool                              `json:"formalAcceptanceGranted"`
}

var completeNative149Requirements = []string{
	"BRG08", "BRG10", "BRG11", "BRG12", "BRG13", "BRG14", "BRG15", "BRG16", "BRG26", "F02",
	"RP12", "RP14", "RP15", "RP17", "RP18", "RP19", "RP21", "RP22", "RP24", "RP25", "RP26",
}
var completeNative53Requirements = []string{"T01", "FN04", "M02"}

func completeNativeStrictDecode(raw []byte, destination any) error {
	value, err := completeNativeDecodeJSON(raw)
	if err != nil {
		return err
	}
	if _, object := value.(map[string]any); !object {
		return fmt.Errorf("COMPLETE_NATIVE_JSON_OBJECT_REQUIRED")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return fmt.Errorf("COMPLETE_NATIVE_EXTRA_JSON")
	}
	return nil
}
func completeNativeConvert(value any, destination any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return completeNativeStrictDecode(raw, destination)
}
func completeNativeRequirementSet(actual, wanted []string) bool {
	if len(actual) != len(wanted) {
		return false
	}
	seen := map[string]bool{}
	for _, name := range wanted {
		seen[name] = true
	}
	for _, name := range actual {
		if !seen[name] {
			return false
		}
		delete(seen, name)
	}
	return len(seen) == 0
}
func completeNativeCohortProtocol(kind string) string {
	if kind == "case" {
		return "ios-imported-workflow-engine/1"
	}
	if kind == "dedicated53" {
		return "ios-imported-dedicated53-engine/1"
	}
	return ""
}
func completeNativeExpectedRequirements(kind string) ([]string, int) {
	if kind == "case" {
		return completeNative149Requirements, 149
	}
	if kind == "dedicated53" {
		return completeNative53Requirements, 53
	}
	return nil, 0
}
func completeNativeCaseTuple(requirement, caseID, variantID string) string {
	raw, _ := json.Marshal([]string{requirement, caseID, variantID})
	return string(raw)
}
func completeNativeExternalPin(in *finalProvenanceInputs, id string) (completeNativeOriginal, error) {
	pin, hasPin := in.Expected.Files[id]
	name, hasName := in.Manifest.Files[id]
	if id == "" || !hasPin || !hasName || !filepath.IsAbs(name) || filepath.Clean(name) != name {
		return completeNativeOriginal{}, fmt.Errorf("COMPLETE_NATIVE_SUITE_EXTERNAL_ORIGINAL")
	}
	return completeNativeOriginal{name, pin.Bytes, pin.SHA256}, nil
}
func completeNativeWriteDerived(directory, name string, value any) (completeNativeOriginal, error) {
	if !completeNativePath(name) || filepath.Base(name) != name {
		return completeNativeOriginal{}, fmt.Errorf("COMPLETE_NATIVE_DERIVED_FILENAME")
	}
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil || len(raw) == 0 || int64(len(raw))+1 > completeNativeSuiteReceiptLimit {
		return completeNativeOriginal{}, fmt.Errorf("COMPLETE_NATIVE_DERIVED_RECEIPT_BOUND")
	}
	return completeNativeBridgePut(filepath.Join(directory, name), append(raw, '\n'))
}
func completeNativeSuiteController(ctx context.Context, in *finalProvenanceInputs,
	selected completeNativeControllerSourceSelection) (*completeNativeSourceAuthority, error) {
	if selected.CommitOriginalID == selected.InventoryID || selected.CommitOriginalID == selected.TreeID ||
		selected.InventoryID == selected.TreeID {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CONTROLLER_DISTINCT_AUTHORITIES")
	}
	commit, err := completeNativeExternalOriginal(in, selected.CommitOriginalID, 4*1024*1024)
	if err != nil {
		return nil, err
	}
	record, err := decodeNativeEncodingObject(commit)
	if err != nil {
		return nil, err
	}
	prefix := "https://api.github.com/repos/" + selected.Source.Repository + "/git/"
	if selected.Source.Repository != "davidpovarsky/cherri" ||
		finalProvenanceString(record, "sha") != selected.Source.SHA ||
		finalProvenanceString(record, "url") != prefix+"commits/"+selected.Source.SHA ||
		finalProvenanceString(finalProvenanceObject(record, "tree"), "sha") != selected.Source.Tree ||
		finalProvenanceString(finalProvenanceObject(record, "tree"), "url") != prefix+"trees/"+selected.Source.Tree {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CONTROLLER_COMMIT_TREE_ORIGINAL")
	}
	inventory, err := completeNativeExternalOriginal(in, selected.InventoryID, 4*1024*1024)
	if err != nil {
		return nil, err
	}
	tree, err := completeNativeExternalOriginal(in, selected.TreeID, 4*1024*1024)
	if err != nil {
		return nil, err
	}
	authority, err := completeNativeSourceAuthorityFromOriginals(ctx, selected.Source, inventory, tree)
	if err != nil {
		return nil, err
	}
	// Re-read every actual external authority after decoding; cached JSON does
	// not hide a changed file.
	for _, id := range []string{selected.CommitOriginalID, selected.InventoryID, selected.TreeID} {
		if _, err := completeNativeExternalOriginal(in, id, 4*1024*1024); err != nil {
			return nil, err
		}
	}
	return authority, ctx.Err()
}
func completeNativeCohortShape(value *completeNativeCohortObservation, kind string,
	source finalProvenanceSource) error {
	requirements, count := completeNativeExpectedRequirements(kind)
	if value == nil || value.Schema != completeNativeCohortSchema || value.Kind != kind ||
		value.CaseCount != count || len(value.Cases) != count || count == 0 ||
		!completeNativeRequirementSet(value.Requirements, requirements) ||
		finalProvenanceString(value.Source, "commitSha") != source.SHA ||
		finalProvenanceString(value.Source, "treeSha") != source.Tree ||
		!finalProvenanceHex(finalProvenanceString(value.Source, "sourceReceiptSHA256"), 64) {
		return fmt.Errorf("COMPLETE_NATIVE_COHORT_RECEIPT_IDENTITY")
	}
	seen := map[string]bool{}
	counts := map[string]int{}
	allowed := map[string]bool{}
	for _, name := range requirements {
		allowed[name] = true
	}
	for key, row := range value.Cases {
		tuple := completeNativeCaseTuple(row.Requirement, row.CaseID, row.VariantID)
		if key == "" || row.Key != key || !allowed[row.Requirement] || row.CaseID == "" || row.VariantID == "" ||
			seen[tuple] || row.Semantics == nil ||
			finalProvenanceString(row.Context, "fixtureId") != key ||
			finalProvenanceString(row.Context, "executionProtocol") != completeNativeCohortProtocol(kind) ||
			finalProvenanceString(row.Context, "compilerCommitSha") != source.SHA ||
			finalProvenanceString(row.Context, "compilerTreeSha") != source.Tree ||
			finalProvenanceString(row.Context, "sourceReceiptSHA256") != finalProvenanceString(value.Source, "sourceReceiptSHA256") ||
			row.SourceReceipt.SHA256 != finalProvenanceString(value.Source, "sourceReceiptSHA256") {
			return fmt.Errorf("COMPLETE_NATIVE_COHORT_EXACT_CASE_RECEIPT")
		}
		seen[tuple] = true
		counts[row.Requirement]++
	}
	for _, name := range requirements {
		if counts[name] == 0 {
			return fmt.Errorf("COMPLETE_NATIVE_COHORT_MISSING_REQUIREMENT")
		}
	}
	if kind == "dedicated53" && !reflect.DeepEqual(counts, map[string]int{"T01": 23, "FN04": 3, "M02": 27}) {
		return fmt.Errorf("COMPLETE_NATIVE_D53_EXACT_REQUIREMENT_COUNTS")
	}
	if len(value.Originals) == 0 || len(value.BridgeInvocations) != 2 ||
		value.BridgeInvocations["materials"] == nil || value.BridgeInvocations["replay"] == nil {
		return fmt.Errorf("COMPLETE_NATIVE_COHORT_RECEIPT_CLOSURE")
	}
	return completeNativeAttachSemantics(value, false)
}

// Reconcile every replay row with the already authenticated source-derived
// case/variant receipt. Counts or requirement strings alone are insufficient.
func completeNativeAttachSemantics(value *completeNativeCohortObservation, attach bool) error {
	result := value.ReplayResult
	requirements, count := completeNativeExpectedRequirements(value.Kind)
	schema, outcome := "cherri-native-complete-replay/1", "PASS_COMPLETE_21_SEMANTIC_REPLAY"
	countKey := "executionVariantCount"
	if value.Kind == "dedicated53" {
		schema, outcome = "cherri-dedicated53-native-replay/1", "PASS_DEDICATED53_NATIVE_SEMANTICS"
		countKey = "caseCount"
	}
	actual, okay := finalProvenanceNumber(result, countKey)
	names, namesOkay := completeNativeStringArray(result["requirements"])
	rows, rowsOkay := result["cases"].([]any)
	if finalProvenanceString(result, "schema") != schema || finalProvenanceString(result, "outcome") != outcome ||
		finalProvenanceString(result, "executionProtocol") != completeNativeCohortProtocol(value.Kind) ||
		!okay || actual != int64(count) || !rowsOkay || len(rows) != count || !namesOkay ||
		!completeNativeRequirementSet(names, requirements) || !completeNativeJSONEqual(result["source"], value.Source) ||
		!finalProvenanceBool(result, "formalAcceptanceGranted", false) ||
		!finalProvenanceBool(result, "fullSafeRuntimeContractVerified", false) {
		return fmt.Errorf("COMPLETE_NATIVE_IMMUTABLE_REPLAY_RESULT")
	}
	if value.Kind == "case" {
		canonical, okay := finalProvenanceNumber(result, "canonicalCaseCount")
		if !okay || canonical != 122 {
			return fmt.Errorf("COMPLETE_NATIVE_122_CANONICAL_149_VARIANTS")
		}
	}
	byTuple := map[string]string{}
	for key, row := range value.Cases {
		tuple := completeNativeCaseTuple(row.Requirement, row.CaseID, row.VariantID)
		if _, exists := byTuple[tuple]; exists {
			return fmt.Errorf("COMPLETE_NATIVE_DUPLICATE_CASE_TUPLE")
		}
		byTuple[tuple] = key
	}
	seen := map[string]bool{}
	for _, item := range rows {
		row, okay := item.(map[string]any)
		tuple := completeNativeCaseTuple(finalProvenanceString(row, "requirement"),
			finalProvenanceString(row, "caseId"), finalProvenanceString(row, "variantId"))
		key, exists := byTuple[tuple]
		prior := value.Cases[key]
		semantics, hasSemantics := row["semantics"].(map[string]any)
		if !okay || !exists || seen[key] || !hasSemantics ||
			finalProvenanceString(row, "observationSHA256") != prior.Observation.SHA256 ||
			finalProvenanceString(row, "nativeTraceSHA256") != prior.Raw["nativeTrace"].SHA256 ||
			!completeNativeJSONEqual(row["ownerOriginals"], prior.OwnerOriginals) {
			return fmt.Errorf("COMPLETE_NATIVE_REPLAY_EXACT_CASE_JOIN")
		}
		if value.Kind == "case" {
			if finalProvenanceString(row, "dialect") != prior.Dialect ||
				finalProvenanceString(row, "buildProfile") != prior.BuildProfile ||
				!completeNativeJSONEqual(row["originals"], prior.Raw) {
				return fmt.Errorf("COMPLETE_NATIVE_149_REPLAY_VARIANT_ORIGINALS")
			}
		} else if finalProvenanceString(row, "key") != key ||
			!completeNativeJSONEqual(row["raw"], prior.Raw) ||
			!completeNativeJSONEqual(row["workflowOriginals"], prior.WorkflowOriginals) ||
			!completeNativeJSONEqual(row["workflowRegistry"], prior.Registry) {
			return fmt.Errorf("COMPLETE_NATIVE_D53_REPLAY_WORKFLOW_ORIGINALS")
		}
		if attach {
			prior.Semantics = semantics
			value.Cases[key] = prior
		} else if !completeNativeJSONEqual(semantics, prior.Semantics) {
			return fmt.Errorf("COMPLETE_NATIVE_REPLAY_CASE_SEMANTICS_CHANGED")
		}
		seen[key] = true
	}
	if len(seen) != len(value.Cases) {
		return fmt.Errorf("COMPLETE_NATIVE_REPLAY_MISSING_CASE")
	}
	return nil
}

// Fresh bridge process receipts have new paths, PIDs and times. Those explicitly
// current invocation fields are not old evidence. All original/native/source/
// case/replay fields and derived semantic output byte hashes remain exact.
func completeNativeStableCohort(value *completeNativeCohortObservation) any {
	if value == nil {
		return nil
	}
	pin := func(p completeNativeOriginal) finalProvenanceFile {
		return finalProvenanceFile{Bytes: p.Bytes, SHA256: p.SHA256}
	}
	return map[string]any{"schema": value.Schema, "kind": value.Kind, "source": value.Source,
		"caseCount": value.CaseCount, "requirements": value.Requirements, "cases": value.Cases,
		"originals": value.Originals, "nativeIdentity": value.NativeIdentity,
		"custodyReceipt": pin(value.CustodyReceipt), "materialsOriginal": pin(value.MaterialsOriginal),
		"replayOriginal": pin(value.ReplayOriginal), "replayResult": value.ReplayResult}
}
func completeNativeHydrateSuiteObservation(value *completeNativeSuiteObservation) error {
	if value == nil || value.Schema != completeNativeSuiteSchema || len(value.CohortReceipts) != 2 ||
		!value.RuntimeVerified || value.FormalAcceptanceGranted || value.CasesVerified != 202 {
		return fmt.Errorf("COMPLETE_NATIVE_SUITE_RECEIPT_SCHEMA")
	}
	all := append(append([]string{}, completeNative149Requirements...), completeNative53Requirements...)
	if !completeNativeRequirementSet(value.RequirementsVerified, all) {
		return fmt.Errorf("COMPLETE_NATIVE_SUITE_REQUIREMENT_UNION")
	}
	for _, kind := range []string{"case", "dedicated53"} {
		pin, present := value.CohortReceipts[kind]
		if !present || !filepath.IsAbs(pin.Path) || filepath.Clean(pin.Path) != pin.Path {
			return fmt.Errorf("COMPLETE_NATIVE_SUITE_COHORT_LOCATOR")
		}
		raw, err := completeNativeReadPinned(pin.Path, finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256},
			completeNativeSuiteReceiptLimit)
		if err != nil {
			return err
		}
		cohort := new(completeNativeCohortObservation)
		if err := completeNativeStrictDecode(raw, cohort); err != nil {
			return err
		}
		if err := completeNativeCohortShape(cohort, kind, value.Source); err != nil {
			return err
		}
		current := value.Complete149
		if kind == "dedicated53" {
			current = value.Dedicated53
		}
		if current != nil && !completeNativeJSONEqual(current, cohort) {
			return fmt.Errorf("COMPLETE_NATIVE_SUITE_RECEIPT_MEMORY_MISMATCH")
		}
		if kind == "case" {
			value.Complete149 = cohort
		} else {
			value.Dedicated53 = cohort
		}
		again, err := completeNativeReadPinned(pin.Path, finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256},
			completeNativeSuiteReceiptLimit)
		if err != nil || !bytes.Equal(raw, again) {
			return fmt.Errorf("COMPLETE_NATIVE_SUITE_RECEIPT_CHANGED")
		}
	}
	return nil
}
func completeNativeCompareSuiteObservation(original, current *completeNativeSuiteObservation) error {
	if original == nil || current == nil {
		if original == nil && current == nil {
			return nil
		}
		return fmt.Errorf("COMPLETE_NATIVE_SUITE_PRESENCE_CHANGED")
	}
	if err := completeNativeHydrateSuiteObservation(original); err != nil {
		return err
	}
	if err := completeNativeHydrateSuiteObservation(current); err != nil {
		return err
	}
	if original.Schema != current.Schema || !reflect.DeepEqual(original.Source, current.Source) ||
		original.CasesVerified != current.CasesVerified || original.RuntimeVerified != current.RuntimeVerified ||
		original.FormalAcceptanceGranted != current.FormalAcceptanceGranted ||
		!reflect.DeepEqual(original.RequirementsVerified, current.RequirementsVerified) ||
		!completeNativeJSONEqual(completeNativeStableCohort(original.Complete149), completeNativeStableCohort(current.Complete149)) ||
		!completeNativeJSONEqual(completeNativeStableCohort(original.Dedicated53), completeNativeStableCohort(current.Dedicated53)) {
		return fmt.Errorf("COMPLETE_NATIVE_SUITE_ORIGINAL_REPLAY_CHANGED")
	}
	return nil
}
func completeNativeSortedCaseKeys[T any](values map[string]T) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
