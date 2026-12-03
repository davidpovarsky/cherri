package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const completeNativeLiveDriverPath = "tools/ci/native_complete/live_signing_driver.py"
const completeNativeLiveMonitorPath = "tools/ci/native_complete/live_signing_monitor.py"
const completeNativeLivePlanPath = "tools/ci/native_complete/live_signing_plan.json"
const completeNativeLiveHelperPath = "tools/ci/distinct_functions/owned_source_process.py"
const completeNativeLiveDriverSHA = "d2ebf0ad5824f8d89ffe8407d55515b267949b1afc75a2d0777c437ce74d848a"
const completeNativeLiveMonitorSHA = "2f5adc916e59dc10bdb520ecd8552df97096a7ca917457c2ff8ec1c2e2cd350e"
const completeNativeLiveTestSHA = "e463e4a9afbe13e43796b8d1b2cc12c3594cabc5d498e0182e2da6f8b0d0c30a"
const completeNativeLiveSelector = "^TestP15NativeCompleteSigningLive$"

// The producer is authenticated once by the suite. This selection adds exact
// original members; no process ID, ancestry row or PASS flag is an authority.
type completeNativeLiveSigningSelection struct {
	Producer       completeNativeGoProducerSelection `json:"producer"`
	AttemptNonce   string                            `json:"attemptNonce"`
	Plan           completeNativeOriginal            `json:"plan"`
	DriverResult   completeNativeOriginal            `json:"driverResult"`
	Ancestry       completeNativeOriginal            `json:"ancestry"`
	MonitorSource  completeNativeOriginal            `json:"monitorSource"`
	ArtifactPrefix string                            `json:"artifactPrefix"`
}

type completeNativeLiveProcessIdentity struct {
	PID, PPID, PGID, SID, StartTicks int64
}
type completeNativeLiveKernelSnapshot struct {
	Identity completeNativeLiveProcessIdentity
	Argv     []string
	Exe      map[string]any
}

func completeNativeLiveProfile() map[string]any {
	return map[string]any{
		"schema":                   "cherri-live-signing-producer-profile/1",
		"metadataAdmissionSeconds": 15, "wholeSeconds": 1500, "commandSeconds": 1200,
		"goTimeout": "18m", "cleanupSeconds": 8, "closingSeconds": 120, "goChildren": 1,
		"stdoutBytes": 64 * 1024 * 1024, "stderrBytes": 2 * 1024 * 1024,
		"availableRAMBytes":        int64(2) * 1024 * 1024 * 1024,
		"availableFilesystemBytes": int64(4) * 1024 * 1024 * 1024,
		"sourceInventoryBytes":     16 * 1024 * 1024, "sourceFiles": 20000,
		"sourceBytes": 512 * 1024 * 1024, "controlBytes": 16 * 1024 * 1024,
		"originalHTTPSeconds": 45, "originalIPv4FallbackPreserved": true,
		"originalSigningCases": 10, "originalGoEvents": 11, "nativeChildren": 0,
	}
}

