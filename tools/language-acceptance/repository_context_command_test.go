package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func repositoryContextTestEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range []string{"CHERRI_BASELINE_EXPECTED", "CHERRI_BASELINE_EXPECTED_SHA256", "CHERRI_BASELINE_MANIFEST",
		"CHERRI_TAKEOVER_EXPECTED", "CHERRI_TAKEOVER_EXPECTED_SHA256"} {
		t.Setenv(key, "")
	}
}

func repositoryContextTestDirectory(t *testing.T) string {
	t.Helper()
	var parent, err = filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(parent, "new-observation")
}

func repositoryContextTestChdir(t *testing.T, path string) {
	t.Helper()
	var prior, err = os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(prior); err != nil {
			t.Error(err)
		}
	})
}

func repositoryContextTestRead(t *testing.T, directory string) (repositoryContextResult, []EvidenceRecord) {
	t.Helper()
	var result repositoryContextResult
	var records []EvidenceRecord
	for name, value := range map[string]any{"repository-context-result.json": &result, "repository-context-evidence.json": &records} {
		var data, err = os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(data, value); err != nil {
			t.Fatal(err)
		}
	}
	if result.Schema != repositoryContextSchema || result.Full179Executed || result.ClosureComplete || result.FormalAcceptanceGranted || result.Scope != repositoryContextScope {
		t.Fatalf("scoped command claimed unrelated acceptance: %+v", result)
	}
	if result.EvidenceRecordCount != len(records) {
		t.Fatal("result and retained record inventory differ")
	}
	for _, artifact := range result.Artifacts {
		var data, err = os.ReadFile(artifact.Path)
		if err != nil || artifact.SHA256 != finalProvenanceDigest(data) || !finalProvenanceWithin(directory, artifact.Path) {
			t.Fatalf("artifact identity was not retained: %+v %v", artifact, err)
		}
	}
	for _, name := range []string{"acceptance-report.json", "acceptance-results.json", "acceptance-execution-audit.json", "acceptance-local-evidence.json", "requirements-evidence-map.json"} {
		if _, err := os.Lstat(filepath.Join(directory, name)); !os.IsNotExist(err) {
			t.Fatalf("scoped command wrote an original-179 companion: %s", name)
		}
	}
	return result, records
}

func repositoryContextTestRun(t *testing.T, id, directory string) int {
	t.Helper()
	var handled, code = repositoryContextCommand([]string{"--verify-repository-context", id, "--out-dir", directory})
	if !handled {
		t.Fatal("explicit repository operation fell through to the full runner")
	}
	return code
}

func repositoryContextTestBaselineEnvironment(t *testing.T, fixture *ownedBaselineFixture) {
	t.Helper()
	t.Setenv("CHERRI_BASELINE_EXPECTED", fixture.config.ExpectedPath)
	t.Setenv("CHERRI_BASELINE_EXPECTED_SHA256", fixture.config.ExpectedSHA256)
	t.Setenv("CHERRI_BASELINE_MANIFEST", fixture.config.ManifestPath)
}

func repositoryContextTestClone(t *testing.T, source string) string {
	t.Helper()
	var parent, err = filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var clone = filepath.Join(parent, "executing-source")
	finalProvenanceTestGit(t, parent, "clone", "--no-local", "--no-hardlinks", source, clone)
	finalProvenanceTestGit(t, clone, "remote", "set-url", "origin", "https://github.com/davidpovarsky/cherri.git")
	return clone
}

func TestRepositoryContextExplicitDispatch(t *testing.T) {
	for _, args := range [][]string{nil, {"--out", "normal.json"}, {"--phase", "local"}, {"--verify-final-delivery", "--out", "/tmp/delivery.json"}} {
		if handled, code := repositoryContextCommand(args); handled || code != 0 {
			t.Fatalf("existing operation intercepted: %v", args)
		}
	}
	var output = repositoryContextTestDirectory(t)
	for _, args := range [][]string{
		{"--verify-repository-context"},
		{"--verify-repository-context", "BRG02", "--out-dir", output},
		{"--verify-repository-context", "B01,BRG01", "--out-dir", output},
		{"--verify-repository-context", "B01", "--out-dir", "relative"},
		{"--verify-repository-context=B01", "--out-dir", output},
		{"--verify-repository-contex", "B01", "--out-dir", output},
		{"--out-dir", output},
		{"--verify-repository-context", "B01", "--out-dir", output, "--phase", "final"},
		{"--verify-repository-context", "BRG01", "--out-dir", output, "--verify-final-delivery"},
		{"--out-dir", output, "--verify-repository-context", "B01"},
	} {
		if handled, code := repositoryContextCommand(args); !handled || code != 1 {
			t.Fatalf("malformed explicit operation admitted or fell through: %v", args)
		}
		if _, err := os.Lstat(output); !os.IsNotExist(err) {
			t.Fatal("rejected operation created output")
		}
	}
}

