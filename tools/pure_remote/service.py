#!/usr/bin/env python3
"""Versioned external CLI for the unchanged, pinned upstream Cherri compiler."""
from __future__ import annotations
import argparse
from contextlib import contextmanager
import fcntl
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import plistlib
import re
import shutil
import signal
import stat
import subprocess
import sys
import tempfile
import time

VERSION = "1.0.2"
UPSTREAM = ("bcc0095754e2cc0baaeb4d93dae172b8153b4716",
            "4fe9fbc8c742aaf01d6ec8193d9be708fb1de7b5",
            "https://github.com/electrikmilk/cherri.git")
DOCS = ("4165cc7224b8f4f0500d95129da9fa14eca5458f",
        "f6c3af5143a1bec1a6391c58569fd0aa47673e29",
        "https://github.com/electrikmilk/cherrilang.org.git")
SCHEMA = "cherri-pure-cli-installation/1"
# Preserve the existing exact-file signer's path guard before /proc/self/fd
# hides path names. A focused test binds this expression to signing.go.
SIGNING_PRIVACY_DENY_PATTERN = r"(?i)(cherri-shortcut-audit-20261110|\b[0-3][0-9]\.plist\b|BEGIN [A-Z ]*PRIVATE KEY|ghp_[A-Za-z0-9_]+|github_pat_[A-Za-z0-9_]+|sk-[A-Za-z0-9]{16,})"
# Go regexp uses ASCII word boundaries, including beside Hebrew path names.
# Scope ASCII mode to boundaries so the original case-insensitive alternatives
# retain their existing Unicode case-fold behavior.
SIGNING_PRIVACY_DENY_REGEX = re.compile(SIGNING_PRIVACY_DENY_PATTERN.replace(r"\b", r"(?a:\b)"))


class ContractError(RuntimeError):
    pass


