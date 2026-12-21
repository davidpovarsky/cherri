#!/usr/bin/env python3
"""Compile an authored project with the pinned composed Pack, then publish its checked bytes.

This opt-in, unsigned consumer uses the original Pure executable and the existing
package, workflow, filter and process helpers. It does not install a service or
rewrite a Cherri source file. The supported producer is the separately recorded
original-source Linux amd64 build, not the historical ARM64 executable.
"""
from __future__ import annotations

import argparse
from contextlib import contextmanager
import datetime
import fcntl
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import platform
import re
import stat
import sys
import types

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
INDEX = "apple-actions-pack-index.cherri"
LIMIT = 64 * 1024 * 1024


class ConsumerError(ValueError):
    pass


def require(condition, message):
    if not condition:
        raise ConsumerError(message)


def identity(data):
    return {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}


def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()


def encoded(value):
    return (json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n").encode()


def ordinary_path(path, exists=True):
    path = Path(path).absolute()
    require(not any(p.is_symlink() for p in [path, *path.parents]), "E_PATH_SYMLINK")
    if exists:
        return path.resolve(strict=True)
    require(path.parent.is_dir(), "E_PARENT_MISSING")
    return path.parent.resolve(strict=True) / path.name


def bootstrap_bytes(path, limit=LIMIT):
    # This bounded bootstrap is needed before the pinned service can be loaded.
    path = ordinary_path(path)
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_CLOEXEC)
    with os.fdopen(fd, "rb") as stream:
        before = os.fstat(stream.fileno())
        require(stat.S_ISREG(before.st_mode) and before.st_size <= limit, "E_INPUT_FILE")
        data = stream.read(limit + 1)
        after = os.fstat(stream.fileno())
    require(len(data) <= limit and (before.st_dev, before.st_ino, before.st_size, before.st_mtime_ns)
            == (after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns), "E_INPUT_CHANGED")
    return data


def checked_module(path, pin, name):
    data = bootstrap_bytes(path)
    require(identity(data) == pin, "E_RUNTIME_PIN: " + path.name)
    module = types.ModuleType(name)
    module.__file__ = str(path)
    exec(compile(data, str(path), "exec"), module.__dict__)
    return module


@contextmanager
def runtime():
    lock_path = HERE / "consumer.lock.json"
    lock_bytes = bootstrap_bytes(lock_path, 256 * 1024)
    lock = json.loads(lock_bytes)
    require(lock.get("schemaVersion") == 1, "E_CONSUMER_LOCK")
    root = HERE.parents[1]
    pins = lock["runtimeFiles"]
    require(set(pins) == {"tools/pure_remote/service.py", "tools/pure-pack-integration/registry.py",
                          "tools/pure-pack-integration/assemble_pack.py",
                          "tools/pure-pack-integration/verify_workflow.py"}, "E_RUNTIME_INVENTORY")
    service = checked_module(root / "tools/pure_remote/service.py",
                             pins["tools/pure_remote/service.py"], "pure_consumer_service")
    registry_module = checked_module(root / "tools/pure-pack-integration/registry.py",
                                     pins["tools/pure-pack-integration/registry.py"], "pure_consumer_registry")
    # Preserve the closed modules' original import statements and exact bytes.
    # This CLI is single-threaded; the temporary alias is restored even on failure.
    previous = sys.modules.get("registry")
    sys.modules["registry"] = registry_module
    try:
        assembler = checked_module(root / "tools/pure-pack-integration/assemble_pack.py",
                                   pins["tools/pure-pack-integration/assemble_pack.py"], "pure_consumer_assembler")
        verifier = checked_module(root / "tools/pure-pack-integration/verify_workflow.py",
                                  pins["tools/pure-pack-integration/verify_workflow.py"], "pure_consumer_verifier")
        yield types.SimpleNamespace(service=service, registry=registry_module, assembler=assembler,
                                    verifier=verifier, lock=lock, lock_bytes=lock_bytes, root=root,
                                    consumer_bytes=bootstrap_bytes(Path(__file__)))
    finally:
        if previous is None:
            sys.modules.pop("registry", None)
        else:
            sys.modules["registry"] = previous


def runtime_unchanged(rt):
    require(bootstrap_bytes(Path(__file__)) == rt.consumer_bytes, "E_CONSUMER_SOURCE_CHANGED")
    require(bootstrap_bytes(HERE / "consumer.lock.json") == rt.lock_bytes, "E_CONSUMER_LOCK_CHANGED")
    for relative, pin in rt.lock["runtimeFiles"].items():
        require(identity(bootstrap_bytes(rt.root / relative)) == pin, "E_RUNTIME_CHANGED: " + relative)