func TestRepositoryContextMissingAndMalformedContext(t *testing.T) {
	repositoryContextTestEnvironment(t)
	var fixture = ownedBaselineFixtureNew(t)
	repositoryContextTestChdir(t, fixture.root)
	for _, id := range []string{"B01", "BRG01"} {
		t.Run(id, func(t *testing.T) {
			var output = repositoryContextTestDirectory(t)
			if code := repositoryContextTestRun(t, id, output); code != 2 {
				t.Fatalf("missing context exited %d", code)
			}
			var result, records = repositoryContextTestRead(t, output)
			if result.Status != "NOT_RUN" || result.Passed || len(result.ExecutedLevels) != 0 || len(records) != 0 || result.ImplementationSHA != fixture.expected.Source.SHA {
				t.Fatalf("missing context granted evidence: %+v", result)
			}
			var key = "CHERRI_BASELINE_EXPECTED"
			if id == "BRG01" {
				key = "CHERRI_TAKEOVER_EXPECTED"
			}
			t.Setenv(key, "relative-context.json")
			output = repositoryContextTestDirectory(t)
			if code := repositoryContextTestRun(t, id, output); code != 1 {
				t.Fatalf("malformed context exited %d", code)
			}
			if _, err := os.Lstat(output); !os.IsNotExist(err) {
				t.Fatal("malformed context created outputs before source isolation was established")
			}
		})
	}
}

func TestRepositoryContextBaselineCanonicalProduction(t *testing.T) {
	repositoryContextTestEnvironment(t)
	var fixture = ownedBaselineFixtureNew(t)
	repositoryContextTestBaselineEnvironment(t, fixture)
	repositoryContextTestChdir(t, fixture.root)
	var output = repositoryContextTestDirectory(t)
	if code := repositoryContextTestRun(t, "B01", output); code != 0 {
		t.Fatalf("canonical baseline exited %d", code)
	}
	var result, records = repositoryContextTestRead(t, output)
	if result.RequirementID != "B01" || result.Status != "PASSED" || !result.Passed || len(records) != 1 || records[0].TestID != baselineTestID ||
		!reflect.DeepEqual(records[0].Requirements, []string{"B01"}) || !reflect.DeepEqual(result.SourceBefore, result.SourceAfter) {
		t.Fatalf("baseline scope or source binding changed: %+v %+v", result, records)
	}
	if err := validateOwnedBaselineRecord("B01", records[0]); err != nil {
		t.Fatalf("canonical validator rejected CLI evidence: %v", err)
	}
	// Keep the authentic failed observation when an original is changed; no
	// previously successful record may be carried into this separate attempt.
	var original = fixture.manifest.Files[fixture.expected.Publication.Streams["03-head-before"].Stdout]
	if err := os.WriteFile(original, []byte("changed original\n"), 0600); err != nil {
		t.Fatal(err)
	}
	output = repositoryContextTestDirectory(t)
	if code := repositoryContextTestRun(t, "B01", output); code != 1 {
		t.Fatalf("altered publication original exited %d", code)
	}
	result, records = repositoryContextTestRead(t, output)
	if result.Status != "FAILED" || result.Passed || len(records) != 0 {
		t.Fatal("altered publication original inherited a prior pass")
	}
	var observations, err = filepath.Glob(filepath.Join(output, "baseline-*", "baseline-observation.json"))
	if err != nil || len(observations) != 1 {
		t.Fatalf("actual failed baseline observation was not retained: %v %v", observations, err)
	}
}

func TestRepositoryContextBaselineRejectsDifferentSameCommitClone(t *testing.T) {
	repositoryContextTestEnvironment(t)
	var fixture = ownedBaselineFixtureNew(t)
	repositoryContextTestBaselineEnvironment(t, fixture)
	var clone = repositoryContextTestClone(t, fixture.root)
	if finalProvenanceTestGit(t, clone, "rev-parse", "HEAD") != fixture.expected.Source.SHA {
		t.Fatal("negative control does not share the exact commit")
	}
	repositoryContextTestChdir(t, clone)
	for _, output := range []string{repositoryContextTestDirectory(t), filepath.Join(fixture.root, "new-context-output")} {
		if code := repositoryContextTestRun(t, "B01", output); code != 1 {
			t.Fatalf("another checkout's context exited %d", code)
		}
		if _, err := os.Lstat(output); !os.IsNotExist(err) {
			t.Fatal("same-commit different checkout gained an output before rejection")
		}
	}
}