def require(condition, message):
    if not condition:
        raise ContractError(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def regular_bytes(path, limit=64 * 1024 * 1024):
    path = Path(path)
    mode = path.lstat().st_mode
    require(stat.S_ISREG(mode) and not path.is_symlink(), "Expected a regular file: " + str(path))
    require(path.stat().st_size <= limit, "File exceeds the bounded input size")
    with path.open("rb") as stream:
        value = stream.read(limit + 1)
    require(len(value) <= limit, "File grew beyond the bounded input size")
    return value


def relative_file(root, name):
    p = PurePosixPath(name)
    require(not p.is_absolute() and p.parts and all(v not in (".", "..") for v in p.parts),
            "Invalid relative installation path")
    result = root.joinpath(*p.parts)
    require(result.resolve().is_relative_to(root.resolve()), "Installation path escapes its root")
    return result


def git(directory, *args):
    process = subprocess.run(["/usr/bin/git", "-C", str(directory), *args],
                             stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=15, check=False)
    require(process.returncode == 0, "Git verification failed: " + " ".join(args[:2]))
    return process.stdout


def verify_checkout(directory, expected):
    require(directory.is_dir() and not directory.is_symlink(), "Missing ordinary checkout")
    require((directory / ".git").is_dir(), "An ordinary .git directory is required")
    alternates = directory / ".git/objects/info/alternates"
    require(not alternates.exists() or not alternates.read_text().strip(), "Checkout depends on external Git objects")
    require(git(directory, "rev-parse", "HEAD").decode().strip() == expected[0], "Checkout commit changed")
    require(git(directory, "rev-parse", "HEAD^{tree}").decode().strip() == expected[1], "Checkout tree changed")
    require(git(directory, "remote", "get-url", "origin").decode().strip() == expected[2], "Checkout origin changed")
    require(not git(directory, "status", "--porcelain=v1", "--untracked-files=all", "--ignored=matching").strip(),
            "Checkout contains changed, untracked, or ignored files")
    count = 0
    for row in git(directory, "ls-tree", "-r", "-z", "HEAD").split(b"\0"):
        if not row:
            continue
        meta, raw_name = row.split(b"\t", 1)
        mode, kind, oid = meta.split()
        require(kind == b"blob" and mode in (b"100644", b"100755"), "Unsupported checkout entry type")
        path = relative_file(directory, raw_name.decode("utf-8"))
        data = regular_bytes(path)
        actual = hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()
        require(actual == oid.decode(), "Tracked checkout content differs: " + raw_name.decode("utf-8"))
        require(bool(path.stat().st_mode & 0o111) == (mode == b"100755"), "Tracked executable mode differs")
        count += 1
    require(count > 0, "Empty checkout")
    return count


def verify_installation(root, expected_manifest):
    root = Path(root).resolve(strict=True)
    require(re.fullmatch(r"[0-9a-f]{64}", expected_manifest) is not None, "Invalid manifest pin")
    raw = regular_bytes(root / "installation.json", 256 * 1024)
    require(digest(raw) == expected_manifest, "Installation manifest changed")
    manifest = json.loads(raw)
    require(manifest.get("schema") == SCHEMA and manifest.get("wrapperVersion") == VERSION,
            "Unsupported external CLI installation")
    require(manifest.get("engine") == {"commit": UPSTREAM[0], "tree": UPSTREAM[1], "origin": UPSTREAM[2]},
            "Unexpected Pure upstream identity")
    require(manifest.get("docs") == {"commit": DOCS[0], "tree": DOCS[1], "origin": DOCS[2]},
            "Unexpected original documentation identity")
    files = manifest.get("files")
    require(isinstance(files, dict) and set(files) == {"bin/cherri", "lib/service.py", "lib/pack_adapter.py"},
            "Unexpected executable inventory")
    for relative, expected in files.items():
        require(isinstance(expected, str) and re.fullmatch(r"[0-9a-f]{64}", expected) is not None,
                "Invalid executable digest")
        require(digest(regular_bytes(relative_file(root, relative))) == expected,
                "Installation executable changed: " + relative)
    require(os.access(root / "bin/cherri", os.X_OK), "Pure compiler is not executable")
    source_count = verify_checkout(root / "src", UPSTREAM)
    docs_count = verify_checkout(root / "docs", DOCS)
    return {"wrapperVersion": VERSION, "source": UPSTREAM[0], "tree": UPSTREAM[1], "docs": DOCS[0],
            "binarySHA256": files["bin/cherri"], "sourceFiles": source_count, "docsFiles": docs_count,
            "packLoaded": False, "historicalBinaryRestored": False}


def project_snapshot(source, jobs):
    original = Path(source).absolute()
    require(not original.is_symlink(), "Source must not be a symlink")
    source = original.resolve(strict=True)
    jobs = jobs.resolve(strict=True)
    require(source.is_relative_to(jobs) and source != jobs, "Source must be inside the Pure jobs directory")
    require(source.suffix == ".cherri", "Source must be a .cherri file")
    regular_bytes(source)
    project = source.parent
    candidates = [source] if project == jobs else list(project.rglob("*"))
    result = {}
    size = 0
    for path in candidates:
        require(not path.is_symlink(), "Job projects must not contain symlinks")
        if path.is_dir():
            continue
        data = regular_bytes(path)
        relative = path.relative_to(project).as_posix()
        require(".git" not in path.relative_to(project).parts, "A job must not contain a Git checkout")
        size += len(data)
        require(size <= 64 * 1024 * 1024 and len(result) < 2000, "Job exceeds the bounded project size")
        if path.suffix == ".cherri":
            text = data.decode("utf-8")
            # These are filesystem boundaries, not a replacement Cherri parser.
            for line in text.splitlines():
                name = re.match(r"^\s*#define\s+name\s+(.*)$", line)
                if name:
                    value = name.group(1)
                    require(value.strip() and "/" not in value and "\\" not in value and "\0" not in value,
                            "Workflow names must remain single output filenames")
                include = re.match(r"""^\s*#include\s+['"]([^'"]+)['"]""", line)
                if include:
                    target = PurePosixPath(include.group(1))
                    require(not target.is_absolute() and ".." not in target.parts and "\\" not in str(target),
                            "Job includes must stay in the staged project or upstream actions")
        result[relative] = data
    return source, project, result


def _owned_group_present(pgid):
    try:
        os.killpg(pgid, 0)
        return True
    except ProcessLookupError:
        return False


def _finish_owned_group(process, pgid, grace=5):
    """Drain the new session, including children surviving the direct parent."""
    result = {"pgid": pgid, "signals": [], "groupGone": False}
    for sig in (signal.SIGTERM, signal.SIGKILL):
        process.poll()
        if not _owned_group_present(pgid):
            result["groupGone"] = True
            return result
        try:
            os.killpg(pgid, sig)
            result["signals"].append(int(sig))
        except ProcessLookupError:
            result["groupGone"] = True
            return result
        deadline = time.monotonic() + grace
        while time.monotonic() < deadline:
            process.poll()
            if not _owned_group_present(pgid):
                result["groupGone"] = True
                return result
            time.sleep(.02)
    process.poll()
    result["groupGone"] = not _owned_group_present(pgid)
    return result


def execute(argv, cwd, output, timeout=90, pass_fds=()):
    started = time.monotonic()
    output = Path(output)
    process = None
    pgid = None
    failure = None
    previous_handlers = {}
    cancellation = {"signal": None}
    report = {"argv": [str(v) for v in argv], "exitCode": None, "timedOut": False,
              "cancelled": False, "cancelSignal": None, "status": "FAILED"}

    def request_cancel(signum, _frame):
        # No exception in Popen's assignment window: the owned child always
        # becomes available to the finally cleanup before cancellation acts.
        if cancellation["signal"] is None:
            cancellation["signal"] = signum

    try:
        for sig in (signal.SIGINT, signal.SIGTERM):
            previous_handlers[sig] = signal.getsignal(sig)
            signal.signal(sig, request_cancel)
        with (output / "stdout.original.bin").open("xb") as stdout, (output / "stderr.original.bin").open("xb") as stderr:
            if cancellation["signal"] is None:
                process = subprocess.Popen(argv, cwd=cwd, stdin=subprocess.DEVNULL,
                                           stdout=stdout, stderr=stderr, start_new_session=True,
                                           pass_fds=pass_fds)
                actual_pgid, actual_sid = os.getpgid(process.pid), os.getsid(process.pid)
                require(actual_pgid == process.pid and actual_sid == process.pid,
                        "Child did not acquire its private process session")
                pgid = process.pid
                report.update({"pid": process.pid, "pgid": pgid, "sid": actual_sid})
                while cancellation["signal"] is None:
                    code = process.poll()
                    if code is not None:
                        report["exitCode"] = code
                        break
                    if time.monotonic() - started >= timeout:
                        report["timedOut"] = True
                        break
                    time.sleep(.02)
    except KeyboardInterrupt:
        cancellation["signal"] = signal.SIGINT
    except BaseException as error:
        failure = error
        report["error"] = {"type": type(error).__name__, "message": str(error)}
    finally:
        try:
            if process is not None:
                if pgid is not None:
                    report["cleanup"] = _finish_owned_group(process, pgid)
                    require(report["cleanup"]["groupGone"], "Owned compiler process group did not terminate")
                else:
                    # A failed session check never authorizes a group signal.
                    process.kill()
                    process.wait(timeout=5)
                    report["cleanup"] = {"groupSignalAuthorized": False, "directChildReaped": True}
                report["exitCode"] = process.wait(timeout=5)
            else:
                report["cleanup"] = {"childStarted": False, "groupGone": True}
        except BaseException as error:
            report["cleanupError"] = {"type": type(error).__name__, "message": str(error)}
            if failure is None:
                failure = error
        finally:
            for sig, handler in previous_handlers.items():
                signal.signal(sig, handler)
            report["cancelSignal"] = cancellation["signal"]
            report["cancelled"] = cancellation["signal"] is not None
            report["elapsedSeconds"] = time.monotonic() - started
            if failure is None:
                report["status"] = ("CANCELLED" if report["cancelled"] else
                                    "TIMED_OUT" if report["timedOut"] else "COMPLETED")
            with (output / "process.original.json").open("x") as stream:
                json.dump(report, stream, indent=2)
                stream.write("\n")
    if failure is not None:
        raise failure
    return report


def unsigned_actions(data):
    require(not data.startswith(b"AEA1"), "Expected an unsigned plist")
    try:
        value = plistlib.loads(data)
    except (ValueError, TypeError, plistlib.InvalidFileException) as error:
        raise ContractError("Compiler produced an invalid unsigned plist") from error
    require(isinstance(value, dict) and isinstance(value.get("WFWorkflowActions"), list),
            "Compiler did not produce a Shortcut action graph")
    actions = value["WFWorkflowActions"]
    require(all(isinstance(a, dict) and isinstance(a.get("WFWorkflowActionIdentifier"), str)
                and isinstance(a.get("WFWorkflowActionParameters", {}), dict) for a in actions),
            "Malformed Shortcut action")
    for index, action in enumerate(actions):
        identifier = action["WFWorkflowActionIdentifier"]
        if not identifier.startswith("is.workflow.actions.filter."):
            continue
        parameters = action.get("WFWorkflowActionParameters", {})
        location = "action " + str(index) + " (" + identifier + ")"
        # The pinned upstream normalizes external action-body dictionaries into
        # WFDictionaryFieldValue. It cannot preserve a native predicate table.
        # Do not decode/rewrite that output or treat a plausible raw table as
        # supported authoring. Complex predicates remain explicitly unavailable.
        require(not ({"WFContentItemFilter", "WFCompoundType"} & parameters.keys()),
                "PURE_FILTER_PREDICATE_UNSUPPORTED: " + location +
                "; native predicates, compound groups and dynamic filters are not supported by pinned Pure")
        if "WFContentItemLimitNumber" in parameters:
            require(type(parameters.get("WFContentItemLimitEnabled")) is bool,
                    "PURE_FILTER_LIMIT_UNSUPPORTED: " + location +
                    "; a limit value requires an explicit Boolean WFContentItemLimitEnabled")
            require(type(parameters["WFContentItemLimitNumber"]) is int
                    and parameters["WFContentItemLimitNumber"] > 0,
                    "PURE_FILTER_LIMIT_UNSUPPORTED: " + location +
                    "; only the observed positive literal integer limit shape is supported")
        if "WFContentItemLimitEnabled" in parameters:
            require(type(parameters["WFContentItemLimitEnabled"]) is bool and
                    (not parameters["WFContentItemLimitEnabled"] or "WFContentItemLimitNumber" in parameters),
                    "PURE_FILTER_LIMIT_UNSUPPORTED: " + location +
                    "; an enabled limit requires WFContentItemLimitNumber")
        for key in ("WFContentItemSortProperty", "WFContentItemSortOrder"):
            if key in parameters:
                require(type(parameters[key]) is str and bool(parameters[key].strip()),
                        "PURE_FILTER_SORT_UNSUPPORTED: " + location +
                        "; only nonempty literal sort strings are supported")
    return len(actions)


@contextmanager
def sealed_signing_input(data, name, executable=False):
    """Give the existing exact-file signer immutable bytes, not a mutable path."""
    require(hasattr(os, "memfd_create") and hasattr(fcntl, "F_ADD_SEALS"),
            "PURE_SIGN_EXACT_INPUT_UNAVAILABLE: sealed Linux file descriptors are required")
    fd = os.memfd_create(name, os.MFD_CLOEXEC | os.MFD_ALLOW_SEALING)
    try:
        with os.fdopen(os.dup(fd), "wb") as stream:
            stream.write(data)
        os.fchmod(fd, 0o500 if executable else 0o400)
        os.lseek(fd, 0, os.SEEK_SET)
        seals = fcntl.F_SEAL_SEAL | fcntl.F_SEAL_SHRINK | fcntl.F_SEAL_GROW | fcntl.F_SEAL_WRITE
        fcntl.fcntl(fd, fcntl.F_ADD_SEALS, seals)
        require(fcntl.fcntl(fd, fcntl.F_GET_SEALS) & seals == seals,
                "PURE_SIGN_EXACT_INPUT_UNAVAILABLE: input sealing failed")
        yield fd, "/proc/self/fd/" + str(fd)
    finally:
        os.close(fd)


def checked_signer(path, expected_sha):
    require(path is not None and isinstance(expected_sha, str)
            and re.fullmatch(r"[0-9a-f]{64}", expected_sha) is not None,
            "PURE_SIGNER_REQUIRED: provide an explicitly pinned existing exact-file signer")
    path = Path(path).absolute()
    require(digest(regular_bytes(path)) == expected_sha and os.access(path, os.X_OK),
            "PURE_SIGNER_CHANGED: exact-file signer identity differs")
    return path


def compile_source(root, manifest_sha, operation, requested, signer=None, signer_sha256=None):
    require(operation in ("compile", "sign"), "Unsupported compile operation")
    root = Path(root).resolve(strict=True)
    before = verify_installation(root, manifest_sha)
    jobs, outputs = root / "jobs", root / "outputs"
    require(jobs.is_dir() and not jobs.is_symlink() and outputs.is_dir() and not outputs.is_symlink(),
            "Missing private job/output directories")
    source, project, files = project_snapshot(requested, jobs)
    stage = Path(tempfile.mkdtemp(prefix="pure-request-", dir=jobs))
    output = outputs / stage.name
    output.mkdir(mode=0o700)
    for name, data in files.items():
        target = relative_file(stage, name)
        target.parent.mkdir(parents=True, exist_ok=True)
        with target.open("xb") as stream:
            stream.write(data)
    staged_source = stage / source.relative_to(project)
    argv = [str(root / "bin/cherri"), str(staged_source), "--no-ansi", "--skip-sign"]
    report = {"schema": "cherri-pure-cli-request/1", "wrapperVersion": VERSION, "operation": operation,
              "source": str(source), "sourceSHA256": digest(files[source.relative_to(project).as_posix()]),
              "engine": before, "requestDirectory": str(stage), "outputDirectory": str(output),
              "nativeRuntimeCredit": False, "status": "FAILED"}
    try:
        preflight_output = output
        if operation == "sign":
            preflight_output = output / "preflight"
            preflight_output.mkdir(mode=0o700)
            report["unsignedPreflight"] = {"outputDirectory": str(preflight_output)}
        process = execute(argv, stage, preflight_output)
        if operation == "compile":
            report["process"] = process
        else:
            report["unsignedPreflight"]["process"] = process
        require(not process["cancelled"] and not process["timedOut"] and process["exitCode"] == 0,
                "Upstream compiler failed; original output is retained in " + str(preflight_output))
        for name, data in files.items():
            require(regular_bytes(project / name) == data, "Authored project changed during compilation")
            require(regular_bytes(stage / name) == data, "Staged project changed during compilation")
        require(verify_installation(root, manifest_sha) == before, "Pure installation changed during compilation")
        generated = list(stage.glob("*_unsigned.shortcut"))
        require(len(generated) == 1, "Expected exactly one fresh unsigned Shortcut")
        data = regular_bytes(generated[0], 25 * 1024 * 1024)
        report["actions"] = unsigned_actions(data)
        report["filterParameterGate"] = "PASS_BOUNDED_FILTER_SHAPES"
        if operation == "compile":
            artifact = output / "unsigned.shortcut"
            with artifact.open("xb") as stream:
                stream.write(data)
            report["status"] = "COMPILED_UNSIGNED_PLIST"
        else:
            preflight_artifact = preflight_output / "unsigned.shortcut"
            with preflight_artifact.open("xb") as stream:
                stream.write(data)
            report["unsignedPreflight"]["artifact"] = {
                "path": str(preflight_artifact), "bytes": len(data), "sha256": digest(data)}
            signer = checked_signer(signer, signer_sha256)
            require(signer.resolve() != (root / "bin/cherri").resolve(),
                    "PURE_SIGNER_REQUIRED: pinned Pure has no exact-file signing entrypoint")
            signer_bytes = regular_bytes(signer)
            require(digest(signer_bytes) == signer_sha256, "PURE_SIGNER_CHANGED: signer changed before snapshot")
            report["signer"] = {"kind": "cherri-exact-file-signing-v1", "path": str(signer),
                                "binarySHA256": signer_sha256, "isPureCompiler": False}
            signing_output = output / "signing"
            signing_output.mkdir(mode=0o700)
            candidate = signing_output / "signed.shortcut"
            provenance_path = signing_output / "provenance.original.json"
            original_source = files[source.relative_to(project).as_posix()]
            for path in (requested, source, staged_source, preflight_artifact):
                require(SIGNING_PRIVACY_DENY_REGEX.search(str(path)) is None,
                        "PURE_SIGN_PRIVACY_PATH: existing signer guard rejected an original input path")
            # The original Pure --hubsign route recompiles and allocates new
            # UUIDs. Reuse the project's existing explicit-file signing API;
            # it receives exactly the validated bytes and source through sealed
            # descriptors, including if their retained disk copies are replaced.
            with sealed_signing_input(signer_bytes, "cherri-exact-file-signer", executable=True) as (signer_fd, signer_path), \
                    sealed_signing_input(data, "cherri-pure-unsigned") as (unsigned_fd, unsigned_path), \
                    sealed_signing_input(original_source, "cherri-pure-source") as (source_fd, source_path):
                argv = [signer_path, "sign", unsigned_path, "--source-file=" + source_path,
                        "--output=" + str(candidate), "--manifest-out=" + str(provenance_path),
                        "--compiler-sha=" + UPSTREAM[0], "--hubsign", "--no-ansi"]
                report["process"] = execute(argv, stage, output, pass_fds=(signer_fd, unsigned_fd, source_fd))
            require(not report["process"]["cancelled"] and not report["process"]["timedOut"]
                    and report["process"]["exitCode"] == 0,
                    "Exact-file signer failed; original output is retained in " + str(output))
            for name, original in files.items():
                require(regular_bytes(project / name) == original, "Authored project changed during signing")
                require(regular_bytes(stage / name) == original, "Staged project changed during signing")
            require(verify_installation(root, manifest_sha) == before, "Pure installation changed during signing")
            checked_signer(signer, signer_sha256)
            require(regular_bytes(preflight_artifact) == data, "Unsigned preflight copy changed during signing")
            signed = regular_bytes(candidate, 25 * 1024 * 1024)
            require(len(signed) > 4 and signed.startswith(b"AEA1"), "Signer did not produce signed-container bytes")
            provenance_bytes = regular_bytes(provenance_path, 256 * 1024)
            provenance = json.loads(provenance_bytes)
            expected = {"schemaVersion": "1.4", "compilerCommitSha": UPSTREAM[0],
                        "sourceFile": Path(source_path).name, "sourceSha256": digest(original_source),
                        "unsignedFile": Path(unsigned_path).name, "unsignedPlistSha256": digest(data),
                        "unsignedByteSize": len(data), "nativeActionCount": report["actions"],
                        "signedFile": candidate.name, "signedArtifactSha256": digest(signed),
                        "signedByteSize": len(signed), "headerMagic": "AEA1"}
            require(isinstance(provenance, dict) and all(
                type(provenance.get(key)) is type(value) and provenance[key] == value
                for key, value in expected.items()), "PURE_SIGN_PROVENANCE_MISMATCH: exact input/output binding differs")
            artifact = output / "signed.shortcut"
            retained_provenance = output / "signing-provenance.json"
            with retained_provenance.open("xb") as stream:
                stream.write(provenance_bytes)
            # Publish the snapshots that passed validation, never a path the
            # signer could have replaced after our read.
            with artifact.open("xb") as stream:
                stream.write(signed)
            data = signed
            report["signingProvenance"] = {"path": str(retained_provenance),
                                           "sha256": digest(provenance_bytes)}
            report["status"] = "EXACT_FILE_SIGNER_AEA1_FORMAT_ONLY"
            report["cryptographicSignatureVerified"] = False
        report["artifact"] = {"path": str(artifact), "bytes": len(data), "sha256": digest(data)}
        return report
    except (OSError, ValueError, ContractError) as error:
        report["error"] = str(error)
        raise
    finally:
        report["stdoutSHA256"] = digest((output / "stdout.original.bin").read_bytes()) if (output / "stdout.original.bin").exists() else None
        report["stderrSHA256"] = digest((output / "stderr.original.bin").read_bytes()) if (output / "stderr.original.bin").exists() else None
        (output / "result.original.json").write_text(json.dumps(report, indent=2) + "\n")


def show_docs(root, keyword):
    base = root / "docs"
    result = {"source": DOCS[0], "officialURL": "https://cherrilang.org/language/", "matches": []}
    if keyword:
        for path in sorted(base.rglob("*.md")):
            for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
                if keyword.casefold() in line.casefold():
                    result["matches"].append({"path": path.relative_to(base).as_posix(), "line": number, "text": line})
                    if len(result["matches"]) == 20:
                        return result
    return result


def main(argv=None):
    os.umask(0o077)
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--manifest-sha256", required=True)
    parser.add_argument("--signer", type=Path, default=os.environ.get("CHERRI_PURE_EXACT_SIGNER"))
    parser.add_argument("--signer-sha256", default=os.environ.get("CHERRI_PURE_EXACT_SIGNER_SHA256"))
    parser.add_argument("operation", choices=["status", "verify", "docs", "compile", "sign"])
    parser.add_argument("argument", nargs="?")
    args = parser.parse_args(argv)
    try:
        if args.operation in ("compile", "sign"):
            require(args.argument is not None, "A job source is required")
            result = compile_source(args.root, args.manifest_sha256, args.operation, args.argument,
                                    args.signer, args.signer_sha256)
        else:
            result = verify_installation(args.root, args.manifest_sha256)
            if args.operation == "docs":
                result = show_docs(args.root.resolve(), args.argument)
            else:
                require(args.argument is None, "Unexpected argument")
                result["status"] = "PURE_ORIGINAL_SOURCE_AND_FRESH_BINARY_VERIFIED"
        print(json.dumps(result, ensure_ascii=False))
        return 0
    except (OSError, ValueError, ContractError, subprocess.TimeoutExpired) as error:
        print("PURE_CLI_ERROR: " + str(error), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
