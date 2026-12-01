//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// This is one opt-in cross-language bootstrap control. It uses real repository
// files but a synthetic source identity and deliberately incomplete producer
// request. It cannot grant provider, signing, native, or requirement credit.
// The separate owner must set CHERRI_COMPLETE_NATIVE_BRIDGE_INTEROP=1 and retain
// CHERRI_COMPLETE_NATIVE_BRIDGE_INTEROP_EVIDENCE outside the source checkout.
// The original focused Go180 profile is insufficient; use the separately
// reviewed Go360 owner profile. The production bridge180/150/30 is unchanged.
var completeNativeInteropSourceNames = []string{
	"build_profile.go",
	"debug_stdlib_test.go",
	"language_emit_adapter.go",
	"mobile_compiler.go",
	"p15_binding_defaults_acceptance_test.go",
	"p15_brg15_joined_transport_test.go",
	"p15_call_acceptance_test.go",
	"p15_call_order_oracle_test.go",
	"p15_call_order_test.go",
	"p15_combined_capture_order_test.go",
	"p15_combined_function_defaults_test.go",
	"p15_combined_parameter_forms_test.go",
	"p15_combined_value_blocks_test.go",
	"p15_function_transport_strict_oracle_test.go",
	"p15_native_complete_signing_test.go",
	"p15_native_explicit_signing_export_test.go",
	"p15_rp26_caller_input_void_test.go",
	"p15_short_circuit_test.go",
	"p15_signing_explicit_joined_test.go",
	"p15_typed_capture_acceptance_test.go",
	"signing.go",
	"tests/language-v2/native-rp12-original-cases.json",
	"tests/language-v2/repair-regression-plan.json",
	"tests/language-v2/rp26-partial-marker-inputs.json",
	"tests/language-v2/v2-brg08-inline-codec.cherri",
	"tests/language-v2/v2-brg14-value-block-return.cherri",
	"tests/language-v2/v2-brg15-joined-transport.cherri",
	"tests/language-v2/v2-brg16-numeric-bounds.json",
	"tests/language-v2/v2-rp15-compound-once.cherri",
	"tests/language-v2/v2-rp17-comparisons-arithmetic.cherri",
	"tests/language-v2/v2-rp19-literal-unicode.cherri",
	"tests/language-v2/v2-rp21-safe-indexing.json",
	"tests/language-v2/v2-rp26-caller-input-void.cherri",
	"tests/native-runtime/typed-default-original-cases.json",
	"tests/runtime_poc/CherriBindingCapturePOC.cherri",
	"tools/language-acceptance/capture_order_execution.go",
	"tools/language-acceptance/capture_order_inventory.json",
	"tools/language-acceptance/combined_arithmetic_inventory.json",
	"tools/language-acceptance/combined_index_arithmetic_inventory.json",
	"tools/language-acceptance/combined_unicode_inventory.json",
	"tools/language-acceptance/combined_value_block_inventory.json",
	"tools/language-acceptance/explicit_signing_execution.go",
	"tools/language-acceptance/function_joined_scenarios_execution.go",
	"tools/language-acceptance/function_return_execution.go",
	"tools/language-acceptance/short_circuit_inventory.json",
	"tools/shortcuts-simulator-qa/dedicated53_observation.py",
	"tools/shortcuts-simulator-qa/dedicated53_packets.py",
	"tools/shortcuts-simulator-qa/dedicated53_replay.py",
	"tools/shortcuts-simulator-qa/dedicated53_semantics.py",
	"tools/shortcuts-simulator-qa/native_complete_cohort_observation.py",
	"tools/shortcuts-simulator-qa/native_complete_cohort_replay.py",
	"tools/shortcuts-simulator-qa/native_complete_cohort_semantics.py",
	"tools/shortcuts-simulator-qa/native_complete_cohorts.py",
	"tools/shortcuts-simulator-qa/native_complete_intake_bridge.py",
	"tools/shortcuts-simulator-qa/native_complete_signing_fixtures.py",
	"tools/shortcuts-simulator-qa/native_complete_supplement_fixtures.py",
	"tools/shortcuts-simulator-qa/native_contract_fixtures.py",
	"tools/shortcuts-simulator-qa/native_explicit_signing_fixtures.py",
	"tools/shortcuts-simulator-qa/native_flow_contract_fixtures.py",
	"tools/shortcuts-simulator-qa/native_go_fixture_stream.py",
	"tools/shortcuts-simulator-qa/native_loop_contract_fixtures.py",
	"tools/shortcuts-simulator-qa/native_numeric_contract_fixtures.py",
	"tools/shortcuts-simulator-qa/native_rp12_original_fixtures.py",
	"tools/shortcuts-simulator-qa/native_typed_default_fixtures.py",
	"tools/shortcuts-simulator-qa/shortcut_library_identity.py",
}

