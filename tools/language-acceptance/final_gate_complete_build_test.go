package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
	"testing"
	"time"
)

// Synthetic parser controls only: no provider request, Git/Swift/Python command,
// native build, signing, test, simulator or private product acquisition occurs.
// The path inventory is the actual 29-path Receiver project; fixture file bodies
// and process records are explicitly synthetic. The external Git tree is rebuilt
// from those bodies instead of trusting a result's sourceUnchanged flag.
var completeNativeBuildTestProjectNames = []string{
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/Info.plist",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeEngineBridge.h",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeEngineValues.h",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeEngineValues.m",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeStoredWorkflowEngine.m",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeTestActionProvider.h",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeTestActionProvider.m",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/ReceiverApp.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/TriggerAutomationEventReceiver.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/TriggerNotificationFixture.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/CallbackPayloadDiagnostics.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/DebugLabelPreviewPolicy.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/DifferentialImportTiming.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/EditorForegroundRecovery.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/EvidenceGeometry.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/ImportSheetSelection.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/LibraryForegroundGate.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/PrimaryNoInputLaunch.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/Shared/QATriggerAutomationEventContract.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/CherriDifferentialBatchUITests.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/CherriSimulatorQAUITests.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/DebugLabelPreviewObserver.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/QAImportedShortcutObserver.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/TriggerAutomationEventContractTests.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/TriggerEntityFixtureProfile.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/TriggerEntityFixtureProfileTests.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/TriggerImportedShortcutInspectionUITests.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/UITests/TriggerNotificationPermissionUITests.swift",
	"tools/shortcuts-simulator-qa/XcodeProject/project.yml",
}

type completeNativeBuildTestFixture struct {
	archive   *completeNativeArchive
	authority *completeNativeSourceAuthority
	selection completeNativeBuildSelection
}

func completeNativeBuildTestStamp(seconds float64) string {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).
		Add(time.Duration(seconds * float64(time.Second))).Format(time.RFC3339Nano)
}

func completeNativeBuildTestPut(bodies map[string][]byte, name string, raw []byte) completeNativeOriginal {
	bodies[name] = append([]byte(nil), raw...)
	return completeNativeOriginal{name, int64(len(raw)), finalProvenanceDigest(raw)}
}

func completeNativeBuildTestObject(t *testing.T, bodies map[string][]byte, pin completeNativeOriginal) map[string]any {
	t.Helper()
	object, err := decodeNativeEncodingObject(bodies[pin.Path])
	if err != nil {
		t.Fatal("synthetic original must be strict JSON", pin.Path, err)
	}
	return object
}

func completeNativeBuildTestDescriptor(pin completeNativeOriginal, absolute string) map[string]any {
	return map[string]any{"path": absolute, "bytes": pin.Bytes, "sha256": pin.SHA256}
}

// Reconstruct every Git directory from actual synthetic blob bytes, without Git.
// The ordinary source-authority parser supplies the independent Merkle check.
func completeNativeBuildTestAuthority(t *testing.T, commit string, content map[string][]byte) *completeNativeSourceAuthority {
	t.Helper()
	files, provider := map[string]any{}, map[string]map[string]any{}
	directories := map[string]bool{"": true}
	for name, raw := range content {
		blob := githubObjectSHA("blob", raw)
		files[name] = map[string]any{"mode": "100644", "gitBlob": blob, "bytes": len(raw), "sha256": finalProvenanceDigest(raw)}
		provider[name] = map[string]any{"path": name, "mode": "100644", "type": "blob", "sha": blob, "size": len(raw),
			"url": "https://api.github.com/repos/davidpovarsky/cherri/git/blobs/" + blob}
		for d := path.Dir(name); d != "."; d = path.Dir(d) {
			directories[d] = true
		}
	}
	dirs := []string{}
	for d := range directories {
		dirs = append(dirs, d)
	}
	depth := func(s string) int {
		if s == "" {
			return 0
		}
		return strings.Count(s, "/") + 1
	}
	sort.Slice(dirs, func(i, j int) bool {
		if depth(dirs[i]) != depth(dirs[j]) {
			return depth(dirs[i]) > depth(dirs[j])
		}
		return dirs[i] < dirs[j]
	})
	ids := map[string]string{}
	for _, dir := range dirs {
		entries := [][3]string{}
		for name, row := range provider {
			parent := path.Dir(name)
			if parent == "." {
				parent = ""
			}
			if parent != dir {
				continue
			}
			mode := row["mode"].(string)
			if mode == "040000" {
				mode = "40000"
			}
			entries = append(entries, [3]string{mode, path.Base(name), row["sha"].(string)})
		}
		sort.Slice(entries, func(i, j int) bool {
			key := func(e [3]string) string {
				if e[0] == "40000" {
					return e[1] + "/"
				}
				return e[1]
			}
			return key(entries[i]) < key(entries[j])
		})
		var body bytes.Buffer
		for _, entry := range entries {
			raw, err := hex.DecodeString(entry[2])
			if err != nil || len(raw) != 20 {
				t.Fatal("synthetic Git object", err)
			}
			fmt.Fprintf(&body, "%s %s%c", entry[0], entry[1], byte(0))
			body.Write(raw)
		}
		ids[dir] = githubObjectSHA("tree", body.Bytes())
		if dir != "" {
			provider[dir] = map[string]any{"path": dir, "mode": "040000", "type": "tree", "sha": ids[dir],
				"url": "https://api.github.com/repos/davidpovarsky/cherri/git/trees/" + ids[dir]}
		}
	}
	paths := []string{}
	for name := range provider {
		paths = append(paths, name)
	}
	sort.Strings(paths)
	rows := []any{}
	for _, name := range paths {
		rows = append(rows, provider[name])
	}
	source := finalProvenanceSource{Repository: "davidpovarsky/cherri", SHA: commit, Tree: ids[""]}
	inventory := map[string]any{"schema": "cherri-complete-native-source-authority/1", "repository": source.Repository,
		"commit": source.SHA, "tree": source.Tree, "files": files}
	tree := map[string]any{"sha": source.Tree, "url": "https://api.github.com/repos/davidpovarsky/cherri/git/trees/" + source.Tree,
		"truncated": false, "tree": rows}
	authority, err := completeNativeSourceAuthorityFromOriginals(context.Background(), source,
		completeNativeTestJSON(t, inventory), completeNativeTestJSON(t, tree))
	if err != nil {
		t.Fatal("coherent synthetic full source authority", err)
	}
	return authority
}

