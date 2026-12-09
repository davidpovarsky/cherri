"""Synthetic causal controls. These fixtures are never original R22 evidence."""
import contextlib
import copy
import datetime
import io
import json
from pathlib import Path
import stat
import tempfile
import unittest
import zipfile

import verify_r22_private_originals as verifier


def digest_record(raw):
    return {"bytes": len(raw), "sha256": verifier.sha(raw)}


def synthetic_packet():
    context = {"sourceCommitSha": "f" * 40, "runId": "12345", "runAttempt": 1}
    tree = "e" * 40
    cwd = "/synthetic/source"
    source_files = {"synthetic.go": {"blob": "d" * 40, "mode": "100644", "bytes": 7,
                                   "sha256": verifier.sha(b"source\n")}}
    listing = ("100644 blob " + "d" * 40 + "\tsynthetic.go\0").encode()
    source = {"head": context["sourceCommitSha"], "tree": tree, "trackedPhysicalInputs": source_files,
              "trackedStatus": "", "untrackedNativeProductsExcluded": True}
    args = ["tools/p10r3/observe_r22_native_gate.py", "--repo", cwd,
            "--private", "/synthetic/private", "--public", "/synthetic/public"]
    owner = {"pid": 100, "actualProcessArgv": ["python3", "-B", *args],
             "effectivePythonArgv": args, "cwd": cwd, "startedMonotonic": 10.0,
             "wholeDeadlineMonotonic": 3910.0, "wholeSeconds": 3900, "nativeSeconds": 3600,
             "newBoundedOwner": True, "historicalNativeTimeoutClaimed": False}
    raw = {"context.original.json": verifier.canonical(context),
           "owner-process.original.json": verifier.canonical(owner),
           "source.before.original.json": verifier.canonical(source),
           "source.after.original.json": verifier.canonical(source)}

    def process(label, argv, stdout, stderr, pid):
        capture = {"startedAt": "2026-12-07T00:00:00Z", "finishedAt": "2026-12-07T00:00:01Z",
                   "stdin": "DEVNULL", "pid": pid, "returnCodeObserved": 0,
                   "cleanupGroupSignalSent": False, "cleanupParentReaped": True,
                   "groupPresentAfterCleanup": False,
                   "groupBeforeCleanup": {"state": "ABSENT", "present": False},
                   "groupAfterCleanup": {"state": "ABSENT", "present": False},
                   "cleanupGroupSignal": {"state": "ABSENT", "signalSent": False}}
        for stream, value in (("stdout", stdout), ("stderr", stderr)):
            capture[stream] = {**digest_record(value), "eof": True, "overflow": False}
            raw[label + "." + stream + ".original"] = value
        row = {"argv": argv, "result": "PASS", "exitCode": 0, "elapsedMs": 1000,
               "capture": capture}
        raw[label + ".process.original.json"] = verifier.canonical(row)
        return row

    for phase_index, phase in enumerate(("before", "after")):
        for index, (operation, command) in enumerate(verifier.GIT_PHASES.items()):
            content = {"head": (context["sourceCommitSha"] + "\n").encode(),
                       "tree": (tree + "\n").encode(), "status": b"", "files": listing}[operation]
            process(phase + "-" + operation, ["git", "--no-replace-objects", "-C", cwd, *command],
                    content, b"", 200 + phase_index * 4 + index)
    children = []
    for index, (label, command, allowance, stdout) in enumerate((
            ("01-platform", verifier.SIMCTL, 15, b"synthetic iOS 27 runtime\n"),
            ("02-native-poc", verifier.NATIVE, 3600, b"synthetic private stream\n" + verifier.TERMINAL))):
        row = process(label, command, stdout, b"", 300 + index)
        row.update(label=label, spawned=True, pid=300 + index)
        raw[label + ".process.original.json"] = verifier.canonical(row)
        intent = {"argv": command, "cwd": cwd, "stdin": "DEVNULL", "allowanceSeconds": allowance,
                  "startedMonotonic": 12.0 + index,
                  "originalOptions": {"cwd": cwd, "capture_output": True, "text": True,
                                      "encoding": "utf-8", "errors": "replace"}}
        raw[label + ".intent.original.json"] = verifier.canonical(intent)
        started = copy.deepcopy(row["capture"])
        del started["finishedAt"]
        started["returnCodeObserved"] = None
        for stream in ("stdout", "stderr"):
            started[stream] = {**digest_record(b""), "eof": False, "overflow": False}
        raw[label + ".started.original.json"] = verifier.canonical(started)
        raw[label + ".finished.original.json"] = verifier.canonical(row["capture"])
        children.append(row)
    gate = {"id": "R22", "name": "synthetic parser control", "status": "PASS", "exitCode": 0,
            "tier": "PRODUCTION_PATH", "blockerClass": None, "physicalDeviceBlockerClass": "BLOCKED_DEVICE",
            "command": "bash scripts/ios27_runtime_poc.sh", "sourceFile": "scripts/ios27_runtime_poc.sh",
            "durationSeconds": 2.0, "outputSha256": verifier.sha(raw["02-native-poc.stdout.original"])}
    raw["gate-result.original.json"] = verifier.canonical(gate)
    observation = {"schema": verifier.SCHEMA, **context, "status": "PASS", "gateInvocations": 1,
                   "nativeScriptInvocations": 1, "wholeSeconds": 3900, "nativeSeconds": 3600,
                   "originalNativeContractChanged": False, "otherGatesAccepted": False,
                   "final179Acceptance": False, "errors": [], "sourceUnchanged": True,
                   "elapsedSeconds": 120.0, "originalGateStatus": "PASS"}
    raw["observation-result.original.json"] = verifier.canonical(observation)
    projection = b"R22_NATIVE_PROCESS_ORIGINAL=" + verifier.canonical({"argv": verifier.NATIVE,
        "pid": children[1]["pid"], "processSHA256": verifier.sha(raw["02-native-poc.process.original.json"]),
        "stdoutSHA256": verifier.sha(raw["02-native-poc.stdout.original"]),
        "stderrSHA256": verifier.sha(raw["02-native-poc.stderr.original"])}) + verifier.TERMINAL
    raw["native-public-projection.original"] = projection
    summary = {"schema": verifier.SCHEMA, **context, "status": "PASS", "gateInvocations": 1,
               "nativeScriptInvocations": 1, "originalGateStatus": "PASS", "sourceUnchanged": True,
               "privateOriginalsEncrypted": True, "gateResultSHA256": verifier.sha(verifier.canonical(gate)),
               "elapsedSeconds": 121.0, "otherGatesAccepted": False, "final179Acceptance": False,
               "errorCategories": []}
    expected = {**context, "summary": None, "archive": None, "ciphertext": None,
                "source": {"tree": tree, "files": 1, "physicalBytes": 7,
                           "trackedPhysicalInputsSHA256": verifier.sha(verifier.canonical(source_files)),
                           "listing": digest_record(listing)}, "projection": digest_record(projection),
                "producerFiles": [{"path": "synthetic.go", "bytes": 7,
                                   "sha256": verifier.sha(b"source\n")}]}
    return raw, summary, expected


