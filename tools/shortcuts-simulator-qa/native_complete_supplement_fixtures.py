"""Strict source-bound collection of the thirteen complete supplemental programs.

All 411 original named Go events, 32 export/control events and 13 additive
clipboard identity guard events must
finish in the same real Go invocation. The original source/graph oracles, exact
RP26 input rows and provider requirements remain authoritative. This module
only collects compiler evidence; Apple execution is established separately.
"""
from __future__ import annotations

from pathlib import Path
import plistlib
import re
from typing import Any

from native_go_fixture_stream import FixtureRejected, _decoded, _json, parse_complete_exports, sha

PACKAGE = "github.com/electrikmilk/cherri"
EXPORT_PARENT = "TestP15NativeCompleteSupplementFixtureExport"
GUARD_PARENT = "TestP15NativeCompleteSupplementExportGuards"
IDENTITY_PARENT = "TestP15NativeValueBlockClipboardIdentity"
HISTORICAL_EXPORT_SCHEMA = "cherri-native-complete-supplement-fixture/1"
EXPORT_SCHEMA = "cherri-native-complete-supplement-fixture/2"
TRIGGER_INPUT_AUTHORITY_PROFILE = "cherri-native-supplement-trigger-input/1"
SOURCE_SYMBOLS_AUTHORITY_PROFILE = "cherri-native-supplement-source-symbols/1"
VISUAL_SOURCE_MAPS_AUTHORITY_PROFILE = "cherri-native-supplement-visual-source-maps/1"
NAVIGATION_DEBUG_AUTHORITY_PROFILE = "cherri-native-supplement-navigation-debug/1"
ANALYSIS_WARNINGS_AUTHORITY_PROFILE = "cherri-native-supplement-analysis-warnings/1"
TYPED_FIELDS_AUTHORITY_PROFILE = "cherri-native-supplement-typed-fields/1"
AUTHORITY_PROFILE = "cherri-native-supplement-typed-comparisons/1"
MARKER_TEXT = "P15_NATIVE_COMPLETE_SUPPLEMENT_FIXTURE"
MARKER = re.compile(
    r"^\s*p15_native_complete_supplement_export_test.go:[0-9]+: "
    r"P15_NATIVE_COMPLETE_SUPPLEMENT_FIXTURE sha256=([0-9a-f]{64}) "
    r"bytes=([1-9][0-9]*) base64=([A-Za-z0-9+/]+={0,2})$"
)
INPUT_PATH = "tests/language-v2/rp26-partial-marker-inputs.json"
INPUT_SHA = "daaf59cfe0961598548c8d6f7756cd9adb1f118b0161e029ab337b6c8dbd8433"
# These event arrays are the literal expansion of the unchanged original
# distinctFunctionRequiredEvents, with the physical Go authority pinned below.
PROTOCOL = _json("{\"authorities\":{\"build_profile.go\":\"c2fcfa5f7a46eda8a16ce3fe7ea8aa6ced74191b38bdb8019aa9623d53aa60ae\",\"language_emit_adapter.go\":\"3d5b6845843e352322cc3849d751ba3292943c597b436ce25e5dbcd905e2e4b9\",\"p15_binding_defaults_acceptance_test.go\":\"284b630f0745d668e24d3a1fe43789116430ffd84ca547ed25e2518d03655c7b\",\"p15_brg15_joined_transport_test.go\":\"9057c6665be907cbedc3de764a3dac1da949c094cce01ddef1489c356510f0f8\",\"p15_call_order_test.go\":\"4dfe0da5d869269c435933f622423a47b74d02c6ff5667f7b40a8211b0d17c06\",\"p15_combined_capture_order_test.go\":\"fe02afec08c09da39d637893829670754840d7d612a8ed02167e89652c362ec6\",\"p15_combined_value_blocks_test.go\":\"a9b66e07efb04d9335eefd52c0b41893fc48bec9c2896bad7a037c5d50f2978b\",\"p15_function_transport_strict_oracle_test.go\":\"0ed0e1043897ffc818e1db5d83e77f292cf3fc0cb8c191c75d9fe12ced646e1c\",\"p15_rp26_caller_input_void_test.go\":\"982b9e94e4870fd40b08f378ba3b4a8e48f195259b449d0efe6a391069d9e363\",\"p15_short_circuit_test.go\":\"0ce9802e470d8a1b0e7f116294bfadaf21e2d311374225e2ecc78437e027bbe5\",\"p15_typed_capture_acceptance_test.go\":\"74f1f2bfa24ff273c1a29ad343cdbb8e5e173f7fcb37f76af3b7a28c26322474\",\"tests/language-v2/v2-brg14-value-block-return.cherri\":\"e4f14667ab4b2e03d9133c592d55fbd507b130d21b2c660484a944b12cb48ff0\",\"tests/language-v2/v2-brg15-joined-transport.cherri\":\"47d8c52e5e9707ad9421cca1bd8c7b646ee5ebe32d535acd6dd001217985f697\",\"tests/language-v2/v2-rp26-caller-input-void.cherri\":\"05468279cb487a100815d5eb0d4068b381a5958c6a19d90c6f8c1a46db41c10e\",\"tests/runtime_poc/CherriBindingCapturePOC.cherri\":\"4c649f8d53ed164b73a0324b7941999e5c9e849d28670655fafc13c87cee5558\",\"tests/language-v2/rp26-partial-marker-inputs.json\":\"daaf59cfe0961598548c8d6f7756cd9adb1f118b0161e029ab337b6c8dbd8433\"},\"specs\":[{\"requirement\":\"RP14\",\"caseId\":\"full-original-scenario\",\"authority\":\"p15_typed_capture_acceptance_test.go\",\"helper\":\"p15RP14Source\",\"oracle\":\"p15RP14CaptureError\",\"filename\":\"p15-short-circuit.cherri\",\"parents\":[\"TestP15RP14TypedCaptureUnit\",\"TestP15RP14TypedCaptureNative\"],\"providers\":[\"com.example.p15.typed-capture\"],\"mode\":\"original-typed-capture-provider-and-void-result\",\"semanticKeys\":[\"resultType\",\"capturedValues\",\"standaloneBoolCarrier\",\"finalClipboard\"]},{\"requirement\":\"BRG10\",\"caseId\":\"joined_capture_order\",\"authority\":\"p15_combined_capture_order_test.go\",\"helper\":\"p15CombinedCaptureOrderGraph\",\"oracle\":\"p15CombinedCaptureOrderError\",\"filename\":\"p15-short-circuit.cherri\",\"parents\":[\"TestBackendRecovery10CaptureOrderUnit\",\"TestBackendRecovery10CaptureOrderNative\"],\"providers\":[\"com.example.c01.order\"],\"mode\":\"original-named-provider-order-and-clipboard\",\"semanticKeys\":[\"resultType\",\"namedArgumentOrder\",\"namedBindings\",\"capturedNumber\",\"capturedClipboard\",\"expectedClipboard\"]},{\"requirement\":\"BRG14\",\"caseId\":\"joined_values\",\"authority\":\"p15_combined_value_blocks_test.go\",\"helper\":\"p15VBCases\",\"oracle\":\"p15VBGraph\",\"filename\":\"p15-value-block-combined.cherri\",\"parents\":[\"TestBackendRecovery14ValueBlockReturnUnit\",\"TestBackendRecovery14ValueBlockReturnNative\"],\"providers\":[],\"mode\":\"original-value-blocks-and-frame-exits\",\"semanticKeys\":[\"resultType\",\"branch\",\"requiredMenuSelections\",\"menuValues\",\"zeroIterationResult\",\"threeIterationResult\",\"forResult\",\"clipboardExpression\",\"incidentalTail\"]},{\"requirement\":\"BRG14\",\"caseId\":\"main_early_return\",\"authority\":\"p15_combined_value_blocks_test.go\",\"helper\":\"p15VBCases\",\"oracle\":\"p15VBGraph\",\"filename\":\"p15-value-block-combined.cherri\",\"parents\":[\"TestBackendRecovery14ValueBlockReturnUnit\",\"TestBackendRecovery14ValueBlockReturnNative\"],\"providers\":[],\"mode\":\"original-value-blocks-and-frame-exits\",\"semanticKeys\":[\"resultType\",\"guardValue\",\"continuedText\",\"unselectedReturn\"]},{\"requirement\":\"BRG14\",\"caseId\":\"main_bare_return\",\"authority\":\"p15_combined_value_blocks_test.go\",\"helper\":\"p15VBCases\",\"oracle\":\"p15VBGraph\",\"filename\":\"p15-value-block-combined.cherri\",\"parents\":[\"TestBackendRecovery14ValueBlockReturnUnit\",\"TestBackendRecovery14ValueBlockReturnNative\"],\"providers\":[],\"mode\":\"original-value-blocks-and-frame-exits\",\"semanticKeys\":[\"resultType\",\"incidentalText\",\"bareReturn\"]},{\"requirement\":\"BRG14\",\"caseId\":\"both_branches_return\",\"authority\":\"p15_combined_value_blocks_test.go\",\"helper\":\"p15VBCases\",\"oracle\":\"p15VBGraph\",\"filename\":\"p15-value-block-combined.cherri\",\"parents\":[\"TestBackendRecovery14ValueBlockReturnUnit\",\"TestBackendRecovery14ValueBlockReturnNative\"],\"providers\":[],\"mode\":\"original-value-blocks-and-frame-exits\",\"semanticKeys\":[\"resultType\",\"value\",\"guardValue\",\"unselectedReturn\"]},{\"requirement\":\"BRG14\",\"caseId\":\"zero_iteration_return\",\"authority\":\"p15_combined_value_blocks_test.go\",\"helper\":\"p15VBCases\",\"oracle\":\"p15VBGraph\",\"filename\":\"p15-value-block-combined.cherri\",\"parents\":[\"TestBackendRecovery14ValueBlockReturnUnit\",\"TestBackendRecovery14ValueBlockReturnNative\"],\"providers\":[],\"mode\":\"original-value-blocks-and-frame-exits\",\"semanticKeys\":[\"resultType\",\"iterations\",\"unreachedReturn\"]},{\"requirement\":\"BRG14\",\"caseId\":\"child_early_return\",\"authority\":\"p15_combined_value_blocks_test.go\",\"helper\":\"p15VBCases\",\"oracle\":\"p15VBGraph\",\"filename\":\"p15-value-block-combined.cherri\",\"parents\":[\"TestBackendRecovery14ValueBlockReturnUnit\",\"TestBackendRecovery14ValueBlockReturnNative\"],\"providers\":[],\"mode\":\"original-value-blocks-and-frame-exits\",\"semanticKeys\":[\"resultType\",\"childResultType\",\"childValue\",\"unselectedChildReturn\",\"continuedText\"]},{\"requirement\":\"BRG14\",\"caseId\":\"child_bare_return\",\"authority\":\"p15_combined_value_blocks_test.go\",\"helper\":\"p15VBCases\",\"oracle\":\"p15VBGraph\",\"filename\":\"p15-value-block-combined.cherri\",\"parents\":[\"TestBackendRecovery14ValueBlockReturnUnit\",\"TestBackendRecovery14ValueBlockReturnNative\"],\"providers\":[],\"mode\":\"original-value-blocks-and-frame-exits\",\"semanticKeys\":[\"resultType\",\"childResultType\",\"childIncidentalText\",\"continuedText\"]},{\"requirement\":\"RP26\",\"caseId\":\"value\",\"authority\":\"p15_rp26_caller_input_void_test.go\",\"helper\":\"p15RP26Source\",\"oracle\":\"p15RP26Graph\",\"filename\":\"p15-function-transport.cherri\",\"parents\":[\"TestP15RP26CallerInputVoidNative\",\"TestP15RP26PartialMarkerInputBoundaries\"],\"providers\":[],\"mode\":\"original-caller-input-and-terminal-mode\",\"semanticKeys\":[\"mainTerminalMode\",\"normalEntryResultType\",\"lookalikeUserValue\",\"valueModeResultFields\",\"callerInputRule\",\"childBareResultType\",\"childFallthroughResultType\",\"privateMarkerDispatchCase\",\"privateMarkerScope\"]},{\"requirement\":\"RP26\",\"caseId\":\"bare\",\"authority\":\"p15_rp26_caller_input_void_test.go\",\"helper\":\"p15RP26Source\",\"oracle\":\"p15RP26Graph\",\"filename\":\"p15-function-transport.cherri\",\"parents\":[\"TestP15RP26CallerInputVoidNative\",\"TestP15RP26PartialMarkerInputBoundaries\"],\"providers\":[],\"mode\":\"original-caller-input-and-terminal-mode\",\"semanticKeys\":[\"mainTerminalMode\",\"normalEntryResultType\",\"lookalikeUserValue\",\"valueModeResultFields\",\"callerInputRule\",\"childBareResultType\",\"childFallthroughResultType\",\"privateMarkerDispatchCase\",\"privateMarkerScope\"]},{\"requirement\":\"RP26\",\"caseId\":\"fallthrough\",\"authority\":\"p15_rp26_caller_input_void_test.go\",\"helper\":\"p15RP26Source\",\"oracle\":\"p15RP26Graph\",\"filename\":\"p15-function-transport.cherri\",\"parents\":[\"TestP15RP26CallerInputVoidNative\",\"TestP15RP26PartialMarkerInputBoundaries\"],\"providers\":[],\"mode\":\"original-caller-input-and-terminal-mode\",\"semanticKeys\":[\"mainTerminalMode\",\"normalEntryResultType\",\"lookalikeUserValue\",\"valueModeResultFields\",\"callerInputRule\",\"childBareResultType\",\"childFallthroughResultType\",\"privateMarkerDispatchCase\",\"privateMarkerScope\"]},{\"requirement\":\"BRG15\",\"caseId\":\"full-original-scenario\",\"authority\":\"p15_brg15_joined_transport_test.go\",\"helper\":\"p15BRG15Source\",\"oracle\":\"p15BRG15Graph\",\"filename\":\"p15-function-transport.cherri\",\"parents\":[\"TestBackendRecovery15JoinedTransportUnit\",\"TestBackendRecovery15JoinedTransportNative\",\"TestBackendRecovery15LoweringFailurePropagation\"],\"providers\":[],\"mode\":\"original-recursion-default-presence-and-caller-input\",\"semanticKeys\":[\"resultType\",\"recursiveDepth\",\"parameterModes\",\"omittedValue\",\"emptyValue\",\"suppliedValue\",\"callerInputRule\",\"originalResultFields\"]}],\"eventAuthorities\":{\"tools/language-acceptance/capture_order_inventory.json\":{\"bytes\":23350,\"sha256\":\"1e673b16b6931a9db55e38a5312cf721f78540181caa3d536346374acaabeae0\"},\"tools/language-acceptance/combined_value_block_inventory.json\":{\"bytes\":40302,\"sha256\":\"1cc374da1b70ac14e2c528bbfa146dceab37202fa343cde7298caa1cb4316e84\"},\"tools/language-acceptance/function_joined_scenarios_execution.go\":{\"bytes\":11621,\"sha256\":\"4343015b8a73079108f0b3467c4d9ea4c8079395b979c0a8938d9c65f0f35be5\"}},\"functionEvents\":{\"RP26\":[\"TestP15RP26CallerInputVoidNative\",\"TestP15RP26CallerInputVoidNative/bare\",\"TestP15RP26CallerInputVoidNative/bare/oracle/after_input\",\"TestP15RP26CallerInputVoidNative/bare/oracle/bare_clear\",\"TestP15RP26CallerInputVoidNative/bare/oracle/bare_return\",\"TestP15RP26CallerInputVoidNative/bare/oracle/between_input\",\"TestP15RP26CallerInputVoidNative/bare/oracle/duplicate_producer\",\"TestP15RP26CallerInputVoidNative/bare/oracle/extra_action\",\"TestP15RP26CallerInputVoidNative/bare/oracle/fallthrough_clear\",\"TestP15RP26CallerInputVoidNative/bare/oracle/fallthrough_return\",\"TestP15RP26CallerInputVoidNative/bare/oracle/inner_payload_input\",\"TestP15RP26CallerInputVoidNative/bare/oracle/inspect_caller\",\"TestP15RP26CallerInputVoidNative/bare/oracle/inspect_slot\",\"TestP15RP26CallerInputVoidNative/bare/oracle/lookalike_marker\",\"TestP15RP26CallerInputVoidNative/bare/oracle/magic_guard\",\"TestP15RP26CallerInputVoidNative/bare/oracle/main_terminal\",\"TestP15RP26CallerInputVoidNative/bare/oracle/malformed_group_reconciled\",\"TestP15RP26CallerInputVoidNative/bare/oracle/malformed_producer_reconciled\",\"TestP15RP26CallerInputVoidNative/bare/oracle/marker_guard\",\"TestP15RP26CallerInputVoidNative/bare/oracle/missing_action\",\"TestP15RP26CallerInputVoidNative/bare/oracle/outer_payload_input\",\"TestP15RP26CallerInputVoidNative/bare/oracle/real_control_code\",\"TestP15RP26CallerInputVoidNative/bare/oracle/restore_input\",\"TestP15RP26CallerInputVoidNative/bare/oracle/self_target\",\"TestP15RP26CallerInputVoidNative/bare/oracle/zero_group_reconciled\",\"TestP15RP26CallerInputVoidNative/bare/oracle/zero_producer_reconciled\",\"TestP15RP26CallerInputVoidNative/fallthrough\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/after_input\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/bare_clear\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/bare_return\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/between_input\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/duplicate_producer\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/extra_action\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/fallthrough_clear\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/fallthrough_return\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/inner_payload_input\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/inspect_caller\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/inspect_slot\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/lookalike_marker\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/magic_guard\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/main_terminal\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/malformed_group_reconciled\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/malformed_producer_reconciled\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/marker_guard\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/missing_action\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/outer_payload_input\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/real_control_code\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/restore_input\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/self_target\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/zero_group_reconciled\",\"TestP15RP26CallerInputVoidNative/fallthrough/oracle/zero_producer_reconciled\",\"TestP15RP26CallerInputVoidNative/value\",\"TestP15RP26CallerInputVoidNative/value/oracle/after_input\",\"TestP15RP26CallerInputVoidNative/value/oracle/bare_clear\",\"TestP15RP26CallerInputVoidNative/value/oracle/bare_return\",\"TestP15RP26CallerInputVoidNative/value/oracle/between_input\",\"TestP15RP26CallerInputVoidNative/value/oracle/duplicate_producer\",\"TestP15RP26CallerInputVoidNative/value/oracle/extra_action\",\"TestP15RP26CallerInputVoidNative/value/oracle/fallthrough_clear\",\"TestP15RP26CallerInputVoidNative/value/oracle/fallthrough_return\",\"TestP15RP26CallerInputVoidNative/value/oracle/inner_payload_input\",\"TestP15RP26CallerInputVoidNative/value/oracle/inspect_caller\",\"TestP15RP26CallerInputVoidNative/value/oracle/inspect_slot\",\"TestP15RP26CallerInputVoidNative/value/oracle/lookalike_marker\",\"TestP15RP26CallerInputVoidNative/value/oracle/magic_guard\",\"TestP15RP26CallerInputVoidNative/value/oracle/main_terminal\",\"TestP15RP26CallerInputVoidNative/value/oracle/malformed_group_reconciled\",\"TestP15RP26CallerInputVoidNative/value/oracle/malformed_producer_reconciled\",\"TestP15RP26CallerInputVoidNative/value/oracle/marker_guard\",\"TestP15RP26CallerInputVoidNative/value/oracle/missing_action\",\"TestP15RP26CallerInputVoidNative/value/oracle/outer_payload_input\",\"TestP15RP26CallerInputVoidNative/value/oracle/real_control_code\",\"TestP15RP26CallerInputVoidNative/value/oracle/restore_input\",\"TestP15RP26CallerInputVoidNative/value/oracle/self_target\",\"TestP15RP26CallerInputVoidNative/value/oracle/zero_group_reconciled\",\"TestP15RP26CallerInputVoidNative/value/oracle/zero_producer_reconciled\",\"TestP15RP26PartialMarkerInputBoundaries\",\"TestP15RP26PartialMarkerInputBoundaries/empty_dictionary\",\"TestP15RP26PartialMarkerInputBoundaries/magic_only\",\"TestP15RP26PartialMarkerInputBoundaries/marker_only\",\"TestP15RP26PartialMarkerInputBoundaries/present_empty_magic\",\"TestP15RP26PartialMarkerInputBoundaries/valid_private_markers\",\"TestP15RP26PartialMarkerInputBoundaries/wrong_magic\",\"TestP15RP26PartialMarkerInputBoundaries/wrong_marker\"],\"BRG15\":[\"TestBackendRecovery15JoinedTransportNative\",\"TestBackendRecovery15JoinedTransportNative/oracle/after_input\",\"TestBackendRecovery15JoinedTransportNative/oracle/base_predicate\",\"TestBackendRecovery15JoinedTransportNative/oracle/base_result\",\"TestBackendRecovery15JoinedTransportNative/oracle/base_threshold\",\"TestBackendRecovery15JoinedTransportNative/oracle/before_input\",\"TestBackendRecovery15JoinedTransportNative/oracle/default_branch\",\"TestBackendRecovery15JoinedTransportNative/oracle/default_empty_shape\",\"TestBackendRecovery15JoinedTransportNative/oracle/default_false_kind\",\"TestBackendRecovery15JoinedTransportNative/oracle/duplicate_producer\",\"TestBackendRecovery15JoinedTransportNative/oracle/empty_marked_absent\",\"TestBackendRecovery15JoinedTransportNative/oracle/extra_action\",\"TestBackendRecovery15JoinedTransportNative/oracle/final_consumer\",\"TestBackendRecovery15JoinedTransportNative/oracle/magic_guard\",\"TestBackendRecovery15JoinedTransportNative/oracle/main_callee\",\"TestBackendRecovery15JoinedTransportNative/oracle/main_return\",\"TestBackendRecovery15JoinedTransportNative/oracle/malformed_group_reconciled\",\"TestBackendRecovery15JoinedTransportNative/oracle/malformed_producer_reconciled\",\"TestBackendRecovery15JoinedTransportNative/oracle/marker_guard\",\"TestBackendRecovery15JoinedTransportNative/oracle/missing_action\",\"TestBackendRecovery15JoinedTransportNative/oracle/nested_caller\",\"TestBackendRecovery15JoinedTransportNative/oracle/nested_depth\",\"TestBackendRecovery15JoinedTransportNative/oracle/omitted_marked_present\",\"TestBackendRecovery15JoinedTransportNative/oracle/presence_reads_value\",\"TestBackendRecovery15JoinedTransportNative/oracle/presence_truthiness\",\"TestBackendRecovery15JoinedTransportNative/oracle/real_control_code\",\"TestBackendRecovery15JoinedTransportNative/oracle/recursive_argument\",\"TestBackendRecovery15JoinedTransportNative/oracle/recursive_callee\",\"TestBackendRecovery15JoinedTransportNative/oracle/recursive_caller\",\"TestBackendRecovery15JoinedTransportNative/oracle/recursive_decrement\",\"TestBackendRecovery15JoinedTransportNative/oracle/recursive_result\",\"TestBackendRecovery15JoinedTransportNative/oracle/recursive_self_target\",\"TestBackendRecovery15JoinedTransportNative/oracle/recursive_slot\",\"TestBackendRecovery15JoinedTransportNative/oracle/route_caller\",\"TestBackendRecovery15JoinedTransportNative/oracle/supplied_caller\",\"TestBackendRecovery15JoinedTransportNative/oracle/supplied_false_kind\",\"TestBackendRecovery15JoinedTransportNative/oracle/supplied_shape\",\"TestBackendRecovery15JoinedTransportNative/oracle/zero_group_reconciled\",\"TestBackendRecovery15JoinedTransportNative/oracle/zero_producer_reconciled\",\"TestBackendRecovery15JoinedTransportUnit\",\"TestBackendRecovery15JoinedTransportUnit/wrong_default\",\"TestBackendRecovery15JoinedTransportUnit/wrong_recursive_argument\",\"TestBackendRecovery15JoinedTransportUnit/wrong_recursive_return\",\"TestBackendRecovery15LoweringFailurePropagation\",\"TestBackendRecovery15LoweringFailurePropagation/caller_body\",\"TestBackendRecovery15LoweringFailurePropagation/nested_body\",\"TestBackendRecovery15LoweringFailurePropagation/recursive_body\"]},\"newEvents\":[\"TestP15NativeCompleteSupplementExportGuards\",\"TestP15NativeCompleteSupplementExportGuards/BRG10/joined_capture_order\",\"TestP15NativeCompleteSupplementExportGuards/BRG14/both_branches_return\",\"TestP15NativeCompleteSupplementExportGuards/BRG14/child_bare_return\",\"TestP15NativeCompleteSupplementExportGuards/BRG14/child_early_return\",\"TestP15NativeCompleteSupplementExportGuards/BRG14/joined_values\",\"TestP15NativeCompleteSupplementExportGuards/BRG14/main_bare_return\",\"TestP15NativeCompleteSupplementExportGuards/BRG14/main_early_return\",\"TestP15NativeCompleteSupplementExportGuards/BRG14/zero_iteration_return\",\"TestP15NativeCompleteSupplementExportGuards/BRG15/full-original-scenario\",\"TestP15NativeCompleteSupplementExportGuards/RP14/full-original-scenario\",\"TestP15NativeCompleteSupplementExportGuards/RP26/bare\",\"TestP15NativeCompleteSupplementExportGuards/RP26/fallthrough\",\"TestP15NativeCompleteSupplementExportGuards/RP26/value\",\"TestP15NativeCompleteSupplementExportGuards/original_input_matrix_bytes\",\"TestP15NativeCompleteSupplementExportGuards/original_input_matrix_bytes/changed_dispatch\",\"TestP15NativeCompleteSupplementExportGuards/original_input_matrix_bytes/changed_value_type\",\"TestP15NativeCompleteSupplementExportGuards/original_input_matrix_bytes/renamed_row\",\"TestP15NativeCompleteSupplementFixtureExport\",\"TestP15NativeCompleteSupplementFixtureExport/BRG10/joined_capture_order\",\"TestP15NativeCompleteSupplementFixtureExport/BRG14/both_branches_return\",\"TestP15NativeCompleteSupplementFixtureExport/BRG14/child_bare_return\",\"TestP15NativeCompleteSupplementFixtureExport/BRG14/child_early_return\",\"TestP15NativeCompleteSupplementFixtureExport/BRG14/joined_values\",\"TestP15NativeCompleteSupplementFixtureExport/BRG14/main_bare_return\",\"TestP15NativeCompleteSupplementFixtureExport/BRG14/main_early_return\",\"TestP15NativeCompleteSupplementFixtureExport/BRG14/zero_iteration_return\",\"TestP15NativeCompleteSupplementFixtureExport/BRG15/full-original-scenario\",\"TestP15NativeCompleteSupplementFixtureExport/RP14/full-original-scenario\",\"TestP15NativeCompleteSupplementFixtureExport/RP26/bare\",\"TestP15NativeCompleteSupplementFixtureExport/RP26/fallthrough\",\"TestP15NativeCompleteSupplementFixtureExport/RP26/value\"],\"parents\":[\"TestBackendRecovery10CaptureOrderNative\",\"TestBackendRecovery10CaptureOrderUnit\",\"TestBackendRecovery14ValueBlockReturnNative\",\"TestBackendRecovery14ValueBlockReturnUnit\",\"TestBackendRecovery15JoinedTransportNative\",\"TestBackendRecovery15JoinedTransportUnit\",\"TestBackendRecovery15LoweringFailurePropagation\",\"TestP15NativeCompleteSupplementExportGuards\",\"TestP15NativeCompleteSupplementFixtureExport\",\"TestP15NativeValueBlockClipboardIdentity\",\"TestP15RP14TypedCaptureNative\",\"TestP15RP14TypedCaptureUnit\",\"TestP15RP26CallerInputVoidNative\",\"TestP15RP26PartialMarkerInputBoundaries\"],\"selector\":\"^(TestBackendRecovery10CaptureOrderNative|TestBackendRecovery10CaptureOrderUnit|TestBackendRecovery14ValueBlockReturnNative|TestBackendRecovery14ValueBlockReturnUnit|TestBackendRecovery15JoinedTransportNative|TestBackendRecovery15JoinedTransportUnit|TestBackendRecovery15LoweringFailurePropagation|TestP15NativeCompleteSupplementExportGuards|TestP15NativeCompleteSupplementFixtureExport|TestP15NativeValueBlockClipboardIdentity|TestP15RP14TypedCaptureNative|TestP15RP14TypedCaptureUnit|TestP15RP26CallerInputVoidNative|TestP15RP26PartialMarkerInputBoundaries)$\",\"clipboardIdentityEvents\":[\"TestP15NativeValueBlockClipboardIdentity\",\"TestP15NativeValueBlockClipboardIdentity/missing\",\"TestP15NativeValueBlockClipboardIdentity/zero\",\"TestP15NativeValueBlockClipboardIdentity/malformed\",\"TestP15NativeValueBlockClipboardIdentity/wrong_type\",\"TestP15NativeValueBlockClipboardIdentity/duplicate\",\"TestP15NativeValueBlockClipboardIdentity/casefold_duplicate\",\"TestP15NativeValueBlockClipboardIdentity/unexpected_field\",\"TestP15NativeValueBlockClipboardIdentity/wrong_input\",\"TestP15NativeValueBlockClipboardIdentity/canonical_unused_identity\",\"TestP15NativeValueBlockClipboardIdentity/unused_result_has_no_edge\",\"TestP15NativeValueBlockClipboardIdentity/used_result_retains_exact_edge\",\"TestP15NativeValueBlockClipboardIdentity/non_clipboard_statement_unchanged\"]}")
# Keep every historical source profile intact. Only fresh exports carrying
# the current profile may identify shared analysis and CLI warnings.
HISTORICAL_AUTHORITIES = PROTOCOL["authorities"]
TRIGGER_INPUT_AUTHORITIES = dict(HISTORICAL_AUTHORITIES)
TRIGGER_INPUT_AUTHORITIES["language_emit_adapter.go"] = "4b94b127c5c6544325fa71fa90dc1d154642fdc49882fc41ee9363687bcc5ab7"
SOURCE_SYMBOLS_AUTHORITIES = dict(TRIGGER_INPUT_AUTHORITIES)
SOURCE_SYMBOLS_AUTHORITIES["build_profile.go"] = "5c7b65dd3ef50a3be1e3f375eb1858d02d1b12a09f223ef574b97654ee08bf7e"
SOURCE_SYMBOLS_AUTHORITIES["language_emit_adapter.go"] = "f42cdf1c287bd646575c5852c170f0c5aebe57885e70c9fcfa8246ffa8b48d30"
VISUAL_SOURCE_MAPS_AUTHORITIES = dict(SOURCE_SYMBOLS_AUTHORITIES)
VISUAL_SOURCE_MAPS_AUTHORITIES["build_profile.go"] = "a4d1dc041679d9982b60bc05e27ee2f9bb75a6bee2fcfe3dc7b44db666cdda1c"
VISUAL_SOURCE_MAPS_AUTHORITIES["language_emit_adapter.go"] = "07e0e167efc2ddebc050b27d5ea328d111301651632eab5da1fbb6271481358d"
NAVIGATION_DEBUG_AUTHORITIES = dict(VISUAL_SOURCE_MAPS_AUTHORITIES)
NAVIGATION_DEBUG_AUTHORITIES["build_profile.go"] = "63b692e481464e5957087ccc38ca02e436c7d1aee8895547a407743eaec298be"
NAVIGATION_DEBUG_AUTHORITIES["language_emit_adapter.go"] = "433a739e41d252879cb88eb567e280956a0e3b592dedf476a9565b9c634647fc"
ANALYSIS_WARNINGS_AUTHORITIES = dict(NAVIGATION_DEBUG_AUTHORITIES)
ANALYSIS_WARNINGS_AUTHORITIES["build_profile.go"] = "0148383e4ef2c330e3f0ca862b421e0bf8f661c172a91f76cc7fb528590e5f4d"
ANALYSIS_WARNINGS_AUTHORITIES["language_emit_adapter.go"] = "27b2e6b69c5e120520edf7a7bb371d973a48f0746d17810d6550a2cff6f6a83e"
TYPED_FIELDS_AUTHORITIES = dict(ANALYSIS_WARNINGS_AUTHORITIES)
TYPED_FIELDS_AUTHORITIES["p15_typed_capture_acceptance_test.go"] = "631a531908031bdb6d4fa954a2f8199241e8e5cb0c10892c373420fc32b2fef6"
AUTHORITIES = dict(TYPED_FIELDS_AUTHORITIES)
AUTHORITIES["language_emit_adapter.go"] = "ad55fcc92d9c4640e546b9d528188cf702e54171b9ba6ed9169efc8052a56e33"
AUTHORITIES["p15_combined_value_blocks_test.go"] = "f961a6f6d46a3595bad951a8637574dc7014c1e3f73b2e2b62ca44e3b6033ba9"
AUTHORITIES["p15_function_transport_strict_oracle_test.go"] = "b52e15d1a82f5a3fe62b9a41743dff874d3a2261edc37e1367e69e88b2a613d7"
CASES = tuple(PROTOCOL["specs"])
CASE_BY_TEST = {EXPORT_PARENT + "/" + c["requirement"] + "/" + c["caseId"]: c for c in CASES}
ORIGINAL_PARENTS = tuple(p for p in PROTOCOL["parents"]
                         if p not in (EXPORT_PARENT, GUARD_PARENT, IDENTITY_PARENT))
