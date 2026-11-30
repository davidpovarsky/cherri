"""Current typed List-cell graph controls, retaining the historical 225 graph.

The unsigned bytes come from the existing exact-S CLI. Runtime/publication
controls use authored signatures and callbacks, never native acceptance proof.
"""
import copy
import hashlib
import json
from pathlib import Path
import plistlib
import tempfile
import unittest

import tagged_carrier_graph as graph
import tagged_carrier_runtime as runtime
import test_tagged_carrier_graph as graph_controls
import test_tagged_carrier_runtime as runtime_controls
import test_tagged_carrier_public_originals as public_controls

QA = Path(__file__).parent
ROOT = QA.parents[1]
CURRENT = QA / "fixtures/source-graphs/qa-tagged-value-carrier-v2.compiler-ed1c242a.plist"
CURRENT_SHA = "d00f1682730f5ea65aad8eebb376e29367b277697160bc9ebb7d5aa1b7638fca"


def current_actions():
    raw = CURRENT.read_bytes()
    if hashlib.sha256(raw).hexdigest() != CURRENT_SHA:
        raise AssertionError("actual current compiler fixture changed")
    return plistlib.loads(raw)["WFWorkflowActions"]


def current_faults():
    faults = graph_controls.fault_inventory(typed_list_cells=True)
    role = graph.expected_program(typed_list_cells=True).roles["dynamicListCell"]
    changed = graph_controls.changed_at
    set_parameter = graph_controls.set_parameter
    redirect = graph_controls.redirect
    cell_value = graph_controls.cell_value
    additions = {
        "dynamic_capture_uses_text": redirect(role["capture"], "WFVariable", 10),
        "dynamic_count_bypasses_capture": redirect(role["count"], "Input", 7),
        "dynamic_count_uses_characters": set_parameter(role["count"], "WFCountType", "Characters"),
        "dynamic_empty_polarity": set_parameter(role["empty"], "WFCondition", 5),
        "dynamic_empty_threshold": set_parameter(role["empty"], "WFNumberValue", 1.0),
        "dynamic_empty_threshold_boolean": set_parameter(role["empty"], "WFNumberValue", False),
        "dynamic_empty_kind": cell_value(role["emptyCell"], 2, "none"),
        "dynamic_empty_presence": cell_value(role["emptyCell"], 1, "0"),
        "dynamic_single_threshold": set_parameter(role["single"], "WFNumberValue", 0.0),
        "dynamic_single_count_bypassed": redirect(role["single"], "WFInput", 5, conditional=True),
        "dynamic_single_item_bypasses_capture": redirect(role["item"], "WFInput", 7),
        "dynamic_single_item_index": set_parameter(role["item"], "WFItemIndex", 2),
        "dynamic_single_item_index_real": set_parameter(role["item"], "WFItemIndex", 1.0),
        "dynamic_single_presence": cell_value(role["singleCell"], 1, "0"),
        "dynamic_multiple_payload_bypasses_capture": lambda a: graph_controls.p(
            a, role["multipleCell"])["WFItems"]["Value"]["WFDictionaryFieldValueItems"][3].update(
                WFValue=graph_controls.edge_to(a, 7)),
        "dynamic_outer_result_uses_inner_group": lambda a: graph_controls.p(a, role["result"]).update(
            GroupingIdentifier=graph_controls.p(a, role["single"])["GroupingIdentifier"]),
    }
    for label, index in (("empty", role["emptyCell"]), ("single", role["singleCell"]),
                         ("multiple", role["multipleCell"])):
        path = [index, "WFWorkflowActionParameters", "WFItems", "Value", "WFDictionaryFieldValueItems", 3]
        additions["dynamic_" + label + "_payload_text_type"] = changed(path + ["WFItemType"], 0)
    for label, value in (("nonempty", [""]), ("scalar", "")):
        additions["dynamic_empty_payload_" + label] = changed([
            role["emptyCell"], "WFWorkflowActionParameters", "WFItems", "Value",
            "WFDictionaryFieldValueItems", 3, "WFValue", "Value"], value)
    singleton = [role["singleCell"], "WFWorkflowActionParameters", "WFItems", "Value",
                 "WFDictionaryFieldValueItems", 3, "WFValue", "Value"]
    additions["dynamic_single_payload_empty"] = changed(singleton, [])
    additions["dynamic_single_payload_text_item"] = changed(singleton + [0, "WFItemType"], 0)
    additions["dynamic_single_payload_wrong_producer"] = lambda a: graph_controls.p(
        a, role["singleCell"])["WFItems"]["Value"]["WFDictionaryFieldValueItems"][3]["WFValue"][
            "Value"][0]["WFValue"]["Value"]["attachmentsByRange"]["{0, 1}"].update(
                OutputUUID=graph_controls.output_id(a, role["capture"]))
    if set(faults) & set(additions):
        raise AssertionError("duplicate current fault name")
    return {**faults, **additions}


