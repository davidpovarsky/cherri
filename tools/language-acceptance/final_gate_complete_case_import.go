package main

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"reflect"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type completeNativeImportedWorkflow struct {
	Role             string
	Phase            string
	Context          map[string]any
	ContextOriginal  completeNativeOriginal
	Record           map[string]any
	RecordOriginal   completeNativeOriginal
	Dispatch         map[string]any
	DispatchOriginal completeNativeOriginal
	Process          *completeNativeProcessObservation
	ProcessOriginal  completeNativeOriginal
	Before           map[string]any
	BeforeOriginal   completeNativeOriginal
	After            map[string]any
	AfterOriginal    completeNativeOriginal
	Closing          map[string]any
	ClosingOriginal  completeNativeOriginal
	UI               map[string]any
	UIOriginal       completeNativeOriginal
	FreshUIOriginal  completeNativeOriginal
}
type completeNativeImportObservation struct {
	Workflows map[string]*completeNativeImportedWorkflow
	Finished  time.Time
}

// pathlib.Path.as_uri quotes every UTF-8 byte except unreserved characters and
// slashes. Keep the actual literal xcrun argv; a shell or a substituted path is
// not an equivalent import dispatch.
func completeNativeFileURI(name string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.WriteString("file://")
	for _, c := range []byte(name) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '-' || c == '.' || c == '_' || c == '~' || c == '/' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

func completeNativeImportExecutable(r *completeNativeCaseRetained, phase string,
	argv []string, executable completeNativeOriginal) error {
	value, err := r.object("runtime/dispatch-" + phase + "-executable.original.json")
	if err != nil {
		return err
	}
	actual, okay := completeNativeStringArray(value["argv"])
	n, number := finalProvenanceNumber(value, "bytes")
	if !completeNativeKeys(value, "schema", "requestedArgv0", "resolvedPath", "expectedSystemPath",
		"bytes", "sha256", "fileIdentity", "argv", "nativeInvocationGranted") ||
		finalProvenanceString(value, "schema") != "cherri-import-dispatch-executable/1" ||
		finalProvenanceString(value, "requestedArgv0") != "xcrun" ||
		finalProvenanceString(value, "expectedSystemPath") != "/usr/bin/xcrun" ||
		finalProvenanceString(value, "resolvedPath") != executable.Path ||
		!completeNativeAbsolute(executable.Path) || !number || n != executable.Bytes ||
		n <= 0 || n > 16*1024*1024 || finalProvenanceString(value, "sha256") != executable.SHA256 ||
		!finalProvenanceHex(executable.SHA256, 64) || !okay || !reflect.DeepEqual(actual, argv) ||
		!finalProvenanceBool(value, "nativeInvocationGranted", false) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_EXECUTABLE_AUTHORITY")
	}
	identity := finalProvenanceObject(value, "fileIdentity")
	if !completeNativeKeys(identity, "st_dev", "st_ino", "st_mode", "st_uid", "st_gid", "st_size", "st_mtime_ns") {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_EXECUTABLE_IDENTITY")
	}
	fields := map[string]int64{}
	for _, key := range []string{"st_dev", "st_ino", "st_mode", "st_uid", "st_gid", "st_size", "st_mtime_ns"} {
		n, okay := finalProvenanceNumber(identity, key)
		if !okay || n < 0 {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_EXECUTABLE_STAT")
		}
		fields[key] = n
	}
	mode := fields["st_mode"]
	if fields["st_ino"] == 0 || fields["st_uid"] != 0 || fields["st_size"] != n ||
		mode&0170000 != 0100000 || mode&0022 != 0 || mode&0111 == 0 {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_EXECUTABLE_OWNED_REGULAR")
	}
	return nil
}

// Match the source-owned named_signed_import_filename policy. Preserve valid
// Unicode, including RTL text, byte for byte; never normalize the UI identity.
func completeNativeNamedImportFilename(name string) (string, error) {
	if name == "" || !utf8.ValidString(name) || strings.TrimSpace(name) != name ||
		name == "." || name == ".." || strings.HasSuffix(name, ".") ||
		strings.ContainsAny(name, "/\\:") || len(name)+len(".shortcut") > 255 {
		return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_NAME")
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Cs, r) ||
			unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_NAME")
		}
	}
	return name + ".shortcut", nil
}