EXPORT_COMMAND = ("go", "test", "-count=1", "-json", "-timeout=15m",
                  "-run", PROTOCOL["selector"], ".")


def require(condition: bool, code: str) -> None:
    if not condition:
        raise FixtureRejected(code)


def exact(left: Any, right: Any) -> bool:
    if type(left) is not type(right):
        return False
    if type(left) is dict:
        return left.keys() == right.keys() and all(exact(left[k], right[k]) for k in left)
    if type(left) is list:
        return len(left) == len(right) and all(exact(a, b) for a, b in zip(left, right))
    return left == right


def original_events() -> frozenset[str]:
    root = Path(__file__).resolve().parents[2]
    for path, digest in AUTHORITIES.items():
        require(sha((root / path).read_bytes()) == digest, "ORIGINAL_SUPPLEMENT_SOURCE_CHANGED")
    for path, pin in PROTOCOL["eventAuthorities"].items():
        raw = (root / path).read_bytes()
        require(len(raw) == pin["bytes"] and sha(raw) == pin["sha256"],
                "ORIGINAL_SUPPLEMENT_EVENT_AUTHORITY")
    capture = _json((root / "tools/language-acceptance/capture_order_inventory.json").read_bytes())
    blocks = _json((root / "tools/language-acceptance/combined_value_block_inventory.json").read_bytes())
    groups = {"RP14": capture["events"]["RP14"], "BRG10": capture["events"]["BRG10"],
              "BRG14": blocks["events"]["BRG14"], **PROTOCOL["functionEvents"]}
    counts = {"RP14": 45, "BRG10": 129, "BRG14": 106, "RP26": 84, "BRG15": 47}
    original: set[str] = set()
    for requirement, names in groups.items():
        parents = next(c["parents"] for c in CASES if c["requirement"] == requirement)
        require(type(names) is list and len(names) == len(set(names)) == counts[requirement]
                and all(type(n) is str and n.split("/")[0] in parents for n in names)
                and set(parents).issubset(names), "ORIGINAL_SUPPLEMENT_EVENT_INVENTORY")
        require(not original.intersection(names), "BORROWED_SUPPLEMENT_EVENT")
        original.update(names)
    require(len(original) == 411 and len(ORIGINAL_PARENTS) == 11
            and set(ORIGINAL_PARENTS) == {n.split("/")[0] for n in original},
            "COMPLETE_ORIGINAL_SUPPLEMENT_EVENTS")
    new = PROTOCOL["newEvents"]
    require(type(new) is list and len(new) == len(set(new)) == 32
            and all(n.split("/")[0] in (EXPORT_PARENT, GUARD_PARENT) for n in new)
            and set(CASE_BY_TEST).issubset(new)
            and not original.intersection(new), "ADDITIVE_SUPPLEMENT_EVENTS")
    identity = PROTOCOL["clipboardIdentityEvents"]
    require(type(identity) is list and len(identity) == len(set(identity)) == 13
            and IDENTITY_PARENT in identity
            and all(n.split("/")[0] == IDENTITY_PARENT for n in identity)
            and not (original | set(new)).intersection(identity),
            "ADDITIVE_CLIPBOARD_IDENTITY_EVENTS")
    result = frozenset(original | set(new) | set(identity))
    require(len(result) == 456 and len({n.split("/")[0] for n in result}) == 14,
            "COMPLETE_SUPPLEMENT_EVENTS")
    return result


