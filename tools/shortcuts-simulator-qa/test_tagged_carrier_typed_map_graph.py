"""Current typed Map graph controls with both historical byte identities retained.

The current unsigned graph is the actual clean-G CLI output. Signing, callback
and publication values below are synthetic controls; no native acceptance is
claimed. No test invokes Go, the compiler, Shortcuts or a signer.
"""
import copy
import hashlib
import json
from pathlib import Path
import plistlib
import re
import tempfile
import unittest
import uuid

import tagged_carrier_graph as graph
import tagged_carrier_runtime as runtime
import test_tagged_carrier_graph as historical
import test_tagged_carrier_typed_list_graph as typed_list
import test_tagged_carrier_runtime as runtime_controls
import test_tagged_carrier_public_originals as public_controls

QA = Path(__file__).parent
ROOT = QA.parents[1]
CURRENT = QA / "fixtures/source-graphs/qa-tagged-value-carrier-v2.compiler-4f1d28e7.plist"
CURRENT_SHA = "a950c240e4bac50c265f19a6b6ebba384fc85c3067172d59a174cfdb3aab6d34"
COMPILER = "4f1d28e7d62593d23bbd203809368e3986597f86"


def current_native():
    raw = CURRENT.read_bytes()
    if hashlib.sha256(raw).hexdigest() != CURRENT_SHA:
        raise AssertionError("actual current compiler fixture changed")
    return raw


def current_actions():
    return plistlib.loads(current_native())["WFWorkflowActions"]


def current_proof(actions):
    return graph.validate_actions(actions, graph_model=graph.TYPED_MAP_GRAPH)


def compiled_proof(native):
    return graph.validate_compiled(
        (QA / "fixtures/qa-tagged-value-carrier-v2.cherri").read_bytes(),
        (QA / "fixtures/qa-tagged-value-carrier-v2.expected.json").read_bytes(), native)


def map_payload(actions):
    role = graph.expected_program(typed_list_cells=True, typed_map_cells=True).roles
    return historical.p(actions, role["mapCell"])["WFItems"]["Value"]["WFDictionaryFieldValueItems"][3]


def upgrade_sample(sample):
    sample.unsigned = current_native()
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


