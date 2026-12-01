package main

import "testing"

// These are synthetic original-byte parser controls, not native runs.
func TestCompleteNativeCaseLifecyclePositiveBranches(t *testing.T) {
	controls := []completeNativeLifecycleControl{
		{Name: "case_shutdown", Fault: "positive", Target: "", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{}},
		{Name: "case_booted", Fault: "positive", Target: "", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{InitialState: "Booted"}},
		{Name: "case_created", Fault: "positive", Target: "", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{Created: true}},
		{Name: "case_clipboard", Fault: "positive", Target: "", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{Clipboard: true}},
		{Name: "case_original_live_signing", Fault: "positive", Target: "", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{Requirement: "BRG26", LiveSigning: true}},
		{Name: "dedicated_target", Fault: "positive", Target: "", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{Kind: "dedicated53", Requirement: "T01", InitialState: "Booted"}},
		{Name: "dedicated_fn04_clipboard", Fault: "positive", Target: "", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{Kind: "dedicated53", Requirement: "FN04", Clipboard: true}},
		{Name: "dedicated_m02_two_roles_created", Fault: "positive", Target: "", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{Kind: "dedicated53", Requirement: "M02", Created: true}},
		{Name: "deduplicated_empty_stderr", Fault: "deduplicated_empty_stderr", Target: "receiver-install", Stage: "all", Rejection: "", Options: completeNativeLifecycleTestOptions{}},
	}
	for _, control := range controls {
		t.Run(control.Name, func(t *testing.T) { completeNativeLifecycleControlRun(t, control) })
	}
}

