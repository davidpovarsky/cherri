"""NEW bounded child wrapper around the unchanged committed supplement collector.
The original Go stdout remains intact. Exact marker payload bytes are retained
only after the original collector validates all 14 parents, 456 events and
13 compiler exports. This grants no native or formal acceptance.
"""
from pathlib import Path, PurePosixPath
import hashlib
import importlib.util
import json
import os
import re
import stat
import sys
import time

START = time.monotonic()
SECONDS = 60
MAX_STREAM = 64 * 1024 * 1024
MAX_EXPORT = 16 * 1024 * 1024
SOURCE_PINS = {'build_profile.go': {'bytes': 6722, 'gitBlob': '43805c90e8fe388951491fef49915df33f35a7bb', 'mode': '100644', 'sha256': '5c7b65dd3ef50a3be1e3f375eb1858d02d1b12a09f223ef574b97654ee08bf7e'}, 'language_emit_adapter.go': {'bytes': 17942, 'gitBlob': '06ec52e4b893060f6d847b5e6900a55bb7bd878a', 'mode': '100644', 'sha256': 'f42cdf1c287bd646575c5852c170f0c5aebe57885e70c9fcfa8246ffa8b48d30'}, 'p15_binding_defaults_acceptance_test.go': {'bytes': 24264, 'gitBlob': '80cd7b248bee84d5865046ddfd92d2c97aa587ce', 'mode': '100644', 'sha256': '284b630f0745d668e24d3a1fe43789116430ffd84ca547ed25e2518d03655c7b'}, 'p15_brg15_joined_transport_test.go': {'bytes': 12747, 'gitBlob': '559d4d67bf4f2943fb7a9d5e16cd11d845b01cfa', 'mode': '100644', 'sha256': '9057c6665be907cbedc3de764a3dac1da949c094cce01ddef1489c356510f0f8'}, 'p15_call_order_test.go': {'bytes': 14891, 'gitBlob': '48981bc70c601c92a344bc729b2ee8ba8d7fa74c', 'mode': '100644', 'sha256': '4dfe0da5d869269c435933f622423a47b74d02c6ff5667f7b40a8211b0d17c06'}, 'p15_combined_capture_order_test.go': {'bytes': 6662, 'gitBlob': '90f1b6e8742b8519cccf53bae9b9ba212270fdad', 'mode': '100644', 'sha256': 'fe02afec08c09da39d637893829670754840d7d612a8ed02167e89652c362ec6'}, 'p15_combined_value_blocks_test.go': {'bytes': 47118, 'gitBlob': '6761f5cd08dfbd85a6792c87adb16892c3de767b', 'mode': '100644', 'sha256': 'a9b66e07efb04d9335eefd52c0b41893fc48bec9c2896bad7a037c5d50f2978b'}, 'p15_function_transport_strict_oracle_test.go': {'bytes': 10330, 'gitBlob': '42e70169dfdb546f4eb6cb131c8aff154d86134d', 'mode': '100644', 'sha256': '0ed0e1043897ffc818e1db5d83e77f292cf3fc0cb8c191c75d9fe12ced646e1c'}, 'p15_native_complete_supplement_export_test.go': {'bytes': 32755, 'gitBlob': 'd17ed1213167b3130112ee9693934009a7f2fcd3', 'mode': '100644', 'sha256': 'bab37454d092756a332309946f10e93d24cab4f140092c756d343a8816c6b48f'}, 'p15_rp26_caller_input_void_test.go': {'bytes': 9956, 'gitBlob': '059145ca9c7f2f1fcdc01d2789f3bb625d73da38', 'mode': '100644', 'sha256': '982b9e94e4870fd40b08f378ba3b4a8e48f195259b449d0efe6a391069d9e363'}, 'p15_short_circuit_test.go': {'bytes': 7186, 'gitBlob': 'c4bc4c88b025502194f9230073541578d294b338', 'mode': '100644', 'sha256': '0ce9802e470d8a1b0e7f116294bfadaf21e2d311374225e2ecc78437e027bbe5'}, 'p15_typed_capture_acceptance_test.go': {'bytes': 15611, 'gitBlob': '5f24ff62fb278ad12b322944d22e3fabf9c745b0', 'mode': '100644', 'sha256': '74f1f2bfa24ff273c1a29ad343cdbb8e5e173f7fcb37f76af3b7a28c26322474'}, 'tests/language-v2/rp26-partial-marker-inputs.json': {'bytes': 1724, 'gitBlob': '58bbe684a1477275c9a0dc381351f85c41a2ee20', 'mode': '100644', 'sha256': 'daaf59cfe0961598548c8d6f7756cd9adb1f118b0161e029ab337b6c8dbd8433'}, 'tests/language-v2/v2-brg14-value-block-return.cherri': {'bytes': 388, 'gitBlob': '54060ad77e43a0b47c6bb547007500d947e5c3e7', 'mode': '100644', 'sha256': 'e4f14667ab4b2e03d9133c592d55fbd507b130d21b2c660484a944b12cb48ff0'}, 'tests/language-v2/v2-brg15-joined-transport.cherri': {'bytes': 811, 'gitBlob': '998eb7b2751c086cb0de2df2bfd10f6354acd894', 'mode': '100644', 'sha256': '47d8c52e5e9707ad9421cca1bd8c7b646ee5ebe32d535acd6dd001217985f697'}, 'tests/language-v2/v2-rp26-caller-input-void.cherri': {'bytes': 809, 'gitBlob': '20c15004ec28fadf4514f2eaaeda3b3432fca099', 'mode': '100644', 'sha256': '05468279cb487a100815d5eb0d4068b381a5958c6a19d90c6f8c1a46db41c10e'}, 'tests/runtime_poc/CherriBindingCapturePOC.cherri': {'bytes': 440, 'gitBlob': '2017e4e29ae2bb4caebd98d8cf24c0b0972fcdf2', 'mode': '100644', 'sha256': '4c649f8d53ed164b73a0324b7941999e5c9e849d28670655fafc13c87cee5558'}, 'tools/language-acceptance/capture_order_inventory.json': {'bytes': 23350, 'gitBlob': '6f6a91eec8fbae92d702a1d848f625da4ff8770b', 'mode': '100644', 'sha256': '1e673b16b6931a9db55e38a5312cf721f78540181caa3d536346374acaabeae0'}, 'tools/language-acceptance/combined_value_block_inventory.json': {'bytes': 40302, 'gitBlob': 'ca18ddb1469a54b9222e13b6f9117e7ac0c0532d', 'mode': '100644', 'sha256': '1cc374da1b70ac14e2c528bbfa146dceab37202fa343cde7298caa1cb4316e84'}, 'tools/language-acceptance/function_joined_scenarios_execution.go': {'bytes': 11621, 'gitBlob': '0c4a970199359161b5a826d92fa79de9019a42db', 'mode': '100644', 'sha256': '4343015b8a73079108f0b3467c4d9ea4c8079395b979c0a8938d9c65f0f35be5'}, 'tools/shortcuts-simulator-qa/native_complete_supplement_fixtures.py': {'bytes': 35624, 'gitBlob': '7979ad72c28d593cedea8a0b37f4e7b78b7978d5', 'mode': '100644', 'sha256': 'a8b464e73031837a15980ea09f92892d3dcd15d34dfd6c0e0b54ce5da03bf153'}, 'tools/shortcuts-simulator-qa/native_go_fixture_stream.py': {'bytes': 6395, 'gitBlob': '15c31830a0d0d28e31c2a9e5d331ab59e3b8a743', 'mode': '100644', 'sha256': '71b843d5272ff0bed52b2ad89674959c55e041d7b2c6b0e1ad72fe65071e02d2'}}
ROOTS = ['TestBackendRecovery10CaptureOrderNative', 'TestBackendRecovery10CaptureOrderUnit', 'TestBackendRecovery14ValueBlockReturnNative', 'TestBackendRecovery14ValueBlockReturnUnit', 'TestBackendRecovery15JoinedTransportNative', 'TestBackendRecovery15JoinedTransportUnit', 'TestBackendRecovery15LoweringFailurePropagation', 'TestP15NativeCompleteSupplementExportGuards', 'TestP15NativeCompleteSupplementFixtureExport', 'TestP15NativeValueBlockClipboardIdentity', 'TestP15RP14TypedCaptureNative', 'TestP15RP14TypedCaptureUnit', 'TestP15RP26CallerInputVoidNative', 'TestP15RP26PartialMarkerInputBoundaries']
COMMAND = ['go', 'test', '-count=1', '-json', '-timeout=15m', '-run', '^(TestBackendRecovery10CaptureOrderNative|TestBackendRecovery10CaptureOrderUnit|TestBackendRecovery14ValueBlockReturnNative|TestBackendRecovery14ValueBlockReturnUnit|TestBackendRecovery15JoinedTransportNative|TestBackendRecovery15JoinedTransportUnit|TestBackendRecovery15LoweringFailurePropagation|TestP15NativeCompleteSupplementExportGuards|TestP15NativeCompleteSupplementFixtureExport|TestP15NativeValueBlockClipboardIdentity|TestP15RP14TypedCaptureNative|TestP15RP14TypedCaptureUnit|TestP15RP26CallerInputVoidNative|TestP15RP26PartialMarkerInputBoundaries)$', '.']
CASE_ORDER = ['TestP15NativeCompleteSupplementFixtureExport/RP14/full-original-scenario', 'TestP15NativeCompleteSupplementFixtureExport/BRG10/joined_capture_order', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/joined_values', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/main_early_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/main_bare_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/both_branches_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/zero_iteration_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/child_early_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/child_bare_return', 'TestP15NativeCompleteSupplementFixtureExport/RP26/value', 'TestP15NativeCompleteSupplementFixtureExport/RP26/bare', 'TestP15NativeCompleteSupplementFixtureExport/RP26/fallthrough', 'TestP15NativeCompleteSupplementFixtureExport/BRG15/full-original-scenario']