func completeNativeBuildTestSource(t *testing.T, bodies map[string][]byte, authority *completeNativeSourceAuthority,
	repo string, critical []string, phase string, when float64) completeNativeSourceProof {
	t.Helper()
	// Reuse the source-proof controls' exact nine-group original shape. Rebind
	// all source bytes, argv, output streams and phase times to this build.
	base := completeNativeSourceTestFixtureNew(t, "positive", 0)
	sourceReport, err := base.archive.object(base.proof.Report)
	if err != nil {
		t.Fatal(err)
	}
	entries := []any{}
	for _, name := range critical {
		row := authority.Files[name].(map[string]any)
		entries = append(entries, map[string]any{"path": name, "bytes": row["bytes"], "sha256": row["sha256"]})
	}
	snapshot := map[string]any{"commit": authority.Source.SHA, "tree": authority.Source.Tree,
		"completeTrackedSource": true, "files": authority.Files,
		"criticalSource": map[string]any{"commit": authority.Source.SHA, "tree": authority.Source.Tree, "sourceClean": true, "files": entries}}
	proof := completeNativeSourceProof{
		Snapshot: completeNativeBuildTestPut(bodies, "build/"+phase+"/snapshot.original.json", completeNativeTestJSON(t, snapshot)),
		Commands: map[string]completeNativeSourceCommandOriginals{},
	}
	names := []string{}
	for name := range authority.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	var indexRaw, treeRaw bytes.Buffer
	for _, name := range names {
		row := authority.Files[name].(map[string]any)
		fmt.Fprintf(&indexRaw, "H %s%c", name, byte(0))
		fmt.Fprintf(&treeRaw, "%s blob %s\t%s%c", row["mode"], row["gitBlob"], name, byte(0))
	}
	rows := []any{}
	for i, value := range finalProvenanceArray(sourceReport, "processes") {
		row := completeNativeTestClone(t, value.(map[string]any))
		label := row["label"].(string)
		argv := row["argv"].([]any)
		for j, a := range argv {
			if a == base.repository {
				argv[j] = repo
			}
		}
		if label == "tree" {
			argv[len(argv)-1] = authority.Source.SHA
		}
		begin := when + 0.1 + float64(i)*0.35
		execution := 1000.0 + when
		if i >= 5 {
			begin = when + 2.1 + float64(i-5)*0.35
			execution += 100
		}
		row["executionDeadlineMonotonic"], row["cleanupDeadlineMonotonic"] = execution, execution+2
		stdout := []byte{}
		switch label {
		case "identity":
			stdout = []byte(authority.Source.SHA + "\n" + authority.Source.Tree + "\n" + repo + "\n.git/info/grafts\n.git/objects/info/alternates\n")
		case "identity-after":
			stdout = []byte(authority.Source.SHA + "\n" + authority.Source.Tree + "\n")
		case "index-flags", "index-flags-after":
			stdout = indexRaw.Bytes()
		case "tree":
			stdout = treeRaw.Bytes()
		}
		folder := "build/" + phase + "/" + label + "/"
		outPin := completeNativeBuildTestPut(bodies, folder+"stdout.original", stdout)
		errPin := completeNativeBuildTestPut(bodies, folder+"stderr.original", nil)
		process := row["process"].(map[string]any)
		process["startedAt"], process["finishedAt"] = completeNativeBuildTestStamp(begin), completeNativeBuildTestStamp(begin+0.1)
		process["stdout"] = map[string]any{"bytes": outPin.Bytes, "sha256": outPin.SHA256, "eof": true, "overflow": false}
		process["stderr"] = map[string]any{"bytes": errPin.Bytes, "sha256": errPin.SHA256, "eof": true, "overflow": false}
		start, err := base.archive.object(base.proof.Commands[label].Started)
		if err != nil {
			t.Fatal(err)
		}
		start["startedAt"] = process["startedAt"]
		record := map[string]any{}
		for k, v := range row {
			if k != "label" && k != "receipt" {
				record[k] = v
			}
		}
		proof.Commands[label] = completeNativeSourceCommandOriginals{
			Record:   completeNativeBuildTestPut(bodies, folder+"process.original.json", completeNativeTestJSON(t, record)),
			Started:  completeNativeBuildTestPut(bodies, folder+"process-started.original.json", completeNativeTestJSON(t, start)),
			Finished: completeNativeBuildTestPut(bodies, folder+"process-finished.original.json", completeNativeTestJSON(t, process)),
			Stdout:   outPin, Stderr: errPin,
		}
		rows = append(rows, row)
	}
	sourceReport["commit"], sourceReport["repo"] = authority.Source.SHA, repo
	sourceReport["startedUTC"], sourceReport["metadataCompletedUTC"], sourceReport["completedUTC"] =
		completeNativeBuildTestStamp(when), completeNativeBuildTestStamp(when+2), completeNativeBuildTestStamp(when+4)
	sourceReport["sourceFiles"], sourceReport["criticalFiles"] = len(authority.Files), len(critical)
	sourceReport["snapshotSHA256"], sourceReport["processes"] = proof.Snapshot.SHA256, rows
	proof.Report = completeNativeBuildTestPut(bodies, "build/"+phase+"/report.original.json", completeNativeTestJSON(t, sourceReport))
	return proof
}

func completeNativeBuildTestCaptured(t *testing.T, bodies map[string][]byte, label string, argv []string, seconds int64,
	begin, duration float64, stdout, stderr []byte) (map[string]any, map[string]completeNativeOriginal) {
	t.Helper()
	prefix := "processes/" + label + "/"
	pins := map[string]completeNativeOriginal{}
	for name, raw := range map[string][]byte{"stdout.original": stdout, "stderr.original": stderr} {
		pins[prefix+name] = completeNativeBuildTestPut(bodies, "build/"+prefix+name, raw)
	}
	outPin, errPin := pins[prefix+"stdout.original"], pins[prefix+"stderr.original"]
	empty := map[string]any{"bytes": 0, "sha256": finalProvenanceDigest(nil), "eof": false, "overflow": false}
	start := map[string]any{"startedAt": completeNativeBuildTestStamp(begin), "stdin": "DEVNULL", "pid": 500 + int(begin),
		"returnCodeObserved": nil, "cleanupGroupSignalSent": false, "cleanupParentReaped": true,
		"groupPresentAfterCleanup": nil, "groupBeforeCleanup": nil, "groupAfterCleanup": nil, "cleanupGroupSignal": nil,
		"stdout": completeNativeTestClone(t, empty), "stderr": completeNativeTestClone(t, empty)}
	absent := map[string]any{"state": "ABSENT", "present": false, "errno": nil}
	process := map[string]any{"startedAt": completeNativeBuildTestStamp(begin), "finishedAt": completeNativeBuildTestStamp(begin + duration),
		"stdin": "DEVNULL", "pid": start["pid"], "returnCodeObserved": 0, "cleanupGroupSignalSent": false,
		"cleanupParentReaped": true, "groupPresentAfterCleanup": false,
		"groupBeforeCleanup": completeNativeTestClone(t, absent), "groupAfterCleanup": completeNativeTestClone(t, absent),
		"cleanupGroupSignal": map[string]any{"state": "ABSENT", "signalSent": false, "errno": nil},
		"stdout":             map[string]any{"bytes": outPin.Bytes, "sha256": outPin.SHA256, "eof": true, "overflow": false},
		"stderr":             map[string]any{"bytes": errPin.Bytes, "sha256": errPin.SHA256, "eof": true, "overflow": false}}
	row := map[string]any{"label": label, "argv": argv,
		"observation": map[string]any{"result": "PASS", "exitCode": 0, "elapsedMs": int64(duration * 1000)},
		"process":     process, "declaredSeconds": seconds, "executionDeadlineMonotonic": 1000 + begin + duration,
		"cleanupDeadlineMonotonic": 1008 + begin + duration, "firstInterruption": nil}
	for name, value := range map[string]any{"result.original.json": row, "started.original.json": start, "finished.original.json": process} {
		pins[prefix+name] = completeNativeBuildTestPut(bodies, "build/"+prefix+name, completeNativeTestJSON(t, value))
	}
	return row, pins
}

func completeNativeBuildTestProducts(productRoot, receiver string) (map[string]any, map[string]any, []byte) {
	// These are tiny synthetic inventory members. The decoder must not claim
	// that inventories imply custody of the real application executable bodies.
	runner := "Debug-iphonesimulator/CherriSimulatorQAUITests-Runner.app/"
	prefix := "Debug-iphonesimulator/CherriSimulatorQAReceiver.app/"
	content := map[string][]byte{
		runner + "Info.plist":                      []byte("synthetic runner Info\n"),
		runner + "CherriSimulatorQAUITests-Runner": []byte("synthetic runner executable\n"),
		prefix + "Info.plist":                      []byte("synthetic receiver Info\n"),
		prefix + "CherriSimulatorQAReceiver":       []byte("synthetic receiver executable\n"),
		prefix + "libFixture.dylib":                []byte("synthetic root dynamic image\n"),
		prefix + "Frameworks/Nested.dylib":         []byte("synthetic nested non-root image\n"),
	}
	files := map[string]any{}
	total := int64(0)
	for name, raw := range content {
		files[name] = map[string]any{"bytes": len(raw), "sha256": finalProvenanceDigest(raw), "mode": "0o644"}
		total += int64(len(raw))
	}
	xct := []byte("<?xml version=\"1.0\"?><plist version=\"1.0\"><dict><key>__xctestrun_metadata__</key><dict><key>FormatVersion</key><integer>2</integer></dict></dict></plist>\n")
	products := map[string]any{"xctestrunSHA256": finalProvenanceDigest(xct), "actualProductRoot": productRoot,
		"files": files, "bytes": total, "scope": "current products at observation time; original build identity separately verified"}
	images := map[string]any{}
	for _, name := range []string{"CherriSimulatorQAReceiver", "libFixture.dylib"} {
		row := files[prefix+name].(map[string]any)
		images[name] = map[string]any{"bytes": row["bytes"], "sha256": row["sha256"]}
	}
	image := map[string]any{"bundlePath": receiver, "bundleIdentifier": "org.cherrilang.qa.Receiver",
		"executable": "CherriSimulatorQAReceiver", "infoPlistSHA256": files[prefix+"Info.plist"].(map[string]any)["sha256"],
		"images": images}
	return products, image, xct
}

