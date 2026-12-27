package main

// These controls use explicitly synthetic workflow/API/report originals. The
// existing canonical fixture supplies fake Go streams; no workflow, Go suite,
// signer or acceptance producer is executed while constructing the fixture.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

type publicationCurrentFixture struct {
	in        *finalProvenanceInputs
	expected  publicationSecurityExpected
	archives  map[string]map[string][]byte
	originals string
}

func publicationCurrentTestFixture(t *testing.T) *publicationCurrentFixture {
	t.Helper()
	in, originals := ciTestInputs(t)
	repo, err := filepath.Abs(resolveRepoRoot())
	if err != nil {
		t.Fatal(err)
	}
	source := finalProvenanceTestGit(t, repo, "rev-parse", "HEAD")
	in.Expected.Sources["implementation"] = finalProvenanceSource{Repository: "davidpovarsky/cherri", SHA: source}
	in.Manifest.SourceDirectories["implementation"] = repo
	in.Expected.Runs["build"] = finalProvenanceRun{Original: "run", Repository: "davidpovarsky/cherri", ID: 123456, Attempt: 1, SourceSHA: source, WorkflowPath: ".github/workflows/build-test.yml", Status: "completed", Conclusion: "success"}
	ciTestObject(t, in, originals, "run", map[string]any{"run_started_at": "2020-01-01T00:00:00Z", "updated_at": "2020-01-01T00:01:00Z"})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	fixtureRoot := t.TempDir()
	command := exec.CommandContext(ctx, "python3", "-I", "-B", filepath.Join(repo, "tools/p10r15/test_verify_publication_suite.py"), "--write-synthetic-fixture", fixtureRoot, source, "123456", "1")
	command.WaitDelay = 2 * time.Second
	if raw, err := command.CombinedOutput(); err != nil {
		t.Fatalf("synthetic canonical fixture: %v: %s", err, raw)
	}
	selected := &publicationCurrentSuiteObservation{Schema: publicationCurrentSuiteSchema, Reports: map[string]publicationCurrentReportObservation{}}
	f := &publicationCurrentFixture{in: in, expected: publicationSecurityExpected{Sanitizer: publicationSanitizerObservation{CurrentSuite: selected}}, archives: map[string]map[string][]byte{}, originals: originals}
	var jobs []any
	for i, name := range ciIdentityBuildSuiteArtifacts[:11] {
		job, step, at := "build-test-linux", publicationOrdinaryStep, "20"
		member, directory := "cherri-full-go-suite.json", filepath.Join(fixtureRoot, "reports", name)
		if i == 1 {
			job = "build-test-macos"
		}
		if i >= 2 && i < 10 {
			runner := "ubuntu-latest"
			if i >= 6 {
				runner = "macos-15-intel"
			}
			job, step = fmt.Sprintf("Acceptance (%s, shard %d)", runner, (i-2)%4), publicationShardStep
		}
		if i == 10 {
			job, step, at = "Complete Go suite coverage", publicationAggregateStep, "40"
			member, directory = "cherri-full-go-suite-aggregate.json", fixtureRoot
		}
		artifactID, metadata := fmt.Sprintf("artifact-%d", i), fmt.Sprintf("metadata-%d", i)
		in.Expected.Artifacts[artifactID] = finalProvenanceArtifact{Name: name, Role: "implementation", SourceSHA: source, Availability: "github", Run: "build", ID: int64(500 + i), Metadata: metadata}
		ciTestObject(t, in, originals, metadata, map[string]any{"id": 500 + i, "created_at": "2020-01-01T00:00:55Z"})
		members := map[string][]byte{}
		entries, err := os.ReadDir(directory)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if i == 10 && entry.Name() != member {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(directory, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			members[entry.Name()] = raw
		}
		f.archives[artifactID] = members
		logID := fmt.Sprintf("log-%d", i)
		witness := publicationCurrentReportObservation{Report: ciMemberReference{Artifact: artifactID, Member: member}, Checkout: ciCheckoutObservation{Run: "build", JobsFile: "jobs", JobID: int64(100 + i), JobName: job, LogFile: logID, CheckoutStep: 1, CheckoutName: "Checkout"}, Step: 2, StepName: step}
		start, end := "10", "30"
		if i == 10 {
			start, end = "35", "50"
		}
		jobs = append(jobs, map[string]any{"id": 100 + i, "name": job, "run_id": 123456, "run_attempt": 1, "head_sha": source, "status": "completed", "conclusion": "success", "completed_at": "2020-01-01T00:00:55Z", "steps": []any{
			map[string]any{"number": 1, "name": "Checkout", "status": "completed", "conclusion": "success", "started_at": "2020-01-01T00:00:00Z", "completed_at": "2020-01-01T00:00:05Z"},
			map[string]any{"number": 2, "name": step, "status": "completed", "conclusion": "success", "started_at": "2020-01-01T00:00:" + start + "Z", "completed_at": "2020-01-01T00:00:" + end + "Z"},
		}})
		log := "2020-01-01T00:00:02Z [command]/usr/bin/git log -1 --format=%H\n2020-01-01T00:00:02.1Z " + source + "\n"
		if i < 10 {
			report, err := decodeNativeEncodingObject(members[member])
			if err != nil {
				t.Fatal(err)
			}
			invocation := finalProvenanceArray(report, "invocations")[0].(map[string]any)
			plan := map[string]any{}
			for _, key := range []string{"role", "packages", "timeout", "argv", "shard_index", "shard_count", "parents", "inventory_sha256"} {
				if value, exists := invocation[key]; exists {
					plan[key] = value
				}
			}
			raw, err := json.Marshal(plan)
			if err != nil {
				t.Fatal(err)
			}
			log += "2020-01-01T00:00:" + at + "Z GO_SUITE_EXECUTE " + string(raw) + "\n"
			selected.Reports[name] = witness
		} else {
			selected.Aggregate = witness
		}
		ciTestPut(t, in, originals, logID, []byte(log))
		if i == 0 {
			f.expected.Sanitizer.Checkout, f.expected.Sanitizer.SuiteReport = witness.Checkout, witness.Report
			f.expected.Sanitizer.SuiteStep, f.expected.Sanitizer.SuiteStepName = witness.Step, witness.StepName
		}
	}
	ciTestObject(t, in, originals, "jobs", map[string]any{"total_count": len(jobs), "jobs": jobs})
	return f
}

func (f *publicationCurrentFixture) validate() error {
	return publicationValidateSelectedSanitizer(context.Background(), f.in, f.expected, f.archives)
}

func (f *publicationCurrentFixture) changeReport(t *testing.T, index int, mutate func(map[string]any)) {
	t.Helper()
	id := "artifact-" + strconv.Itoa(index)
	name := "cherri-full-go-suite.json"
	if index == 10 {
		name = "cherri-full-go-suite-aggregate.json"
	}
	row, err := decodeNativeEncodingObject(f.archives[id][name])
	if err != nil {
		t.Fatal(err)
	}
	mutate(row)
	f.archives[id][name], err = json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
}

func (f *publicationCurrentFixture) changeOriginal(t *testing.T, id string, mutate func(map[string]any)) {
	t.Helper()
	row, err := decodeNativeEncodingObject(f.in.Bytes[id])
	if err != nil {
		t.Fatal(err)
	}
	mutate(row)
	ciTestObject(t, f.in, f.originals, id, row)
}

func TestPublicationCurrentSuiteSyntheticSuccess(t *testing.T) {
	f := publicationCurrentTestFixture(t)
	before, err := json.Marshal(f.archives)
	if err != nil {
		t.Fatal(err)
	}
	pins := map[string]string{}
	for id, path := range f.in.Manifest.Files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		pins[id] = ciIdentityDigest(raw)
	}
	if err := f.validate(); err != nil {
		t.Fatalf("complete synthetic ten-report originals rejected: %v", err)
	}
	after, err := json.Marshal(f.archives)
	if err != nil || string(before) != string(after) {
		t.Fatal("selected original member bytes changed")
	}
	for id, path := range f.in.Manifest.Files {
		raw, err := os.ReadFile(path)
		if err != nil || ciIdentityDigest(raw) != pins[id] {
			t.Fatal("original API/job bytes changed")
		}
	}
	if strings.Contains(string(f.in.Bytes["log-0"]), "--- PASS:") {
		t.Fatal("fixture incorrectly puts redirected sanitizer events into job log")
	}
	if f.expected.Sanitizer.CurrentSuite == nil {
		t.Fatal("current route was not exercised")
	}
}

