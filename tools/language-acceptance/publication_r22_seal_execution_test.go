package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These are synthetic publication controls. The only commands are temporary
// local Git fixture operations; no Python producer, OpenSSL, network, signer,
// simulator, private archive, plaintext or native workflow is invoked.
type publicationR22TestFixture struct {
	in         *finalProvenanceInputs
	expected   publicationSecurityExpected
	archives   map[string]map[string][]byte
	originals  string
	sourceRoot string
	summary    map[string]any
}

func publicationR22TestFixtureNew(t *testing.T) *publicationR22TestFixture {
	t.Helper()
	in, originals := ciTestInputs(t)
	root := t.TempDir()
	finalProvenanceTestGit(t, root, "init", "--template=", "-b", "fixture")
	for name, pin := range publicationR22ProducerSources {
		body, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil || int64(len(body)) != pin.Bytes || ciIdentityDigest(body) != pin.SHA256 {
			t.Fatalf("complete reviewed public producer source unavailable: %s", name)
		}
		target := filepath.Join(root, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(target, body, 0644); err != nil {
			t.Fatal(err)
		}
	}
	finalProvenanceTestGit(t, root, "add", ".")
	finalProvenanceTestGit(t, root, "commit", "-m", "Synthetic R22 public source authority")
	source := finalProvenanceSource{Repository: "davidpovarsky/cherri",
		SHA:      finalProvenanceTestGit(t, root, "rev-parse", "HEAD"),
		Tree:     finalProvenanceTestGit(t, root, "rev-parse", "HEAD^{tree}"),
		LocalRef: "refs/heads/fixture", PublishedRef: "refs/heads/fixture"}
	in.Expected.Sources["implementation"] = source
	in.Manifest.SourceDirectories["implementation"] = root
	in.Expected.Runs["r22-run"] = finalProvenanceRun{Repository: source.Repository, ID: 46600000001, Attempt: 2,
		WorkflowID: 375700807, WorkflowPath: ".github/workflows/ios27-shortcuts-runtime-poc.yml",
		Event: "workflow_dispatch", SourceSHA: source.SHA, Status: "completed", Conclusion: "failure"}
	in.Expected.Artifacts["r22"] = finalProvenanceArtifact{Run: "r22-run", ID: 15480000001,
		Name: "original-r22-evidence", SourceSHA: source.SHA, Role: "implementation",
		Availability: "github", File: "r22-archive"}
	cipher := append([]byte{0x30}, []byte("SYNTHETIC OPAQUE PUBLIC CUSTODY CONTROL; NOT ENCRYPTED")...)
	f := &publicationR22TestFixture{in: in, originals: originals, sourceRoot: root,
		expected: publicationSecurityExpected{
			PublicArchives:    map[string]map[string]publicationPublicMember{"r22": {}},
			SourceInventories: map[string]string{"implementation": publicationTestInventory(t, in, originals, "implementation")},
			SealedProofs: map[string]publicationSealedProof{"r22": {Protocol: "cherri-original-r22-observation/1",
				Member: "r22-originals.zip.p7m", PublicVerificationSchema: "cherri-original-r22-observation/1",
				PublicVerification: "r22-summary"}}},
		archives: map[string]map[string][]byte{"r22": {"r22-originals.zip.p7m": cipher}},
		summary: map[string]any{
			"schema": "cherri-original-r22-observation/1", "sourceCommitSha": source.SHA, "runId": "46600000001", "runAttempt": 2,
			"status": "PASS", "gateInvocations": 1, "nativeScriptInvocations": 1, "originalGateStatus": "PASS",
			"sourceUnchanged": true, "privateOriginalsEncrypted": true,
			"encryption": map[string]any{
				"archive":    map[string]any{"bytes": 1024, "sha256": strings.Repeat("a", 64)},
				"ciphertext": map[string]any{"bytes": len(cipher), "sha256": ciIdentityDigest(cipher)},
				"members":    7},
			"gateResultSHA256": strings.Repeat("b", 64), "elapsedSeconds": 12.5,
			"otherGatesAccepted": false, "final179Acceptance": false, "errorCategories": []string{}}}
	f.publish(t)
	return f
}

func (f *publicationR22TestFixture) publish(t *testing.T) {
	t.Helper()
	raw, err := json.Marshal(f.summary)
	if err != nil {
		t.Fatal(err)
	}
	ciTestPut(t, f.in, f.originals, "r22-summary", raw)
	f.archives["r22"]["summary.json"] = raw
	f.expected.PublicArchives["r22"] = map[string]publicationPublicMember{}
	for name, body := range f.archives["r22"] {
		class := "public-metadata"
		if name == "r22-originals.zip.p7m" {
			class = "sealed-private-ciphertext"
		}
		f.expected.PublicArchives["r22"][name] = publicationPublicMember{
			SHA256: ciIdentityDigest(body), Bytes: int64(len(body)), Mode: 0644, Class: class}
	}
	archive, _ := ciTestZIP(t, f.archives["r22"], zip.Deflate)
	ciTestPut(t, f.in, f.originals, "r22-archive", archive)
}

func (f *publicationR22TestFixture) check() error {
	return publicationValidateSealed(context.Background(), f.in, f.expected, f.archives)
}

func publicationR22TestReject(t *testing.T, f *publicationR22TestFixture, code string) {
	t.Helper()
	err := f.check()
	if err == nil || (code != "" && err.Error() != code) {
		t.Fatalf("expected %q, got %v", code, err)
	}
}

func TestPublicationSecurityR22OriginalSummary(t *testing.T) {
	for _, state := range []string{"PASS", "before-gate", "platform", "signing", "permission", "native-failure", "after-native-pass", "interrupted-native"} {
		t.Run("retained-"+state, func(t *testing.T) {
			f := publicationR22TestFixtureNew(t)
			if state == "PASS" {
				cipher := make([]byte, 9*1024*1024+64*1024)
				cipher[0] = 0x30
				f.archives["r22"]["r22-originals.zip.p7m"] = cipher
				seal := f.summary["encryption"].(map[string]any)
				seal["archive"].(map[string]any)["bytes"] = 9 * 1024 * 1024
				seal["ciphertext"] = map[string]any{"bytes": len(cipher), "sha256": ciIdentityDigest(cipher)}
				seal["members"] = 64
				f.summary["elapsedSeconds"] = 3899.999
			}
			if state != "PASS" {
				f.summary["status"] = "FAILED"
				f.summary["errorCategories"] = []string{"ValueError"}
			}
			switch state {
			case "before-gate":
				f.summary["gateInvocations"], f.summary["nativeScriptInvocations"] = 0, 0
				f.summary["originalGateStatus"], f.summary["gateResultSHA256"] = nil, nil
				f.summary["sourceUnchanged"] = false
			case "platform":
				f.summary["originalGateStatus"], f.summary["nativeScriptInvocations"] = "BLOCKED_PLATFORM", 0
			case "signing":
				f.summary["originalGateStatus"] = "BLOCKED_SIGNING"
			case "permission":
				f.summary["originalGateStatus"] = "BLOCKED_PERMISSION"
			case "native-failure":
				f.summary["originalGateStatus"] = "FAIL"
			case "after-native-pass":
				f.summary["sourceUnchanged"] = false
			case "interrupted-native":
				f.summary["originalGateStatus"], f.summary["gateResultSHA256"] = nil, nil
				f.summary["errorCategories"] = []string{"OwnerInterrupted"}
			}
			f.publish(t)
			if err := f.check(); err != nil {
				t.Fatal(err)
			}
			if f.summary["status"] == "FAILED" && f.in.Expected.Runs["r22-run"].Conclusion != "failure" {
				t.Fatal("failed original was relabeled")
			}
			if f.summary["otherGatesAccepted"] != false || f.summary["final179Acceptance"] != false {
				t.Fatal("publication join acquired acceptance")
			}
		})
	}
	controls := []struct {
		name   string
		code   string
		change func(map[string]any)
	}{
		{"missing-field", "CI04_R22_SUMMARY_SCHEMA", func(s map[string]any) { delete(s, "sourceUnchanged") }},
		{"invented-validator-pass", "CI04_R22_SUMMARY_SCHEMA", func(s map[string]any) { s["validationStatus"] = "PASS" }},
		{"wrong-schema", "CI04_R22_SUMMARY_CONTEXT", func(s map[string]any) { s["schema"] = "cherri-original-r22-observation/2" }},
		{"different-source", "CI04_R22_SUMMARY_CONTEXT", func(s map[string]any) { s["sourceCommitSha"] = strings.Repeat("c", 40) }},
		{"wrong-run", "CI04_R22_SUMMARY_CONTEXT", func(s map[string]any) { s["runId"] = "46600000002" }},
		{"numeric-run-id", "CI04_R22_SUMMARY_CONTEXT", func(s map[string]any) { s["runId"] = 46600000001 }},
		{"string-attempt", "CI04_R22_SUMMARY_CONTEXT", func(s map[string]any) { s["runAttempt"] = "2" }},
		{"wrong-attempt", "CI04_R22_SUMMARY_CONTEXT", func(s map[string]any) { s["runAttempt"] = 1 }},
		{"other-gates", "CI04_R22_PUBLIC_SCOPE", func(s map[string]any) { s["otherGatesAccepted"] = true }},
		{"final-acceptance", "CI04_R22_PUBLIC_SCOPE", func(s map[string]any) { s["final179Acceptance"] = true }},
		{"unsealed", "CI04_R22_PUBLIC_SCOPE", func(s map[string]any) { s["privateOriginalsEncrypted"] = false }},
		{"elapsed-whole-deadline", "CI04_R22_OWNER_TIME", func(s map[string]any) { s["elapsedSeconds"] = 3900 }},
		{"elapsed-boolean", "CI04_R22_OWNER_TIME", func(s map[string]any) { s["elapsedSeconds"] = true }},
		{"elapsed-negative", "CI04_R22_OWNER_TIME", func(s map[string]any) { s["elapsedSeconds"] = -0.01 }},
		{"duplicate-gate", "CI04_R22_OBSERVATION_SHAPE", func(s map[string]any) { s["gateInvocations"] = 2 }},
		{"duplicate-native", "CI04_R22_OBSERVATION_SHAPE", func(s map[string]any) { s["nativeScriptInvocations"] = 2 }},
		{"boolean-native", "CI04_R22_OBSERVATION_SHAPE", func(s map[string]any) { s["nativeScriptInvocations"] = true }},
		{"claimed-source-change-pass", "CI04_R22_PASS_GUARDS", func(s map[string]any) { s["sourceUnchanged"] = false }},
		{"string-source-flag", "CI04_R22_OBSERVATION_SHAPE", func(s map[string]any) { s["sourceUnchanged"] = "true" }},
		{"pass-with-errors", "CI04_R22_PASS_GUARDS", func(s map[string]any) { s["errorCategories"] = []string{"ValueError"} }},
		{"failed-without-errors", "CI04_R22_FAILURE_GUARDS", func(s map[string]any) { s["status"] = "FAILED" }},
		{"private-error-text", "CI04_R22_ERROR_CATEGORY", func(s map[string]any) { s["errorCategories"] = []string{"/private/original.txt"} }},
		{"unsupported-status", "CI04_R22_OBSERVER_STATUS", func(s map[string]any) { s["status"] = "PASSED" }},
		{"unsupported-gate-status", "CI04_R22_GATE_STATUS", func(s map[string]any) { s["originalGateStatus"] = "BLOCKED_DEVICE" }},
		{"pass-without-native", "CI04_R22_GATE_NATIVE_COUNT", func(s map[string]any) { s["nativeScriptInvocations"] = 0 }},
		{"gate-result-missing", "CI04_R22_GATE_RESULT", func(s map[string]any) { s["gateResultSHA256"] = nil }},
		{"orphan-gate-hash", "CI04_R22_GATE_RESULT", func(s map[string]any) { s["originalGateStatus"] = nil }},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			f := publicationR22TestFixtureNew(t)
			control.change(f.summary)
			f.publish(t)
			publicationR22TestReject(t, f, control.code)
		})
	}
}