func completeNativeLiveStat(raw string) (completeNativeLiveProcessIdentity, error) {
	var out completeNativeLiveProcessIdentity
	if len(raw) == 0 || len(raw) > 16384 {
		return out, fmt.Errorf("COMPLETE_NATIVE_LIVE_STAT_BOUND")
	}
	for _, b := range []byte(raw) {
		if b > 127 || b == 0 {
			return out, fmt.Errorf("COMPLETE_NATIVE_LIVE_STAT_ASCII")
		}
	}
	first, last := strings.IndexByte(raw, '('), strings.LastIndexByte(raw, ')')
	if first <= 0 || last <= first || last+1 >= len(raw) || raw[last+1] != ' ' {
		return out, fmt.Errorf("COMPLETE_NATIVE_LIVE_STAT_FORMAT")
	}
	fields := strings.Fields(raw[last+2:])
	if len(fields) < 20 || len(fields[0]) != 1 || strings.ContainsAny(fields[0], "ZXx") {
		return out, fmt.Errorf("COMPLETE_NATIVE_LIVE_STAT_NOT_LIVE")
	}
	values := []string{strings.TrimSpace(raw[:first]), fields[1], fields[2], fields[3], fields[19]}
	dest := []*int64{&out.PID, &out.PPID, &out.PGID, &out.SID, &out.StartTicks}
	for i, value := range values {
		if value == "" || strings.Trim(value, "0123456789") != "" {
			return out, fmt.Errorf("COMPLETE_NATIVE_LIVE_STAT_NUMBER")
		}
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n <= 0 || i < 4 && n > 1<<31-1 {
			return out, fmt.Errorf("COMPLETE_NATIVE_LIVE_STAT_IDENTITY")
		}
		*dest[i] = n
	}
	return out, nil
}

// The existing completeNativeAbsolute belongs to Mac custody and requires
// /Users/m1. The live producer is Linux: retain a separate strict POSIX path
// predicate rather than weakening the original Mac API.
func completeNativeLiveAbsolute(name string) bool {
	if name == "/" || len(name) > 4096 || !utf8.ValidString(name) ||
		!strings.HasPrefix(name, "/") || strings.HasPrefix(name, "//") ||
		path.Clean(name) != name || strings.ContainsAny(name, "\\:\x00") {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func completeNativeLiveExecutable(value any) (map[string]any, error) {
	row, okay := value.(map[string]any)
	name := finalProvenanceString(row, "path")
	if !okay || !completeNativeKeys(row, "path", "device", "inode", "bytes", "mode", "mtimeNs") ||
		!completeNativeLiveAbsolute(name) || strings.HasSuffix(name, " (deleted)") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_EXECUTABLE")
	}
	for _, key := range []string{"device", "inode", "bytes", "mode", "mtimeNs"} {
		n, valid := finalProvenanceNumber(row, key)
		if !valid || n < 0 || (key == "inode" || key == "bytes") && n == 0 ||
			key == "mode" && n > 07777 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_EXECUTABLE_IDENTITY")
		}
	}
	return row, nil
}

func completeNativeLiveSnapshot(value any) (*completeNativeLiveKernelSnapshot, error) {
	row, okay := value.(map[string]any)
	pid, numeric := finalProvenanceNumber(row, "pid")
	if !okay || !numeric || !completeNativeKeys(row, "pid", "statBefore", "statAfter",
		"cmdlineBase64", "executableBefore", "executableAfter") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_SNAPSHOT_SCHEMA")
	}
	before, e1 := completeNativeLiveStat(finalProvenanceString(row, "statBefore"))
	after, e2 := completeNativeLiveStat(finalProvenanceString(row, "statAfter"))
	if e1 != nil || e2 != nil || before != after || before.PID != pid {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_SNAPSHOT_PID_REUSE")
	}
	left, e1 := completeNativeLiveExecutable(row["executableBefore"])
	right, e2 := completeNativeLiveExecutable(row["executableAfter"])
	if e1 != nil || e2 != nil || !completeNativeJSONEqual(left, right) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_SNAPSHOT_EXEC_RACE")
	}
	encoded := finalProvenanceString(row, "cmdlineBase64")
	if len(encoded) > 4*((65536+2)/3) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_CMDLINE_BOUND")
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) < 2 || len(raw) > 65536 || raw[len(raw)-1] != 0 ||
		!utf8.Valid(raw) || base64.StdEncoding.EncodeToString(raw) != encoded {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_CMDLINE_ENCODING")
	}
	argv := strings.Split(string(raw[:len(raw)-1]), "\x00")
	if len(argv) == 0 || len(argv) > 128 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_CMDLINE_COUNT")
	}
	for _, arg := range argv {
		if arg == "" {
			return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_CMDLINE_EMPTY")
		}
	}
	return &completeNativeLiveKernelSnapshot{Identity: before, Argv: argv, Exe: right}, nil
}

