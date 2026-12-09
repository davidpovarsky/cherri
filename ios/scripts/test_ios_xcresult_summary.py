#!/usr/bin/env python3
"""Offline controls for the new diagnostic protocol; no native calls or keys."""
import copy
import contextlib
import importlib.util
import io
import json
import os
from pathlib import Path
import runpy
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import types
import unittest
from unittest import mock
import zipfile

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
CANARY = "PRIVATE_XCRESULT_CANARY_path_nonce_message"


def load(name):
    spec = importlib.util.spec_from_file_location("_test_" + name, HERE / (name + ".py"))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


subject = load("collect_ios_xcresult_summary")
consumer = load("verify_ios_xcresult_summary")


def git(repo, *args):
    run = subprocess.run(["/usr/bin/git", "-C", str(repo), *args],
                         stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                         stderr=subprocess.PIPE, timeout=10)
    if run.returncode:
        raise AssertionError("SYNTHETIC_GIT_SETUP_FAILED")
    return run.stdout.decode().strip()


def fixture(parent):
    repo = parent / "repo"
    repo.mkdir()
    for name in subject.SOURCE_FILES:
        target = repo / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(REPO / name, target)
    git(repo, "init", "-q")
    git(repo, "config", "user.name", "Synthetic protocol control")
    git(repo, "config", "user.email", "synthetic@example.invalid")
    git(repo, "add", ".")
    git(repo, "commit", "-qm", "Synthetic source fixture")
    context = {"repository": subject.REPOSITORY, "workflowPath": subject.WORKFLOW,
               "workflowName": subject.WORKFLOW_NAME, "job": "ios-build",
               "event": "workflow_dispatch", "sourceSha": git(repo, "rev-parse", "HEAD"),
               "runId": 12345, "attempt": 1}
    root = parent / subject.root_name(context)
    sources = subject.source_binding(repo, context["sourceSha"], time.monotonic() + 15)
    reservation = subject.prepare(repo, context, root, deadline=time.monotonic() + 15)
    return repo, context, root, sources, reservation


def complete_native(repo, root):
    (root / "tests.xcresult").mkdir(mode=0o700)
    (repo / "ios/xcodetest.exitcode").write_bytes(b"65\n")


def fake_xcrun(parent, body):
    directory = parent / "bin"
    directory.mkdir(exist_ok=True)
    path = directory / "xcrun"
    path.write_text("#!" + sys.executable + "\nimport os,sys,time,pathlib\n"
                    "assert sys.argv[1:4] == ['xcresulttool','get','test-results']\n"
                    "assert sys.argv[4] in ('summary','tests') and sys.argv[5] == '--path'\n"
                    "assert pathlib.Path(sys.argv[6]).is_dir()\n" + body + "\n")
    path.chmod(0o700)
    return mock.patch.dict(os.environ, {"PATH": str(directory) + os.pathsep + os.environ.get("PATH", "")})


def outer_zip(receipt, cipher=None):
    stream = io.BytesIO()
    with zipfile.ZipFile(stream, "w", compression=zipfile.ZIP_DEFLATED) as archive:
        archive.writestr("receipt.json", subject.canonical(receipt))
        if cipher is not None:
            archive.writestr("ios-xcresult-summary.zip.p7m", cipher)
    return stream.getvalue()


def synthetic_encrypt(private, public, archive, archive_binding, recipient, deadline):
    """A named crypto boundary stub; the suite's positive setup encrypts for real."""
    encoded = b"\x30SYNTHETIC_CONTROL_ONLY"
    (public / "project-prerequisite.zip.p7m").write_bytes(encoded)
    return subject.digest_record(encoded)