func TestPublicationSecurityR22CiphertextCustody(t *testing.T) {
	controls := []struct {
		name   string
		code   string
		change func(*testing.T, *publicationR22TestFixture)
	}{
		{"extra-public-plaintext", "CI04_R22_PUBLIC_MEMBERS", func(t *testing.T, f *publicationR22TestFixture) {
			f.archives["r22"]["private-original.txt"] = []byte("synthetic")
			f.publish(t)
		}},
		{"missing-public-summary", "CI04_R22_PUBLIC_MEMBERS", func(t *testing.T, f *publicationR22TestFixture) { delete(f.archives["r22"], "summary.json") }},
		{"missing-ciphertext", "CI04_R22_PUBLIC_MEMBERS", func(t *testing.T, f *publicationR22TestFixture) { delete(f.archives["r22"], "r22-originals.zip.p7m") }},
		{"wrong-summary-class", "CI04_R22_PUBLIC_MEMBERS", func(t *testing.T, f *publicationR22TestFixture) {
			p := f.expected.PublicArchives["r22"]["summary.json"]
			p.Class = "sanitized-public-report"
			f.expected.PublicArchives["r22"]["summary.json"] = p
		}},
		{"changed-summary-inventory", "CI04_R22_PUBLIC_MEMBERS", func(t *testing.T, f *publicationR22TestFixture) {
			p := f.expected.PublicArchives["r22"]["summary.json"]
			p.SHA256 = strings.Repeat("f", 64)
			f.expected.PublicArchives["r22"]["summary.json"] = p
		}},
		{"alias-other-bytes", "CI04_R22_ORIGINAL_SUMMARY_JOIN", func(t *testing.T, f *publicationR22TestFixture) {
			raw := append(append([]byte{}, f.archives["r22"]["summary.json"]...), '\n')
			ciTestPut(t, f.in, f.originals, "r22-summary", raw)
		}},
		{"stale-selected-original", "CI_ORIGINAL_BYTES_CHANGED", func(t *testing.T, f *publicationR22TestFixture) {
			path := f.in.Manifest.Files["r22-summary"]
			raw := append([]byte{}, f.archives["r22"]["summary.json"]...)
			raw[0] = '['
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
		}},
		{"changed-ciphertext", "CI04_R22_SEALED_METADATA", func(t *testing.T, f *publicationR22TestFixture) {
			f.archives["r22"]["r22-originals.zip.p7m"][2] ^= 1
			f.publish(t)
		}},
		{"wrong-der-tag", "CI04_R22_SEALED_METADATA", func(t *testing.T, f *publicationR22TestFixture) {
			f.archives["r22"]["r22-originals.zip.p7m"][0] = 0x31
			seal := f.summary["encryption"].(map[string]any)
			seal["ciphertext"].(map[string]any)["sha256"] = ciIdentityDigest(f.archives["r22"]["r22-originals.zip.p7m"])
			f.publish(t)
		}},
		{"empty-ciphertext", "CI04_R22_SEALED_METADATA", func(t *testing.T, f *publicationR22TestFixture) {
			f.archives["r22"]["r22-originals.zip.p7m"] = []byte{}
			seal := f.summary["encryption"].(map[string]any)
			seal["ciphertext"] = map[string]any{"bytes": 0, "sha256": ciIdentityDigest(nil)}
			f.publish(t)
		}},
		{"cipher-over-original-cap", "CI04_R22_SEALED_METADATA", func(t *testing.T, f *publicationR22TestFixture) {
			cipher := make([]byte, 9*1024*1024+64*1024+1)
			cipher[0] = 0x30
			f.archives["r22"]["r22-originals.zip.p7m"] = cipher
			f.summary["encryption"].(map[string]any)["ciphertext"] = map[string]any{"bytes": len(cipher), "sha256": ciIdentityDigest(cipher)}
			f.publish(t)
		}},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			f := publicationR22TestFixtureNew(t)
			control.change(t, f)
			publicationR22TestReject(t, f, control.code)
		})
	}
	for _, control := range []struct {
		name, part, field string
		value             any
	}{
		{"missing-encryption", "", "", nil},
		{"invented-encryption-receipt", "", "process", "not-an-original"},
		{"archive-zero", "archive", "bytes", 0},
		{"archive-over-nine-mib", "archive", "bytes", 9*1024*1024 + 1},
		{"archive-hash", "archive", "sha256", "bad"},
		{"archive-unknown-key", "archive", "path", "/private/archive.zip"},
		{"cipher-wrong-size", "ciphertext", "bytes", 1},
		{"cipher-wrong-digest", "ciphertext", "sha256", strings.Repeat("e", 64)},
		{"cipher-unknown-key", "ciphertext", "recipient", "invented-public-field"},
		{"zero-private-members", "", "members", 0},
		{"too-many-private-members", "", "members", 65},
		{"boolean-private-members", "", "members", true},
	} {
		t.Run(control.name, func(t *testing.T) {
			f := publicationR22TestFixtureNew(t)
			seal := f.summary["encryption"].(map[string]any)
			if control.field == "" {
				f.summary["encryption"] = control.value
			} else if control.part == "" {
				seal[control.field] = control.value
			} else {
				seal[control.part].(map[string]any)[control.field] = control.value
			}
			f.publish(t)
			publicationR22TestReject(t, f, "CI04_R22_SEALED_METADATA")
		})
	}
}