def producer_snapshot(rt, producer_root, build_receipt):
    producer_root = ordinary_path(producer_root)
    build_receipt = ordinary_path(build_receipt)
    expected = rt.lock["producer"]
    source = producer_root / "src"
    require(list(rt.service.UPSTREAM) == expected["sourceIdentity"], "E_UPSTREAM_IDENTITY")
    count = rt.service.verify_checkout(source, tuple(expected["sourceIdentity"]))
    require(count == expected["sourceFiles"], "E_SOURCE_COUNT")
    binary_path = producer_root / "bin/cherri"
    binary = rt.service.regular_bytes(binary_path)
    receipt = rt.service.regular_bytes(build_receipt, 1024 * 1024)
    require(identity(binary) == expected["binary"] and os.access(binary_path, os.X_OK), "E_COMPILER_PIN")
    require(identity(receipt) == expected["buildReceipt"], "E_BUILD_RECEIPT_PIN")
    require(platform.system() == "Linux" and platform.machine() == expected["machine"], "E_PRODUCER_PLATFORM")
    return {"sourceFiles": count, "sourceIdentity": expected["sourceIdentity"],
            "binary": identity(binary), "buildReceipt": identity(receipt)}, binary


def package_snapshot(rt, path):
    root = ordinary_path(path)
    expected = rt.lock["package"]
    manifest = rt.service.regular_bytes(root / "package.json", 1024 * 1024)
    require(identity(manifest) == expected["manifest"], "E_PACKAGE_RELEASE_PIN")
    # Reuse the existing bounded, no-symlink project capture. The package index
    # is a real .cherri source and all of its includes are local or embedded.
    _, project, files = rt.service.project_snapshot(root / INDEX, root.parent)
    require(project == root, "E_PACKAGE_ROOT")
    require(files.get("package.json") == manifest, "E_PACKAGE_CAPTURE_CHANGED")
    detail = rt.assembler.verify_package_snapshot(files)
    require(detail["fileCount"] == expected["fileCount"] and detail["counts"] == expected["counts"],
            "E_PACKAGE_INVENTORY")
    return root, files, detail


def authored_snapshot(rt, source, jobs):
    source = ordinary_path(source)
    jobs = ordinary_path(jobs)
    source, project, files = rt.service.project_snapshot(source, jobs)
    require(INDEX not in files and not any(PurePosixPath(name).parts[0] == "modules" for name in files),
            "E_PACKAGE_SOURCE_COLLISION")
    require("info.plist" not in files
            and not any(PurePosixPath(name).parts[0] == "packages" for name in files), "E_EXTERNAL_PACKAGE")
    includes = []
    for name, data in files.items():
        require(not name.endswith("_unsigned.shortcut"), "E_AUTHORED_OUTPUT_COLLISION")
        if not name.endswith(".cherri"):
            continue
        text = data.decode("utf-8")
        # Conservative boundary checks, not a language parser. This release
        # intentionally refuses these names even inside comments/literals.
        require("#import" not in text and re.search(r"\bembedFile\b", text) is None,
                "E_EXTERNAL_COMPILER_INPUT")
        for line in text.splitlines():
            if not re.match(r"^\s*#include\b", line):
                continue
            match = re.fullmatch(r"\s*#include\s+'([^']+)'\s*", line)
            require(match is not None, "E_INCLUDE_LITERAL")
            target = match[1]
            p = PurePosixPath(target)
            require(not p.is_absolute() and all(v not in (".", "..") for v in target.split("/"))
                    and "\\" not in target and not target.startswith("@"), "E_INCLUDE_BOUNDARY")
            if target == INDEX:
                require(name == source.name, "E_INDEX_INCLUDE_LOCATION")
                includes.append(target)
            elif target.startswith("actions/") or target == "stdfunc":
                require(target == "stdfunc" or re.fullmatch(r"actions/[a-z0-9]+", target) is not None,
                        "E_EMBEDDED_INCLUDE")
            else:
                require(p.parts[0] not in ("modules", "packages") and target in files
                        and target.endswith(".cherri"), "E_UNCAPTURED_INCLUDE")
    require(includes == [INDEX], "E_EXPLICIT_INDEX_INCLUDE")
    return source, project, files


def include_collisions(authored, package_files):
    pattern = re.compile(r"(?m)^\s*#include\s+'([^']+)'\s*$")
    reserved = {"actions/basic"}
    for name, data in package_files.items():
        if name == INDEX or name.startswith("modules/"):
            reserved.update(pattern.findall(data.decode("utf-8")))
    seen = set()
    for name, data in authored.items():
        if not name.endswith(".cherri"):
            continue
        for target in pattern.findall(data.decode("utf-8")):
            require(target not in seen, "E_INCLUDE_COLLISION")
            require(target == INDEX or target not in reserved, "E_INCLUDE_COLLISION")
            seen.add(target)


