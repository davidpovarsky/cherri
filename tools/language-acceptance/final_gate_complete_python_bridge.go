package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"time"
)

const completeNativeBridgePath = "tools/shortcuts-simulator-qa/native_complete_intake_bridge.py"
const completeNativeBridgeWhole = 180 * time.Second
const completeNativeBridgeReserve = 30 * time.Second
const completeNativeBridgeJSONLimit int64 = 16 * 1024 * 1024
const completeNativeBridgeStreamLimit int64 = 1024 * 1024

// This is a separate file-only execution profile. It does not run a compiler,
// signer, simulator, imported workflow or device, and grants no requirement.
type completeNativeBridgeConfiguration struct {
	PythonPath  string
	PythonPin   finalProvenanceFile
	SourceFiles map[string]completeNativeOriginal
}
type completeNativeBridgeSession struct {
	Root, SourceRoot, BundleRoot string
	Archive                      *completeNativeArchive
	Source                       *completeNativeSourceAuthority
	Configuration                completeNativeBridgeConfiguration
	Pins                         map[string]finalProvenanceFile
	Identities                   map[string]os.FileInfo
	PythonIdentity               os.FileInfo
}
type completeNativeBridgeObservation struct {
	Directory      string
	Record         map[string]any
	Output         map[string]any
	OutputOriginal completeNativeOriginal
	Originals      map[string]completeNativeOriginal
}

var completeNativeBridgeRequiredSources = []string{
	"mobile_compiler.go",
	"p15_native_complete_signing_test.go",
	"p15_native_explicit_signing_export_test.go",
	"p15_signing_explicit_joined_test.go",
	"signing.go",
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

func completeNativeBridgeCanonicalDirectory(name string) error {
	if !filepath.IsAbs(name) || filepath.Clean(name) != name {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_ABSOLUTE_DIRECTORY")
	}
	real, err := filepath.EvalSymlinks(name)
	info, statErr := os.Lstat(name)
	if err != nil || statErr != nil || real != name || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_REGULAR_DIRECTORY")
	}
	return nil
}

func completeNativeBridgePut(name string, body []byte) (completeNativeOriginal, error) {
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return completeNativeOriginal{}, err
	}
	_, writeErr := file.Write(body)
	syncErr := file.Sync()
	closeErr := file.Close()
	if writeErr != nil {
		return completeNativeOriginal{}, writeErr
	}
	if syncErr != nil {
		return completeNativeOriginal{}, syncErr
	}
	if closeErr != nil {
		return completeNativeOriginal{}, closeErr
	}
	pin := completeNativeOriginal{name, int64(len(body)), finalProvenanceDigest(body)}
	_, err = finalProvenanceRead(name, finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256}, false)
	if err != nil {
		return completeNativeOriginal{}, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_WRITTEN_BYTES")
	}
	return pin, nil
}

func completeNativeBridgePython(config completeNativeBridgeConfiguration) (os.FileInfo, error) {
	if !filepath.IsAbs(config.PythonPath) || filepath.Clean(config.PythonPath) != config.PythonPath ||
		config.PythonPin.Bytes <= 0 || config.PythonPin.Bytes > completeNativeMemberLimit ||
		!finalProvenanceHex(config.PythonPin.SHA256, 64) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_INTERPRETER_SELECTION")
	}
	real, err := filepath.EvalSymlinks(config.PythonPath)
	info, statErr := os.Lstat(config.PythonPath)
	if err != nil || statErr != nil || real != config.PythonPath || !info.Mode().IsRegular() ||
		info.Mode()&0111 == 0 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_INTERPRETER_PATH")
	}
	if _, err := finalProvenanceRead(config.PythonPath, config.PythonPin, false); err != nil {
		return nil, err
	}
	return info, nil
}