func TestPublicationCurrentSuiteIdentityAndOriginals(t *testing.T) {
	controls := []struct {
		name, want string
		change     func(*testing.T, *publicationCurrentFixture)
	}{
		{"missing shard", "EXACT_INVENTORY", func(t *testing.T, f *publicationCurrentFixture) {
			delete(f.expected.Sanitizer.CurrentSuite.Reports, ciIdentityBuildSuiteArtifacts[2])
		}},
		{"unknown current schema does not fall back", "EXACT_INVENTORY", func(t *testing.T, f *publicationCurrentFixture) {
			f.expected.Sanitizer.CurrentSuite.Schema = "unsupported"
		}},
		{"duplicate original role", "DUPLICATE_OR_MISSING_MEMBER", func(t *testing.T, f *publicationCurrentFixture) {
			f.expected.Sanitizer.CurrentSuite.Reports[ciIdentityBuildSuiteArtifacts[3]] = f.expected.Sanitizer.CurrentSuite.Reports[ciIdentityBuildSuiteArtifacts[2]]
		}},
		{"stale workflow source", "CURRENT_WORKFLOW", func(t *testing.T, f *publicationCurrentFixture) {
			row := f.in.Expected.Runs["build"]
			row.SourceSHA = strings.Repeat("b", 40)
			f.in.Expected.Runs["build"] = row
		}},
		{"workflow missing Inspector inputs", "WORKFLOW_PROTOCOL", func(t *testing.T, f *publicationCurrentFixture) {
			source := f.in.Expected.Sources["implementation"]
			source.SHA = finalProvenanceTestGit(t, f.in.Manifest.SourceDirectories["implementation"], "rev-parse", "52410e5b^")
			f.in.Expected.Sources["implementation"] = source
			run := f.in.Expected.Runs["build"]
			run.SourceSHA = source.SHA
			f.in.Expected.Runs["build"] = run
		}},
		{"ambiguous selected sanitizer", "SANITIZER_JOIN", func(t *testing.T, f *publicationCurrentFixture) { f.expected.Sanitizer.SuiteStep = 99 }},
		{"wrong original job attempt", "CI_JOB_SOURCE_OR_ATTEMPT", func(t *testing.T, f *publicationCurrentFixture) {
			f.changeOriginal(t, "jobs", func(row map[string]any) { finalProvenanceArray(row, "jobs")[0].(map[string]any)["run_attempt"] = 2 })
		}},
		{"failed original suite step", "STEP_DID_NOT_SUCCEED", func(t *testing.T, f *publicationCurrentFixture) {
			f.changeOriginal(t, "jobs", func(row map[string]any) {
				job := finalProvenanceArray(row, "jobs")[0].(map[string]any)
				finalProvenanceArray(job, "steps")[1].(map[string]any)["conclusion"] = "failure"
			})
		}},
		{"report outside original step", "REPORT_STEP_TIME", func(t *testing.T, f *publicationCurrentFixture) {
			f.changeReport(t, 0, func(row map[string]any) { row["observed_utc"] = "2020-01-01T00:00:31Z" })
		}},
		{"stale report source", "CANONICAL_REVALIDATION", func(t *testing.T, f *publicationCurrentFixture) {
			f.changeReport(t, 1, func(row map[string]any) { row["source_sha"] = strings.Repeat("b", 40) })
		}},
		{"artifact from earlier attempt", "CI_ARTIFACT_FROM_ANOTHER_ATTEMPT", func(t *testing.T, f *publicationCurrentFixture) {
			f.changeOriginal(t, "metadata-1", func(row map[string]any) { row["created_at"] = "2019-12-31T23:59:59Z" })
		}},
		{"missing original command", "COMMAND_MISSING_OR_DUPLICATE", func(t *testing.T, f *publicationCurrentFixture) {
			ciTestPut(t, f.in, f.originals, "log-1", []byte(strings.ReplaceAll(string(f.in.Bytes["log-1"]), "GO_SUITE_EXECUTE ", "OTHER ")))
		}},
		{"changed original command", "ORIGINAL_COMMAND", func(t *testing.T, f *publicationCurrentFixture) {
			ciTestPut(t, f.in, f.originals, "log-1", []byte(strings.ReplaceAll(string(f.in.Bytes["log-1"]), "-count=1", "-count=2")))
		}},
		{"duplicate original command", "COMMAND_MISSING_OR_DUPLICATE", func(t *testing.T, f *publicationCurrentFixture) {
			log := string(f.in.Bytes["log-1"])
			lines := strings.Split(strings.TrimSpace(log), "\n")
			ciTestPut(t, f.in, f.originals, "log-1", []byte(log+lines[len(lines)-1]+"\n"))
		}},
		{"missing retained stderr", "CANONICAL_REVALIDATION", func(t *testing.T, f *publicationCurrentFixture) {
			delete(f.archives["artifact-1"], "ordinary.stderr.original")
		}},
		{"tampered retained discovery", "CANONICAL_REVALIDATION", func(t *testing.T, f *publicationCurrentFixture) {
			f.archives["artifact-2"]["acceptance-discovery.jsonl"] = []byte("changed\n")
		}},
		{"altered aggregate coverage", "CANONICAL_REVALIDATION", func(t *testing.T, f *publicationCurrentFixture) {
			f.changeReport(t, 10, func(row map[string]any) { row["success"] = false })
		}},
		{"aggregate not pinned to reports", "CANONICAL_REVALIDATION", func(t *testing.T, f *publicationCurrentFixture) {
			f.changeReport(t, 10, func(row map[string]any) {
				finalProvenanceArray(row, "input_reports")[0].(map[string]any)["sha256"] = strings.Repeat("f", 64)
			})
		}},
		{"unsafe copied member", "MEMBER_PATH", func(t *testing.T, f *publicationCurrentFixture) {
			f.archives["artifact-1"]["../outside"] = []byte("fixture")
		}},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			f := publicationCurrentTestFixture(t)
			control.change(t, f)
			err := f.validate()
			if err == nil || !strings.Contains(err.Error(), control.want) {
				t.Fatalf("wanted %s, got %v", control.want, err)
			}
		})
	}
}

