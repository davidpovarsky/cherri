package main

import (
	"fmt"
	"path"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"
)

type completeNativeDeviceRow struct {
	Runtime string
	Value   map[string]any
}
type completeNativeCaseDeviceObservation struct {
	Record           map[string]any
	Initial          map[string]any
	Runtime          map[string]any
	Type             map[string]any
	Created          bool
	InitialState     string
	DataPath         string
	ClosingInventory completeNativeOriginal
}

func completeNativeCaseDeviceRows(raw []byte) ([]completeNativeDeviceRow, error) {
	object, err := decodeNativeEncodingObject(raw)
	if err != nil {
		return nil, err
	}
	groups, okay := object["devices"].(map[string]any)
	if !okay {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_INVENTORY")
	}
	result := []completeNativeDeviceRow{}
	for runtime, value := range groups {
		rows, okay := value.([]any)
		if !okay || runtime == "" {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_GROUP")
		}
		for _, value := range rows {
			row, okay := value.(map[string]any)
			if !okay {
				return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_ROW")
			}
			result = append(result, completeNativeDeviceRow{runtime, row})
			if len(result) > 20000 {
				return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_INVENTORY_BOUND")
			}
		}
	}
	return result, nil
}
func completeNativeCaseDeviceMatches(rows []completeNativeDeviceRow, udid string) []completeNativeDeviceRow {
	result := []completeNativeDeviceRow{}
	for _, row := range rows {
		if finalProvenanceString(row.Value, "udid") == udid {
			result = append(result, row)
		}
	}
	return result
}
func completeNativeCaseNamedInventory(raw []byte, key, identifier string) (map[string]any, error) {
	object, err := decodeNativeEncodingObject(raw)
	if err != nil {
		return nil, err
	}
	rows, okay := object[key].([]any)
	if !okay {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_NAMED_INVENTORY")
	}
	var found map[string]any
	count := 0
	for _, value := range rows {
		row, okay := value.(map[string]any)
		if !okay {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_NAMED_ROW")
		}
		if finalProvenanceString(row, "identifier") == identifier {
			found = row
			count++
		}
	}
	if count != 1 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_NAMED_IDENTITY")
	}
	return found, nil
}