func completeNativeBuildTestFixtureNew(t *testing.T, fault string, target int, additionalSource ...map[string][]byte) completeNativeBuildTestFixture {
	t.Helper()
	fullProject := strings.HasPrefix(fault, "full_project/")
	fault = strings.TrimPrefix(fault, "full_project/")
	previous, _, bound := completeNativeTestBoundInvocation(t, "build", "")
	bodies := map[string][]byte{}
	for name, pin := range previous.Members {
		raw, err := previous.original(completeNativeOriginal{name, pin.Bytes, pin.SHA256})
		if err != nil {
			t.Fatal(err)
		}
		bodies[name] = append([]byte(nil), raw...)
	}
	put := func(name string, raw []byte) completeNativeOriginal {
		return completeNativeBuildTestPut(bodies, name, raw)
	}
	object := func(pin completeNativeOriginal) map[string]any { return completeNativeBuildTestObject(t, bodies, pin) }
	custody := bound.Custody
	outerPlan, outerResult := object(custody.InvocationPlan), object(custody.InvocationResult)
	repo := finalProvenanceString(outerPlan, "repo")
	root := "/Users/m1/test-only-build"
	content := map[string][]byte{}
	for name, pin := range map[string]completeNativeOriginal{
		"native_complete_sentinel_launcher.py": bound.LauncherTemplate,
		"native_complete_case_job.py":          custody.OuterSource,
		"native_complete_harness_build.py":     custody.Inputs["ownerSource"],
		"project_prerequisite_observation.py":  custody.Inputs["helperSource"],
	} {
		content["tools/shortcuts-simulator-qa/"+name] = bodies[pin.Path]
	}
	for _, name := range []string{"source_binding_observation.py", "function_envelope_observer.py", "native_complete_cohort_bundle.py"} {
		content["tools/shortcuts-simulator-qa/"+name] = []byte("# synthetic source pin, never imported: " + name + "\n")
	}
	for _, name := range completeNativeBuildTestProjectNames {
		content[name] = []byte("// synthetic project input: " + name + "\n")
	}
	if fault == "authority_thirtieth_project" {
		content[completeNativeBuildProject+"unexpected.swift"] = []byte("// unselected thirtieth input\n")
	}
	if fullProject && fault == "project_manifest_missing" {
		delete(content, completeNativeBuildProject+"project.yml")
	}
	// The case fixture may supply real additional helper/controller source bodies
	// before this single complete Merkle authority and both source proofs exist.
	if len(additionalSource) > 1 {
		t.Fatal("at most one additional source map is permitted")
	}
	if len(additionalSource) == 1 {
		for name, raw := range additionalSource[0] {
			content[name] = append([]byte(nil), raw...)
		}
	}
	authority := completeNativeBuildTestAuthority(t, custody.SourceCommitSHA, content)
	projectNames := []string{}
	projects := map[string]any{}
	for name, row := range authority.Files {
		if strings.HasPrefix(name, completeNativeBuildProject) {
			projectNames = append(projectNames, name)
			projects[name] = row
		}
	}
	sort.Strings(projectNames)
	originals := map[string]completeNativeOriginal{}
	retain := func(name string, raw []byte) completeNativeOriginal {
		pin := put("build/"+name, raw)
		originals[name] = pin
		return pin
	}
	plan := map[string]any{
		"schema": "cherri-native-complete-harness-plan/1", "repo": repo, "root": root,
		"source":        map[string]any{"commitSha": authority.Source.SHA, "treeSha": authority.Source.Tree},
		"projectInputs": projects,
	}
	tools := map[string]string{"macStorageTool": "/Users/m1/.local/bin/mac-storage",
		"macStorageImplementation": "/Users/m1/.local/lib/mac_storage.py", "xcodegenTool": "/opt/homebrew/bin/xcodegen",
		"pythonTool": finalProvenanceString(finalProvenanceObject(outerPlan, "pythonExecutable"), "path")}
	for key, absolute := range tools {
		raw := []byte("synthetic tool pin, never executed: " + key + "\n")
		if key == "pythonTool" {
			raw = bodies[custody.Inputs["pythonExecutable"].Path]
		}
		pin := retain(key+".original", raw)
		plan[key] = completeNativeBuildTestDescriptor(pin, absolute)
	}
	retain("owner.original.py", bodies[custody.Inputs["ownerSource"].Path])
	for _, name := range projectNames {
		retain("project-inputs/"+strings.TrimPrefix(name, completeNativeBuildProject), content[name])
	}
	retain("compiled-inputs.actual.original.json", completeNativeTestJSON(t, projects))
	profile, err := decodeNativeEncodingObject([]byte(completeNativeBuildProfileJSON))
	if err != nil {
		t.Fatal(err)
	}
	managed := map[string]any{"workspace": root + "/project-inputs", "project": "CherriSimulatorQAReceiver",
		"profile": "complete149-receiver", "derived": "/Users/m1/caches/managed/derived/" + strings.Repeat("a", 24),
		"sources":  "/Users/m1/caches/managed/sources/" + strings.Repeat("b", 24),
		"packages": "/Users/m1/caches/managed/packages/" + strings.Repeat("c", 24)}
	managedPin := retain("managed-plan.original.json", completeNativeTestJSON(t, managed))
	productRoot := managed["derived"].(string) + "/Build/Products"
	receiver := productRoot + "/Debug-iphonesimulator/CherriSimulatorQAReceiver.app"
	runner := productRoot + "/Debug-iphonesimulator/CherriSimulatorQAUITests-Runner.app"
	products, image, xct := completeNativeBuildTestProducts(productRoot, receiver)
	productPin := retain("build-products.original.json", completeNativeTestJSON(t, products))
	imagePin := retain("receiver-image.original.json", completeNativeTestJSON(t, image))
	retain("xctestrun.original", xct)
	critical := append([]string{}, projectNames...)
	critical = append(critical, "tools/shortcuts-simulator-qa/project_prerequisite_observation.py",
		"tools/shortcuts-simulator-qa/source_binding_observation.py", "tools/shortcuts-simulator-qa/function_envelope_observer.py",
		"tools/shortcuts-simulator-qa/native_complete_harness_build.py", "tools/shortcuts-simulator-qa/native_complete_cohort_bundle.py")
	before := completeNativeBuildTestSource(t, bodies, authority, repo, critical, "source-before", 6)
	after := completeNativeBuildTestSource(t, bodies, authority, repo, critical, "source-after", 49)
	// Include the entire actual-shaped source roots in build custody, not only
	// their summary pins. They remain separately selected for source validation.
	for name, raw := range bodies {
		if strings.HasPrefix(name, "build/source-") {
			originals[strings.TrimPrefix(name, "build/")] = completeNativeOriginal{name, int64(len(raw)), finalProvenanceDigest(raw)}
		}
	}
	common := []string{"--workspace", root + "/project-inputs", "--project", "CherriSimulatorQAReceiver", "--profile", "complete149-receiver"}
	for _, name := range projectNames {
		common = append(common, "--dependency-file", root+"/project-inputs/"+strings.TrimPrefix(name, completeNativeBuildProject))
	}
	managedArgs := append([]string{tools["macStorageTool"], "plan"}, common...)
	buildArgs := append(append([]string{tools["macStorageTool"], "build"}, common...), "--need-gib", "1", "--margin-gib", "2", "--",
		"build-for-testing", "-project", root+"/project-inputs/CherriSimulatorQA.xcodeproj", "-scheme", "CherriSimulatorQAReceiver",
		"-destination", "generic/platform=iOS Simulator", "CODE_SIGNING_ALLOWED=YES", "CODE_SIGNING_REQUIRED=NO", "CODE_SIGN_IDENTITY=-")
	specs := []struct {
		label           string
		argv            []string
		seconds         int64
		begin, duration float64
		stdout          []byte
	}{
		{"memory-admission", []string{"/usr/bin/vm_stat"}, 5, 4, 0.1, []byte("Mach Virtual Memory Statistics: synthetic parser fixture\n")},
		{"xcode-version", []string{"/usr/bin/xcodebuild", "-version"}, 15, 5, 0.1, []byte("Xcode 27.0\nBuild version SYNTHETIC\n")},
		{"managed-plan", managedArgs, 20, 13, 0.1, bodies[managedPin.Path]},
		{"xcodegen", []string{tools["xcodegenTool"], "generate", "--spec", root + "/project-inputs/project.yml"}, 30, 14, 0.1, []byte("synthetic generated project observation\n")},
		{"xcodebuild", buildArgs, 600, 15, 30, []byte("synthetic build record; no build was run\n")},
		{"codesign-verify-receiver", []string{"/usr/bin/codesign", "--verify", "--deep", "--strict", receiver}, 20, 46, 0.1, nil},
		{"codesign-verify-runner", []string{"/usr/bin/codesign", "--verify", "--deep", "--strict", runner}, 20, 47, 0.1, nil},
	}
	rows := []any{}
	for i, spec := range specs {
		stdout, stderr := spec.stdout, []byte{}
		if i == target && fault == "retained_stderr" {
			stderr = []byte("synthetic complete warning\n")
		}
		if i == target && fault == "wrong_xcode_stdout" {
			stdout = []byte("Xcode 26.4\n")
		}
		if i == target && fault == "wrong_managed_stdout" {
			stdout = []byte("{}\n")
		}
		row, pins := completeNativeBuildTestCaptured(t, bodies, spec.label, spec.argv, spec.seconds, spec.begin, spec.duration, stdout, stderr)
		for name, pin := range pins {
			originals[name] = pin
		}
		if i == target {
			process := row["process"].(map[string]any)
			switch fault {
			case "command_argv":
				row["argv"] = append(append([]string{}, spec.argv...), "--unreviewed")
			case "command_reordered_dependency":
				changed := append([]string{}, spec.argv...)
				// The two dependency values are distinct original paths.
				changed[9], changed[11] = changed[11], changed[9]
				row["argv"] = changed
			case "command_declared_extension":
				row["declaredSeconds"] = spec.seconds + 1
			case "command_cleanup_one_second":
				row["cleanupDeadlineMonotonic"] = row["executionDeadlineMonotonic"].(float64) + 1
			case "command_interruption":
				row["firstInterruption"] = "SIGTERM"
			case "command_elapsed_extension":
				row["observation"].(map[string]any)["elapsedMs"] = spec.seconds*1000 + 1
			case "command_failed":
				row["observation"].(map[string]any)["result"] = "FAIL"
			case "command_unreaped":
				process["cleanupParentReaped"] = false
			case "command_unknown_group":
				process["groupAfterCleanup"] = map[string]any{"state": "PERMISSION_DENIED", "present": nil, "errno": 1}
			case "command_missing_eof":
				process["stdout"].(map[string]any)["eof"] = false
			case "command_stream_overflow":
				process["stderr"].(map[string]any)["overflow"] = true
			case "command_before_previous":
				process["startedAt"] = completeNativeBuildTestStamp(2)
			case "command_outside_result":
				process["finishedAt"] = completeNativeBuildTestStamp(65)
			}
			original := completeNativeTestClone(t, row)
			if fault == "command_record_changed" {
				original["declaredSeconds"] = spec.seconds + 1
			}
			originals["processes/"+spec.label+"/result.original.json"] = put("build/processes/"+spec.label+"/result.original.json", completeNativeTestJSON(t, original))
			finish := completeNativeTestClone(t, process)
			if fault == "command_finished_journal" {
				finish["pid"] = 9999
			}
			originals["processes/"+spec.label+"/finished.original.json"] = put("build/processes/"+spec.label+"/finished.original.json", completeNativeTestJSON(t, finish))
			if fault == "command_started_journal" {
				pin := originals["processes/"+spec.label+"/started.original.json"]
				start := object(pin)
				start["pid"] = 9999
				originals["processes/"+spec.label+"/started.original.json"] = put(pin.Path, completeNativeTestJSON(t, start))
			}
			if fault == "command_missing_original" {
				delete(originals, "processes/"+spec.label+"/started.original.json")
			}
		}
		rows = append(rows, row)
	}
	result := map[string]any{
		"schema": "cherri-native-complete-local-harness-build/1", "status": "BUILD_VALIDATED",
		"builtHarnessCommitSha": authority.Source.SHA, "builtHarnessTree": authority.Source.Tree,
		"executionLocation": "EXISTING_LOCAL_MAC", "error": nil, "firstInterruption": nil, "finalizationErrors": []any{},
		"profile": profile, "testsExecuted": false, "nativeInvocation": false, "compilerRebuilt": false,
		"sourceUnchanged": true, "toolsUnchanged": true, "copiedProjectInputsUnchanged": true,
		"freeBefore": int64(3) * 1024 * 1024 * 1024, "minimumDataFreeBytes": int64(512) * 1024 * 1024,
		"freeAfter": int64(512) * 1024 * 1024, "availableMemoryEstimateBytes": int64(2) * 1024 * 1024 * 1024,
		"startedAt": completeNativeBuildTestStamp(3), "completedAt": completeNativeBuildTestStamp(60), "elapsedSeconds": 57.0,
		"projectInputCount": 29, "managedPlan": managed, "managedPlanSHA256": managedPin.SHA256,
		"xctestrun": productRoot + "/CherriSimulatorQA_Synthetic.xctestrun", "receiverApp": receiver,
		"processes": rows, "xcodeVersion": string(specs[1].stdout),
		"sourceBeforeSHA256": before.Snapshot.SHA256, "sourceAfterSHA256": after.Snapshot.SHA256,
		"productInventory": map[string]any{"bytes": productPin.Bytes, "sha256": productPin.SHA256},
		"receiverImage":    map[string]any{"bytes": imagePin.Bytes, "sha256": imagePin.SHA256},
		"productFiles":     len(products["files"].(map[string]any)), "productBytes": products["bytes"],
	}
	if fullProject {
		result["projectInputCount"] = len(projectNames)
	}
	switch fault {
	case "plan_schema":
		plan["schema"] = "unreviewed/1"
	case "plan_extra":
		plan["assumedSource"] = true
	case "plan_tree":
		plan["source"].(map[string]any)["treeSha"] = strings.Repeat("d", 40)
	case "plan_nested_root":
		plan["root"] = repo + "/build"
	case "profile_whole":
		profile["wholeSeconds"] = 781
	case "profile_build":
		profile["buildSeconds"] = 601
	case "profile_cleanup":
		profile["cleanupSeconds"] = 1
	case "profile_closing":
		profile["closingReserveSeconds"] = 161
	case "profile_ram":
		profile["ramAdmissionBytes"] = int64(1024) * 1024 * 1024
	case "profile_extra":
		profile["waiver"] = true
	case "terminal_failed":
		result["status"] = "FAIL"
	case "terminal_error":
		result["error"] = "retained actual error"
	case "terminal_interruption":
		result["firstInterruption"] = "SIGTERM"
	case "terminal_finalization":
		result["finalizationErrors"] = []any{"retained finalization error"}
	case "terminal_missing_finalization":
		delete(result, "finalizationErrors")
	case "terminal_native":
		result["nativeInvocation"] = true
	case "terminal_tests":
		result["testsExecuted"] = true
	case "terminal_compiler_rebuilt":
		result["compilerRebuilt"] = true
	case "terminal_source_changed":
		result["sourceUnchanged"] = false
	case "terminal_tools_changed":
		result["toolsUnchanged"] = false
	case "terminal_copied_changed":
		result["copiedProjectInputsUnchanged"] = false
	case "capacity_admission":
		result["freeBefore"] = int64(3)*1024*1024*1024 - 1
	case "capacity_live":
		result["minimumDataFreeBytes"] = int64(512)*1024*1024 - 1
	case "capacity_after":
		result["freeAfter"] = int64(512)*1024*1024 - 1
	case "capacity_ram":
		result["availableMemoryEstimateBytes"] = int64(2)*1024*1024*1024 - 1
	case "whole_expired":
		result["elapsedSeconds"] = 780
	case "result_outside_child":
		result["completedAt"] = completeNativeBuildTestStamp(62)
	case "wrong_project_count":
		result["projectInputCount"] = 28
	case "project_stale_count":
		result["projectInputCount"] = 29
	case "project_boolean_count":
		result["projectInputCount"] = true
	case "project_fractional_count":
		result["projectInputCount"] = 32.5
	case "project_missing_plan_input", "project_extra_plan_input", "project_replaced_plan_input", "project_changed_plan_pin":
		changed := completeNativeTestClone(t, projects)
		selected := completeNativeBuildProject + "UITests/FreshTriggerFixtureProfile.swift"
		row := completeNativeTestClone(t, finalProvenanceObject(changed, selected))
		switch fault {
		case "project_missing_plan_input":
			delete(changed, selected)
		case "project_extra_plan_input":
			changed[completeNativeBuildProject+"UITests/Unselected.swift"] = row
		case "project_replaced_plan_input":
			delete(changed, selected)
			changed[completeNativeBuildProject+"UITests/Unselected.swift"] = row
		case "project_changed_plan_pin":
			row["sha256"] = strings.Repeat("e", 64)
			changed[selected] = row
		}
		plan["projectInputs"] = changed
	case "compiled_inputs_missing":
		changed := completeNativeTestClone(t, projects)
		delete(changed, projectNames[0])
		retain("compiled-inputs.actual.original.json", completeNativeTestJSON(t, changed))
	case "copied_input_changed":
		retain("project-inputs/"+strings.TrimPrefix(projectNames[0], completeNativeBuildProject), []byte("changed copied input\n"))
	case "copied_input_missing":
		delete(originals, "project-inputs/"+strings.TrimPrefix(projectNames[0], completeNativeBuildProject))
	case "owner_copy_changed":
		retain("owner.original.py", []byte("# not the actual selected child\n"))
	case "tool_copy_changed":
		retain("xcodegenTool.original", []byte("changed tool\n"))
	case "python_tool_other_path":
		plan["pythonTool"].(map[string]any)["path"] = "/opt/homebrew/other-python"
	case "managed_wrong_path":
		managed["derived"] = "/tmp/unmanaged-derived"
	case "managed_wrong_profile":
		managed["profile"] = "unreviewed"
	case "managed_wrong_hash":
		result["managedPlanSHA256"] = strings.Repeat("d", 64)
	case "wrong_receiver_path":
		result["receiverApp"] = "/Users/m1/foreign.app"
	case "wrong_xct_path":
		result["xctestrun"] = "/Users/m1/foreign.xctestrun"
	case "missing_group":
		result["processes"] = append(rows[:target:target], rows[target+1:]...)
	case "reordered_groups":
		swapped := append([]any{}, rows...)
		swapped[0], swapped[1] = swapped[1], swapped[0]
		result["processes"] = swapped
	case "missing_xct_original":
		delete(originals, "xctestrun.original")
	case "changed_xct_original":
		retain("xctestrun.original", []byte("changed configuration\n"))
	case "product_inventory_pin":
		result["productInventory"].(map[string]any)["sha256"] = strings.Repeat("d", 64)
	case "image_inventory_pin":
		result["receiverImage"].(map[string]any)["sha256"] = strings.Repeat("d", 64)
	case "wrong_product_count":
		result["productFiles"] = 1
	case "wrong_product_bytes":
		result["productBytes"] = 1
	case "source_result_pin":
		result["sourceAfterSHA256"] = strings.Repeat("d", 64)
	}

	if fault == "managed_wrong_path" || fault == "managed_wrong_profile" {
		managedPin = retain("managed-plan.original.json", completeNativeTestJSON(t, managed))
		result["managedPlanSHA256"] = managedPin.SHA256
		row := rows[2].(map[string]any)
		process := row["process"].(map[string]any)
		stdoutPin := retain("processes/managed-plan/stdout.original", bodies[managedPin.Path])
		process["stdout"] = map[string]any{"bytes": stdoutPin.Bytes, "sha256": stdoutPin.SHA256, "eof": true, "overflow": false}
		retain("processes/managed-plan/result.original.json", completeNativeTestJSON(t, row))
		retain("processes/managed-plan/finished.original.json", completeNativeTestJSON(t, process))
	}
	if strings.HasPrefix(fault, "source_before_") || strings.HasPrefix(fault, "source_after_") {
		phase, proof := "source-before", &before
		if strings.HasPrefix(fault, "source_after_") {
			phase, proof = "source-after", &after
		}
		if strings.HasSuffix(fault, "missing_command") {
			labels := []string{"identity", "clean", "replacements", "index-flags", "tree", "identity-after", "clean-after", "replacements-after", "index-flags-after"}
			delete(proof.Commands, labels[target])
		} else {
			snapshot := object(proof.Snapshot)
			switch {
			case strings.HasSuffix(fault, "changed_file"):
				files := snapshot["files"].(map[string]any)
				files[projectNames[0]].(map[string]any)["sha256"] = strings.Repeat("e", 64)
			case strings.HasSuffix(fault, "critical_order"):
				entries := snapshot["criticalSource"].(map[string]any)["files"].([]any)
				entries[0], entries[1] = entries[1], entries[0]
			case strings.HasSuffix(fault, "dirty"):
				snapshot["criticalSource"].(map[string]any)["sourceClean"] = false
			}
			proof.Snapshot = retain(phase+"/snapshot.original.json", completeNativeTestJSON(t, snapshot))
			report := object(proof.Report)
			report["snapshotSHA256"] = proof.Snapshot.SHA256
			proof.Report = retain(phase+"/report.original.json", completeNativeTestJSON(t, report))
			field := "sourceBeforeSHA256"
			if phase == "source-after" {
				field = "sourceAfterSHA256"
			}
			result[field] = proof.Snapshot.SHA256
		}
	}
	planRaw := completeNativeTestJSON(t, plan)
	retain("plan.original.json", planRaw)
	retain("profile.original.json", completeNativeTestJSON(t, profile))
	if fault == "plan_original_changed" {
		changed := completeNativeTestClone(t, plan)
		changed["schema"] = "not the actual selected plan"
		retain("plan.original.json", completeNativeTestJSON(t, changed))
	}
	if fault == "profile_original_changed" {
		changed := completeNativeTestClone(t, profile)
		changed["wholeSeconds"] = 781
		retain("profile.original.json", completeNativeTestJSON(t, changed))
	}
	resultPin := retain("result.original.json", completeNativeTestJSON(t, result))
	if fault == "result_copy_changed" {
		resultPin = put("independently-selected/build-result.original.json", bodies[resultPin.Path])
		changed := completeNativeTestClone(t, result)
		changed["status"] = "different retained copy"
		retain("result.original.json", completeNativeTestJSON(t, changed))
	}
	childOutput := map[string]any{"status": "BUILD_VALIDATED", "receipt": root + "/result.original.json",
		"bytes": resultPin.Bytes, "sha256": resultPin.SHA256, "nativeInvocation": false, "testsExecuted": false}
	switch fault {
	case "child_output_digest":
		childOutput["sha256"] = strings.Repeat("d", 64)
	case "child_output_path":
		childOutput["receipt"] = "/Users/m1/foreign/result.original.json"
	case "child_output_native":
		childOutput["nativeInvocation"] = true
	case "child_output_extra":
		childOutput["assumedProducts"] = true
	}
	// Close the provider -> immutable outer -> actual child stdout -> build
	// result chain with all newly serialized byte pins. No synthetic mutation
	// is accepted merely because a derived boolean remains true.
	oldChildPath := finalProvenanceString(finalProvenanceObject(outerPlan, "planOriginal"), "path")
	custody.Inputs["planOriginal"] = put(custody.Inputs["planOriginal"].Path, planRaw)
	outerPlan["planOriginal"] = completeNativeBuildTestDescriptor(custody.Inputs["planOriginal"], oldChildPath)
	custody.InvocationMembers["child-plan.original.json"] = put(custody.InvocationMembers["child-plan.original.json"].Path, planRaw)
	custody.InvocationPlan = put(custody.InvocationPlan.Path, completeNativeTestJSON(t, outerPlan))
	custody.InvocationMembers["invocation-plan.original.json"] = custody.InvocationPlan
	outerResult["planOriginal"] = outerPlan["planOriginal"]
	stdoutPin := put(custody.InvocationMembers["stdout.original"].Path, completeNativeTestJSON(t, childOutput))
	custody.InvocationMembers["stdout.original"] = stdoutPin
	outerResult["stdout"] = completeNativeBuildTestDescriptor(stdoutPin, "stdout.original")
	outerResult["completedUTC"], outerResult["elapsedSeconds"] = completeNativeBuildTestStamp(62), 61.0
	outerResult["observation"].(map[string]any)["elapsedMs"] = 59000
	process := outerResult["process"].(map[string]any)
	process["finishedAt"] = completeNativeBuildTestStamp(61)
	process["stdout"] = map[string]any{"bytes": stdoutPin.Bytes, "sha256": stdoutPin.SHA256, "eof": true, "overflow": false}
	custody.InvocationMembers["process-finished.original.json"] = put(custody.InvocationMembers["process-finished.original.json"].Path, completeNativeTestJSON(t, process))
	custody.InvocationResult = put(custody.InvocationResult.Path, completeNativeTestJSON(t, outerResult))
	custody.InvocationMembers["result.original.json"] = custody.InvocationResult
	terminal := object(custody.TerminalOriginal)
	job := finalProvenanceObject(finalProvenanceObject(terminal, "structuredContent"), "job")
	envelope, err := decodeNativeEncodingObject([]byte(finalProvenanceString(job, "output")))
	if err != nil {
		t.Fatal(err)
	}
	envelope["result"] = completeNativeBuildTestDescriptor(custody.InvocationResult, custody.ResultPath)
	job["output"], job["finished_at"] = string(completeNativeTestJSON(t, envelope)), completeNativeBuildTestStamp(63)
	custody.TerminalOriginal = put(custody.TerminalOriginal.Path, completeNativeTestJSON(t, terminal))
	launchBinding := map[string]any{
		"schema": "cherri-native-complete-sentinel-launch-selection/1", "kind": "build",
		"hostId": custody.HostID, "linkId": custody.LinkID, "providerTimeoutSeconds": custody.ToolTimeoutSeconds,
		"sourceCommitSha": custody.SourceCommitSHA, "runId": custody.RunID, "runNonce": custody.RunNonce,
		"invocationPlanFile": completeNativeBuildTestDescriptor(custody.InvocationPlan, bound.InvocationPlanPath),
		"outerSource":        completeNativeBuildTestDescriptor(custody.OuterSource, repo+"/tools/shortcuts-simulator-qa/native_complete_case_job.py"),
		"pythonExecutable": completeNativeBuildTestDescriptor(custody.Inputs["pythonExecutable"],
			finalProvenanceString(finalProvenanceObject(outerPlan, "pythonExecutable"), "path")),
	}
	canonical, err := json.Marshal(launchBinding)
	if err != nil {
		t.Fatal(err)
	}
	literal, err := json.Marshal(string(canonical))
	if err != nil {
		t.Fatal(err)
	}
	launched := bytes.Replace(bodies[bound.LauncherTemplate.Path], []byte("\nSELECTION_JSON = None\n"),
		[]byte("\nSELECTION_JSON = "+string(literal)+"\n"), 1)
	custody.LauncherSource = put(custody.LauncherSource.Path, launched)
	request := object(custody.RequestOriginal)
	request["content"] = string(launched)
	custody.RequestOriginal = put(custody.RequestOriginal.Path, completeNativeTestJSON(t, request))
	bound.Custody = custody
	selected := completeNativeBuildSelection{Invocation: bound, Result: resultPin, Originals: originals,
		SourceBefore: before, SourceAfter: after, GitExecutable: "/usr/bin/git"}
	if fault == "selection_kind" {
		selected.Invocation.Custody.Kind = "case"
	}
	if fault == "original_unsafe_path" {
		originals["../foreign"] = resultPin
	}
	if fault == "selection_missing_result" {
		selected.Result = completeNativeOriginal{"missing.json", 1, strings.Repeat("a", 64)}
	}
	names := []string{}
	for name := range bodies {
		names = append(names, name)
	}
	sort.Strings(names)
	members := []completeNativeTestMember{}
	for _, name := range names {
		members = append(members, completeNativeTestMember{name, bodies[name], 0o600})
	}
	filename, pin, inventory := completeNativeTestArchive(t, members)
	archive, err := completeNativeReadArchive(context.Background(), filename, pin, inventory)
	if err != nil {
		t.Fatal("synthetic build archive must first pass complete CRC/SHA custody", fault, err)
	}
	return completeNativeBuildTestFixture{archive, authority, selected}
}

