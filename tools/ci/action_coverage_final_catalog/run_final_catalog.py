"""Qualify the fixed final catalog source with original project builds and consumer checks."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import platform
import re
import shutil
import stat
import sys

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
CONTRACT = json.loads((HERE / "final-catalog-contract.json").read_text())
SOURCE = "add4dc78a3e36ac70187e8e857dcb1ad8837f834"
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
               "contractSHA256": digest(HERE / "final-catalog-contract.json"),
               "appleRuntimeExecution": "NOT_RUN", "scope": "Final compiler/migrator source identity and focused original consumer checks only; no Apple/native/installed consumer or release acceptance"}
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
            binary = output / "cherri-final"
            migrator = output / "cherri-migrate-final"
            command("compiler-build", ["go", "build", "-mod=readonly", "-buildvcs=true", "-p", "2", "-o", str(binary), "."], seconds=300)
            command("migrator-build", ["go", "build", "-mod=readonly", "-buildvcs=true", "-p", "2", "-o", str(migrator), "./cmd/cherri-migrate"], seconds=180)
            receipt["binaries"] = {}
            for role, path in [("compiler", binary), ("migrator", migrator)]:
                metadata = command(role + "-vcs", ["go", "version", "-m", str(path)]).decode()
                for key, expected in [("vcs.revision", SOURCE), ("vcs.modified", "false"), ("GOOS", "linux"), ("GOARCH", "amd64")]:
                    values = re.findall(r"^\s*build\s+" + re.escape(key) + r"=(\S+)\s*$", metadata, re.MULTILINE)
                    require(values == [expected], "EXACT_CLEAN_BINARY_IDENTITY:" + role + ":" + key)
                require(metadata.splitlines()[0].endswith(": go1.24.13"), "EXACT_BINARY_GO_VERSION:" + role)
                receipt["binaries"][role] = {"artifact": path.name, "bytes": path.stat().st_size,
                    "sha256": digest(path), "sourceCommit": SOURCE, "sourceModified": False,
                    "goos": "linux", "goarch": "amd64", "goVersion": "go1.24.13"}
            catalog_bytes = command("catalog", [str(binary), "--actions-json"])
            catalog = json.loads(catalog_bytes)
            require(catalog.get("ok") is True and type(catalog.get("count")) is int and isinstance(catalog.get("actions"), list), "ORIGINAL_CATALOG_SHAPE")
            require(catalog["count"] == len(catalog["actions"]) == CONTRACT["expectedCatalogCount"], "EXACT_FINAL_CATALOG_COUNT")
            require(hashlib.sha256(catalog_bytes).hexdigest() == CONTRACT["expectedCatalogSHA256"], "EXACT_ORIGINAL_GENERATION_CATALOG_BYTES")
            names = [row["name"] for row in catalog["actions"]]
            require(len(names) == len(set(names)) and all(isinstance(name, str) and name for name in names), "UNIQUE_NONEMPTY_CATALOG_NAMES")
            receipt["catalog"] = {"entries": catalog["count"], "bytes": len(catalog_bytes),
                "sha256": hashlib.sha256(catalog_bytes).hexdigest(),
                "namedCallables": sum(not row.get("compilerConstruct", False) for row in catalog["actions"]),
                "compilerConstructs": sum(bool(row.get("compilerConstruct", False)) for row in catalog["actions"]),
                "distinctIdentifierStrings": len({row["shortcutIdentifier"] for row in catalog["actions"]})}
            capabilities_bytes = command("capabilities", [str(binary), "--capabilities-json"])
            capabilities = json.loads(capabilities_bytes)
            require(capabilities["actionCount"] == CONTRACT["expectedCatalogCount"] and
                    capabilities["schemaFingerprint"] == CONTRACT["expectedSchemaFingerprint"], "FINAL_CAPABILITIES_SCHEMA_BINDING")
            receipt["capabilities"] = {"bytes": len(capabilities_bytes),
                "sha256": hashlib.sha256(capabilities_bytes).hexdigest(),
                "schemaFingerprint": capabilities["schemaFingerprint"],
                "actionCount": capabilities["actionCount"]}
            command("schema-verify", ["go", "run", "-mod=readonly", "-p", "2", "./tools/language-schema",
                str(output / "catalog.stdout.original"), str(source / "internal/language/schema/generated_registry.go"), "--verify-generated"], seconds=120)
            command("docs-verify", ["go", "run", "-mod=readonly", "-p", "2", "./tools/language-docs",
                "--check", str(source / "docs/language-v2/actions-reference.md")], seconds=120)
            command("provider-verify", [sys.executable, "-B", str(source / "ios/scripts/build_actions_provider_catalog.py"),
                "--output", str(source / "ios/CherriApp/Resources/Actions/actions-provider-catalog.json"), "--verify-output"], seconds=60)
            go_bytes = command("consumer-tests", ["go", "test", "-mod=readonly", "-p", "2", "-json",
                "-count=1", "-timeout=180s", "-run", CONTRACT["goSelector"], "."], seconds=240)
            events = [json.loads(line) for line in go_bytes.decode().splitlines() if line]
            require(not any(event.get("Action") in ("fail", "skip") for event in events), "NO_FAILED_OR_SKIPPED_GO_TESTS")
            started = [event["Test"] for event in events if event.get("Action") == "run" and event.get("Test")]
            passed = [event["Test"] for event in events if event.get("Action") == "pass" and event.get("Test")]
            require(len(started) == len(set(started)) == len(passed) == len(set(passed)) == 13 and
                    set(started) == set(passed) == set(CONTRACT["expectedGoNamedNames"]), "EXACT_GO_TEST_IDENTITIES")
            require(all(event.get("Package") == CONTRACT["package"] for event in events if event.get("Test")), "EXACT_GO_PACKAGE")
            require(sum(event.get("Action") == "pass" and not event.get("Test") for event in events) == 1, "ONE_GO_PACKAGE_PASS")
            leaves = {name for name in started if not any(other.startswith(name + "/") for other in started)}
            require(leaves == set(CONTRACT["expectedGoLeafNames"]) and
                    set(started) - leaves == set(CONTRACT["expectedGoParentNames"]), "EXACT_GO_LEAF_AND_PARENT_IDENTITIES")
            receipt["consumerTests"] = {"namedPasses": len(passed), "leafPasses": len(leaves),
                "parentPasses": len(started) - len(leaves), "failures": 0, "skips": 0, "names": sorted(passed)}
            command("provider-tests", [sys.executable, "-B", str(source / CONTRACT["providerTestPath"]), "-v"], seconds=60)
            unittest_text = (output / "provider-tests.stderr.original").read_text()
            matches = re.findall(r"^(test_[A-Za-z0-9_]+) \((__main__\.[A-Za-z0-9_.]+)\) \.\.\. ok$", unittest_text, re.MULTILINE)
            require(len(matches) == 12 and len({name for name, _ in matches}) == 12 and
                    {name for name, _ in matches} == set(CONTRACT["expectedProviderMethods"]), "EXACT_PROVIDER_METHOD_IDENTITIES")
            for name, identity in matches:
                require(identity in ("__main__." + CONTRACT["providerTestClass"],
                    "__main__." + CONTRACT["providerTestClass"] + "." + name), "EXACT_PROVIDER_CLASS")
            require(re.search(r"^Ran 12 tests in [0-9.]+s$", unittest_text, re.MULTILINE) and
                    unittest_text.rstrip().endswith("\nOK") and
                    not re.search(r"^(FAIL|ERROR|FAILED|OK \()", unittest_text, re.MULTILINE), "EXACT_PROVIDER_SUCCESS_SUMMARY")
            receipt["providerTests"] = {"passedMethods": 12, "failures": 0, "skips": 0,
                "methods": sorted(name for name, _ in matches)}
            for relative, pin in CONTRACT["generatedProducts"].items():
                require(digest(source / relative) == pin, "GENERATED_PRODUCT_CHANGED:" + relative)
            receipt["productTestInvocations"] = {"go": 1, "pythonProvider": 1}
            receipt["documentationAndSkillPackaging"] = "SEPARATE_D3_C3_BINDING_REQUIRED"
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
                      "catalog": receipt.get("catalog"), "binaries": receipt.get("binaries"), "consumerTests": receipt.get("consumerTests"), "providerTests": receipt.get("providerTests"), "error": failed}))
    return 0 if failed is None else 1

if __name__ == "__main__":
    raise SystemExit(main())
