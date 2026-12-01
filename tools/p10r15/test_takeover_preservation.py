#!/usr/bin/env python3
"""Real temporary Git transactions exercise the operational takeover boundary."""
import copy
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("takeover", HERE / "takeover_preservation.py")
takeover = importlib.util.module_from_spec(spec)
spec.loader.exec_module(takeover)

class TakeoverPreservationTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="cherri-takeover-control-")
        self.addCleanup(self.temp.cleanup)
        self.base = Path(self.temp.name).resolve()
        self.repositories = []
        for role, repository in takeover.ROLES.items():
            root = self.base / role
            root.mkdir()
            self.git(root, "init", "-b", "main")
            self.git(root, "remote", "add", "origin", "https://github.com/" + repository + ".git")
            (root / "seed.txt").write_bytes(b"original\n")
            (root / "delete.txt").write_bytes(b"delete-original\n")
            (root / "old-name.txt").write_bytes(b"rename-original\n")
            if role == "compiler":
                source = root / takeover.SOURCE
                source.parent.mkdir(parents=True)
                source.write_bytes((HERE / "takeover_preservation.py").read_bytes())
            self.git(root, "add", ".")
            self.git(root, "commit", "-m", "fixture baseline")
            head = self.git(root, "rev-parse", "HEAD").decode().strip()
            self.git(root, "branch", "unrelated-agent", head)
            # A real index/worktree split, staged rename, deletion and Unicode
            # binary untracked file must survive the actual production helper.
            (root / "seed.txt").write_bytes(b"index-version\n")
            self.git(root, "add", "seed.txt")
            (root / "seed.txt").write_bytes("working-א😀\x00version\n".encode())
            self.git(root, "mv", "old-name.txt", "new-name.txt")
            self.git(root, "rm", "delete.txt")
            (root / "private draft.txt").write_bytes(b"unpublished\x00binary\n")
            self.repositories.append({"role": role, "repository": repository, "root": str(root),
                                      "head": head, "branch": "refs/heads/main",
                                      "recoveryRef": "refs/heads/agent/cherri-takeover-control"})
        self.implementation = self.repositories[0]["head"]
        self.spec_path = self.base / "spec.json"
        self.spec_value = {"schema": takeover.SPEC_SCHEMA, "implementationSHA": self.implementation,
                           "repositories": self.repositories}
        self.spec_path.write_bytes(takeover.canonical(self.spec_value))
        self.spec_sha = takeover.digest(self.spec_path.read_bytes())
        self.output = self.base / "originals"
        self.expected = self.base / "expected.json"

    def git(self, root, *args):
        result = subprocess.run(takeover.git_command(root, list(args)), capture_output=True, timeout=15)
        self.assertEqual(result.returncode, 0, result.stderr.decode(errors="replace"))
        return result.stdout

    def produce(self):
        result = takeover.produce(self.spec_path, self.spec_sha, self.output)
        self.assertEqual(result["status"], "PASSED")
        return result

    def selected(self, suffix=""):
        target = self.base / ("expected" + suffix + ".json")
        takeover.selection(self.output, target)
        return target, takeover.digest(target.read_bytes())

    def verify(self, target=None):
        if target is None:
            target = self.expected
        return takeover.verify(target, takeover.digest(target.read_bytes()), self.implementation)

    def rewrite_receipt(self, edit, suffix):
        path = self.output / "takeover.original.json"
        report = takeover.read_json(path)
        edit(report)
        path.write_bytes(takeover.canonical(report))
        return self.selected(suffix)[0]

    def assert_no_recovery_refs(self):
        for repo in self.repositories:
            refs = takeover.ref_rows(self.git(repo["root"], "for-each-ref", "--format=%(objectname) %(refname)"))
            self.assertNotIn(repo["recoveryRef"], refs)
            self.assertEqual(refs["refs/heads/main"], repo["head"])
            self.assertEqual(refs["refs/heads/unrelated-agent"], repo["head"])

    def test_actual_dirty_dual_repository_transaction(self):
        receipt = self.produce()
        self.selected()
        result = self.verify()
        self.assertEqual(result["commands"], 58)
        self.assertEqual(result["repositories"], 2)
        self.assertGreaterEqual(result["unpublishedBackups"], 6)
        self.assertFalse(result["closureComplete"])
        for row, repo in zip(receipt["repositories"], self.repositories):
            self.assertEqual(row["before"]["statusSHA256"], row["after"]["statusSHA256"])
            self.assertEqual(row["before"]["workDiffSHA256"], row["after"]["workDiffSHA256"])
            self.assertEqual(row["before"]["indexDiffSHA256"], row["after"]["indexDiffSHA256"])
            self.assertEqual(row["after"]["refs"]["refs/heads/unrelated-agent"], repo["head"])
            self.assertEqual(set(row["backups"]), {"seed.txt", "new-name.txt", "private draft.txt"})
            self.assertEqual(row["before"]["files"]["delete.txt"], {"missing": True})
            self.assertEqual(row["before"]["files"]["old-name.txt"], {"missing": True})
            for name, backup in row["backups"].items():
                self.assertEqual((self.output / backup["file"]).read_bytes(), (Path(repo["root"]) / name).read_bytes())

    def test_existing_destination_rejected_before_either_write(self):
        repo = self.repositories[1]
        self.git(repo["root"], "update-ref", repo["recoveryRef"], repo["head"])
        with self.assertRaisesRegex(takeover.Rejected, "RECOVERY_REF_ALREADY_EXISTS"):
            self.produce()
        first = self.repositories[0]
        refs = takeover.ref_rows(self.git(first["root"], "for-each-ref", "--format=%(objectname) %(refname)"))
        self.assertNotIn(first["recoveryRef"], refs)
        self.assertEqual(refs["refs/heads/main"], first["head"])

    def test_stale_source_rejected_before_ref_write(self):
        repo = self.repositories[0]
        self.git(repo["root"], "commit", "-m", "later staged work")
        with self.assertRaisesRegex(takeover.Rejected, "SOURCE_IDENTITY"):
            self.produce()
        for item in self.repositories:
            refs = takeover.ref_rows(self.git(item["root"], "for-each-ref", "--format=%(objectname) %(refname)"))
            self.assertNotIn(item["recoveryRef"], refs)

    def test_source_overlap_rejected_before_output(self):
        target = Path(self.repositories[0]["root"]) / "generated-evidence"
        with self.assertRaisesRegex(takeover.Rejected, "OUTPUT_OVERLAP"):
            takeover.produce(self.spec_path, self.spec_sha, target)
        self.assertFalse(target.exists())
        self.assert_no_recovery_refs()

    def test_symlink_unpublished_file_rejected_before_ref_write(self):
        (Path(self.repositories[0]["root"]) / "redirect").symlink_to(self.spec_path)
        with self.assertRaisesRegex(takeover.Rejected, "NONREGULAR_OR_REDIRECTED_FILE"):
            self.produce()
        self.assert_no_recovery_refs()

    def test_omitted_backup_rejected_even_with_reselected_hashes(self):
        self.produce()
        target = self.rewrite_receipt(lambda r: r["repositories"][0]["backups"].pop("seed.txt"), "-missing")
        with self.assertRaisesRegex(takeover.Rejected, "MISSING_OR_EXTRA_UNPUBLISHED_BACKUP"):
            self.verify(target)

    def test_corrupted_backup_rejected_even_with_reselected_hashes(self):
        report = self.produce()
        backup = report["repositories"][0]["backups"]["seed.txt"]
        (self.output / backup["file"]).write_bytes(b"wrong-original")
        self.selected()
        with self.assertRaisesRegex(takeover.Rejected, "BACKUP_IDENTITY"):
            self.verify()

    def test_source_change_after_takeover_rejected(self):
        self.produce()
        self.selected()
        (Path(self.repositories[0]["root"]) / "seed.txt").write_bytes(b"lost-user-work")
        with self.assertRaisesRegex(takeover.Rejected, "CURRENT_SOURCE_OR_REFS_CHANGED"):
            self.verify()

    def test_unrelated_branch_movement_rejected(self):
        self.produce()
        self.selected()
        repo = self.repositories[1]
        self.git(repo["root"], "update-ref", "-d", "refs/heads/unrelated-agent", repo["head"])
        with self.assertRaisesRegex(takeover.Rejected, "CURRENT_SOURCE_OR_REFS_CHANGED"):
            self.verify()

    def test_wrong_protected_snapshot_rejected(self):
        self.produce()
        target = self.rewrite_receipt(lambda r: r["repositories"][0]["before"]["refs"].pop("refs/heads/unrelated-agent"), "-snapshot")
        with self.assertRaisesRegex(takeover.Rejected, "PROTECTED_SOURCE_OR_REFS"):
            self.verify(target)

    def test_non_create_only_ref_command_rejected(self):
        self.produce()
        def edit(report):
            command = next(c for c in report["commands"] if c["id"] == "compiler-create-ref")
            command["command"] = command["command"][:-1]
            (self.output / "commands/compiler-create-ref.process.json").write_bytes(takeover.canonical(command))
        target = self.rewrite_receipt(edit, "-unsafe")
        with self.assertRaisesRegex(takeover.Rejected, "EXACT_ORIGINAL_COMMAND"):
            self.verify(target)

    def test_changed_read_command_rejected(self):
        self.produce()
        def edit(report):
            command = report["commands"][0]
            command["command"][-1] = "refs/heads/unrelated-agent"
            (self.output / ("commands/" + command["id"] + ".process.json")).write_bytes(takeover.canonical(command))
        target = self.rewrite_receipt(edit, "-query")
        with self.assertRaisesRegex(takeover.Rejected, "EXACT_ORIGINAL_COMMAND"):
            self.verify(target)

    def test_missing_command_rejected(self):
        self.produce()
        target = self.rewrite_receipt(lambda r: r["commands"].pop(), "-command")
        with self.assertRaisesRegex(takeover.Rejected, "COMPLETE_EXECUTION_INVENTORY"):
            self.verify(target)

    def test_boolean_exit_status_rejected(self):
        self.produce()
        def edit(report):
            command = report["commands"][0]
            command["exitCode"] = False
            (self.output / ("commands/" + command["id"] + ".process.json")).write_bytes(takeover.canonical(command))
        target = self.rewrite_receipt(edit, "-boolean")
        with self.assertRaisesRegex(takeover.Rejected, "COMMAND_OUTCOME"):
            self.verify(target)

    def test_original_hash_tampering_rejected(self):
        self.produce()
        self.selected()
        with (self.output / "commands/compiler-before-head.stdout").open("ab") as stream:
            stream.write(b"tampered")
        with self.assertRaisesRegex(takeover.Rejected, "ORIGINAL_CHANGED"):
            self.verify()

    def test_fixture_cannot_be_retagged_as_production_candidate(self):
        self.produce()
        self.selected()
        with self.assertRaisesRegex(takeover.Rejected, "EXPECTED_CONTEXT_SCOPE"):
            takeover.verify(self.expected, takeover.digest(self.expected.read_bytes()), "f" * 40)

    def test_duplicate_json_and_unpinned_context_rejected(self):
        duplicate = self.base / "duplicate.json"
        duplicate.write_text('{"schema":1,"schema":2}')
        with self.assertRaisesRegex(takeover.Rejected, "DUPLICATE_JSON_KEY"):
            takeover.read_json(duplicate)
        with self.assertRaisesRegex(takeover.Rejected, "EXPECTED_CONTEXT_HASH"):
            takeover.verify(duplicate, "0" * 64, self.implementation)


    def test_ambient_git_redirection_cannot_escape_selected_repositories(self):
        poison = self.base / "poison-index"
        poison.write_bytes(b"unrelated index must survive")
        env = {"GIT_DIR": str(Path(self.repositories[1]["root"]) / ".git"),
               "GIT_WORK_TREE": self.repositories[1]["root"],
               "GIT_INDEX_FILE": str(poison), "GIT_NAMESPACE": "wrong-namespace",
               "GIT_OBJECT_DIRECTORY": str(self.base / "missing-objects"),
               "GIT_ALTERNATE_OBJECT_DIRECTORIES": str(self.base / "missing-alternate"),
               "GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "core.worktree",
               "GIT_CONFIG_VALUE_0": self.repositories[1]["root"]}
        with mock.patch.dict(os.environ, env):
            self.produce()
            self.selected()
            result = self.verify()
        self.assertEqual(result["status"], "PASSED")
        self.assertEqual(poison.read_bytes(), b"unrelated index must survive")
        for repo in self.repositories:
            refs = takeover.ref_rows(self.git(repo["root"], "for-each-ref", "--format=%(objectname) %(refname)"))
            self.assertEqual(refs[repo["recoveryRef"]], repo["head"])
            self.assertEqual(refs["refs/heads/main"], repo["head"])

    def test_hidden_index_flags_rejected_before_any_ref_write(self):
        root = self.repositories[0]["root"]
        for flag in ("--assume-unchanged", "--skip-worktree"):
            with self.subTest(flag=flag):
                self.git(root, "update-index", flag, "seed.txt")
                with self.assertRaisesRegex(takeover.Rejected, "HIDDEN_OR_UNMERGED_INDEX_ENTRY"):
                    takeover.produce(self.spec_path, self.spec_sha, self.base / ("flag-" + flag[2:]))
                self.git(root, "update-index", "--no-assume-unchanged", "--no-skip-worktree", "seed.txt")
                self.assert_no_recovery_refs()

    def test_object_history_redirections_rejected_before_any_ref_write(self):
        root = Path(self.repositories[0]["root"])
        for name in ("objects/info/alternates", "info/grafts"):
            with self.subTest(name=name):
                p = root / ".git" / name
                p.write_bytes(b"")
                with self.assertRaisesRegex(takeover.Rejected, "REDIRECTED_OBJECT_HISTORY"):
                    takeover.produce(self.spec_path, self.spec_sha, self.base / ("history-" + p.name))
                p.unlink()
                self.assert_no_recovery_refs()

    def test_replacement_refs_rejected_before_any_recovery_write(self):
        repo = self.repositories[0]
        self.git(repo["root"], "update-ref", "refs/replace/" + repo["head"], repo["head"])
        with self.assertRaisesRegex(takeover.Rejected, "REPLACEMENT_REFS"):
            self.produce()
        self.git(repo["root"], "update-ref", "-d", "refs/replace/" + repo["head"])
        self.assert_no_recovery_refs()

    def test_retagged_scope_rejected_even_with_reselected_pins(self):
        self.produce()
        target = self.rewrite_receipt(lambda r: r.update(scope="All acceptance passed"), "-scope")
        with self.assertRaisesRegex(takeover.Rejected, "PRODUCER_SCOPE"):
            self.verify(target)



