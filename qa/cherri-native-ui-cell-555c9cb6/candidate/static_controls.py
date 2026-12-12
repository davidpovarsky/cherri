"""Synthetic, local code controls. Never imports or launches the Native runner."""
import copy
import hashlib
import importlib.util
import json
import plistlib
import sys
import tempfile
from pathlib import Path

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("cell_control_subject", HERE / "native_ui_cell.py")
cell = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cell)
DEVICE = "00000000-0000-4000-8000-000000000001"  # Synthetic, never a destination.
METHODS = [cell.CONFIGURABLE[0], cell.RECOVERY_CLASS + cell.RECOVERY_FAMILIES[0] + "Hebrew"]
CFG = {
    "source": cell.SOURCE, "simulator": DEVICE, "selectedTests": METHODS,
    "testCount": len(METHODS), "testCaseSeconds": 180, "testAggregateSeconds": 600,
    "phaseWholeSeconds": {"test": 1200},
    "phaseForecasts": {"test": {"RAMGiB": 4, "incrementalDiskGiB": 2}},
    "clientRSSBackstopBytes": 2 * 1024**3,
    "phaseEvidence": {"test": "synthetic-ipad-he-dark-01"},
    "uiCell": {"shardID": "synthetic-ipad-he-dark-01", "deviceID": DEVICE,
               "deviceTypeIdentifier": "com.apple.CoreSimulator.SimDeviceType.iPad-Synthetic",
               "deviceFamily": "iPad", "language": "he", "appearance": "dark", "selectedTests": METHODS},
}
results = []


def accepted(name, condition):
    assert condition, name
    results.append({"control": name, "result": "EXPECTED_CODE_BEHAVIOR"})


def rejected(name, operation):
    try:
        operation()
    except (AssertionError, KeyError, TypeError, ValueError):
        results.append({"control": name, "result": "EXPECTED_REJECTION"})
    else:
        raise AssertionError("MISSING_REJECTION:" + name)


accepted("valid synthetic scope", cell.validate_scope(CFG, METHODS, DEVICE) == CFG["uiCell"])
base = {"PATH": "/synthetic/bin", "UNCHANGED": "synthetic"}
requested = cell.xcodebuild_environment(base, CFG["uiCell"])
accepted("exact two prefixed keys; base immutable", requested == {
    **base, "TEST_RUNNER_CHERRI_UI_LANGUAGE": "he", "TEST_RUNNER_CHERRI_UI_APPEARANCE": "dark"
} and base == {"PATH": "/synthetic/bin", "UNCHANGED": "synthetic"})

for name, change in (
    ("unknown language", lambda x: x["uiCell"].update(language="fr")),
    ("unknown appearance", lambda x: x["uiCell"].update(appearance="automatic")),
    ("wrong source", lambda x: x.update(source="0" * 40)),
    ("unknown cell field", lambda x: x["uiCell"].update(unreviewed=True)),
    ("larger aggregate time", lambda x: x.update(testAggregateSeconds=601)),
    ("larger whole time", lambda x: x["phaseWholeSeconds"].update(test=1201)),
    ("larger RAM bound", lambda x: x["phaseForecasts"]["test"].update(RAMGiB=5)),
    ("larger NEW bound", lambda x: x["phaseForecasts"]["test"].update(incrementalDiskGiB=3)),
    ("different device", lambda x: x["uiCell"].update(deviceID="00000000-0000-4000-8000-000000000002")),
):
    candidate = copy.deepcopy(CFG)
    change(candidate)
    rejected(name, lambda candidate=candidate: cell.validate_scope(candidate, candidate["selectedTests"], DEVICE))

for name, selected in (
    ("wrong fixed language suffix", [cell.RECOVERY_CLASS + cell.RECOVERY_FAMILIES[0] + "English"]),
    ("unknown selector", ["CherriUITests/Synthetic/testDoesNotExist"]),
    ("duplicate selector", [METHODS[0], METHODS[0]]),
    ("fixed Hebrew workspace case not configurable", ["CherriUITests/NativeWorkspaceLayoutUITests/testPreparedHebrewWorkspaceLocalizesModeAndResizeControls"]),
    ("fixed Hebrew selection case not configurable", ["CherriUITests/NativeSelectionCatalogUITests/testHebrewSourceSelectionDeleteIsOneUndoableSourceTransaction"]),
    ("fixed Hebrew show case not configurable", ["CherriUITests/NativeSelectionCatalogUITests/testHebrewShowWrapPublishesVisibleBothSourceBeforeCompilationWait"]),
):
    candidate = copy.deepcopy(CFG)
    candidate["selectedTests"] = candidate["uiCell"]["selectedTests"] = selected
    candidate["testCount"] = len(selected)
    rejected(name, lambda candidate=candidate: cell.validate_scope(candidate, candidate["selectedTests"], DEVICE))