func completeNativeInteropPutJSON(t *testing.T, directory, name string, value any) completeNativeOriginal {
	t.Helper()
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	pin, err := completeNativeBridgePut(filepath.Join(directory, name), append(body, '\n'))
	if err != nil {
		t.Fatal(err)
	}
	return pin
}

// Build a coherent synthetic full tree of the65 actual selected source files.
// This is a parser/bootstrap fixture, not a fetched GitHub tree or real commit.
func completeNativeInteropAuthority(t *testing.T, bodies map[string][]byte, modes map[string]string) (
	*completeNativeSourceAuthority, []byte, []byte) {
	t.Helper()
	type entry struct {
		name, mode, kind, id string
		size                 int64
	}
	directories := map[string]map[string]entry{"": {}}
	files := map[string]any{}
	for name, body := range bodies {
		parts := strings.Split(name, "/")
		directory := ""
		for _, component := range parts[:len(parts)-1] {
			child := path.Join(directory, component)
			if _, present := directories[child]; !present {
				directories[child] = map[string]entry{}
				directories[directory][component] = entry{name: child, mode: "40000", kind: "tree"}
			}
			directory = child
		}
		blob := githubObjectSHA("blob", body)
		directories[directory][parts[len(parts)-1]] = entry{name: name, mode: modes[name],
			kind: "blob", id: blob, size: int64(len(body))}
		files[name] = map[string]any{"mode": modes[name], "gitBlob": blob,
			"bytes": len(body), "sha256": finalProvenanceDigest(body)}
	}
	var rows []any
	var treeID func(string) string
	treeID = func(directory string) string {
		entries := directories[directory]
		names := make([]string, 0, len(entries))
		for name := range entries {
			names = append(names, name)
		}
		sort.Slice(names, func(i, j int) bool {
			left, right := names[i], names[j]
			if entries[left].kind == "tree" {
				left += "/"
			}
			if entries[right].kind == "tree" {
				right += "/"
			}
			return left < right
		})
		var raw bytes.Buffer
		for _, name := range names {
			e := entries[name]
			if e.kind == "tree" {
				e.id = treeID(e.name)
			}
			id, err := hex.DecodeString(e.id)
			if err != nil || len(id) != 20 {
				t.Fatal("synthetic tree object identity", err)
			}
			fmt.Fprintf(&raw, "%s %s%c", e.mode, name, byte(0))
			raw.Write(id)
			mode, plural := e.mode, "blobs"
			if e.kind == "tree" {
				mode, plural = "040000", "trees"
			}
			row := map[string]any{"path": e.name, "mode": mode, "type": e.kind, "sha": e.id,
				"url": "https://api.github.com/repos/davidpovarsky/cherri/git/" + plural + "/" + e.id}
			if e.kind == "blob" {
				row["size"] = e.size
			}
			rows = append(rows, row)
		}
		return githubObjectSHA("tree", raw.Bytes())
	}
	tree := treeID("")
	source := finalProvenanceSource{Repository: "davidpovarsky/cherri",
		SHA: strings.Repeat("a", 40), Tree: tree}
	inventoryRaw := completeNativeTestJSON(t, map[string]any{
		"schema":     "cherri-complete-native-source-authority/1",
		"repository": source.Repository, "commit": source.SHA, "tree": tree, "files": files})
	treeRaw := completeNativeTestJSON(t, map[string]any{"sha": tree,
		"url":       "https://api.github.com/repos/davidpovarsky/cherri/git/trees/" + tree,
		"truncated": false, "tree": rows})
	authority, err := completeNativeSourceAuthorityFromOriginals(context.Background(), source, inventoryRaw, treeRaw)
	if err != nil || authority == nil || len(authority.Files) != 65 {
		t.Fatal("synthetic full source authority", err)
	}
	return authority, inventoryRaw, treeRaw
}

