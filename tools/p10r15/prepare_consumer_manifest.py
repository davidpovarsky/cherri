#!/usr/bin/env python3
"""Capture a manifest proposal from exact, already-built S and committed D.

This producer never builds, changes source pins, installs, or grants release
acceptance. Process originals survive failure. Proposed manifest/patch outputs
are written only after input, capability, documentation and final source checks.

Select the shipped tools/ci/distinct_functions/owned_source_process.py explicitly
with --process-owner-library; its reviewed bytes are verified before execution.
"""
from __future__ import annotations

import argparse
import ast
import difflib
import hashlib
import math
import os
from pathlib import Path, PurePosixPath
import platform
import re
import stat
import sys
import types

import json

sys.dont_write_bytecode = True

COMPILER_REPO = "https://github.com/davidpovarsky/cherri.git"
DOCS_REPO = "https://github.com/davidpovarsky/cherrilang.org.git"
MANIFEST = "skills/cherri-shortcuts/compatibility-manifest.json"
PACKAGE_HELPER = "tools/p10r15/package_skill.py"
OWNER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
FIELDS = ("languageVersion", "catalogSchemaVersion", "schemaFingerprint",
          "codecFingerprint", "macroFingerprint")
WHOLE_SECONDS, CLEANUP_SECONDS, FINAL_RESERVE = 300, 8, 75
MAX_STREAM = 16 * 1024 * 1024
HEX40, HEX64 = re.compile(r"[0-9a-f]{40}"), re.compile(r"[0-9a-f]{64}")


def require(condition, message):
    if not condition:
        raise ValueError(message)


def sha256(raw):
    return hashlib.sha256(raw).hexdigest()


def canonical(value):
    return (json.dumps(value, sort_keys=True, indent=2, allow_nan=False) + "\n").encode()


def physical(path):
    path = Path(os.path.abspath(path))
    require(path.resolve() == path, "path contains a symbolic-link alias: " + str(path))
    return path


def read_regular(path, maximum=128 * 1024 * 1024):
    path = physical(path)
    before = path.lstat()
    require(stat.S_ISREG(before.st_mode) and before.st_size <= maximum,
            "bounded regular file required: " + str(path))
    with path.open("rb") as stream:
        opened = os.fstat(stream.fileno())
        require((opened.st_dev, opened.st_ino) == (before.st_dev, before.st_ino),
                "file changed while opening: " + str(path))
        raw = stream.read(maximum + 1)
    after = path.lstat()
    identity = lambda s: (s.st_dev, s.st_ino, s.st_size, s.st_mode, s.st_mtime_ns)
    require(identity(before) == identity(after) and len(raw) == before.st_size,
            "file changed during read: " + str(path))
    return raw


def strict_object(raw):
    def pairs(items):
        result = {}
        for key, value in items:
            require(key not in result, "duplicate JSON key: " + key)
            result[key] = value
        return result

    def nonfinite(value):
        raise ValueError("nonfinite JSON value: " + value)

    def number(value):
        parsed = float(value)
        require(math.isfinite(parsed), "nonfinite JSON number")
        return parsed

    value = json.loads(raw.decode("utf-8", errors="strict"),
                       object_pairs_hook=pairs, parse_constant=nonfinite, parse_float=number)
    require(type(value) is dict, "top-level JSON object required")
    return value


def module_from_bytes(name, path, raw):
    module = types.ModuleType(name)
    module.__file__ = str(path)
    sys.modules[name] = module
    exec(compile(raw, str(path), "exec"), module.__dict__)
    return module


def literal(raw, name):
    tree = ast.parse(raw.decode("utf-8"))
    declarations = [node for node in tree.body if isinstance(node, ast.Assign) and
                    len(node.targets) == 1 and isinstance(node.targets[0], ast.Name) and
                    node.targets[0].id == name]
    require(len(declarations) == 1, "one literal documentation binding required: " + name)
    declaration = declarations[0]
    for node in ast.walk(tree):
        if isinstance(node, ast.Name) and node.id == name and isinstance(node.ctx, (ast.Store, ast.Del)):
            require(node is declaration.targets[0], "additional documentation binding: " + name)
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef, ast.ExceptHandler)):
            require(node.name != name, "additional named documentation binding: " + name)
        if isinstance(node, ast.arg):
            require(node.arg != name, "shadowed documentation binding: " + name)
        if isinstance(node, ast.alias):
            require(node.name != "*" and (node.asname or node.name.split(".")[0]) != name,
                    "import may replace documentation binding: " + name)
        if isinstance(node, (ast.MatchAs, ast.MatchStar)):
            require(node.name != name, "pattern may replace documentation binding: " + name)
        if isinstance(node, ast.MatchMapping):
            require(node.rest != name, "pattern may replace documentation binding: " + name)
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Name):
            require(node.func.id not in ("exec", "eval", "globals", "locals", "vars"),
                    "dynamic namespace prevents literal documentation binding proof")
    return ast.literal_eval(declaration.value)