func completeNativeCaseDevice(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	processes map[string]*completeNativeCaseCaptured) (*completeNativeCaseDeviceObservation, error) {
	if observed == nil || observed.Retained == nil || observed.After == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_OWNER_REQUIRED")
	}
	for _, name := range []string{"inventory-runtimes", "inventory-devicetypes", "inventory-devices", "owned-device-closing-inventory", "receiver-close"} {
		if processes[name] == nil || processes[name].Process == nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_PROCESS_REQUIRED: %s", name)
		}
	}
	lease, err := archive.object(observed.OwnerOriginals["deviceLease"])
	if err != nil {
		return nil, err
	}
	cleanup, err := archive.object(observed.OwnerOriginals["deviceCleanup"])
	if err != nil {
		return nil, err
	}
	leaseSchema, cleanupSchema := "cherri-native-complete-device-lease/1", "cherri-native-complete-device-cleanup/1"
	if observed.Kind == "dedicated53" {
		leaseSchema, cleanupSchema = "cherri-dedicated53-device-lease/1", "cherri-dedicated53-device-cleanup/1"
	}
	policy := finalProvenanceObject(observed.Plan, "devicePolicy")
	created := finalProvenanceString(policy, "mode") == "create-only-case-owned"
	initialState := finalProvenanceString(lease, "initialState")
	if !completeNativeKeys(lease, "schema", "record", "selection", "createdByThisCase", "initialState", "caseNonce") ||
		finalProvenanceString(lease, "schema") != leaseSchema ||
		!finalProvenanceBool(lease, "createdByThisCase", created) ||
		finalProvenanceString(lease, "caseNonce") != finalProvenanceString(observed.Plan, "runNonce") ||
		(initialState != "Shutdown" && initialState != "Booted") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_LEASE")
	}
	record := finalProvenanceObject(lease, "record")
	if !completeNativeKeys(record, "schema", "sourceCommit", "runId", "udid", "deviceName",
		"deviceTypeIdentifier", "runtimeId", "runtimeName", "runtimeVersion") ||
		finalProvenanceString(record, "schema") != "cherri-owned-simulator-selection/1" ||
		finalProvenanceString(record, "sourceCommit") != finalProvenanceString(observed.Plan, "controllerCommitSha") ||
		finalProvenanceString(record, "runId") != finalProvenanceString(observed.Plan, "runId") ||
		finalProvenanceString(record, "udid") != observed.Device {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_RECORD_IDENTITY")
	}
	for _, value := range record {
		text, okay := value.(string)
		if !okay || len(text) == 0 || utf8.RuneCountInString(text) > 256 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_RECORD_VALUES")
		}
	}
	runtimeID := finalProvenanceString(record, "runtimeId")
	deviceType := finalProvenanceString(record, "deviceTypeIdentifier")
	runtime, err := completeNativeCaseNamedInventory(processes["inventory-runtimes"].Process.Stdout, "runtimes", runtimeID)
	if err != nil {
		return nil, err
	}
	kind, err := completeNativeCaseNamedInventory(processes["inventory-devicetypes"].Process.Stdout, "devicetypes", deviceType)
	if err != nil {
		return nil, err
	}
	if !finalProvenanceBool(runtime, "isAvailable", true) ||
		finalProvenanceString(runtime, "name") != finalProvenanceString(record, "runtimeName") ||
		finalProvenanceString(runtime, "version") != finalProvenanceString(record, "runtimeVersion") ||
		!strings.HasPrefix(runtimeID, "com.apple.CoreSimulator.SimRuntime.iOS-") ||
		!strings.HasPrefix(finalProvenanceString(record, "runtimeName"), "iOS ") ||
		!regexp.MustCompile(`^27(?:\.[0-9]+){1,2}$`).MatchString(finalProvenanceString(record, "runtimeVersion")) ||
		!strings.HasPrefix(finalProvenanceString(kind, "name"), "iPhone") ||
		!strings.HasPrefix(deviceType, "com.apple.CoreSimulator.SimDeviceType.iPhone-") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_ACTUAL_IOS27_RUNTIME_TYPE")
	}
	before, err := completeNativeCaseDeviceRows(processes["inventory-devices"].Process.Stdout)
	if err != nil {
		return nil, err
	}
	current := before
	if created {
		if processes["create-case-device"] == nil || processes["inventory-created-device"] == nil ||
			processes["create-case-device"].Process == nil || processes["inventory-created-device"].Process == nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_ACTUAL_CREATION_REQUIRED")
		}
		nonce := finalProvenanceString(observed.Plan, "runNonce")
		prefix := "Cherri-Complete-"
		if observed.Kind == "dedicated53" {
			prefix = "Cherri-Dedicated53-"
		}
		name := prefix + nonce
		if finalProvenanceString(record, "deviceName") != name || runtimeID != finalProvenanceString(policy, "runtimeId") ||
			deviceType != finalProvenanceString(policy, "deviceTypeIdentifier") ||
			len(completeNativeCaseDeviceMatches(before, observed.Device)) != 0 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_FRESH_CREATION_IDENTITY")
		}
		for _, row := range before {
			if finalProvenanceString(row.Value, "name") == name {
				return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_PREEXISTING_NAME")
			}
		}
		creator := processes["create-case-device"]
		raw := creator.Process.Stdout
		if len(raw) > 256 || !utf8.Valid(raw) || strings.ToUpper(strings.TrimSpace(string(raw))) != observed.Device {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_ACTUAL_CREATOR_STDOUT")
		}
		intent, err := observed.Retained.object("runtime/device-create-intent.original.json")
		if err != nil {
			return nil, err
		}
		if !completeNativeKeys(intent, "argv", "name", "caseNonce", "absenceInventory") ||
			!reflect.DeepEqual(intent["argv"], creator.Record["argv"]) || finalProvenanceString(intent, "name") != name ||
			finalProvenanceString(intent, "caseNonce") != nonce {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_CREATE_INTENT")
		}
		absence, err := completeNativeOriginalObject(intent["absenceInventory"])
		if err != nil {
			return nil, err
		}
		if absence.Path != "processes/inventory-devices/stdout.original" ||
			absence.Bytes != processes["inventory-devices"].StdoutOriginal.Bytes ||
			absence.SHA256 != processes["inventory-devices"].StdoutOriginal.SHA256 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_ORIGINAL_ABSENCE_INVENTORY")
		}
		retained, err := observed.Retained.object("runtime/device-created.original.json")
		if err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(retained, record) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_RETAINED_CREATED_RECORD")
		}
		current, err = completeNativeCaseDeviceRows(processes["inventory-created-device"].Process.Stdout)
		if err != nil {
			return nil, err
		}
	} else if !reflect.DeepEqual(policy["record"], record) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_ORIGINAL_EXISTING_SELECTION")
	}
	matched := completeNativeCaseDeviceMatches(current, observed.Device)
	if len(matched) != 1 || matched[0].Runtime != runtimeID ||
		!finalProvenanceBool(matched[0].Value, "isAvailable", true) ||
		finalProvenanceString(matched[0].Value, "name") != finalProvenanceString(record, "deviceName") ||
		finalProvenanceString(matched[0].Value, "deviceTypeIdentifier") != deviceType ||
		finalProvenanceString(matched[0].Value, "state") != initialState ||
		!completeNativeAbsolute(finalProvenanceString(matched[0].Value, "dataPath")) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_INITIAL_CURRENT_RECORD")
	}
	wanted := map[string]any{"udid": observed.Device, "deviceName": record["deviceName"], "runtimeId": record["runtimeId"],
		"runtimeName": record["runtimeName"], "runtimeVersion": record["runtimeVersion"], "isIPad": false,
		"selectionMode": "EXACT_OWNED_EXISTING_DEVICE"}
	if !reflect.DeepEqual(lease["selection"], wanted) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_ORIGINAL_SELECTION_RESULT")
	}
	errors, errorsArray := cleanup["errors"].([]any)
	if !completeNativeKeys(cleanup, "schema", "udid", "createdByThisCase", "initialState", "status", "errors", "inventory") ||
		finalProvenanceString(cleanup, "schema") != cleanupSchema || finalProvenanceString(cleanup, "udid") != observed.Device ||
		!finalProvenanceBool(cleanup, "createdByThisCase", created) || finalProvenanceString(cleanup, "initialState") != initialState ||
		!errorsArray || len(errors) != 0 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_CLEANUP_ORIGINAL")
	}
	closing := processes["owned-device-closing-inventory"]
	inventory, err := completeNativeOriginalObject(cleanup["inventory"])
	if err != nil {
		return nil, err
	}
	if inventory.Path != "processes/owned-device-closing-inventory/stdout.original" ||
		inventory.Bytes != closing.StdoutOriginal.Bytes || inventory.SHA256 != closing.StdoutOriginal.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_CLOSING_INVENTORY_ORIGINAL")
	}
	finalRows, err := completeNativeCaseDeviceRows(closing.Process.Stdout)
	if err != nil {
		return nil, err
	}
	final := completeNativeCaseDeviceMatches(finalRows, observed.Device)
	expectedStatus := "EXISTING_DEVICE_INITIAL_STATE_RESTORED"
	if created {
		expectedStatus = "OWNED_CREATED_DEVICE_ABSENT"
		if len(final) != 0 || processes["owned-device-delete"] == nil || processes["owned-device-delete"].Process == nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_CREATED_ABSENT_AFTER_DELETE")
		}
	} else if len(final) != 1 || final[0].Runtime != runtimeID ||
		finalProvenanceString(final[0].Value, "name") != finalProvenanceString(record, "deviceName") ||
		finalProvenanceString(final[0].Value, "state") != initialState {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_INITIAL_STATE_RESTORED")
	}
	if finalProvenanceString(cleanup, "status") != expectedStatus ||
		closing.Process.Finished.After(observed.After.Started) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_CLOSURE_STATUS")
	}
	if created || initialState == "Shutdown" {
		shutdown := processes["owned-device-shutdown"]
		if shutdown == nil || shutdown.Cleanup == nil || shutdown.Process == nil ||
			!shutdown.Cleanup.RequiresClosingDeviceInventory || shutdown.Process.Finished.After(closing.Process.Started) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_SHUTDOWN_OBLIGATION")
		}
	} else if processes["owned-device-shutdown"] != nil || processes["owned-device-delete"] != nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_DEVICE_NO_PEER_SHUTDOWN_DELETE")
	}
	return &completeNativeCaseDeviceObservation{record, matched[0].Value, runtime, kind, created, initialState,
		finalProvenanceString(matched[0].Value, "dataPath"), closing.StdoutOriginal}, nil
}