def require(ok, code):
    if not ok:
        raise RuntimeError(code)

def check():
    require(time.monotonic() < START + SECONDS, "COLLECTOR_DEADLINE")

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def identity(value):
    return (value.st_dev, value.st_ino, value.st_mode, value.st_uid, value.st_gid,
            value.st_nlink, value.st_size, value.st_mtime_ns, value.st_ctime_ns)

def read_original(path, maximum, observed):
    check()
    require(path.is_absolute() and path.resolve(strict=True) == path, "REAL_ORIGINAL_PATH")
    before = identity(path.lstat())
    require(stat.S_ISREG(before[2]) and not path.is_symlink() and 0 <= before[6] <= maximum,
            "BOUNDED_REGULAR_ORIGINAL")
    chunks, count = [], 0
    with path.open("rb") as stream:
        require(identity(os.fstat(stream.fileno())) == before, "OPEN_ORIGINAL_IDENTITY")
        while True:
            check()
            part = stream.read(min(1024 * 1024, maximum - count + 1))
            if not part:
                break
            count += len(part)
            require(count <= maximum and count <= before[6], "ORIGINAL_READ_BOUND")
            chunks.append(part)
        require(identity(os.fstat(stream.fileno())) == before, "READ_ORIGINAL_IDENTITY")
    require(identity(path.lstat()) == before and count == before[6], "STABLE_ORIGINAL")
    raw = b"".join(chunks)
    row = {"identity": before, "bytes": len(raw), "sha256": digest(raw)}
    if str(path) in observed:
        require(observed[str(path)] == row, "REPEATED_ORIGINAL_EXACT")
    observed[str(path)] = row
    return raw