// A source-bound owner retains a separate exact-byte import copy. This receipt
// does not replace the signer, its signed original, the actual dispatch, or the
// later unique library/UI proof. Bind both archive bodies before using its URI.
func completeNativeNamedImportCopy(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	signed *completeNativeSignedWorkflow, roleFolder string) (string, error) {
	filename, err := completeNativeNamedImportFilename(signed.Name)
	if err != nil {
		return "", err
	}
	if !completeNativePath(roleFolder) || signed.Signed.Bytes <= 0 || signed.Signed.Bytes > 16*1024*1024 ||
		!finalProvenanceHex(signed.Signed.SHA256, 64) {
		return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_SELECTION")
	}
	r := observed.Retained
	receipt, err := r.object("runtime/" + roleFolder + "/named-import-copy.original.json")
	if err != nil {
		return "", err
	}
	if !completeNativeKeys(receipt, "schema", "expectedName", "original", "copy", "signingRepeated", "nativeAcceptanceGranted") ||
		finalProvenanceString(receipt, "schema") != "cherri-named-signed-import-copy/1" ||
		finalProvenanceString(receipt, "expectedName") != signed.Name ||
		!finalProvenanceBool(receipt, "signingRepeated", false) ||
		!finalProvenanceBool(receipt, "nativeAcceptanceGranted", false) {
		return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_RECEIPT")
	}
	names := []string{path.Join(roleFolder, "signed.original.shortcut"), path.Join(roleFolder, "named-import", filename)}
	identities := make([][2]int64, 0, 2)
	for i, role := range []string{"original", "copy"} {
		row := finalProvenanceObject(receipt, role)
		size, okay := finalProvenanceNumber(row, "bytes")
		if !completeNativeKeys(row, "path", "bytes", "sha256", "identity") || !okay ||
			size != signed.Signed.Bytes || finalProvenanceString(row, "sha256") != signed.Signed.SHA256 ||
			finalProvenanceString(row, "path") != path.Join(observed.Runtime, names[i]) {
			return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_FILE_BINDING")
		}
		identity := finalProvenanceObject(row, "identity")
		fields := []string{"st_dev", "st_ino", "st_mode", "st_uid", "st_gid", "st_size", "st_mtime_ns", "st_ctime_ns", "st_nlink"}
		if !completeNativeKeys(identity, fields...) {
			return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_FILE_IDENTITY")
		}
		stat := map[string]int64{}
		for _, field := range fields {
			value, okay := finalProvenanceNumber(identity, field)
			if !okay || value < 0 {
				return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_STAT")
			}
			stat[field] = value
		}
		if stat["st_ino"] == 0 || stat["st_mode"]&0170000 != 0100000 || stat["st_nlink"] != 1 || stat["st_size"] != size {
			return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_REGULAR_SINGLE_LINK")
		}
		identities = append(identities, [2]int64{stat["st_dev"], stat["st_ino"]})
		original, err := r.bound("runtime/"+names[i], signed.Signed)
		if err != nil {
			return "", err
		}
		if err := completeNativeSameOriginal(archive, original, signed.Signed); err != nil {
			return "", err
		}
	}
	if identities[0] == identities[1] {
		return "", fmt.Errorf("COMPLETE_NATIVE_NAMED_IMPORT_DISTINCT_COPY")
	}
	return path.Join(observed.Runtime, names[1]), nil
}

