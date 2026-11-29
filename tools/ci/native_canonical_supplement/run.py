"""Execute the exact native supplement structural cohort from the selected source.

This scoped route reuses the qualified focused Go JSON command budget and the
unchanged process owner, source snapshots, toolchain, and resource thresholds.
It preserves all443 original named events plus13 additive identity controls (456 total) and13 original programs; native acceptance remains separate.
"""
from pathlib import Path
import hashlib
import importlib.util
import json
import os
import platform
import re
import shutil
import stat
import sys
import traceback

sys.dont_write_bytecode = True
SOURCE = "ab430222f5f66e43c51faa4b2a3a16da630e56ed"
TREE = "553f53414941a873701cb37671d9ea4d262a3e2e"
PARENTS = ("e099477cfa3911c73aa30f5e1a78337c47196390",)
BRANCH = "probe/cherri-p10r15-native-canonical122-ab43022-20261129"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
ROOT_PACKAGE = "github.com/electrikmilk/cherri"
DEPENDENCY_SHA = "5a2416c706b15e4daf7221061f2526c172d3c69353469e4114fcb4237dd26d48"
REQUIRED_PARENTS = [
    "TestBackendRecovery10CaptureOrderNative",
    "TestBackendRecovery10CaptureOrderUnit",
    "TestBackendRecovery14ValueBlockReturnNative",
    "TestBackendRecovery14ValueBlockReturnUnit",
    "TestBackendRecovery15JoinedTransportNative",
    "TestBackendRecovery15JoinedTransportUnit",
    "TestBackendRecovery15LoweringFailurePropagation",
    "TestP15NativeCompleteSupplementExportGuards",
    "TestP15NativeCompleteSupplementFixtureExport",
    "TestP15NativeValueBlockClipboardIdentity",
    "TestP15RP14TypedCaptureNative",
    "TestP15RP14TypedCaptureUnit",
    "TestP15RP26CallerInputVoidNative",
    "TestP15RP26PartialMarkerInputBoundaries"
]
REQUIRED_IDENTITIES = [
    "TestBackendRecovery10CaptureOrderNative",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/Clipboard",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/Clipboard/after_mutation",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/Clipboard/deferred",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/Clipboard/duplicate",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/Clipboard/getvariable_system_token",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/Clipboard/remove",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/Clipboard/wrong_identity",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/Clipboard/wrong_system",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/native.ref(\"Clipboard\")",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/native.ref(\"Clipboard\")/after_mutation",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/native.ref(\"Clipboard\")/deferred",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/native.ref(\"Clipboard\")/duplicate",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/native.ref(\"Clipboard\")/getvariable_system_token",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/native.ref(\"Clipboard\")/remove",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/native.ref(\"Clipboard\")/wrong_identity",
    "TestBackendRecovery10CaptureOrderNative/clipboard_snapshot/native.ref(\"Clipboard\")/wrong_system",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/duplicate_call",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/duplicate_effect",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/late_capture",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/late_consumer_read",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/late_effect",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/late_effects",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/missing_saved_use",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/scope_rebinding",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/swapped_effects",
    "TestBackendRecovery10CaptureOrderNative/joined_capture_order/wrong_binding",
    "TestBackendRecovery10CaptureOrderNative/named_effects",
    "TestBackendRecovery10CaptureOrderNative/named_effects/accepted_bindings",
    "TestBackendRecovery10CaptureOrderNative/named_effects/aggregate_snapshots",
    "TestBackendRecovery10CaptureOrderNative/named_effects/aggregate_snapshots/list",
    "TestBackendRecovery10CaptureOrderNative/named_effects/aggregate_snapshots/map",
    "TestBackendRecovery10CaptureOrderNative/named_effects/argument_snapshots",
    "TestBackendRecovery10CaptureOrderNative/named_effects/argument_snapshots/custom",
    "TestBackendRecovery10CaptureOrderNative/named_effects/argument_snapshots/custom_fstring",
    "TestBackendRecovery10CaptureOrderNative/named_effects/argument_snapshots/function",
    "TestBackendRecovery10CaptureOrderNative/named_effects/argument_snapshots/function_fstring",
    "TestBackendRecovery10CaptureOrderNative/named_effects/default_effects_once",
    "TestBackendRecovery10CaptureOrderNative/named_effects/default_effects_once/c01Defaults()",
    "TestBackendRecovery10CaptureOrderNative/named_effects/default_effects_once/c01Defaults(b:text(\"P15_C01_EXPLICIT_B\"))",
    "TestBackendRecovery10CaptureOrderNative/named_effects/default_effects_once/c01Defaults(b:text(\"P15_C01_EXPLICIT_B\"),a:text(\"P15_C01_EXPLICIT_A\"))",
    "TestBackendRecovery10CaptureOrderNative/named_effects/default_effects_once/c01Defaults(text(\"P15_C01_EXPLICIT_A\"))",
    "TestBackendRecovery10CaptureOrderNative/named_effects/default_effects_once/earlier_parameter_scope",
    "TestBackendRecovery10CaptureOrderNative/named_effects/default_guards",
    "TestBackendRecovery10CaptureOrderNative/named_effects/nested_custom_result",
    "TestBackendRecovery10CaptureOrderNative/named_effects/snapshot_boundaries",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/custom_primary",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/custom_primary/producer_after_binding",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/custom_reverse",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/custom_reverse/producer_after_binding",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/function_alias",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/function_alias/producer_after_binding",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/function_mixed",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/function_mixed/producer_after_binding",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/function_positional",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/function_positional/producer_after_binding",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/function_reverse",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/function_reverse/producer_after_binding",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/native_action_healthy_control",
    "TestBackendRecovery10CaptureOrderNative/named_effects/written_order_and_owners/native_action_healthy_control/producer_after_binding",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Clipboard",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Clipboard/changed_result_label",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Clipboard/extra_attachment",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Clipboard/missing_terminal",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Clipboard/swapped_capture_fields",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Clipboard/transformed_capture",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Clipboard/unchanged_control",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Clipboard/wrong_terminal_producer",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Variable",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Variable/changed_result_label",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Variable/extra_attachment",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Variable/missing_terminal",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Variable/swapped_capture_fields",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Variable/transformed_capture",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Variable/unchanged_control",
    "TestBackendRecovery10CaptureOrderNative/terminal_consumers/Variable/wrong_terminal_producer",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/false",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/false/after_mutation",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/false/deferred",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/false/duplicate",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/false/remove",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/false/wrong_identity",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/false/wrong_initial",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/false/wrong_source",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/true",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/true/after_mutation",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/true/deferred",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/true/duplicate",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/true/remove",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/true/wrong_identity",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/true/wrong_initial",
    "TestBackendRecovery10CaptureOrderNative/variable_snapshot/true/wrong_source",
    "TestBackendRecovery10CaptureOrderUnit",
    "TestBackendRecovery10CaptureOrderUnit/named_effects",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/custom_primary_duplicate",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/custom_primary_missing_other",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/custom_unknown",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_alias_duplicate",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_ambiguous_alias_reuse",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_duplicate_named",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_duplicate_primary",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_extra_positional",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_extra_with_reserved_name",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_missing",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_required_optional_value",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_unknown",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_zero_arity",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/function_zero_unknown",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_duplicate_named",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_duplicate_primary",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_extra_after_named",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_extra_positional",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_missing_named",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_missing_primary",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_missing_reordered",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_unknown",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_unknown_unicode",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/invalid_bindings/native_zero_arity",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/written_order_flow",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/written_order_flow/named_read_before_write",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/written_order_flow/named_write_before_read",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/written_order_flow/positional_read_before_write",
    "TestBackendRecovery10CaptureOrderUnit/named_effects/written_order_flow/positional_write_before_read",
    "TestBackendRecovery14ValueBlockReturnNative",
    "TestBackendRecovery14ValueBlockReturnNative/both_branches_return",
    "TestBackendRecovery14ValueBlockReturnNative/both_branches_return/extra_void_after_return",
    "TestBackendRecovery14ValueBlockReturnNative/both_branches_return/return_outside_guard",
    "TestBackendRecovery14ValueBlockReturnNative/both_branches_return/reversed_return_guard",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/missing_child_exit",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/missing_clear",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/output_implicit_input",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/parent_before_call",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/removed_dispatch_marker_guard",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/wrong_dispatch_marker_branch",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/wrong_dispatch_marker_reference",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/wrong_dispatch_marker_value",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/wrong_function_target",
    "TestBackendRecovery14ValueBlockReturnNative/child_bare_return/wrong_self_flag",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/missing_child_exit",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/parent_before_call",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/removed_dispatch_marker_guard",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/return_outside_guard",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/reversed_return_guard",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/wrong_dispatch_marker_branch",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/wrong_dispatch_marker_reference",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/wrong_dispatch_marker_value",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/wrong_function_target",
    "TestBackendRecovery14ValueBlockReturnNative/child_early_return/wrong_self_flag",
    "TestBackendRecovery14ValueBlockReturnNative/identity/canonical_alpha",
    "TestBackendRecovery14ValueBlockReturnNative/identity/casefold_group_collision",
    "TestBackendRecovery14ValueBlockReturnNative/identity/casefold_uuid_collision",
    "TestBackendRecovery14ValueBlockReturnNative/identity/extra_action",
    "TestBackendRecovery14ValueBlockReturnNative/identity/late_producer",
    "TestBackendRecovery14ValueBlockReturnNative/identity/malformed_group",
    "TestBackendRecovery14ValueBlockReturnNative/identity/malformed_uuid",
    "TestBackendRecovery14ValueBlockReturnNative/identity/missing_final_action",
    "TestBackendRecovery14ValueBlockReturnNative/identity/reconciled_bound_output_name",
    "TestBackendRecovery14ValueBlockReturnNative/identity/unexpected_native_parameter",
    "TestBackendRecovery14ValueBlockReturnNative/identity/wrong_integer_kind",
    "TestBackendRecovery14ValueBlockReturnNative/identity/zero_group",
    "TestBackendRecovery14ValueBlockReturnNative/identity/zero_uuid",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/bool_integer_carrier",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/bypassed_join_result",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/clipboard_token_string_envelope",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/missing_void_boundary",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/nonbare_void_boundary",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/overwritten_loop_yield",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/swapped_branch_values",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/swapped_join_references",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/unused_value_leak",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/wrong_each_variable",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/wrong_menu_label",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/wrong_multiple_count",
    "TestBackendRecovery14ValueBlockReturnNative/joined_values/zero_became_one",
    "TestBackendRecovery14ValueBlockReturnNative/main_bare_return",
    "TestBackendRecovery14ValueBlockReturnNative/main_bare_return/missing_clear",
    "TestBackendRecovery14ValueBlockReturnNative/main_bare_return/noise_after_clear",
    "TestBackendRecovery14ValueBlockReturnNative/main_bare_return/output_implicit_input",
    "TestBackendRecovery14ValueBlockReturnNative/main_early_return",
    "TestBackendRecovery14ValueBlockReturnNative/main_early_return/missing_void_boundary",
    "TestBackendRecovery14ValueBlockReturnNative/main_early_return/return_outside_guard",
    "TestBackendRecovery14ValueBlockReturnNative/main_early_return/reversed_return_guard",
    "TestBackendRecovery14ValueBlockReturnNative/zero_iteration_return",
    "TestBackendRecovery14ValueBlockReturnNative/zero_iteration_return/missing_void_boundary",
    "TestBackendRecovery14ValueBlockReturnNative/zero_iteration_return/nonbare_void_boundary",
    "TestBackendRecovery14ValueBlockReturnNative/zero_iteration_return/zero_became_one",
    "TestBackendRecovery14ValueBlockReturnUnit",
    "TestBackendRecovery14ValueBlockReturnUnit/illegal_loop_yield",
    "TestBackendRecovery14ValueBlockReturnUnit/illegal_loop_yield/missing",
    "TestBackendRecovery14ValueBlockReturnUnit/illegal_loop_yield/outside_span",
    "TestBackendRecovery14ValueBlockReturnUnit/illegal_loop_yield/wrong_code",
    "TestBackendRecovery14ValueBlockReturnUnit/illegal_yield",
    "TestBackendRecovery14ValueBlockReturnUnit/illegal_yield/missing",
    "TestBackendRecovery14ValueBlockReturnUnit/illegal_yield/outside_span",
    "TestBackendRecovery14ValueBlockReturnUnit/illegal_yield/wrong_code",
    "TestBackendRecovery14ValueBlockReturnUnit/missing_if_branch",
    "TestBackendRecovery14ValueBlockReturnUnit/missing_if_branch/missing",
    "TestBackendRecovery14ValueBlockReturnUnit/missing_if_branch/outside_span",
    "TestBackendRecovery14ValueBlockReturnUnit/missing_if_branch/wrong_code",
    "TestBackendRecovery14ValueBlockReturnUnit/missing_menu_branch",
    "TestBackendRecovery14ValueBlockReturnUnit/missing_menu_branch/missing",
    "TestBackendRecovery14ValueBlockReturnUnit/missing_menu_branch/outside_span",
    "TestBackendRecovery14ValueBlockReturnUnit/missing_menu_branch/wrong_code",
    "TestBackendRecovery14ValueBlockReturnUnit/overwritten_yield",
    "TestBackendRecovery14ValueBlockReturnUnit/overwritten_yield/missing",
    "TestBackendRecovery14ValueBlockReturnUnit/overwritten_yield/outside_span",
    "TestBackendRecovery14ValueBlockReturnUnit/overwritten_yield/wrong_code",
    "TestBackendRecovery14ValueBlockReturnUnit/semantic_both_branches_return",
    "TestBackendRecovery14ValueBlockReturnUnit/semantic_child_bare_return",
    "TestBackendRecovery14ValueBlockReturnUnit/semantic_child_early_return",
    "TestBackendRecovery14ValueBlockReturnUnit/semantic_main_bare_return",
    "TestBackendRecovery14ValueBlockReturnUnit/semantic_main_early_return",
    "TestBackendRecovery14ValueBlockReturnUnit/semantic_zero_iteration_return",
    "TestBackendRecovery14ValueBlockReturnUnit/type_branch",
    "TestBackendRecovery14ValueBlockReturnUnit/type_choice",
    "TestBackendRecovery14ValueBlockReturnUnit/type_each",
    "TestBackendRecovery14ValueBlockReturnUnit/type_empty",
    "TestBackendRecovery14ValueBlockReturnUnit/type_seed",
    "TestBackendRecovery14ValueBlockReturnUnit/type_values",
    "TestBackendRecovery14ValueBlockReturnUnit/void_yield",
    "TestBackendRecovery14ValueBlockReturnUnit/void_yield/missing",
    "TestBackendRecovery14ValueBlockReturnUnit/void_yield/outside_span",
    "TestBackendRecovery14ValueBlockReturnUnit/void_yield/wrong_code",
    "TestBackendRecovery14ValueBlockReturnUnit/wrong_branch_type",
    "TestBackendRecovery14ValueBlockReturnUnit/wrong_loop_element",
    "TestBackendRecovery14ValueBlockReturnUnit/wrong_menu_type",
    "TestBackendRecovery15JoinedTransportNative",
    "TestBackendRecovery15JoinedTransportNative/oracle/after_input",
    "TestBackendRecovery15JoinedTransportNative/oracle/base_predicate",
    "TestBackendRecovery15JoinedTransportNative/oracle/base_result",
    "TestBackendRecovery15JoinedTransportNative/oracle/base_threshold",
    "TestBackendRecovery15JoinedTransportNative/oracle/before_input",
    "TestBackendRecovery15JoinedTransportNative/oracle/default_branch",
    "TestBackendRecovery15JoinedTransportNative/oracle/default_empty_shape",
    "TestBackendRecovery15JoinedTransportNative/oracle/default_false_kind",
    "TestBackendRecovery15JoinedTransportNative/oracle/duplicate_producer",
    "TestBackendRecovery15JoinedTransportNative/oracle/empty_marked_absent",
    "TestBackendRecovery15JoinedTransportNative/oracle/extra_action",
    "TestBackendRecovery15JoinedTransportNative/oracle/final_consumer",
    "TestBackendRecovery15JoinedTransportNative/oracle/magic_guard",
    "TestBackendRecovery15JoinedTransportNative/oracle/main_callee",
    "TestBackendRecovery15JoinedTransportNative/oracle/main_return",
    "TestBackendRecovery15JoinedTransportNative/oracle/malformed_group_reconciled",
    "TestBackendRecovery15JoinedTransportNative/oracle/malformed_producer_reconciled",
    "TestBackendRecovery15JoinedTransportNative/oracle/marker_guard",
    "TestBackendRecovery15JoinedTransportNative/oracle/missing_action",
    "TestBackendRecovery15JoinedTransportNative/oracle/nested_caller",
    "TestBackendRecovery15JoinedTransportNative/oracle/nested_depth",
    "TestBackendRecovery15JoinedTransportNative/oracle/omitted_marked_present",
    "TestBackendRecovery15JoinedTransportNative/oracle/presence_reads_value",
    "TestBackendRecovery15JoinedTransportNative/oracle/presence_truthiness",
    "TestBackendRecovery15JoinedTransportNative/oracle/real_control_code",
    "TestBackendRecovery15JoinedTransportNative/oracle/recursive_argument",
    "TestBackendRecovery15JoinedTransportNative/oracle/recursive_callee",
    "TestBackendRecovery15JoinedTransportNative/oracle/recursive_caller",
    "TestBackendRecovery15JoinedTransportNative/oracle/recursive_decrement",
    "TestBackendRecovery15JoinedTransportNative/oracle/recursive_result",
    "TestBackendRecovery15JoinedTransportNative/oracle/recursive_self_target",
    "TestBackendRecovery15JoinedTransportNative/oracle/recursive_slot",
    "TestBackendRecovery15JoinedTransportNative/oracle/route_caller",
    "TestBackendRecovery15JoinedTransportNative/oracle/supplied_caller",
    "TestBackendRecovery15JoinedTransportNative/oracle/supplied_false_kind",
    "TestBackendRecovery15JoinedTransportNative/oracle/supplied_shape",
    "TestBackendRecovery15JoinedTransportNative/oracle/zero_group_reconciled",
    "TestBackendRecovery15JoinedTransportNative/oracle/zero_producer_reconciled",
    "TestBackendRecovery15JoinedTransportUnit",
    "TestBackendRecovery15JoinedTransportUnit/wrong_default",
    "TestBackendRecovery15JoinedTransportUnit/wrong_recursive_argument",
    "TestBackendRecovery15JoinedTransportUnit/wrong_recursive_return",
    "TestBackendRecovery15LoweringFailurePropagation",
    "TestBackendRecovery15LoweringFailurePropagation/caller_body",
    "TestBackendRecovery15LoweringFailurePropagation/nested_body",
    "TestBackendRecovery15LoweringFailurePropagation/recursive_body",
    "TestP15NativeCompleteSupplementExportGuards",
    "TestP15NativeCompleteSupplementExportGuards/BRG10/joined_capture_order",
    "TestP15NativeCompleteSupplementExportGuards/BRG14/both_branches_return",
    "TestP15NativeCompleteSupplementExportGuards/BRG14/child_bare_return",
    "TestP15NativeCompleteSupplementExportGuards/BRG14/child_early_return",
    "TestP15NativeCompleteSupplementExportGuards/BRG14/joined_values",
    "TestP15NativeCompleteSupplementExportGuards/BRG14/main_bare_return",
    "TestP15NativeCompleteSupplementExportGuards/BRG14/main_early_return",
    "TestP15NativeCompleteSupplementExportGuards/BRG14/zero_iteration_return",
    "TestP15NativeCompleteSupplementExportGuards/BRG15/full-original-scenario",
    "TestP15NativeCompleteSupplementExportGuards/RP14/full-original-scenario",
    "TestP15NativeCompleteSupplementExportGuards/RP26/bare",
    "TestP15NativeCompleteSupplementExportGuards/RP26/fallthrough",
    "TestP15NativeCompleteSupplementExportGuards/RP26/value",
    "TestP15NativeCompleteSupplementExportGuards/original_input_matrix_bytes",
    "TestP15NativeCompleteSupplementExportGuards/original_input_matrix_bytes/changed_dispatch",
    "TestP15NativeCompleteSupplementExportGuards/original_input_matrix_bytes/changed_value_type",
    "TestP15NativeCompleteSupplementExportGuards/original_input_matrix_bytes/renamed_row",
    "TestP15NativeCompleteSupplementFixtureExport",
    "TestP15NativeCompleteSupplementFixtureExport/BRG10/joined_capture_order",
    "TestP15NativeCompleteSupplementFixtureExport/BRG14/both_branches_return",
    "TestP15NativeCompleteSupplementFixtureExport/BRG14/child_bare_return",
    "TestP15NativeCompleteSupplementFixtureExport/BRG14/child_early_return",
    "TestP15NativeCompleteSupplementFixtureExport/BRG14/joined_values",
    "TestP15NativeCompleteSupplementFixtureExport/BRG14/main_bare_return",
    "TestP15NativeCompleteSupplementFixtureExport/BRG14/main_early_return",
    "TestP15NativeCompleteSupplementFixtureExport/BRG14/zero_iteration_return",
    "TestP15NativeCompleteSupplementFixtureExport/BRG15/full-original-scenario",
    "TestP15NativeCompleteSupplementFixtureExport/RP14/full-original-scenario",
    "TestP15NativeCompleteSupplementFixtureExport/RP26/bare",
    "TestP15NativeCompleteSupplementFixtureExport/RP26/fallthrough",
    "TestP15NativeCompleteSupplementFixtureExport/RP26/value",
    "TestP15NativeValueBlockClipboardIdentity",
    "TestP15NativeValueBlockClipboardIdentity/canonical_unused_identity",
    "TestP15NativeValueBlockClipboardIdentity/casefold_duplicate",
    "TestP15NativeValueBlockClipboardIdentity/duplicate",
    "TestP15NativeValueBlockClipboardIdentity/malformed",
    "TestP15NativeValueBlockClipboardIdentity/missing",
    "TestP15NativeValueBlockClipboardIdentity/non_clipboard_statement_unchanged",
    "TestP15NativeValueBlockClipboardIdentity/unexpected_field",
    "TestP15NativeValueBlockClipboardIdentity/unused_result_has_no_edge",
    "TestP15NativeValueBlockClipboardIdentity/used_result_retains_exact_edge",
    "TestP15NativeValueBlockClipboardIdentity/wrong_input",
    "TestP15NativeValueBlockClipboardIdentity/wrong_type",
    "TestP15NativeValueBlockClipboardIdentity/zero",
    "TestP15RP14TypedCaptureNative",
    "TestP15RP14TypedCaptureNative/bool/late_capture",
    "TestP15RP14TypedCaptureNative/bool/late_read",
    "TestP15RP14TypedCaptureNative/bool/text_coercion",
    "TestP15RP14TypedCaptureNative/bool/wrong_scope",
    "TestP15RP14TypedCaptureNative/bool_to_true",
    "TestP15RP14TypedCaptureNative/clipboard/late_capture",
    "TestP15RP14TypedCaptureNative/clipboard/late_read",
    "TestP15RP14TypedCaptureNative/clipboard/text_coercion",
    "TestP15RP14TypedCaptureNative/clipboard/wrong_scope",
    "TestP15RP14TypedCaptureNative/duplicate_capture",
    "TestP15RP14TypedCaptureNative/list/late_capture",
    "TestP15RP14TypedCaptureNative/list/late_read",
    "TestP15RP14TypedCaptureNative/list/text_coercion",
    "TestP15RP14TypedCaptureNative/list/wrong_scope",
    "TestP15RP14TypedCaptureNative/list_false_to_zero",
    "TestP15RP14TypedCaptureNative/list_reordered",
    "TestP15RP14TypedCaptureNative/map/late_capture",
    "TestP15RP14TypedCaptureNative/map/late_read",
    "TestP15RP14TypedCaptureNative/map/text_coercion",
    "TestP15RP14TypedCaptureNative/map/wrong_scope",
    "TestP15RP14TypedCaptureNative/map_false_to_zero",
    "TestP15RP14TypedCaptureNative/missing_consumer",
    "TestP15RP14TypedCaptureNative/missing_empty_list",
    "TestP15RP14TypedCaptureNative/missing_empty_map",
    "TestP15RP14TypedCaptureNative/number/late_capture",
    "TestP15RP14TypedCaptureNative/number/late_read",
    "TestP15RP14TypedCaptureNative/number/text_coercion",
    "TestP15RP14TypedCaptureNative/number/wrong_scope",
    "TestP15RP14TypedCaptureNative/number_as_text",
    "TestP15RP14TypedCaptureNative/text/late_capture",
    "TestP15RP14TypedCaptureNative/text/late_read",
    "TestP15RP14TypedCaptureNative/text/text_coercion",
    "TestP15RP14TypedCaptureNative/text/wrong_scope",
    "TestP15RP14TypedCaptureUnit",
    "TestP15RP14TypedCaptureUnit/bool_to_number",
    "TestP15RP14TypedCaptureUnit/list_to_map",
    "TestP15RP14TypedCaptureUnit/map_to_list",
    "TestP15RP14TypedCaptureUnit/number_to_text",
    "TestP15RP14TypedCaptureUnit/savedBool",
    "TestP15RP14TypedCaptureUnit/savedClipboard",
    "TestP15RP14TypedCaptureUnit/savedList",
    "TestP15RP14TypedCaptureUnit/savedMap",
    "TestP15RP14TypedCaptureUnit/savedNumber",
    "TestP15RP14TypedCaptureUnit/savedText",
    "TestP15RP26CallerInputVoidNative",
    "TestP15RP26CallerInputVoidNative/bare",
    "TestP15RP26CallerInputVoidNative/bare/oracle/after_input",
    "TestP15RP26CallerInputVoidNative/bare/oracle/bare_clear",
    "TestP15RP26CallerInputVoidNative/bare/oracle/bare_return",
    "TestP15RP26CallerInputVoidNative/bare/oracle/between_input",
    "TestP15RP26CallerInputVoidNative/bare/oracle/duplicate_producer",
    "TestP15RP26CallerInputVoidNative/bare/oracle/extra_action",
    "TestP15RP26CallerInputVoidNative/bare/oracle/fallthrough_clear",
    "TestP15RP26CallerInputVoidNative/bare/oracle/fallthrough_return",
    "TestP15RP26CallerInputVoidNative/bare/oracle/inner_payload_input",
    "TestP15RP26CallerInputVoidNative/bare/oracle/inspect_caller",
    "TestP15RP26CallerInputVoidNative/bare/oracle/inspect_slot",
    "TestP15RP26CallerInputVoidNative/bare/oracle/lookalike_marker",
    "TestP15RP26CallerInputVoidNative/bare/oracle/magic_guard",
    "TestP15RP26CallerInputVoidNative/bare/oracle/main_terminal",
    "TestP15RP26CallerInputVoidNative/bare/oracle/malformed_group_reconciled",
    "TestP15RP26CallerInputVoidNative/bare/oracle/malformed_producer_reconciled",
    "TestP15RP26CallerInputVoidNative/bare/oracle/marker_guard",
    "TestP15RP26CallerInputVoidNative/bare/oracle/missing_action",
    "TestP15RP26CallerInputVoidNative/bare/oracle/outer_payload_input",
    "TestP15RP26CallerInputVoidNative/bare/oracle/real_control_code",
    "TestP15RP26CallerInputVoidNative/bare/oracle/restore_input",
    "TestP15RP26CallerInputVoidNative/bare/oracle/self_target",
    "TestP15RP26CallerInputVoidNative/bare/oracle/zero_group_reconciled",
    "TestP15RP26CallerInputVoidNative/bare/oracle/zero_producer_reconciled",
    "TestP15RP26CallerInputVoidNative/fallthrough",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/after_input",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/bare_clear",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/bare_return",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/between_input",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/duplicate_producer",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/extra_action",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/fallthrough_clear",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/fallthrough_return",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/inner_payload_input",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/inspect_caller",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/inspect_slot",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/lookalike_marker",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/magic_guard",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/main_terminal",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/malformed_group_reconciled",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/malformed_producer_reconciled",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/marker_guard",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/missing_action",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/outer_payload_input",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/real_control_code",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/restore_input",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/self_target",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/zero_group_reconciled",
    "TestP15RP26CallerInputVoidNative/fallthrough/oracle/zero_producer_reconciled",
    "TestP15RP26CallerInputVoidNative/value",
    "TestP15RP26CallerInputVoidNative/value/oracle/after_input",
    "TestP15RP26CallerInputVoidNative/value/oracle/bare_clear",
    "TestP15RP26CallerInputVoidNative/value/oracle/bare_return",
    "TestP15RP26CallerInputVoidNative/value/oracle/between_input",
    "TestP15RP26CallerInputVoidNative/value/oracle/duplicate_producer",
    "TestP15RP26CallerInputVoidNative/value/oracle/extra_action",
    "TestP15RP26CallerInputVoidNative/value/oracle/fallthrough_clear",
    "TestP15RP26CallerInputVoidNative/value/oracle/fallthrough_return",
    "TestP15RP26CallerInputVoidNative/value/oracle/inner_payload_input",
    "TestP15RP26CallerInputVoidNative/value/oracle/inspect_caller",
    "TestP15RP26CallerInputVoidNative/value/oracle/inspect_slot",
    "TestP15RP26CallerInputVoidNative/value/oracle/lookalike_marker",
    "TestP15RP26CallerInputVoidNative/value/oracle/magic_guard",
    "TestP15RP26CallerInputVoidNative/value/oracle/main_terminal",
    "TestP15RP26CallerInputVoidNative/value/oracle/malformed_group_reconciled",
    "TestP15RP26CallerInputVoidNative/value/oracle/malformed_producer_reconciled",
    "TestP15RP26CallerInputVoidNative/value/oracle/marker_guard",
    "TestP15RP26CallerInputVoidNative/value/oracle/missing_action",
    "TestP15RP26CallerInputVoidNative/value/oracle/outer_payload_input",
    "TestP15RP26CallerInputVoidNative/value/oracle/real_control_code",
    "TestP15RP26CallerInputVoidNative/value/oracle/restore_input",
    "TestP15RP26CallerInputVoidNative/value/oracle/self_target",
    "TestP15RP26CallerInputVoidNative/value/oracle/zero_group_reconciled",
    "TestP15RP26CallerInputVoidNative/value/oracle/zero_producer_reconciled",
    "TestP15RP26PartialMarkerInputBoundaries",
    "TestP15RP26PartialMarkerInputBoundaries/empty_dictionary",
    "TestP15RP26PartialMarkerInputBoundaries/magic_only",
    "TestP15RP26PartialMarkerInputBoundaries/marker_only",
    "TestP15RP26PartialMarkerInputBoundaries/present_empty_magic",
    "TestP15RP26PartialMarkerInputBoundaries/valid_private_markers",
    "TestP15RP26PartialMarkerInputBoundaries/wrong_magic",
    "TestP15RP26PartialMarkerInputBoundaries/wrong_marker"
]
REQUIRED_SELECTOR = "^(TestBackendRecovery10CaptureOrderNative|TestBackendRecovery10CaptureOrderUnit|TestBackendRecovery14ValueBlockReturnNative|TestBackendRecovery14ValueBlockReturnUnit|TestBackendRecovery15JoinedTransportNative|TestBackendRecovery15JoinedTransportUnit|TestBackendRecovery15LoweringFailurePropagation|TestP15NativeCompleteSupplementExportGuards|TestP15NativeCompleteSupplementFixtureExport|TestP15NativeValueBlockClipboardIdentity|TestP15RP14TypedCaptureNative|TestP15RP14TypedCaptureUnit|TestP15RP26CallerInputVoidNative|TestP15RP26PartialMarkerInputBoundaries)$"
REQUIRED_CASES = [
    {
        "buildProfile": "debug",
        "caseId": "full-original-scenario",
        "dialect": "v2",
        "originalGraphOracle": "p15RP14CaptureError",
        "originalSourceHelper": "p15RP14Source",
        "requirement": "RP14"
    },
    {
        "buildProfile": "debug",
        "caseId": "joined_capture_order",
        "dialect": "v2",
        "originalGraphOracle": "p15CombinedCaptureOrderError",
        "originalSourceHelper": "p15CombinedCaptureOrderGraph",
        "requirement": "BRG10"
    },
    {
        "buildProfile": "debug",
        "caseId": "joined_values",
        "dialect": "v2",
        "originalGraphOracle": "p15VBGraph",
        "originalSourceHelper": "p15VBCases",
        "requirement": "BRG14"
    },
    {
        "buildProfile": "debug",
        "caseId": "main_early_return",
        "dialect": "v2",
        "originalGraphOracle": "p15VBGraph",
        "originalSourceHelper": "p15VBCases",
        "requirement": "BRG14"
    },
    {
        "buildProfile": "debug",
        "caseId": "main_bare_return",
        "dialect": "v2",
        "originalGraphOracle": "p15VBGraph",
        "originalSourceHelper": "p15VBCases",
        "requirement": "BRG14"
    },
    {
        "buildProfile": "debug",
        "caseId": "both_branches_return",
        "dialect": "v2",
        "originalGraphOracle": "p15VBGraph",
        "originalSourceHelper": "p15VBCases",
        "requirement": "BRG14"
    },
    {
        "buildProfile": "debug",
        "caseId": "zero_iteration_return",
        "dialect": "v2",
        "originalGraphOracle": "p15VBGraph",
        "originalSourceHelper": "p15VBCases",
        "requirement": "BRG14"
    },
    {
        "buildProfile": "debug",
        "caseId": "child_early_return",
        "dialect": "v2",
        "originalGraphOracle": "p15VBGraph",
        "originalSourceHelper": "p15VBCases",
        "requirement": "BRG14"
    },
    {
        "buildProfile": "debug",
        "caseId": "child_bare_return",
        "dialect": "v2",
        "originalGraphOracle": "p15VBGraph",
        "originalSourceHelper": "p15VBCases",
        "requirement": "BRG14"
    },
    {
        "buildProfile": "debug",
        "caseId": "value",
        "dialect": "v2",
        "originalGraphOracle": "p15RP26Graph",
        "originalSourceHelper": "p15RP26Source",
        "requirement": "RP26"
    },
    {
        "buildProfile": "debug",
        "caseId": "bare",
        "dialect": "v2",
        "originalGraphOracle": "p15RP26Graph",
        "originalSourceHelper": "p15RP26Source",
        "requirement": "RP26"
    },
    {
        "buildProfile": "debug",
        "caseId": "fallthrough",
        "dialect": "v2",
        "originalGraphOracle": "p15RP26Graph",
        "originalSourceHelper": "p15RP26Source",
        "requirement": "RP26"
    },
    {
        "buildProfile": "debug",
        "caseId": "full-original-scenario",
        "dialect": "v2",
        "originalGraphOracle": "p15BRG15Graph",
        "originalSourceHelper": "p15BRG15Source",
        "requirement": "BRG15"
    }
]
REQUIRED_AUTHORITY_PINS = {
    "build_profile.go": "c2fcfa5f7a46eda8a16ce3fe7ea8aa6ced74191b38bdb8019aa9623d53aa60ae",
    "language_emit_adapter.go": "3d5b6845843e352322cc3849d751ba3292943c597b436ce25e5dbcd905e2e4b9",
    "p15_binding_defaults_acceptance_test.go": "284b630f0745d668e24d3a1fe43789116430ffd84ca547ed25e2518d03655c7b",
    "p15_brg15_joined_transport_test.go": "9057c6665be907cbedc3de764a3dac1da949c094cce01ddef1489c356510f0f8",
    "p15_call_order_test.go": "4dfe0da5d869269c435933f622423a47b74d02c6ff5667f7b40a8211b0d17c06",
    "p15_combined_capture_order_test.go": "fe02afec08c09da39d637893829670754840d7d612a8ed02167e89652c362ec6",
    "p15_combined_value_blocks_test.go": "a9b66e07efb04d9335eefd52c0b41893fc48bec9c2896bad7a037c5d50f2978b",
    "p15_function_transport_strict_oracle_test.go": "0ed0e1043897ffc818e1db5d83e77f292cf3fc0cb8c191c75d9fe12ced646e1c",
    "p15_rp26_caller_input_void_test.go": "982b9e94e4870fd40b08f378ba3b4a8e48f195259b449d0efe6a391069d9e363",
    "p15_short_circuit_test.go": "0ce9802e470d8a1b0e7f116294bfadaf21e2d311374225e2ecc78437e027bbe5",
    "p15_typed_capture_acceptance_test.go": "74f1f2bfa24ff273c1a29ad343cdbb8e5e173f7fcb37f76af3b7a28c26322474",
    "tests/language-v2/rp26-partial-marker-inputs.json": "daaf59cfe0961598548c8d6f7756cd9adb1f118b0161e029ab337b6c8dbd8433",
    "tests/language-v2/v2-brg14-value-block-return.cherri": "e4f14667ab4b2e03d9133c592d55fbd507b130d21b2c660484a944b12cb48ff0",
    "tests/language-v2/v2-brg15-joined-transport.cherri": "47d8c52e5e9707ad9421cca1bd8c7b646ee5ebe32d535acd6dd001217985f697",
    "tests/language-v2/v2-rp26-caller-input-void.cherri": "05468279cb487a100815d5eb0d4068b381a5958c6a19d90c6f8c1a46db41c10e",
    "tests/runtime_poc/CherriBindingCapturePOC.cherri": "4c649f8d53ed164b73a0324b7941999e5c9e849d28670655fafc13c87cee5558"
}
SOURCE_STREAM_PARSER_SHA = "71b843d5272ff0bed52b2ad89674959c55e041d7b2c6b0e1ad72fe65071e02d2"
PREFIX = "tools/ci/native_canonical_supplement/"
CONTROLLER_FILES = [".github/workflows/p10r15-native-canonical-122.yml", PREFIX+"run.py", PREFIX+"owned_source_process.py",
                    PREFIX+"module_prerequisite.py", PREFIX+"dependency-binding.original.json"]

def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def validate_go(raw, packages, required):
    events = [json.loads(line) for line in raw.decode("utf-8").splitlines() if line.strip()]
    require(events and all(type(e) is dict for e in events), "ORIGINAL_GO_EVENTS")
    require(not any(e.get("Action") in ("fail", "skip") for e in events), "FAILED_OR_SKIPPED_GO_EVENT")
    passed_packages = [e["Package"] for e in events if e.get("Action") == "pass" and not e.get("Test")]
    require(sorted(passed_packages) == sorted(packages), "EXACT_COMPLETE_PACKAGE_TERMINALS")
    passed = [(e["Package"], e["Test"]) for e in events if e.get("Action") == "pass" and e.get("Test")]
    require(len(passed) == len(set(passed)), "DUPLICATE_NAMED_TERMINAL")
    for package, name in required:
        require(passed.count((package, name)) == 1, "MISSING_REQUIRED_PARENT:"+name)
    return {"packages": passed_packages, "namedPasses": len(passed), "requiredParents": required,
            "failed": 0, "skipped": 0, "originalStreamSHA256": sha(raw)}


def validate_supplement_exports(raw, source, before):
    # The original source-bound stream parser owns every RUN/output/PASS edge.
    # These records are compiled structural exports, never native observations.
    parser_path = source/"tools/shortcuts-simulator-qa/native_go_fixture_stream.py"
    require(sha(parser_path.read_bytes()) == SOURCE_STREAM_PARSER_SHA and
            before["files"]["tools/shortcuts-simulator-qa/native_go_fixture_stream.py"]["sha256"] == SOURCE_STREAM_PARSER_SHA,
            "EXACT_ORIGINAL_FIXTURE_STREAM_PARSER")
    spec = importlib.util.spec_from_file_location("native_supplement_original_stream", parser_path)
    parser = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(parser)
    cases = {"TestP15NativeCompleteSupplementFixtureExport/"+row["requirement"]+"/"+row["caseId"]:row
             for row in REQUIRED_CASES}
    require(len(cases)==13, "EXACT_THIRTEEN_REVIEWED_PROGRAMS")
    def fixture(value, expected):
        require(type(value) is dict and value.get("schema")=="cherri-native-complete-supplement-fixture/1" and
                value.get("requirement")==expected["requirement"] and value.get("caseId")==expected["caseId"] and
                value.get("dialect")==expected["dialect"] and value.get("buildProfile")==expected["buildProfile"] and
                value.get("originalSourceHelper")==expected["originalSourceHelper"] and
                value.get("originalGraphOracle")==expected["originalGraphOracle"],
                "EXACT_ORIGINAL_EXPORTED_CASE")
        for key in ("nativeExecuted","rawNativeTypesObserved","rawNativeValuesObserved","formalAcceptanceGranted"):
            require(value.get(key) is False, "STRUCTURAL_EXPORT_IS_NOT_NATIVE_ACCEPTANCE")
        original_source=parser._decoded(value.get("sourceBase64"),value.get("sourceBytes"),
                                        value.get("sourceSha256"),1024*1024)
        unsigned=parser._decoded(value.get("unsignedBase64"),value.get("unsignedBytes"),
                                 value.get("unsignedSha256"),2*1024*1024)
        require(original_source and unsigned and value.get("sourceAuthorities")==REQUIRED_AUTHORITY_PINS,
                "COMPLETE_ORIGINAL_SOURCE_AND_UNSIGNED_BINDINGS")
        for path,digest in REQUIRED_AUTHORITY_PINS.items():
            require(before["files"][path]["sha256"]==digest, "EXACT_CURRENT_SOURCE_AUTHORITY")
        if expected["requirement"]=="RP26":
            matrix=parser._decoded(value.get("inputMatrixBase64"),value.get("inputMatrixBytes"),
                                   value.get("inputMatrixSha256"),1024*1024)
            require(matrix==(source/"tests/language-v2/rp26-partial-marker-inputs.json").read_bytes(),
                    "ORIGINAL_SEVEN_INPUT_BYTES")
        return value
    parsed=parser.parse_complete_exports(
        raw,expected_sha256=sha(raw),package=ROOT_PACKAGE,required_events=frozenset(REQUIRED_IDENTITIES),
        case_by_test=cases,marker_text="P15_NATIVE_COMPLETE_SUPPLEMENT_FIXTURE",
        marker=re.compile(r"^\s*p15_native_complete_supplement_export_test.go:[0-9]+: P15_NATIVE_COMPLETE_SUPPLEMENT_FIXTURE "
                          r"sha256=([0-9a-f]{64}) bytes=([1-9][0-9]*) base64=([A-Za-z0-9+/]+={0,2})$"),
        validate_fixture=fixture,max_jsonl=64*1024*1024,max_export=2*1024*1024)
    return {test:parsed[test] for test in sorted(cases)}


def main():
    require(len(sys.argv) == 1 and platform.system() == "Linux" and platform.machine() in ("aarch64", "arm64"),
            "FIXED_NATIVE_LINUX_ARM64_ROUTE")
    environ = dict(os.environ)
    event = json.loads(Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    require(environ["GITHUB_REPOSITORY"] == "davidpovarsky/cherri" and
            environ["GITHUB_EVENT_NAME"] == "create" and event.get("ref_type") == "branch" and
            event.get("ref") == BRANCH and environ["GITHUB_REF"] == "refs/heads/"+BRANCH and
            environ["GITHUB_RUN_ATTEMPT"] == "1", "FIRST_EXACT_CREATE_EVENT")
    controller_sha = environ["GITHUB_SHA"]
    require(re.fullmatch("[0-9a-f]{40}", controller_sha) is not None, "CONTROLLER_SHA")
    workspace = Path(environ["GITHUB_WORKSPACE"]).resolve(strict=True)
    controller, source = workspace/"controller", workspace/"source"
    for directory in (controller, source):
        require(directory.resolve(strict=True) == directory and (directory/".git").is_dir() and
                not (directory/".git/objects/info/alternates").exists() and
                not (directory/".git/info/grafts").exists(), "ORDINARY_SEPARATE_SOURCE")
    helper = controller/(PREFIX+"owned_source_process.py")
    require(sha(helper.read_bytes()) == HELPER_SHA, "UNCHANGED_QUALIFIED_PROCESS_OWNER")
    spec = importlib.util.spec_from_file_location("distinct_function_owned_process", helper)
    owned = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(owned)
    dependency_path = controller/(PREFIX+"module_prerequisite.py")
    require(sha(dependency_path.read_bytes()) == DEPENDENCY_SHA, "EXACT_SHARED_PREREQUISITE_ROLE")
    dependency_spec = importlib.util.spec_from_file_location("native_supplement_module_prerequisite", dependency_path)
    dependency = importlib.util.module_from_spec(dependency_spec)
    dependency_spec.loader.exec_module(dependency)
    dependency_handoff = None
    output = Path(environ["RUNNER_TEMP"]).resolve(strict=True)/"cherri-native-canonical-supplement-ab43022"
    output.mkdir(mode=0o700)
    commands = output/"commands"
    commands.mkdir(mode=0o700)
    temporary = output.parent/"cherri-native-canonical-supplement-ab43022-tmp"
    temporary.mkdir(mode=0o700)
    env = {key: environ[key] for key in ("PATH", "HOME", "LANG", "LC_ALL", "LC_CTYPE", "TZ", "GOCACHE", "GOMODCACHE") if key in environ}
    env.update(PYTHONDONTWRITEBYTECODE="1", GOMAXPROCS="2", GOFLAGS="-p=2 -mod=readonly",
               GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOTELEMETRY="off",
               GIT_NO_REPLACE_OBJECTS="1", GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0",
               TMPDIR=str(temporary), GOTMPDIR=str(temporary), CGO_ENABLED="1", GOMEMLIMIT="1GiB", GOPROXY="off", GOSUMDB="off")
    processes = []
    minimum = {"disk": shutil.disk_usage(output).free, "memory": 1 << 62}
    result = {"schema":"cherri-native-complete-supplement-structural-producer/1", "status":"FAILED",
              "source":SOURCE, "tree":TREE, "sourceParents":list(PARENTS), "controller":controller_sha,
              "runId":int(environ["GITHUB_RUN_ID"]), "attempt":1, "event":"create", "branch":BRANCH,
              "host":{"system":platform.system(), "machine":platform.machine(), "release":platform.release(),
                      "python":platform.python_version(), "libc":os.confstr("CS_GNU_LIBC_VERSION"), "availableProcessors":len(os.sched_getaffinity(0))}, "runner":"ubuntu-24.04-arm",
              "wholeOwnerSeconds":1200, "processes":processes, "goTests":[],
              "componentProducerMethodsExecuted":False, "goTestExecutionStatus":"NOT_RUN_NATIVE_SUPPLEMENT",
              "selectedSupplementOnly":True, "publicProductsBuilt":False,
              "full179Executed":False, "nativeAppleExecuted":False, "providerInvoked":False,
              "privateCorpusPresent":False, "releasePromoted":False, "startedAt":owned.utc()}
    owned.original(output/"github-event.original.json", Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    with owned.WholeBudget(1200, cleanup_seconds=8, final_reserve=35) as budget:
        def monitor():
            mem = {k:int(v.strip().split()[0])*1024 for k,v in
                   (line.split(":",1) for line in Path("/proc/meminfo").read_text().splitlines())}
            observed = {"disk":shutil.disk_usage(output).free,"memory":mem["MemAvailable"]}
            for key in minimum:
                minimum[key] = min(minimum[key],observed[key])
            require(observed["disk"] >= 2*1024**3 and observed["memory"] >= 1024**3, "HOSTED_LIVE_CAPACITY")
        def run(name, argv, seconds=20, finalizing=False, override=None):
            actual_name = "%03d-%s"%(len(processes)+1,name)
            row = owned.run_owned(argv, cwd=source, env={**env, **(override or {})},
                                  output=commands, name=actual_name, budget=budget,
                                  seconds=seconds, monitor=monitor,
                                  post_reserve=2 if finalizing else None)
            processes.append(row)
            owned.require_success(row)
            require(row["cleanup"]["parentReaped"] and row["cleanup"]["after"]["state"] == "ABSENT",
                    "OWNED_GROUP_REAPED_AND_ABSENT")
            return (commands/(actual_name+".stdout.original")).read_bytes()
        def git(directory,name,*args,finalizing=False):
            return run(name,["git","--no-replace-objects","-C",str(directory),*args],20,finalizing)
        def stable(path):
            before=path.lstat()
            require(stat.S_ISREG(before.st_mode) and before.st_size <= 128*1024**2, "REGULAR_BOUNDED_INPUT")
            digest=hashlib.sha256()
            blob=hashlib.sha1(("blob %d\0"%before.st_size).encode())
            with path.open("rb") as stream:
                for chunk in iter(lambda:stream.read(1024**2),b""):
                    budget.check()
                    digest.update(chunk);blob.update(chunk)
            after=path.lstat()
            require(all(getattr(before,k)==getattr(after,k) for k in
                        ("st_dev","st_ino","st_mode","st_uid","st_gid","st_size","st_mtime_ns","st_ctime_ns")),
                    "FILE_CHANGED_DURING_READ")
            return {"bytes":before.st_size,"sha256":digest.hexdigest(),"blob":blob.hexdigest(),
                    "mode":stat.S_IMODE(before.st_mode)}
        def snapshot(directory,head,tree=None,selected=None,finalizing=False):
            require(not git(directory,"replace","replace","-l",finalizing=finalizing), "NO_REPLACE_REFS")
            actual=git(directory,"identity","rev-parse","HEAD","HEAD^{tree}",finalizing=finalizing).decode().splitlines()
            require(actual[0]==head and (tree is None or actual[1]==tree), "EXACT_SOURCE_IDENTITY")
            require(not git(directory,"status","status","--porcelain=v1","--untracked-files=all",finalizing=finalizing),
                    "CLEAN_SOURCE")
            entries=git(directory,"tree","ls-tree","-rz","--full-tree","HEAD",
                        *(["--",*selected] if selected else []),finalizing=finalizing)
            files={}
            for entry in entries.split(b"\0"):
                if not entry:continue
                metadata,path=entry.split(b"\t",1);mode,kind,blob=metadata.decode().split()
                path=path.decode()
                require(mode in ("100644","100755") and kind=="blob" and
                        not path.startswith("/") and all(part not in ("",".","..",".git") for part in path.split("/"))
                        and path not in files,"CLOSED_TRACKED_PATH")
                observed=stable(directory/path)
                require(observed["blob"]==blob and (observed["mode"]&0o111)==(int(mode,8)&0o111),
                        "PHYSICAL_SOURCE_MATCHES_GIT")
                files[path]=observed
            require(files and (selected is None or set(files)==set(selected)),"COMPLETE_INPUT_INVENTORY")
            return {"source":actual[0],"tree":actual[1],"files":files}
        before=controller_before=None
        try:
            monitor()
            require(result["host"]["availableProcessors"] >= 2 and minimum["disk"] >= 8*1024**3 and
                    minimum["memory"] >= 4*1024**3, "TWO_WORKER_PUBLIC_BUILD_ADMISSION")
            before=snapshot(source,SOURCE,TREE)
            require(len(before["files"])==8231,"EXPECTED_SOURCE_FILE_COUNT")
            controller_before=snapshot(controller,controller_sha,selected=CONTROLLER_FILES)
            require(tuple(git(source,"source-parents","show","-s","--format=%P","HEAD").decode().split())==PARENTS,"SOURCE_PARENTS")
            owned.original(output/"source-before.original.json",before)
            owned.original(output/"controller-before.original.json",controller_before)
            for path in CONTROLLER_FILES:
                target=output/"controller-originals"/path
                target.parent.mkdir(parents=True,exist_ok=True)
                owned.original(target,(controller/path).read_bytes())
            dependency_handoff = dependency.verify_handoff(before, controller_before, budget, monitor)
            env.update(dependency_handoff["environment"])
            require(env["GOPROXY"]=="off" and env["GOSUMDB"]=="off", "OFFLINE_VERIFIED_MODULE_CACHE")
            owned.original(output/"dependency-handoff.original.json", dependency_handoff)
            version=run("go-version",["go","version"]).decode().strip()
            require(version=="go version go1.24.13 linux/arm64","PINNED_GO_TOOLCHAIN")
            result["goVersion"]=version
            result["goEnvironment"]=json.loads(run("go-environment",["go","env","-json","GOOS","GOARCH","CGO_ENABLED","GOVERSION","GOFLAGS","GOTOOLCHAIN","GOMOD","GOCACHE","GOMODCACHE","GOPATH","GOPROXY","GOSUMDB"]))
            go_env=result["goEnvironment"]
            require(all(go_env[k]==env[k] for k in ("GOCACHE","GOMODCACHE","GOPATH")) and
                    go_env["GOPROXY"]=="off" and go_env["GOSUMDB"]=="off", "EXACT_ISOLATED_OFFLINE_CACHE_ENVIRONMENT")
            actual=run("native-supplement-456",["go","test","-count=1","-json","-timeout=15m",
                "-run",REQUIRED_SELECTOR,"."],930)
            summary=validate_go(actual,[ROOT_PACKAGE],[(ROOT_PACKAGE,name) for name in REQUIRED_IDENTITIES])
            events=[json.loads(line) for line in actual.decode("utf-8").splitlines() if line.strip()]
            passed=sorted(e["Test"] for e in events if e.get("Action")=="pass" and e.get("Test"))
            started=sorted(e["Test"] for e in events if e.get("Action")=="run" and e.get("Test"))
            require(started==passed==REQUIRED_IDENTITIES and sorted(name for name in passed if "/" not in name)==REQUIRED_PARENTS,
                    "EXACT_FOURTEEN_PARENTS_456_IDENTITIES")
            summary["requiredNamedParents"]=REQUIRED_PARENTS
            summary["actualNamedEvents"]=passed
            result["goTests"].append(summary)
            exports=validate_supplement_exports(actual,source,before)
            exported=owned.original(output/"compiled-supplement-fixtures.derived.json",exports)
            result["compiledFixtureExports"]={"count":len(exports),"sha256":exported["sha256"],"path":"compiled-supplement-fixtures.derived.json"}
            result["componentProducerMethodsExecuted"]=True
            result["goTestExecutionStatus"]="PASS_NATIVE_SUPPLEMENT_GO_EVENT_COHORT"
            result["status"]="PASS_NATIVE_SUPPLEMENT_456_EVENTS_13_EXPORTS"
        except BaseException as error:
            result["error"]={"type":type(error).__name__,"message":str(error),"traceback":traceback.format_exc()}
        finally:
            try:
                with budget.finalizing():
                    after=snapshot(source,SOURCE,TREE,finalizing=True)
                    owned.original(output/"source-after.original.json",after)
                    controller_after=snapshot(controller,controller_sha,selected=CONTROLLER_FILES,finalizing=True)
                    owned.original(output/"controller-after.original.json",controller_after)
                    require(before==after and controller_before==controller_after,"SOURCE_OR_CONTROLLER_CHANGED")
                    require(sha(helper.read_bytes())==HELPER_SHA,"HELPER_CHANGED")
                    result["sourceUnchanged"]=True
            except BaseException as error:
                result["closingError"]={"type":type(error).__name__,"message":str(error)}
                result["status"]="FAILED"
            if dependency_handoff is not None:
                try:
                    with budget.finalizing():
                        result["dependencyCacheAfter"] = dependency.verify_cache_unchanged(dependency_handoff, budget, monitor)
                except BaseException as error:
                    result["dependencyCacheClosingError"] = {"type":type(error).__name__,"message":str(error)}
                    result["status"] = "FAILED"
            else:
                result["dependencyCacheAfter"] = {"status":"NOT_ADMITTED"}
            result["minimumCapacity"]=minimum
            result["finishedAt"]=owned.utc()
            receipt=owned.original(output/"result.original.json",result)
            print(json.dumps({"path":str(output/"result.original.json"),"sha256":receipt["sha256"],
                              "status":result["status"],"source":SOURCE,
                              "goTests":result["goTests"],"error":result.get("error"),
                              "closingError":result.get("closingError")}))
    return 0 if result["status"]=="PASS_NATIVE_SUPPLEMENT_456_EVENTS_13_EXPORTS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