func (f completeNativeBuildTestFixture) observe(ctx context.Context) (*completeNativeBuildObservation, error) {
	return completeNativeAuthenticateBuild(ctx, f.archive, f.authority, f.selection)
}

func completeNativeBuildTestExpect(t *testing.T, fault string, target int, code string) {
	t.Helper()
	f := completeNativeBuildTestFixtureNew(t, fault, target)
	ctx := context.Background()
	if fault == "cancelled" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		cancel()
	}
	observation, err := f.observe(ctx)
	if code == "" {
		if err != nil || observation == nil || len(observation.Processes) != 7 ||
			len(observation.Before.Processes) != 9 || len(observation.After.Processes) != 9 {
			t.Fatalf("valid complete original-shaped build rejected: %v", err)
		}
		if observation.Invocation.Provider.Selection.Kind != "build" || observation.Root != "/Users/m1/test-only-build" {
			t.Fatal("actual selected invocation/build was not returned")
		}
	} else if err == nil || (code != "ANY" && !strings.Contains(err.Error(), code)) {
		t.Fatalf("fault %s[%d]: wanted %s, got %v", fault, target, code, err)
	}
}

func TestCompleteNativeBuildProviderAndOriginalClosure(t *testing.T) {
	cases := []struct{ name, code string }{
		{"positive", ""}, {"retained_stderr", ""}, {"selection_kind", "BUILD_KIND"},
		{"child_output_digest", "BUILD_ACTUAL_CHILD_OUTPUT"}, {"child_output_path", "BUILD_ACTUAL_CHILD_OUTPUT"},
		{"child_output_native", "BUILD_ACTUAL_CHILD_OUTPUT"}, {"child_output_extra", "BUILD_ACTUAL_CHILD_OUTPUT"},
		{"plan_schema", "BUILD_PLAN"}, {"plan_extra", "BUILD_PLAN"}, {"plan_tree", "BUILD_SOURCE"},
		{"plan_nested_root", "BUILD_NAMESPACES"}, {"plan_original_changed", "BUILD_PLAN_ORIGINAL"},
		{"profile_original_changed", "BUILD_PROFILE_ORIGINAL"}, {"result_copy_changed", "ANY"},
		{"owner_copy_changed", "ANY"}, {"original_unsafe_path", "BUILD_ORIGINAL_PATH"},
		{"selection_missing_result", "ANY"}, {"missing_xct_original", "REQUIRED_ORIGINAL"},
		{"changed_xct_original", "BUILT_PRODUCT_IDENTITY"}, {"cancelled", "context canceled"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { completeNativeBuildTestExpect(t, c.name, 0, c.code) })
	}
}