def write_original(path, raw):
    check()
    require(type(raw) is bytes and len(raw) <= MAX_STREAM and not path.exists(), "CREATE_ONLY_BOUNDED_OUTPUT")
    with path.open("xb") as stream:
        stream.write(raw)
        stream.flush()
        os.fsync(stream.fileno())
    check()
    return {"path": str(path), "bytes": len(raw), "sha256": digest(raw)}

def encoded(value):
    return (json.dumps(value, sort_keys=True, indent=2) + "\n").encode()

def load_exact(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    require(spec is not None and spec.loader is not None and name not in sys.modules, "EXACT_COLLECTOR_MODULE")
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    spec.loader.exec_module(module)
    return module

def main():
    os.umask(0o077)
    require(len(sys.argv) == 3 and sys.dont_write_bytecode and
            re.fullmatch(r"[0-9a-f]{64}", sys.argv[2]), "EXACT_COLLECTOR_ARGV")
    require(isinstance(SOURCE_PINS, dict) and isinstance(ROOTS, list) and len(ROOTS) == 14 and
            isinstance(COMMAND, list) and isinstance(CASE_ORDER, list) and len(CASE_ORDER) == 13,
            "BOUND_REVIEWED_PROTOCOL")
    observed = {}
    inp_path = Path(sys.argv[1])
    inp_raw = read_original(inp_path, 1024 * 1024, observed)
    require(digest(inp_raw) == sys.argv[2], "PARENT_INPUT_HASH")
    inp = json.loads(inp_raw)
    require(set(inp) == {"schema", "source", "sourceTree", "sourceRoot", "runId", "runAttempt",
                         "controllerSha", "streamRelative", "streamBytes", "streamSHA256",
                         "originalCommand", "collectorSourcePins"} and
            inp["schema"] == "cherri-original-supplement-collector-input/1", "EXACT_PARENT_INPUT_SCHEMA")
    require(all(isinstance(inp[key], str) and re.fullmatch(r"[0-9a-f]{40}", inp[key])
                for key in ("source", "sourceTree", "controllerSha")) and
            isinstance(inp["runId"], str) and inp["runId"].isdecimal() and
            inp["runAttempt"] == 1 and inp["originalCommand"] == COMMAND and
            inp["collectorSourcePins"] == SOURCE_PINS, "GENUINE_PARENT_BOUND_CONTEXT")
    controller = Path(__file__).resolve(strict=True).parents[3]
    root = controller.parent / "producer"
    require(root == Path(inp["sourceRoot"]) and root.resolve(strict=True) == root, "ACTUAL_SEPARATE_PRODUCER")
    relative = PurePosixPath(inp["streamRelative"])
    require(str(relative) == inp["streamRelative"] and len(relative.parts) == 2 and
            relative.parts[0] == "commands" and all(part not in ("", ".", "..") for part in relative.parts) and
            relative.name.endswith(".stdout.original"), "OWNED_GO_STREAM_PATH")
    stream_path = inp_path.parent / relative
    raw = read_original(stream_path, MAX_STREAM, observed)
    require(type(inp["streamBytes"]) is int and len(raw) == inp["streamBytes"] and
            digest(raw) == inp["streamSHA256"], "ACTUAL_GO_STREAM_BYTES")
    for name, want in SOURCE_PINS.items():
        path = root / name
        source_raw = read_original(path, MAX_STREAM, observed)
        require(len(source_raw) == want["bytes"] and digest(source_raw) == want["sha256"] and
                hashlib.sha1(b"blob " + str(len(source_raw)).encode() + b"\0" + source_raw).hexdigest() == want["gitBlob"] and
                bool(path.lstat().st_mode & 0o111) == (want["mode"] == "100755"), "PINNED_COMMITTED_COLLECTOR_AUTHORITY")
    tools = root / "tools/shortcuts-simulator-qa"
    load_exact("native_go_fixture_stream", tools / "native_go_fixture_stream.py")
    module = load_exact("native_complete_supplement_fixtures", tools / "native_complete_supplement_fixtures.py")
    require(list(module.EXPORT_COMMAND) == COMMAND and list(module.PROTOCOL["parents"]) == ROOTS and
            len(module.REQUIRED_EVENTS) == 456 and list(module.CASE_BY_TEST) == CASE_ORDER and
            module.AUTHORITY_PROFILE == "cherri-native-supplement-source-symbols/1",
            "EXACT_ORIGINAL_COLLECTOR_CONTRACT")
    values = module.parse_exports(raw, expected_sha256=digest(raw))
    require(type(values) is tuple and len(values) == 13, "ALL_THIRTEEN_ORIGINAL_EXPORTS")
    validated = dict(zip(CASE_ORDER, values))
    payloads, buffers = {}, {}
    actual = {key: [] for key in ("run", "pass", "fail", "skip")}
    for line in raw.splitlines():
        check()
        event = module._json(line)
        test, action = event.get("Test", ""), event["Action"]
        if test and action in actual:
            actual[action].append(test)
        if action != "output" or test not in module.CASE_BY_TEST:
            continue
        text = buffers.get(test, "") + event["Output"]
        require(len(text.encode()) <= 3 * MAX_EXPORT, "EXACT_EXPORT_OUTPUT_BOUND")
        while "\n" in text:
            output, text = text.split("\n", 1)
            if module.MARKER_TEXT not in output:
                continue
            match = module.MARKER.fullmatch(output)
            require(match is not None and test not in payloads, "ONE_EXACT_ORIGINAL_MARKER")
            payload = module._decoded(match[3], int(match[2]), match[1], MAX_EXPORT)
            require(module.exact(module._json(payload), validated[test]), "ORIGINAL_PAYLOAD_MATCHES_VALIDATED_EXPORT")
            payloads[test] = payload
        buffers[test] = text
    require(set(payloads) == set(CASE_ORDER) and all(not x for x in buffers.values()) and
            actual["fail"] == [] and actual["skip"] == [] and
            len(actual["run"]) == len(actual["pass"]) == 456 and
            set(actual["run"]) == set(actual["pass"]) == set(module.REQUIRED_EVENTS),
            "COMPLETE_ACTUAL_EVENT_AND_EXPORT_INVENTORY")
    parents = [name for name in actual["run"] if "/" not in name]
    require(len(parents) == 14 and set(parents) == set(ROOTS), "ALL_FOURTEEN_ACTUAL_PARENTS")
    out = inp_path.parent / "collector"
    require(not out.exists(), "FRESH_COLLECTOR_OUTPUT")
    out.mkdir(mode=0o700)
    rows = []
    for number, test in enumerate(CASE_ORDER):
        check()
        value = validated[test]
        require(value["sourceAuthorityProfile"] == "cherri-native-supplement-source-symbols/1" and
                value["nativeExecuted"] is False and value["rawNativeTypesObserved"] is False and
                value["rawNativeValuesObserved"] is False and value["formalAcceptanceGranted"] is False,
                "COMPILER_ONLY_CURRENT_SOURCE_SCOPE")
        file = out / ("%02d-fixture.original.json" % (number + 1))
        rows.append({"test": test, "requirement": value["requirement"], "caseId": value["caseId"],
                     "originalFixture": write_original(file, payloads[test]),
                     "sourceBytes": value["sourceBytes"], "sourceSHA256": value["sourceSha256"],
                     "unsignedBytes": value["unsignedBytes"], "unsignedSHA256": value["unsignedSha256"],
                     "actionCount": value["actionCount"]})
    for path, prior in list(observed.items()):
        raw_again = read_original(Path(path), MAX_STREAM, observed)
        require(observed[path] == prior and len(raw_again) == prior["bytes"], "ALL_ORIGINALS_STILL_EXACT")
    result = {"schema": "cherri-original-full14-supplement-collector/1",
              "status": "PASS_ORIGINAL_14_PARENTS_456_EVENTS_13_EXPORTS",
              "source": inp["source"], "sourceTree": inp["sourceTree"], "runId": inp["runId"],
              "runAttempt": 1, "controllerSha": inp["controllerSha"], "originalCommand": COMMAND,
              "sourceAuthorityProfile": module.AUTHORITY_PROFILE,
              "input": {"bytes": len(inp_raw), "sha256": digest(inp_raw)},
              "goStream": {"path": str(stream_path), "bytes": len(raw), "sha256": digest(raw)},
              "parents": parents, "eventNames": actual,
              "counts": {key: len(value) for key, value in actual.items()},
              "fixtures": rows, "sourcePins": SOURCE_PINS, "stableOriginals": observed,
              "elapsedSeconds": time.monotonic() - START, "wholeSeconds": SECONDS,
              "collectorInvocations": 1, "goInvocations": 0, "networkUsed": False,
              "nativeExecuted": False, "formalAcceptance": False}
    provisional = out / "result.provisional-unaccepted.original.json"
    result_pin = write_original(provisional, encoded(result))
    check()
    accepted = out / "result.original.json"
    provisional.rename(accepted)
    try:
        check()
        print(json.dumps({"status": result["status"], "result": str(accepted),
                          "resultSHA256": result_pin["sha256"], "counts": result["counts"],
                          "parents": len(parents), "exports": len(rows), "nativeExecuted": False}))
        check()
    except BaseException:
        accepted.rename(out / "result.deadline-unaccepted.original.json")
        raise
    return 0

if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as error:
        print(json.dumps({"status": "FAIL", "errorType": type(error).__name__,
                          "error": str(error), "nativeExecuted": False}), file=sys.stderr)
        raise