func TestRepositoryContextOutputPreservation(t *testing.T) {
	repositoryContextTestEnvironment(t)
	var fixture = ownedBaselineFixtureNew(t)
	repositoryContextTestChdir(t, fixture.root)
	var existing = repositoryContextTestDirectory(t)
	if err := os.Mkdir(existing, 0700); err != nil {
		t.Fatal(err)
	}
	var retained = filepath.Join(existing, "prior-evidence.json")
	var original = []byte("retain this original evidence\n")
	if err := os.WriteFile(retained, original, 0600); err != nil {
		t.Fatal(err)
	}
	var alias = repositoryContextTestDirectory(t)
	if err := os.Symlink(existing, alias); err != nil {
		t.Fatal(err)
	}
	var redirectedParent = repositoryContextTestDirectory(t)
	if err := os.Symlink(filepath.Dir(existing), redirectedParent); err != nil {
		t.Fatal(err)
	}
	for _, output := range []string{existing, retained, alias, filepath.Join(redirectedParent, "new"), filepath.Join(fixture.root, "new-evidence")} {
		if code := repositoryContextTestRun(t, "B01", output); code != 1 {
			t.Fatalf("colliding or source-local output accepted: %s", output)
		}
	}
	if data, err := os.ReadFile(retained); err != nil || string(data) != string(original) {
		t.Fatal("existing evidence was changed")
	}
	if entries, err := os.ReadDir(existing); err != nil || len(entries) != 1 {
		t.Fatal("colliding directory gained an output")
	}
	if status := finalProvenanceTestGit(t, fixture.root, "status", "--porcelain=v1", "--untracked-files=all"); status != "" {
		t.Fatalf("output selection changed source: %s", status)
	}
}

func TestRepositoryContextTakeoverCanonicalProduction(t *testing.T) {
	repositoryContextTestEnvironment(t)
	var fixture = takeoverFixtureNew(t)
	var originalExpected, err = os.ReadFile(fixture.config.ExpectedPath)
	if err != nil {
		t.Fatal(err)
	}
	var clone = repositoryContextTestClone(t, fixture.root)
	t.Setenv("CHERRI_TAKEOVER_EXPECTED", fixture.config.ExpectedPath)
	t.Setenv("CHERRI_TAKEOVER_EXPECTED_SHA256", fixture.config.ExpectedSHA256)
	repositoryContextTestChdir(t, clone)
	var documentationOutput = filepath.Join(filepath.Dir(fixture.root), "documentation", "new-context-output")
	if code := repositoryContextTestRun(t, "BRG01", documentationOutput); code != 1 {
		t.Fatalf("output inside selected documentation checkout exited %d", code)
	}
	if _, err := os.Lstat(documentationOutput); !os.IsNotExist(err) {
		t.Fatal("selected documentation checkout was changed before rejection")
	}
	var output = repositoryContextTestDirectory(t)
	if code := repositoryContextTestRun(t, "BRG01", output); code != 0 {
		t.Fatalf("canonical takeover verifier exited %d", code)
	}
	var result, records = repositoryContextTestRead(t, output)
	if result.RequirementID != "BRG01" || result.Status != "PASSED" || !result.Passed || len(records) != 1 || records[0].TestID != takeoverTestID ||
		!reflect.DeepEqual(records[0].Requirements, []string{"BRG01"}) || !reflect.DeepEqual(result.SourceBefore, result.SourceAfter) {
		t.Fatalf("takeover scope or source binding changed: %+v %+v", result, records)
	}
	if err := validateTakeoverRecordAt("BRG01", records[0], clone); err != nil {
		t.Fatalf("canonical validator rejected CLI evidence: %v", err)
	}
	// A real later source commit cannot inherit the original takeover receipt.
	if err = os.WriteFile(filepath.Join(clone, "later-source.txt"), []byte("later implementation\n"), 0600); err != nil {
		t.Fatal(err)
	}
	finalProvenanceTestGit(t, clone, "add", "later-source.txt")
	finalProvenanceTestGit(t, clone, "commit", "-m", "Separate later source negative control")
	output = repositoryContextTestDirectory(t)
	if code := repositoryContextTestRun(t, "BRG01", output); code != 1 {
		t.Fatalf("later source reused takeover receipt: exit %d", code)
	}
	result, records = repositoryContextTestRead(t, output)
	if result.Status != "FAILED" || result.Passed || len(records) != 0 || result.ImplementationSHA == fixture.implementation {
		t.Fatal("different source inherited takeover credit")
	}
	if data, err := os.ReadFile(fixture.config.ExpectedPath); err != nil || string(data) != string(originalExpected) {
		t.Fatal("CLI changed the independently selected takeover context")
	}
}