def pack(raw, summary, expected, *, manifest_change=None, extra_entries=()):
    context = {k: expected[k] for k in ("sourceCommitSha", "runId", "runAttempt")}
    manifest = {"schema": verifier.SCHEMA, **context, "members": [
        {"name": name, **digest_record(content)} for name, content in sorted(raw.items())]}
    if manifest_change:
        manifest_change(manifest)
    buffer = io.BytesIO()
    with zipfile.ZipFile(buffer, "w", zipfile.ZIP_DEFLATED) as archive:
        for name, content in sorted(raw.items()):
            archive.writestr(name, content)
        archive.writestr("manifest.original.json", verifier.canonical(manifest))
        for name, content in extra_entries:
            archive.writestr(name, content)
    plain = buffer.getvalue()
    cipher = b"\x30synthetic ciphertext, never original evidence"
    expected = copy.deepcopy(expected)
    expected["archive"], expected["ciphertext"] = digest_record(plain), digest_record(cipher)
    summary = copy.deepcopy(summary)
    summary["encryption"] = {"archive": expected["archive"], "ciphertext": expected["ciphertext"], "members": 43}
    summary_raw = verifier.canonical(summary)
    expected["summary"] = digest_record(summary_raw)
    return plain, summary_raw, cipher, expected


def alter_json(raw, name, change):
    value = verifier.parse(raw[name])
    change(value)
    raw[name] = verifier.canonical(value)