func TestCompleteNativeBridgeIsolatedPythonImportFailure(t *testing.T) {
	if os.Getenv("CHERRI_COMPLETE_NATIVE_BRIDGE_INTEROP") != "1" {
		t.Skip("opt-in real Python child requires its separate Go360 qualification profile")
	}
	deadline, bounded := t.Deadline()
	if !bounded || time.Until(deadline) < completeNativeBridgeWhole+60*time.Second {
		t.Fatal("separate qualification must admit bridge180 plus fixture/closing time; old Go180 is insufficient")
	}
	if completeNativeBridgeWhole != 180*time.Second || completeNativeBridgeReserve != 30*time.Second {
		t.Fatal("production bridge profile changed")
	}
	ctx, cancel := context.WithDeadline(context.Background(), deadline.Add(-30*time.Second))
	defer cancel()

	parent := os.Getenv("CHERRI_COMPLETE_NATIVE_BRIDGE_INTEROP_EVIDENCE")
	if err := completeNativeBridgeCanonicalDirectory(parent); err != nil {
		t.Fatal("explicit owned evidence parent", err)
	}
	directory, err := os.MkdirTemp(parent, "synthetic-bridge-import-")
	if err != nil {
		t.Fatal(err)
	}
	// No t.TempDir cleanup for this namespace: the actual owner retains every
	// process/stream/source original, including any unexpected failure.
	t.Logf("CHERRI_BRIDGE_INTEROP_EVIDENCE=%s", directory)
	work, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repository := filepath.Clean(filepath.Join(work, "..", ".."))
	if err := completeNativeBridgeCanonicalDirectory(repository); err != nil {
		t.Fatal(err)
	}
	if directory == repository || strings.HasPrefix(directory, repository+string(os.PathSeparator)) {
		t.Fatal("interoperability evidence must be outside the source checkout")
	}
	if len(completeNativeInteropSourceNames) != 65 {
		t.Fatal("exact original65 path closure changed")
	}

	bodies := map[string][]byte{}
	modes := map[string]string{}
	originalPaths := map[string]string{}
	originalPins := map[string]finalProvenanceFile{}
	originalIdentities := map[string]os.FileInfo{}
	for _, name := range completeNativeInteropSourceNames {
		if !completeNativePath(name) {
			t.Fatal("source closure path", name)
		}
		if _, duplicate := bodies[name]; duplicate {
			t.Fatal("duplicate source closure path", name)
		}
		filename := filepath.Join(repository, filepath.FromSlash(name))
		resolved, err := filepath.EvalSymlinks(filename)
		if err != nil || resolved != filename {
			t.Fatal("actual source closure must be complete and non-symlink", name, err)
		}
		info, err := os.Lstat(filename)
		if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 2*1024*1024 {
			t.Fatal("actual repository source file", name, err)
		}
		body, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		pin := finalProvenanceFile{Bytes: int64(len(body)), SHA256: finalProvenanceDigest(body)}
		if _, err := finalProvenanceRead(filename, pin, false); err != nil {
			t.Fatal("actual source before", name, err)
		}
		after, err := os.Lstat(filename)
		if err != nil || !os.SameFile(info, after) || !info.ModTime().Equal(after.ModTime()) ||
			info.Size() != after.Size() || info.Mode() != after.Mode() {
			t.Fatal("actual source read race", name, err)
		}
		mode := "100644"
		if info.Mode()&0111 != 0 {
			mode = "100755"
		}
		bodies[name], modes[name] = body, mode
		originalPaths[name], originalPins[name], originalIdentities[name] = filename, pin, info
	}
	beforePin := completeNativeInteropPutJSON(t, directory, "repository-inputs.before.original.json", originalPins)
	completeNativeInteropPutJSON(t, directory, "repository-input-paths.original.json", originalPaths)
	authority, inventoryRaw, treeRaw := completeNativeInteropAuthority(t, bodies, modes)
	sourceReceipt := completeNativeOriginal{"synthetic/source.original.json", int64(len(inventoryRaw)),
		finalProvenanceDigest(inventoryRaw)}
	sourceIdentity := map[string]any{"commitSha": authority.Source.SHA, "treeSha": authority.Source.Tree,
		"sourceReceiptSHA256": sourceReceipt.SHA256}
	entries := []completeNativeTestMember{{sourceReceipt.Path, inventoryRaw, 0},
		{"synthetic/source-tree.original.json", treeRaw, 0}}
	config := completeNativeBridgeConfiguration{SourceFiles: map[string]completeNativeOriginal{}}
	contentMembers := map[string]finalProvenanceFile{}
	for _, entry := range entries {
		contentMembers[entry.name] = finalProvenanceFile{Bytes: int64(len(entry.body)), SHA256: finalProvenanceDigest(entry.body)}
	}
	for _, name := range completeNativeInteropSourceNames {
		body := bodies[name]
		member := "actual-source/" + name
		pin := completeNativeOriginal{member, int64(len(body)), finalProvenanceDigest(body)}
		config.SourceFiles[name] = pin
		entries = append(entries, completeNativeTestMember{member, body, 0})
		contentMembers[member] = finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256}
	}
	manifest := map[string]any{
		"schema": "cherri-native-complete-cohort-bundle/1", "source": sourceIdentity,
		"executionProtocol":  "ios-imported-workflow-engine/1",
		"acquisition":        map[string]any{"kind": "synthetic-incomplete-interoperability-control/1"},
		"contentMembers":     contentMembers,
		"canonicalGoExports": map[string]any{}, "packetGoExport": nil,
		"liveSigningGoExport": nil, "cases": map[string]any{},
	}
	manifestRaw := completeNativeTestJSON(t, manifest)
	manifestPin := completeNativeOriginal{"synthetic/bundle-manifest.original.json",
		int64(len(manifestRaw)), finalProvenanceDigest(manifestRaw)}
	entries = append(entries, completeNativeTestMember{manifestPin.Path, manifestRaw, 0})
	temporaryZIP, archivePin, members := completeNativeTestArchive(t, entries)
	zipRaw, err := os.ReadFile(temporaryZIP)
	if err != nil {
		t.Fatal(err)
	}
	retainedZIP, err := completeNativeBridgePut(filepath.Join(directory, "synthetic-inputs.original.zip"), zipRaw)
	if err != nil || retainedZIP.Bytes != archivePin.Bytes || retainedZIP.SHA256 != archivePin.SHA256 {
		t.Fatal("retain complete synthetic original container", err)
	}
	archive, err := completeNativeReadArchive(ctx, retainedZIP.Path, archivePin, members)
	if err != nil {
		t.Fatal(err)
	}

	python := os.Getenv("CHERRI_COMPLETE_NATIVE_BRIDGE_INTEROP_PYTHON")
	if python == "" {
		python = "/usr/bin/python3"
	}
	python, err = filepath.EvalSymlinks(python)
	if err != nil || !filepath.IsAbs(python) {
		t.Fatal("actual Python interpreter", err)
	}
	pythonInfo, err := os.Lstat(python)
	if err != nil || !pythonInfo.Mode().IsRegular() || pythonInfo.Mode()&0111 == 0 ||
		pythonInfo.Size() <= 0 || pythonInfo.Size() > completeNativeMemberLimit {
		t.Fatal("actual Python executable", err)
	}
	pythonRaw, err := os.ReadFile(python)
	if err != nil {
		t.Fatal(err)
	}
	config.PythonPath = python
	config.PythonPin = finalProvenanceFile{Bytes: int64(len(pythonRaw)), SHA256: finalProvenanceDigest(pythonRaw)}
	completeNativeInteropPutJSON(t, directory, "configuration.original.json", map[string]any{
		"syntheticOnly": true, "formalAcceptance": false, "nativeExecution": false,
		"actualRepositoryFiles": len(config.SourceFiles), "configuration": config,
		"wholeSeconds": 180, "childSeconds": 150, "closingReserveSeconds": 30,
		"pythonChildren": 1, "compilerChildren": 0, "signerChildren": 0, "nativeChildren": 0,
	})
	session, err := completeNativePrepareBridge(ctx, archive, authority, config, directory)
	if err != nil {
		t.Fatal("prepare real isolated bootstrap", err)
	}
	request := map[string]any{
		"schema": "cherri-native-complete-intake-bridge-request/1", "kind": "case",
		"bundleRoot": session.BundleRoot, "sourceRoot": session.SourceRoot, "members": archive.Members,
		"bundleManifest": manifestPin, "source": sourceIdentity, "sourceReceipt": sourceReceipt,
		"executionProtocol": "ios-imported-workflow-engine/1", "packetToken": strings.Repeat("1", 32),
		"producerBindings": map[string]any{"canonical": map[string]any{}, "packet": nil},
		"liveSigning":      nil, "caseOriginals": map[string]any{},
	}

	// Exactly one real Python invocation. No retry or alternative bootstrap.
	observation, childErr := session.invoke(ctx, "materials", request)
	recheckErr := session.recheck(ctx)
	afterPins := map[string]finalProvenanceFile{}
	for _, name := range completeNativeInteropSourceNames {
		filename, wanted := originalPaths[name], originalPins[name]
		info, err := os.Lstat(filename)
		prior := originalIdentities[name]
		if err != nil || !os.SameFile(prior, info) || !prior.ModTime().Equal(info.ModTime()) ||
			prior.Size() != info.Size() || prior.Mode() != info.Mode() {
			t.Fatal("actual repository source changed after Python child", name, err)
		}
		if _, err := finalProvenanceRead(filename, wanted, false); err != nil {
			t.Fatal("actual repository source bytes changed", name, err)
		}
		afterPins[name] = wanted
	}
	afterPin := completeNativeInteropPutJSON(t, directory, "repository-inputs.after.original.json", afterPins)
	if recheckErr != nil || beforePin.Bytes != afterPin.Bytes || beforePin.SHA256 != afterPin.SHA256 {
		t.Fatal("failed-child source/materialized/archive closure", recheckErr)
	}
	completeNativeInteropPutJSON(t, directory, "failed-child-input-closure.original.json", map[string]any{
		"syntheticOnly": true, "repositoryInputsBefore": beforePin, "repositoryInputsAfter": afterPin,
		"sessionInputPins": session.Pins, "archive": retainedZIP,
		"allOriginalAndMaterializedInputsRechecked": true, "nativeExecution": false, "formalAcceptance": false,
	})
	if observation == nil || childErr == nil || childErr.Error() != "COMPLETE_NATIVE_BRIDGE_PROCESS_FAILED" {
		t.Fatal("expected one real Python rejection, not bootstrap/admission success", childErr)
	}
	readOriginal := func(name string) []byte {
		t.Helper()
		pin, present := observation.Originals[name]
		if !present {
			t.Fatal("missing actual failed-child original", name)
		}
		body, err := completeNativeReadPinned(pin.Path,
			finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256}, completeNativeBridgeJSONLimit)
		if err != nil {
			t.Fatal("actual failed-child original", name, err)
		}
		return body
	}
	processRaw := readOriginal("process")
	process, err := decodeNativeEncodingObject(processRaw)
	if err != nil {
		t.Fatal(err)
	}
	startedRaw := readOriginal("started")
	started, err := decodeNativeEncodingObject(startedRaw)
	if err != nil {
		t.Fatal(err)
	}
	pid, numeric := finalProvenanceNumber(process, "pid")
	pgid, groupNumeric := finalProvenanceNumber(process, "pgid")
	exit, exitNumeric := finalProvenanceNumber(process, "exitCode")
	if finalProvenanceString(process, "status") != "FAILED" || !numeric || !groupNumeric || pid <= 1 || pgid != pid ||
		!exitNumeric || exit != 1 || !finalProvenanceBool(process, "ownershipVerified", true) ||
		!finalProvenanceBool(process, "groupAbsentAfterWait", true) ||
		!finalProvenanceBool(process, "timedOut", false) ||
		!finalProvenanceBool(process, "stdoutOverflow", false) ||
		!finalProvenanceBool(process, "stderrOverflow", false) ||
		!finalProvenanceBool(process, "nativeExecution", false) ||
		!finalProvenanceBool(process, "formalAcceptance", false) {
		t.Fatal("actual failed child must remain failed, ordinary exit1, owned and fully closed")
	}
	for _, name := range []string{"pid", "pgid", "argv", "command", "startedAt", "wholeSeconds", "childSeconds", "closingReserveSeconds"} {
		if !completeNativeJSONEqual(process[name], started[name]) {
			t.Fatal("actual started/process original disagreement", name)
		}
	}
	if _, signalled := process["cleanupSignalSent"]; signalled {
		t.Fatal("ordinary expected rejection must not require cleanup signalling")
	}
	for name, wanted := range map[string]int64{"wholeSeconds": 180, "childSeconds": 150, "closingReserveSeconds": 30} {
		actual, okay := finalProvenanceNumber(process, name)
		if !okay || actual != wanted {
			t.Fatal("production process bound changed", name)
		}
	}
	if len(readOriginal("stdout")) != 0 {
		t.Fatal("failed request must not emit a purported successful output descriptor")
	}
	failure, err := decodeNativeEncodingObject(readOriginal("stderr"))
	if err != nil || !completeNativeKeys(failure, "schema", "errorType", "code") ||
		finalProvenanceString(failure, "schema") != "cherri-native-complete-intake-bridge-failure/1" ||
		finalProvenanceString(failure, "errorType") != "FixtureRejected" ||
		finalProvenanceString(failure, "code") != "BRIDGE_SEVEN_CANONICAL_BINDINGS" {
		t.Fatal("real isolated import must reach the exact intended producer guard", err)
	}
	expectedArgv := []string{python, "-I", "-S", "-B", "-c", completeNativeBridgeBootstrap,
		filepath.Join(session.SourceRoot, "tools", "shortcuts-simulator-qa"),
		filepath.Join(session.SourceRoot, filepath.FromSlash(completeNativeBridgePath)),
		"materials", "--request", filepath.Join(observation.Directory, "request.derived.json"),
		"--output", filepath.Join(observation.Directory, "output.derived.json")}
	if !completeNativeJSONEqual(process["argv"], expectedArgv) {
		t.Fatal("actual isolated interpreter/bootstrap argv")
	}
	requestRaw := readOriginal("request")
	retainedRequest, err := decodeNativeEncodingObject(requestRaw)
	if err != nil || !completeNativeJSONEqual(retainedRequest, request) {
		t.Fatal("actual request original changed", err)
	}
	beforeSession, err := decodeNativeEncodingObject(readOriginal("inputsBefore"))
	if err != nil || !completeNativeJSONEqual(beforeSession, session.Pins) {
		t.Fatal("actual prechild materialized input pins", err)
	}
	if observation.Output != nil || observation.OutputOriginal != (completeNativeOriginal{}) {
		t.Fatal("failed Python request must not acquire a success output")
	}
	if _, exists := observation.Originals["output"]; exists {
		t.Fatal("failed request exposed output original")
	}
	if _, err := os.Lstat(filepath.Join(observation.Directory, "output.derived.json")); !os.IsNotExist(err) {
		t.Fatal("failed Python request wrote a success artifact", err)
	}
	if !reflect.DeepEqual(originalPins, afterPins) {
		t.Fatal("actual65 repository input closure")
	}
	if err := ctx.Err(); err != nil {
		t.Fatal("qualification closing deadline", err)
	}
	result := map[string]any{
		"schema": "cherri-native-bridge-real-import-control/1",
		"status": "PASS_EXPECTED_REJECTION_ONLY", "syntheticOnly": true,
		"actualPythonChildren": 1, "actualRepositoryFiles": 65,
		"expectedError": "BRIDGE_SEVEN_CANONICAL_BINDINGS",
		"bridgeStatus":  "FAILED", "bridgeExitCode": 1,
		"argv": expectedArgv, "processOriginals": observation.Originals,
		"repositoryInputsBefore": beforePin, "repositoryInputsAfter": afterPin,
		"nativeExecution": false, "formalAcceptance": false,
	}
	resultPin := completeNativeInteropPutJSON(t, directory, "result.original.json", result)
	t.Logf("CHERRI_BRIDGE_INTEROP_RESULT path=%s bytes=%d sha256=%s",
		resultPin.Path, resultPin.Bytes, resultPin.SHA256)
}