func TestCompleteNativeBuildProfileAndCapacity(t *testing.T) {
	cases := []struct{ name, code string }{
		{"profile_whole", "BUILD_PROFILE"}, {"profile_build", "BUILD_PROFILE"}, {"profile_cleanup", "BUILD_PROFILE"},
		{"profile_closing", "BUILD_PROFILE"}, {"profile_ram", "BUILD_PROFILE"}, {"profile_extra", "BUILD_PROFILE"},
		{"terminal_failed", "BUILD_TERMINAL"}, {"terminal_error", "BUILD_TERMINAL"},
		{"terminal_interruption", "BUILD_TERMINAL"}, {"terminal_finalization", "BUILD_TERMINAL"},
		{"terminal_missing_finalization", "BUILD_CLOSING_ERRORS"},
		{"terminal_native", "BUILD_CLOSURE_FLAGS"}, {"terminal_tests", "BUILD_CLOSURE_FLAGS"},
		{"terminal_compiler_rebuilt", "BUILD_CLOSURE_FLAGS"}, {"terminal_source_changed", "BUILD_CLOSURE_FLAGS"},
		{"terminal_tools_changed", "BUILD_CLOSURE_FLAGS"}, {"terminal_copied_changed", "BUILD_CLOSURE_FLAGS"},
		{"capacity_admission", "BUILD_ACTUAL_CAPACITY"}, {"capacity_live", "BUILD_ACTUAL_CAPACITY"},
		{"capacity_after", "BUILD_ACTUAL_CAPACITY"}, {"capacity_ram", "BUILD_ACTUAL_CAPACITY"},
		{"whole_expired", "BUILD_TIME"}, {"result_outside_child", "BUILD_TIME"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { completeNativeBuildTestExpect(t, c.name, 0, c.code) })
	}
}