func completeNativeImportDispatch(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	phase string, signed *completeNativeSignedWorkflow, originalSet map[string]any,
	lower, upper time.Time, executable completeNativeOriginal) (*completeNativeImportedWorkflow, error) {
	r := observed.Retained
	folder := "dispatch-" + phase
	if !completeNativeKeys(originalSet, "originals", "receipt") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_ORIGINAL_SET")
	}
	originals := finalProvenanceObject(originalSet, "originals")
	if !completeNativeKeys(originals, "started.original.json", "finished.original.json", "result.original.json", "stdout.original", "stderr.original") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_ALL_FIVE_PROCESS_ORIGINALS")
	}
	pins := map[string]completeNativeOriginal{}
	objects := map[string]map[string]any{}
	for name, raw := range originals {
		row, okay := raw.(map[string]any)
		wantFields := []string{"pin"}
		if strings.HasSuffix(name, ".json") {
			wantFields = append(wantFields, "value")
		}
		if !okay || !completeNativeKeys(row, wantFields...) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_ORIGINAL_DESCRIPTOR")
		}
		local, err := completeNativeOriginalObject(row["pin"])
		if err != nil {
			return nil, err
		}
		pin, err := r.bound("runtime/"+folder+"/"+name, local)
		if err != nil {
			return nil, err
		}
		if err := completeNativeCaseLocalOriginal(r, folder+"/"+name, row["pin"], pin); err != nil {
			return nil, err
		}
		pins[name] = pin
		if strings.HasSuffix(name, ".json") {
			object, err := archive.object(pin)
			if err != nil {
				return nil, err
			}
			if !reflect.DeepEqual(object, row["value"]) {
				return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_ORIGINAL_JSON_VALUE")
			}
			objects[name] = object
		}
	}
	result := objects["result.original.json"]
	roleFolder := "case-" + finalProvenanceString(observed.Plan, "runNonce") + "-inputs"
	if signed.Role != "" {
		roleFolder = path.Join(roleFolder, signed.Role)
	}
	importPath, err := completeNativeNamedImportCopy(archive, observed, signed, roleFolder)
	if err != nil {
		return nil, err
	}
	argv := []string{"xcrun", "simctl", "openurl", observed.Device, completeNativeFileURI(importPath)}
	actual, okay := completeNativeStringArray(result["argv"])
	if !completeNativeKeys(result, "argv", "observation", "details", "interruptionType") ||
		!completeNativeNull(result, "interruptionType") || !okay || !reflect.DeepEqual(argv, actual) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_ACTUAL_ARGV")
	}
	if err := completeNativeImportExecutable(r, phase, argv, executable); err != nil {
		return nil, err
	}
	process, err := completeNativeCapturedProcess(archive, finalProvenanceObject(result, "observation"),
		finalProvenanceObject(result, "details"), pins["started.original.json"], pins["finished.original.json"],
		pins["stdout.original"], pins["stderr.original"], lower, upper, 60, 2*1024*1024)
	if err != nil {
		return nil, err
	}
	receiptPin, err := r.physical("runtime/" + folder + ".json")
	if err != nil {
		return nil, err
	}
	receipt, err := archive.object(receiptPin)
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(receipt, originalSet["receipt"]) ||
		!completeNativeKeys(receipt, "schemaVersion", "command", "timeoutSeconds", "startedUTC", "outcome", "exitCode",
			"timedOut", "pid", "phasePublishedUTC", "processReturncode", "parentReaped", "completedUTC", "exitObservedUTC", "elapsedSeconds") ||
		!reflect.DeepEqual(receipt["command"], result["argv"]) ||
		finalProvenanceString(receipt, "outcome") != "EXITED" ||
		!finalProvenanceBool(receipt, "timedOut", false) || !finalProvenanceBool(receipt, "parentReaped", true) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_REAL_RECEIPT")
	}
	for key, want := range map[string]int64{"schemaVersion": 1, "timeoutSeconds": 60, "exitCode": 0, "pid": process.PID, "processReturncode": 0} {
		n, okay := finalProvenanceNumber(receipt, key)
		if !okay || n != want {
			return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_RECEIPT_FIELD: %s", key)
		}
	}
	clock := map[string]time.Time{}
	for _, key := range []string{"startedUTC", "phasePublishedUTC", "completedUTC", "exitObservedUTC"} {
		at, err := finalProvenanceTime(finalProvenanceString(receipt, key))
		if err != nil {
			return nil, err
		}
		clock[key] = at
	}
	elapsed, eOkay := completeNativeReal(receipt["elapsedSeconds"])
	ms, mOkay := finalProvenanceNumber(finalProvenanceObject(result, "observation"), "elapsedMs")
	if !eOkay || !mOkay || elapsed != float64(ms)/1000 || elapsed < 0 || elapsed > 60 ||
		!completeNativeCaseWithin(clock["startedUTC"], lower, process.Started) ||
		!completeNativeCaseWithin(clock["phasePublishedUTC"], process.Started, process.Finished) ||
		!clock["completedUTC"].Equal(process.Finished) || !clock["exitObservedUTC"].Equal(process.Finished) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_RECEIPT_CLOCK")
	}
	return &completeNativeImportedWorkflow{Role: signed.Role, Phase: phase, Dispatch: receipt,
		DispatchOriginal: receiptPin, Process: process, ProcessOriginal: pins["result.original.json"]}, nil
}