class TypedListGraphControls(unittest.TestCase):
    def test_exact_current_compiler_graph_and_preserved_original(self):
        raw = CURRENT.read_bytes()
        current_actions()
        manifest = json.loads(CURRENT.with_suffix(".json").read_bytes())
        self.assertEqual(manifest["compilerSource"], "ed1c242afe3c9150ae667d85297c7df1eac6cd9d")
        self.assertEqual(manifest["unsignedSha256"], CURRENT_SHA)
        self.assertEqual(manifest["unsignedBytes"], len(raw))
        self.assertFalse(manifest["nativeExecuted"])
        result = graph.validate_compiled(
            (QA / "fixtures/qa-tagged-value-carrier-v2.cherri").read_bytes(),
            (QA / "fixtures/qa-tagged-value-carrier-v2.expected.json").read_bytes(), raw)
        self.assertEqual(result["actionCount"], 236)
        self.assertEqual(result["graphModel"], graph.TYPED_LIST_GRAPH)
        self.assertFalse(result["nativeCarrierPreservationVerified"])
        self.assertFalse(result["appleExecutionAuthenticated"])
        self.assertFalse(result["formalAcceptanceGranted"])
        old = graph.validate_actions(graph_controls.original_actions())
        self.assertEqual(old["actionCount"], 225)
        self.assertNotIn("graphModel", old)
        self.assertEqual(set(graph_controls.FAULTS), set(graph_controls.fault_inventory()))

    def test_current_enrollment_is_explicit_and_cannot_relabel_old_graph(self):
        old = graph.validate_actions(graph_controls.original_actions())
        new = graph.validate_actions(current_actions())
        self.assertEqual(runtime.enrollment_binding(old), (runtime.ENROLLMENT, runtime.ENROLLMENT_SHA256))
        self.assertEqual(runtime.enrollment_binding(new),
                         (runtime.TYPED_LIST_ENROLLMENT, runtime.TYPED_LIST_ENROLLMENT_SHA256))
        self.assertEqual(runtime.enrollment(ROOT, new)["traceEvents"][2]["stepSequence"], 229)
        self.assertEqual(runtime.enrollment(ROOT, old)["traceEvents"][2]["stepSequence"], 218)
        for altered in ({**old, "graphModel": graph.TYPED_LIST_GRAPH},
                        {**new, "actionCount": 225}, {**new, "actionCount": 236.0},
                        {**new, "graphModel": "unknown"}, {"actionCount": 236}, []):
            with self.subTest(proof=altered), self.assertRaisesRegex(ValueError, "ENROLLMENT_GRAPH"):
                runtime.enrollment_binding(altered)


for fault_name, mutation in current_faults().items():
    setattr(TypedListGraphControls, "test_reject_" + fault_name,
            graph_controls.make_fault_test(fault_name, mutation, current_actions))


def upgrade_sample(sample):
    sample.unsigned = CURRENT.read_bytes()
    current_actions()
    (sample.root / ("builds/" + runtime.FIXTURE + ".shortcut")).write_bytes(sample.unsigned)
    sample.row.update(unsignedPlistSha256=runtime.sha(sample.unsigned), nativeActionCount=236,
        taggedCarrierProbe=runtime.prepared(ROOT, runtime.FIXTURE, sample.source, sample.unsigned))
    sample.signing["targetProvenance"].update(unsignedPlistSha256=runtime.sha(sample.unsigned),
        unsignedByteSize=len(sample.unsigned), nativeActionCount=236)
    sample.records[2]["stepSequence"] = 229
    sample.event["tracePayload"] = "\n".join(json.dumps(record) for record in sample.records)
    sample.write("compiler-manifest.json", sample.manifest)
    sample.write("runtime/signing-provenance.json", sample.signing)
    sample.write("runtime/callback-events.json", [sample.event])


