"""Offline committed-compiler authority controls; no compiler or provider call."""
from contextlib import contextmanager
import copy
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest import mock
import evaluation_bundle as eb

class CommittedCompilerControls(unittest.TestCase):
    def setUp(self):
        self.consumer = "c" * 40
        self.source = "e" * 40
        self.binary = "f" * 64
        self.manifest = {"compilerRepo": eb.V2_COMPILER_REPOSITORY,
                         "compilerCommit": self.source, "compilerBinarySHA256": self.binary}
        self.raw = eb.canonical(self.manifest)
        self.mode, self.kind, self.relative = "100644", "blob", eb.V2_COMPILER_MANIFEST
        self.parents = (self.source + "\n").encode()
        self.object_override = None

    def git_original(self, command, **kwargs):
        self.assertEqual(command[:2], ["git", "--no-replace-objects"])
        self.assertEqual(kwargs, {"cwd": Path(eb.__file__).resolve().parents[2], "timeout": 15})
        args = command[2:]
        if args == ["status", "--porcelain"]:
            return b""
        if args == ["rev-parse", "HEAD"]:
            return (self.consumer + "\n").encode()
        if args == ["ls-tree", "-z", self.consumer, "--", eb.V2_COMPILER_MANIFEST]:
            blob = self.object_override or eb.hashlib.sha1(
                b"blob " + str(len(self.raw)).encode() + b"\0" + self.raw).hexdigest()
            return (self.mode + " " + self.kind + " " + blob + "\t" + self.relative + "\0").encode()
        if args == ["show", self.consumer + ":" + eb.V2_COMPILER_MANIFEST]:
            return self.raw
        if args == ["show", "-s", "--format=%P", self.consumer]:
            return self.parents
        raise AssertionError("unapproved synthetic Git source read")

    @contextmanager
    def authority(self, system="Linux", machine="aarch64"):
        with mock.patch.object(eb.subprocess, "check_output", side_effect=self.git_original) as git, \
             mock.patch.object(eb.platform, "system", return_value=system), \
             mock.patch.object(eb.platform, "machine", return_value=machine):
            yield git

    def test_exact_committed_consumer_resolves_its_sole_semantic_parent(self):
        for machine in ("aarch64", "arm64"):
            with self.subTest(machine=machine), self.authority(machine=machine) as git:
                profile = eb.reviewed_profile(eb.V2_PROFILE, require_compiler=True,
                                              implementation_sha=self.consumer)
                self.assertEqual(profile["compiler"], {"source_sha": self.source, "binary_sha256": self.binary})
                self.assertEqual(git.call_count, 3)
                self.assertEqual(profile["producer_files"], eb.V2_PRODUCER_FILES)
                self.assertEqual(len(profile["producer_files"]), 7)
                self.assertEqual(profile["compiler_environment_profile"], "isolated-defaults-linux/v2")

    def test_missing_or_malformed_fields_never_fall_back_to_a_historical_pin(self):
        cases = [
            lambda m: m.pop("compilerBinarySHA256"), lambda m: m.pop("compilerCommit"),
            lambda m: m.update(compilerBinarySHA256=None), lambda m: m.update(compilerBinarySHA256=True),
            lambda m: m.update(compilerBinarySHA256="0"*64), lambda m: m.update(compilerBinarySHA256="A"*64),
            lambda m: m.update(compilerCommit="0"*40), lambda m: m.update(compilerCommit=self.consumer),
            lambda m: m.update(compilerRepo="https://github.com/example/other.git"),
        ]
        for index, mutate in enumerate(cases):
            data = copy.deepcopy(self.manifest); mutate(data); self.raw = eb.canonical(data)
            with self.subTest(case=index), self.authority():
                with self.assertRaisesRegex(eb.BundleError, "UNREVIEWED_PROFILE_COMPILER"):
                    eb.committed_compiler(self.consumer)
        self.assertIsNone(eb.reviewed_profile(eb.V2_PROFILE)["compiler"])
        with self.assertRaisesRegex(eb.BundleError, "UNREVIEWED_PROFILE_COMPILER"):
            eb.reviewed_profile(eb.V2_PROFILE, require_compiler=True)

    def test_duplicate_nonobject_and_nonfinite_committed_json_are_rejected(self):
        for raw in (b'{"compilerCommit":"a","compilerCommit":"b"}',
                    b'{"compilerBinarySHA256":NaN}', b'[]',
                    eb.canonical({**self.manifest, "unrelated": "OVERFLOW"}).replace(b'"OVERFLOW"', b'1e400'),
                    eb.canonical(self.manifest).decode().encode("utf-16"),
                    eb.canonical(self.manifest).decode().encode("utf-16-le")):
            self.raw = raw
            with self.subTest(raw=raw), self.authority():
                with self.assertRaises((eb.BundleError, ValueError)):
                    eb.committed_compiler(self.consumer)

    def test_manifest_git_object_mode_path_and_bytes_are_independent_guards(self):
        for attribute, value, error in (
            ("mode", "120000", "COMPILER_MANIFEST_GIT_ENTRY"),
            ("mode", "100755", "COMPILER_MANIFEST_GIT_ENTRY"),
            ("kind", "tree", "COMPILER_MANIFEST_GIT_ENTRY"),
            ("relative", "elsewhere/compatibility-manifest.json", "COMPILER_MANIFEST_GIT_ENTRY"),
            ("object_override", "a"*40, "COMPILER_MANIFEST_GIT_BYTES"),
        ):
            original = getattr(self, attribute); setattr(self, attribute, value)
            with self.subTest(attribute=attribute), self.authority():
                with self.assertRaisesRegex(eb.BundleError, error):
                    eb.committed_compiler(self.consumer)
            setattr(self, attribute, original)

    def test_other_parent_merge_parent_and_unpinned_consumer_are_rejected(self):
        for parents in (b"\n", ("a"*40+"\n").encode(), (self.source+" "+"a"*40+"\n").encode()):
            self.parents = parents
            with self.subTest(parents=parents), self.authority():
                with self.assertRaisesRegex(eb.BundleError, "COMPILER_MANIFEST_REQUIRES_SOLE_S_PARENT"):
                    eb.committed_compiler(self.consumer)
        for source in (None, "", "main", "../HEAD", "C"*40):
            with self.subTest(source=source), self.authority() as git:
                with self.assertRaisesRegex(eb.BundleError, "UNREVIEWED_PROFILE_COMPILER"):
                    eb.committed_compiler(source)
                git.assert_not_called()

    def test_v2_refuses_wrong_execution_platform_before_any_git_or_seed(self):
        for system, machine in (("Darwin", "arm64"), ("Linux", "x86_64"), ("Windows", "ARM64")):
            with self.subTest(system=system, machine=machine), self.authority(system, machine) as git:
                with self.assertRaisesRegex(eb.BundleError, "V2_COMPILER_REQUIRES_LINUX_ARM64"):
                    eb.committed_compiler(self.consumer)
                git.assert_not_called()

    def test_environment_values_cannot_supply_or_redirect_the_compiler_authority(self):
        variables = {"CHERRI_AI_COMPILER_SHA256": "a"*64, "CHERRI_AI_COMPILER_SOURCE": "b"*40,
                     "CHERRI_AI_COMPILER_MANIFEST": "/untrusted/manifest.json"}
        with mock.patch.dict(os.environ, variables), self.authority():
            self.assertEqual(eb.committed_compiler(self.consumer),
                             {"source_sha": self.source, "binary_sha256": self.binary})
        self.manifest.pop("compilerBinarySHA256"); self.raw = eb.canonical(self.manifest)
        with mock.patch.dict(os.environ, variables), self.authority():
            with self.assertRaisesRegex(eb.BundleError, "UNREVIEWED_PROFILE_COMPILER"):
                eb.committed_compiler(self.consumer)

    def test_invalid_committed_authority_refuses_before_seal_output_and_seed(self):
        self.manifest.pop("compilerBinarySHA256"); self.raw = eb.canonical(self.manifest)
        with tempfile.TemporaryDirectory() as temp, self.authority(), \
             mock.patch.object(eb.secrets, "token_bytes") as seed, mock.patch.object(eb, "crypto") as crypto:
            output = Path(temp) / "never-created"
            repository = Path(eb.__file__).resolve().parents[2]
            with self.assertRaisesRegex(eb.BundleError, "UNREVIEWED_PROFILE_COMPILER"):
                eb.create_bundle(output, repository, Path(temp)/"not-read",
                                 Path(temp)/"no-model-receipt", Path(temp)/"no-model-response",
                                 profile=eb.V2_PROFILE)
            self.assertFalse(output.exists()); seed.assert_not_called(); crypto.assert_not_called()

    def test_unavailable_committed_object_is_retained_as_a_failure_without_fallback(self):
        with self.authority(), mock.patch.object(eb.subprocess, "check_output",
                side_effect=subprocess.CalledProcessError(128, ["git"])) as git:
            with self.assertRaises(subprocess.CalledProcessError):
                eb.committed_compiler(self.consumer)
            self.assertEqual(git.call_count, 1)

    def test_v1_retains_its_original_pin_without_manifest_or_platform_reads(self):
        with mock.patch.object(eb, "committed_compiler") as authority, \
             mock.patch.object(eb.platform, "system") as platform:
            selected = eb.reviewed_profile(eb.PROFILE, require_compiler=True)
            self.assertEqual(selected["compiler"], {"source_sha": eb.COMPILER_SOURCE, "binary_sha256": eb.COMPILER_SHA256})
            self.assertEqual(selected["producer_files"], eb.PRODUCER_FILES)
            authority.assert_not_called(); platform.assert_not_called()

if __name__ == "__main__":
    unittest.main()