class TypedMapGraphControls(unittest.TestCase):
    def test_actual_current_graph_has_exact_one_source_driven_historical_delta(self):
        native = current_native()
        manifest = json.loads(CURRENT.with_suffix(".json").read_bytes())
        self.assertEqual(manifest["compilerSource"], COMPILER)
        self.assertEqual(manifest["unsignedSha256"], CURRENT_SHA)
        self.assertEqual(manifest["unsignedBytes"], len(native))
        self.assertEqual(manifest["compilerBinarySha256"],
                         "a3947f846cc560443767369093c8d6249bd595c1b150019100459943faa00c26")
        self.assertFalse(manifest["nativeExecuted"])
        self.assertFalse(manifest["formalAcceptanceGranted"])
        old_expected = graph.expected_program(typed_list_cells=True)
        old_normal = graph.normalized_actions(typed_list.current_actions(), old_expected)
        new_normal = graph.normalized_actions(current_actions(), old_expected)
        self.assertEqual(old_normal, old_expected.actions)
        path = "/124/WFWorkflowActionParameters/WFItems/Value/WFDictionaryFieldValueItems/3/WFItemType"
        self.assertEqual(graph.difference(new_normal, old_normal), path)
        altered = copy.deepcopy(old_normal)
        field = altered[124]["WFWorkflowActionParameters"]["WFItems"]["Value"]["WFDictionaryFieldValueItems"][3]
        self.assertIs(type(field["WFItemType"]), int)
        self.assertEqual(field["WFItemType"], 0)
        field["WFItemType"] = 1
        # This complete equality covers every sibling kind, value, reference,
        # generated slot and control region; no other leaf is disregarded.
        self.assertEqual(new_normal, altered)
        result = compiled_proof(native)
        self.assertEqual(result["actionCount"], 236)
        self.assertEqual(result["graphModel"], graph.TYPED_MAP_GRAPH)
        self.assertEqual(result, {**current_proof(current_actions()),
            "sourceAuthenticated": True, "sourceSha256": graph.SOURCE_SHA256,
            "expectedContractSha256": graph.CONTRACT_SHA256,
            "unsignedSha256": CURRENT_SHA, "unsignedBytes": len(native)})
        self.assertFalse(result["nativeCarrierPreservationVerified"])
        self.assertFalse(result["appleExecutionAuthenticated"])
        self.assertFalse(result["formalAcceptanceGranted"])

    def test_only_the_two_exact_historical_byte_strings_select_historical_models(self):
        for path, count, model in (
                (historical.ORIGINAL, 225, None),
                (typed_list.CURRENT, 236, graph.TYPED_LIST_GRAPH)):
            raw = path.read_bytes()
            with self.subTest(compiler=path.name):
                result = compiled_proof(raw)
                self.assertEqual(result["actionCount"], count)
                self.assertEqual(result.get("graphModel"), model)
                reencoded = plistlib.dumps(plistlib.loads(raw), fmt=plistlib.FMT_BINARY)
                self.assertNotEqual(reencoded, raw)
                # The same old Text-field graph cannot gain historical authority
                # from its action count or by changing its unsigned byte identity.
                with self.assertRaisesRegex(ValueError, "TAGGED_CARRIER_GRAPH_"):
                    compiled_proof(reencoded)
                with self.assertRaisesRegex(ValueError, "TAGGED_CARRIER_GRAPH_"):
                    current_proof(plistlib.loads(raw)["WFWorkflowActions"])
        with self.assertRaisesRegex(ValueError, "FULL_ACTION_CONTRACT"):
            graph.validate_actions(current_actions())

    def test_current_alpha_identity_normalization_does_not_require_the_golden_byte_string(self):
        document = plistlib.loads(current_native())
        identities = set(re.findall(graph.UUID_PATTERN, json.dumps(document)))
        renamed = {value: str(uuid.uuid5(uuid.NAMESPACE_URL, "typed-map-" + value)).upper()
                   for value in identities}
        def rename(value):
            if isinstance(value, dict):
                return {key: rename(item) for key, item in value.items()}
            if isinstance(value, list):
                return [rename(item) for item in value]
            if isinstance(value, str):
                return re.sub(graph.UUID_PATTERN, lambda match: renamed[match.group()], value)
            return value
        changed = plistlib.dumps(rename(document), fmt=plistlib.FMT_BINARY)
        self.assertNotEqual(hashlib.sha256(changed).hexdigest(), CURRENT_SHA)
        proof = compiled_proof(changed)
        self.assertEqual(proof["graphModel"], graph.TYPED_MAP_GRAPH)
        self.assertEqual(proof["actionCount"], 236)
        self.assertFalse(proof["formalAcceptanceGranted"])

    def test_current_map_field_kind_is_exact_integer_dictionary(self):
        actual = current_actions()
        current_proof(actual)
        self.assertIs(type(map_payload(actual)["WFItemType"]), int)
        self.assertEqual(map_payload(actual)["WFItemType"], 1)
        for value in (0, 2, 3, 4, 5, True, False, 1.0, "1", None):
            with self.subTest(value=value, python_type=type(value).__name__):
                damaged = copy.deepcopy(actual)
                map_payload(damaged)["WFItemType"] = value
                with self.assertRaisesRegex(ValueError, "FULL_ACTION_CONTRACT"):
                    current_proof(damaged)

    def test_current_map_payload_keeps_the_original_dictionary_producer_and_shape(self):
        actual = current_actions()
        current_proof(actual)
        roles = graph.expected_program(typed_list_cells=True, typed_map_cells=True).roles
        mutations = {
            "text-producer": lambda a: map_payload(a).update(WFValue=historical.edge_to(a, 10)),
            "list-producer": lambda a: map_payload(a).update(
                WFValue=historical.edge_to(a, roles["originalList"])),
            "literal-map": lambda a: map_payload(a).update(WFValue=graph.dictionary_state([
                ("alpha", 0, graph.text_state("LEFT")), ("beta", 0, graph.text_state("RIGHT"))])),
            "text-token-wrapper": lambda a: map_payload(a).update(
                WFValue=graph.text_state("\ufffc", [historical.edge_to(a, roles["originalMap"])])),
            "coercion": lambda a: map_payload(a)["WFValue"]["Value"].update(
                Aggrandizements=[{"Type": "WFCoercionVariableAggrandizement",
                                 "CoercionItemClass": "WFStringContentItem"}]),
            "value-key": lambda a: map_payload(a).update(WFKey=graph.text_state("payload")),
            "extra-field-state": lambda a: map_payload(a).update(WFUnexpectedState=True),
        }
        for name, mutate in mutations.items():
            damaged = copy.deepcopy(actual)
            mutate(damaged)
            with self.subTest(fault=name), self.assertRaisesRegex(ValueError, "TAGGED_CARRIER_GRAPH_"):
                current_proof(damaged)

    def test_current_model_enrollment_and_trace_have_one_coherent_identity(self):
        proof = compiled_proof(current_native())
        self.assertEqual(runtime.enrollment_binding(proof),
                         (runtime.TYPED_MAP_ENROLLMENT, runtime.TYPED_MAP_ENROLLMENT_SHA256))
        enrolled = runtime.enrollment(ROOT, proof)
        self.assertEqual(enrolled["graphModel"], graph.TYPED_MAP_GRAPH)
        self.assertEqual(enrolled["nativeActionCount"], 236)
        self.assertEqual(enrolled["traceEvents"][2]["stepSequence"], 229)
        self.assertEqual(enrolled["sourceGraphCompiler"], COMPILER)
        self.assertTrue(enrolled["diagnosticOnly"])
        self.assertFalse(enrolled["formalAcceptanceGranted"])
        for altered in ({**proof, "actionCount": 225}, {**proof, "actionCount": 236.0},
                        {**proof, "graphModel": "unknown-current-map"}, []):
            with self.subTest(proof=altered), self.assertRaisesRegex(ValueError, "ENROLLMENT_GRAPH"):
                runtime.enrollment_binding(altered)
        for model in ("unknown", graph.TYPED_LIST_GRAPH, 1, False, [], {}):
            with self.subTest(model=model), self.assertRaisesRegex(ValueError, "MODEL"):
                graph.validate_actions(current_actions(), graph_model=model)

    def test_current_source_and_contract_pins_remain_mandatory(self):
        source = (QA / "fixtures/qa-tagged-value-carrier-v2.cherri").read_bytes()
        expected = (QA / "fixtures/qa-tagged-value-carrier-v2.expected.json").read_bytes()
        for original, altered, code in (
                (source, source + b"\n", "SOURCE_SHA256"),
                (expected, expected + b"\n", "CONTRACT_SHA256")):
            with self.subTest(code=code), self.assertRaisesRegex(ValueError, code):
                graph.validate_compiled(altered if code == "SOURCE_SHA256" else source,
                                        altered if code == "CONTRACT_SHA256" else expected,
                                        current_native())