// These are synthetic original-byte parser controls, not native runs.
func TestCompleteNativeCaseXCTestOriginals(t *testing.T) {
	controls := []completeNativeLifecycleControl{
		{Name: "xctest_start_pid", Fault: "xctest_start_pid", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_pgid", Fault: "xctest_pgid", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_outer_pid", Fault: "xctest_outer_pid", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_startup_bound", Fault: "xctest_startup_bound", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_whole_bound", Fault: "xctest_whole_bound", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_private_path", Fault: "xctest_private_path", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_other_method", Fault: "xctest_other_method", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_parallel", Fault: "xctest_parallel", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_extra_start", Fault: "xctest_extra_start", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_START", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_wrong_finish_pid", Fault: "xctest_wrong_finish_pid", Target: "", Stage: "xctest", Rejection: "XCTEST_REAP_AND_GROUP_CLOSURE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_nonzero", Fault: "xctest_nonzero", Target: "", Stage: "xctest", Rejection: "XCTEST_REAP_AND_GROUP_CLOSURE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_summary_disagrees", Fault: "xctest_summary_disagrees", Target: "", Stage: "xctest", Rejection: "XCTEST_REAP_AND_GROUP_CLOSURE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_unreaped", Fault: "xctest_unreaped", Target: "", Stage: "xctest", Rejection: "XCTEST_REAP_AND_GROUP_CLOSURE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_pending_error", Fault: "xctest_pending_error", Target: "", Stage: "xctest", Rejection: "XCTEST_REAP_AND_GROUP_CLOSURE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_before_present", Fault: "xctest_before_present", Target: "", Stage: "xctest", Rejection: "XCTEST_REAP_AND_GROUP_CLOSURE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_after_unknown", Fault: "xctest_after_unknown", Target: "", Stage: "xctest", Rejection: "XCTEST_REAP_AND_GROUP_CLOSURE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_forced_group_cleanup", Fault: "xctest_forced_group_cleanup", Target: "", Stage: "xctest", Rejection: "XCTEST_REAP_AND_GROUP_CLOSURE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_valid_signal_history", Fault: "xctest_valid_signal_history", Target: "", Stage: "xctest", Rejection: "", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_signal_order", Fault: "xctest_signal_order", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_SIGNAL_SEQUENCE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_signal_duplicate", Fault: "xctest_signal_duplicate", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_SIGNAL_SEQUENCE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_signal_unknown", Fault: "xctest_signal_unknown", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_SIGNAL_SEQUENCE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_signal_absence_missing", Fault: "xctest_signal_absence_missing", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_SIGNAL_SEQUENCE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_signal_extra", Fault: "xctest_signal_extra", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_SIGNAL_SEQUENCE", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_start_before_source", Fault: "xctest_start_before_source", Target: "", Stage: "xctest", Rejection: "XCTEST_OWNER_SOURCE_INTERVAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_finish_after_source", Fault: "xctest_finish_after_source", Target: "", Stage: "xctest", Rejection: "XCTEST_OWNER_SOURCE_INTERVAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "xctest_nonpositive_interval", Fault: "xctest_nonpositive_interval", Target: "", Stage: "xctest", Rejection: "XCTEST_OWNER_SOURCE_INTERVAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "ready_false", Fault: "ready_false", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_READY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "ready_extra", Fault: "ready_extra", Target: "", Stage: "xctest", Rejection: "XCTEST_ORIGINAL_READY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "log_wrong_method", Fault: "log_wrong_method", Target: "", Stage: "xctest", Rejection: "XCTEST_EXACT_ONE_METHOD_PASS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "log_failed", Fault: "log_failed", Target: "", Stage: "xctest", Rejection: "XCTEST_EXACT_ONE_METHOD_PASS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "log_second_method", Fault: "log_second_method", Target: "", Stage: "xctest", Rejection: "XCTEST_EXACT_ONE_METHOD_PASS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "log_terminal_missing", Fault: "log_terminal_missing", Target: "", Stage: "xctest", Rejection: "XCTEST_EXACT_ONE_METHOD_PASS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "log_utf8", Fault: "log_utf8", Target: "", Stage: "xctest", Rejection: "XCTEST_FULL_LOG", Options: completeNativeLifecycleTestOptions{}},
		{Name: "log_empty", Fault: "log_empty", Target: "", Stage: "xctest", Rejection: "XCTEST_FULL_LOG", Options: completeNativeLifecycleTestOptions{}},
		{Name: "log_over_cap", Fault: "log_over_cap", Target: "", Stage: "xctest", Rejection: "XCTEST_FULL_LOG", Options: completeNativeLifecycleTestOptions{}},
		{Name: "log_exact_cap", Fault: "log_exact_cap", Target: "", Stage: "xctest", Rejection: "", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_body_claim", Fault: "private_body_claim", Target: "", Stage: "xctest", Rejection: "XCTEST_TRUTHFUL_PRIVATE_INVENTORY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_intake_claim", Fault: "private_intake_claim", Target: "", Stage: "xctest", Rejection: "XCTEST_TRUTHFUL_PRIVATE_INVENTORY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_path", Fault: "private_path", Target: "", Stage: "xctest", Rejection: "XCTEST_TRUTHFUL_PRIVATE_INVENTORY", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_empty", Fault: "private_empty", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_BOUNDS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_total_cap", Fault: "private_total_cap", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_BOUNDS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_count", Fault: "private_count", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_BOUNDS", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_total", Fault: "private_total", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_TOTAL", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_member_cap", Fault: "private_member_cap", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_ROW", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_negative", Fault: "private_negative", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_ROW", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_member_escape", Fault: "private_member_escape", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_ROW", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_member_extra", Fault: "private_member_extra", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_ROW", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_hash", Fault: "private_hash", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_ROW", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_row_type", Fault: "private_row_type", Target: "", Stage: "xctest", Rejection: "XCTEST_PRIVATE_INVENTORY_ROW", Options: completeNativeLifecycleTestOptions{}},
		{Name: "private_at_total_cap", Fault: "private_at_total_cap", Target: "", Stage: "xctest", Rejection: "", Options: completeNativeLifecycleTestOptions{}},
		{Name: "missing_xctest_start", Fault: "missing_xctest_start", Target: "", Stage: "xctest", Rejection: "CASE_PHYSICAL_MISSING", Options: completeNativeLifecycleTestOptions{}},
		{Name: "missing_ready", Fault: "missing_ready", Target: "", Stage: "xctest", Rejection: "CASE_PHYSICAL_MISSING", Options: completeNativeLifecycleTestOptions{}},
		{Name: "missing_private_inventory", Fault: "missing_private_inventory", Target: "", Stage: "xctest", Rejection: "CASE_PHYSICAL_MISSING", Options: completeNativeLifecycleTestOptions{}},
	}
	for _, control := range controls {
		t.Run(control.Name, func(t *testing.T) { completeNativeLifecycleControlRun(t, control) })
	}
}