class R22PrivateOriginalControls(unittest.TestCase):
    def test_actual_workflow_relative_arguments_use_original_cwd(self):
        raw, summary, expected = synthetic_packet()
        def relative_workflow_args(owner):
            owner["effectivePythonArgv"][2] = "."
            owner["effectivePythonArgv"][6] = "r22-public"
            owner["actualProcessArgv"] = ["python3", "-B", *owner["effectivePythonArgv"]]
        alter_json(raw, "owner-process.original.json", relative_workflow_args)
        result = verifier.verify_packet(*pack(raw, summary, expected))
        self.assertTrue(result["localVerificationPassed"])
        self.assertEqual(result["originalMembersVerified"], 43)
        self.assertFalse(result["nativeProcessInvoked"])
        self.assertFalse(result["final179Acceptance"])

    def test_relative_paths_cannot_retarget_owner_or_alias_private_root(self):
        for argument, value, code in (
                (2, "other-repository", "OWNER_COMMAND_ROUTE"),
                (2, "..", "OWNER_COMMAND_ROUTE"),
                (4, "private", "OWNER_ROOT_SEPARATION"),
                (6, "../private", "OWNER_ROOT_SEPARATION"),
                (6, "/synthetic/source/../private", "OWNER_ROOT_SEPARATION"),
                (6, "/synthetic/private", "OWNER_ROOT_SEPARATION")):
            with self.subTest(argument=argument, value=value):
                raw, summary, expected = synthetic_packet()
                def retarget(owner):
                    owner["effectivePythonArgv"][argument] = value
                    owner["actualProcessArgv"] = ["python3", "-B", *owner["effectivePythonArgv"]]
                alter_json(raw, "owner-process.original.json", retarget)
                with self.assertRaisesRegex(verifier.Rejected, code):
                    verifier.verify_packet(*pack(raw, summary, expected))

    def test_complete_synthetic_packet_proves_only_parser_scope(self):
        raw, summary, expected = synthetic_packet()
        result = verifier.verify_packet(*pack(raw, summary, expected))
        self.assertTrue(result["localVerificationPassed"])
        self.assertEqual(result["originalMembersVerified"], 43)
        self.assertEqual(result["originalProcessStreamsVerified"], 20)
        self.assertEqual(result["sourceFilesVerified"], 1)
        for key in ("decryptionPerformed", "plaintextOrKeyTransferred", "nativeProcessInvoked",
                    "physicalDeviceAcceptanceClaimed", "otherGatesAccepted", "final179Acceptance"):
            self.assertIs(result[key], False)
        self.assertNotIn("synthetic private stream", json.dumps(result))
        self.assertNotIn("/synthetic/", json.dumps(result))

    def test_rebound_outer_hashes_cannot_hide_semantic_corruption(self):
        faults = {
            "manifest_context": lambda r, s: alter_json(r, "context.original.json", lambda v: v.update(runId="12346")),
            "wrong_source_head": lambda r, s: alter_json(r, "source.before.original.json", lambda v: v.update(head="a" * 40)),
            "physical_source_changed": lambda r, s: alter_json(r, "source.before.original.json",
                lambda v: v["trackedPhysicalInputs"]["synthetic.go"].update(sha256="b" * 64)),
            "owner_not_bounded": lambda r, s: alter_json(r, "owner-process.original.json", lambda v: v.update(wholeSeconds=4000)),
            "owner_original_command_changed": lambda r, s: alter_json(r, "owner-process.original.json",
                lambda v: v["effectivePythonArgv"].__setitem__(0, "replacement.py")),
            "owner_roots_alias": lambda r, s: alter_json(r, "owner-process.original.json",
                lambda v: (v["effectivePythonArgv"].__setitem__(6, "/synthetic/private"),
                           v["actualProcessArgv"].__setitem__(-1, "/synthetic/private"))),
            "failed_child": lambda r, s: alter_json(r, "02-native-poc.process.original.json", lambda v: v.update(exitCode=1)),
            "arbitrary_child": lambda r, s: alter_json(r, "02-native-poc.process.original.json", lambda v: v.update(argv=["bash", "replacement.sh"])),
            "unspawned_child": lambda r, s: alter_json(r, "02-native-poc.process.original.json", lambda v: v.update(spawned=False)),
            "substituted_pid": lambda r, s: alter_json(r, "02-native-poc.process.original.json", lambda v: v.update(pid=999)),
            "elapsed_budget": lambda r, s: alter_json(r, "02-native-poc.process.original.json", lambda v: v.update(elapsedMs=3600001)),
            "held_process_group": lambda r, s: alter_json(r, "02-native-poc.process.original.json",
                lambda v: v["capture"]["groupAfterCleanup"].update(state="PRESENT", present=True)),
            "unreaped_parent": lambda r, s: alter_json(r, "02-native-poc.process.original.json",
                lambda v: v["capture"].update(cleanupParentReaped=False)),
            "incomplete_stream": lambda r, s: alter_json(r, "02-native-poc.process.original.json",
                lambda v: v["capture"]["stdout"].update(eof=False)),
            "overflow_stream": lambda r, s: alter_json(r, "02-native-poc.process.original.json",
                lambda v: v["capture"]["stdout"].update(overflow=True)),
            "raw_stream_substitution": lambda r, s: r.__setitem__("02-native-poc.stdout.original", b"substitution\n" + verifier.TERMINAL),
            "source_command_substitution": lambda r, s: alter_json(r, "before-head.process.original.json",
                lambda v: v["argv"].__setitem__(-1, "different-branch")),
            "wrong_git_result": lambda r, s: r.__setitem__("before-head.stdout.original", b"a" * 40 + b"\n"),
            "wrong_source_listing": lambda r, s: r.__setitem__("after-files.stdout.original", b"unbound source tree"),
            "child_intent_retarget": lambda r, s: alter_json(r, "02-native-poc.intent.original.json",
                lambda v: v.update(argv=["bash", "replacement.sh"])),
            "child_reserve_exhausted": lambda r, s: alter_json(r, "02-native-poc.intent.original.json", lambda v: v.update(startedMonotonic=300.0)),
            "start_journal_pid": lambda r, s: alter_json(r, "02-native-poc.started.original.json", lambda v: v.update(pid=999)),
            "finish_journal_substitution": lambda r, s: alter_json(r, "02-native-poc.finished.original.json", lambda v: v.update(returnCodeObserved=1)),
            "invented_gate_pass": lambda r, s: alter_json(r, "gate-result.original.json", lambda v: v.update(outputSha256="0" * 64)),
            "physical_device_claim": lambda r, s: alter_json(r, "gate-result.original.json", lambda v: v.update(physicalDeviceBlockerClass=None)),
            "extra_native_invocation": lambda r, s: alter_json(r, "observation-result.original.json", lambda v: v.update(nativeScriptInvocations=2)),
            "full179_claim": lambda r, s: alter_json(r, "observation-result.original.json", lambda v: v.update(final179Acceptance=True)),
            "public_projection_substitution": lambda r, s: r.__setitem__("native-public-projection.original", b"invented pass"),
            "summary_source_relabel": lambda r, s: s.update(sourceCommitSha="a" * 40),
            "summary_schema_substitute": lambda r, s: s.update(schema="other/1"),
            "summary_error": lambda r, s: s.update(errorCategories=["failed"]),
            "summary_more_gates": lambda r, s: s.update(otherGatesAccepted=True),
        }
        for name, change in faults.items():
            with self.subTest(fault=name):
                raw, summary, expected = synthetic_packet()
                change(raw, summary)
                if name == "physical_source_changed":
                    raw["source.after.original.json"] = raw["source.before.original.json"]
                # Every private member and outer archive/summary hash is rebound.
                # Semantic source/process contracts must independently reject it.
                with self.assertRaises(verifier.Rejected):
                    verifier.verify_packet(*pack(raw, summary, expected))

    def test_forged_stream_hashes_do_not_hide_duplicate_or_stderr_terminal(self):
        for fault in ("duplicate", "stderr", "missing"):
            with self.subTest(fault=fault):
                raw, summary, expected = synthetic_packet()
                stdout = raw["02-native-poc.stdout.original"]
                if fault == "duplicate":
                    stdout += verifier.TERMINAL
                elif fault == "missing":
                    stdout = b"synthetic without the native terminal\n"
                stderr = verifier.TERMINAL if fault == "stderr" else b""
                raw["02-native-poc.stdout.original"] = stdout
                raw["02-native-poc.stderr.original"] = stderr
                row = verifier.parse(raw["02-native-poc.process.original.json"])
                for stream, value in (("stdout", stdout), ("stderr", stderr)):
                    row["capture"][stream].update(digest_record(value))
                raw["02-native-poc.process.original.json"] = verifier.canonical(row)
                raw["02-native-poc.finished.original.json"] = verifier.canonical(row["capture"])
                with self.assertRaisesRegex(verifier.Rejected, "ORIGINAL_NATIVE_TERMINAL"):
                    verifier.verify_packet(*pack(raw, summary, expected))

    def test_manifest_and_zip_substitutions_are_rejected_after_digest_rebinding(self):
        for fault in ("missing", "foreign", "traversal", "manifest_source", "manifest_digest", "manifest_order", "symlink"):
            with self.subTest(fault=fault):
                raw, summary, expected = synthetic_packet()
                options = {}
                if fault == "missing":
                    raw.pop("context.original.json")
                elif fault in ("foreign", "traversal"):
                    options["extra_entries"] = [("extra.txt" if fault == "foreign" else "../escape", b"x")]
                elif fault == "manifest_source":
                    options["manifest_change"] = lambda value: value.update(sourceCommitSha="b" * 40)
                elif fault == "manifest_digest":
                    options["manifest_change"] = lambda value: value["members"][0].update(sha256="0" * 64)
                elif fault == "manifest_order":
                    options["manifest_change"] = lambda value: value["members"].reverse()
                packet = pack(raw, summary, expected, **options)
                if fault == "symlink":
                    plain, summary_raw, cipher, rebound = packet
                    output = io.BytesIO()
                    with zipfile.ZipFile(io.BytesIO(plain)) as before, zipfile.ZipFile(output, "w", zipfile.ZIP_DEFLATED) as after:
                        for entry in before.infolist():
                            if entry.filename == "context.original.json":
                                entry.create_system = 3
                                entry.external_attr = (stat.S_IFLNK | 0o777) << 16
                            after.writestr(entry, before.read(entry))
                    plain = output.getvalue()
                    rebound["archive"] = digest_record(plain)
                    value = verifier.parse(summary_raw)
                    value["encryption"]["archive"] = rebound["archive"]
                    summary_raw = verifier.canonical(value)
                    rebound["summary"] = digest_record(summary_raw)
                    packet = plain, summary_raw, cipher, rebound
                with self.assertRaises(verifier.Rejected):
                    verifier.verify_packet(*packet)

    def test_duplicate_json_nonfinite_and_invalid_utf8_are_not_normalized(self):
        for content, code in ((b'{"a":1,"a":2}', verifier.Rejected),
                              (b'{"a":NaN}', verifier.Rejected),
                              (b'{"a":"\xff"}', UnicodeDecodeError)):
            with self.subTest(content=repr(content)):
                with self.assertRaises(code):
                    verifier.parse(content)

    def test_protocol_pin_rejects_synthetic_context_before_private_input_access(self):
        with tempfile.TemporaryDirectory() as directory:
            protocol = Path(directory) / "protocol.json"
            protocol.write_bytes(b'{"untrusted":"synthetic"}\n')
            private = Path(directory) / "sensitive-owner-name-must-not-leak.zip"
            with self.assertRaisesRegex(verifier.Rejected, "APPROVED_PROTOCOL_BINDING"):
                verifier.verify(private, private, private, protocol)
            output = io.StringIO()
            with contextlib.redirect_stdout(output):
                code = verifier.main([str(private), str(private), str(private), str(protocol)])
            self.assertEqual(code, 1)
            self.assertNotIn("sensitive-owner-name", output.getvalue())
            self.assertNotIn(str(directory), output.getvalue())
            self.assertFalse(json.loads(output.getvalue())["localVerificationPassed"])

    def test_bounded_reader_refuses_symlinks_and_large_inputs(self):
        with tempfile.TemporaryDirectory() as directory:
            source = Path(directory) / "source"
            source.write_bytes(b"12345")
            self.assertEqual(verifier.read_bounded(source, 5), b"12345")
            with self.assertRaisesRegex(verifier.Rejected, "INPUT_FILE_BOUND"):
                verifier.read_bounded(source, 4)
            link = Path(directory) / "link"
            link.symlink_to(source)
            with self.assertRaisesRegex(verifier.Rejected, "INPUT_FILE_BOUND"):
                verifier.read_bounded(link, 5)


if __name__ == "__main__":
    unittest.main()