def write_files(root, files):
    root.mkdir(mode=0o700)
    for relative, data in sorted(files.items()):
        p = PurePosixPath(relative)
        require(not p.is_absolute() and all(part not in (".", "..") for part in p.parts), "E_STAGE_PATH")
        target = root.joinpath(*p.parts)
        target.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
        with target.open("xb") as stream:
            stream.write(data)


def file_map(files):
    return {name: identity(data) for name, data in sorted(files.items())}


def stage_snapshot(rt, root):
    files = {}
    for path in sorted(root.rglob("*")):
        require(not path.is_symlink(), "E_STAGE_SYMLINK")
        if path.is_dir():
            continue
        files[path.relative_to(root).as_posix()] = rt.service.regular_bytes(path)
    return files


def output_state(directory_fd, name):
    try:
        fd = os.open(name, os.O_RDONLY | os.O_NOFOLLOW | os.O_CLOEXEC, dir_fd=directory_fd)
    except FileNotFoundError:
        return None
    with os.fdopen(fd, "rb") as stream:
        before = os.fstat(stream.fileno())
        require(stat.S_ISREG(before.st_mode) and before.st_size <= LIMIT, "E_OUTPUT_FILE")
        data = stream.read(LIMIT + 1)
        after = os.fstat(stream.fileno())
    require(len(data) <= LIMIT and (before.st_dev, before.st_ino, before.st_size, before.st_mtime_ns)
            == (after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns), "E_OUTPUT_CHANGED")
    return {**identity(data), "device": after.st_dev, "inode": after.st_ino, "mtimeNS": after.st_mtime_ns}