class TestIOSXCResultSummary(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.owned = tempfile.TemporaryDirectory(prefix="ios-xcresult-controls-")
        cls.parent = Path(cls.owned.name).resolve()
        cls.repo, cls.context, cls.root, cls.sources, cls.reservation = fixture(cls.parent)
        complete_native(cls.repo, cls.root)
        body = ("import json\nsys.stdout.write(json.dumps({'private':" + repr(CANARY) +
                ",'component':sys.argv[4]}) + '\\n')")
        with fake_xcrun(cls.parent, body):
            cls.code, cls.receipt = subject.collect(
                cls.repo, cls.context, cls.root, cls.reservation)
        if cls.code != 0:
            raise AssertionError("SYNTHETIC_SEAL_SETUP_FAILED")
        cls.cipher = (cls.root / "public/ios-xcresult-summary.zip.p7m").read_bytes()
        cls.plain = (cls.root / "private/ios-xcresult-summary.zip").read_bytes()
        cls.outer = outer_zip(cls.receipt, cls.cipher)
        cls.artifact = cls.parent / "artifact.original.zip"
        cls.artifact.write_bytes(cls.outer)
        cls.plaintext = cls.parent / "synthetic-known-plaintext.zip"
        cls.plaintext.write_bytes(cls.plain)
        # Independent synthetic API/source witness, not values copied from receipt.
        cls.expected = {
            "schema": consumer.EXPECTED_SCHEMA, "context": cls.context, "workflowId": 777,
            "artifact": {"id": 888, "name": subject.ARTIFACT_NAME,
                         **subject.digest_record(cls.outer), "runId": cls.context["runId"],
                         "attempt": cls.context["attempt"], "sourceSha": cls.context["sourceSha"]},
            "sources": cls.sources,
        }

    @classmethod
    def tearDownClass(cls):
        cls.owned.cleanup()

    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="ios-xcresult-case-")
        self.addCleanup(self.temp.cleanup)
        self.path = Path(self.temp.name).resolve()

    def new_fixture(self):
        return fixture(self.path)

    def candidate(self, receipt=None, plain=None, cipher=None):
        receipt = copy.deepcopy(self.receipt if receipt is None else receipt)
        cipher = self.cipher if cipher is None else cipher
        if plain is not None:
            receipt["plaintextArchive"] = subject.digest_record(plain)
        raw = outer_zip(receipt, cipher)
        artifact = self.path / "candidate.zip"
        artifact.write_bytes(raw)
        expected = copy.deepcopy(self.expected)
        expected["artifact"].update(subject.digest_record(raw))
        plaintext = self.path / "candidate-private.zip"
        plaintext.write_bytes(self.plain if plain is None else plain)
        return artifact, plaintext, expected

    def test_real_capture_seal_and_independent_private_intake(self):
        self.assertEqual(self.code, 0)
        self.assertEqual(self.receipt["disposition"], "SEALED_COMPLETE")
        result = consumer.private_intake(self.artifact, self.plaintext, self.expected, subject)
        self.assertTrue(result["completeSummaryJsonObject"])
        self.assertTrue(result["completeTestCasesJsonObject"])
        self.assertEqual(result["nativeExitCode"], 65)
        self.assertEqual(result["memberCount"], 9)
        self.assertEqual(result["issueSemantics"], "UNOBSERVED")
        self.assertFalse(result["formalAcceptanceGranted"])
        self.assertNotIn(CANARY.encode(), subject.canonical(self.receipt))
        self.assertNotIn(CANARY.encode(), self.cipher)
        self.assertIn(CANARY.encode(), self.plain)
        self.assertEqual(set(p.name for p in (self.root / "public").iterdir()), subject.PUBLIC_FILES)
        with zipfile.ZipFile(io.BytesIO(self.plain)) as archive:
            for component, command_name in (("summary", "command.json"), ("tests", "tests-command.json")):
                raw = archive.read("xcresult-" + component + ".stdout")
                self.assertEqual(json.loads(raw)["component"], component)
                command = json.loads(archive.read(command_name))
                expected_command = subject.summary_command if component == "summary" else subject.tests_command
                self.assertEqual(command["argv"], expected_command(self.root / "tests.xcresult"))
                self.assertEqual(command["exitCode"], 0)
                self.assertEqual(command["capture"]["stdout"]["sha256"], subject.sha(raw))

    def test_test_case_capture_failure_retains_complete_summary(self):
        cases = [
            ("nonzero", b'{"opaque":"failed extractor"}\n', 65, "EXIT_NONZERO", "NOT_CHECKED"),
            ("invalid-json", b'{incomplete\n', 0, "PASS", "INVALID_JSON"),
        ]
        summary = b'{"opaque":"summary original"}\n'
        for index, (name, test_bytes, exit_code, result, parse) in enumerate(cases):
            with self.subTest(case=name):
                parent = self.path / str(index)
                parent.mkdir()
                repo, context, root, sources, reservation = fixture(parent)
                complete_native(repo, root)
                body = ("if sys.argv[4] == 'summary':\n"
                        " sys.stdout.buffer.write(" + repr(summary) + ")\n"
                        "else:\n"
                        " sys.stdout.buffer.write(" + repr(test_bytes) + ")\n"
                        " sys.stderr.write(" + repr(CANARY) + ")\n"
                        " raise SystemExit(" + str(exit_code) + ")")
                with fake_xcrun(parent, body):
                    code, receipt = subject.collect(repo, context, root, reservation)
                self.assertEqual(code, 70)
                self.assertEqual(receipt["disposition"], "SEALED_INCOMPLETE")
                self.assertEqual(receipt["captureResult"], "PASS")
                self.assertEqual(receipt["jsonStatus"], "JSON_OBJECT")
                self.assertEqual(receipt["tests"]["captureResult"], result)
                self.assertEqual(receipt["tests"]["jsonStatus"], parse)
                self.assertEqual(receipt["nativeExitCode"], 65)
                with zipfile.ZipFile(root / "private/ios-xcresult-summary.zip") as archive:
                    self.assertEqual(archive.read("xcresult-summary.stdout"), summary)
                    self.assertEqual(archive.read("xcresult-tests.stdout"), test_bytes)
                    self.assertEqual(archive.read("xcresult-tests.stderr"), CANARY.encode())
                cipher = (root / "public/ios-xcresult-summary.zip.p7m").read_bytes()
                original = outer_zip(receipt, cipher)
                artifact = parent / "artifact.zip"
                artifact.write_bytes(original)
                expected = {"schema": consumer.EXPECTED_SCHEMA, "context": context, "workflowId": 777,
                            "artifact": {"id": 888, "name": subject.ARTIFACT_NAME,
                                         **subject.digest_record(original), "runId": context["runId"],
                                         "attempt": context["attempt"], "sourceSha": context["sourceSha"]},
                            "sources": sources}
                intake = consumer.private_intake(
                    artifact, root / "private/ios-xcresult-summary.zip", expected, subject)
                self.assertTrue(intake["completeSummaryJsonObject"])
                self.assertFalse(intake["completeTestCasesJsonObject"])
                self.assertFalse(intake["formalAcceptanceGranted"])
                changed = copy.deepcopy(receipt)
                changed["disposition"] = "SEALED_COMPLETE"
                with self.assertRaises(ValueError):
                    subject.validate_receipt(changed)
                self.assertNotIn(CANARY.encode(), subject.canonical(receipt))
                self.assertNotIn(CANARY.encode(), cipher)

    def test_archive_retains_four_streams_at_their_exact_caps(self):
        with zipfile.ZipFile(io.BytesIO(self.plain)) as archive:
            payload = {name: archive.read(name) for name in subject.PAYLOAD}
        streams = [name for name in payload if name.endswith((".stdout", ".stderr"))]
        self.assertEqual(len(streams), 4)
        for index, name in enumerate(streams):
            payload[name] = bytes([65 + index]) * subject.STREAM_LIMIT
        complete = {name: True for name in subject.PAYLOAD}
        encoded, members = subject.make_archive(payload, complete)
        self.assertGreater(len(encoded), 4 * subject.STREAM_LIMIT)
        self.assertLessEqual(len(encoded), subject.ARCHIVE_LIMIT)
        with zipfile.ZipFile(io.BytesIO(encoded)) as archive:
            for name in streams:
                self.assertEqual(archive.read(name), payload[name])
                row = next(value for value in members if value["name"] == name)
                self.assertEqual(row["sha256"], subject.sha(payload[name]))
        payload["xcresult-tests.stdout"] += b"x"
        with self.assertRaisesRegex(ValueError, "ARCHIVE_REJECTED"):
            subject.make_archive(payload, complete)
        self.assertEqual(len(payload["xcresult-tests.stdout"]), subject.STREAM_LIMIT + 1)

    def test_authenticated_expectations_precede_private_read(self):
        cases = []
        for field, value in [("runId", 54321), ("attempt", 2), ("event", "push"),
                             ("workflowPath", ".github/workflows/other.yml")]:
            value_expected = copy.deepcopy(self.expected)
            value_expected["context"][field] = value
            if field in {"runId", "attempt"}:
                value_expected["artifact"][field] = value
            cases.append(value_expected)
        wrong_digest = copy.deepcopy(self.expected)
        wrong_digest["artifact"]["sha256"] = "0" * 64
        cases.append(wrong_digest)
        wrong_source = copy.deepcopy(self.expected)
        wrong_source["sources"]["files"][subject.SOURCE_FILES[0]]["sha256"] = "0" * 64
        cases.append(wrong_source)
        for index, expected in enumerate(cases):
            with self.subTest(case=index):
                reads = []
                original = subject.read_regular
                def observed(path, limit):
                    reads.append(Path(path))
                    return original(path, limit)
                with mock.patch.object(subject, "read_regular", side_effect=observed):
                    with self.assertRaises((ValueError, TypeError)):
                        consumer.private_intake(self.artifact, self.plaintext, expected, subject)
                self.assertNotIn(self.plaintext, reads)

    def test_consumer_import_requires_independent_source_hash(self):
        loaded = consumer.load_protocol(self.expected)
        self.assertEqual(loaded.SCHEMA, subject.SCHEMA)
        for name in (consumer.PROTOCOL_SOURCE, consumer.VERIFIER_SOURCE):
            expected = copy.deepcopy(self.expected)
            expected["sources"]["files"][name]["sha256"] = "0" * 64
            with self.assertRaises(ValueError):
                consumer.load_protocol(expected)

    def test_receipt_cannot_substitute_identity_or_old_protocol(self):
        mutations = [
            lambda r: r.update(schema="cherri-project-prerequisite-observation/3"),
            lambda r: r["context"].update(attempt=2),
            lambda r: r["context"].update(sourceSha="0" * 40),
            lambda r: r.update(recipientSha256="0" * 64),
            lambda r: r["sources"]["files"][subject.HELPER_FILES[0]].update(sha256="0" * 64),
            lambda r: r.update(formalAcceptanceGranted=True),
        ]
        for index, change in enumerate(mutations):
            with self.subTest(case=index):
                receipt = copy.deepcopy(self.receipt)
                change(receipt)
                artifact, plaintext, expected = self.candidate(receipt)
                with self.assertRaises((ValueError, TypeError)):
                    consumer.private_intake(artifact, plaintext, expected, subject)

    def test_setgid_parent_creates_exact_private_root_without_parent_change(self):
        parent = self.path / "setgid-parent"
        parent.mkdir(mode=0o700)
        os.chown(parent, -1, os.getgid())
        parent.chmod(0o2700)
        before = subject.directory_identity(parent)
        self.assertEqual(before["mode"], 0o2700)
        repo, context, root, sources, expected = fixture(parent)
        after = subject.directory_identity(root)
        self.assertEqual(after["mode"], 0o700)
        self.assertEqual(subject.directory_identity(root / "private")["mode"], 0o700)
        self.assertEqual(subject.directory_identity(parent), before)
        marker = subject.reservation(repo, context, root, expected)
        self.assertEqual(marker["rootIdentity"], after)

    def test_preexisting_exit_or_reservation_is_rejected(self):
        repo, context, root, sources, reservation = self.new_fixture()
        with self.assertRaises(ValueError):
            subject.prepare(repo, context, root, deadline=time.monotonic() + 15)
        other_context = {**context, "attempt": 2}
        (repo / "ios/xcodetest.exitcode").write_bytes(b"65\n")
        other = self.path / subject.root_name(other_context)
        with self.assertRaisesRegex(ValueError, "NATIVE_EXIT_INVALID"):
            subject.prepare(repo, other_context, other, deadline=time.monotonic() + 15)
        self.assertFalse(other.exists())

    def test_marker_hash_parent_mode_inode_and_symlink(self):
        repo, context, root, sources, expected = self.new_fixture()
        marker = root / "private/reservation.json"
        original = marker.read_bytes()
        marker.write_bytes(original + b" ")
        with self.assertRaises(ValueError):
            subject.reservation(repo, context, root, expected)
        marker.write_bytes(original)
        root.chmod(0o755)
        with self.assertRaises(ValueError):
            subject.reservation(repo, context, root, expected)
        root.chmod(0o700)
        retained = self.path / "original-root"
        root.rename(retained)
        root.mkdir(mode=0o700)
        shutil.copytree(retained / "private", root / "private")
        with self.assertRaises(ValueError):
            subject.reservation(repo, context, root, expected)
        shutil.rmtree(root)
        root.symlink_to(retained, target_is_directory=True)
        with self.assertRaises(ValueError):
            subject.reservation(repo, context, root, expected)

    def test_source_and_transitive_import_reject_changed_bytes(self):
        repo, context, root, sources, expected = self.new_fixture()
        paths = [subject.HELPER_FILES[0], subject.RECIPIENT,
                 "ios/CherriUITests/CherriEditorUITests.swift"]
        for name in paths:
            target = repo / name
            original = target.read_bytes()
            target.write_bytes(original + b"\nPRIVATE_SOURCE_MUTATION\n")
            with self.assertRaises(ValueError):
                subject.source_binding(repo, context["sourceSha"], time.monotonic() + 15)
            if name in subject.HELPER_FILES:
                with self.assertRaises(ValueError):
                    subject.load_primitives(repo, sources)
            target.write_bytes(original)

    def test_mutation_during_capture_is_receipt_only(self):
        repo, context, root, sources, expected = self.new_fixture()
        complete_native(repo, root)
        target = repo / "ios/CherriUITests/CherriEditorUITests.swift"
        body = "pathlib.Path(" + repr(str(target)) + ").write_bytes(b'PRIVATE_CHANGED')\n"
        body += "sys.stdout.write('{}\\n')"
        with fake_xcrun(self.path, body):
            code, receipt = subject.collect(repo, context, root, expected)
        self.assertEqual(code, 70)
        self.assertEqual(receipt["disposition"], "REJECTED")
        self.assertIsNone(receipt["ciphertext"])
        self.assertIsNone(receipt["plaintextArchive"])
        self.assertEqual(set(p.name for p in (root / "public").iterdir()), {"receipt.json"})
        self.assertNotIn(b"PRIVATE_CHANGED", subject.canonical(receipt))

    def test_actual_helper_exact_cap_and_detection_byte(self):
        helper = subject.load_primitives(self.repo, self.sources)
        for extra in (0, 1):
            out, err = io.BytesIO(), io.BytesIO()
            observed, detail = helper.capture(
                [sys.executable, "-c", "import os;os.write(1,b'x'*" +
                 str(subject.STREAM_LIMIT + extra) + ")"],
                3, output=out, error_output=err, hard_deadline=time.monotonic() + 3,
                stream_limit=subject.STREAM_LIMIT)
            self.assertEqual(len(out.getvalue()), subject.STREAM_LIMIT + extra)
            self.assertEqual(observed["result"], "PASS" if extra == 0 else "OUTPUT_OVERFLOW")
            self.assertEqual(detail["stdout"]["overflow"], bool(extra))

    def test_collector_overflow_never_seals_or_clips_original(self):
        repo, context, root, sources, expected = self.new_fixture()
        complete_native(repo, root)
        with fake_xcrun(self.path, "os.write(1,b'x'*" + str(subject.STREAM_LIMIT + 1) + ")"):
            code, receipt = subject.collect(repo, context, root, expected)
        self.assertEqual(code, 70)
        self.assertEqual(receipt["rejectionCode"], "CAPTURE_OVERFLOW")
        self.assertEqual((root / "private/xcresult-summary.stdout").stat().st_size,
                         subject.STREAM_LIMIT + 1)
        self.assertEqual(set(p.name for p in (root / "public").iterdir()), {"receipt.json"})

    def test_actual_timeout_nonzero_and_held_pipe_never_pass(self):
        helper = subject.load_primitives(self.repo, self.sources)
        cases = [
            ("import time;time.sleep(5)", 0.15),
            ("raise SystemExit(65)", 2),
            ("import os,time\nif os.fork()==0: time.sleep(5)\n", 0.2),
        ]
        for code, allowance in cases:
            observed, details = helper.capture(
                [sys.executable, "-c", code], allowance,
                output=io.BytesIO(), error_output=io.BytesIO(),
                hard_deadline=time.monotonic() + allowance, stream_limit=1024)
            self.assertNotEqual(observed["result"], "PASS")

    def test_encryption_failure_is_fixed_and_has_no_cipher(self):
        repo, context, root, sources, expected = self.new_fixture()
        complete_native(repo, root)
        real_load = subject.load_primitives
        def failing_load(*args):
            helper = real_load(*args)
            helper.encrypt_archive = mock.Mock(side_effect=RuntimeError(CANARY))
            return helper
        with fake_xcrun(self.path, "sys.stdout.write('{}\\n')"), \
                mock.patch.object(subject, "load_primitives", side_effect=failing_load):
            code, receipt = subject.collect(repo, context, root, expected)
        self.assertEqual(code, 70)
        self.assertEqual(receipt["rejectionCode"], "ENCRYPTION_REJECTED")
        self.assertEqual(set(p.name for p in (root / "public").iterdir()), {"receipt.json"})
        self.assertNotIn(CANARY.encode(), subject.canonical(receipt))


    def test_missing_invalid_exit_and_result_child_never_launch(self):
        cases = [
            ("missing-exit", None, "directory"),
            ("empty-exit", b"", "directory"),
            ("missing-newline", b"65", "directory"),
            ("out-of-range", b"256\n", "directory"),
            ("multiple-exits", b"65\n0\n", "directory"),
            ("missing-result", b"65\n", "missing"),
            ("symlink-result", b"65\n", "symlink"),
        ]
        for index, (name, exit_bytes, result_kind) in enumerate(cases):
            with self.subTest(case=name):
                parent = self.path / str(index)
                parent.mkdir()
                repo, context, root, sources, expected = fixture(parent)
                if result_kind == "directory":
                    (root / "tests.xcresult").mkdir(mode=0o700)
                elif result_kind == "symlink":
                    target = parent / "other-result"
                    target.mkdir()
                    (root / "tests.xcresult").symlink_to(target, target_is_directory=True)
                if exit_bytes is not None:
                    (repo / "ios/xcodetest.exitcode").write_bytes(exit_bytes)
                helper = subject.load_primitives(repo, sources)
                with mock.patch.object(subject, "load_primitives", return_value=helper), \
                        mock.patch.object(helper, "capture") as capture:
                    code, receipt = subject.collect(repo, context, root, expected)
                capture.assert_not_called()
                self.assertEqual(code, 70)
                self.assertEqual(receipt["disposition"], "REJECTED")
                self.assertIsNone(receipt["ciphertext"])
                self.assertIsNone(receipt["plaintextArchive"])
                self.assertEqual(set(p.name for p in (root / "public").iterdir()), {"receipt.json"})
                if result_kind == "directory":
                    self.assertEqual(receipt["rejectionCode"], "NATIVE_EXIT_INVALID")

    def test_exact_cap_collector_and_incomplete_private_classification(self):
        prefix, suffix = b'{"x":"', b'"}\n'
        exact_body = ("sys.stdout.buffer.write(" + repr(prefix) + " + b'x' * " +
                      str(subject.STREAM_LIMIT - len(prefix) - len(suffix)) + " + " +
                      repr(suffix) + ")")
        cases = [
            ("exact-cap", exact_body, "SEALED_COMPLETE", "JSON_OBJECT"),
            ("array", "sys.stdout.write('[]\\n')", "SEALED_INCOMPLETE", "INVALID_JSON"),
            ("malformed", "sys.stdout.write('{bad\\n')", "SEALED_INCOMPLETE", "INVALID_JSON"),
            ("nonzero", "sys.stdout.write('{}\\n')\nraise SystemExit(65)",
             "SEALED_INCOMPLETE", "NOT_CHECKED"),
        ]
        for index, (name, body, disposition, json_status) in enumerate(cases):
            with self.subTest(case=name):
                parent = self.path / str(index)
                parent.mkdir()
                repo, context, root, sources, expected_reservation = fixture(parent)
                complete_native(repo, root)
                helper = subject.load_primitives(repo, sources)
                with fake_xcrun(parent, body), \
                        mock.patch.object(subject, "load_primitives", return_value=helper), \
                        mock.patch.object(helper, "encrypt_archive", side_effect=synthetic_encrypt):
                    code, receipt = subject.collect(repo, context, root, expected_reservation)
                self.assertEqual(code, 0 if disposition == "SEALED_COMPLETE" else 70)
                self.assertEqual(receipt["disposition"], disposition)
                self.assertEqual(receipt["jsonStatus"], json_status)
                self.assertEqual(receipt["nativeExitCode"], 65)
                if name == "exact-cap":
                    self.assertEqual(receipt["streams"]["stdout"]["bytes"], subject.STREAM_LIMIT)
                cipher = (root / "public/ios-xcresult-summary.zip.p7m").read_bytes()
                raw = outer_zip(receipt, cipher)
                artifact = parent / "artifact.zip"
                artifact.write_bytes(raw)
                expected = {
                    "schema": consumer.EXPECTED_SCHEMA, "context": context, "workflowId": 777,
                    "artifact": {"id": 888, "name": subject.ARTIFACT_NAME,
                                 **subject.digest_record(raw), "runId": context["runId"],
                                 "attempt": context["attempt"], "sourceSha": context["sourceSha"]},
                    "sources": sources,
                }
                result = consumer.private_intake(
                    artifact, root / "private/ios-xcresult-summary.zip", expected, subject)
                self.assertEqual(result["completeSummaryJsonObject"], disposition == "SEALED_COMPLETE")
                self.assertFalse(result["formalAcceptanceGranted"])
                if disposition == "SEALED_INCOMPLETE":
                    changed = copy.deepcopy(receipt)
                    changed["disposition"] = "SEALED_COMPLETE"
                    with self.assertRaises(ValueError):
                        subject.validate_receipt(changed)

    def test_ciphertext_oversize_stays_private_without_public_partial(self):
        repo, context, root, sources, expected = self.new_fixture()
        complete_native(repo, root)
        helper = subject.load_primitives(repo, sources)
        def oversized(private, public, archive, archive_binding, recipient, deadline):
            encoded = b"\x30" + b"x" * subject.CIPHER_LIMIT
            (public / "project-prerequisite.zip.p7m").write_bytes(encoded)
            return subject.digest_record(encoded)
        with fake_xcrun(self.path, "sys.stdout.write('{}\\n')"), \
                mock.patch.object(subject, "load_primitives", return_value=helper), \
                mock.patch.object(helper, "encrypt_archive", side_effect=oversized):
            code, receipt = subject.collect(repo, context, root, expected)
        self.assertEqual(code, 70)
        self.assertEqual(receipt["disposition"], "REJECTED")
        self.assertIsNone(receipt["ciphertext"])
        self.assertIsNone(receipt["plaintextArchive"])
        self.assertEqual((root / "private/encryption-public/project-prerequisite.zip.p7m").stat().st_size,
                         subject.CIPHER_LIMIT + 1)
        self.assertEqual(set(p.name for p in (root / "public").iterdir()), {"receipt.json"})

    def test_unsealed_rejection_never_reads_plaintext(self):
        rejection = subject.public_receipt(
            self.context, self.sources, self.reservation,
            elapsed=10, native=65, rejection="CAPTURE_OVERFLOW")
        raw = outer_zip(rejection)
        artifact = self.path / "rejection.zip"
        artifact.write_bytes(raw)
        expected = copy.deepcopy(self.expected)
        expected["artifact"].update(subject.digest_record(raw))
        self.assertEqual(consumer.public_intake(artifact, expected, subject)["disposition"], "REJECTED")
        with self.assertRaises(ValueError):
            consumer.private_intake(artifact, self.path / "PRIVATE_MUST_NOT_READ", expected, subject)

    def test_plain_cipher_and_member_hash_rejection(self):
        for mode in ("cipher", "plain", "member"):
            with self.subTest(mode=mode):
                receipt = copy.deepcopy(self.receipt)
                if mode == "cipher":
                    receipt["ciphertext"]["sha256"] = "0" * 64
                elif mode == "plain":
                    receipt["plaintextArchive"]["sha256"] = "0" * 64
                else:
                    receipt["members"][0]["sha256"] = "0" * 64
                artifact, plaintext, expected = self.candidate(receipt)
                with self.assertRaises(ValueError):
                    consumer.private_intake(artifact, plaintext, expected, subject)

    def test_exact_zip_inventory_and_member_types(self):
        with zipfile.ZipFile(io.BytesIO(self.plain)) as archive:
            original = [(info, archive.read(info)) for info in archive.infolist()]
        for mutation in ("missing", "extra", "duplicate", "traversal", "symlink"):
            stream = io.BytesIO()
            with zipfile.ZipFile(stream, "w") as archive:
                for index, (info, raw) in enumerate(original):
                    if mutation == "missing" and index == 0:
                        continue
                    info = copy.copy(info)
                    if index == 0 and mutation == "traversal":
                        info.filename = "../identity.json"
                    if index == 0 and mutation == "symlink":
                        info.external_attr = (stat.S_IFLNK | 0o777) << 16
                    archive.writestr(info, raw)
                if mutation == "extra":
                    archive.writestr("extra", b"PRIVATE")
                if mutation == "duplicate":
                    archive.writestr(original[0][0], original[0][1])
            artifact, plaintext, expected = self.candidate(plain=stream.getvalue())
            with self.subTest(mutation=mutation), self.assertRaises((ValueError, zipfile.BadZipFile)):
                consumer.private_intake(artifact, plaintext, expected, subject)

        # Isolate the size boundary from hashes and the private compression policy.
        for compression in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED):
            for extra in (0, 1):
                with self.subTest(compression=compression, extra=extra):
                    payload = b"x" * (subject.METADATA_LIMIT + extra)
                    stream = io.BytesIO()
                    with zipfile.ZipFile(stream, "w", compression=compression) as archive:
                        archive.writestr("bounded.json", payload)
                    limits = {"bounded.json": subject.METADATA_LIMIT}
                    if extra:
                        with self.assertRaises(ValueError):
                            consumer.zip_members(stream.getvalue(), limits)
                    else:
                        self.assertEqual(consumer.zip_members(stream.getvalue(), limits),
                                         {"bounded.json": payload})

    def test_json_syntax_and_false_completeness(self):
        for raw in (b'{"a":1,"a":2}', b'{"a":NaN}', b'{"a":1e999}', b'{"a":'):
            with self.assertRaises(ValueError):
                subject.json_value(raw)
        self.assertIsInstance(subject.json_value(b"[]"), list)
        receipt = copy.deepcopy(self.receipt)
        receipt["captureResult"] = "TIMEOUT"
        with self.assertRaises(ValueError):
            subject.validate_receipt(receipt)
        receipt = copy.deepcopy(self.receipt)
        receipt["streams"]["stdout"]["complete"] = False
        with self.assertRaises(ValueError):
            subject.validate_receipt(receipt)

    def test_cli_argument_and_runtime_errors_do_not_echo_private_values(self):
        commands = [
            [sys.executable, "-I", "-B", str(HERE / "collect_ios_xcresult_summary.py"),
             "collect", "--repo", CANARY, "--private-unknown", CANARY],
            [sys.executable, "-I", "-B", str(HERE / "verify_ios_xcresult_summary.py"),
             "--expected", CANARY, "--artifact", CANARY, "--private-unknown", CANARY],
            [sys.executable, "-I", "-B", str(HERE / "verify_ios_xcresult_summary.py"),
             "--expected", str(self.path / CANARY), "--artifact", CANARY],
        ]
        for command in commands:
            result = subprocess.run(command, capture_output=True, timeout=5)
            self.assertEqual(result.returncode, 70)
            self.assertNotIn(CANARY.encode(), result.stdout + result.stderr)
            self.assertNotIn(b"Traceback", result.stderr)

    def test_original_native_exit_sequence_and_bounds_remain(self):
        workflow = (REPO / subject.WORKFLOW).read_text()
        sequence = """          status=$?
          set -e

          printf '%s\\n' "$status" > xcodetest.exitcode
          echo "xcodebuild test exit: $status (bounded diagnostics are collected in the next step)"
          exit "$status"
"""
        self.assertIn(sequence, workflow)
        self.assertIn("timeout-minutes: 75", workflow)
        self.assertIn('-resultBundlePath "$XCRESULT_ROOT/tests.xcresult"', workflow)
        self.assertIn('"-only-testing:CherriUITests/CherriEditorUITests/testBRG27EditorRealWorldWorkflowUI"', workflow)
        self.assertIn('"-only-testing:CherriUITests/CherriEditorUITests/testD03CurrentDocumentationSearchUI"', workflow)
        self.assertIn('"-only-testing:CherriUITests/CherriEditorUITests/testE01CompletionDisplayAndInsertionUI"', workflow)
        self.assertEqual(subject.BUDGETS, {"preflightMs": 15000, "summaryMs": 20000,
                                         "testsMs": 20000, "encryptionMs": 20000,
                                         "postTestMs": 80000})