func TestCompleteNativeBuildAll29SourceAndTools(t *testing.T) {
	cases := []struct{ name, code string }{
		{"authority_thirtieth_project", "BUILD_ALL29_PROJECT_INPUTS"}, {"wrong_project_count", "BUILD_ALL29_PROJECT_INPUTS"},
		{"compiled_inputs_missing", "BUILD_COMPILED_INPUTS"}, {"copied_input_changed", "BUILD_COPIED_PROJECT_SOURCE"},
		{"copied_input_missing", "REQUIRED_ORIGINAL"}, {"tool_copy_changed", "BUILD_TOOL_ORIGINAL"},
		{"python_tool_other_path", "BUILD_ACTUAL_PYTHON"}, {"managed_wrong_path", "BUILD_MANAGED_PATH"},
		{"managed_wrong_profile", "BUILD_MANAGED_PLAN"}, {"managed_wrong_hash", "BUILD_MANAGED_PLAN"},
		{"wrong_receiver_path", "BUILD_PRODUCT_LOCATIONS"}, {"wrong_xct_path", "BUILD_PRODUCT_LOCATIONS"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { completeNativeBuildTestExpect(t, c.name, 0, c.code) })
	}
}

func TestCompleteNativeBuildSevenOriginalGroups(t *testing.T) {
	labels := []string{"memory-admission", "xcode-version", "managed-plan", "xcodegen", "xcodebuild", "codesign-verify-receiver", "codesign-verify-runner"}
	cases := []struct{ name, code string }{
		{"command_argv", "BUILD_ORIGINAL_COMMAND"}, {"command_declared_extension", "BUILD_ORIGINAL_COMMAND"},
		{"command_cleanup_one_second", "BUILD_ORIGINAL_COMMAND"}, {"command_interruption", "BUILD_COMMAND_RECORD"},
		{"command_record_changed", "BUILD_ORIGINAL_PROCESS_JOIN"}, {"command_missing_original", "REQUIRED_ORIGINAL"},
		{"command_started_journal", "CAPTURE_JOURNALS"}, {"command_finished_journal", "CAPTURE_JOURNALS"},
		{"command_unreaped", "CAPTURE_CLOSURE"}, {"command_missing_eof", "CAPTURE_STREAM"},
		{"command_elapsed_extension", "CAPTURE_CLOSURE"},
	}
	for i, label := range labels {
		for _, c := range cases {
			t.Run(label+"/"+c.name, func(t *testing.T) {
				completeNativeBuildTestExpect(t, c.name, i, c.code)
			})
		}
	}
	for _, c := range []struct {
		name, code string
		target     int
	}{
		{"missing_group", "BUILD_ALL_SEVEN_GROUPS", 4}, {"reordered_groups", "BUILD_COMMAND_RECORD", 0},
		{"command_unknown_group", "CAPTURE_CLOSURE", 4}, {"command_stream_overflow", "CAPTURE_STREAM", 4},
		{"command_failed", "CAPTURE_CLOSURE", 4}, {"command_before_previous", "CAPTURE_", 4},
		{"command_outside_result", "CAPTURE_", 4}, {"command_reordered_dependency", "BUILD_ORIGINAL_COMMAND", 2},
		{"wrong_xcode_stdout", "BUILD_ACTUAL_TOOL_OUTPUT", 1}, {"wrong_managed_stdout", "BUILD_ACTUAL_TOOL_OUTPUT", 2},
	} {
		t.Run(c.name, func(t *testing.T) { completeNativeBuildTestExpect(t, c.name, c.target, c.code) })
	}
}