func completeNativeLiveTestCommand(row *completeNativeLiveKernelSnapshot) bool {
	if row == nil || path.Base(finalProvenanceString(row.Exe, "path")) != "cherri.test" {
		return false
	}
	count := 0
	for _, arg := range row.Argv {
		if arg == "-test.run" || strings.HasPrefix(arg, "-test.run=") &&
			arg != "-test.run="+completeNativeLiveSelector {
			return false
		}
		if arg == "-test.run="+completeNativeLiveSelector {
			count++
		}
	}
	return count == 1
}

func completeNativeLivePIDFD(value any, pid int64, exited bool) error {
	row, okay := value.(map[string]any)
	events, numeric := finalProvenanceNumber(row, "events")
	raw := finalProvenanceString(row, "fdinfo")
	if !okay || !numeric || !completeNativeKeys(row, "events", "fdinfo") ||
		len(raw) == 0 || len(raw) > 16384 ||
		(!exited && events != 0) || (exited && events != 1 && events != 17) {
		return fmt.Errorf("COMPLETE_NATIVE_LIVE_PIDFD_EVENT")
	}
	fields := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 || parts[0] == "" || strings.ContainsAny(parts[0], "\x00\r\n") {
			return fmt.Errorf("COMPLETE_NATIVE_LIVE_PIDFD_FIELDS")
		}
		if _, duplicate := fields[parts[0]]; duplicate {
			return fmt.Errorf("COMPLETE_NATIVE_LIVE_PIDFD_DUPLICATE")
		}
		fields[parts[0]] = strings.TrimSpace(parts[1])
	}
	valuePID, err := strconv.ParseInt(fields["Pid"], 10, 64)
	if err != nil || (!exited && valuePID != pid) || (exited && valuePID != pid && valuePID != -1) {
		return fmt.Errorf("COMPLETE_NATIVE_LIVE_PIDFD_IDENTITY")
	}
	return nil
}