class TestIOSXCResultPrepareFailureObservation(unittest.TestCase):
    """Injected rejected boundaries; no Apple, Git child, or native execution."""
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="ios-prepare-observation-")
        self.addCleanup(self.temp.cleanup)
        self.parent = Path(self.temp.name).resolve()
        self.repo = self.parent / CANARY
        self.repo.mkdir()
        self.output = self.parent / "step-output"
        self.output.write_bytes(b"")
        self.env = {
            "RUNNER_OS": "macOS", "RUNNER_TEMP": str(self.parent),
            "GITHUB_RUN_ID": "12345", "GITHUB_RUN_ATTEMPT": "1",
            "GITHUB_SHA": "a" * 40, "GITHUB_WORKFLOW_SHA": "a" * 40,
            "GITHUB_REPOSITORY": subject.REPOSITORY, "GITHUB_WORKFLOW": subject.WORKFLOW_NAME,
            "GITHUB_JOB": "ios-build", "GITHUB_EVENT_NAME": "workflow_dispatch",
            "GITHUB_REF": "refs/heads/synthetic-prepare-observation",
            "GITHUB_WORKFLOW_REF": subject.REPOSITORY + "/" + subject.WORKFLOW +
                "@refs/heads/synthetic-prepare-observation",
            "GITHUB_WORKSPACE": str(self.repo), "GITHUB_OUTPUT": str(self.output),
        }

    def invoke(self, mode="prepare", git_side_effect=None, context_valid=True):
        out, err = io.StringIO(), io.StringIO()
        environment = dict(self.env)
        if not context_valid:
            environment["GITHUB_REPOSITORY"] = CANARY
        with mock.patch.dict(os.environ, environment, clear=True), \
                mock.patch.object(sys, "platform", "darwin"), \
                mock.patch.object(sys, "argv", ["collector", mode, "--repo", str(self.repo)]), \
                mock.patch.object(subprocess, "run", side_effect=git_side_effect) as run, \
                contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            with self.assertRaises(SystemExit) as terminal:
                runpy.run_path(str(HERE / "collect_ios_xcresult_summary.py"), run_name="__main__")
        self.assertEqual(terminal.exception.code, 70)
        self.assertEqual(out.getvalue(), "")
        self.assertNotIn(CANARY, err.getvalue())
        self.assertNotIn("Traceback", err.getvalue())
        self.assertEqual(self.output.read_bytes(), b"")
        return err.getvalue(), run.call_args_list

    def observation(self, raw):
        lines = raw.splitlines()
        self.assertEqual(lines[0], "IOS_XCRESULT_SUMMARY_REJECTED")
        self.assertEqual(len(lines), 2)
        prefix = "IOS_XCRESULT_PREPARE_DIAGNOSTIC:"
        self.assertTrue(lines[1].startswith(prefix))
        self.assertLessEqual(len(lines[1].encode()), 8192 + len(prefix))
        value = json.loads(lines[1][len(prefix):])
        self.assertEqual(value["schema"], "cherri-ios-xcresult-prepare-failure/1")
        self.assertEqual(value["prepareEnvelopeMs"], 15000)
        self.assertFalse(value["formalAcceptanceGranted"])
        self.assertFalse(value["processCleanupObserved"])
        self.assertFalse(value["commandOverflow"])
        return value

    def test_prepare_context_rejection_names_stage_without_private_values(self):
        raw, calls = self.invoke(context_valid=False)
        value = self.observation(raw)
        self.assertEqual(value["lastStage"], "context")
        self.assertEqual(value["exceptionType"], "Rejected")
        self.assertEqual(value["rejectionCode"], "CONTEXT_REJECTED")
        self.assertFalse(value["envelopeStarted"])
        self.assertEqual(value["commands"], [])
        self.assertEqual(calls, [])

    def test_prepare_git_timeout_keeps_command_allowance_and_private_streams_closed(self):
        def timeout(argv, **kwargs):
            self.assertEqual(argv, ["/usr/bin/git", "--no-replace-objects", "-C", str(self.repo),
                                    "rev-parse", "--verify", "HEAD"])
            self.assertGreater(kwargs["timeout"], 0)
            self.assertLessEqual(kwargs["timeout"], 15)
            self.assertIs(kwargs["stdin"], subprocess.DEVNULL)
            raise subprocess.TimeoutExpired([CANARY], kwargs["timeout"],
                                            output=CANARY.encode(), stderr=CANARY.encode())
        raw, calls = self.invoke(git_side_effect=timeout)
        value = self.observation(raw)
        self.assertEqual(value["lastStage"], "git_head")
        self.assertEqual(value["exceptionType"], "TimeoutExpired")
        self.assertTrue(value["envelopeStarted"])
        self.assertEqual(len(calls), 1)
        self.assertEqual(len(value["commands"]), 1)
        row = value["commands"][0]
        self.assertEqual(row["operation"], "head")
        self.assertEqual(row["state"], "INTERRUPTED")
        self.assertIsNone(row["returnCode"])
        self.assertEqual(row["stdoutBytes"], len(CANARY.encode()))
        self.assertEqual(row["stderrBytes"], len(CANARY.encode()))

    def test_prepare_physical_failure_is_distinct_from_returned_git_commands(self):
        entries = b"".join(("100644 blob " + "c" * 40 + "\t" + path + "\0").encode()
                           for path in subject.SOURCE_FILES)
        replies = [b"a" * 40 + b"\n", str(self.repo).encode() + b"\n",
                   b"b" * 40 + b"\n", entries]
        def returned(argv, **kwargs):
            self.assertTrue(replies)
            return subprocess.CompletedProcess(argv, 0, replies.pop(0), b"")
        raw, calls = self.invoke(git_side_effect=returned)
        value = self.observation(raw)
        self.assertEqual(value["lastStage"], "source_file")
        self.assertEqual(value["sourceFileIndex"], 0)
        self.assertEqual(value["exceptionType"], "FileNotFoundError")
        self.assertEqual(len(calls), 4)
        self.assertEqual([r["operation"] for r in value["commands"]],
                         ["head", "toplevel", "tree", "entries"])
        self.assertTrue(all(r["state"] == "RETURNED" and r["returnCode"] == 0
                            for r in value["commands"]))

    def test_collect_rejection_keeps_original_closed_output(self):
        raw, calls = self.invoke(mode="collect", context_valid=False)
        self.assertEqual(raw, "IOS_XCRESULT_SUMMARY_REJECTED\n")
        self.assertEqual(calls, [])