func TestCompleteNativeBuildBeforeAfterSourceClosure(t *testing.T) {
	labels := []string{"identity", "clean", "replacements", "index-flags", "tree", "identity-after", "clean-after", "replacements-after", "index-flags-after"}
	for _, phase := range []string{"before", "after"} {
		for i, label := range labels {
			t.Run(phase+"/"+label+"/missing", func(t *testing.T) {
				completeNativeBuildTestExpect(t, "source_"+phase+"_missing_command", i, "SOURCE_NINE_GROUPS")
			})
		}
		for _, c := range []struct{ name, code string }{
			{"changed_file", "FULL_PHYSICAL_SOURCE"}, {"critical_order", "CRITICAL_SOURCE_ROW"}, {"dirty", "CRITICAL_SOURCE"},
		} {
			t.Run(phase+"/"+c.name, func(t *testing.T) {
				completeNativeBuildTestExpect(t, "source_"+phase+"_"+c.name, 0, c.code)
			})
		}
	}
	t.Run("source_result_pin", func(t *testing.T) { completeNativeBuildTestExpect(t, "source_result_pin", 0, "BUILD_SOURCE_RECEIPTS") })
	for _, c := range []struct{ name, code string }{
		{"product_inventory_pin", "BUILD_OUTPUT_ORIGINAL"}, {"image_inventory_pin", "BUILD_OUTPUT_ORIGINAL"},
		{"wrong_product_count", "BUILD_PRODUCT_TOTALS"}, {"wrong_product_bytes", "BUILD_PRODUCT_TOTALS"},
	} {
		t.Run(c.name, func(t *testing.T) { completeNativeBuildTestExpect(t, c.name, 0, c.code) })
	}
}

