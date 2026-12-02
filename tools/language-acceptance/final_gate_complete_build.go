package main

import (
	"context"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"
)

const completeNativeBuildProject = "tools/shortcuts-simulator-qa/XcodeProject/"

type completeNativeBuildSelection struct {
	Invocation    completeNativeBoundSelection      `json:"invocation"`
	Result        completeNativeOriginal            `json:"result"`
	Originals     map[string]completeNativeOriginal `json:"originals"`
	SourceBefore  completeNativeSourceProof         `json:"sourceBefore"`
	SourceAfter   completeNativeSourceProof         `json:"sourceAfter"`
	GitExecutable string                            `json:"gitExecutable"`
}

type completeNativeBuildObservation struct {
	Invocation *completeNativeOuterObservation
	ResultPin  completeNativeOriginal
	Result     map[string]any
	Plan       map[string]any
	Products   map[string]any
	Image      map[string]any
	Root       string
	Before     *completeNativeSourceObservation
	After      *completeNativeSourceObservation
	Processes  map[string]*completeNativeProcessObservation
	Started    time.Time
	Finished   time.Time
}

func completeNativeExactJSON(object map[string]any, literal string) bool {
	expected, err := decodeNativeEncodingObject([]byte(literal))
	return err == nil && reflect.DeepEqual(object, expected)
}

const completeNativeBuildProfileJSON = `{"schema":"cherri-native-complete-harness-profile/1","wholeSeconds":780,"buildSeconds":600,"cleanupSeconds":8,"closingReserveSeconds":160,"finalReceiptSeconds":20,"sourceOriginalWholeSeconds":120,"incrementalEstimateBytes":1073741824,"managedMarginBytes":2147483648,"liveOSReserveBytes":536870912,"ramAdmissionBytes":2147483648,"nativeInvocation":false,"testsExecuted":false,"note":"Original 600s build maximum is capped by remaining whole time; no worst-case 600s availability is asserted."}`

func completeNativeOriginalAt(archive *completeNativeArchive, originals map[string]completeNativeOriginal, name string) (completeNativeOriginal, error) {
	selected, present := originals[name]
	if !present || !completeNativePath(name) {
		return completeNativeOriginal{}, fmt.Errorf("COMPLETE_NATIVE_REQUIRED_ORIGINAL: %s", name)
	}
	if _, err := archive.original(selected); err != nil {
		return completeNativeOriginal{}, err
	}
	return selected, nil
}

func completeNativeObjectAt(archive *completeNativeArchive, originals map[string]completeNativeOriginal, name string) (map[string]any, error) {
	pin, err := completeNativeOriginalAt(archive, originals, name)
	if err != nil {
		return nil, err
	}
	return archive.object(pin)
}

