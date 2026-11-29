"""Exercise the exact ordinary selector and real callback verifier; no Apple run."""
import os
from pathlib import Path
import subprocess
import unittest

import file_archive_zip_diagnostic as probe
import test_runtime_callback_contract as callback
import test_workflow_input_contract as workflow


class ArchiveFileContractTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        callback.CallbackContractTests.setUpClass()
        workflow.WorkflowInputContractTests.setUpClass()
        cls.callback = callback.CallbackContractTests()
        cls.workflow = workflow.WorkflowInputContractTests()
        cls.root = Path(__file__).resolve().parents[2]

    def test_exact_original_body_and_independent_oracle_are_retained(self):
        source = self.root / "tools/shortcuts-simulator-qa/fixtures" / (probe.FIXTURE_ID + ".cherri")
        raw = source.read_bytes()
        observed = probe.verify_source(self.root, probe.FIXTURE_ID, raw)
        self.assertTrue(observed["originalBodyByteIdentical"])
        self.assertFalse(observed["instrumentedProgramIsOriginal"])
        self.assertFalse(observed["formalAcceptanceGranted"])
        self.assertEqual(observed["internalContentClass"], "NOT_OBSERVED")
        self.assertEqual(observed["appleRuntime"], "NOT_RUN")
        for before, after in ((b"1e0", b"1.0"), (b"setName(extracted,", b"setName(original,"),
                              (b"count(named,", b"count(original,"), (b"< 513", b"< 100000")):
            with self.subTest(mutation=before), self.assertRaises(ValueError):
                self.assertNotEqual(raw, raw.replace(before, after, 1))
                probe.verify_source(self.root, probe.FIXTURE_ID, raw.replace(before, after, 1))

    def test_distinct_selector_keeps_original_selector_closed(self):
        script = (self.root / "scripts/ios27_shortcuts_simulator_qa.sh").read_text()
        selector = script.split("# Select primary target fixture from SAMPLE_ID\n", 1)[1].split("LEGACY_COUNTERPART_SOURCE=", 1)[0]
        selector += '\nprintf "%s\\n" "$TARGET_FIXTURE_ID" "$TARGET_SOURCE_FILE" "$EXPECTED_SHORTCUT_NAME" "$EXPECTED_SEMANTIC_OUTPUT"\n'
        self.assertEqual(self.workflow.validate(["runtime", "ipad-default", probe.SAMPLE_ID, "false", "1", "true"]).returncode, 0)
        proc = subprocess.run([self.workflow.bash, "-s"], input=selector,
                              env={**os.environ, "SAMPLE_ID": probe.SAMPLE_ID, "ROOT_DIR": "/reviewed",
                                   "TARGET_SOURCE_RELATIVE": "../../unreviewed.cherri"},
                              capture_output=True, text=True, timeout=10)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(proc.stdout.splitlines(), [probe.FIXTURE_ID,
                         "/reviewed/tools/shortcuts-simulator-qa/fixtures/" + probe.FIXTURE_ID + ".cherri",
                         probe.FIXTURE_ID, probe.EXPECTED])
        for sample in ("qa-file-archive-zip-v2", probe.FIXTURE_ID, probe.SAMPLE_ID + ";exit 0", probe.SAMPLE_ID + "-private"):
            self.assertEqual(self.workflow.validate(["runtime", "ipad-default", sample, "false", "1", "true"]).returncode, 2)

    def test_each_observation_and_correlated_trace_is_mandatory(self):
        event = self.callback.event()
        event.update(fixtureId=probe.FIXTURE_ID, expectedShortcutName=probe.FIXTURE_ID, resultSummary=probe.EXPECTED)
        event["tracePayload"] = event["tracePayload"].replace("qa-unit", probe.FIXTURE_ID)
        proof = self.callback.verify([event], probe.FIXTURE_ID, probe.EXPECTED)
        self.assertEqual((proof["runGate"], proof["traceGate"]), ("PASS", "PASS"))
        for label, _, value in probe.FIELDS:
            changed = probe.EXPECTED.replace(":" + label + "=" + value, ":" + label + "=INVALID", 1)
            with self.subTest(field=label):
                self.assertNotEqual(changed, probe.EXPECTED)
                self.assertEqual(self.callback.verify([{**event, "resultSummary": changed}], probe.FIXTURE_ID,
                                                      probe.EXPECTED)["runGate"], "FAIL_RUNTIME")
        for changed in ({**event, "runId": "stale"}, {**event, "status": "ERROR"}):
            self.assertEqual(self.callback.verify([changed], probe.FIXTURE_ID, probe.EXPECTED)["runGate"], "FAIL_RUNTIME")
        self.assertEqual(self.callback.verify([{**event, "tracePayload": ""}], probe.FIXTURE_ID,
                                              probe.EXPECTED)["traceGate"], "FAIL_RUNTIME")


if __name__ == "__main__":
    unittest.main()