func TestCompleteNativeBuildCompleteProductsAndImages(t *testing.T) {
	productRoot := "/Users/m1/caches/managed/derived/" + strings.Repeat("a", 24) + "/Build/Products"
	receiver := productRoot + "/Debug-iphonesimulator/CherriSimulatorQAReceiver.app"
	prefix := "Debug-iphonesimulator/CherriSimulatorQAReceiver.app/"
	runner := "Debug-iphonesimulator/CherriSimulatorQAUITests-Runner.app/"
	cases := []struct{ name, code string }{
		{"positive", ""}, {"positive_resource_symlink", ""}, {"positive_additional_root_image", ""},
		{"product_extra", "BUILT_PRODUCT_IDENTITY"}, {"xct_digest", "BUILT_PRODUCT_IDENTITY"},
		{"product_root", "BUILT_PRODUCT_IDENTITY"}, {"scope", "BUILT_PRODUCT_IDENTITY"},
		{"zero_total", "BUILT_PRODUCT_BOUNDS"}, {"expanded_over_cap", "BUILT_PRODUCT_BOUNDS"},
		{"empty_inventory", "BUILT_PRODUCT_BOUNDS"}, {"over4000", "BUILT_PRODUCT_BOUNDS"},
		{"unsafe_member", "BUILT_PRODUCT_ROW"}, {"bad_mode", "BUILT_PRODUCT_ROW"},
		{"negative_member", "BUILT_PRODUCT_ROW"}, {"member_over128MiB", "BUILT_PRODUCT_ROW"},
		{"bad_digest", "BUILT_PRODUCT_ROW"}, {"row_extra", "BUILT_PRODUCT_ROW"},
		{"foreign_bundle", "BUILT_PRODUCT_SCOPE"}, {"total_mismatch", "BUILT_PRODUCT_COMPLETE_INVENTORY"},
		{"missing_runner", "BUILT_PRODUCT_COMPLETE_INVENTORY"}, {"missing_receiver", "BUILT_PRODUCT_COMPLETE_INVENTORY"},
		{"bundle_over2000", "BUILT_PRODUCT_COMPLETE_INVENTORY"},
		{"image_extra", "BUILT_IMAGE_IDENTITY"}, {"image_path", "BUILT_IMAGE_IDENTITY"}, {"image_identifier", "BUILT_IMAGE_IDENTITY"},
		{"image_executable_path", "BUILT_IMAGE_EXECUTABLE"}, {"image_executable_traversal", "BUILT_IMAGE_EXECUTABLE"},
		{"missing_info", "BUILT_IMAGE_INFO"}, {"symlink_info", "BUILT_IMAGE_INFO"}, {"info_digest", "BUILT_IMAGE_INFO"},
		{"omitted_root_dylib", "BUILT_ALL_EXECUTABLE_IMAGES"}, {"extra_image", "BUILT_ALL_EXECUTABLE_IMAGES"},
		{"nested_dylib_claimed_root", "BUILT_ALL_EXECUTABLE_IMAGES"},
		{"executable_symlink", "BUILT_IMAGE_PRODUCT_JOIN"}, {"root_dylib_symlink", "BUILT_IMAGE_PRODUCT_JOIN"},
		{"image_bytes", "BUILT_IMAGE_PRODUCT_JOIN"}, {"image_digest", "BUILT_IMAGE_PRODUCT_JOIN"},
		{"image_row_extra", "BUILT_IMAGE_PRODUCT_JOIN"}, {"missing_executable", "BUILT_IMAGE_PRODUCT_JOIN"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, im, xct := completeNativeBuildTestProducts(productRoot, receiver)
			products, err := decodeNativeEncodingObject(completeNativeTestJSON(t, p))
			if err != nil {
				t.Fatal(err)
			}
			image, err := decodeNativeEncodingObject(completeNativeTestJSON(t, im))
			if err != nil {
				t.Fatal(err)
			}
			files := products["files"].(map[string]any)
			images := image["images"].(map[string]any)
			info := files[prefix+"Info.plist"].(map[string]any)
			executable := files[prefix+"CherriSimulatorQAReceiver"].(map[string]any)
			imageRow := images["CherriSimulatorQAReceiver"].(map[string]any)
			recompute := false
			switch c.name {
			case "positive_resource_symlink":
				raw := []byte("Info.plist")
				files[prefix+"ResourceLink"] = map[string]any{"bytes": len(raw), "sha256": finalProvenanceDigest(raw), "mode": "120000"}
				recompute = true
			case "positive_additional_root_image":
				raw := []byte("another synthetic dynamic image")
				files[prefix+"libAdditional.dylib"] = map[string]any{"bytes": len(raw), "sha256": finalProvenanceDigest(raw), "mode": "0o755"}
				images["libAdditional.dylib"] = map[string]any{"bytes": len(raw), "sha256": finalProvenanceDigest(raw)}
				recompute = true
			case "product_extra":
				products["assumedPrivateBodyIntake"] = true
			case "xct_digest":
				products["xctestrunSHA256"] = strings.Repeat("d", 64)
			case "product_root":
				products["actualProductRoot"] = "/tmp/other-products"
			case "scope":
				products["scope"] = "all private app bodies independently intaken"
			case "zero_total":
				products["bytes"] = 0
			case "expanded_over_cap":
				products["bytes"] = int64(512)*1024*1024 + 1
			case "empty_inventory":
				products["files"] = map[string]any{}
			case "over4000":
				for i := 0; i < 3995; i++ {
					files[prefix+fmt.Sprintf("Resources/%04d", i)] = completeNativeTestClone(t, info)
				}
				recompute = true
			case "unsafe_member":
				files[prefix+"../foreign"] = completeNativeTestClone(t, info)
				recompute = true
			case "bad_mode":
				info["mode"] = "100644"
			case "negative_member":
				info["bytes"] = -1
			case "member_over128MiB":
				info["bytes"] = int64(128)*1024*1024 + 1
			case "bad_digest":
				info["sha256"] = "not-a-digest"
			case "row_extra":
				info["nativePass"] = true
			case "foreign_bundle":
				files["Debug-iphonesimulator/Foreign.app/Info.plist"] = completeNativeTestClone(t, info)
				recompute = true
			case "total_mismatch":
				products["bytes"] = 1
			case "missing_runner":
				for name := range files {
					if strings.HasPrefix(name, runner) {
						delete(files, name)
					}
				}
				recompute = true
			case "missing_receiver":
				for name := range files {
					if strings.HasPrefix(name, prefix) {
						delete(files, name)
					}
				}
				recompute = true
			case "bundle_over2000":
				for i := 0; i < 1997; i++ {
					files[prefix+fmt.Sprintf("Resources/%04d", i)] = completeNativeTestClone(t, info)
				}
				recompute = true
			case "image_extra":
				image["allNativePassed"] = true
			case "image_path":
				image["bundlePath"] = "/Users/m1/foreign.app"
			case "image_identifier":
				image["bundleIdentifier"] = "org.foreign.Receiver"
			case "image_executable_path":
				image["executable"] = "Frameworks/Nested.dylib"
			case "image_executable_traversal":
				image["executable"] = "../other"
			case "missing_info":
				delete(files, prefix+"Info.plist")
				recompute = true
			case "symlink_info":
				info["mode"] = "120000"
			case "info_digest":
				image["infoPlistSHA256"] = strings.Repeat("d", 64)
			case "omitted_root_dylib":
				delete(images, "libFixture.dylib")
			case "extra_image":
				images["foreign.dylib"] = completeNativeTestClone(t, imageRow)
			case "nested_dylib_claimed_root":
				images["Frameworks/Nested.dylib"] = completeNativeTestClone(t, imageRow)
			case "executable_symlink":
				executable["mode"] = "120000"
			case "root_dylib_symlink":
				files[prefix+"libFixture.dylib"].(map[string]any)["mode"] = "120000"
			case "image_bytes":
				imageRow["bytes"] = 0
			case "image_digest":
				imageRow["sha256"] = strings.Repeat("d", 64)
			case "image_row_extra":
				imageRow["nativePassed"] = true
			case "missing_executable":
				delete(files, prefix+"CherriSimulatorQAReceiver")
				recompute = true
			}
			// Normalize the independent synthetic JSON as the archive reader does.
			products, err = decodeNativeEncodingObject(completeNativeTestJSON(t, products))
			if err != nil {
				t.Fatal(err)
			}
			image, err = decodeNativeEncodingObject(completeNativeTestJSON(t, image))
			if err != nil {
				t.Fatal(err)
			}
			if recompute {
				sum := int64(0)
				for _, value := range products["files"].(map[string]any) {
					size, okay := finalProvenanceNumber(value.(map[string]any), "bytes")
					if !okay {
						t.Fatal("synthetic inventory integer")
					}
					sum += size
				}
				products["bytes"] = json.Number(fmt.Sprint(sum))
			}
			selected := completeNativeOriginal{"synthetic/xctestrun.original", int64(len(xct)), finalProvenanceDigest(xct)}
			err = completeNativeBuildProducts(products, image, productRoot, receiver, selected)
			if c.code == "" {
				if err != nil {
					t.Fatal("complete synthetic products/images must be admitted", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.code) {
				t.Fatal("incomplete or changed product/image membership was accepted", c.name, c.code, err)
			}
		})
	}
}