func completeNativeBuildProducts(products, image map[string]any, productRoot, receiver string, xctestrun completeNativeOriginal) error {
	if !completeNativeKeys(products, "xctestrunSHA256", "actualProductRoot", "files", "bytes", "scope") ||
		finalProvenanceString(products, "xctestrunSHA256") != xctestrun.SHA256 ||
		finalProvenanceString(products, "actualProductRoot") != productRoot ||
		finalProvenanceString(products, "scope") != "current products at observation time; original build identity separately verified" {
		return fmt.Errorf("COMPLETE_NATIVE_BUILT_PRODUCT_IDENTITY")
	}
	files := finalProvenanceObject(products, "files")
	declared, number := finalProvenanceNumber(products, "bytes")
	if !number || declared <= 0 || declared > 512*1024*1024 || len(files) == 0 || len(files) > 4000 {
		return fmt.Errorf("COMPLETE_NATIVE_BUILT_PRODUCT_BOUNDS")
	}
	bundles := []string{"Debug-iphonesimulator/CherriSimulatorQAUITests-Runner.app/",
		"Debug-iphonesimulator/CherriSimulatorQAReceiver.app/"}
	counts := [2]int{}
	total := int64(0)
	for name, value := range files {
		row, okay := value.(map[string]any)
		size, numeric := finalProvenanceNumber(row, "bytes")
		mode := finalProvenanceString(row, "mode")
		if !okay || !completeNativePath(name) || !completeNativeKeys(row, "bytes", "sha256", "mode") ||
			!numeric || size < 0 || size > 128*1024*1024 ||
			!finalProvenanceHex(finalProvenanceString(row, "sha256"), 64) ||
			(mode != "120000" && !regexp.MustCompile(`^0o(?:0|[1-7][0-7]{0,3})$`).MatchString(mode)) {
			return fmt.Errorf("COMPLETE_NATIVE_BUILT_PRODUCT_ROW")
		}
		matched := false
		for i, prefix := range bundles {
			if strings.HasPrefix(name, prefix) && len(name) > len(prefix) {
				counts[i]++
				matched = true
			}
		}
		if !matched {
			return fmt.Errorf("COMPLETE_NATIVE_BUILT_PRODUCT_SCOPE")
		}
		total += size
	}
	if total != declared || counts[0] == 0 || counts[1] == 0 || counts[0] > 2000 || counts[1] > 2000 {
		return fmt.Errorf("COMPLETE_NATIVE_BUILT_PRODUCT_COMPLETE_INVENTORY")
	}
	if !completeNativeKeys(image, "bundlePath", "bundleIdentifier", "executable", "infoPlistSHA256", "images") ||
		finalProvenanceString(image, "bundlePath") != receiver ||
		finalProvenanceString(image, "bundleIdentifier") != "org.cherrilang.qa.Receiver" {
		return fmt.Errorf("COMPLETE_NATIVE_BUILT_IMAGE_IDENTITY")
	}
	executable := finalProvenanceString(image, "executable")
	if !completeNativePath(executable) || path.Base(executable) != executable {
		return fmt.Errorf("COMPLETE_NATIVE_BUILT_IMAGE_EXECUTABLE")
	}
	prefix := bundles[1]
	info, present := files[prefix+"Info.plist"].(map[string]any)
	if !present || finalProvenanceString(info, "mode") == "120000" ||
		finalProvenanceString(image, "infoPlistSHA256") != finalProvenanceString(info, "sha256") {
		return fmt.Errorf("COMPLETE_NATIVE_BUILT_IMAGE_INFO")
	}
	expected := map[string]bool{executable: true}
	for name := range files {
		if strings.HasPrefix(name, prefix) {
			relative := strings.TrimPrefix(name, prefix)
			if path.Base(relative) == relative && strings.HasSuffix(relative, ".dylib") {
				expected[relative] = true
			}
		}
	}
	images := finalProvenanceObject(image, "images")
	if len(images) != len(expected) {
		return fmt.Errorf("COMPLETE_NATIVE_BUILT_ALL_EXECUTABLE_IMAGES")
	}
	for name := range expected {
		row, okay := images[name].(map[string]any)
		product, found := files[prefix+name].(map[string]any)
		size, numeric := finalProvenanceNumber(row, "bytes")
		productSize, productNumeric := finalProvenanceNumber(product, "bytes")
		if !okay || !found || !completeNativeKeys(row, "bytes", "sha256") || !numeric ||
			!productNumeric || size <= 0 || size != productSize || finalProvenanceString(product, "mode") == "120000" ||
			finalProvenanceString(row, "sha256") != finalProvenanceString(product, "sha256") {
			return fmt.Errorf("COMPLETE_NATIVE_BUILT_IMAGE_PRODUCT_JOIN")
		}
	}
	return nil
}