class Audit:
    def __init__(self, owner, budget, output):
        self.owner, self.budget, self.output = owner, budget, output
        self.number, self.final = 0, False
        self.env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        self.env.update(PYTHONDONTWRITEBYTECODE="1", GIT_OPTIONAL_LOCKS="0",
                        GIT_NO_REPLACE_OBJECTS="1", GIT_TERMINAL_PROMPT="0",
                        GIT_NO_LAZY_FETCH="1", GOTOOLCHAIN="local")

    def command(self, argv, cwd, seconds=15):
        self.number += 1
        name = "%03d" % self.number
        directory = self.output / "commands"

        def monitor():
            for stream in ("stdout", "stderr"):
                path = directory / (name + "." + stream + ".original")
                require(not path.exists() or path.stat().st_size <= MAX_STREAM,
                        "process stream exceeds capture bound")

        row = self.owner.run_owned([str(x) for x in argv], cwd=str(cwd), env=self.env,
            output=directory, name=name, budget=self.budget, seconds=seconds,
            monitor=monitor, post_reserve=0 if self.final else None)
        self.owner.require_success(row)
        # A process can emit its last stderr burst after monitor() and before
        # poll() reports exit. Apply the same bound to both terminal streams.
        read_regular(directory / (name + ".stderr.original"), MAX_STREAM)
        return read_regular(directory / (name + ".stdout.original"), MAX_STREAM)

    def git(self, root, *args):
        return self.command(["git", "--no-replace-objects", "--no-optional-locks",
                             "-c", "core.fsmonitor=false", "-C", root, *args], root)

    def snapshot(self, root, commit, origin):
        self.budget.check()
        require(root.is_dir() and (root / ".git").is_dir() and
                not (root / ".git").is_symlink(), "ordinary checkout required")
        require(not os.path.lexists(root / ".git/objects/info/alternates"),
                "borrowed object store is not allowed")
        require(self.git(root, "rev-parse", "--show-toplevel").decode().strip() == str(root),
                "source top-level mismatch")
        require(self.git(root, "rev-parse", "HEAD").decode().strip() == commit,
                "source HEAD does not match explicit immutable pin")
        require(self.git(root, "remote", "get-url", "origin").decode().strip() == origin,
                "source origin mismatch")
        require(not self.git(root, "status", "--porcelain=v1", "--untracked-files=all",
                             "--ignored=matching"), "source has tracked/untracked/ignored changes")
        flags = self.git(root, "ls-files", "-v", "-z")
        require(all(row.startswith(b"H ") for row in flags.split(b"\0") if row),
                "hidden/skip-worktree index flags are forbidden")
        stage = self.git(root, "ls-files", "--stage", "-z")
        tree_raw = self.git(root, "ls-tree", "-r", "-z", "--full-tree", commit)
        indexed, committed = {}, {}
        for row in stage.split(b"\0"):
            if row:
                info, name = row.split(b"\t", 1)
                mode, blob, number = info.decode("ascii").split()
                require(number == "0", "unmerged index")
                indexed[name] = (mode, blob)
        for row in tree_raw.split(b"\0"):
            if row:
                info, name = row.split(b"\t", 1)
                mode, kind, blob = info.decode("ascii").split()
                require(kind == "blob", "submodules/non-blob entries need separate source review")
                committed[name] = (mode, blob)
        require(indexed and indexed == committed, "index differs from pinned commit tree")
        files = {}
        for raw_name, (mode, blob) in sorted(committed.items()):
            self.budget.check()
            name = raw_name.decode("utf-8", errors="strict")
            relative = PurePosixPath(name)
            require(not relative.is_absolute() and ".." not in relative.parts,
                    "unsafe tracked source path")
            path = root.joinpath(*relative.parts)
            require(path.parent.resolve() == path.parent, "tracked parent is a symbolic link")
            if mode == "120000":
                require(path.is_symlink(), "tracked link was replaced")
                raw = os.readlink(path).encode("utf-8")
            else:
                require(mode in ("100644", "100755"), "unsupported tracked source mode")
                raw = read_regular(path)
                require(bool(path.stat().st_mode & stat.S_IXUSR) == (mode == "100755"),
                        "tracked executable mode differs")
            actual = hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()
            require(actual == blob, "physical source differs from pinned blob: " + name)
            files[name] = {"bytes": len(raw), "sha256": sha256(raw), "gitBlob": blob, "mode": mode}
        return {"path": str(root), "commit": commit, "origin": origin,
                "tree": self.git(root, "rev-parse", commit + "^{tree}").decode().strip(),
                "indexSha256": sha256(stage), "flagsSha256": sha256(flags), "files": files}