REQUIRED_EVENTS = original_events()
KEYS = frozenset((
    "schema", "requirement", "caseId", "dialect", "buildProfile",
    "originalProductionTests", "originalSourceHelper", "originalGraphOracle",
    "sourceAuthorityProfile", "sourceAuthorityPath", "sourceAuthoritySha256", "sourceAuthorities", "compileFilename",
    "sourceBase64", "sourceSha256", "sourceBytes", "unsignedBase64", "unsignedSha256", "unsignedBytes",
    "actionCount", "actionPoints", "workflowName", "workflowNamePresent",
    "requiredOriginalProviders", "observationMode", "expectedLanguageSemantics", "requiredEffects",
    "nativeExecuted", "rawNativeTypesObserved", "rawNativeValuesObserved", "formalAcceptanceGranted",
))
INPUT_KEYS = frozenset(("inputMatrixPath", "inputMatrixSha256", "inputMatrixBytes",
                       "inputMatrixBase64", "inputMatrixScope", "inputCases"))


def validate_authority_profile(value: Any) -> None:
    require(type(value) is dict and value.get("schema") == EXPORT_SCHEMA
            and type(value.get("sourceAuthorityProfile")) is str
            and value["sourceAuthorityProfile"] == AUTHORITY_PROFILE
            and exact(value.get("sourceAuthorities"), AUTHORITIES),
            "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE")


