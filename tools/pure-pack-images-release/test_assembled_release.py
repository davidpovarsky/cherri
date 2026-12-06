#!/usr/bin/env python3
"""Check the additive Images release against both original package byte sets.

This reads packages built by the existing assembler. It neither assembles a
package nor imports the registry, compiler, consumer or component guards.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import sys
import unittest

SOURCE = "b351b4f342a5530ef5ab4d12554abaa5739e5d13"
PRIOR_MANIFEST = "983057c2f80ed9522829f5a0a1716e63dacd0b6c265291d4511f272ba0f935d9"
NEW_MODULE = "reminder_images_setter.cherri"
NEW_INCLUDE = "#include 'modules/" + NEW_MODULE + "'"
CHANGED_METADATA = {"components.lock.json", "apple-actions-pack-index.cherri",
                    "package.json", "checksums.sha256"}
NEW_FILES = {"modules/" + NEW_MODULE,
             "components/pure-pack-reminder-images/" + NEW_MODULE,
             "components/pure-pack-reminder-images/manifest.json",
             "components/pure-pack-reminder-images/verify_reminder_images.py"}


def identity(data):
    return {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}


def snapshot(root):
    if not root.is_dir() or root.is_symlink():
        raise ValueError("Expected an ordinary package directory")
    files = {}
    for path in sorted(root.rglob("*")):
        if path.is_symlink():
            raise ValueError("Package symlinks are not admitted")
        if path.is_file():
            files[path.relative_to(root).as_posix()] = path.read_bytes()
        elif not path.is_dir():
            raise ValueError("Package contains a special file")
    return files


class ImagesAssemblyTests(unittest.TestCase):
    def test_full_package_membership_hashes_and_checksums(self):
        for files, count in [(self.prior, 70), (self.candidate, 74)]:
            with self.subTest(fileCount=count):
                self.assertEqual(len(files), count)
                self.assertNotIn(".incomplete", files)
                manifest = json.loads(files["package.json"])
                payload = {k:v for k,v in files.items()
                           if k not in {"package.json", "checksums.sha256"}}
                self.assertEqual(manifest["files"], {k:identity(v) for k,v in payload.items()})
                covered = {**payload, "package.json": files["package.json"]}
                expected = "".join(identity(covered[k])["sha256"] + "  " + k + "\n"
                                   for k in sorted(covered)).encode()
                self.assertEqual(files["checksums.sha256"], expected)

    def test_all_prior_nonmetadata_package_bodies_are_identical(self):
        self.assertEqual(set(self.candidate) - set(self.prior), NEW_FILES)
        self.assertEqual(set(self.prior) - set(self.candidate), set())
        changed = {k for k in self.prior if self.prior[k] != self.candidate[k]}
        self.assertEqual(changed, CHANGED_METADATA)
        self.assertEqual(len(set(self.prior) - CHANGED_METADATA), 66)

    def test_ten_previous_component_pins_and_shared_primitive_remain_exact(self):
        old = json.loads(self.prior["components.lock.json"])
        new = json.loads(self.candidate["components.lock.json"])
        self.assertEqual(len(old["components"]), 10)
        self.assertEqual(new["components"][:-1], old["components"])
        self.assertEqual({k:v for k,v in new.items() if k != "components"},
                         {k:v for k,v in old.items() if k != "components"})
        entry = new["components"][-1]
        self.assertEqual((entry["id"], entry["sourceCommit"], entry["manifestShape"], entry["valueKind"]),
                         ("reminder-images", SOURCE, "profiles", "attachment"))
        for kind in ["manifest", "module", "verifier"]:
            pin = entry[kind]
            data = self.candidate["components/" + pin["path"]]
            self.assertEqual(identity(data), {k:pin[k] for k in ["bytes", "sha256"]})
            self.assertEqual(hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest(), pin["gitBlob"])

    def test_original_sixteen_profiles_survive_with_one_images_profile(self):
        old, new = self.prior_manifest, self.candidate_manifest
        self.assertEqual(old["counts"], {"baseModules":20, "supplementaryModules":10,
                                        "modules":30, "setterProfiles":16})
        self.assertEqual(new["counts"], {"baseModules":20, "supplementaryModules":11,
                                        "modules":31, "setterProfiles":17})
        remaining = [p for p in new["profiles"] if p["component"] != "reminder-images"]
        self.assertEqual(remaining, old["profiles"])
        images = [p for p in new["profiles"] if p["component"] == "reminder-images"]
        self.assertEqual(images, [{"callable":"pureSetReminderImages",
             "identifier":"is.workflow.actions.setters.reminders", "property":"Images",
             "valueKey":"WFReminderContentItemImages", "component":"reminder-images",
             "valueKind":"attachment", "fixedParameters":{"WFContentItemPropertyName":"Images", "Mode":"Set"}}])
        self.assertEqual(new["base"], old["base"])
        self.assertFalse(new["nativeRuntimeCredit"])
        self.assertFalse(new["installed"])

    def test_index_and_modules_add_only_the_original_images_definition(self):
        old = self.prior["apple-actions-pack-index.cherri"].decode().splitlines()
        new = self.candidate["apple-actions-pack-index.cherri"].decode().splitlines()
        self.assertEqual(new.count(NEW_INCLUDE), 1)
        self.assertEqual([line for line in new if line != NEW_INCLUDE], old)
        names = [k for k in self.candidate if k.startswith("modules/") and k.endswith(".cherri")]
        self.assertEqual(len(names), 31)
        self.assertEqual(self.candidate["modules/" + NEW_MODULE],
                         self.candidate["components/pure-pack-reminder-images/" + NEW_MODULE])
        self.assertEqual(identity(self.candidate["modules/" + NEW_MODULE]),
                         {"bytes":372,"sha256":"1e076f5e40cb2189cc15861688c58af33ba5504c44713d0450fcd0f958131841"})

    def test_generated_metadata_binds_the_exact_component_lock(self):
        lock = self.candidate["components.lock.json"]
        self.assertEqual(self.candidate_manifest["componentLockSHA256"], identity(lock)["sha256"])
        component = json.loads(self.candidate["components/pure-pack-reminder-images/manifest.json"])
        self.assertEqual(component["status"], "QUALIFIED_ORIGINAL_PURE_ARTIFACTS_STANDALONE")
        self.assertEqual(component["verification"]["testsExecuted"], 11)
        self.assertEqual(component["verification"]["artifactOnlyNewCompilerInvocations"], 0)
        self.assertFalse(component["nativeEvidence"]["nativeRuntimeCredit"])
        self.assertEqual(component["packageIntegration"]["status"], "NOT_IN_CLOSED_COMPOSED_RELEASE")
        # The component's historical qualification remains unchanged. This new
        # release is established by its own assembly/consumer records.


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--prior-package", required=True, type=Path)
    parser.add_argument("--package", required=True, type=Path)
    args = parser.parse_args(argv)
    prior, candidate = snapshot(args.prior_package), snapshot(args.package)
    if identity(prior["package.json"])["sha256"] != PRIOR_MANIFEST:
        raise ValueError("The prior package is not the closed release")
    ImagesAssemblyTests.prior = prior
    ImagesAssemblyTests.candidate = candidate
    ImagesAssemblyTests.prior_manifest = json.loads(prior["package.json"])
    ImagesAssemblyTests.candidate_manifest = json.loads(candidate["package.json"])
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(ImagesAssemblyTests)
    names = [case.id() for case in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    unchanged = snapshot(args.prior_package) == prior and snapshot(args.package) == candidate
    report = {"status":"PASS" if result.wasSuccessful() and unchanged else "FAIL",
              "tests":result.testsRun,"failures":len(result.failures),"errors":len(result.errors),
              "skips":len(result.skipped),"testIDs":names,"packageBytesUnchanged":unchanged,
              "priorPackageFiles":len(prior),"packageFiles":len(candidate),
              "manifest":identity(candidate["package.json"]),
              "counts":ImagesAssemblyTests.candidate_manifest["counts"],
              "compilerInvocations":0,"nativeRuntimeCredit":False,"installed":False}
    print(json.dumps(report,sort_keys=True))
    return 0 if report["status"] == "PASS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