func completeNativeLiveAncestry(original, start, result map[string]any,
	process *completeNativeProcessObservation, argv []string, nonce, source string,
	providerStart, providerEnd time.Time) (int64, error) {
	if process == nil || !completeNativeKeys(original, "schema", "attemptNonce", "compilerSource",
		"observerPID", "bootId", "clockTicks", "createdUTC", "driver", "samples", "exit",
		"limits", "nativeExecuted", "formalAcceptance") ||
		finalProvenanceString(original, "schema") != "cherri-live-signing-test-ancestry/1" ||
		finalProvenanceString(original, "attemptNonce") != nonce ||
		finalProvenanceString(original, "compilerSource") != source ||
		!finalProvenanceBool(original, "nativeExecuted", false) ||
		!finalProvenanceBool(original, "formalAcceptance", false) {
		return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_ANCESTRY_SCHEMA")
	}
	observer, observerOK := finalProvenanceNumber(original, "observerPID")
	ticks, ticksOK := finalProvenanceNumber(original, "clockTicks")
	boot := finalProvenanceString(original, "bootId")
	if !observerOK || observer <= 1 || observer > 1<<31-1 || !ticksOK || ticks <= 0 || ticks > 1000000 ||
		!regexp.MustCompile("^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$").MatchString(boot) ||
		!completeNativeJSONEqual(original["limits"], map[string]any{
			"members": 512, "chain": 16, "samples": 2, "statBytes": 16384,
			"cmdlineBytes": 65536, "fdinfoBytes": 16384, "originalBytes": 1048576}) {
		return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_KERNEL_AUTHORITY")
	}
	ownerStarted, e1 := finalProvenanceTime(finalProvenanceString(result, "startedUTC"))
	ownerFinished, e2 := finalProvenanceTime(finalProvenanceString(result, "finishedUTC"))
	created, e3 := finalProvenanceTime(finalProvenanceString(original, "createdUTC"))
	if e1 != nil || e2 != nil || e3 != nil || ownerStarted.Before(providerStart) ||
		ownerFinished.After(providerEnd) || ownerFinished.Before(process.Finished) ||
		ownerStarted.After(created) || created.After(process.Started) {
		return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_OWNER_INTERVAL")
	}
	driver := finalProvenanceObject(original, "driver")
	if !completeNativeKeys(driver, "journal", "snapshot", "observedUTC", "observedMonotonicNs") {
		return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_DRIVER_SCHEMA")
	}
	journalExpected := map[string]any{}
	for key, value := range start {
		if key != "ownershipVerified" {
			journalExpected[key] = value
		}
	}
	if !completeNativeJSONEqual(driver["journal"], journalExpected) {
		return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_ACTUAL_STARTED_JOURNAL")
	}
	root, err := completeNativeLiveSnapshot(driver["snapshot"])
	at, timeErr := finalProvenanceTime(finalProvenanceString(driver, "observedUTC"))
	mono, monoOK := finalProvenanceNumber(driver, "observedMonotonicNs")
	if err != nil || timeErr != nil || !monoOK || mono <= 0 ||
		root.Identity.PID != process.PID || root.Identity.PPID != observer ||
		root.Identity.PGID != process.PID || root.Identity.SID != process.PID ||
		!reflect.DeepEqual(root.Argv, argv) || finalProvenanceString(root.Exe, "path") != argv[0] ||
		at.Before(process.Started) || at.After(process.Finished) {
		return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_REAL_GO_DRIVER")
	}
	samples, okay := original["samples"].([]any)
	if !okay || len(samples) != 2 {
		return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_TWO_KERNEL_SAMPLES")
	}
	var prior []*completeNativeLiveKernelSnapshot
	var testPID int64
	for _, value := range samples {
		sample, valid := value.(map[string]any)
		when, te := finalProvenanceTime(finalProvenanceString(sample, "observedUTC"))
		now, mn := finalProvenanceNumber(sample, "observedMonotonicNs")
		chain, array := sample["chain"].([]any)
		if !valid || !completeNativeKeys(sample, "observedUTC", "observedMonotonicNs", "chain", "pidfd") ||
			te != nil || !mn || now <= mono || when.Before(at) || when.After(process.Finished) ||
			!array || len(chain) < 2 || len(chain) > 16 {
			return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_SAMPLE_INTERVAL_OR_CHAIN")
		}
		var current []*completeNativeLiveKernelSnapshot
		seen := map[int64]bool{}
		for i, node := range chain {
			row, e := completeNativeLiveSnapshot(node)
			if e != nil || seen[row.Identity.PID] || row.Identity.PGID != process.PID ||
				row.Identity.SID != process.PID {
				return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_PARENT_CHAIN_IDENTITY")
			}
			seen[row.Identity.PID] = true
			if i == 0 {
				if row.Identity != root.Identity || !reflect.DeepEqual(row.Argv, root.Argv) ||
					!completeNativeJSONEqual(row.Exe, root.Exe) {
					return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_DRIVER_REUSED")
				}
			} else if row.Identity.PPID != current[i-1].Identity.PID ||
				row.Identity.StartTicks < current[i-1].Identity.StartTicks {
				return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_PARENT_LINK")
			}
			current = append(current, row)
		}
		last := current[len(current)-1]
		if !completeNativeLiveTestCommand(last) || last.Identity.PID == process.PID {
			return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_ACTUAL_TEST_COMMAND")
		}
		if prior != nil {
			if len(prior) != len(current) {
				return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_REPARENTED")
			}
			for i := range prior {
				if prior[i].Identity != current[i].Identity || !reflect.DeepEqual(prior[i].Argv, current[i].Argv) ||
					!completeNativeJSONEqual(prior[i].Exe, current[i].Exe) {
					return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_PID_REUSE_OR_REPARENT")
				}
			}
		}
		testPID = last.Identity.PID
		if err := completeNativeLivePIDFD(sample["pidfd"], testPID, false); err != nil {
			return 0, err
		}
		prior, at, mono = current, when, now
	}
	exit := finalProvenanceObject(original, "exit")
	finished, te := finalProvenanceTime(finalProvenanceString(exit, "observedUTC"))
	endMono, mn := finalProvenanceNumber(exit, "observedMonotonicNs")
	if !completeNativeKeys(exit, "observedUTC", "observedMonotonicNs", "pidfd") ||
		te != nil || !mn || endMono <= mono || finished.Before(at) || finished.After(ownerFinished) {
		return 0, fmt.Errorf("COMPLETE_NATIVE_LIVE_EXIT_INTERVAL")
	}
	if err := completeNativeLivePIDFD(exit["pidfd"], testPID, true); err != nil {
		return 0, err
	}
	return testPID, nil
}