// These files are emitted by the actual source-bound XCTest. Their exact cell
// selection is also checked by the immutable UI helper at semantic replay.
func completeNativeImportFreshUI(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	imported *completeNativeImportedWorkflow, name string, upper time.Time) error {
	r := observed.Retained
	phase := imported.Phase
	pin, err := r.physical("runtime/ack-" + phase + ".json")
	if err != nil {
		return err
	}
	ui, err := archive.object(pin)
	if err != nil {
		return err
	}
	if finalProvenanceString(ui, "id") != phase || finalProvenanceString(ui, "operation") != "import" ||
		finalProvenanceString(ui, "name") != name || finalProvenanceString(ui, "outcome") != "IMPORTED" {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_UI_IDENTITY")
	}
	for _, key := range []string{"identityVerified", "libraryIdentityVerified", "libraryUniqueCurrentCellVerified", "requiresAbsentLibraryRecord"} {
		if !finalProvenanceBool(ui, key, true) {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_UI_ABSENT_ADD_ONLY")
		}
	}
	if !finalProvenanceBool(ui, "replaceTapped", false) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_REPLACEMENT")
	}
	timing := finalProvenanceObject(ui, "importTiming")
	for _, key := range []string{"sheetMatchedCandidateCount", "libraryCurrentNamedCellCount"} {
		n, okay := finalProvenanceNumber(timing, key)
		if !okay || n != 1 {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_UI_UNIQUE_CANDIDATE")
		}
	}
	sheet, err := finalProvenanceTime(finalProvenanceString(timing, "sheetMatchedAfterCaptureUTC"))
	if err != nil {
		return err
	}
	matched, err := finalProvenanceTime(finalProvenanceString(timing, "libraryMatchedAfterCaptureUTC"))
	if err != nil {
		return err
	}
	if !completeNativeCaseWithin(sheet, imported.Process.Started, upper) || matched.Before(sheet) ||
		!completeNativeCaseWithin(matched, imported.Process.Finished, upper) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_UI_TIMELINE")
	}
	proofPin, err := r.physical("runtime/" + phase + "-fresh-library-proof.original.json")
	if err != nil {
		return err
	}
	proof, err := archive.object(proofPin)
	if err != nil {
		return err
	}
	if !completeNativeKeys(proof, "schema", "phase", "expectedName", "ordinals", "observedUTC", "formalAcceptanceGranted", "originals") ||
		finalProvenanceString(proof, "schema") != "cherri-two-fresh-library-observations/1" ||
		finalProvenanceString(proof, "phase") != phase || finalProvenanceString(proof, "expectedName") != name ||
		!finalProvenanceBool(proof, "formalAcceptanceGranted", false) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_FRESH_UI_PROOF")
	}
	originals, okay := proof["originals"].([]any)
	ordinals, oOkay := proof["ordinals"].([]any)
	times, tOkay := proof["observedUTC"].([]any)
	if !okay || !oOkay || !tOkay || len(originals) != 2 || len(ordinals) != 2 || len(times) != 2 {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_TWO_FRESH_ORIGINALS")
	}
	var previous int64
	previousTime := imported.Process.Finished
	for i, value := range originals {
		local, err := completeNativeOriginalObject(value)
		if err != nil {
			return err
		}
		physical, err := r.bound("runtime/"+local.Path, local)
		if err != nil {
			return err
		}
		row, err := archive.object(physical)
		if err != nil {
			return err
		}
		ordinal, valid := finalProvenanceNumber(row, "ordinal")
		count, cOkay := finalProvenanceNumber(row, "currentNamedCellCount")
		if !valid || ordinal <= 0 || (i > 0 && ordinal != previous+1) ||
			local.Path != fmt.Sprintf("%s-library-observation-%04d.json", phase, ordinal) ||
			!reflect.DeepEqual(row["ordinal"], ordinals[i]) || !reflect.DeepEqual(row["observedUTC"], times[i]) ||
			finalProvenanceString(row, "schema") != "cherri-current-library-selection-observation/1" ||
			finalProvenanceString(row, "phase") != phase || finalProvenanceString(row, "expectedName") != name ||
			!cOkay || count != 1 || !finalProvenanceBool(row, "canConfirm", true) ||
			!finalProvenanceBool(row, "foreground", true) || !finalProvenanceBool(row, "dispatchConfirmed", true) {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_FRESH_CURRENT_ROW")
		}
		at, err := finalProvenanceTime(finalProvenanceString(row, "observedUTC"))
		if err != nil {
			return err
		}
		deadline, err := finalProvenanceTime(finalProvenanceString(row, "deadlineUTC"))
		if err != nil {
			return err
		}
		if !completeNativeCaseWithin(at, previousTime, matched) || !matched.Before(deadline) {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_FRESH_ROW_CLOCK")
		}
		previous = ordinal
		previousTime = at
	}
	imported.UI = ui
	imported.UIOriginal = pin
	imported.FreshUIOriginal = proofPin
	return nil
}