class TypedListRuntimeControls(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory(prefix="typed-list-runtime-controls-")
        self.addCleanup(temporary.cleanup)
        self.sample = runtime_controls.SyntheticTaggedRun(Path(temporary.name) / "run")
        upgrade_sample(self.sample)

    def test_current_graph_signing_callback_and_trace_join(self):
        result = self.sample.observe()
        self.assertEqual(result["runGate"], "PASS", result["reason"])
        self.assertEqual(result["traceGate"], "PASS", result["reason"])
        self.assertEqual(result["enrollmentSha256"], runtime.TYPED_LIST_ENROLLMENT_SHA256)
        self.assertEqual(result["traceRecords"][2]["stepSequence"], 229)
        self.assertFalse(result["appleExecutionAuthenticated"])
        self.assertFalse(result["formalAcceptanceGranted"])

    def test_historical_counts_and_enrollment_cannot_satisfy_current_provenance(self):
        original = copy.deepcopy(self.sample.manifest)
        old_proof = runtime.prepared(ROOT, runtime.FIXTURE, self.sample.source,
                                     graph_controls.ORIGINAL.read_bytes())
        mutations = (
            lambda row: row.update(nativeActionCount=225),
            lambda row: row.update(nativeActionCount=236.0),
            lambda row: row["taggedCarrierProbe"].update(enrollmentSha256=runtime.ENROLLMENT_SHA256),
            lambda row: row.update(taggedCarrierProbe=old_proof),
        )
        for mutate in mutations:
            value = copy.deepcopy(original)
            mutate(value["fixtures"][0])
            self.sample.write("compiler-manifest.json", value)
            result = self.sample.observe()
            self.assertEqual(result["runGate"], "FAIL_RUNTIME")
            self.assertFalse(result["runtimeObservationVerified"])
        self.sample.write("compiler-manifest.json", original)
        self.sample.signing["targetProvenance"]["nativeActionCount"] = 225
        self.sample.write("runtime/signing-provenance.json", self.sample.signing)
        self.assertEqual(self.sample.observe()["runGate"], "FAIL_RUNTIME")

    def test_historical_trace_sequence_does_not_pass_current_graph(self):
        self.sample.records[2]["stepSequence"] = 218
        self.sample.event["tracePayload"] = "\n".join(json.dumps(row) for row in self.sample.records)
        self.sample.write("runtime/callback-events.json", [self.sample.event])
        result = self.sample.observe()
        self.assertEqual(result["runGate"], "PASS")
        self.assertEqual(result["traceGate"], "FAIL_RUNTIME")
        self.assertFalse(result["runtimeObservationVerified"])
        self.assertEqual(result["reason"], "TAGGED_RUNTIME_TRACE_INLINE")

    def test_current_trace_sequence_does_not_pass_historical_graph(self):
        with self.assertRaisesRegex(ValueError, "TRACE_INLINE"):
            runtime.trace_records(self.sample.event["tracePayload"])

    def test_current_enrollment_bytes_are_pinned(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            target = root / runtime.TYPED_LIST_ENROLLMENT
            target.parent.mkdir(parents=True)
            target.write_bytes((ROOT / runtime.TYPED_LIST_ENROLLMENT).read_bytes() + b" ")
            proof = graph.validate_actions(current_actions())
            with self.assertRaisesRegex(ValueError, "ENROLLMENT_SOURCE"):
                runtime.enrollment(root, proof)


class TypedListPublicOriginalControls(public_controls.TaggedPublicOriginalControls):
    @classmethod
    def setUpClass(cls):
        super().setUpClass()
        target = cls.repo / runtime.TYPED_LIST_ENROLLMENT
        target.write_bytes((ROOT / runtime.TYPED_LIST_ENROLLMENT).read_bytes())
        public_controls.git(cls.repo, "add", ".")
        public_controls.git(cls.repo, "commit", "-qm", "Pin current typed-list enrollment")
        cls.commit = public_controls.git(cls.repo, "rev-parse", "HEAD")

    def setUp(self):
        super().setUp()
        upgrade_sample(self.sample)

    def test_current_public_receipt_uses_current_enrollment(self):
        public = self.publish()
        bundle, receipt = self.stage(public)
        self.assertEqual(receipt["enrollmentSha256"], runtime.TYPED_LIST_ENROLLMENT_SHA256)
        _, result = self.collect(bundle, public)
        self.assertTrue(result["originalBytesUnchanged"])
        self.assertFalse(result["formalAcceptanceGranted"])

    def test_current_sources_are_bound_by_the_existing_checkout_guard(self):
        terminal = public_controls.terminal
        for name in ("tools/shortcuts-simulator-qa/test_tagged_carrier_typed_list_graph.py",
                     runtime.TYPED_LIST_ENROLLMENT):
            self.assertIn(name, terminal.SOURCE_FILES)
        temporary = self.destination("typed-source-guard")
        temporary.mkdir()
        for name in terminal.SOURCE_FILES:
            target = temporary / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes((ROOT / name).read_bytes())
        public_controls.git(temporary, "init", "-q")
        public_controls.git(temporary, "add", ".")
        public_controls.git(temporary, "commit", "-qm", "Pin typed List graph source inventory")
        commit = public_controls.git(temporary, "rev-parse", "HEAD")
        program = ("import sys;sys.path.insert(0,sys.argv[1]+'/tools/shortcuts-simulator-qa');"
                   "import qa_terminal_receipts as q;q.verify_checkout(sys.argv[1],sys.argv[2])")
        def verify():
            return public_controls.subprocess.run(
                [public_controls.sys.executable, "-B", "-c", program, str(temporary), commit],
                capture_output=True, timeout=15)
        self.assertEqual(verify().returncode, 0)
        for name in ("tools/shortcuts-simulator-qa/test_tagged_carrier_typed_list_graph.py",
                     runtime.TYPED_LIST_ENROLLMENT):
            target = temporary / name
            raw = target.read_bytes()
            target.write_bytes(raw + b"\n")
            with self.subTest(source=name):
                self.assertNotEqual(verify().returncode, 0)
            target.write_bytes(raw)

    def test_current_enrollment_must_be_committed_and_exact(self):
        public = self.publish()
        root = self.clone(self.repo, "current-enrollment-drift")
        target = root / runtime.TYPED_LIST_ENROLLMENT
        target.write_bytes(target.read_bytes() + b" ")
        with self.assertRaises(ValueError):
            self.stage(public, repo=root)


if __name__ == "__main__":
    unittest.main()