for name in ("CHERRI_UI_LANGUAGE", "CHERRI_UI_APPEARANCE", "CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS", "TEST_RUNNER_CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS"):
    rejected("ambient conflict " + name, lambda name=name: cell.xcodebuild_environment({name: "synthetic"}, CFG["uiCell"]))
    rejected("nested plist conflict " + name, lambda name=name: cell.reject_plist_overrides({"TestConfigurations": [{"EnvironmentVariables": {name: "synthetic"}}]}))
plain = {"TestConfigurations": [{"EnvironmentVariables": {"EXISTING": "unchanged"}}]}
snapshot = copy.deepcopy(plain)
cell.reject_plist_overrides(plain)
accepted("raw plist validator is read-only", plain == snapshot)

with tempfile.TemporaryDirectory(prefix="synthetic-cell-controls-") as temporary:
    path = Path(temporary) / "synthetic-device.plist"
    observed = {"UDID": DEVICE, "deviceType": CFG["uiCell"]["deviceTypeIdentifier"],
                "name": "SYNTHETIC OBSERVATION", "runtime": "SYNTHETIC RUNTIME", "state": 1}
    path.write_bytes(plistlib.dumps(observed))
    saved = {}
    def save(name, raw):
        saved[name] = raw
        return {"sha256": hashlib.sha256(raw).hexdigest()}
    actual = cell.observe_device(path, CFG["uiCell"], save)
    accepted("device values come from supplied bytes, not names in requested config",
             actual["deviceName"] == "SYNTHETIC OBSERVATION" and actual["runtime"] == "SYNTHETIC RUNTIME")
    del observed["UDID"]
    path.write_bytes(plistlib.dumps(observed))
    rejected("unverified device plist schema refuses missing UDID", lambda: cell.observe_device(path, CFG["uiCell"], save))
    exports = cell.index_exports(temporary)
    accepted("missing exports create no language or screenshot proof",
             exports["attachmentManifest"] is None and exports["caseBinding"] is None and exports["editorScreenshots"] is None)

calls = []
responses = iter([b"light\n", b"dark\n", b"light\n", b"light\n"])
def synthetic_run(name, argv, seconds):
    # Pure test double. No OS command is ever executed by these controls.
    calls.append((name, argv, seconds))
    return {"finishedAt": "SYNTHETIC_NOT_RUNTIME"}, next(responses) if len(argv) == 5 else b""
evidence = cell.empty_evidence(CFG["uiCell"])
cell.prepare_appearance(synthetic_run, CFG["uiCell"], evidence)
rejected("mismatched observed end appearance", lambda: cell.finish_appearance(synthetic_run, CFG["uiCell"], evidence))
cell.restore_appearance(synthetic_run, CFG["uiCell"], evidence)
accepted("only selected destination; five-second child caps; restoration uses observed prior value",
         all(argv[:4] == ["/usr/bin/xcrun", "simctl", "ui", DEVICE] and seconds == 5 for _, argv, seconds in calls)
         and evidence["appearanceRestored"] is True
         and evidence["appearanceAtTestEnd"]["value"] == "light")
accepted("requested values never become acceptance", evidence["cellAcceptance"] is None
         and evidence["environmentReceipt"] is None and evidence["xctestLanguageObservation"] is None)

report = {"status": "SYNTHETIC_CODE_CONTROLS_ONLY", "nativeExecuted": False,
          "processesLaunched": 0, "devicePlistSchemaRuntimeVerified": False,
          "helperSHA256": hashlib.sha256((HERE / "native_ui_cell.py").read_bytes()).hexdigest(),
          "checks": results, "nativeAcceptance": None}
(HERE / "CONTROL_RESULTS.json").write_text(json.dumps(report, indent=2) + "\n")
print(json.dumps({key: value for key, value in report.items() if key != "checks"}, sort_keys=True))
print("synthetic_control_count=" + str(len(results)))