func TestPublicationCurrentSanitizerOriginalStdout(t *testing.T) {
	var lines []string
	for _, name := range publicationSanitizerTests {
		lines = append(lines, "=== RUN   "+name, "--- PASS: "+name+" (0.00s)")
	}
	lines = append(lines, "PASS", "ok\tgithub.com/electrikmilk/cherri/tools/shortcut-corpus\t0.01s")
	valid := strings.Join(lines, "\n") + "\n"
	if err := publicationCurrentSanitizerStdout([]byte(valid)); err != nil {
		t.Fatal(err)
	}
	controls := map[string]string{
		"missing test":      strings.ReplaceAll(valid, publicationSanitizerTests[0], "TestUnrelated"),
		"skipped test":      strings.Replace(valid, "--- PASS:", "--- SKIP:", 1),
		"failed test":       strings.Replace(valid, "--- PASS:", "--- FAIL:", 1),
		"duplicate test":    strings.Replace(valid, "PASS\nok\t", "=== RUN   "+publicationSanitizerTests[0]+"\n--- PASS: "+publicationSanitizerTests[0]+" (0.00s)\nPASS\nok\t", 1),
		"cached package":    strings.Replace(valid, "0.01s", "(cached)", 1),
		"wrong package":     strings.Replace(valid, "/tools/shortcut-corpus", "/unrelated", 1),
		"duplicate package": valid + valid,
	}
	for name, raw := range controls {
		t.Run(name, func(t *testing.T) {
			if err := publicationCurrentSanitizerStdout([]byte(raw)); err == nil {
				t.Fatal("invalid original stream accepted")
			}
		})
	}
}

func TestPublicationCurrentSuitePlanMarkerUsesOriginalStep(t *testing.T) {
	step := map[string]any{"started_at": "2020-01-01T00:00:10Z", "completed_at": "2020-01-01T00:00:30Z"}
	plan := map[string]any{"role": "ordinary", "argv": []any{"go", "test", "-count=1"}, "timeout": "20m", "packages": []any{"fixture"}}
	raw, _ := json.Marshal(plan)
	line := "2020-01-01T00:00:20Z GO_SUITE_EXECUTE " + string(raw) + "\n"
	before := map[string]any{}
	for key, value := range plan {
		before[key] = value
	}
	if err := publicationCurrentSuiteMarker([]byte(line), step, plan); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, plan) {
		t.Fatal("selected invocation changed")
	}
	for _, bad := range []string{strings.Replace(line, "00:00:20Z", "00:00:31Z", 1), line + line, strings.Replace(line, "-count=1", "-count=2", 1)} {
		if err := publicationCurrentSuiteMarker([]byte(bad), step, plan); err == nil {
			t.Fatal("unbound original marker accepted")
		}
	}
}