class SourceStreamCapacityTests(unittest.TestCase):
    """Bounded file/snapshot controls; no production repositories or acceptance."""

    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="cherri-source-capacity-control-")
        self.addCleanup(self.temp.cleanup)
        self.base = Path(self.temp.name).resolve()

    def file(self, name="source.bin", data=b"source"):
        path = self.base / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)
        return path

    def sparse(self, size, name="large.bin"):
        path = self.base / name
        with path.open("wb") as stream:
            stream.truncate(size)
        return path

    def streamed(self, path, reader=None, remaining=None):
        requests = []
        with path.open("rb") as raw:
            class View:
                def __enter__(self):
                    return self
                def __exit__(self, *args):
                    return False
                def fileno(self):
                    return raw.fileno()
                def read(self, size):
                    requests.append(size)
                    return raw.read(size) if reader is None else reader(raw, size, len(requests))
            with mock.patch.object(Path, "open", return_value=View()):
                result = takeover.source_file(
                    path, takeover.MAX_SOURCE_TOTAL if remaining is None else remaining)
        return result, requests

    def snapshot_fixture(self, files, *, untracked=(), changed=(), name="repo"):
        root = self.base / name
        root.mkdir()
        (root / ".git").mkdir()
        for relative, data in files.items():
            if data is not None:
                path = root / relative
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(data)
        tracked = sorted(set(files) - set(untracked))
        changed = sorted(set(changed) | {key for key, value in files.items() if value is None})
        repo = {"role": "compiler", "repository": takeover.ROLES["compiler"],
                "root": str(root), "head": "a" * 40, "branch": "refs/heads/main"}
        def names(items):
            return b"".join(item.encode() + b"\0" for item in items)
        values = {
            "identity": ("\n".join((str(root), str(root / ".git"), str(root / ".git"))) + "\n").encode(),
            "head": (repo["head"] + "\n").encode(), "tree": ("b" * 40 + "\n").encode(),
            "branch": (repo["branch"] + "\n").encode(),
            "origin": ("https://github.com/" + repo["repository"] + ".git\n").encode(),
            "refs": (repo["head"] + " " + repo["branch"] + "\n").encode(),
            "status": b"", "tracked": names(tracked), "untracked": names(sorted(untracked)),
            "workdiff": b"", "indexdiff": b"", "changed-work": names(changed), "changed-index": b"",
            "index-flags": b"".join(b"H " + item.encode() + b"\0" for item in tracked),
        }
        calls = []
        def capture(role, phase, query, actual_root, args):
            self.assertEqual((role, actual_root, args),
                             (repo["role"], root, takeover.READ_QUERIES[query]))
            calls.append((phase, query))
            return values[query]
        return repo, capture, calls

    def test_source_limits_do_not_change_original_artifact_or_backup_limits(self):
        self.assertEqual(takeover.MAX_FILE, 16 * 1024 * 1024)
        self.assertEqual(takeover.MAX_BACKUPS, 64 * 1024 * 1024)
        self.assertEqual(takeover.MAX_BACKUPS + 16 * 1024 * 1024, 80 * 1024 * 1024)
        self.assertEqual(takeover.MAX_SOURCE_FILE, 32 * 1024 * 1024)
        self.assertEqual(takeover.MAX_SOURCE_TOTAL, 512 * 1024 * 1024)
        self.assertEqual(takeover.SOURCE_CHUNK, 1024 * 1024)
        path = self.sparse(takeover.MAX_FILE)
        self.assertEqual(len(takeover.read_regular(path)), takeover.MAX_FILE)
        with path.open("ab") as stream:
            stream.write(b"x")
        with self.assertRaisesRegex(takeover.Rejected, "FILE_SIZE_LIMIT"):
            takeover.read_regular(path)
        self.assertEqual(takeover.source_file(path, takeover.MAX_SOURCE_TOTAL)["bytes"],
                         takeover.MAX_FILE + 1)

    def test_stream_preserves_digest_size_mode_and_bounded_reads(self):
        raw = b"\x00PUBLIC_SOURCE\xff" * 170003
        path = self.file(data=raw)
        path.chmod(0o640)
        result, requests = self.streamed(path)
        self.assertEqual(result, {"sha256": takeover.digest(raw), "bytes": len(raw), "mode": 0o640})
        self.assertGreater(len(requests), 2)
        self.assertTrue(all(0 < size <= takeover.SOURCE_CHUNK for size in requests))
        self.assertEqual(requests[-1], 1)

    def test_short_reads_are_completed_without_changing_the_digest(self):
        raw = b"PUBLIC_SHORT_READ" * 10007
        path = self.file(data=raw)
        result, requests = self.streamed(path, lambda stream, size, index: stream.read(min(size, 7919)))
        self.assertEqual(result["sha256"], takeover.digest(raw))
        self.assertEqual(result["bytes"], len(raw))
        self.assertGreater(len(requests), 20)

    def test_premature_eof_is_rejected(self):
        path = self.file(data=b"PUBLIC_TRUNCATION" * 100)
        def reader(stream, size, index):
            return stream.read(7) if index == 1 else b""
        with self.assertRaisesRegex(takeover.Rejected, "FILE_CHANGED"):
            self.streamed(path, reader)

    def test_growth_is_rejected_without_unbounded_read(self):
        path = self.file(data=b"x" * (takeover.SOURCE_CHUNK + 5))
        requests = []
        def reader(stream, size, index):
            requests.append(size)
            data = stream.read(size)
            if index == 1:
                fd = os.open(path, os.O_WRONLY | os.O_APPEND)
                try:
                    os.write(fd, b"GROWTH")
                finally:
                    os.close(fd)
            return data
        with self.assertRaisesRegex(takeover.Rejected, "FILE_CHANGED"):
            self.streamed(path, reader)
        self.assertTrue(all(0 < size <= takeover.SOURCE_CHUNK for size in requests))
        self.assertLessEqual(sum(requests), takeover.SOURCE_CHUNK + 7)

    def test_shrink_during_read_is_rejected(self):
        path = self.file(data=b"x" * (takeover.SOURCE_CHUNK + 17))
        def reader(stream, size, index):
            data = stream.read(size)
            if index == 1:
                os.truncate(path, 0)
            return data
        with self.assertRaisesRegex(takeover.Rejected, "FILE_CHANGED"):
            self.streamed(path, reader)

    def test_same_size_mutation_and_mtime_change_are_rejected(self):
        path = self.file(data=b"PUBLIC_ORIGINAL")
        original = path.stat()
        def reader(stream, size, index):
            data = stream.read(size)
            if index == 1:
                fd = os.open(path, os.O_WRONLY)
                try:
                    os.write(fd, b"CHANGED")
                finally:
                    os.close(fd)
                os.utime(path, ns=(original.st_atime_ns, original.st_mtime_ns + 1))
            return data
        with self.assertRaisesRegex(takeover.Rejected, "FILE_CHANGED"):
            self.streamed(path, reader)

    def test_opened_file_identity_mismatch_is_rejected(self):
        path = self.file()
        other = self.file("other.bin").stat()
        with mock.patch.object(takeover.os, "fstat", return_value=other):
            with self.assertRaisesRegex(takeover.Rejected, "FILE_IDENTITY_CHANGED"):
                takeover.source_file(path, takeover.MAX_SOURCE_TOTAL)

    def test_descriptor_identity_change_after_read_is_rejected(self):
        path = self.file()
        original, changed = path.stat(), self.file("other.bin").stat()
        with mock.patch.object(takeover.os, "fstat", side_effect=[original, changed]):
            with self.assertRaisesRegex(takeover.Rejected, "FILE_CHANGED"):
                takeover.source_file(path, takeover.MAX_SOURCE_TOTAL)

    def test_path_replacement_after_open_is_rejected(self):
        path = self.file(data=b"PUBLIC_SAME_BYTES")
        replacement = self.file("replacement.bin", b"PUBLIC_SAME_BYTES")
        def reader(stream, size, index):
            data = stream.read(size)
            if index == 1:
                os.replace(replacement, path)
            return data
        with self.assertRaisesRegex(takeover.Rejected, "FILE_CHANGED"):
            self.streamed(path, reader)

    def test_mode_change_during_read_is_rejected(self):
        path = self.file()
        path.chmod(0o600)
        def reader(stream, size, index):
            data = stream.read(size)
            if index == 1:
                path.chmod(0o640)
            return data
        with self.assertRaisesRegex(takeover.Rejected, "FILE_CHANGED"):
            self.streamed(path, reader)

    def test_symlink_and_nonregular_source_are_rejected_before_open(self):
        target = self.file()
        redirect = self.base / "redirect"
        redirect.symlink_to(target)
        directory = self.base / "directory"
        directory.mkdir()
        for path in (redirect, directory):
            with self.subTest(path=path.name), mock.patch.object(Path, "open") as opened:
                with self.assertRaisesRegex(takeover.Rejected, "NONREGULAR_OR_REDIRECTED_FILE"):
                    takeover.source_file(path, takeover.MAX_SOURCE_TOTAL)
                opened.assert_not_called()

    def test_source_file_limit_is_inclusive_and_oversize_rejects_before_open(self):
        path = self.sparse(takeover.MAX_SOURCE_FILE)
        self.assertEqual(takeover.source_file(path, takeover.MAX_SOURCE_TOTAL)["bytes"],
                         takeover.MAX_SOURCE_FILE)
        with path.open("ab") as stream:
            stream.write(b"x")
        with mock.patch.object(Path, "open") as opened:
            with self.assertRaisesRegex(takeover.Rejected, "SOURCE_FILE_SIZE_LIMIT"):
                takeover.source_file(path, takeover.MAX_SOURCE_TOTAL)
            opened.assert_not_called()

    def test_remaining_snapshot_budget_is_inclusive_and_checked_before_open(self):
        path = self.file(data=b"1234567")
        self.assertEqual(takeover.source_file(path, 7)["bytes"], 7)
        for remaining in (6, -1, True, 7.0, takeover.MAX_SOURCE_TOTAL + 1):
            with self.subTest(remaining=remaining), mock.patch.object(Path, "open") as opened:
                with self.assertRaisesRegex(takeover.Rejected, "SOURCE_TOTAL_LIMIT"):
                    takeover.source_file(path, remaining)
                opened.assert_not_called()

    def test_empty_source_preserves_schema_without_consuming_budget(self):
        path = self.file(data=b"")
        row = takeover.source_file(path, 0)
        self.assertEqual(set(row), {"sha256", "bytes", "mode"})
        self.assertEqual((row["sha256"], row["bytes"]), (takeover.digest(b""), 0))

    def test_snapshot_cumulative_boundary_keeps_all_files_and_missing_rows(self):
        repo, capture, calls = self.snapshot_fixture({"a": b"12", "b": b"345", "deleted": None})
        with mock.patch.object(takeover, "MAX_SOURCE_TOTAL", 5):
            row = takeover.snapshot(repo, "before", capture)
        self.assertEqual(set(row["files"]), {"a", "b", "deleted"})
        self.assertEqual(row["files"]["deleted"], {"missing": True})
        self.assertEqual(sum(value.get("bytes", 0) for value in row["files"].values()), 5)
        self.assertEqual(len(calls), 14)

    def test_snapshot_budget_is_shared_across_tracked_untracked_and_changed_files(self):
        repo, capture, _ = self.snapshot_fixture(
            {"a": b"123", "b": b"45", "c": b"6"}, untracked=("b",), changed=("c",))
        with mock.patch.object(takeover, "MAX_SOURCE_TOTAL", 5):
            with self.assertRaisesRegex(takeover.Rejected, "SOURCE_TOTAL_LIMIT"):
                takeover.snapshot(repo, "before", capture)

    def test_snapshot_budget_is_fresh_per_repository_and_phase(self):
        first, first_capture, _ = self.snapshot_fixture({"a": b"12345"}, name="first")
        second, second_capture, _ = self.snapshot_fixture({"b": b"12345"}, name="second")
        with mock.patch.object(takeover, "MAX_SOURCE_TOTAL", 5):
            for repo, capture, phase in ((first, first_capture, "before"),
                                         (first, first_capture, "after"),
                                         (second, second_capture, "before")):
                self.assertEqual(sum(row["bytes"] for row in
                                     takeover.snapshot(repo, phase, capture)["files"].values()), 5)

    def test_snapshot_parent_symlink_is_still_rejected(self):
        repo, capture, _ = self.snapshot_fixture({"redirect/file": None})
        root = Path(repo["root"])
        outside = self.base / "outside"
        outside.mkdir()
        (outside / "file").write_bytes(b"PUBLIC_REDIRECT")
        (root / "redirect").symlink_to(outside, target_is_directory=True)
        with self.assertRaisesRegex(takeover.Rejected, "REDIRECTED_PATH"):
            takeover.snapshot(repo, "before", capture)

    def test_selected_original_total_limit_remains_eighty_mib(self):
        names = ["spec.original.json", "takeover.original.json"] + ["original-" + str(i) for i in range(4)]
        files = {name: {"path": str(self.base / name), "bytes": takeover.MAX_FILE,
                        "sha256": "a" * 64} for name in names}
        expected = self.base / "expected.json"
        expected.write_bytes(takeover.canonical({"schema": takeover.EXPECTED_SCHEMA,
                                               "implementationSHA": "b" * 40, "files": files}))
        by_path = {row["path"]: {"bytes": row["bytes"], "sha256": row["sha256"]}
                   for row in files.values()}
        # Synthetic pins reach the unchanged aggregate guard without manufacturing
        # or claiming a set of actual 96 MiB evidence originals.
        with mock.patch.object(takeover, "pin", side_effect=lambda path: by_path[str(path)]):
            with self.assertRaisesRegex(takeover.Rejected, "ORIGINAL_TOTAL_LIMIT"):
                takeover.verify(expected, takeover.digest(expected.read_bytes()), "b" * 40)