func completeNativePrepareBridge(ctx context.Context, archive *completeNativeArchive,
	source *completeNativeSourceAuthority, config completeNativeBridgeConfiguration,
	directory string) (*completeNativeBridgeSession, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if runtime.GOOS == "windows" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_UNIX_SIGNAL_PROFILE_REQUIRED")
	}
	if archive == nil || source == nil || len(config.SourceFiles) < len(completeNativeBridgeRequiredSources) || len(config.SourceFiles) > len(source.Files) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_SOURCE_CLOSURE")
	}
	if err := completeNativeBridgeCanonicalDirectory(directory); err != nil {
		return nil, err
	}
	interpreter, err := completeNativeBridgePython(config)
	if err != nil {
		return nil, err
	}
	if err := archive.recheck(ctx); err != nil {
		return nil, err
	}
	bodies := map[string][]byte{}
	for _, name := range completeNativeBridgeRequiredSources {
		if _, present := config.SourceFiles[name]; !present {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_REQUIRED_SOURCE")
		}
	}
	// Parsers also read their original source/catalogue authorities at import
	// time. Additional files must be explicitly selected from the same complete
	// independently authenticated tree; no ambient checkout or directory scan
	// supplies a missing dependency.
	for name, pin := range config.SourceFiles {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		body, err := completeNativeSourceFile(archive, source, name, pin)
		if err != nil {
			return nil, err
		}
		bodies[name] = body
	}
	root, err := os.MkdirTemp(directory, "native-file-bridge-")
	if err != nil {
		return nil, err
	}
	session := &completeNativeBridgeSession{Root: root, SourceRoot: filepath.Join(root, "source"),
		BundleRoot: filepath.Join(root, "bundle"), Archive: archive, Source: source, Configuration: config,
		Pins: map[string]finalProvenanceFile{}, Identities: map[string]os.FileInfo{}, PythonIdentity: interpreter}
	// Keep all failed preparation directories as diagnostics. Never replace or
	// delete an original to make a subsequent invocation appear successful.
	for _, kind := range []string{"source", "bundle"} {
		base := filepath.Join(root, kind)
		if err := os.Mkdir(base, 0700); err != nil {
			return nil, err
		}
		selected := bodies
		if kind == "bundle" {
			selected = archive.Bytes
		}
		names := []string{}
		for name := range selected {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if !completeNativePath(name) {
				return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_MATERIALIZED_PATH")
			}
			full := filepath.Join(base, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
				return nil, err
			}
			pin, err := completeNativeBridgePut(full, selected[name])
			if err != nil {
				return nil, err
			}
			info, err := os.Lstat(full)
			if err != nil {
				return nil, err
			}
			session.Pins[full] = finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256}
			session.Identities[full] = info
		}
	}
	if err := session.recheck(ctx); err != nil {
		return nil, err
	}
	return session, nil
}