def make_current_fault_test(name, mutation):
    def test(self):
        actions = current_actions()
        current_proof(actions)
        before = plistlib.dumps(actions, fmt=plistlib.FMT_BINARY)
        mutation(actions)
        self.assertNotEqual(plistlib.dumps(actions, fmt=plistlib.FMT_BINARY), before,
                            "fault must modify typed native bytes")
        with self.assertRaisesRegex(ValueError, "TAGGED_CARRIER_GRAPH_"):
            current_proof(actions)
    test.__name__ = "test_reject_" + name
    return test


# Reuse every original structural fault, including the typed List cardinality
# family. Each current negative first proves the unmodified current graph.
for fault_name, mutation in typed_list.current_faults().items():
    setattr(TypedMapGraphControls, "test_reject_" + fault_name,
            make_current_fault_test(fault_name, mutation))


class TypedMapRuntimeControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        runtime_controls.TaggedRuntimeControls.setUpClass()
        cls.oracle_program = runtime_controls.TaggedRuntimeControls.oracle_program
        cls.assertion_program = runtime_controls.TaggedRuntimeControls.assertion_program

    def setUp(self):
        temporary = tempfile.TemporaryDirectory(prefix="typed-map-runtime-controls-")
        self.addCleanup(temporary.cleanup)
        self.sample = runtime_controls.SyntheticTaggedRun(Path(temporary.name) / "run")
        upgrade_sample(self.sample)

    def test_actual_shell_handlers_join_current_preparation_signing_callback_and_trace(self):
        observed = self.sample.oracle(self.oracle_program)
        self.assertTrue(observed["runtimeObservationVerified"], observed["reason"])
        self.assertEqual(observed["enrollmentSha256"], runtime.TYPED_MAP_ENROLLMENT_SHA256)
        self.assertEqual(observed["traceRecords"][2]["stepSequence"], 229)
        assertions = self.sample.assertions(self.assertion_program, observed)
        self.assertEqual(assertions["enrollmentSha256"], runtime.TYPED_MAP_ENROLLMENT_SHA256)
        self.assertTrue(assertions["runtimeObservationVerified"])
        self.assertFalse(assertions["semanticContractVerified"])
        self.assertFalse(assertions["appleExecutionAuthenticated"])
        self.assertFalse(assertions["formalAcceptanceGranted"])

    def test_historical_model_or_enrollment_cannot_relabel_current_unsigned_bytes(self):
        original = copy.deepcopy(self.sample.manifest)
        mutations = (
            lambda row: row["taggedCarrierProbe"]["graph"].update(graphModel=graph.TYPED_LIST_GRAPH),
            lambda row: row["taggedCarrierProbe"].update(enrollmentSha256=runtime.TYPED_LIST_ENROLLMENT_SHA256),
            lambda row: row["taggedCarrierProbe"].update(enrollmentSha256=runtime.ENROLLMENT_SHA256),
            lambda row: row.update(nativeActionCount=225),
        )
        for mutate in mutations:
            manifest = copy.deepcopy(original)
            mutate(manifest["fixtures"][0])
            self.sample.write("compiler-manifest.json", manifest)
            result = self.sample.observe()
            self.assertEqual(result["runGate"], "FAIL_RUNTIME")
            self.assertFalse(result["runtimeObservationVerified"])
        self.sample.write("compiler-manifest.json", original)

    def test_current_trace_requires_the_exact_current_after_sequence(self):
        actual = self.sample.observe()
        self.assertEqual(actual["runGate"], "PASS", actual["reason"])
        self.assertEqual(actual["traceGate"], "PASS", actual["reason"])
        for sequence in (218, 228, 230, 229.0):
            self.sample.records[2]["stepSequence"] = sequence
            self.sample.event["tracePayload"] = "\n".join(json.dumps(row) for row in self.sample.records)
            self.sample.write("runtime/callback-events.json", [self.sample.event])
            observed = self.sample.observe()
            self.assertEqual(observed["runGate"], "PASS")
            self.assertEqual(observed["traceGate"], "FAIL_RUNTIME")
            self.assertEqual(observed["reason"], "TAGGED_RUNTIME_TRACE_INLINE")
            self.assertFalse(observed["runtimeObservationVerified"])

    def test_current_enrollment_bytes_are_independently_pinned(self):
        with tempfile.TemporaryDirectory(prefix="typed-map-enrollment-") as temporary:
            root = Path(temporary)
            target = root / runtime.TYPED_MAP_ENROLLMENT
            target.parent.mkdir(parents=True)
            target.write_bytes((ROOT / runtime.TYPED_MAP_ENROLLMENT).read_bytes() + b" ")
            with self.assertRaisesRegex(ValueError, "ENROLLMENT_SOURCE"):
                runtime.enrollment(root, compiled_proof(current_native()))