def tracked_bytes(root, snapshot, relative):
    witness = snapshot["files"].get(relative)
    require(witness is not None and witness["mode"] in ("100644", "100755"),
            "required source is not a tracked regular file: " + relative)
    raw = read_regular(root / relative)
    require(len(raw) == witness["bytes"] and sha256(raw) == witness["sha256"],
            "tracked source changed since inspection: " + relative)
    return raw


def verify_documentation(source, source_state, docs, docs_state, compiler_commit, caps):
    smoke = tracked_bytes(docs, docs_state, "scripts/smoke_test_snippets.py")
    verifier = tracked_bytes(docs, docs_state, "scripts/verify_generated_reference.py")
    require(literal(smoke, "PINNED_CHERRI_COMMIT") == compiler_commit and
            literal(verifier, "COMPILER_SHA") == compiler_commit and
            literal(smoke, "PINNED_CHERRI_REPO") == COMPILER_REPO,
            "both documentation producer pins must identify exact S")
    bindings = {}
    for label, source_path, docs_path, frontmatter_name in (
            ("actions", "docs/language-v2/actions-reference.md", "fork-language/actions.md", "FRONTMATTER"),
            ("triggers", "docs/language-v2/triggers-reference.md", "fork-language/triggers.md", "TRIGGER_FRONTMATTER")):
        canonical_source = tracked_bytes(source, source_state, source_path)
        published_source = tracked_bytes(docs, docs_state, docs_path)
        frontmatter = literal(verifier, frontmatter_name)
        require(type(frontmatter) is bytes and frontmatter and
                published_source == frontmatter + canonical_source,
                "documentation reference bytes do not equal committed S: " + label)
        bindings[label] = {"sourcePath": source_path, "docsPath": docs_path,
                           "referenceSha256": sha256(canonical_source),
                           "frontmatterSha256": sha256(frontmatter)}
        checks = (("Schema Fingerprint", "schemaFingerprint", True),
                  ("Compiler Macro Fingerprint", "macroFingerprint", True)) if label == "actions" else (
                  ("Trigger Fingerprint", "triggerFingerprint", False),)
        for title, key, quoted in checks:
            require(type(caps.get(key)) is str and HEX64.fullmatch(caps[key]),
                    "missing capability fingerprint: " + key)
            quote = "`" if quoted else ""
            observed = re.findall(r"^\*\*" + re.escape(title) + r":\*\* " +
                                  quote + r"([0-9a-f]{64})" + quote + r" *$",
                                  canonical_source.decode("utf-8"), re.MULTILINE)
            require(observed == [caps[key]], "reference/capability fingerprint differs: " + key)
    return bindings


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("consumer-source", "compiler-source", "docs", "compiler", "go",
                 "process-owner-library", "output-dir"):
        parser.add_argument("--" + name, type=Path, required=True)
    for name in ("consumer-commit", "compiler-commit", "docs-commit", "compiler-sha256", "skill-version"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--native-architecture", choices=("arm64", "amd64"), default="arm64",
                        help="Required native host and compiler architecture (default: arm64); never a cross-build override")
    args = parser.parse_args()
    require(sys.platform == "linux" and Path("/proc").is_dir(),
            "reviewed process observer requires Linux; no Apple/signing execution")
    for commit in (args.consumer_commit, args.compiler_commit, args.docs_commit):
        require(HEX40.fullmatch(commit), "complete immutable commit required")
    require(HEX64.fullmatch(args.compiler_sha256), "explicit compiler artifact SHA256 required")
    require(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9.+-]{0,127}", args.skill_version),
            "explicit root-selected Skill version required")
    roots = {"compiler": physical(args.compiler_source), "docs": physical(args.docs),
             "consumerBase": physical(args.consumer_source)}
    selections = {"compiler": (args.compiler_commit, COMPILER_REPO),
                  "docs": (args.docs_commit, DOCS_REPO),
                  "consumerBase": (args.consumer_commit, COMPILER_REPO)}
    output = physical(args.output_dir)
    require(not os.path.lexists(output) and output.parent.is_dir(), "new external output directory required")
    for root in roots.values():
        require(output != root and not output.is_relative_to(root) and not root.is_relative_to(output),
                "output must be separate from every input checkout")
    compiler, go, helper = physical(args.compiler), physical(args.go), physical(args.process_owner_library)
    helper_raw = read_regular(helper, 128 * 1024)
    require(sha256(helper_raw) == OWNER_SHA256, "retained process-owner helper differs from reviewed bytes")
    owner = module_from_bytes("consumer_manifest_owned_process", helper, helper_raw)
    output.mkdir(mode=0o700)
    (output / "commands").mkdir(mode=0o700)
    (output / "runtime").mkdir(mode=0o700)
    owner.original(output / "proposal-source.original.py", read_regular(Path(__file__)))
    owner.original(output / "process-owner.original.py", helper_raw)
    before, after, error = {}, {}, None
    manifest_raw = proposed = identity = documentation = None
    result = {"schema": "cherri-consumer-manifest-proposal/1", "status": "FAILED",
              "scope": "Source/capability/documentation binding and proposal only; no acceptance or installation.",
              "wholeSeconds": WHOLE_SECONDS, "releaseAcceptance": False, "finalSkillCommit": None,
              "nativeArchitecture": args.native_architecture}
    with owner.WholeBudget(WHOLE_SECONDS, cleanup_seconds=CLEANUP_SECONDS,
                           final_reserve=FINAL_RESERVE) as budget:
        audit = Audit(owner, budget, output)
        try:
            for role, root in roots.items():
                before[role] = audit.snapshot(root, *selections[role])
                owner.original(output / (role + "-before.original.json"), before[role])
            raw = tracked_bytes(roots["consumerBase"], before["consumerBase"], PACKAGE_HELPER)
            package = module_from_bytes("consumer_manifest_package_skill", roots["consumerBase"] / PACKAGE_HELPER, raw)
            owner.original(output / "package_skill.original.py", raw)
            # Preserve the existing inspector and parser; supervise its sole metadata command.
            def observed_checked(argv, cwd=None):
                require(len(argv) == 4 and argv[:3] == [str(go), "version", "-m"],
                        "binary inspector attempted an unexpected command")
                return audit.command(argv, output)
            package.checked = observed_checked
            compiler_before, go_before = read_regular(compiler), read_regular(go)
            require(sha256(compiler_before) == args.compiler_sha256, "compiler bytes differ from explicit artifact pin")
            original_tempfile = package.tempfile

            def owned_inspection_directory(*, prefix):
                return original_tempfile.TemporaryDirectory(prefix=prefix, dir=output / "runtime")

            # Change only the inspector's temporary-directory factory, not the
            # shared tempfile module or the established metadata parser. Ambient
            # TMPDIR must never create transient files inside an input checkout.
            package.tempfile = types.SimpleNamespace(TemporaryDirectory=owned_inspection_directory)
            try:
                binary, identity = package.inspect_binary(compiler, args.compiler_commit, str(go))
            finally:
                package.tempfile = original_tempfile
            require(binary == compiler_before, "compiler changed during metadata inspection")
            host_arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
            require(identity["goos"] == "linux" and identity["goarch"] == host_arch == args.native_architecture,
                    "capabilities and the committed compiler pin require the selected native Linux " +
                    args.native_architecture + " source build")
            snapshot = output / "runtime/cherri"
            owner.original(snapshot, binary)
            snapshot.chmod(0o500)
            caps_raw = audit.command([snapshot, "--capabilities-json"], output / "runtime", seconds=30)
            caps_command = "%03d" % audit.number
            caps = strict_object(caps_raw)
            manifest_raw = tracked_bytes(roots["consumerBase"], before["consumerBase"], MANIFEST)
            manifest = strict_object(manifest_raw)
            require(manifest.get("compilerRepo") == COMPILER_REPO and manifest.get("docsRepo") == DOCS_REPO,
                    "base manifest names noncanonical repositories")
            for key in ("compilerCommit", "docsCommit"):
                require(type(manifest.get(key)) is str and HEX40.fullmatch(manifest[key]),
                        "base manifest has a nonimmutable pin")
            for key in FIELDS:
                require(type(caps.get(key)) is str and caps[key], "missing capability field: " + key)
                if key.endswith("Fingerprint"):
                    require(HEX64.fullmatch(caps[key]), "invalid capability fingerprint: " + key)
            require(caps["codecFingerprint"] != caps["schemaFingerprint"],
                    "schema and codec fingerprint roles must remain separate")
            expected_protocol = manifest.get("protocolVersion", "1.0")
            require(type(expected_protocol) is str and expected_protocol and
                    caps.get("protocolVersion") == expected_protocol,
                    "protocol change requires consumer-contract review")
            documentation = verify_documentation(roots["compiler"], before["compiler"],
                roots["docs"], before["docs"], args.compiler_commit, caps)
            proposed = dict(manifest)
            proposed.update({field: caps[field] for field in FIELDS})
            proposed.update(compilerCommit=args.compiler_commit, docsCommit=args.docs_commit,
                            skillVersion=args.skill_version, compilerBinarySHA256=identity["sha256"])
            require(read_regular(snapshot) == binary, "executed compiler snapshot changed")
            require(read_regular(compiler) == compiler_before and read_regular(go) == go_before and
                    read_regular(helper) == helper_raw, "input compiler/tool/helper changed")
        except BaseException as exc:
            error = {"type": type(exc).__name__, "message": str(exc)}
        finally:
            with budget.finalizing():
                audit.final = True
                try:
                    for role, root in roots.items():
                        after[role] = audit.snapshot(root, *selections[role])
                        owner.original(output / (role + "-after.original.json"), after[role])
                    require(before == after, "input source changed during proposal capture")
                except BaseException as exc:
                    result["finalSourceError"] = {"type": type(exc).__name__, "message": str(exc)}
                    error = error or result["finalSourceError"]
        # Source cleanup may defer cancellation. Proposal and success writes
        # occur outside that context so pending/new cancellation cannot succeed.
        if error is None:
            try:
                budget.check()
                require(read_regular(compiler) == compiler_before and read_regular(go) == go_before and
                        read_regular(helper) == helper_raw and read_regular(snapshot) == binary,
                        "compiler/tool/helper changed during final source inspection")
                proposal_raw = canonical(proposed)
                patch = "".join(difflib.unified_diff(manifest_raw.decode().splitlines(True),
                    proposal_raw.decode().splitlines(True), fromfile="a/" + MANIFEST,
                    tofile="b/" + MANIFEST)).encode()
                result["manifestProposal"] = owner.original(output / "compatibility-manifest.proposed.json", proposal_raw)
                result["patchProposal"] = owner.original(output / "compatibility-manifest.proposed.patch", patch)
                budget.check()
                result.update(status="PROPOSAL_CAPTURED_NO_RELEASE_ACCEPTANCE", compiler=identity,
                              documentation=documentation,
                              capabilities={"command": caps_command, "bytes": len(caps_raw),
                                            "sha256": sha256(caps_raw)},
                              goSha256=sha256(go_before), processOwnerSha256=OWNER_SHA256,
                              consumerBaseCommit=args.consumer_commit,
                              compilerCommit=args.compiler_commit, docsCommit=args.docs_commit,
                              sourcesUnchanged=True)
            except BaseException as exc:
                error = {"type": type(exc).__name__, "message": str(exc)}
        if error is not None:
            result.update(status="FAILED", error=error)
        result.update(commands=audit.number, finishedAt=owner.utc())
        if error is None:
            budget.check()
            owner.original(output / "result.original.json", result)
            budget.check()
        else:
            # Failure evidence can be retained during cancellation; it never
            # emits a proposal or grants a successful terminal result.
            with budget.finalizing():
                owner.original(output / "result.original.json", result)
    print(json.dumps({key: result[key] for key in ("status", "releaseAcceptance", "finalSkillCommit")}, sort_keys=True))
    return 0 if result["status"] == "PROPOSAL_CAPTURED_NO_RELEASE_ACCEPTANCE" else 1


if __name__ == "__main__":
    raise SystemExit(main())