func (session *completeNativeBridgeSession) recheck(ctx context.Context) error {
	if session == nil || session.Archive == nil {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_SESSION")
	}
	if err := session.Archive.recheck(ctx); err != nil {
		return err
	}
	for _, base := range []string{session.SourceRoot, session.BundleRoot} {
		if err := completeNativeBridgeCanonicalDirectory(base); err != nil {
			return err
		}
		err := filepath.WalkDir(base, func(name string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			if _, present := session.Pins[name]; !present || entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_UNDECLARED_FILE")
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	for name, pin := range session.Pins {
		if err := ctx.Err(); err != nil {
			return err
		}
		prior, exists := session.Identities[name]
		now, err := os.Lstat(name)
		if !exists || err != nil || !now.Mode().IsRegular() || !os.SameFile(prior, now) ||
			prior.Size() != now.Size() || prior.Mode() != now.Mode() || !prior.ModTime().Equal(now.ModTime()) {
			return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_MATERIALIZED_IDENTITY_CHANGED")
		}
		if _, err := finalProvenanceRead(name, pin, false); err != nil {
			return err
		}
	}
	interpreter, err := completeNativeBridgePython(session.Configuration)
	if err != nil {
		return err
	}
	if !os.SameFile(session.PythonIdentity, interpreter) ||
		session.PythonIdentity.Size() != interpreter.Size() ||
		session.PythonIdentity.Mode() != interpreter.Mode() ||
		!session.PythonIdentity.ModTime().Equal(interpreter.ModTime()) {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_INTERPRETER_CHANGED")
	}
	return ctx.Err()
}

type completeNativeBridgeStream struct {
	file     *os.File
	count    int64
	overflow bool
	cancel   context.CancelFunc
}

func (writer *completeNativeBridgeStream) Write(body []byte) (int, error) {
	remaining := completeNativeBridgeStreamLimit - writer.count
	if int64(len(body)) > remaining {
		writer.overflow = true
		writer.cancel()
		if remaining > 0 {
			n, err := writer.file.Write(body[:remaining])
			writer.count += int64(n)
			if err != nil {
				return n, err
			}
			return n, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_STREAM_LIMIT")
		}
		return 0, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_STREAM_LIMIT")
	}
	n, err := writer.file.Write(body)
	writer.count += int64(n)
	return n, err
}

// -I isolates environment and user packages; -S prevents site hooks; -B keeps
// the exact source closure unchanged. Only the authenticated module directory
// is added to the otherwise isolated standard-library search path.
const completeNativeBridgeBootstrap = "import runpy,sys; p=sys.argv[1]; sys.path.insert(0,p); sys.argv=sys.argv[2:]; runpy.run_path(sys.argv[0],run_name='__main__')"

func completeNativeBridgeResult(command string, request, output map[string]any) error {
	if command != "materials" && command != "replay" {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_COMMAND")
	}
	kind := finalProvenanceString(request, "kind")
	if kind != "case" && kind != "dedicated53" {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_KIND")
	}
	schema := "cherri-native-complete-derived-materials/1"
	keys := []string{"schema", "kind", "sourceReceipt", "cases", "nativeExecution", "formalAcceptance"}
	if command == "replay" {
		schema = "cherri-native-complete-intake-bridge-replay/1"
		keys = []string{"schema", "kind", "sourceReceipt", "libraryBindings", "result", "nativeExecution", "formalAcceptance"}
	}
	if !completeNativeKeys(output, keys...) || finalProvenanceString(output, "schema") != schema ||
		finalProvenanceString(output, "kind") != finalProvenanceString(request, "kind") ||
		!completeNativeJSONEqual(output["sourceReceipt"], request["sourceReceipt"]) ||
		!finalProvenanceBool(output, "nativeExecution", false) ||
		!finalProvenanceBool(output, "formalAcceptance", false) {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_DERIVATIVE_OUTPUT_SCHEMA")
	}
	return nil
}

// Validate the same bounded JSON object that the isolated Python process reads.
// Go callers may construct nested descriptors as structs; descriptor validation
// operates on decoded JSON numbers/maps, with no field or value coercion.
func completeNativeBridgeDecodeObject(raw []byte) (map[string]any, error) {
	if len(raw) == 0 || int64(len(raw)) > completeNativeBridgeJSONLimit {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_JSON_BOUND")
	}
	value, err := completeNativeDecodeJSON(raw)
	if err != nil {
		return nil, err
	}
	object, okay := value.(map[string]any)
	if !okay {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_JSON_OBJECT")
	}
	return object, nil
}
func completeNativeBridgeWireRequest(request map[string]any) (map[string]any, []byte, error) {
	raw, err := completeNativeCanonicalASCIIJSON(request)
	if err != nil || len(raw) == 0 || int64(len(raw)) > completeNativeBridgeJSONLimit {
		return nil, nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_REQUEST_BOUND")
	}
	object, err := completeNativeBridgeDecodeObject(raw)
	if err != nil {
		return nil, nil, err
	}
	return object, raw, nil
}

func (session *completeNativeBridgeSession) invoke(ctx context.Context, command string,
	request map[string]any) (observation *completeNativeBridgeObservation, outcome error) {
	began := time.Now()
	if command != "materials" && command != "replay" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_COMMAND")
	}
	deadline, limited := ctx.Deadline()
	if !limited || time.Until(deadline) < completeNativeBridgeWhole {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_PARENT_BUDGET_ADMISSION")
	}
	whole, cancelWhole := context.WithDeadline(ctx, began.Add(completeNativeBridgeWhole))
	defer cancelWhole()
	if err := session.recheck(whole); err != nil {
		return nil, err
	}
	wireRequest, raw, err := completeNativeBridgeWireRequest(request)
	if err != nil {
		return nil, err
	}
	request = wireRequest
	if finalProvenanceString(request, "schema") != "cherri-native-complete-intake-bridge-request/1" ||
		finalProvenanceString(request, "bundleRoot") != session.BundleRoot ||
		finalProvenanceString(request, "sourceRoot") != session.SourceRoot ||
		!completeNativeJSONEqual(request["members"], session.Archive.Members) ||
		finalProvenanceString(finalProvenanceObject(request, "source"), "commitSha") != session.Source.Source.SHA ||
		finalProvenanceString(finalProvenanceObject(request, "source"), "treeSha") != session.Source.Source.Tree {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_AUTHENTICATED_REQUEST_ROOTS")
	}
	receipt, err := completeNativeOriginalObject(request["sourceReceipt"])
	if err != nil {
		return nil, err
	}
	sourceIdentity, err := completeNativeGoSourceContext(session.Archive, session.Source, receipt)
	if err != nil {
		return nil, err
	}
	if !completeNativeJSONEqual(request["source"], sourceIdentity) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_AUTHENTICATED_SOURCE_RECEIPT")
	}
	directory, err := os.MkdirTemp(session.Root, "invoke-"+command+"-")
	if err != nil {
		return nil, err
	}
	observation = &completeNativeBridgeObservation{Directory: directory, Originals: map[string]completeNativeOriginal{},
		Record: map[string]any{"schema": "cherri-complete-native-file-bridge-process/1", "status": "FAILED",
			"command": command, "startedAt": began.UTC().Format(time.RFC3339Nano), "wholeSeconds": 180,
			"childSeconds": 150, "closingReserveSeconds": 30, "source": session.Source.Source,
			"nativeExecution": false, "formalAcceptance": false}}
	defer func() {
		observation.Record["originals"] = observation.Originals
		observation.Record["finishedAt"] = time.Now().UTC().Format(time.RFC3339Nano)
		observation.Record["elapsedSeconds"] = time.Since(began).Seconds()
		if outcome != nil {
			observation.Record["failure"] = "COMPLETE_NATIVE_FILE_BRIDGE_REJECTED"
		}
		b, err := json.MarshalIndent(observation.Record, "", "  ")
		if err == nil {
			pin, putErr := completeNativeBridgePut(filepath.Join(directory, "process.original.json"), append(b, '\n'))
			if putErr == nil {
				observation.Originals["process"] = pin
			} else if outcome == nil {
				outcome = putErr
			}
		} else if outcome == nil {
			outcome = err
		}
	}()
	requestPath := filepath.Join(directory, "request.derived.json")
	requestPin, err := completeNativeBridgePut(requestPath, raw)
	if err != nil {
		return observation, err
	}
	observation.Originals["request"] = requestPin
	sourceBefore, err := json.MarshalIndent(session.Pins, "", "  ")
	if err != nil {
		return observation, err
	}
	beforePin, err := completeNativeBridgePut(filepath.Join(directory, "inputs.before.original.json"), sourceBefore)
	if err != nil {
		return observation, err
	}
	observation.Originals["inputsBefore"] = beforePin
	childEnd := began.Add(completeNativeBridgeWhole - completeNativeBridgeReserve)
	if !time.Now().Before(childEnd) {
		return observation, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_CHILD_ADMISSION")
	}
	child, cancelChild := context.WithDeadline(whole, childEnd)
	defer cancelChild()
	outputPath := filepath.Join(directory, "output.derived.json")
	qa := filepath.Join(session.SourceRoot, "tools", "shortcuts-simulator-qa")
	argv := []string{session.Configuration.PythonPath, "-I", "-S", "-B", "-c", completeNativeBridgeBootstrap,
		qa, filepath.Join(session.SourceRoot, filepath.FromSlash(completeNativeBridgePath)),
		command, "--request", requestPath, "--output", outputPath}
	cmd := exec.CommandContext(child, argv[0], argv[1:]...)
	cmd.Dir = directory
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8", "LC_ALL=C.UTF-8"}
	configureEditorProductionProcess(cmd)
	stdoutPath, stderrPath := filepath.Join(directory, "stdout.original"), filepath.Join(directory, "stderr.original")
	outFile, err := os.OpenFile(stdoutPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return observation, err
	}
	errFile, err := os.OpenFile(stderrPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		outFile.Close()
		return observation, err
	}
	out := &completeNativeBridgeStream{file: outFile, cancel: cancelChild}
	diagnostic := &completeNativeBridgeStream{file: errFile, cancel: cancelChild}
	cmd.Stdout = out
	cmd.Stderr = diagnostic
	observation.Record["argv"] = argv
	startErr := cmd.Start()
	var ownershipErr, waitErr error
	owned := false
	if startErr == nil {
		ownershipErr = completeNativeBridgeVerifyGroup(cmd.Process.Pid)
		owned = ownershipErr == nil
		observation.Record["pid"] = cmd.Process.Pid
		observation.Record["pgid"] = cmd.Process.Pid
		observation.Record["ownershipVerified"] = owned
		startedRaw, _ := json.MarshalIndent(observation.Record, "", "  ")
		pin, writeErr := completeNativeBridgePut(filepath.Join(directory, "process.started.original.json"), startedRaw)
		if writeErr == nil {
			observation.Originals["started"] = pin
		}
		if ownershipErr != nil || writeErr != nil {
			cancelChild()
			if writeErr != nil {
				ownershipErr = writeErr
			}
		}
		waitErr = cmd.Wait()
	}
	outSync, errSync := outFile.Sync(), errFile.Sync()
	outClose, errClose := outFile.Close(), errFile.Close()
	exit := -1
	if cmd.ProcessState != nil {
		exit = cmd.ProcessState.ExitCode()
	}
	observation.Record["exitCode"] = exit
	observation.Record["timedOut"] = child.Err() != nil
	observation.Record["stdoutOverflow"] = out.overflow
	observation.Record["stderrOverflow"] = diagnostic.overflow
	closed, closeErr := false, error(nil)
	if startErr == nil && owned {
		closed, closeErr = completeNativeBridgeGroupClosed(cmd.Process.Pid)
	}
	observation.Record["groupAbsentAfterWait"] = closed
	if startErr == nil && owned && !closed {
		// A surviving child would violate this file-only profile. Kill the owned
		// group for cleanup, but preserve the rejection even if cleanup succeeds.
		cleanupErr := cmd.Cancel()
		observation.Record["cleanupSignalSent"] = cleanupErr == nil
		afterCleanup, probeErr := completeNativeBridgeGroupClosed(cmd.Process.Pid)
		observation.Record["groupAbsentAfterCleanup"] = afterCleanup
		observation.Record["cleanupProbeSucceeded"] = probeErr == nil
	}
	streams := map[string][]byte{}
	for key, name := range map[string]string{"stdout": stdoutPath, "stderr": stderrPath} {
		file, readErr := os.Open(name)
		if readErr != nil {
			return observation, readErr
		}
		body, readErr := io.ReadAll(io.LimitReader(file, completeNativeBridgeStreamLimit+1))
		file.Close()
		if readErr != nil || int64(len(body)) > completeNativeBridgeStreamLimit {
			return observation, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_STREAM_READ")
		}
		streams[key] = body
		observation.Originals[key] = completeNativeOriginal{name, int64(len(body)), finalProvenanceDigest(body)}
	}
	if startErr != nil || ownershipErr != nil || waitErr != nil || exit != 0 || child.Err() != nil ||
		outSync != nil || errSync != nil || outClose != nil || errClose != nil ||
		out.overflow || diagnostic.overflow || !closed || closeErr != nil || len(streams["stderr"]) != 0 {
		return observation, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_PROCESS_FAILED")
	}
	if len(streams["stdout"]) > 4096 {
		return observation, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_DESCRIPTOR_BOUND")
	}
	descriptor, err := decodeNativeEncodingObject(streams["stdout"])
	if err != nil {
		return observation, err
	}
	pin, err := completeNativeOriginalObject(descriptor)
	if err != nil || pin.Path != outputPath || pin.Bytes <= 0 || pin.Bytes > completeNativeBridgeJSONLimit {
		return observation, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_OUTPUT_DESCRIPTOR")
	}
	outputRaw, err := completeNativeReadPinned(outputPath, finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256}, completeNativeBridgeJSONLimit)
	if err != nil {
		return observation, err
	}
	output, err := completeNativeBridgeDecodeObject(outputRaw)
	if err != nil {
		return observation, err
	}
	if err := completeNativeBridgeResult(command, request, output); err != nil {
		return observation, err
	}
	afterRequest, err := completeNativeReadPinned(requestPath, finalProvenanceFile{Bytes: requestPin.Bytes, SHA256: requestPin.SHA256}, completeNativeBridgeJSONLimit)
	if err != nil || !bytes.Equal(afterRequest, raw) {
		return observation, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_REQUEST_CHANGED")
	}
	if err := session.recheck(whole); err != nil {
		return observation, err
	}
	afterPin, err := completeNativeBridgePut(filepath.Join(directory, "inputs.after.original.json"), sourceBefore)
	if err != nil {
		return observation, err
	}
	observation.Originals["inputsAfter"] = afterPin
	if err := whole.Err(); err != nil {
		return observation, err
	}
	observation.Output = output
	observation.OutputOriginal = pin
	observation.Originals["output"] = pin
	observation.Record["status"] = "PASS_FILE_ONLY_DERIVATION"
	observation.Record["originals"] = observation.Originals
	return observation, nil
}