func completeNativeLiveArtifactJoin(bundle *completeNativeArchive, artifact *completeNativeArchive,
	prefix, name string, selected completeNativeOriginal) ([]byte, error) {
	if !completeNativePath(prefix) || !completeNativePath(name) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_ARTIFACT_PATH")
	}
	member := prefix + "/" + name
	pin, present := artifact.Members[member]
	if !present || pin.Bytes != selected.Bytes || pin.SHA256 != selected.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_ARTIFACT_PIN")
	}
	provider, err := artifact.original(completeNativeOriginal{member, pin.Bytes, pin.SHA256})
	if err != nil {
		return nil, err
	}
	native, err := bundle.original(selected)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(provider, native) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_ARTIFACT_BYTES")
	}
	return native, nil
}

// The actual selected provider step must be the single source-owned callsite.
// The complete workflow is independently authenticated by GoAcquisition. This
// narrower structural contract excludes a shipped-but-never-invoked driver.
func completeNativeLiveWorkflowStep(raw []byte, selectedName string) error {
	const stepName = "Live BRG26 original signing producer"
	const command = "/usr/bin/python3 -I -B tools/ci/native_complete/live_signing_driver.py --plan tools/ci/native_complete/live_signing_plan.json"
	if selectedName != stepName || len(raw) == 0 || len(raw) > 1024*1024 ||
		!utf8.Valid(raw) || bytes.ContainsAny(raw, "\x00\r\t") {
		return fmt.Errorf("COMPLETE_NATIVE_LIVE_WORKFLOW_SOURCE")
	}
	lines := strings.Split(string(raw), "\n")
	found := 0
	for i, line := range lines {
		if strings.Contains(line, stepName) {
			if line != "      - name: "+stepName || i+2 >= len(lines) ||
				lines[i+1] != "        shell: bash" || lines[i+2] != "        run: "+command {
				return fmt.Errorf("COMPLETE_NATIVE_LIVE_WORKFLOW_CALLSITE")
			}
			for j := i + 3; j < len(lines); j++ {
				if strings.TrimSpace(lines[j]) == "" {
					continue
				}
				if strings.HasPrefix(lines[j], "        ") {
					return fmt.Errorf("COMPLETE_NATIVE_LIVE_WORKFLOW_STEP_OVERRIDE")
				}
				break
			}
			found++
		}
	}
	if found != 1 || strings.Count(string(raw), command) != 1 {
		return fmt.Errorf("COMPLETE_NATIVE_LIVE_WORKFLOW_SINGLE_INVOCATION")
	}
	return nil
}