func completeNativeImportLibrary(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	imported *completeNativeImportedWorkflow, signed *completeNativeSignedWorkflow,
	runtimeStart time.Time) error {
	r := observed.Retained
	phase := imported.Phase
	contextPath := "runtime/import-context.original.json"
	if signed.Role != "" {
		contextPath = "runtime/import-context-" + signed.Role + ".original.json"
	}
	contextPin, err := r.physical(contextPath)
	if err != nil {
		return err
	}
	expected, err := archive.object(contextPin)
	if err != nil {
		return err
	}
	keys := []string{"schema", "runId", "runNonce", "deviceUdid", "phaseId", "expectedName", "compilerCommitSha",
		"builtHarnessCommitSha", "controllerCommitSha", "unsignedSHA256", "signedSHA256"}
	probe := finalProvenanceObject(observed.Plan, "nativeProbeConfig")
	if probe != nil {
		keys = append(keys, "nativeProbeConfigSHA256")
	}
	// Exactly the two original zero-action target contracts omit the optional
	// native model. The immutable packet/library replay verifies their policy.
	if _, present := expected["nativeProbeConfigSHA256"]; !present && probe != nil {
		keys = keys[:len(keys)-1]
		if observed.Kind != "dedicated53" || signed.Role != "target" || signed.ActionCount != 0 {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_REQUIRED_NATIVE_MODEL")
		}
	}
	source := finalProvenanceObject(observed.Plan, "compilerSource")
	if !completeNativeKeys(expected, keys...) || finalProvenanceString(expected, "schema") != "cherri-simulator-library-import-context/1" ||
		finalProvenanceString(expected, "runId") != finalProvenanceString(observed.Plan, "runId") ||
		finalProvenanceString(expected, "runNonce") != finalProvenanceString(observed.Plan, "runNonce") ||
		finalProvenanceString(expected, "deviceUdid") != observed.Device || finalProvenanceString(expected, "phaseId") != phase ||
		finalProvenanceString(expected, "expectedName") != signed.Name ||
		finalProvenanceString(expected, "compilerCommitSha") != finalProvenanceString(source, "commitSha") ||
		finalProvenanceString(expected, "builtHarnessCommitSha") != finalProvenanceString(observed.Plan, "builtHarnessCommitSha") ||
		finalProvenanceString(expected, "controllerCommitSha") != finalProvenanceString(observed.Plan, "controllerCommitSha") ||
		finalProvenanceString(expected, "unsignedSHA256") != signed.Unsigned.SHA256 ||
		finalProvenanceString(expected, "signedSHA256") != signed.Signed.SHA256 {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_CONTEXT")
	}
	if value, present := expected["nativeProbeConfigSHA256"]; present && value !=
		finalProvenanceString(finalProvenanceObject(probe, "configuration"), "sha256") {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_NATIVE_MODEL_CONFIGURATION")
	}
	beforePin, err := r.physical("runtime/" + phase + "-library-before/result.original.json")
	if err != nil {
		return err
	}
	afterPin, err := r.physical("runtime/" + phase + "-library-after/result.original.json")
	if err != nil {
		return err
	}
	closingPin, err := r.physical("runtime/" + phase + "-library-closing/result.original.json")
	if err != nil {
		return err
	}
	before, err := archive.object(beforePin)
	if err != nil {
		return err
	}
	after, err := archive.object(afterPin)
	if err != nil {
		return err
	}
	closing, err := archive.object(closingPin)
	if err != nil {
		return err
	}
	owner := finalProvenanceObject(observed.Export, "ownerOriginals")
	recordValue, closingValue := owner["importReceipt"], owner["libraryClosing"]
	closingCopy := "runtime/library-closing.original.json"
	if signed.Role != "" {
		recordValue = finalProvenanceObject(owner, "importReceipt")[signed.Role]
		closingValue = finalProvenanceObject(owner, "libraryClosing")[signed.Role]
		closingCopy = "runtime/library-closing-" + signed.Role + ".original.json"
	}
	recordPin, err := r.bindExported("runtime/"+phase+"-new-record.original.json", recordValue)
	if err != nil {
		return err
	}
	record, err := archive.object(recordPin)
	if err != nil {
		return err
	}
	closingCopyPin, err := r.bindExported(closingCopy, closingValue)
	if err != nil {
		return err
	}
	closingCopyValue, err := archive.object(closingCopyPin)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(closing, closingCopyValue) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_CLOSING_ORIGINAL_COPY")
	}
	receiptKeys := []string{"schema", "context", "nativeRecord", "beforeObservationSHA256", "afterObservationSHA256", "beforeExactNameAbsent",
		"afterExactNameUnique", "storedActionsMatchUnsigned", "formalAcceptanceGranted", "runtimeExecuted"}
	emptyPolicy, hasEmpty := record["emptyTargetPolicy"]
	if hasEmpty != (observed.Kind == "dedicated53" && signed.Role == "target" && signed.ActionCount == 0) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_ONLY_EMPTY_TARGET_POLICY")
	}
	if hasEmpty {
		receiptKeys = append(receiptKeys, "emptyTargetPolicy")
	}
	if !completeNativeKeys(record, receiptKeys...) || finalProvenanceString(record, "schema") != "cherri-new-native-library-record/1" ||
		!reflect.DeepEqual(record["context"], expected) ||
		!finalProvenanceBool(record, "beforeExactNameAbsent", true) || !finalProvenanceBool(record, "afterExactNameUnique", true) ||
		!finalProvenanceBool(record, "storedActionsMatchUnsigned", true) || !finalProvenanceBool(record, "formalAcceptanceGranted", false) ||
		!finalProvenanceBool(record, "runtimeExecuted", false) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_NEW_LIBRARY_RECEIPT")
	}
	for _, item := range []struct {
		pin completeNativeOriginal
		key string
	}{{beforePin, "beforeObservationSHA256"}, {afterPin, "afterObservationSHA256"}} {
		body, err := archive.original(item.pin)
		if err != nil {
			return err
		}
		// observe() saves its unchanged canonical payload with exactly one final LF;
		// bind_new_record hashes that payload before the LF is appended.
		if len(body) < 3 || body[0] != '{' || body[len(body)-2] != '}' || body[len(body)-1] != '\n' ||
			bytes.Contains(body[:len(body)-1], []byte("\n")) ||
			finalProvenanceString(record, item.key) != finalProvenanceDigest(body[:len(body)-1]) {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_ACTUAL_CANONICAL_OBSERVATION")
		}
	}
	clock := map[string]time.Time{}
	for _, item := range []struct {
		label, stage string
		value        map[string]any
	}{{"before", "before", before}, {"after", "after", after}, {"closing", "after", closing}} {
		value := item.value
		writes, wOkay := finalProvenanceNumber(value, "sourceSQLWrites")
		if finalProvenanceString(value, "status") != "OBSERVED" || finalProvenanceString(value, "stage") != item.stage ||
			!reflect.DeepEqual(value["context"], expected) || finalProvenanceString(value, "actualPlatform") != "darwin" ||
			!wOkay || writes != 0 || !finalProvenanceBool(value, "queryOnly", true) || !finalProvenanceBool(value, "formalAcceptanceGranted", false) ||
			finalProvenanceString(value, "unsignedSHA256") != signed.Unsigned.SHA256 ||
			finalProvenanceString(value, "signedSHA256") != signed.Signed.SHA256 {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_ACTUAL_LIBRARY_OBSERVATION")
		}
		if got, present := value["emptyTargetPolicy"]; present != hasEmpty || (present && !reflect.DeepEqual(got, emptyPolicy)) {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_EMPTY_TARGET_POLICY_JOIN")
		}
		for _, field := range []string{"readStartedUTC", "readCompletedUTC"} {
			at, err := finalProvenanceTime(finalProvenanceString(value, field))
			if err != nil {
				return err
			}
			if !completeNativeCaseWithin(at, observed.Before.Finished, observed.After.Started) {
				return fmt.Errorf("COMPLETE_NATIVE_IMPORT_LIBRARY_WITHIN_SOURCE")
			}
			clock[item.label+field] = at
		}
		if clock[item.label+"readCompletedUTC"].Before(clock[item.label+"readStartedUTC"]) {
			return fmt.Errorf("COMPLETE_NATIVE_IMPORT_LIBRARY_CLOCK")
		}
	}
	absent, absOkay := finalProvenanceNumber(before, "activeRecordCount")
	unique, uniqOkay := finalProvenanceNumber(after, "activeRecordCount")
	closeUnique, closeOkay := finalProvenanceNumber(closing, "activeRecordCount")
	if !absOkay || absent != 0 || !uniqOkay || unique != 1 || !closeOkay || closeUnique != 1 ||
		clock["beforereadCompletedUTC"].After(imported.Process.Started) ||
		clock["afterreadStartedUTC"].Before(imported.Process.Finished) ||
		clock["afterreadCompletedUTC"].After(runtimeStart) || clock["closingreadStartedUTC"].Before(runtimeStart) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_ABSENCE_UNIQUE_TIMELINE")
	}
	rows := finalProvenanceObject(observed.Export, "libraryRows")
	if signed.Role != "" {
		rows = finalProvenanceObject(rows, signed.Role)
	}
	if !completeNativeKeys(rows, "before", "after") || !reflect.DeepEqual(rows["before"], record["nativeRecord"]) {
		return fmt.Errorf("COMPLETE_NATIVE_IMPORT_LIBRARY_NATIVE_ROW")
	}
	imported.Context = expected
	imported.ContextOriginal = contextPin
	imported.Record = record
	imported.RecordOriginal = recordPin
	imported.Before = before
	imported.BeforeOriginal = beforePin
	imported.After = after
	imported.AfterOriginal = afterPin
	imported.Closing = closing
	imported.ClosingOriginal = closingPin
	return nil
}