def validate_fixture(value: Any, case: dict[str, Any]) -> dict[str, Any]:
    require(type(value) is dict and set(value) == KEYS | (INPUT_KEYS if case["requirement"] == "RP26" else set()),
            "SUPPLEMENT_EXPORT_SCHEMA")
    validate_authority_profile(value)
    fixed = {
        "schema": EXPORT_SCHEMA, "requirement": case["requirement"], "caseId": case["caseId"],
        "dialect": "v2", "buildProfile": "debug", "originalProductionTests": case["parents"],
        "originalSourceHelper": case["helper"], "originalGraphOracle": case["oracle"],
        "sourceAuthorityProfile": AUTHORITY_PROFILE,
        "sourceAuthorityPath": case["authority"], "sourceAuthoritySha256": AUTHORITIES[case["authority"]],
        "sourceAuthorities": AUTHORITIES, "compileFilename": case["filename"],
        "requiredOriginalProviders": case["providers"], "observationMode": case["mode"],
    }
    require(all(exact(value[k], v) for k, v in fixed.items()), "SUPPLEMENT_ORIGINAL_CASE_BINDING")
    require(all(value[k] is False for k in ("nativeExecuted", "rawNativeTypesObserved",
                                          "rawNativeValuesObserved", "formalAcceptanceGranted")),
            "SUPPLEMENT_EXPORT_OVERCLAIM")
    source = _decoded(value["sourceBase64"], value["sourceBytes"], value["sourceSha256"], 1024 * 1024)
    unsigned = _decoded(value["unsignedBase64"], value["unsignedBytes"], value["unsignedSha256"], 8 * 1024 * 1024)
    try:
        source.decode("utf-8", errors="strict")
        workflow = plistlib.loads(unsigned)
    except (UnicodeError, plistlib.InvalidFileException, ValueError, TypeError, OverflowError, RecursionError) as error:
        raise FixtureRejected("SUPPLEMENT_ORIGINAL_BYTES") from error
    require(type(workflow) is dict and type(workflow.get("WFWorkflowActions")) is list,
            "SUPPLEMENT_ACTION_ARRAY")
    actions = workflow["WFWorkflowActions"]
    require(type(value["actionCount"]) is int and 0 < value["actionCount"] == len(actions) <= 10000,
            "SUPPLEMENT_ACTION_COUNT")
    for action in actions:
        require(type(action) is dict and type(action.get("WFWorkflowActionIdentifier")) is str
                and bool(action["WFWorkflowActionIdentifier"]), "SUPPLEMENT_ACTION")
        require("WFWorkflowActionParameters" not in action
                or type(action["WFWorkflowActionParameters"]) is dict, "SUPPLEMENT_PARAMETERS")
    points = value["actionPoints"]
    require(type(points) is dict and 0 < len(points) <= len(actions), "SUPPLEMENT_ORIGINAL_POINTS")
    for name, point in points.items():
        require(type(name) is str and name and type(point) is dict
                and set(point) == {"index", "identifier", "parametersPresent", "uuidPresent", "uuid"},
                "SUPPLEMENT_POINT_SCHEMA")
        index = point["index"]
        require(type(index) is int and 0 <= index < len(actions), "SUPPLEMENT_POINT_INDEX")
        action = actions[index]
        parameters = action.get("WFWorkflowActionParameters", {})
        require(type(point["identifier"]) is str and point["identifier"] == action["WFWorkflowActionIdentifier"]
                and type(point["parametersPresent"]) is bool
                and point["parametersPresent"] == ("WFWorkflowActionParameters" in action)
                and type(point["uuidPresent"]) is bool and point["uuidPresent"] == ("UUID" in parameters)
                and type(point["uuid"]) is str and point["uuid"] == parameters.get("UUID", ""),
                "SUPPLEMENT_POINT_ORIGINAL_IDENTITY")
    require(type(value["workflowNamePresent"]) is bool
            and value["workflowNamePresent"] == ("WFWorkflowName" in workflow)
            and type(value["workflowName"]) is str and value["workflowName"] == workflow.get("WFWorkflowName", ""),
            "SUPPLEMENT_WORKFLOW_NAME")
    semantics = value["expectedLanguageSemantics"]
    # Values are authored by the source-pinned Go exporter, protected by its
    # original complete graph oracles and independently acquired Go stream.
    # They are not accepted from a recorder-selected observation/channel list.
    require(type(semantics) is dict and set(semantics) == set(case["semanticKeys"]),
            "SUPPLEMENT_SEMANTIC_CONTRACT")
    require(type(value["requiredEffects"]) is list and 0 < len(value["requiredEffects"]) <= 32
            and all(type(effect) is str and 0 < len(effect) <= 2048 for effect in value["requiredEffects"]),
            "SUPPLEMENT_EFFECT_CONTRACT")
    for provider in case["providers"]:
        require(sum(action["WFWorkflowActionIdentifier"] == provider for action in actions) == 1,
                "SUPPLEMENT_ORIGINAL_PROVIDER")
    if case["requirement"] == "RP26":
        raw = _decoded(value["inputMatrixBase64"], value["inputMatrixBytes"], value["inputMatrixSha256"], 65536)
        require(value["inputMatrixPath"] == INPUT_PATH and value["inputMatrixSha256"] == INPUT_SHA
                and raw == (Path(__file__).resolve().parents[2] / INPUT_PATH).read_bytes(),
                "ORIGINAL_RP26_INPUT_BYTES")
        table = _json(raw)
        require(type(table) is dict and set(table) == {"format", "scope", "cases"}
                and type(table["format"]) is int and table["format"] == 1
                and type(table["scope"]) is str and value["inputMatrixScope"] == table["scope"]
                and exact(value["inputCases"], table["cases"]), "ORIGINAL_RP26_INPUT_TABLE")
        require(semantics["mainTerminalMode"] == case["caseId"]
                and semantics["privateMarkerDispatchCase"] == "valid_private_markers",
                "ORIGINAL_RP26_MODE")
    return value


def parse_exports(raw: bytes, *, expected_sha256: str) -> tuple[dict[str, Any], ...]:
    values = parse_complete_exports(
        raw, expected_sha256=expected_sha256, package=PACKAGE,
        required_events=REQUIRED_EVENTS, case_by_test=CASE_BY_TEST,
        marker_text=MARKER_TEXT, marker=MARKER, validate_fixture=validate_fixture,
        max_jsonl=64 * 1024 * 1024, max_export=16 * 1024 * 1024,
    )
    return tuple(values[name] for name in CASE_BY_TEST)