@contextmanager
def output_lease(path):
    path = ordinary_path(path, exists=False)
    directory_fd = os.open(path.parent, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW | os.O_CLOEXEC)
    lock_fd = None
    try:
        lock_name = "." + path.name + ".pure-pack-consumer.lock"
        lock_fd = os.open(lock_name, os.O_RDWR | os.O_CREAT | os.O_NOFOLLOW | os.O_CLOEXEC,
                          0o600, dir_fd=directory_fd)
        require(stat.S_ISREG(os.fstat(lock_fd).st_mode), "E_OUTPUT_LOCK_FILE")
        try:
            fcntl.flock(lock_fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError as error:
            raise ConsumerError("E_OUTPUT_BUSY") from error
        before = output_state(directory_fd, path.name)
        parent = os.fstat(directory_fd)
        yield types.SimpleNamespace(path=path, fd=directory_fd, before=before,
                                    parent=(parent.st_dev, parent.st_ino))
    finally:
        if lock_fd is not None:
            os.close(lock_fd)
        os.close(directory_fd)
    # Keep the empty lock file: unlinking it could split cooperating writers
    # across old and new lock inodes. No unrelated output is removed.


def lease_unchanged(lease):
    require(ordinary_path(lease.path.parent).stat().st_dev == lease.parent[0]
            and lease.path.parent.stat().st_ino == lease.parent[1], "E_OUTPUT_PARENT_CHANGED")
    require(output_state(lease.fd, lease.path.name) == lease.before, "E_OUTPUT_CHANGED")


def persist(path, value):
    with path.open("xb") as stream:
        stream.write(encoded(value))
        stream.flush()
        os.fsync(stream.fileno())


def publish(lease, data, report, evidence):
    lease_unchanged(lease)
    name = "." + lease.path.name + "." + os.urandom(8).hex() + ".tmp"
    fd = os.open(name, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW | os.O_CLOEXEC,
                 0o600, dir_fd=lease.fd)
    try:
        with os.fdopen(fd, "wb") as stream:
            stream.write(data)
            stream.flush()
            os.fsync(stream.fileno())
            temporary = os.fstat(stream.fileno())
        # The prepared record and exact output bytes exist before the commit.
        persist(evidence / "publication.ready.json", {"status": "VALIDATED_READY_TO_PUBLISH",
                "artifact": identity(data), "previousOutput": lease.before,
                "publicationCommitted": False, "output": str(lease.path)})
        lease_unchanged(lease)
        try:
            os.replace(name, lease.path.name, src_dir_fd=lease.fd, dst_dir_fd=lease.fd)
            report["publicationCommitted"] = True
            report["publishedArtifact"] = {"path": str(lease.path), **identity(data)}
        finally:
            # Also classify an interruption immediately after the rename. The
            # owned temporary inode, rather than matching old content, identifies
            # whether this operation committed.
            if report["publicationCommitted"] is not True:
                try:
                    current = os.stat(lease.path.name, dir_fd=lease.fd, follow_symlinks=False)
                    if (current.st_dev, current.st_ino) == (temporary.st_dev, temporary.st_ino):
                        report["publicationCommitted"] = True
                        report["publishedArtifact"] = {"path": str(lease.path), **identity(data)}
                    else:
                        require(lease.before is not None and
                                (current.st_dev, current.st_ino) == (lease.before["device"], lease.before["inode"]),
                                "E_PUBLICATION_IDENTITY_UNKNOWN")
                except FileNotFoundError as error:
                    report["publicationCommitted"] = None
                    report["publicationClassificationError"] = {"type": type(error).__name__, "message": str(error)}
                except BaseException as error:
                    report["publicationCommitted"] = None
                    report["publicationClassificationError"] = {"type": type(error).__name__, "message": str(error)}
        actual = output_state(lease.fd, lease.path.name)
        require(actual is not None and {key: actual[key] for key in ("bytes", "sha256")} == identity(data),
                "E_PUBLISHED_BYTES_CHANGED")
        os.fsync(lease.fd)
    finally:
        try:
            os.unlink(name, dir_fd=lease.fd)
        except FileNotFoundError:
            pass


def consume(args, rt):
    report = {"schema": "pure-composed-pack-consumer/1", "startedUTC": now(), "status": "FAILED",
              "publicationCommitted": False, "compilerAttempts": 0, "compilerCalls": 0, "unsignedOnly": True,
              "installed": False, "nativeRuntimeCredit": False, "signingCalls": 0}
    evidence = ordinary_path(args.evidence, exists=False)
    source, project, authored = authored_snapshot(rt, args.source, args.jobs_root)
    package_root, package_files, package_detail = package_snapshot(rt, args.package)
    include_collisions(authored, package_files)
    producer_root = ordinary_path(args.producer_root)
    build_receipt = ordinary_path(args.build_receipt)
    output = ordinary_path(args.output, exists=False)
    protected = [project, package_root, producer_root, rt.root]
    require(not any(output == p or output.is_relative_to(p) for p in protected), "E_OUTPUT_PROTECTED")
    require(output != build_receipt and output != evidence and not output.is_relative_to(evidence),
            "E_OUTPUT_EVIDENCE_COLLISION")
    require(not any(evidence == p or evidence.is_relative_to(p) or p.is_relative_to(evidence)
                    for p in protected) and evidence != output.parent, "E_EVIDENCE_PROTECTED")
    require(evidence != build_receipt and not build_receipt.is_relative_to(evidence), "E_EVIDENCE_PROTECTED")
    evidence.mkdir(mode=0o700)
    exit_code = 1
    try:
        with output_lease(output) as lease:
            report["previousOutput"] = lease.before
            producer_before, binary = producer_snapshot(rt, producer_root, build_receipt)
            report.update({"source": str(source), "sourceInputs": file_map(authored),
                           "package": package_detail, "packageInputs": file_map(package_files),
                           "producer": producer_before, "consumerLock": identity(rt.lock_bytes),
                           "consumerSource": identity(rt.consumer_bytes),
                           "runtimeInputs": rt.lock["runtimeFiles"]})
            # Runtime Python stays in a separate, complete pinned package copy.
            package_copy = evidence / "package"
            write_files(package_copy, package_files)
            pack_dsl = {name: data for name, data in package_files.items()
                        if name == INDEX or name.startswith("modules/")}
            staged = {**authored, **pack_dsl}
            stage = evidence / "stage"
            write_files(stage, staged)
            report["stageInputs"] = file_map(staged)
            process_dir = evidence / "compiler"
            process_dir.mkdir(mode=0o700)
            require(1 <= args.timeout <= 90, "E_TIMEOUT_RANGE")
            # Existing sealed descriptor and existing owned-process manager;
            # the executable cannot change after this exact byte capture.
            with rt.service.sealed_signing_input(binary, "pure-pack-compiler", executable=True) as (fd, executable):
                report["compilerAttempts"] = 1
                process = None
                try:
                    process = rt.service.execute([executable, str(stage / source.name), "--no-ansi", "--skip-sign", "--no-toolkit"],
                                                 stage, process_dir, timeout=args.timeout, pass_fds=(fd,))
                finally:
                    try:
                        raw_process = rt.service.regular_bytes(process_dir / "process.original.json", 1024 * 1024)
                        saved_process = json.loads(raw_process)
                        require(process is None or saved_process == process, "E_PROCESS_RECEIPT_MISMATCH")
                        process = saved_process
                        report["process"] = process
                        report["processReceipt"] = identity(raw_process)
                        if type(process.get("pid")) is int and process["pid"] > 0:
                            report["compilerCalls"] = 1
                        elif process.get("cleanup", {}).get("childStarted") is False:
                            report["compilerCalls"] = 0
                        else:
                            report["compilerCalls"] = None
                    except BaseException as error:
                        report["compilerCalls"] = None
                        report["processReceiptReadError"] = {"type": type(error).__name__, "message": str(error)}
            require(report["compilerCalls"] == 1 and "processReceiptReadError" not in report,
                    "E_PROCESS_RECEIPT_CUSTODY")
            require(process["status"] == "COMPLETED" and not process["timedOut"] and not process["cancelled"]
                    and process["exitCode"] == 0 and process["cleanup"]["groupGone"], "E_COMPILER_FAILED")
            after = stage_snapshot(rt, stage)
            require(all(after.get(name) == data for name, data in staged.items()), "E_STAGE_INPUT_CHANGED")
            extra = set(after) - set(staged)
            require(len(extra) == 1, "E_UNSIGNED_ARTIFACT_COUNT")
            artifact_name = next(iter(extra))
            require("/" not in artifact_name and artifact_name.endswith("_unsigned.shortcut"), "E_UNSIGNED_ARTIFACT_PATH")
            data = after[artifact_name]
            report["unsignedArtifact"] = {"path": str(stage / artifact_name), **identity(data)}
            report["filterGateActionCount"] = rt.service.unsigned_actions(data)
            registry = rt.registry.Registry([package_copy / "components"], package_copy / "components.lock.json")
            report["wire"] = rt.verifier.verify_bytes(data, registry)
            require(report["wire"]["inputSHA256"] == identity(data)["sha256"], "E_WIRE_INPUT_IDENTITY")
            require(stage_snapshot(rt, package_copy) == package_files, "E_PACKAGE_COPY_CHANGED")
            require(stage_snapshot(rt, stage) == after, "E_STAGE_CHANGED_AFTER_VALIDATION")
            require(authored_snapshot(rt, source, args.jobs_root)[2] == authored, "E_AUTHORED_PROJECT_CHANGED")
            require(package_snapshot(rt, package_root)[1] == package_files, "E_PACKAGE_CHANGED")
            require(producer_snapshot(rt, producer_root, build_receipt)[0] == producer_before, "E_PRODUCER_CHANGED")
            runtime_unchanged(rt)
            report["inputsUnchanged"] = True
            publish(lease, data, report, evidence)
            report["status"] = "PUBLISHED_UNSIGNED_VALIDATED_SNAPSHOT"
            exit_code = 0
    except BaseException as error:
        report["error"] = {"type": type(error).__name__, "message": str(error)}
        if isinstance(error, KeyboardInterrupt):
            exit_code = 130
        if report["publicationCommitted"] is True:
            report["status"] = "PUBLICATION_COMMITTED_POSTCOMMIT_ERROR"
        elif report["publicationCommitted"] is None:
            report["status"] = "PUBLICATION_OUTCOME_UNKNOWN"
    finally:
        report["finishedUTC"] = now()
        # A failed final receipt write cannot truthfully undo a completed atomic
        # publication. Return failure and print the committed state instead.
        try:
            persist(evidence / "result.original.json", report)
        except Exception as error:
            report["receiptError"] = {"type": type(error).__name__, "message": str(error)}
            report["status"] = ("PUBLICATION_COMMITTED_RECEIPT_ERROR" if report["publicationCommitted"] is True else
                                "PUBLICATION_OUTCOME_UNKNOWN_RECEIPT_ERROR" if report["publicationCommitted"] is None else
                                "FAILED_RECEIPT_WRITE")
            exit_code = 1
    return report, exit_code


def main(argv=None):
    os.umask(0o077)
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("package", "producer-root", "build-receipt", "jobs-root", "source", "output", "evidence"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--timeout", type=int, default=30)
    args = parser.parse_args(argv)
    try:
        with runtime() as rt:
            report, code = consume(args, rt)
    except Exception as error:
        report, code = {"schema": "pure-composed-pack-consumer/1", "status": "PREFLIGHT_REFUSED",
                        "publicationCommitted": False, "compilerCalls": 0,
                        "error": {"type": type(error).__name__, "message": str(error)}}, 1
    print(json.dumps(report, ensure_ascii=False, sort_keys=True))
    return code


if __name__ == "__main__":
    raise SystemExit(main())