// Product inventory, the actual install command and the exact container
// observation jointly bind the running Receiver to the prior authenticated
// build. App binary bodies stay under the separate product-custody policy.
func completeNativeCaseInstalledImage(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	build *completeNativeBuildObservation, processes map[string]*completeNativeCaseCaptured) error {
	container := processes["receiver-app-container"]
	data := processes["receiver-data-container"]
	if container == nil || data == nil || container.Process == nil || data.Process == nil {
		return fmt.Errorf("COMPLETE_NATIVE_RECEIVER_CONTAINER_PROCESS")
	}
	installed := strings.TrimSpace(string(container.Process.Stdout))
	documents := strings.TrimSpace(string(data.Process.Stdout))
	if !utf8.Valid(container.Process.Stdout) || !utf8.Valid(data.Process.Stdout) ||
		!completeNativeAbsolute(installed) || !completeNativeAbsolute(documents) ||
		!strings.HasSuffix(installed, ".app") || path.Base(installed) != "CherriSimulatorQAReceiver.app" {
		return fmt.Errorf("COMPLETE_NATIVE_RECEIVER_ACTUAL_CONTAINER")
	}
	identity, err := observed.Retained.object("runtime/receiver-image-identity.original.json")
	if err != nil {
		return err
	}
	schema, number := finalProvenanceNumber(identity, "schemaVersion")
	if !completeNativeKeys(identity, "schemaVersion", "outcome", "scope", "builtApp", "installedApp", "built", "installed",
		"missingImages", "extraImages", "changedImages", "executableNameMatches") ||
		!number || schema != 1 || finalProvenanceString(identity, "outcome") != "MATCH" ||
		finalProvenanceString(identity, "scope") != "CFBundleExecutable and every bundle-root *.dylib; exact file set and bytes" ||
		finalProvenanceString(identity, "builtApp") != finalProvenanceString(build.Result, "receiverApp") ||
		finalProvenanceString(identity, "installedApp") != installed || !reflect.DeepEqual(identity["built"], build.Image) ||
		!finalProvenanceBool(identity, "executableNameMatches", true) {
		return fmt.Errorf("COMPLETE_NATIVE_RECEIVER_INSTALLED_IMAGE_BINDING")
	}
	for _, key := range []string{"missingImages", "extraImages", "changedImages"} {
		value, okay := identity[key].([]any)
		if !okay || len(value) != 0 {
			return fmt.Errorf("COMPLETE_NATIVE_RECEIVER_IMAGE_DIFFERENCE")
		}
	}
	image := finalProvenanceObject(identity, "installed")
	if !completeNativeKeys(image, "bundlePath", "bundleIdentifier", "executable", "infoPlistSHA256", "images") ||
		finalProvenanceString(image, "bundlePath") != installed ||
		finalProvenanceString(image, "bundleIdentifier") != "org.cherrilang.qa.Receiver" ||
		finalProvenanceString(image, "executable") != finalProvenanceString(build.Image, "executable") ||
		!finalProvenanceHex(finalProvenanceString(image, "infoPlistSHA256"), 64) ||
		!reflect.DeepEqual(image["images"], build.Image["images"]) {
		return fmt.Errorf("COMPLETE_NATIVE_RECEIVER_EXACT_EXECUTABLE_DYLIBS")
	}
	return nil
}
