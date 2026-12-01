package main

import "testing"

// These are synthetic original-byte parser controls, not native runs.
func TestCompleteNativeCaseDeviceOriginals(t *testing.T) {
	controls := []completeNativeLifecycleControl{
		{Name: "lease_schema", Fault: "lease_schema", Target: "", Stage: "device", Rejection: "DEVICE_LEASE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "lease_nonce", Fault: "lease_nonce", Target: "", Stage: "device", Rejection: "DEVICE_LEASE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "lease_created_flag", Fault: "lease_created_flag", Target: "", Stage: "device", Rejection: "DEVICE_LEASE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "lease_transient_state", Fault: "lease_transient_state", Target: "", Stage: "device", Rejection: "DEVICE_LEASE", Options: completeNativeLifecycleTestOptions{InitialState: "Booted"}},
		{Name: "record_source", Fault: "record_source", Target: "", Stage: "device", Rejection: "DEVICE_RECORD_IDENTITY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "record_run", Fault: "record_run", Target: "", Stage: "device", Rejection: "DEVICE_RECORD_IDENTITY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "record_device", Fault: "record_device", Target: "", Stage: "device", Rejection: "DEVICE_RECORD_IDENTITY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "record_extra", Fault: "record_extra", Target: "", Stage: "device", Rejection: "DEVICE_RECORD_IDENTITY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "record_long", Fault: "record_long", Target: "", Stage: "device", Rejection: "DEVICE_RECORD_VALUES", Options: completeNativeLifecycleTestOptions{}},
		{Name: "record_nonstring", Fault: "record_nonstring", Target: "", Stage: "device", Rejection: "DEVICE_RECORD_VALUES", Options: completeNativeLifecycleTestOptions{}},
		{Name: "selection_ipad", Fault: "selection_ipad", Target: "", Stage: "device", Rejection: "DEVICE_ORIGINAL_SELECTION_RESULT", Options: completeNativeLifecycleTestOptions{}},
		{Name: "selection_mode", Fault: "selection_mode", Target: "", Stage: "device", Rejection: "DEVICE_ORIGINAL_SELECTION_RESULT", Options: completeNativeLifecycleTestOptions{}},
		{Name: "runtime_unavailable", Fault: "runtime_unavailable", Target: "", Stage: "device", Rejection: "DEVICE_ACTUAL_IOS27_RUNTIME_TYPE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "runtime_version", Fault: "runtime_version", Target: "", Stage: "device", Rejection: "DEVICE_ACTUAL_IOS27_RUNTIME_TYPE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "type_ipad", Fault: "type_ipad", Target: "", Stage: "device", Rejection: "DEVICE_ACTUAL_IOS27_RUNTIME_TYPE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "runtime_duplicate", Fault: "runtime_duplicate", Target: "", Stage: "device", Rejection: "DEVICE_NAMED_IDENTITY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "runtime_missing", Fault: "runtime_missing", Target: "", Stage: "device", Rejection: "DEVICE_NAMED_IDENTITY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "type_duplicate", Fault: "type_duplicate", Target: "", Stage: "device", Rejection: "DEVICE_NAMED_IDENTITY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "initial_unavailable", Fault: "initial_unavailable", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_CURRENT_RECORD", Options: completeNativeLifecycleTestOptions{}},
		{Name: "initial_name", Fault: "initial_name", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_CURRENT_RECORD", Options: completeNativeLifecycleTestOptions{}},
		{Name: "initial_type", Fault: "initial_type", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_CURRENT_RECORD", Options: completeNativeLifecycleTestOptions{}},
		{Name: "initial_state", Fault: "initial_state", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_CURRENT_RECORD", Options: completeNativeLifecycleTestOptions{}},
		{Name: "initial_data_path", Fault: "initial_data_path", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_CURRENT_RECORD", Options: completeNativeLifecycleTestOptions{}},
		{Name: "initial_duplicate", Fault: "initial_duplicate", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_CURRENT_RECORD", Options: completeNativeLifecycleTestOptions{}},
		{Name: "initial_absent", Fault: "initial_absent", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_CURRENT_RECORD", Options: completeNativeLifecycleTestOptions{}},
		{Name: "existing_record_mismatch", Fault: "existing_record_mismatch", Target: "", Stage: "device", Rejection: "DEVICE_ORIGINAL_EXISTING_SELECTION", Options: completeNativeLifecycleTestOptions{}},
		{Name: "created_old_uuid", Fault: "created_old_uuid", Target: "", Stage: "device", Rejection: "DEVICE_FRESH_CREATION_IDENTITY", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "created_name_collision", Fault: "created_name_collision", Target: "", Stage: "device", Rejection: "DEVICE_PREEXISTING_NAME", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "created_wrong_stdout", Fault: "created_wrong_stdout", Target: "", Stage: "device", Rejection: "DEVICE_ACTUAL_CREATOR_STDOUT", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "created_intent_argv", Fault: "created_intent_argv", Target: "", Stage: "device", Rejection: "DEVICE_CREATE_INTENT", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "created_absence_path", Fault: "created_absence_path", Target: "", Stage: "device", Rejection: "DEVICE_ORIGINAL_ABSENCE_INVENTORY", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "created_absence_hash", Fault: "created_absence_hash", Target: "", Stage: "device", Rejection: "DEVICE_ORIGINAL_ABSENCE_INVENTORY", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "created_record", Fault: "created_record", Target: "", Stage: "device", Rejection: "DEVICE_RETAINED_CREATED_RECORD", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "cleanup_errors", Fault: "cleanup_errors", Target: "", Stage: "device", Rejection: "DEVICE_CLEANUP_ORIGINAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "cleanup_device", Fault: "cleanup_device", Target: "", Stage: "device", Rejection: "DEVICE_CLEANUP_ORIGINAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "cleanup_state", Fault: "cleanup_state", Target: "", Stage: "device", Rejection: "DEVICE_CLEANUP_ORIGINAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "cleanup_status", Fault: "cleanup_status", Target: "", Stage: "device", Rejection: "DEVICE_CLOSURE_STATUS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "cleanup_inventory_path", Fault: "cleanup_inventory_path", Target: "", Stage: "device", Rejection: "DEVICE_CLOSING_INVENTORY_ORIGINAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "cleanup_inventory_hash", Fault: "cleanup_inventory_hash", Target: "", Stage: "device", Rejection: "DEVICE_CLOSING_INVENTORY_ORIGINAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "closing_wrong_state", Fault: "closing_wrong_state", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_STATE_RESTORED", Options: completeNativeLifecycleTestOptions{}},
		{Name: "closing_wrong_name", Fault: "closing_wrong_name", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_STATE_RESTORED", Options: completeNativeLifecycleTestOptions{}},
		{Name: "closing_owned_missing", Fault: "closing_owned_missing", Target: "", Stage: "device", Rejection: "DEVICE_INITIAL_STATE_RESTORED", Options: completeNativeLifecycleTestOptions{}},
		{Name: "created_still_present", Fault: "created_still_present", Target: "", Stage: "device", Rejection: "DEVICE_CREATED_ABSENT_AFTER_DELETE", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "nonzero_shutdown_still_proves_initial_state", Fault: "shutdown_positive", Target: "", Stage: "device", Rejection: "", Options: completeNativeLifecycleTestOptions{}},
	}
	for _, control := range controls {
		t.Run(control.Name, func(t *testing.T) { completeNativeLifecycleControlRun(t, control) })
	}
}

// These are synthetic original-byte parser controls, not native runs.
func TestCompleteNativeCaseInstalledImageOriginals(t *testing.T) {
	controls := []completeNativeLifecycleControl{
		{Name: "image_app_path", Fault: "image_app_path", Target: "", Stage: "image", Rejection: "RECEIVER_ACTUAL_CONTAINER", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_data_path", Fault: "image_data_path", Target: "", Stage: "image", Rejection: "RECEIVER_ACTUAL_CONTAINER", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_container_utf8", Fault: "image_container_utf8", Target: "", Stage: "image", Rejection: "RECEIVER_ACTUAL_CONTAINER", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_outcome", Fault: "image_outcome", Target: "", Stage: "image", Rejection: "RECEIVER_INSTALLED_IMAGE_BINDING", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_scope", Fault: "image_scope", Target: "", Stage: "image", Rejection: "RECEIVER_INSTALLED_IMAGE_BINDING", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_build", Fault: "image_build", Target: "", Stage: "image", Rejection: "RECEIVER_INSTALLED_IMAGE_BINDING", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_installed_path", Fault: "image_installed_path", Target: "", Stage: "image", Rejection: "RECEIVER_INSTALLED_IMAGE_BINDING", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_executable_flag", Fault: "image_executable_flag", Target: "", Stage: "image", Rejection: "RECEIVER_INSTALLED_IMAGE_BINDING", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_missing", Fault: "image_missing", Target: "", Stage: "image", Rejection: "RECEIVER_IMAGE_DIFFERENCE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_extra", Fault: "image_extra", Target: "", Stage: "image", Rejection: "RECEIVER_IMAGE_DIFFERENCE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_changed", Fault: "image_changed", Target: "", Stage: "image", Rejection: "RECEIVER_IMAGE_DIFFERENCE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_identifier", Fault: "image_identifier", Target: "", Stage: "image", Rejection: "RECEIVER_EXACT_EXECUTABLE_DYLIBS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_executable", Fault: "image_executable", Target: "", Stage: "image", Rejection: "RECEIVER_EXACT_EXECUTABLE_DYLIBS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_info_digest", Fault: "image_info_digest", Target: "", Stage: "image", Rejection: "RECEIVER_EXACT_EXECUTABLE_DYLIBS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "image_dylib_bytes", Fault: "image_dylib_bytes", Target: "", Stage: "image", Rejection: "RECEIVER_EXACT_EXECUTABLE_DYLIBS", Options: completeNativeLifecycleTestOptions{}},
	}
	for _, control := range controls {
		t.Run(control.Name, func(t *testing.T) { completeNativeLifecycleControlRun(t, control) })
	}
}
