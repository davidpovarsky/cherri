"""Focused malformed-binding controls using explicitly synthetic export files.

The positive original-export qualification is recorded separately; the PNG
header here is not a screenshot and can never supply visual acceptance.
"""
import hashlib
import json
import tempfile
import unittest
from pathlib import Path

from bind_ui_exports import BindingError, bind_exports, bound_file


class MalformedBindings(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.root = Path(self.directory.name).resolve()
        self.pins = {}
        device = {"deviceId": "fixture-device", "deviceName": "synthetic device",
                  "platform": "iOS Simulator", "modelName": "synthetic model"}
        self.case = {"nodeType": "Test Case", "nodeIdentifier": "Fixture/testObservation()",
                     "nodeIdentifierURL": "test://com.apple.xcode/Fixture/FixtureUITests/Fixture/testObservation",
                     "result": "Passed"}
        self.tree = {"devices": [device], "testNodes": [self.case],
                     "testPlanConfigurations": [{"configurationName": "Test Scheme Action"}]}
        self.summary = {"startTime": 100, "finishTime": 110,
                        "devicesAndConfigurations": [{"device": device,
                          "testPlanConfiguration": {"configurationName": "Test Scheme Action"}}]}
        self.manifest = [{"testIdentifier": self.case["nodeIdentifier"],
                          "testIdentifierURL": self.case["nodeIdentifierURL"], "attachments": []}]
        for kind in ("png", "txt"):
            name = "00000000-0000-0000-0000-000000000001." + kind
            self.manifest[0]["attachments"].append({
                "configurationName": "Test Scheme Action", "deviceId": "fixture-device",
                "deviceName": "synthetic device", "exportedFileName": name,
                "isAssociatedWithFailure": False, "timestamp": 105,
                "suggestedHumanReadableName": "stage_0_" + name})
            raw = (b"\x89PNG\r\n\x1a\n" + b"synthetic-not-a-screenshot" * 50 if kind == "png" else
                   b"identifier: 'workspaceDisplayModeMenu', label: 'Workspace View'")
            self.pin("attachments/" + name, raw)
        self.metadata()
        result = self.bind()
        self.assertIsNone(result["cellAcceptance"])
        self.assertIsNone(result["rootVisualReview"])

    def pin(self, relative, raw):
        path = self.root / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(raw)
        self.pins[relative] = {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}

    def metadata(self):
        for name, value in (("tests.stdout", self.tree), ("summary.stdout", self.summary),
                            ("attachments/manifest.json", self.manifest)):
            self.pin(name, json.dumps(value).encode())

    def bind(self):
        return bind_exports(self.root, tests="tests.stdout", summary="summary.stdout",
                            manifest="attachments/manifest.json", pins=self.pins,
                            source="1" * 40, custody_sha256="2" * 64)

    def test_cross_case_binding_is_rejected(self):
        self.manifest[0]["testIdentifierURL"] += "Foreign"
        self.metadata()
        with self.assertRaisesRegex(BindingError, "MANIFEST_CASE_NOT_IN_ACTUAL_TREE"):
            self.bind()

    def test_duplicate_case_url_is_rejected(self):
        self.tree["testNodes"].append(dict(self.case))
        self.metadata()
        with self.assertRaisesRegex(BindingError, "DUPLICATE_CASE_URL"):
            self.bind()

    def test_foreign_device_or_configuration_is_rejected(self):
        item = self.manifest[0]["attachments"][0]
        for field in ("deviceId", "configurationName"):
            original = item[field]
            item[field] = "foreign"
            self.metadata()
            with self.subTest(field=field), self.assertRaisesRegex(
                    BindingError, "ATTACHMENT_DEVICE_CONFIGURATION_MISMATCH"):
                self.bind()
            item[field] = original

    def test_ambiguous_stage_pair_is_rejected(self):
        original = self.manifest[0]["attachments"][0]
        duplicate = dict(original, exportedFileName="another.png")
        self.manifest[0]["attachments"].append(duplicate)
        self.pin("attachments/another.png", (self.root / "attachments" / original["exportedFileName"]).read_bytes())
        self.metadata()
        with self.assertRaisesRegex(BindingError, "AMBIGUOUS_STAGE_ATTACHMENT"):
            self.bind()

    def test_path_outside_original_root_is_rejected(self):
        with self.assertRaisesRegex(BindingError, "FILE_OUTSIDE_ROOT"):
            bound_file(self.root, "../outside", self.pins)

    def test_changed_original_bytes_are_rejected(self):
        path = self.root / "tests.stdout"
        raw = path.read_bytes()
        path.write_bytes(b"x" + raw[1:])
        with self.assertRaisesRegex(BindingError, "ORIGINAL_FILE_HASH"):
            self.bind()

    def test_conflicting_observed_languages_are_rejected(self):
        name = self.manifest[0]["attachments"][1]["exportedFileName"]
        raw = ("identifier: 'workspaceDisplayModeMenu', label: 'Workspace View'\n"
               "identifier: 'workspaceDisplayModeMenu', label: 'תצוגת העורך'").encode()
        self.pin("attachments/" + name, raw)
        with self.assertRaisesRegex(BindingError, "AMBIGUOUS_WORKSPACE_LANGUAGE"):
            self.bind()


if __name__ == "__main__":
    unittest.main(verbosity=2)
