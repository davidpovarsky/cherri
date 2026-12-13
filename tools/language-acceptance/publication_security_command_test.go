package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func publicationCommandEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range []string{"CHERRI_CI04_EXPECTED", "CHERRI_CI04_EXPECTED_SHA256", "CHERRI_CI04_MANIFEST"} {
		t.Setenv(key, "")
	}
}

func publicationCommandArguments(path, digest, output string) []string {
	return []string{"--verify-publication-security", "--rp43-evidence", path, "--rp43-evidence-sha256", digest, "--out-dir", output}
}

// These synthetic parser inputs never execute a signer or grant production
// evidence. Their real temporary Git blobs let the unchanged intake check every
// original source pin, event, byte digest and process boundary independently.
func publicationCommandRP43Fixture(t *testing.T) (string, string, []EvidenceRecord) {
	t.Helper()
	var root = t.TempDir()
	for _, path := range outputSigningProductionPaths {
		var name = filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("synthetic CI04 intake fixture: "+path+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	finalProvenanceTestGit(t, root, "init", "-b", "agent/ci04-fixture")
	finalProvenanceTestGit(t, root, "config", "user.name", "CI04 fixture")
	finalProvenanceTestGit(t, root, "config", "user.email", "fixture@example.invalid")
	finalProvenanceTestGit(t, root, "remote", "add", "origin", "https://github.com/davidpovarsky/cherri.git")
	finalProvenanceTestGit(t, root, "add", ".")
	finalProvenanceTestGit(t, root, "commit", "-m", "Synthetic CI04 input controls only")
	var source, records = publicationCommandRP43Records(t, root)
	return root, source, records
}

func publicationCommandRP43Records(t *testing.T, root string) (string, []EvidenceRecord) {
	t.Helper()
	var source = finalProvenanceTestGit(t, root, "rev-parse", "HEAD")
	repositoryContextTestChdir(t, root)
	var files, err = editorGitSourceFiles(root, source, outputSigningProductionPaths)
	if err != nil {
		t.Fatal(err)
	}
	var exitCode = 0
	var timedOut = false
	var raw = outputSigningControlEvents()
	var stderr = []byte{}
	var receipt = outputSigningProcessReceipt{GOOS: "linux", editorProcessReceipt: editorProcessReceipt{
		FormatVersion: 1, Requirement: "RP43", SourceCommit: source, SourceCleanBefore: true, SourceCleanAfter: true,
		Command: productionTestCommand(outputSigningTests), RequiredTests: outputSigningRequiredEvents(), DiscoveredTests: outputSigningRequiredEvents(),
		SourceFiles: files, ExitCode: &exitCode, TimedOut: &timedOut,
		StartedUTC: "2026-11-19T23:59:59Z", FinishedUTC: "2026-11-20T00:00:01Z", ElapsedSeconds: 2,
		RawSHA256: editorSHA(raw), RawBytes: len(raw), StderrSHA256: editorSHA(stderr), StderrBytes: len(stderr)}}
	var encoded, marshalErr = json.Marshal(receipt)
	if marshalErr != nil {
		t.Fatal(marshalErr)
	}
	var originals = t.TempDir()
	var artifacts []EvidenceArtifact
	for i, data := range [][]byte{encoded, raw, stderr} {
		var path = filepath.Join(originals, outputSigningArtifacts[i])
		if err = os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		artifacts = append(artifacts, EvidenceArtifact{Path: path, SHA256: editorSHA(data)})
	}
	var records []EvidenceRecord
	for _, tier := range outputSigningTiers {
		records = append(records, EvidenceRecord{EvidenceID: "synthetic-rp43-" + tier, Requirements: []string{"RP43"}, Tier: tier,
			ImplementationSHA: source, TestID: outputSigningProducer(tier), Command: productionTestCommand(outputSigningTests), Result: "passed",
			Assertions: map[string]string{"required_production_tests": strings.Join(outputSigningTests, "\n"),
				"required_go_events": strings.Join(outputSigningRequiredEvents(), "\n"), "scope": outputSigningScope, "required_host_os": "linux"}, Artifacts: artifacts})
	}
	return source, records
}

func publicationCommandWriteRecords(t *testing.T, records []EvidenceRecord) (string, string, []byte) {
	t.Helper()
	var raw, err = json.Marshal(records)
	if err != nil {
		t.Fatal(err)
	}
	var path = filepath.Join(t.TempDir(), "records.original.json")
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return path, editorSHA(raw), raw
}

func TestPublicationSecurityCommandDispatch(t *testing.T) {
	for _, args := range [][]string{nil, {"--phase", "local"}, {"--out", "normal.json"},
		{"--verify-final-delivery", "--out", "/tmp/delivery.json"}, {"--verify-repository-context", "B01", "--out-dir", "/tmp/baseline"}} {
		if handled, code := publicationSecurityCommand(args); handled || code != 0 {
			t.Fatalf("existing operation intercepted: %v", args)
		}
	}
	var output = repositoryContextTestDirectory(t)
	var valid = publicationCommandArguments("/tmp/original.json", strings.Repeat("a", 64), output)
	for _, args := range [][]string{{"--verify-publication-security"}, {"--verify-publication-securit"}, {"--rp43-evidence"},
		append(append([]string{}, valid...), "--phase", "final"),
		publicationCommandArguments("relative.json", strings.Repeat("a", 64), output),
		publicationCommandArguments("/tmp/original.json", "not-a-digest", output),
		publicationCommandArguments("/tmp/original.json", strings.Repeat("a", 64), "relative-output")} {
		if handled, code := publicationSecurityCommand(args); !handled || code != 1 {
			t.Fatalf("malformed explicit operation admitted or fell through: %v", args)
		}
		if _, err := os.Lstat(output); !os.IsNotExist(err) {
			t.Fatal("malformed command wrote an output")
		}
	}
}

func TestPublicationSecurityCommandRP43Intake(t *testing.T) {
	var _, source, records = publicationCommandRP43Fixture(t)
	var path, digest, raw = publicationCommandWriteRecords(t, records)
	var output = repositoryContextTestDirectory(t)
	var selected, retained, err = publicationSecurityRP43Original(path, digest, source, output)
	if err != nil || !reflect.DeepEqual(selected, &records[1]) || !bytes.Equal(retained, raw) {
		t.Fatalf("valid pinned synthetic intake was not preserved: %v", err)
	}
	for _, control := range []struct {
		name   string
		change func([]EvidenceRecord) []EvidenceRecord
	}{
		{"duplicate security record", func(r []EvidenceRecord) []EvidenceRecord { return append(r, r[1]) }},
		{"historical source", func(r []EvidenceRecord) []EvidenceRecord { r[1].ImplementationSHA = strings.Repeat("f", 40); return r }},
		{"missing originals", func(r []EvidenceRecord) []EvidenceRecord { r[1].Artifacts = nil; return r }},
		{"claim without actual command", func(r []EvidenceRecord) []EvidenceRecord { r[1].Command = nil; return r }},
		{"missing selected component", func(r []EvidenceRecord) []EvidenceRecord { return r[:1] }},
	} {
		t.Run(control.name, func(t *testing.T) {
			var changed []EvidenceRecord
			if err := json.Unmarshal(raw, &changed); err != nil {
				t.Fatal(err)
			}
			var original, pin, _ = publicationCommandWriteRecords(t, control.change(changed))
			if _, _, err := publicationSecurityRP43Original(original, pin, source, output); err == nil {
				t.Fatal("invalid original acquired CI04 input credit")
			}
		})
	}
	t.Run("independent array digest", func(t *testing.T) {
		if _, _, err := publicationSecurityRP43Original(path, strings.Repeat("f", 64), source, output); err == nil {
			t.Fatal("changed input authority accepted")
		}
	})
	t.Run("duplicate JSON key", func(t *testing.T) {
		var changed = bytes.Replace(raw, []byte(`"result":"passed"`), []byte(`"result":"failed","result":"passed"`), 1)
		var original = filepath.Join(t.TempDir(), "ambiguous.json")
		if err := os.WriteFile(original, changed, 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := publicationSecurityRP43Original(original, editorSHA(changed), source, output); err == nil {
			t.Fatal("ambiguous selected original accepted")
		}
	})
	t.Run("original stream tampering", func(t *testing.T) {
		var stream = records[1].Artifacts[1].Path
		var original, err = os.ReadFile(stream)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(stream, append(original, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
		defer os.WriteFile(stream, original, 0600)
		if _, _, err = publicationSecurityRP43Original(path, digest, source, output); err == nil {
			t.Fatal("changed original process bytes accepted")
		}
	})
}

func TestPublicationSecurityCommandMissingContextRetainsInput(t *testing.T) {
	publicationCommandEnvironment(t)
	var _, source, records = publicationCommandRP43Fixture(t)
	var path, digest, original = publicationCommandWriteRecords(t, records)
	var output = repositoryContextTestDirectory(t)
	if handled, code := publicationSecurityCommand(publicationCommandArguments(path, digest, output)); !handled || code != 2 {
		t.Fatalf("missing CI04 final tuple did not remain NOT_RUN: %t %d", handled, code)
	}
	var result publicationSecurityCommandResult
	var admitted []EvidenceRecord
	for name, value := range map[string]any{"publication-security-context-result.json": &result, "publication-security-context-evidence.json": &admitted} {
		var raw, err = os.ReadFile(filepath.Join(output, name))
		if err != nil || json.Unmarshal(raw, value) != nil {
			t.Fatalf("missing scoped result: %v", err)
		}
	}
	if result.Status != "NOT_RUN" || result.Passed || result.ImplementationSHA != source || !result.RP43InputValidated ||
		result.RP43ProducerExecuted || result.Full179Executed || result.ClosureComplete || result.FormalAcceptanceGranted ||
		len(admitted) != 0 || result.EvidenceRecordCount != 0 || len(result.ExecutedLevels) != 0 ||
		!reflect.DeepEqual(result.SourceBefore, result.SourceAfter) || result.Scope != publicationSecurityCommandScope {
		t.Fatalf("scoped pending input granted unrelated credit: %+v", result)
	}
	var retained, err = os.ReadFile(filepath.Join(output, "rp43-records.original.json"))
	if err != nil || !bytes.Equal(retained, original) {
		t.Fatal("original input bytes were not preserved")
	}
	for _, artifact := range result.Artifacts {
		var raw, err = os.ReadFile(artifact.Path)
		if err != nil || editorSHA(raw) != artifact.SHA256 {
			t.Fatal("scoped artifact custody mismatch")
		}
	}
	for _, name := range []string{"acceptance-report.json", "acceptance-local-evidence.json", "requirements-evidence-map.json"} {
		if _, err = os.Lstat(filepath.Join(output, name)); !os.IsNotExist(err) {
			t.Fatal("focused intake wrote an aggregate companion")
		}
	}
	if _, code := publicationSecurityCommand(publicationCommandArguments(path, digest, output)); code != 1 {
		t.Fatal("existing evidence output was overwritten")
	}
}

func TestPublicationSecurityCommandOutputIsolation(t *testing.T) {
	publicationCommandEnvironment(t)
	var root, _, records = publicationCommandRP43Fixture(t)
	var path, digest, _ = publicationCommandWriteRecords(t, records)
	var output = filepath.Join(root, "forbidden-output")
	if _, code := publicationSecurityCommand(publicationCommandArguments(path, digest, output)); code != 1 {
		t.Fatal("focused output dirtied its executing source")
	}
	if _, err := os.Lstat(output); !os.IsNotExist(err) {
		t.Fatal("rejected output was created inside source")
	}
	var docs = t.TempDir()
	var manifest = publicationSecurityManifest{Schema: "cherri-ci04-locators/1", Bindings: finalProvenanceManifest{
		SourceDirectories: map[string]string{"implementation": root, "compiler": root, "docs": docs}}}
	var mraw, _ = json.Marshal(manifest)
	var expected = publicationSecurityExpected{Schema: "cherri-ci04-expected/1", ManifestSHA256: editorSHA(mraw)}
	var eraw, _ = json.Marshal(expected)
	var inputs = t.TempDir()
	var mpath, epath = filepath.Join(inputs, "locators.json"), filepath.Join(inputs, "expected.json")
	if err := os.WriteFile(mpath, mraw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(epath, eraw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHERRI_CI04_EXPECTED", epath)
	t.Setenv("CHERRI_CI04_EXPECTED_SHA256", editorSHA(eraw))
	t.Setenv("CHERRI_CI04_MANIFEST", mpath)
	output = filepath.Join(docs, "forbidden-output")
	if _, code := publicationSecurityCommand(publicationCommandArguments(path, digest, output)); code != 1 {
		t.Fatal("focused output entered the independently selected documentation source")
	}
	if _, err := os.Lstat(output); !os.IsNotExist(err) {
		t.Fatal("rejected output was created inside a consumer source")
	}
}

// Compose the existing complete provenance fixture with the existing source,
// archive and sanitizer controls. No producer is stubbed and no provider is
// contacted: the real CI04 verifier consumes these explicitly synthetic inputs.
func TestPublicationSecurityCommandSyntheticSuccess(t *testing.T) {
	publicationCommandEnvironment(t)
	var fixture = finalProvenanceFixtureNew(t)
	var root = fixture.manifest.SourceDirectories["implementation"]
	for _, path := range outputSigningProductionPaths {
		var name = filepath.Join(root, filepath.FromSlash(path))
		if _, err := os.Stat(name); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("synthetic CI04 success fixture: "+path+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	finalProvenanceTestGit(t, root, "add", ".")
	finalProvenanceTestGit(t, root, "commit", "-m", "Synthetic current-source RP43 fixture")
	var source = fixture.expected.Sources["implementation"]
	source.SHA, source.Tree = finalProvenanceTestGit(t, root, "rev-parse", "HEAD"), finalProvenanceTestGit(t, root, "rev-parse", "HEAD^{tree}")
	fixture.expected.Sources["implementation"] = source
	fixture.addWindowsPublication(t)
	fixture.addWorkflowAndArtifacts(t)
	fixture.expected.Ledger, fixture.manifest.Ledger, fixture.manifest.Limitations = nil, nil, nil
	fixture.manifest.ClosureComplete = false
	var inputs = &finalProvenanceInputs{Expected: fixture.expected, Manifest: fixture.manifest, JSON: map[string]map[string]any{}, Bytes: map[string][]byte{}}
	var expected = publicationSecurityExpected{Schema: "cherri-ci04-expected/1", SourceInventories: map[string]string{},
		KnownRawInventory: "synthetic-known-raw", KnownRawCount: 1, ArtifactLists: map[string]string{"build": "artifacts"}}
	for _, role := range []string{"implementation", "compiler", "docs"} {
		expected.SourceInventories[role] = publicationTestInventory(t, inputs, fixture.originals, role)
	}
	ciTestObject(t, inputs, fixture.originals, expected.KnownRawInventory,
		publicationRawInventory{Schema: "cherri-known-raw-digests/1", Files: []finalProvenanceFile{{SHA256: strings.Repeat("a", 64), Bytes: 123}}})
	var report, err = json.Marshal(map[string]any{"source_sha": source.SHA, "source_status_before": "", "source_status_after": "", "all_packages_executed_once": true})
	if err != nil {
		t.Fatal(err)
	}
	var archive, members = ciTestZIP(t, map[string][]byte{"suite-report.json": report}, zip.Deflate)
	fixture.putBytes(t, "implementation-artifact", archive)
	var member = members["suite-report.json"]
	expected.PublicArchives = map[string]map[string]publicationPublicMember{"build-evidence": {
		"suite-report.json": {SHA256: member.SHA256, Bytes: member.Bytes, Mode: member.Mode, Class: "public-metadata"},
	}}
	var metadata = fixture.object(t, "artifacts")
	metadata["total_count"] = 1
	var published = metadata["artifacts"].([]any)[0].(map[string]any)
	published["size_in_bytes"], published["digest"], published["created_at"] = len(archive), "sha256:"+editorSHA(archive), "2020-01-01T00:00:26Z"
	fixture.put(t, "artifacts", metadata)
	var run = fixture.object(t, "run")
	run["run_started_at"], run["updated_at"] = "2020-01-01T00:00:00Z", "2020-01-01T00:00:30Z"
	fixture.put(t, "run", run)
	var checkout = ciCheckoutObservation{Run: "build", JobsFile: "synthetic-build-jobs", JobID: 9002,
		JobName: "Synthetic Linux checks", LogFile: "synthetic-build.log", CheckoutStep: 2, CheckoutName: "Checkout"}
	fixture.put(t, checkout.JobsFile, map[string]any{"total_count": 1, "jobs": []any{map[string]any{
		"id": checkout.JobID, "name": checkout.JobName, "run_id": 9001, "run_attempt": 1, "head_sha": source.SHA,
		"status": "completed", "conclusion": "success", "completed_at": "2020-01-01T00:00:25Z", "steps": []any{
			map[string]any{"number": 2, "name": "Checkout", "status": "completed", "conclusion": "success", "started_at": "2020-01-01T00:00:10Z", "completed_at": "2020-01-01T00:00:15Z"},
			map[string]any{"number": 3, "name": "Full Go Test Suite", "status": "completed", "conclusion": "success", "started_at": "2020-01-01T00:00:15Z", "completed_at": "2020-01-01T00:00:20Z"},
		},
	}}})
	fixture.putBytes(t, checkout.LogFile, []byte("2020-01-01T00:00:14Z [command]/usr/bin/git log -1 --format=%H\n2020-01-01T00:00:14.1Z "+source.SHA+"\n"+publicationTestSanitizerLog(t)))
	expected.Sanitizer = publicationSanitizerObservation{Checkout: checkout,
		SuiteReport: ciMemberReference{Artifact: "build-evidence", Member: "suite-report.json"}, SuiteStep: 3, SuiteStepName: "Full Go Test Suite"}
	expected.Bindings = fixture.expected
	var manifest = publicationSecurityManifest{Schema: "cherri-ci04-locators/1", Bindings: fixture.manifest}
	var mraw, _ = json.Marshal(manifest)
	expected.ManifestSHA256 = editorSHA(mraw)
	var eraw, _ = json.Marshal(expected)
	if err = os.WriteFile(fixture.config.ManifestPath, mraw, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(fixture.config.ExpectedPath, eraw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHERRI_CI04_EXPECTED", fixture.config.ExpectedPath)
	t.Setenv("CHERRI_CI04_EXPECTED_SHA256", editorSHA(eraw))
	t.Setenv("CHERRI_CI04_MANIFEST", fixture.config.ManifestPath)
	var _, rp43 = publicationCommandRP43Records(t, root)
	var path, digest, original = publicationCommandWriteRecords(t, rp43)
	var originals = map[string][]byte{path: original, fixture.config.ExpectedPath: eraw, fixture.config.ManifestPath: mraw}
	for _, artifact := range rp43[1].Artifacts {
		originals[artifact.Path], err = os.ReadFile(artifact.Path)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range fixture.manifest.Files {
		originals[path], err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	var output = repositoryContextTestDirectory(t)
	var handled, code = publicationSecurityCommand(publicationCommandArguments(path, digest, output))
	var result publicationSecurityCommandResult
	var admitted []EvidenceRecord
	for name, value := range map[string]any{"publication-security-context-result.json": &result, "publication-security-context-evidence.json": &admitted} {
		var data, readErr = os.ReadFile(filepath.Join(output, name))
		if readErr != nil || json.Unmarshal(data, value) != nil {
			t.Fatalf("scoped synthetic result unavailable: %v", readErr)
		}
	}
	if !handled || code != 0 || result.Status != "PASSED" || !result.Passed || !result.RP43InputValidated ||
		result.RP43ProducerExecuted || result.Full179Executed || result.ClosureComplete || result.FormalAcceptanceGranted ||
		result.EvidenceRecordCount != 2 || len(admitted) != 2 || result.ImplementationSHA != source.SHA ||
		!reflect.DeepEqual(result.ExecutedLevels, []string{"security", "repository"}) || !reflect.DeepEqual(result.SourceBefore, result.SourceAfter) {
		t.Fatalf("complete synthetic wiring failed or escaped scope: handled=%t code=%d result=%+v records=%+v", handled, code, result, admitted)
	}
	for i, tier := range []string{"security", "repository"} {
		if admitted[i].Tier != tier || !reflect.DeepEqual(admitted[i].Requirements, []string{"CI04"}) ||
			admitted[i].TestID != publicationSecurityTestID || admitted[i].ImplementationSHA != source.SHA || admitted[i].Assertions["closure_complete"] != "false" {
			t.Fatal("reused RP43 or unrelated requirement escaped into CI04-only output")
		}
	}
	if err = validatePublicationSecurityRecord("CI04", admitted[0]); err != nil {
		t.Fatalf("canonical intake rejected the wrapper's synthetic CI04 record: %v", err)
	}
	var retained, readErr = os.ReadFile(filepath.Join(output, "rp43-records.original.json"))
	if readErr != nil || !bytes.Equal(retained, original) {
		t.Fatal("successful wiring changed its retained original record bytes")
	}
	for path, before := range originals {
		var after, readErr = os.ReadFile(path)
		if readErr != nil || !bytes.Equal(after, before) {
			t.Fatal("successful wiring mutated a selected process or publication original")
		}
	}
}