func TestPublicationSecurityR22ProviderAndSource(t *testing.T) {
	for _, control := range []struct {
		name   string
		code   string
		change func(*testing.T, *publicationR22TestFixture)
	}{
		{"historical-run", "CI04_HISTORICAL_SEAL_PROOF", func(t *testing.T, f *publicationR22TestFixture) {
			r := f.in.Expected.Runs["r22-run"]
			r.Historical = true
			f.in.Expected.Runs["r22-run"] = r
		}},
		{"foreign-workflow", "CI04_R22_PUBLICATION_IDENTITY", func(t *testing.T, f *publicationR22TestFixture) {
			r := f.in.Expected.Runs["r22-run"]
			r.WorkflowPath = ".github/workflows/ios-build.yml"
			f.in.Expected.Runs["r22-run"] = r
		}},
		{"foreign-repository", "CI04_R22_PUBLICATION_IDENTITY", func(t *testing.T, f *publicationR22TestFixture) {
			r := f.in.Expected.Runs["r22-run"]
			r.Repository = "synthetic/other"
			f.in.Expected.Runs["r22-run"] = r
		}},
		{"unfinished-run", "CI04_R22_PUBLICATION_IDENTITY", func(t *testing.T, f *publicationR22TestFixture) {
			r := f.in.Expected.Runs["r22-run"]
			r.Status = "in_progress"
			f.in.Expected.Runs["r22-run"] = r
		}},
		{"foreign-artifact-name", "CI04_R22_PUBLICATION_IDENTITY", func(t *testing.T, f *publicationR22TestFixture) {
			a := f.in.Expected.Artifacts["r22"]
			a.Name = "different"
			f.in.Expected.Artifacts["r22"] = a
		}},
		{"wrong-artifact-source", "CI04_R22_PUBLICATION_IDENTITY", func(t *testing.T, f *publicationR22TestFixture) {
			a := f.in.Expected.Artifacts["r22"]
			a.SourceSHA = strings.Repeat("e", 40)
			f.in.Expected.Artifacts["r22"] = a
		}},
		{"missing-proof", "CI04_MANDATORY_PUBLIC_SEAL_VALIDATION_UNAVAILABLE", func(t *testing.T, f *publicationR22TestFixture) { delete(f.expected.SealedProofs, "r22") }},
		{"wrong-proof-schema", "CI04_R22_PROOF_SHAPE", func(t *testing.T, f *publicationR22TestFixture) {
			p := f.expected.SealedProofs["r22"]
			p.PublicVerificationSchema = "synthetic-verifier/1"
			f.expected.SealedProofs["r22"] = p
		}},
		{"invented-private-envelope", "CI04_R22_PROOF_SHAPE", func(t *testing.T, f *publicationR22TestFixture) {
			p := f.expected.SealedProofs["r22"]
			p.EnvelopeBinding = "fabricated-intake"
			f.expected.SealedProofs["r22"] = p
		}},
		{"missing-approved-source", "CI04_R22_APPROVED_SOURCE_UNAVAILABLE", func(t *testing.T, f *publicationR22TestFixture) {
			delete(f.expected.SourceInventories, "implementation")
		}},
	} {
		t.Run(control.name, func(t *testing.T) {
			f := publicationR22TestFixtureNew(t)
			control.change(t, f)
			publicationR22TestReject(t, f, control.code)
		})
	}
	for _, field := range []string{"source", "missing", "sha256", "bytes", "mode", "blob"} {
		t.Run("source-authority-"+field, func(t *testing.T) {
			f := publicationR22TestFixtureNew(t)
			id := f.expected.SourceInventories["implementation"]
			var approved publicationSourceInventory
			if err := json.Unmarshal(f.in.Bytes[id], &approved); err != nil {
				t.Fatal(err)
			}
			const path = "tools/shortcuts-simulator-qa/project_prerequisite_observation.py"
			pin := approved.Files[path]
			code := "CI04_R22_PRODUCER_SOURCE"
			switch field {
			case "source":
				approved.SourceSHA = strings.Repeat("d", 40)
				code = "CI04_R22_APPROVED_SOURCE_IDENTITY"
			case "missing":
				delete(approved.Files, path)
			case "sha256":
				pin.SHA256 = strings.Repeat("d", 64)
				approved.Files[path] = pin
			case "bytes":
				pin.Bytes++
				approved.Files[path] = pin
			case "mode":
				pin.GitMode = "120000"
				approved.Files[path] = pin
			case "blob":
				pin.GitBlob = strings.Repeat("d", 40)
				approved.Files[path] = pin
				code = "CI04_PUBLIC_VALIDATOR_GIT_RECORD"
			}
			ciTestObject(t, f.in, f.originals, id, approved)
			publicationR22TestReject(t, f, code)
		})
	}
	t.Run("new-commit-cannot-relabel-changed-encryption-producer", func(t *testing.T) {
		f := publicationR22TestFixtureNew(t)
		path := filepath.Join(f.sourceRoot, "tools", "shortcuts-simulator-qa", "project_prerequisite_observation.py")
		if err := os.WriteFile(path, []byte("# synthetic changed producer; never executed\n"), 0644); err != nil {
			t.Fatal(err)
		}
		finalProvenanceTestGit(t, f.sourceRoot, "add", ".")
		finalProvenanceTestGit(t, f.sourceRoot, "commit", "-m", "Synthetic changed encryption producer")
		source := f.in.Expected.Sources["implementation"]
		source.SHA = finalProvenanceTestGit(t, f.sourceRoot, "rev-parse", "HEAD")
		source.Tree = finalProvenanceTestGit(t, f.sourceRoot, "rev-parse", "HEAD^{tree}")
		f.in.Expected.Sources["implementation"] = source
		r := f.in.Expected.Runs["r22-run"]
		r.SourceSHA = source.SHA
		f.in.Expected.Runs["r22-run"] = r
		a := f.in.Expected.Artifacts["r22"]
		a.SourceSHA = source.SHA
		f.in.Expected.Artifacts["r22"] = a
		f.summary["sourceCommitSha"] = source.SHA
		f.expected.SourceInventories["implementation"] = publicationTestInventory(t, f.in, f.originals, "implementation")
		f.publish(t)
		publicationR22TestReject(t, f, "CI04_R22_PRODUCER_SOURCE")
	})
	t.Run("unavailable-authority-stays-pending", func(t *testing.T) {
		f := publicationR22TestFixtureNew(t)
		delete(f.expected.SourceInventories, "implementation")
		var pending finalProvenancePending
		if err := f.check(); !errors.As(err, &pending) {
			t.Fatalf("missing original became a publication proof: %v", err)
		}
	})
}