// This exact fixed driver invokes the unchanged 467 helper once, passes the
// known monitor as both monitor and started-journal callback, and publishes only
// after original process/source/tool closure. Its complete source is authority;
// JSON declarations alone never grant a monitor execution claim.
func completeNativeAuthenticateLiveSigning(ctx context.Context, bundle *completeNativeArchive,
	producer *completeNativeGoProducerObservation,
	selection completeNativeLiveSigningSelection) (map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if producer == nil || producer.Acquisition == nil || producer.Process == nil ||
		producer.Process.Process == nil || producer.Acquisition.Artifact == nil ||
		producer.Acquisition.ControllerSource == nil || producer.Acquisition.CompilerSource == nil ||
		!finalProvenanceHex(selection.AttemptNonce, 32) || selection.AttemptNonce == strings.Repeat("0", 32) ||
		!completeNativePath(selection.ArtifactPrefix) ||
		len(selection.Producer.ArtifactPaths) != 6 || len(producer.Process.Selection.Originals) != 6 ||
		!completeNativeJSONEqual(selection.Producer.Command, producer.Process.Selection) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_AUTHENTICATED_PRODUCER")
	}
	acq := producer.Acquisition
	command := producer.Process.Selection
	argv := command.Argv
	if len(argv) != 8 || !completeNativeLiveAbsolute(argv[0]) || path.Base(argv[0]) != "go" ||
		!reflect.DeepEqual(argv[1:], []string{"test", "-json", "-count=1", "-timeout=18m",
			"-run", completeNativeLiveSelector, "."}) ||
		command.CommandSeconds != 1200 || command.WholeSeconds != 1500 ||
		command.Name != "001-live-signing" || command.SourceSnapshotSchema != "hosted-source-tree-files" ||
		acq.Selection.DriverPath != completeNativeLiveDriverPath ||
		acq.Selection.ProcessHelperPath != completeNativeLiveHelperPath ||
		acq.Selection.DriverOriginal.SHA256 != completeNativeLiveDriverSHA ||
		selection.MonitorSource.SHA256 != completeNativeLiveMonitorSHA ||
		acq.Selection.ProcessHelperOriginal.SHA256 != "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_FIXED_EXECUTABLE_SOURCES")
	}
	for _, item := range []struct {
		path string
		pin  completeNativeOriginal
	}{
		{completeNativeLiveDriverPath, acq.Selection.DriverOriginal},
		{completeNativeLiveMonitorPath, selection.MonitorSource},
		{completeNativeLiveHelperPath, acq.Selection.ProcessHelperOriginal},
		{completeNativeLivePlanPath, selection.Plan},
	} {
		if _, err := completeNativeSourceFile(bundle, acq.ControllerSource, item.path, item.pin); err != nil {
			return nil, err
		}
	}
	workflow, err := completeNativeSourceFile(bundle, acq.ControllerSource,
		finalProvenanceString(acq.Acquisition, "workflowPath"), acq.Selection.WorkflowOriginal)
	if err != nil {
		return nil, err
	}
	if err := completeNativeLiveWorkflowStep(workflow, acq.Selection.ProcessStepName); err != nil {
		return nil, err
	}
	test, okay := acq.CompilerSource.Files["p15_native_complete_signing_test.go"].(map[string]any)
	testBytes, testBytesOkay := finalProvenanceNumber(test, "bytes")
	if !okay || !testBytesOkay || testBytes != 28770 ||
		finalProvenanceString(test, "sha256") != completeNativeLiveTestSHA {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_UNCHANGED_TEN_TESTS")
	}
	selectedObjects := []struct {
		name string
		pin  completeNativeOriginal
		max  int64
	}{
		{"plan.original.json", selection.Plan, 16 * 1024 * 1024},
		{"result.original.json", selection.DriverResult, 16 * 1024 * 1024},
		{"ancestry.original.json", selection.Ancestry, 1024 * 1024},
	}
	objects := map[string]map[string]any{}
	for _, item := range selectedObjects {
		if item.pin.Bytes <= 0 || item.pin.Bytes > item.max {
			return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_SELECTED_ORIGINAL_BOUND")
		}
		raw, err := completeNativeLiveArtifactJoin(bundle, acq.Artifact, selection.ArtifactPrefix, item.name, item.pin)
		if err != nil {
			return nil, err
		}
		row, err := decodeNativeEncodingObject(raw)
		if err != nil {
			return nil, err
		}
		objects[item.name] = row
	}
	plan, result := objects["plan.original.json"], objects["result.original.json"]
	if !completeNativeKeys(plan, "schema", "compilerSource", "attemptNonce", "compilerDirectory",
		"sourceInventory", "goBinary", "outputDirectory") ||
		finalProvenanceString(plan, "schema") != "cherri-live-signing-producer-plan/1" ||
		finalProvenanceString(plan, "attemptNonce") != selection.AttemptNonce ||
		!completeNativeJSONEqual(plan["compilerSource"], map[string]any{
			"commitSha": acq.CompilerSource.Source.SHA, "treeSha": acq.CompilerSource.Source.Tree}) ||
		!completeNativePath(finalProvenanceString(plan, "compilerDirectory")) ||
		!completeNativePath(finalProvenanceString(plan, "sourceInventory")) ||
		!completeNativePath(finalProvenanceString(plan, "outputDirectory")) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_SOURCE_OWNED_PLAN")
	}
	compilerDir := finalProvenanceString(plan, "compilerDirectory")
	outputDir := finalProvenanceString(plan, "outputDirectory")
	inventory, inventoryOK := acq.ControllerSource.Files[finalProvenanceString(plan, "sourceInventory")].(map[string]any)
	inventoryBytes, inventoryNumber := finalProvenanceNumber(inventory, "bytes")
	if compilerDir == outputDir || strings.HasPrefix(outputDir, compilerDir+"/") ||
		strings.HasPrefix(compilerDir, outputDir+"/") || !inventoryOK || !inventoryNumber ||
		inventoryBytes != acq.CompilerSource.Inventory.Bytes ||
		finalProvenanceString(inventory, "sha256") != acq.CompilerSource.Inventory.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_INDEPENDENT_SOURCE_INVENTORY")
	}
	if !completeNativeKeys(result, "schema", "status", "startedUTC", "profile", "error",
		"nativeExecuted", "formalAcceptance", "admission", "preGoAdmission", "plan",
		"toolsBefore", "toolsAfter", "goBinary", "goBinaryAfter", "sourceBefore", "sourceAfter",
		"command", "process", "stdout", "stderr", "ancestry", "finishedUTC", "ownerElapsedSeconds") ||
		finalProvenanceString(result, "schema") != "cherri-live-signing-producer-result/1" ||
		finalProvenanceString(result, "status") != "PASS" || !completeNativeNull(result, "error") ||
		!completeNativeJSONEqual(result["profile"], completeNativeLiveProfile()) ||
		!finalProvenanceBool(result, "nativeExecuted", false) ||
		!finalProvenanceBool(result, "formalAcceptance", false) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_COMPLETE_OWNER_RESULT")
	}
	for _, key := range []string{"admission", "preGoAdmission"} {
		row := finalProvenanceObject(result, key)
		ram, ramOK := finalProvenanceNumber(row, "availableRAMBytes")
		disk, diskOK := finalProvenanceNumber(row, "availableFilesystemBytes")
		if !completeNativeKeys(row, "availableRAMBytes", "availableFilesystemBytes") ||
			!ramOK || !diskOK || ram < 2*1024*1024*1024 || disk < 4*1024*1024*1024 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_REAL_ADMISSION")
		}
	}
	goTool := finalProvenanceObject(plan, "goBinary")
	goBytes, goBytesOK := finalProvenanceNumber(goTool, "bytes")
	if !completeNativeKeys(goTool, "path", "bytes", "sha256") ||
		finalProvenanceString(goTool, "path") != argv[0] || !goBytesOK || goBytes <= 0 || goBytes > 256*1024*1024 ||
		!finalProvenanceHex(finalProvenanceString(goTool, "sha256"), 64) ||
		!completeNativeJSONEqual(result["goBinary"], goTool) || !completeNativeJSONEqual(result["goBinaryAfter"], goTool) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_GO_BINARY_CLOSURE")
	}
	tools := map[string]any{}
	for name, pin := range map[string]completeNativeOriginal{
		completeNativeLiveDriverPath:  acq.Selection.DriverOriginal,
		completeNativeLiveMonitorPath: selection.MonitorSource,
		completeNativeLiveHelperPath:  acq.Selection.ProcessHelperOriginal,
	} {
		tools[name] = map[string]any{"bytes": pin.Bytes, "sha256": pin.SHA256}
	}
	if !completeNativeJSONEqual(result["toolsBefore"], tools) ||
		!completeNativeJSONEqual(result["toolsAfter"], tools) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_EXECUTING_TOOLS_CLOSURE")
	}
	channelNames := map[string]string{
		"command":      "commands/001-live-signing.start.original.json",
		"process":      "commands/001-live-signing.process.original.json",
		"stdout":       "commands/001-live-signing.stdout.original",
		"stderr":       "commands/001-live-signing.stderr.original",
		"sourceBefore": "source-before.original.json", "sourceAfter": "source-after.original.json",
	}
	for key, name := range channelNames {
		selected := command.Originals[key]
		declared, err := completeNativeOriginalObject(result[key])
		if err != nil || declared.Path != name || declared.Bytes != selected.Bytes ||
			declared.SHA256 != selected.SHA256 ||
			selection.Producer.ArtifactPaths[key] != selection.ArtifactPrefix+"/"+name {
			return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_SIX_ORIGINAL_JOINS")
		}
		if _, err := completeNativeLiveArtifactJoin(bundle, acq.Artifact,
			selection.ArtifactPrefix, name, selected); err != nil {
			return nil, err
		}
	}
	for key, selected := range map[string]completeNativeOriginal{"plan": selection.Plan, "ancestry": selection.Ancestry} {
		declared, err := completeNativeOriginalObject(result[key])
		if err != nil || declared.Path != key+".original.json" || declared.Bytes != selected.Bytes ||
			declared.SHA256 != selected.SHA256 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_OWNER_ORIGINAL_JOIN")
		}
	}
	elapsed, elapsedOK := completeNativeReal(result["ownerElapsedSeconds"])
	observedElapsed, processElapsedOK := completeNativeReal(producer.Process.Record["ownerElapsedSeconds"])
	if !elapsedOK || !processElapsedOK || elapsed < observedElapsed || elapsed >= 1500 ||
		command.Originals["stdout"].Bytes > 64*1024*1024 ||
		command.Originals["stderr"].Bytes > 2*1024*1024 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LIVE_ORIGINAL_TRANSPORT_LIMITS")
	}
	start, err := bundle.object(command.Originals["command"])
	if err != nil {
		return nil, err
	}
	testPID, err := completeNativeLiveAncestry(objects["ancestry.original.json"], start, result,
		producer.Process.Process, argv, selection.AttemptNonce, acq.CompilerSource.Source.SHA,
		acq.StepStarted, acq.StepFinished)
	if err != nil {
		return nil, err
	}
	if err := acq.Artifact.recheck(ctx); err != nil {
		return nil, err
	}
	if err := bundle.recheck(ctx); err != nil {
		return nil, err
	}
	// Immutable Python replay reads this exact nonempty list and independently
	// joins every real signing record's PID to this kernel-derived descendant.
	return map[string]any{
		"producer": producer.Binding, "attemptNonce": selection.AttemptNonce,
		"testProcessId": testPID,
		"testProcessOriginals": []completeNativeOriginal{
			selection.Plan, selection.DriverResult, selection.Ancestry, selection.MonitorSource,
		},
	}, ctx.Err()
}
