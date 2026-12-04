"""Generate the fixed integrated source artifacts with original project producers."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import platform
import shutil
import stat
import sys

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
CONTRACT = json.loads((HERE / "catalog-generation-contract.json").read_text())
SOURCE = "63a5d4791ee1ccad32a22145343b2f5e5c582816"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def require(value, message):
    if not value:
        raise RuntimeError(message)

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    source = args.source.resolve(strict=True)
    output = args.output.resolve()
    require(platform.system() == "Linux" and platform.machine() == "x86_64", "LINUX_AMD64_REQUIRED")
    require(CONTRACT["sourceCommit"] == SOURCE, "FIXED_SOURCE_CONTRACT")
    require(source != HERE and source not in output.parents and not output.exists(), "FRESH_EXTERNAL_OUTPUT_REQUIRED")
    require((source / ".git").is_dir() and not (source / ".git/objects/info/alternates").exists(), "ORDINARY_INDEPENDENT_GIT_REQUIRED")
    helper_path = source / CONTRACT["originalProcessHelper"]["path"]
    require(digest(helper_path) == HELPER_SHA == CONTRACT["originalProcessHelper"]["sha256"], "ORIGINAL_PROCESS_HELPER_REQUIRED")
    spec = importlib.util.spec_from_file_location("original_owned_source_process", helper_path)
    owner = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(owner)
    output.mkdir(parents=True)
    receipt = {"formatVersion": 1, "status": "STARTED", "sourceCommit": SOURCE,
               "startedAt": owner.utc(), "contract": CONTRACT, "processes": [],
               "workflow": {key: os.environ.get(key) for key in
                   ("GITHUB_RUN_ID", "GITHUB_RUN_ATTEMPT", "GITHUB_SHA", "GITHUB_REF", "GITHUB_WORKFLOW_REF")},
               "controllerSHA256": digest(Path(__file__)),
               "contractSHA256": digest(HERE / "catalog-generation-contract.json"),
               "appleRuntimeExecution": "NOT_RUN", "scope": "Original catalog/schema/docs/provider generation only; no tests, final compiler identity, installed consumer or release acceptance"}
    env = dict(os.environ)
    for key in ("GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_REPLACE_REF_BASE", "GOFLAGS", "GOOS", "GOARCH", "GOWORK", "GOENV"):
        env.pop(key, None)
    env.update(GOMAXPROCS="2", GOTOOLCHAIN="local", GOWORK="off", GOENV="off",
               GIT_NO_REPLACE_OBJECTS="1", PYTHONDONTWRITEBYTECODE="1")
    failed = None
    with owner.WholeBudget(900, cleanup_seconds=8, final_reserve=35) as budget:
        def command(name, argv, seconds=30):
            row = owner.run_owned(argv, cwd=source, env=env, output=output,
                                  name=name, budget=budget, seconds=seconds)
            receipt["processes"].append(row)
            owner.require_success(row)
            return (output / (name + ".stdout.original")).read_bytes()
        def git(name, *argv):
            return command(name, ["git", "--no-replace-objects", *argv])
        def snapshot(label):
            require(git(label + "-head", "rev-parse", "HEAD").decode().strip() == SOURCE, "SOURCE_HEAD_CHANGED")
            require(git(label + "-commit-tree", "rev-parse", "HEAD^{tree}").decode().strip() == CONTRACT["sourceTree"], "SOURCE_TREE_CHANGED")
            require(not git(label + "-status", "status", "--porcelain=v1", "--untracked-files=all", "--ignored=matching"), "SOURCE_NOT_CLEAN")
            index_raw = git(label + "-index", "ls-files", "--stage", "-z")
            tree_raw = git(label + "-tree", "ls-tree", "-r", "-z", "HEAD")
            index = {}
            for record in index_raw.split(b"\0"):
                if not record:
                    continue
                fields, raw_path = record.split(b"\t", 1)
                mode, blob, stage = fields.decode().split()
                require(stage == "0", "UNMERGED_INDEX")
                index[os.fsdecode(raw_path)] = (mode, blob)
            tree = {}
            for record in tree_raw.split(b"\0"):
                if not record:
                    continue
                fields, raw_path = record.split(b"\t", 1)
                mode, kind, blob = fields.decode().split()
                require(kind == "blob", "FULL_BLOB_TREE_REQUIRED")
                tree[os.fsdecode(raw_path)] = (mode, blob)
            require(index == tree and index, "EXACT_COMMIT_INDEX_REQUIRED")
            flags = git(label + "-index-flags", "ls-files", "-v", "-z").split(b"\0")
            require(all(not item or item.startswith(b"H ") for item in flags), "NO_SPARSE_OR_ASSUMED_SOURCE")
            rows = []
            for relative, (mode, blob) in sorted(index.items()):
                budget.check(reserve=25)
                path = source / relative
                info = path.lstat()
                if mode == "120000":
                    require(stat.S_ISLNK(info.st_mode), "SYMLINK_MODE_CHANGED:" + relative)
                    raw = os.fsencode(os.readlink(path))
                else:
                    require(mode in ("100644", "100755") and stat.S_ISREG(info.st_mode), "PHYSICAL_FILE_REQUIRED:" + relative)
                    require(bool(info.st_mode & 0o111) == (mode == "100755"), "FILE_MODE_CHANGED:" + relative)
                    raw = path.read_bytes()
                require(hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest() == blob, "GIT_BLOB_MISMATCH:" + relative)
                rows.append({"path": relative, "mode": mode, "blob": blob,
                             "bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()})
            owner.original(output / (label + "-source.original.json"), rows)
            return rows
        before = None
        try:
            receipt["freeBytesBefore"] = shutil.disk_usage(source).free
            require(receipt["freeBytesBefore"] >= 2147483648, "UNCHANGED_2_GIB_ADMISSION_FLOOR")
            before = snapshot("before")
            for relative, sha in CONTRACT["sourceSHA256"].items():
                require(digest(source / relative) == sha, "FROZEN_SOURCE_CHANGED:" + relative)
            receipt["goVersion"] = command("go-version", ["go", "version"]).decode().strip()
            require(receipt["goVersion"] == "go version go1.24.13 linux/amd64", "EXACT_GO_VERSION_REQUIRED")
            require(command("go-platform", ["go", "env", "GOOS", "GOARCH"]).decode() == "linux\namd64\n", "GO_TARGET_PLATFORM")
            for item in CONTRACT["originalGenerators"]:
                require(digest(source / item["path"]) == item["sha256"], "ORIGINAL_GENERATOR_CHANGED:" + item["path"])
            binary = output / "cherri-bootstrap"
            command("bootstrap-build", ["go", "build", "-mod=readonly", "-p", "2", "-o", str(binary), "."], seconds=300)
            catalog_bytes = command("catalog", [str(binary), "--actions-json"])
            catalog = json.loads(catalog_bytes)
            require(catalog.get("ok") is True and type(catalog.get("count")) is int and isinstance(catalog.get("actions"), list), "ORIGINAL_CATALOG_SHAPE")
            require(catalog["count"] == len(catalog["actions"]) == CONTRACT["expectedCatalogCount"], "EXACT_SOURCE_COHORT_CATALOG_COUNT")
            names = [row["name"] for row in catalog["actions"]]
            require(len(names) == len(set(names)) and all(isinstance(name, str) and name for name in names), "UNIQUE_NONEMPTY_CATALOG_NAMES")
            require(set(CONTRACT["requiredCallables"]).issubset(names), "NEW_COHORT_CALLABLES_REQUIRED")
            receipt["catalog"] = {"entries": catalog["count"], "bytes": len(catalog_bytes),
                                  "sha256": hashlib.sha256(catalog_bytes).hexdigest(),
                                  "namedCallables": sum(not row.get("compilerConstruct", False) for row in catalog["actions"]),
                                  "compilerConstructs": sum(bool(row.get("compilerConstruct", False)) for row in catalog["actions"]),
                                  "distinctIdentifierStrings": len({row["shortcutIdentifier"] for row in catalog["actions"]})}
            schema_copy = output / "generated_registry.go"
            catalog_path = output / "catalog.stdout.original"
            command("schema-generate", ["go", "run", "-mod=readonly", "-p", "2", "./tools/language-schema",
                str(catalog_path), str(schema_copy)], seconds=120)
            require(schema_copy.is_file() and schema_copy.stat().st_size > 0, "ORIGINAL_SCHEMA_REQUIRED")
            command("schema-verify", ["go", "run", "-mod=readonly", "-p", "2", "./tools/language-schema",
                str(catalog_path), str(schema_copy), "--verify-generated"], seconds=120)
            overlay = output / "overlay.json"
            owner.original(overlay, {"Replace": {str(source / "internal/language/schema/generated_registry.go"): str(schema_copy)}})
            reference = output / "actions-reference.md"
            command("docs-generate", ["go", "run", "-mod=readonly", "-p", "2", "-overlay=" + str(overlay),
                "./tools/language-docs", str(reference)], seconds=120)
            command("docs-verify", ["go", "run", "-mod=readonly", "-p", "2", "-overlay=" + str(overlay),
                "./tools/language-docs", "--check", str(reference)], seconds=120)
            provider = output / "actions-provider-catalog.json"
            generator = source / "ios/scripts/build_actions_provider_catalog.py"
            command("provider-generate", [sys.executable, "-B", str(generator), "--output", str(provider)], seconds=60)
            command("provider-verify", [sys.executable, "-B", str(generator), "--output", str(provider), "--verify-output"], seconds=60)
            receipt["generatedProducts"] = {
                relative: {"artifact": path.name, "bytes": path.stat().st_size, "sha256": digest(path)}
                for relative, path in [
                    ("internal/language/schema/generated_registry.go", schema_copy),
                    ("docs/language-v2/actions-reference.md", reference),
                    ("ios/CherriApp/Resources/Actions/actions-provider-catalog.json", provider)]
            }
            receipt["productTestInvocations"] = 0
            receipt["sourceApplication"] = "PENDING_ROOT_EXACT_ARTIFACT_INTAKE_AND_COMMIT"
        except BaseException as error:
            failed = {"type": type(error).__name__, "message": str(error)}
        finally:
            with budget.finalizing():
                try:
                    after = snapshot("after")
                    require(before is not None and before == after, "FULL_SOURCE_CHANGED")
                    require(digest(helper_path) == HELPER_SHA, "PROCESS_HELPER_CHANGED")
                    receipt["physicalSourceFiles"] = len(after)
                    receipt["sourceUnchanged"] = True
                except BaseException as error:
                    receipt["postSourceError"] = {"type": type(error).__name__, "message": str(error)}
                    failed = failed or receipt["postSourceError"]
                receipt["status"] = "PASS" if failed is None else "FAILED"
                receipt["error"] = failed
                receipt["finishedAt"] = owner.utc()
                receipt["freeBytesAfter"] = shutil.disk_usage(source).free
                receipt["artifacts"] = {p.name: {"bytes": p.stat().st_size, "sha256": digest(p)}
                                        for p in sorted(output.iterdir()) if p.is_file()}
                owner.original(output / "receipt.original.json", receipt)
    print(json.dumps({"status": receipt["status"], "sourceCommit": SOURCE,
                      "catalog": receipt.get("catalog"), "generatedProducts": receipt.get("generatedProducts"), "error": failed}))
    return 0 if failed is None else 1

if __name__ == "__main__":
    raise SystemExit(main())