func completeNativeCaseImports(ctx context.Context, archive *completeNativeArchive, observed *completeNativeCaseObservation,
	processes map[string]*completeNativeCaseCaptured, test *completeNativeXCTestObservation,
	signing *completeNativeSigningObservation, xcrun completeNativeOriginal) (*completeNativeImportObservation, error) {
	if observed == nil || signing == nil || test == nil || signing.Inputs == nil ||
		processes["receiver-data-container"] == nil || processes["clipboard-reset"] == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_REQUIRED_LAYERS")
	}
	roles, err := completeNativeCaseInputSet(archive, observed, signing.Inputs)
	if err != nil {
		return nil, err
	}
	importSet := finalProvenanceObject(observed.OwnerProcesses, "importDispatch")
	if observed.Kind == "dedicated53" && !completeNativeKeys(importSet, roles...) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_ALL_ROLE_PROCESSES")
	}
	lower := processes["receiver-data-container"].Process.Finished
	upper := processes["clipboard-reset"].Process.Started
	if lower.Before(test.Started) || upper.After(test.Finished) || upper.Before(lower) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_TEST_INTERVAL")
	}
	result := &completeNativeImportObservation{map[string]*completeNativeImportedWorkflow{}, lower}
	nonce := finalProvenanceString(observed.Plan, "runNonce")
	for _, role := range roles {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		signed := signing.Workflows[role]
		if signed == nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_SIGNED_WORKFLOW")
		}
		phase := "import-" + nonce
		originals := importSet
		if role != "" {
			phase = "import-" + role + "-" + nonce
			originals = finalProvenanceObject(importSet, role)
		}
		imported, err := completeNativeImportDispatch(archive, observed, phase, signed, originals, lower, upper, xcrun)
		if err != nil {
			return nil, err
		}
		if imported.Process.PID == test.PID || imported.Process.PID == observed.Invocation.Process.PID {
			return nil, fmt.Errorf("COMPLETE_NATIVE_IMPORT_INDEPENDENT_CHILD")
		}
		if err := completeNativeImportFreshUI(archive, observed, imported, signed.Name, upper); err != nil {
			return nil, err
		}
		if err := completeNativeImportLibrary(archive, observed, imported, signed, upper); err != nil {
			return nil, err
		}
		lower, err = finalProvenanceTime(finalProvenanceString(imported.After, "readCompletedUTC"))
		if err != nil {
			return nil, err
		}
		result.Workflows[role] = imported
		result.Finished = lower
	}
	return result, ctx.Err()
}