class TypedMapPublicOriginalControls(unittest.TestCase):
    destination = public_controls.TaggedPublicOriginalControls.destination
    publish = public_controls.TaggedPublicOriginalControls.publish
    stage = public_controls.TaggedPublicOriginalControls.stage
    collect = public_controls.TaggedPublicOriginalControls.collect
    clone = public_controls.TaggedPublicOriginalControls.clone

    @classmethod
    def setUpClass(cls):
        public_controls.TaggedPublicOriginalControls.setUpClass.__func__(cls)
        target = cls.repo / runtime.TYPED_MAP_ENROLLMENT
        target.write_bytes((ROOT / runtime.TYPED_MAP_ENROLLMENT).read_bytes())
        public_controls.git(cls.repo, "add", ".")
        public_controls.git(cls.repo, "commit", "-qm", "Pin synthetic current typed-Map enrollment")
        cls.commit = public_controls.git(cls.repo, "rev-parse", "HEAD")

    def setUp(self):
        public_controls.TaggedPublicOriginalControls.setUp(self)
        upgrade_sample(self.sample)

    def test_current_original_stage_collect_retains_the_existing_custody_assertions(self):
        public_controls.TaggedPublicOriginalControls.test_actual_stage_collect_preserves_three_originals_and_text_quarantine(self)
        public = self.publish()
        _, receipt = self.stage(public)
        self.assertEqual(receipt["enrollmentSha256"], runtime.TYPED_MAP_ENROLLMENT_SHA256)

    def test_current_enrollment_must_be_committed_as_its_actual_new_bytes(self):
        public = self.publish()
        root = self.clone(self.repo, "current-map-enrollment-drift")
        target = root / runtime.TYPED_MAP_ENROLLMENT
        target.write_bytes((ROOT / runtime.TYPED_LIST_ENROLLMENT).read_bytes())
        with self.assertRaises(ValueError):
            self.stage(public, repo=root)

    def test_current_enrollment_and_control_source_join_the_original_checkout_guard(self):
        terminal = public_controls.terminal
        names = ("tools/shortcuts-simulator-qa/test_tagged_carrier_typed_map_graph.py",
                 runtime.TYPED_MAP_ENROLLMENT)
        for name in names:
            self.assertIn(name, terminal.SOURCE_FILES)
        temporary = self.destination("typed-map-source-guard")
        temporary.mkdir()
        for name in terminal.SOURCE_FILES:
            target = temporary / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes((ROOT / name).read_bytes())
        public_controls.git(temporary, "init", "-q")
        public_controls.git(temporary, "add", ".")
        public_controls.git(temporary, "commit", "-qm", "Pin current typed-Map source inventory")
        commit = public_controls.git(temporary, "rev-parse", "HEAD")
        program = ("import sys;sys.path.insert(0,sys.argv[1]+'/tools/shortcuts-simulator-qa');"
                   "import qa_terminal_receipts as q;q.verify_checkout(sys.argv[1],sys.argv[2])")
        def verify():
            return public_controls.subprocess.run(
                [public_controls.sys.executable, "-B", "-c", program, str(temporary), commit],
                capture_output=True, timeout=15)
        self.assertEqual(verify().returncode, 0)
        for name in names:
            target = temporary / name
            raw = target.read_bytes()
            target.write_bytes(raw + b"\n")
            with self.subTest(source=name):
                self.assertNotEqual(verify().returncode, 0)
            target.write_bytes(raw)


if __name__ == "__main__":
    unittest.main()