class TestIOSXCResultFullSuiteGit(unittest.TestCase):
    """Real Git/source controls with an explicit synthetic runner/tool boundary."""
    SELECTORS = ("DOCUMENTATION_COMPONENT_ONLY", "STARTUP_OBSERVATION_ONLY",
                 "WORKSPACE_PRESENTATION_ONLY", "JOINED_EDITOR_COMPONENT_ONLY",
                 "RP39_DIAGNOSTIC_ONLY")
    FLAGS = ("--owned-git-diagnostic", "--verified-homebrew-git")

    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="ios-full-git-control-")
        self.addCleanup(self.temporary.cleanup)
        self.parent = Path(self.temporary.name).resolve()
        self.repo = self.parent / "empty-repo"
        self.repo.mkdir()
        self.output = self.parent / "step-output"
        self.output.write_bytes(b"")

    def environment(self, repo, source="a" * 40, event="workflow_dispatch"):
        return {
            **{key: "false" for key in self.SELECTORS},
            "FULL_SUITE_VERIFIED_GIT": "true", "RUNNER_OS": "macOS", "RUNNER_ARCH": "ARM64",
            "RUNNER_TEMP": str(self.parent), "PATH": "/usr/bin:/bin",
            "GITHUB_RUN_ID": "12346", "GITHUB_RUN_ATTEMPT": "1",
            "GITHUB_SHA": source, "GITHUB_WORKFLOW_SHA": source,
            "GITHUB_REPOSITORY": subject.REPOSITORY, "GITHUB_WORKFLOW": subject.WORKFLOW_NAME,
            "GITHUB_JOB": "ios-build", "GITHUB_EVENT_NAME": event,
            "GITHUB_REF": "refs/heads/synthetic-full-git",
            "GITHUB_WORKFLOW_REF": subject.REPOSITORY + "/" + subject.WORKFLOW +
                "@refs/heads/synthetic-full-git",
            "GITHUB_WORKSPACE": str(repo), "GITHUB_OUTPUT": str(self.output),
        }

    def assert_closed_reads(self, owner, count, executable, source, environment):
        self.assertIn(count, (5, 15))
        env = {key: environment[key] for key in
               ("PATH", "HOME", "LANG", "LC_ALL", "TMPDIR", "DEVELOPER_DIR")
               if key in environment}
        env.update(GIT_NO_REPLACE_OBJECTS="1", GIT_OPTIONAL_LOCKS="0",
                   GIT_TERMINAL_PROMPT="0")
        selects_developer = (sys.platform == "darwin" and
                             str(executable) == "/usr/bin/git" and
                             not env.get("DEVELOPER_DIR"))
        prelude = ["selected_developer_directory"] if selects_developer else []
        self.assertEqual([row["operation"] for row in owner.records],
                         prelude + ["git"] * count)
        if selects_developer:
            self.assertEqual(owner.records[0]["argv"],
                             ["/usr/bin/xcode-select", "--print-path"])
            output = owner.output / "command-01/stdout.original"
            self.assertGreater(output.stat().st_size, 0)
            self.assertLessEqual(output.stat().st_size, 4097)
            selected = output.read_bytes().decode("utf-8").removesuffix("\n")
            self.assertGreater(len(selected.encode("utf-8")), 0)
            self.assertLessEqual(len(selected.encode("utf-8")), 4096)
            self.assertFalse(any(ord(char) < 32 or ord(char) == 127 for char in selected))
            self.assertTrue(Path(selected).is_absolute() and Path(selected).is_dir())
            self.assertEqual(owner.selected_developer_directory, selected)
            env["DEVELOPER_DIR"] = selected
        else:
            self.assertIsNone(owner.selected_developer_directory)
        sequence = [
            ["rev-parse", "--verify", "HEAD"],
            ["rev-parse", "--show-toplevel"],
            ["rev-parse", "HEAD^{tree}"],
            ["ls-tree", "-r", "-z", source, "--", *subject.SOURCE_FILES,
             subject.ABSENT_SOURCE],
            ["status", "--porcelain", "--untracked-files=no", "--",
             *subject.SOURCE_FILES, subject.ABSENT_SOURCE],
        ]
        prefix = ["/usr/bin/env", "-i",
                  *[key + "=" + value for key, value in sorted(env.items())],
                  str(executable), "--no-replace-objects", "-C", str(owner.repo)]
        self.assertEqual([row["argv"] for row in owner.records[len(prelude):]],
                         [prefix + args for args in sequence * (count // 5)])
        for row in owner.records:
            self.assertEqual(row["observed"]["result"], "PASS")
            self.assertIs(row["capture"]["cleanupParentReaped"], True)
            self.assertEqual(row["capture"]["groupAfterCleanup"]["state"], "ABSENT")

    def test_real_full_prepare_and_collect_keep_original_source_and_summary_contract(self):
        # Use the unchanged identity verifier on real local system Git.
        # Darwin may add its owned developer-directory selection before Git.
        # Only runner admission and the installed-tool selection are injected;
        # all source reads, byte/metadata checks, reservation, capture and seal run.
        identity_module = load("source_git_identity")
        for event in ("push", "workflow_dispatch"):
            with self.subTest(event=event):
                parent = self.parent / event
                parent.mkdir()
                repo, context, _, sources, _ = fixture(parent)
                context = dict(context, runId=12346, event=event)
                env = self.environment(repo, context["sourceSha"], event)
                env["RUNNER_TEMP"] = str(parent)
                root = parent / subject.root_name(context)
                selected = []

                def select_real_git(_repo, deadline):
                    self.assertEqual(_repo, repo)
                    identity = identity_module.VerifiedGit(Path("/usr/bin/git"), deadline)
                    identity.emit("admitted")
                    selected.append(identity)
                    return identity

                self.output.write_bytes(b"")
                with mock.patch.dict(os.environ, env, clear=True), \
                        mock.patch.object(subject, "ci_context", return_value=context), \
                        mock.patch.object(subject, "select_verified_git", side_effect=select_real_git), \
                        mock.patch.object(subject, "_owned_git", None), \
                        mock.patch.object(subject, "_git_identity", None), \
                        mock.patch.object(subject, "_first_interruption", None), \
                        contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(io.StringIO()):
                    self.assertEqual(subject.main(["prepare", "--repo", str(repo), *self.FLAGS]), 0)
                    self.assert_closed_reads(subject._owned_git, 5, selected[-1].path,
                                             context["sourceSha"], env)
                    marker_raw = (root / "private/reservation.json").read_bytes()
                    marker = json.loads(marker_raw)
                    self.assertEqual(marker["context"], context)
                    self.assertEqual(marker["sources"], sources)
                    reservation = subject.sha(marker_raw)
                    self.assertEqual(self.output.read_text(),
                                     "xcresult_reservation_sha256=" + reservation + "\n")
                    complete_native(repo, root)  # Explicit synthetic exit65; no XCTest.
                    with fake_xcrun(parent, "sys.stdout.write('{}\\n')"):
                        self.assertEqual(subject.main(["collect", "--repo", str(repo),
                            "--reservation-sha", reservation, *self.FLAGS]), 0)
                        self.assert_closed_reads(subject._owned_git, 15, selected[-1].path,
                                                 context["sourceSha"], dict(os.environ))
                    self.assertEqual(len(selected), 2)
                    self.assertEqual(selected[0].metadata, selected[1].metadata)
                    self.assertEqual(selected[0].sha256, selected[1].sha256)
                receipt = json.loads((root / "public/receipt.json").read_bytes())
                self.assertEqual(receipt["disposition"], "SEALED_COMPLETE")
                self.assertEqual(receipt["context"], context)
                self.assertEqual(receipt["sources"], sources)
                self.assertEqual(receipt["nativeExitCode"], 65)
                self.assertIs(receipt["formalAcceptanceGranted"], False)
                with zipfile.ZipFile(root / "private/ios-xcresult-summary.zip") as archive:
                    self.assertEqual(set(archive.namelist()), set(subject.MEMBERS))

    def test_closed_read_oracle_requires_exact_git_sequence_and_owned_prelude(self):
        source = "a" * 40
        sequence = [
            ["rev-parse", "--verify", "HEAD"],
            ["rev-parse", "--show-toplevel"],
            ["rev-parse", "HEAD^{tree}"],
            ["ls-tree", "-r", "-z", source, "--", *subject.SOURCE_FILES,
             subject.ABSENT_SOURCE],
            ["status", "--porcelain", "--untracked-files=no", "--",
             *subject.SOURCE_FILES, subject.ABSENT_SOURCE],
        ]

        def record(operation, argv):
            return {"operation": operation, "argv": argv,
                    "observed": {"result": "PASS"},
                    "capture": {"cleanupParentReaped": True,
                                "groupAfterCleanup": {"state": "ABSENT"}}}

        def observed(label, platform, executable, count=5, developer=None):
            environment = self.environment(self.repo, source)
            if developer is not None:
                environment["DEVELOPER_DIR"] = developer
            output = self.parent / ("records-" + label)
            output.mkdir()
            env = {"PATH": "/usr/bin:/bin", "GIT_NO_REPLACE_OBJECTS": "1",
                   "GIT_OPTIONAL_LOCKS": "0", "GIT_TERMINAL_PROMPT": "0"}
            rows, selected = [], None
            if developer is not None:
                env["DEVELOPER_DIR"] = developer
            if platform == "darwin" and executable == "/usr/bin/git" and not developer:
                selected = str(self.parent)
                env["DEVELOPER_DIR"] = selected
                (output / "command-01").mkdir()
                (output / "command-01/stdout.original").write_bytes((selected + "\n").encode())
                rows.append(record("selected_developer_directory",
                                   ["/usr/bin/xcode-select", "--print-path"]))
            prefix = ["/usr/bin/env", "-i",
                      *[key + "=" + value for key, value in sorted(env.items())],
                      executable, "--no-replace-objects", "-C", str(self.repo)]
            rows.extend(record("git", prefix + args) for args in sequence * (count // 5))
            return types.SimpleNamespace(repo=self.repo, output=output, records=rows,
                                         selected_developer_directory=selected), environment

        cases = [
            ("linux_prepare", "linux", "/usr/bin/git", 5, None),
            ("linux_collect", "linux", "/usr/bin/git", 15, None),
            ("darwin_prepare", "darwin", "/usr/bin/git", 5, None),
            ("darwin_collect", "darwin", "/usr/bin/git", 15, None),
            ("darwin_existing_developer", "darwin", "/usr/bin/git", 5, str(self.parent)),
            ("darwin_verified_homebrew", "darwin", "/opt/homebrew/Cellar/git/fixture/bin/git", 5, None),
        ]
        for label, platform, executable, count, developer in cases:
            owner, environment = observed(label, platform, executable, count, developer)
            with self.subTest(valid=label), mock.patch.object(sys, "platform", platform):
                self.assert_closed_reads(owner, count, executable, source, environment)

        faults = (
            "missing_prelude", "duplicate_prelude", "wrong_prelude_command",
            "wrong_prelude_value", "missing_git", "duplicate_git", "reordered_git",
            "wrong_git_source", "wrong_git_environment", "prelude_not_reaped",
            "git_not_reaped", "prelude_group_live", "git_group_live",
            "prelude_failed", "git_failed", "unexpected_prelude_context",
        )
        for fault in faults:
            owner, environment = observed(fault, "darwin", "/usr/bin/git")
            platform = "darwin"
            if fault == "missing_prelude":
                del owner.records[0]
            elif fault == "duplicate_prelude":
                owner.records.insert(0, copy.deepcopy(owner.records[0]))
            elif fault == "wrong_prelude_command":
                owner.records[0]["argv"] = ["/usr/bin/xcode-select", "--version"]
            elif fault == "wrong_prelude_value":
                owner.selected_developer_directory = str(self.repo)
            elif fault == "missing_git":
                owner.records.pop()
            elif fault == "duplicate_git":
                owner.records.append(copy.deepcopy(owner.records[-1]))
            elif fault == "reordered_git":
                owner.records[1], owner.records[2] = owner.records[2], owner.records[1]
            elif fault == "wrong_git_source":
                argv = owner.records[4]["argv"]
                argv[argv.index(source)] = "b" * 40
            elif fault == "wrong_git_environment":
                argv = owner.records[1]["argv"]
                position = next(i for i, value in enumerate(argv)
                                if value.startswith("DEVELOPER_DIR="))
                argv[position] = "DEVELOPER_DIR=" + str(self.repo)
            elif fault in ("prelude_not_reaped", "git_not_reaped"):
                owner.records[0 if fault.startswith("prelude") else 1]["capture"][
                    "cleanupParentReaped"] = False
            elif fault in ("prelude_group_live", "git_group_live"):
                owner.records[0 if fault.startswith("prelude") else 1]["capture"][
                    "groupAfterCleanup"]["state"] = "LIVE"
            elif fault in ("prelude_failed", "git_failed"):
                owner.records[0 if fault.startswith("prelude") else 1]["observed"][
                    "result"] = "FAIL"
            else:
                self.assertEqual(fault, "unexpected_prelude_context")
                platform = "linux"
            with self.subTest(fault=fault), mock.patch.object(sys, "platform", platform):
                with self.assertRaises(AssertionError):
                    self.assert_closed_reads(owner, 5, "/usr/bin/git", source, environment)

    def test_full_route_rejects_conflicts_missing_values_flags_and_context_before_git(self):
        cases = []
        for selector in self.SELECTORS:
            for value in ("true", "", "True", "1", None):
                cases.append((selector + ":" + str(value), {selector: value}, self.FLAGS, "darwin"))
        for flags in ((), self.FLAGS[:1], self.FLAGS[1:]):
            cases.append(("missing-flag:" + repr(flags), {}, flags, "darwin"))
        for key, value in (
                ("FULL_SUITE_VERIFIED_GIT", "invalid"), ("RUNNER_ARCH", "X64"),
                ("RUNNER_ARCH", "arm64"), ("RUNNER_ARCH", None), ("RUNNER_OS", "Linux"),
                ("GITHUB_EVENT_NAME", "pull_request"), ("GITHUB_EVENT_NAME", "schedule")):
            cases.append((key + ":" + str(value), {key: value}, self.FLAGS, "darwin"))
        cases.append(("actual-non-darwin-context", {}, self.FLAGS, "linux"))
        for phase in ("prepare", "collect"):
            for name, changed, flags, platform in cases:
                with self.subTest(phase=phase, fault=name):
                    env = self.environment(self.repo)
                    for key, value in changed.items():
                        if value is None:
                            env.pop(key, None)
                        else:
                            env[key] = value
                    with mock.patch.dict(os.environ, env, clear=True), \
                            mock.patch.object(sys, "platform", platform), \
                            mock.patch.object(subject, "select_verified_git") as select, \
                            mock.patch.object(subject, "OwnedGitReads") as owned, \
                            mock.patch.object(subject, "prepare") as prepare, \
                            mock.patch.object(subject, "collect") as collect, \
                            mock.patch.object(subprocess, "Popen") as child, \
                            mock.patch.object(subprocess, "run") as run:
                        with self.assertRaisesRegex(subject.Rejected, "CONTEXT_REJECTED"):
                            subject.main([phase, "--repo", str(self.repo), *flags])
                        for boundary in (select, owned, prepare, collect, child, run):
                            boundary.assert_not_called()
                    self.assertEqual(self.output.read_bytes(), b"")
                    self.assertEqual(list(self.repo.iterdir()), [])

    def test_full_route_cannot_bypass_original_installed_git_identity_failure(self):
        for phase in ("prepare", "collect"):
            with self.subTest(phase=phase), \
                    mock.patch.dict(os.environ, self.environment(self.repo), clear=True), \
                    mock.patch.object(sys, "platform", "darwin"), \
                    mock.patch.object(subject, "select_verified_git",
                                      side_effect=ValueError("SOURCE_GIT_CHANGED")) as select, \
                    mock.patch.object(subject, "OwnedGitReads") as owned, \
                    mock.patch.object(subject, "prepare") as prepare, \
                    mock.patch.object(subject, "collect") as collect, \
                    mock.patch.object(subprocess, "Popen") as child:
                with self.assertRaisesRegex(ValueError, "SOURCE_GIT_CHANGED"):
                    subject.main([phase, "--repo", str(self.repo), *self.FLAGS])
                select.assert_called_once()
                for boundary in (owned, prepare, collect, child):
                    boundary.assert_not_called()
        self.assertEqual(self.output.read_bytes(), b"")

    def test_original_rp39_and_unselected_routes_remain_separate(self):
        cases = [
            ("push", "false", (), False, False),
            ("workflow_dispatch", "false", (), False, False),
            ("workflow_dispatch", "true", self.FLAGS[:1], False, True),
            ("workflow_dispatch", "true", self.FLAGS, True, True),
        ]
        for event, rp39, flags, verifies, owns in cases:
            for phase in ("prepare", "collect"):
                with self.subTest(event=event, rp39=rp39, flags=flags, phase=phase):
                    env = self.environment(self.repo, event=event)
                    env.pop("FULL_SUITE_VERIFIED_GIT")
                    env["RP39_DIAGNOSTIC_ONLY"] = rp39
                    with mock.patch.dict(os.environ, env, clear=True), \
                            mock.patch.object(sys, "platform", "darwin"), \
                            mock.patch.object(subject, "select_verified_git") as select, \
                            mock.patch.object(subject, "OwnedGitReads") as owned, \
                            mock.patch.object(subject, "prepare", return_value="b" * 64) as prepare, \
                            mock.patch.object(subject, "collect", return_value=(0, {"disposition": "SEALED_COMPLETE"})) as collect, \
                            mock.patch.object(subject, "publish_step_output"), \
                            mock.patch.object(subject, "_owned_git", None), \
                            mock.patch.object(subject, "_git_identity", None), \
                            contextlib.redirect_stdout(io.StringIO()):
                        self.assertEqual(subject.main([phase, "--repo", str(self.repo), *flags]), 0)
                        self.assertEqual(select.call_count, int(verifies))
                        self.assertEqual(owned.call_count, int(owns))
                        self.assertEqual(prepare.call_count, int(phase == "prepare"))
                        self.assertEqual(collect.call_count, int(phase == "collect"))
        # An explicit false route does not make either historical flag valid
        # for an ordinary full run, or turn RP39 into an authorized push mode.
        for event, rp39, flags in (
                ("push", "false", self.FLAGS),
                ("workflow_dispatch", "false", self.FLAGS),
                ("push", "true", self.FLAGS[:1]),
                ("workflow_dispatch", "true", self.FLAGS[1:])):
            with self.subTest(event=event, rp39=rp39, flags=flags):
                env = self.environment(self.repo, event=event)
                env.update(FULL_SUITE_VERIFIED_GIT="false", RP39_DIAGNOSTIC_ONLY=rp39)
                with mock.patch.dict(os.environ, env, clear=True), \
                        mock.patch.object(sys, "platform", "darwin"), \
                        mock.patch.object(subject, "select_verified_git") as select, \
                        mock.patch.object(subject, "OwnedGitReads") as owned:
                    with self.assertRaisesRegex(subject.Rejected, "CONTEXT_REJECTED"):
                        subject.main(["prepare", "--repo", str(self.repo), *flags])
                    select.assert_not_called()
                    owned.assert_not_called()


if __name__ == "__main__":
    unittest.main()
