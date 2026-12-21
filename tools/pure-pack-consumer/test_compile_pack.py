"""Focused consumer boundary tests plus checks of one retained original-producer batch.

Boundary tests use a synthetic process result and the actual unchanged package,
filter and composed validators. They do not claim compiler or native acceptance.
The separate original-output class never recompiles its three retained fixtures.
"""
from __future__ import annotations

import argparse
import importlib.util
import json
import os
from pathlib import Path
import plistlib
import shutil
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("pure_consumer_test_subject", HERE / "compile_pack.py")
consumer = importlib.util.module_from_spec(spec)
spec.loader.exec_module(consumer)


def synthetic_plist():
    # A minimal ordinary action is enough for publication, mutation and process
    # controls; the actual fixture below separately checks four real setters.
    return plistlib.dumps({"WFWorkflowActions": [{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}]})


class ConsumerBoundaryTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.context = consumer.runtime()
        cls.rt = cls.context.__enter__()
        cls.package_source = Path(os.environ["PURE_PACK_CONSUMER_PACKAGE"])
        consumer.package_snapshot(cls.rt, cls.package_source)

    @classmethod
    def tearDownClass(cls):
        cls.context.__exit__(None, None, None)

    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="pure-consumer-unit-")
        self.root = Path(self.temporary.name)
        self.jobs = self.root / "jobs"
        self.project = self.jobs / "project"
        self.project.mkdir(parents=True)
        self.source = self.project / "main.cherri"
        self.source.write_text("#include 'apple-actions-pack-index.cherri'\nnothing()\n")
        self.package = self.root / "package"
        shutil.copytree(self.package_source, self.package)
        self.producer = self.root / "producer"
        self.producer.mkdir()
        self.build_receipt = self.root / "build.json"
        self.build_receipt.write_text('{"synthetic":true}\n')
        self.output = self.root / "existing.shortcut"
        self.original = b"previous destination must survive\n"
        self.output.write_bytes(self.original)
        self.evidence = self.root / "evidence"
        self.args = argparse.Namespace(package=self.package, producer_root=self.producer,
                    build_receipt=self.build_receipt, jobs_root=self.jobs, source=self.source,
                    output=self.output, evidence=self.evidence, timeout=1)
        self.data = synthetic_plist()
        self.producer_calls = 0

    def tearDown(self):
        self.temporary.cleanup()

    def producer_stub(self, *_args):
        self.producer_calls += 1
        return {"syntheticProducer": True}, b"synthetic executable, never launched"

    def execute_stub(self, argv, cwd, output, timeout, pass_fds):
        self.assertEqual(argv[2:], ["--no-ansi", "--skip-sign", "--no-toolkit"])
        self.assertEqual(len(pass_fds), 1)
        self.assertEqual(os.read(pass_fds[0], 100), b"synthetic executable, never launched")
        (cwd / "unit_unsigned.shortcut").write_bytes(self.data)
        (output / "stdout.original.bin").write_bytes(b"synthetic process control\n")
        (output / "stderr.original.bin").write_bytes(b"")
        report = {"status": "COMPLETED", "timedOut": False, "cancelled": False,
                  "exitCode": 0, "cleanup": {"groupGone": True}, "syntheticProcess": True,
                  "pid": 123456, "pgid": 123456, "sid": 123456}
        (output / "process.original.json").write_bytes(consumer.encoded(report))
        return report

    def consume(self, execute=None, producer=None):
        with patch.object(self.rt.service, "execute", execute or self.execute_stub), \
                patch.object(consumer, "producer_snapshot", producer or self.producer_stub):
            return consumer.consume(self.args, self.rt)

    def assert_preserved(self, report, code):
        self.assertNotEqual(code, 0)
        self.assertFalse(report["publicationCommitted"])
        self.assertEqual(self.output.read_bytes(), self.original)
        self.assertEqual(json.loads((self.evidence / "result.original.json").read_text()), report)

    def test_parameterless_nothing_publishes_exact_snapshot(self):
        report, code = self.consume()
        self.assertEqual(code, 0, report)
        self.assertTrue(report["publicationCommitted"])
        self.assertEqual(report["wire"]["status"], "NO_OPT_IN_SETTERS")
        self.assertEqual(self.output.read_bytes(), self.data)
        self.assertNotIn("WFWorkflowActionParameters", plistlib.loads(self.output.read_bytes())["WFWorkflowActions"][0])
        self.assertEqual(self.producer_calls, 2)

    def test_compiler_exit_preserves_existing_output(self):
        def failed(*args, **kwargs):
            result = self.execute_stub(*args, **kwargs)
            result["exitCode"] = 1
            (args[2] / "process.original.json").write_bytes(consumer.encoded(result))
            return result
        report, code = self.consume(failed)
        self.assertIn("E_COMPILER_FAILED", report["error"]["message"])
        self.assert_preserved(report, code)

    def test_timeout_and_cancellation_preserve_existing_output(self):
        for field in ("timedOut", "cancelled"):
            with self.subTest(field=field):
                self.evidence = self.root / field
                self.args.evidence = self.evidence
                def interrupted(*args, **kwargs):
                    result = self.execute_stub(*args, **kwargs)
                    result[field] = True
                    result["status"] = "TIMED_OUT" if field == "timedOut" else "CANCELLED"
                    (args[2] / "process.original.json").write_bytes(consumer.encoded(result))
                    return result
                self.assert_preserved(*self.consume(interrupted))

    def test_dispatch_attempts_do_not_invent_spawned_compiler_calls(self):
        for mode in ("spawn-failed", "cancelled-before-spawn", "receipt-unavailable"):
            with self.subTest(mode=mode):
                self.evidence = self.root / mode
                self.args.evidence = self.evidence
                def not_started(_argv, _cwd, output, **_kwargs):
                    result = {"status": "FAILED", "exitCode": None, "timedOut": False,
                              "cancelled": mode == "cancelled-before-spawn",
                              "cleanup": {"childStarted": False, "groupGone": True}}
                    if mode != "receipt-unavailable":
                        (output / "process.original.json").write_bytes(consumer.encoded(result))
                    if mode != "cancelled-before-spawn":
                        raise OSError("synthetic spawn or receipt failure")
                    return result
                report, code = self.consume(not_started)
                self.assertEqual(report["compilerAttempts"], 1)
                if mode == "receipt-unavailable":
                    self.assertIsNone(report["compilerCalls"])
                    self.assertIn("processReceiptReadError", report)
                else:
                    self.assertEqual(report["compilerCalls"], 0)
                    self.assertFalse(report["process"]["cleanup"]["childStarted"])
                self.assert_preserved(report, code)

    def test_full_document_filter_gate_is_not_bypassed(self):
        value = plistlib.loads(self.data)
        value["WFWorkflowActions"].append({"WFWorkflowActionIdentifier": "is.workflow.actions.filter.calendarevents",
                                           "WFWorkflowActionParameters": {"WFContentItemFilter": {}}})
        self.data = plistlib.dumps(value)
        report, code = self.consume()
        self.assertIn("PURE_FILTER_PREDICATE_UNSUPPORTED", report["error"]["message"])
        self.assert_preserved(report, code)

    def test_malformed_present_parameters_are_rejected(self):
        self.data = plistlib.dumps({"WFWorkflowActions": [{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing",
                                                         "WFWorkflowActionParameters": []}]})
        self.assert_preserved(*self.consume())

    def test_authored_change_during_compile_is_not_published(self):
        def changed(*args, **kwargs):
            result = self.execute_stub(*args, **kwargs)
            self.source.write_bytes(self.source.read_bytes() + b"// external edit\n")
            return result
        report, code = self.consume(changed)
        self.assertIn("E_AUTHORED_PROJECT_CHANGED", report["error"]["message"])
        self.assert_preserved(report, code)

    def test_package_change_during_compile_is_not_published(self):
        original_readme = (self.package / "README.md").read_bytes()
        def changed(*args, **kwargs):
            result = self.execute_stub(*args, **kwargs)
            (self.package / "README.md").write_bytes(b"external package change")
            return result
        self.assert_preserved(*self.consume(changed))
        (self.package / "README.md").write_bytes(original_readme)
        capture = self.rt.service.project_snapshot
        def swapped(*args, **kwargs):
            source, project, files = capture(*args, **kwargs)
            files["README.md"] = b"coherent replacement between manifest read and capture\n"
            manifest = json.loads(files["package.json"])
            manifest["files"]["README.md"] = consumer.identity(files["README.md"])
            files["package.json"] = self.rt.assembler.encoded(manifest)
            files["checksums.sha256"] = "".join(
                consumer.identity(files[name])["sha256"] + "  " + name + "\n"
                for name in sorted(files) if name != "checksums.sha256").encode()
            # The unchanged package validator must recognize this as internally
            # consistent; only the original release pin should reject the swap.
            self.assertEqual(self.rt.assembler.verify_package_snapshot(files)["fileCount"], 70)
            return source, project, files
        with patch.object(self.rt.service, "project_snapshot", swapped):
            with self.assertRaisesRegex(consumer.ConsumerError, "E_PACKAGE_CAPTURE_CHANGED"):
                consumer.package_snapshot(self.rt, self.package)
        self.assertEqual(self.output.read_bytes(), self.original)

    def test_producer_postflight_failure_is_not_published(self):
        def changed(*args):
            if self.producer_calls:
                raise consumer.ConsumerError("E_COMPILER_PIN")
            return self.producer_stub(*args)
        report, code = self.consume(producer=changed)
        self.assertIn("E_COMPILER_PIN", report["error"]["message"])
        self.assert_preserved(report, code)

    def test_replaced_compiler_artifact_after_validation_is_rejected(self):
        original = self.rt.verifier.verify_bytes
        def replaced(data, registry):
            result = original(data, registry)
            (self.evidence / "stage/unit_unsigned.shortcut").write_bytes(b"changed after validation")
            return result
        with patch.object(self.rt.verifier, "verify_bytes", replaced):
            report, code = self.consume()
        self.assertIn("E_STAGE_CHANGED_AFTER_VALIDATION", report["error"]["message"])
        self.assert_preserved(report, code)

    def test_destination_change_is_never_overwritten(self):
        original = self.rt.verifier.verify_bytes
        def replaced(data, registry):
            result = original(data, registry)
            self.output.write_bytes(b"another writer's destination")
            return result
        with patch.object(self.rt.verifier, "verify_bytes", replaced):
            report, code = self.consume()
        self.assertNotEqual(code, 0)
        self.assertFalse(report["publicationCommitted"])
        self.assertIn("E_OUTPUT_CHANGED", report["error"]["message"])
        self.assertEqual(self.output.read_bytes(), b"another writer's destination")

    def test_prepublication_receipt_failure_preserves_output(self):
        original = consumer.persist
        def failed(path, value):
            if path.name == "publication.ready.json":
                raise OSError("synthetic prepared receipt failure")
            return original(path, value)
        with patch.object(consumer, "persist", failed):
            report, code = self.consume()
        self.assert_preserved(report, code)

    def test_postcommit_receipt_failure_reports_committed_output(self):
        original = consumer.persist
        def failed(path, value):
            if path.name == "result.original.json":
                raise OSError("synthetic final receipt failure")
            return original(path, value)
        with patch.object(consumer, "persist", failed):
            report, code = self.consume()
        self.assertEqual(code, 1)
        self.assertTrue(report["publicationCommitted"])
        self.assertIn("receiptError", report)
        self.assertEqual(report["status"], "PUBLICATION_COMMITTED_RECEIPT_ERROR")
        self.assertEqual(self.output.read_bytes(), self.data)
        self.assertEqual(json.loads((self.evidence / "publication.ready.json").read_text())["status"],
                         "VALIDATED_READY_TO_PUBLISH")

    def test_postrename_read_failure_remains_committed(self):
        original_replace, original_state = consumer.os.replace, consumer.output_state
        original_stat = consumer.os.stat
        committed = False
        def replace(*args, **kwargs):
            nonlocal committed
            original_replace(*args, **kwargs)
            committed = True
        def state(*args, **kwargs):
            if committed:
                raise OSError("synthetic post-rename read failure")
            return original_state(*args, **kwargs)
        def inode(path, *args, **kwargs):
            if committed and path == self.output.name and "dir_fd" in kwargs:
                raise OSError("synthetic post-rename classification failure")
            return original_stat(path, *args, **kwargs)
        with patch.object(consumer.os, "replace", replace), patch.object(consumer, "output_state", state), \
                patch.object(consumer.os, "stat", inode):
            report, code = self.consume()
        self.assertEqual(code, 1)
        self.assertTrue(report["publicationCommitted"])
        self.assertEqual(report["status"], "PUBLICATION_COMMITTED_POSTCOMMIT_ERROR")
        self.assertEqual(self.output.read_bytes(), self.data)

    def test_unclassifiable_interrupted_rename_reports_unknown(self):
        original_replace, original_stat = consumer.os.replace, consumer.os.stat
        committed = False
        def replace(*args, **kwargs):
            nonlocal committed
            original_replace(*args, **kwargs)
            committed = True
            raise OSError("synthetic interruption after replacement")
        def state(path, *args, **kwargs):
            if committed and path == self.output.name and "dir_fd" in kwargs:
                raise OSError("synthetic unavailable inode classification")
            return original_stat(path, *args, **kwargs)
        with patch.object(consumer.os, "replace", replace), patch.object(consumer.os, "stat", state):
            report, code = self.consume()
        self.assertEqual(code, 1)
        self.assertIsNone(report["publicationCommitted"])
        self.assertEqual(report["status"], "PUBLICATION_OUTCOME_UNKNOWN")
        self.assertIn("publicationClassificationError", report)
        self.assertEqual(self.output.read_bytes(), self.data)

    def test_atomic_replace_failure_preserves_output(self):
        with patch.object(consumer.os, "replace", side_effect=OSError("synthetic replace failure")):
            self.assert_preserved(*self.consume())
        self.assertEqual(list(self.root.glob("*.tmp")), [])

    def test_output_lease_rejects_another_consumer(self):
        with consumer.output_lease(self.output):
            with self.assertRaisesRegex(consumer.ConsumerError, "E_OUTPUT_BUSY"):
                with consumer.output_lease(self.output):
                    self.fail("second writer acquired the output")

    def test_index_and_module_collisions_are_refused(self):
        for relative in (consumer.INDEX, "modules/owned.cherri"):
            with self.subTest(relative=relative):
                path = self.project / relative
                path.parent.mkdir(exist_ok=True)
                path.write_bytes(b"nothing()\n")
                with self.assertRaisesRegex(consumer.ConsumerError, "E_PACKAGE_SOURCE_COLLISION"):
                    consumer.authored_snapshot(self.rt, self.source, self.jobs)
                path.unlink()

    def test_external_dependencies_are_refused_before_compiler(self):
        original = self.source.read_bytes()
        cases = [b"#import 'UnprovenApp'\n", b"const x = embedFile('/outside/file')\n",
                 b"#include 'outside.cherri'\n", b"#include '../outside.cherri'\n",
                 b"#include 'packages/@outside/main.cherri'\n"]
        for addition in cases:
            with self.subTest(addition=addition):
                self.source.write_bytes(original + addition)
                with self.assertRaises((consumer.ConsumerError, self.rt.service.ContractError)):
                    consumer.authored_snapshot(self.rt, self.source, self.jobs)
        self.source.write_bytes(original)
        (self.project / "info.plist").write_bytes(b"unproven automatic package")
        with self.assertRaisesRegex(consumer.ConsumerError, "E_EXTERNAL_PACKAGE"):
            consumer.authored_snapshot(self.rt, self.source, self.jobs)

    def test_missing_duplicate_and_embedded_include_collisions_are_refused(self):
        original = self.source.read_bytes()
        for data in (b"nothing()\n", original + b"#include 'apple-actions-pack-index.cherri'\n"):
            self.source.write_bytes(data)
            with self.assertRaises((consumer.ConsumerError, self.rt.service.ContractError)):
                consumer.authored_snapshot(self.rt, self.source, self.jobs)
        self.source.write_bytes(original + b"#include 'actions/calendar'\n")
        files = consumer.authored_snapshot(self.rt, self.source, self.jobs)[2]
        package = consumer.package_snapshot(self.rt, self.package)[1]
        with self.assertRaisesRegex(consumer.ConsumerError, "E_INCLUDE_COLLISION"):
            consumer.include_collisions(files, package)

    def test_symlink_output_and_protected_destination_are_refused(self):
        link = self.root / "link.shortcut"
        link.symlink_to(self.output)
        self.args.output = link
        with self.assertRaisesRegex(consumer.ConsumerError, "E_PATH_SYMLINK"):
            self.consume()
        self.args.output = self.project / "result.shortcut"
        with self.assertRaisesRegex(consumer.ConsumerError, "E_OUTPUT_PROTECTED"):
            self.consume()
        self.assertEqual(self.output.read_bytes(), self.original)


class OriginalConsumerOutputTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.root = Path(os.environ["PURE_PACK_CONSUMER_ORIGINAL_OUTPUTS"])
        cls.batch = json.loads((cls.root / "original-consumers.json").read_text())
        if cls.batch["fixtureCalls"] != 3 or cls.batch["caseOrder"] != ["success", "dynamic-priority", "compiler-error"]:
            raise AssertionError("Exactly the three original consumer invocations are required")

    def case(self, name):
        row = self.batch["cases"][name]
        data = (self.root / row["receipt"]).read_bytes()
        self.assertEqual(consumer.identity(data), row["receiptIdentity"])
        return row, json.loads(data)

    def test_original_success_preserves_all_typed_actions_and_source(self):
        row, receipt = self.case("success")
        self.assertEqual(row["consumerExit"], 0)
        self.assertEqual(receipt["status"], "PUBLISHED_UNSIGNED_VALIDATED_SNAPSHOT")
        self.assertTrue(receipt["publicationCommitted"])
        self.assertTrue(receipt["inputsUnchanged"])
        self.assertEqual(receipt["process"]["exitCode"], 0)
        output = (self.root / row["output"]).read_bytes()
        self.assertEqual(consumer.identity(output), {k: receipt["publishedArtifact"][k] for k in ("bytes", "sha256")})
        self.assertEqual(output, Path(receipt["unsignedArtifact"]["path"]).read_bytes())
        workflow = plistlib.loads(output)
        actions = workflow["WFWorkflowActions"]
        self.assertEqual(len(actions), 7)
        identities = [a["WFWorkflowActionParameters"]["UUID"] for a in actions[:-1]]
        self.assertEqual(len(set(identities)), 6)
        names = ["event", "label", "changedTitle", "changedLocation", "changedPriority", "changedURL"]
        def ref(i):
            return {"Type": "ActionOutput", "OutputUUID": identities[i], "OutputName": names[i]}
        def variable(i):
            return {"WFSerializationType": "WFTextTokenAttachment", "Value": ref(i)}
        def action(i, identifier, values):
            return {"WFWorkflowActionIdentifier": "is.workflow.actions." + identifier,
                    "WFWorkflowActionParameters": {**values, "UUID": identities[i], "CustomOutputName": names[i]}}
        title = {"WFSerializationType": "WFTextTokenString", "Value": {
            "string": "Consumer \ufffc", "attachmentsByRange": {"{9, 1}": ref(1)}}}
        expected = [action(0, "gettext", {"WFTextActionText": "Synthetic consumer event"}),
                    action(1, "gettext", {"WFTextActionText": "שלום 🌸"}),
                    action(2, "setters.calendarevents", {"WFInput": variable(0), "WFContentItemPropertyName": "Title",
                        "Mode": "Set", "ValueLabel": True, "WFCalendarEventContentItemTitle": title}),
                    action(3, "setters.calendarevents", {"WFInput": variable(2), "WFContentItemPropertyName": "Location",
                        "Mode": "Set", "ValueLabel": True, "WFCalendarEventContentItemLocation": "Room é"}),
                    action(4, "setters.reminders", {"WFInput": variable(0), "WFContentItemPropertyName": "Priority",
                        "Mode": "Set", "WFReminderContentItemPriority": "Medium"}),
                    action(5, "setters.reminders", {"WFInput": variable(4), "WFContentItemPropertyName": "URL",
                        "Mode": "Set", "WFReminderContentItemURL": "https://example.invalid/a%2Fb?x=1&x=2#raw"}),
                    {"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}]
        self.assert_typed(actions, expected)
        header_row = self.batch["headerBaseline"]
        header_bytes = (self.root / header_row["path"]).read_bytes()
        self.assertEqual(consumer.identity(header_bytes), header_row["identity"])
        header = plistlib.loads(header_bytes)
        self.assert_typed({key: value for key, value in workflow.items() if key != "WFWorkflowActions"},
                          {key: value for key, value in header.items() if key != "WFWorkflowActions"})
        self.assertEqual(receipt["wire"]["checkedActionIndices"], [2, 3, 4, 5])
        self.assertEqual(receipt["wire"]["availableProfileCount"], 16)
        for relative, pin in receipt["sourceInputs"].items():
            original = (HERE / "fixtures/success" / relative).read_bytes()
            self.assertEqual(consumer.identity(original), pin)
            self.assertEqual((Path(receipt["source"]).parent / relative).read_bytes(), original)

    def assert_typed(self, actual, expected):
        self.assertIs(type(actual), type(expected))
        if type(expected) is dict:
            self.assertEqual(set(actual), set(expected))
            for key in expected:
                self.assert_typed(actual[key], expected[key])
        elif type(expected) is list:
            self.assertEqual(len(actual), len(expected))
            for left, right in zip(actual, expected):
                self.assert_typed(left, right)
        else:
            self.assertEqual(actual, expected)

    def test_original_dynamic_value_compiles_but_cannot_replace_destination(self):
        row, receipt = self.case("dynamic-priority")
        self.assertEqual(row["consumerExit"], 1)
        self.assertEqual(receipt["compilerCalls"], 1)
        self.assertEqual(receipt["process"]["exitCode"], 0)
        self.assertFalse(receipt["publicationCommitted"])
        self.assertIn("E_PRIORITY_VALUE", receipt["error"]["message"])
        self.assertEqual(consumer.identity((self.root / row["output"]).read_bytes()), row["previousOutput"])

    def test_original_compiler_error_cannot_replace_destination(self):
        row, receipt = self.case("compiler-error")
        self.assertEqual(row["consumerExit"], 1)
        self.assertEqual(receipt["process"]["exitCode"], 1)
        self.assertFalse(receipt["publicationCommitted"])
        self.assertIn("E_COMPILER_FAILED", receipt["error"]["message"])
        self.assertEqual(consumer.identity((self.root / row["output"]).read_bytes()), row["previousOutput"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