func TestPublicationSecurityR22CurrentIntegratedHelper(t *testing.T) {
	const helper = "tools/shortcuts-simulator-qa/qa_terminal_receipts.py"
	const currentSHA = "fbeaf493fef04f8d1b31784a83dbc8ae67c82a96d5cbf447f0d753b2878aba67"
	const historicalSHA = "f6cb752dcdb158d9384156075b3e6c1a71f76e1893ee1100dc23f78ee809b99a"
	t.Run("actual-integrated-terminal-helper", func(t *testing.T) {
		f := publicationR22TestFixtureNew(t)
		pin := publicationR22ProducerSources[helper]
		body, err := os.ReadFile(filepath.Join(f.sourceRoot, filepath.FromSlash(helper)))
		if err != nil || len(body) != 41987 || ciIdentityDigest(body) != currentSHA ||
			pin.Bytes != 41987 || pin.SHA256 != currentSHA {
			t.Fatalf("actual integrated terminal source unavailable: %v", err)
		}
		if err := f.check(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("historical-G-helper-rejected-after-complete-source-rebind", func(t *testing.T) {
		f := publicationR22TestFixtureNew(t)
		path := filepath.Join(f.sourceRoot, filepath.FromSlash(helper))
		body, err := os.ReadFile(path)
		if err != nil || len(body) != 41987 || ciIdentityDigest(body) != currentSHA {
			t.Fatalf("actual integrated terminal source unavailable: %v", err)
		}
		// Reverse only the two independently observed a47 inventory additions.
		// The resulting complete bytes must be the genuine historical G helper.
		original := string(body)
		for _, line := range []string{
			"    \"tools/shortcuts-simulator-qa/test_tagged_carrier_typed_map_graph.py\",\n",
			"    \"tools/shortcuts-simulator-qa/fixtures/qa-tagged-value-carrier-v2.typed-map.enrollment.json\",\n",
		} {
			if strings.Count(original, line) != 1 {
				t.Fatal("reviewed inventory delta is not unique")
			}
			original = strings.Replace(original, line, "", 1)
		}
		if len(original) != 41814 || ciIdentityDigest([]byte(original)) != historicalSHA {
			t.Fatal("inverse is not the exact historical G helper")
		}
		if err = os.WriteFile(path, []byte(original), 0644); err != nil {
			t.Fatal(err)
		}
		finalProvenanceTestGit(t, f.sourceRoot, "add", ".")
		finalProvenanceTestGit(t, f.sourceRoot, "commit", "-m", "Synthetic exact historical terminal-helper rebind")
		source := f.in.Expected.Sources["implementation"]
		source.SHA = finalProvenanceTestGit(t, f.sourceRoot, "rev-parse", "HEAD")
		source.Tree = finalProvenanceTestGit(t, f.sourceRoot, "rev-parse", "HEAD^{tree}")
		f.in.Expected.Sources["implementation"] = source
		run := f.in.Expected.Runs["r22-run"]
		run.SourceSHA = source.SHA
		f.in.Expected.Runs["r22-run"] = run
		artifact := f.in.Expected.Artifacts["r22"]
		artifact.SourceSHA = source.SHA
		f.in.Expected.Artifacts["r22"] = artifact
		f.summary["sourceCommitSha"] = source.SHA
		f.expected.SourceInventories["implementation"] = publicationTestInventory(t, f.in, f.originals, "implementation")
		f.publish(t)
		publicationR22TestReject(t, f, "CI04_R22_PRODUCER_SOURCE")
	})
}