class TakeoverSourceCapacityTests(unittest.TestCase):
    """Actual transactions are restricted to the original disposable Git fixtures."""

    git = TakeoverPreservationTests.git
    produce = TakeoverPreservationTests.produce
    selected = TakeoverPreservationTests.selected
    verify = TakeoverPreservationTests.verify

    def setUp(self):
        TakeoverPreservationTests.setUp(self)
        self.protected_refs = self.ref_maps()

    def ref_maps(self):
        return [takeover.ref_rows(self.git(repo["root"], "for-each-ref",
                                          "--format=%(objectname) %(refname)"))
                for repo in self.repositories]

    def assert_no_production_changes(self):
        self.assertEqual(self.ref_maps(), self.protected_refs)
        receipt = takeover.read_json(self.output / "takeover.original.json")
        self.assertEqual(receipt["status"], "FAILED")
        self.assertFalse(any(row["id"].endswith("-create-ref") for row in receipt["commands"]))

    def large_tracked(self):
        repo = self.repositories[0]
        path = Path(repo["root"]) / "large-tracked.bin"
        with path.open("wb") as stream:
            # The exact largest tracked G source size; bytes are public fixture zeros.
            stream.truncate(18489083)
        path.chmod(0o640)
        self.git(repo["root"], "add", "large-tracked.bin")
        self.git(repo["root"], "commit", "-m", "large source fixture", "--only", "--", "large-tracked.bin")
        repo["head"] = self.git(repo["root"], "rev-parse", "HEAD").decode().strip()
        self.implementation = repo["head"]
        self.spec_value["implementationSHA"] = self.implementation
        self.spec_path.write_bytes(takeover.canonical(self.spec_value))
        self.spec_sha = takeover.digest(self.spec_path.read_bytes())
        self.protected_refs = self.ref_maps()
        return path

    def test_current_large_tracked_source_survives_complete_dual_repo_verification(self):
        path = self.large_tracked()
        expected_hash = takeover.digest(path.read_bytes())
        receipt = self.produce()
        self.selected()
        verified = self.verify()
        self.assertEqual((verified["repositories"], verified["commands"]), (2, 58))
        self.assertFalse(verified["closureComplete"])
        row = receipt["repositories"][0]
        self.assertEqual(row["before"]["files"]["large-tracked.bin"],
                         {"sha256": expected_hash, "bytes": 18489083, "mode": 0o640})
        self.assertEqual(row["after"]["files"]["large-tracked.bin"],
                         row["before"]["files"]["large-tracked.bin"])
        self.assertNotIn("large-tracked.bin", row["backups"])
        for repo, before, after in zip(self.repositories, self.protected_refs, self.ref_maps()):
            expected = dict(before, **{repo["recoveryRef"]: repo["head"]})
            self.assertEqual(after, expected)

    def test_large_tracked_source_mutation_after_preservation_is_rejected(self):
        path = self.large_tracked()
        self.produce()
        self.selected()
        with path.open("r+b") as stream:
            stream.seek(17000000)
            stream.write(b"CHANGED")
        with self.assertRaisesRegex(takeover.Rejected, "CURRENT_SOURCE_OR_REFS_CHANGED"):
            self.verify()

    def test_unsupported_large_untracked_backup_fails_before_either_ref_write(self):
        path = Path(self.repositories[1]["root"]) / "large-unpublished.bin"
        with path.open("wb") as stream:
            stream.truncate(takeover.MAX_FILE + 1)
        with self.assertRaisesRegex(takeover.Rejected, "FILE_SIZE_LIMIT"):
            self.produce()
        self.assert_no_production_changes()
        self.assertEqual(path.stat().st_size, takeover.MAX_FILE + 1)

    def test_unsupported_large_modified_backup_fails_before_either_ref_write(self):
        path = Path(self.repositories[0]["root"]) / "seed.txt"
        with path.open("wb") as stream:
            stream.truncate(takeover.MAX_FILE + 1)
        with self.assertRaisesRegex(takeover.Rejected, "FILE_SIZE_LIMIT"):
            self.produce()
        self.assert_no_production_changes()
        self.assertEqual(path.stat().st_size, takeover.MAX_FILE + 1)

    def test_full_snapshot_cumulative_limit_fails_before_either_ref_write(self):
        root = Path(self.repositories[0]["root"])
        total = sum(path.stat().st_size for path in root.rglob("*")
                    if ".git" not in path.relative_to(root).parts and path.is_file())
        with mock.patch.object(takeover, "MAX_SOURCE_TOTAL", total - 1):
            with self.assertRaisesRegex(takeover.Rejected, "SOURCE_TOTAL_LIMIT"):
                self.produce()
        self.assert_no_production_changes()

    def test_original_backup_cumulative_guard_still_precedes_both_ref_writes(self):
        self.assertEqual(takeover.MAX_BACKUPS, 64 * 1024 * 1024)
        # Lower only the fixture threshold to reach the unchanged cumulative guard.
        with mock.patch.object(takeover, "MAX_BACKUPS", 1):
            with self.assertRaisesRegex(takeover.Rejected, "BACKUP_TOTAL_LIMIT"):
                self.produce()
        self.assert_no_production_changes()

if __name__ == "__main__":
    unittest.main()