// This validates the actual provider-bound build and its full original inputs,
// commands, source snapshots and output inventories. Product inventories are
// authenticated observations; this function does not claim that every private
// app binary or xcresult body has been independently archived.
func completeNativeAuthenticateBuild(ctx context.Context, archive *completeNativeArchive,
	authority *completeNativeSourceAuthority, selected completeNativeBuildSelection) (*completeNativeBuildObservation, error) {
	if selected.Invocation.Custody.Kind != "build" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_KIND")
	}
	outer, err := completeNativeBoundInvocation(ctx, archive, authority, selected.Invocation)
	if err != nil {
		return nil, err
	}
	plan := outer.ChildPlan
	if !completeNativeKeys(plan, "schema", "repo", "root", "source", "projectInputs", "macStorageTool", "macStorageImplementation", "xcodegenTool", "pythonTool") ||
		finalProvenanceString(plan, "schema") != "cherri-native-complete-harness-plan/1" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_PLAN")
	}
	source := finalProvenanceObject(plan, "source")
	if !completeNativeKeys(source, "commitSha", "treeSha") || finalProvenanceString(source, "commitSha") != authority.Source.SHA ||
		finalProvenanceString(source, "treeSha") != authority.Source.Tree {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_SOURCE")
	}
	root, repo := finalProvenanceString(plan, "root"), finalProvenanceString(plan, "repo")
	if !completeNativeAbsolute(root) || !completeNativeAbsolute(repo) || root == repo ||
		strings.HasPrefix(root, repo+"/") || strings.HasPrefix(repo, root+"/") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_NAMESPACES")
	}
	if len(selected.Originals) == 0 || len(selected.Originals) > 20000 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ORIGINAL_INVENTORY")
	}
	for name, pin := range selected.Originals {
		if !completeNativePath(name) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ORIGINAL_PATH")
		}
		if _, err := archive.original(pin); err != nil {
			return nil, err
		}
	}
	result, err := archive.object(selected.Result)
	if err != nil {
		return nil, err
	}
	output := outer.ChildOutput
	size, number := finalProvenanceNumber(output, "bytes")
	if !completeNativeKeys(output, "status", "receipt", "bytes", "sha256", "nativeInvocation", "testsExecuted") ||
		finalProvenanceString(output, "status") != "BUILD_VALIDATED" ||
		finalProvenanceString(output, "receipt") != path.Join(root, "result.original.json") ||
		!number || size != selected.Result.Bytes || finalProvenanceString(output, "sha256") != selected.Result.SHA256 ||
		!finalProvenanceBool(output, "nativeInvocation", false) || !finalProvenanceBool(output, "testsExecuted", false) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ACTUAL_CHILD_OUTPUT")
	}
	resultCopy, err := completeNativeOriginalAt(archive, selected.Originals, "result.original.json")
	if err != nil {
		return nil, err
	}
	if err := completeNativeSameOriginal(archive, resultCopy, selected.Result); err != nil {
		return nil, err
	}
	planCopy, err := completeNativeObjectAt(archive, selected.Originals, "plan.original.json")
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(plan, planCopy) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_PLAN_ORIGINAL")
	}
	profile := finalProvenanceObject(result, "profile")
	if !completeNativeExactJSON(profile, completeNativeBuildProfileJSON) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_PROFILE")
	}
	profileCopy, err := completeNativeObjectAt(archive, selected.Originals, "profile.original.json")
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(profile, profileCopy) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_PROFILE_ORIGINAL")
	}
	if finalProvenanceString(result, "schema") != "cherri-native-complete-local-harness-build/1" ||
		finalProvenanceString(result, "status") != "BUILD_VALIDATED" ||
		finalProvenanceString(result, "builtHarnessCommitSha") != authority.Source.SHA ||
		finalProvenanceString(result, "builtHarnessTree") != authority.Source.Tree ||
		finalProvenanceString(result, "executionLocation") != "EXISTING_LOCAL_MAC" ||
		!completeNativeNull(result, "error", "firstInterruption") ||
		len(finalProvenanceArray(result, "finalizationErrors")) != 0 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_TERMINAL")
	}
	if errors, present := result["finalizationErrors"].([]any); !present || len(errors) != 0 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_CLOSING_ERRORS")
	}
	for key, expected := range map[string]bool{"testsExecuted": false, "nativeInvocation": false, "compilerRebuilt": false,
		"sourceUnchanged": true, "toolsUnchanged": true, "copiedProjectInputsUnchanged": true} {
		if !finalProvenanceBool(result, key, expected) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_CLOSURE_FLAGS")
		}
	}
	for key, minimum := range map[string]int64{"freeBefore": 3 * 1024 * 1024 * 1024, "minimumDataFreeBytes": 512 * 1024 * 1024,
		"freeAfter": 512 * 1024 * 1024, "availableMemoryEstimateBytes": 2 * 1024 * 1024 * 1024} {
		n, okay := finalProvenanceNumber(result, key)
		if !okay || n < minimum {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ACTUAL_CAPACITY")
		}
	}
	started, e1 := finalProvenanceTime(finalProvenanceString(result, "startedAt"))
	finished, e2 := finalProvenanceTime(finalProvenanceString(result, "completedAt"))
	elapsed, numeric := completeNativeReal(result["elapsedSeconds"])
	if e1 != nil || e2 != nil || !finished.After(started) || started.Before(outer.Process.Started) ||
		finished.After(outer.Process.Finished) || !numeric || elapsed <= 0 || elapsed >= 780 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_TIME")
	}
	ownerOriginal, err := completeNativeOriginalAt(archive, selected.Originals, "owner.original.py")
	if err != nil {
		return nil, err
	}
	if err := completeNativeSameOriginal(archive, ownerOriginal, selected.Invocation.Custody.Inputs["ownerSource"]); err != nil {
		return nil, err
	}
	projects := map[string]any{}
	projectNames := []string{}
	for name, row := range authority.Files {
		if strings.HasPrefix(name, completeNativeBuildProject) {
			projects[name] = row
			projectNames = append(projectNames, name)
		}
	}
	sort.Strings(projectNames)
	count, okay := finalProvenanceNumber(result, "projectInputCount")
	_, hasProjectSpec := projects[completeNativeBuildProject+"project.yml"]
	// The authenticated full source authority supplies the count and every row.
	// Retain the original diagnostic identifier for existing negative controls.
	if !okay || count <= 0 || count != int64(len(projectNames)) || !hasProjectSpec ||
		!reflect.DeepEqual(plan["projectInputs"], projects) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ALL29_PROJECT_INPUTS")
	}
	compiled, err := completeNativeObjectAt(archive, selected.Originals, "compiled-inputs.actual.original.json")
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(compiled, projects) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_COMPILED_INPUTS")
	}
	for _, name := range projectNames {
		pin, err := completeNativeOriginalAt(archive, selected.Originals, "project-inputs/"+strings.TrimPrefix(name, completeNativeBuildProject))
		if err != nil {
			return nil, err
		}
		row := finalProvenanceObject(projects, name)
		size, numeric := finalProvenanceNumber(row, "bytes")
		mode := finalProvenanceString(row, "mode")
		raw, err := archive.original(pin)
		if err != nil {
			return nil, err
		}
		if !numeric || size < 0 || size > 2*1024*1024 || size != pin.Bytes ||
			(mode != "100644" && mode != "100755") || finalProvenanceString(row, "sha256") != pin.SHA256 ||
			githubObjectSHA("blob", raw) != finalProvenanceString(row, "gitBlob") {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_COPIED_PROJECT_SOURCE")
		}
	}
	for _, name := range []string{"macStorageTool", "macStorageImplementation", "xcodegenTool", "pythonTool"} {
		pin, err := completeNativeOriginalObject(plan[name])
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(pin.Path, "/") || !completeNativePath(strings.TrimPrefix(pin.Path, "/")) || pin.Bytes <= 0 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_TOOL_PATH")
		}
		copy, err := completeNativeOriginalAt(archive, selected.Originals, name+".original")
		if err != nil {
			return nil, err
		}
		if copy.Bytes != pin.Bytes || copy.SHA256 != pin.SHA256 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_TOOL_ORIGINAL")
		}
		if name == "pythonTool" {
			actual := selected.Invocation.Custody.Inputs["pythonExecutable"]
			if actual.Bytes != pin.Bytes || actual.SHA256 != pin.SHA256 ||
				pin.Path != finalProvenanceString(finalProvenanceObject(outer.Provider.Plan, "pythonExecutable"), "path") {
				return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ACTUAL_PYTHON")
			}
		}
	}
	managed, err := completeNativeObjectAt(archive, selected.Originals, "managed-plan.original.json")
	if err != nil {
		return nil, err
	}
	managedPin := selected.Originals["managed-plan.original.json"]
	if !reflect.DeepEqual(result["managedPlan"], managed) || finalProvenanceString(result, "managedPlanSHA256") != managedPin.SHA256 ||
		finalProvenanceString(managed, "workspace") != path.Join(root, "project-inputs") ||
		finalProvenanceString(managed, "project") != "CherriSimulatorQAReceiver" ||
		finalProvenanceString(managed, "profile") != "complete149-receiver" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_MANAGED_PLAN")
	}
	for _, name := range []string{"derived", "sources", "packages"} {
		value := finalProvenanceString(managed, name)
		if path.Dir(value) != path.Join("/Users/m1/caches/managed", name) || !finalProvenanceHex(path.Base(value), 24) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_MANAGED_PATH")
		}
	}
	productRoot := path.Join(finalProvenanceString(managed, "derived"), "Build/Products")
	receiver := path.Join(productRoot, "Debug-iphonesimulator/CherriSimulatorQAReceiver.app")
	runner := path.Join(productRoot, "Debug-iphonesimulator/CherriSimulatorQAUITests-Runner.app")
	xctestrun := finalProvenanceString(result, "xctestrun")
	if finalProvenanceString(result, "receiverApp") != receiver || path.Dir(xctestrun) != productRoot ||
		!strings.HasSuffix(xctestrun, ".xctestrun") || !completeNativeAbsolute(xctestrun) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_PRODUCT_LOCATIONS")
	}
	common := []string{"--workspace", path.Join(root, "project-inputs"), "--project", "CherriSimulatorQAReceiver", "--profile", "complete149-receiver"}
	for _, name := range projectNames {
		common = append(common, "--dependency-file", path.Join(root, "project-inputs", strings.TrimPrefix(name, completeNativeBuildProject)))
	}
	storage := finalProvenanceString(finalProvenanceObject(plan, "macStorageTool"), "path")
	xcodegen := finalProvenanceString(finalProvenanceObject(plan, "xcodegenTool"), "path")
	managedArgs := append([]string{storage, "plan"}, common...)
	buildArgs := append(append([]string{storage, "build"}, common...), "--need-gib", "1", "--margin-gib", "2", "--",
		"build-for-testing", "-project", path.Join(root, "project-inputs/CherriSimulatorQA.xcodeproj"), "-scheme", "CherriSimulatorQAReceiver",
		"-destination", "generic/platform=iOS Simulator", "CODE_SIGNING_ALLOWED=YES", "CODE_SIGNING_REQUIRED=NO", "CODE_SIGN_IDENTITY=-")
	specs := []struct {
		label   string
		argv    []string
		seconds int64
	}{
		{"memory-admission", []string{"/usr/bin/vm_stat"}, 5},
		{"xcode-version", []string{"/usr/bin/xcodebuild", "-version"}, 15},
		{"managed-plan", managedArgs, 20},
		{"xcodegen", []string{xcodegen, "generate", "--spec", path.Join(root, "project-inputs/project.yml")}, 30},
		{"xcodebuild", buildArgs, 600},
		{"codesign-verify-receiver", []string{"/usr/bin/codesign", "--verify", "--deep", "--strict", receiver}, 20},
		{"codesign-verify-runner", []string{"/usr/bin/codesign", "--verify", "--deep", "--strict", runner}, 20},
	}
	rows := finalProvenanceArray(result, "processes")
	if len(rows) != len(specs) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ALL_SEVEN_GROUPS")
	}
	processes := map[string]*completeNativeProcessObservation{}
	previous := started
	for i, spec := range specs {
		row, ok := rows[i].(map[string]any)
		if !ok || !completeNativeKeys(row, "label", "argv", "observation", "process", "declaredSeconds", "executionDeadlineMonotonic", "cleanupDeadlineMonotonic", "firstInterruption") ||
			finalProvenanceString(row, "label") != spec.label || !completeNativeNull(row, "firstInterruption") {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_COMMAND_RECORD")
		}
		argv, ok := completeNativeStringArray(row["argv"])
		seconds, number := finalProvenanceNumber(row, "declaredSeconds")
		execution, valid1 := completeNativeReal(row["executionDeadlineMonotonic"])
		cleanup, valid2 := completeNativeReal(row["cleanupDeadlineMonotonic"])
		if !ok || !reflect.DeepEqual(argv, spec.argv) || !number || seconds != spec.seconds || !valid1 || !valid2 ||
			execution <= 0 || cleanup-execution != 8 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ORIGINAL_COMMAND")
		}
		folder := "processes/" + spec.label + "/"
		original, err := completeNativeObjectAt(archive, selected.Originals, folder+"result.original.json")
		if err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(row, original) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ORIGINAL_PROCESS_JOIN")
		}
		pins := map[string]completeNativeOriginal{}
		for _, name := range []string{"started.original.json", "finished.original.json", "stdout.original", "stderr.original"} {
			pin, err := completeNativeOriginalAt(archive, selected.Originals, folder+name)
			if err != nil {
				return nil, err
			}
			pins[name] = pin
		}
		process, err := completeNativeCapturedProcess(archive, finalProvenanceObject(row, "observation"), finalProvenanceObject(row, "process"),
			pins["started.original.json"], pins["finished.original.json"], pins["stdout.original"], pins["stderr.original"], previous, finished, spec.seconds, 2*1024*1024)
		if err != nil {
			return nil, err
		}
		processes[spec.label] = process
		previous = process.Finished
	}
	if string(processes["xcode-version"].Stdout) != finalProvenanceString(result, "xcodeVersion") ||
		!strings.HasPrefix(string(processes["xcode-version"].Stdout), "Xcode 27") ||
		finalProvenanceDigest(processes["managed-plan"].Stdout) != managedPin.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_ACTUAL_TOOL_OUTPUT")
	}
	critical := append([]string{}, projectNames...)
	critical = append(critical, "tools/shortcuts-simulator-qa/project_prerequisite_observation.py",
		"tools/shortcuts-simulator-qa/source_binding_observation.py", "tools/shortcuts-simulator-qa/function_envelope_observer.py",
		"tools/shortcuts-simulator-qa/native_complete_harness_build.py", "tools/shortcuts-simulator-qa/native_complete_cohort_bundle.py")
	before, err := completeNativeObserveSource(ctx, archive, selected.SourceBefore, authority, repo, selected.GitExecutable, critical,
		processes["xcode-version"].Finished, processes["managed-plan"].Started)
	if err != nil {
		return nil, err
	}
	after, err := completeNativeObserveSource(ctx, archive, selected.SourceAfter, authority, repo, selected.GitExecutable, critical,
		processes["codesign-verify-runner"].Finished, finished)
	if err != nil {
		return nil, err
	}
	if err := completeNativeSameOriginal(archive, selected.SourceBefore.Snapshot, selected.SourceAfter.Snapshot); err != nil {
		return nil, err
	}
	if finalProvenanceString(result, "sourceBeforeSHA256") != selected.SourceBefore.Snapshot.SHA256 ||
		finalProvenanceString(result, "sourceAfterSHA256") != selected.SourceAfter.Snapshot.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_SOURCE_RECEIPTS")
	}
	products, err := completeNativeObjectAt(archive, selected.Originals, "build-products.original.json")
	if err != nil {
		return nil, err
	}
	image, err := completeNativeObjectAt(archive, selected.Originals, "receiver-image.original.json")
	if err != nil {
		return nil, err
	}
	for field, name := range map[string]string{"productInventory": "build-products.original.json", "receiverImage": "receiver-image.original.json"} {
		pin := selected.Originals[name]
		row := finalProvenanceObject(result, field)
		n, valid := finalProvenanceNumber(row, "bytes")
		if !completeNativeKeys(row, "bytes", "sha256") || !valid || n != pin.Bytes || finalProvenanceString(row, "sha256") != pin.SHA256 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_OUTPUT_ORIGINAL")
		}
	}
	xct, err := completeNativeOriginalAt(archive, selected.Originals, "xctestrun.original")
	if err != nil {
		return nil, err
	}
	if err := completeNativeBuildProducts(products, image, productRoot, receiver, xct); err != nil {
		return nil, err
	}
	productCount, countOkay := finalProvenanceNumber(result, "productFiles")
	productBytes, bytesOkay := finalProvenanceNumber(result, "productBytes")
	actualBytes, _ := finalProvenanceNumber(products, "bytes")
	if !countOkay || !bytesOkay || productCount != int64(len(finalProvenanceObject(products, "files"))) || productBytes != actualBytes {
		return nil, fmt.Errorf("COMPLETE_NATIVE_BUILD_PRODUCT_TOTALS")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &completeNativeBuildObservation{outer, selected.Result, result, plan, products, image, root, before, after, processes, started, finished}, nil
}
