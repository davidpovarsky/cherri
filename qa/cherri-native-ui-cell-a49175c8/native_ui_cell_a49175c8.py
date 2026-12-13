"""Small data/configuration hooks for the original Native24 owner controller.

No process launcher, admission, acceptance writer, loop, or CLI lives here.
The caller supplies the original run()/save() functions under qualified05a0.
"""
import hashlib
import plistlib
import re
from pathlib import Path

SOURCE = "37020c4315cf2284ba0efb4fd3abc65cd218910f"
RECOVERY_CLASS = "CherriUITests/NativeCrossScopeSourceEditingUITests/"
RECOVERY_FAMILIES = (
    "testRecoveryShowWrapWithoutFinalNewline",
    "testRecoveryThreeActionHeaderDrag",
    "testRecoveryHeaderDragIntoAndOutOfIf",
    "testRecoveryBothImmediateScalarDeleteAndPersistence",
    "testRecoverySolePayloadDragOutOfAndBackIntoIf",
    "testRecoveryAngleLiteralRemainsEditableAfterCompilation",
    "testRecoveryShowRepeatEachWrap",
)
CONFIGURABLE = tuple("CherriUITests/NativeSourceParameterUITests/" + name for name in (
    "testFunctionBodyParameterCardPreservesDeclarationCallAndUndo",
    "testEditNestedListFromDictionaryCardPublishesExactSource",
    "testNativeUndoRedoRestoresVisualEditAndClearSourceUI",
    "testCollectionDraftAddRemoveRetainsUnicodeAndCancelLeavesSourceExact",
    "testNestedDictionaryAndListAddRemovePublishAtomicallyWithUndoRedo",
    "testNestedParameterPublishesExactCodeWhileKeyboardRemainsFocused",
    "testScriptParameterListAndReentryKeepPublishedDraftAndSingleUndo",
)) + ("CherriUITests/NativeWorkspaceLayoutUITests/testPreparedDocumentModesResizeAndPreserveSource",) + tuple(
    "CherriUITests/NativeSelectionCatalogUITests/" + name for name in (
        "testSelectedHeadersMoveAtomicallyWithSharedUndoRedo",
        "testActualCatalogRowDragInsertsExactSharedSnippetAtFirstBoundary",
        "testStationaryEdgeDragReachesEndAndPreservesEveryOtherAction",
        "testActualGapDropsMoveAndInsertBeforeFocusWithExactUndoRedo",
    )
)
KEYS = ("CHERRI_UI_LANGUAGE", "CHERRI_UI_APPEARANCE")


def require(value, reason):
    if not value:
        raise AssertionError(reason)


def validate_scope(cfg, methods, device):
    cell = cfg["uiCell"]
    require(set(cell) == {"shardID", "deviceID", "deviceTypeIdentifier", "deviceFamily",
                          "language", "appearance", "selectedTests"}, "EXACT_CELL_FIELDS")
    require(cfg["source"] == SOURCE, "FROZEN_QA_SOURCE_37020C43_REQUIRED")
    require(cell["language"] in ("he", "en") and cell["appearance"] in ("light", "dark"), "CELL_LANGUAGE_APPEARANCE")
    require(cell["deviceFamily"] in ("iPhone", "iPad"), "CELL_DEVICE_FAMILY")
    require(re.fullmatch(r"[A-F0-9]{8}(?:-[A-F0-9]{4}){3}-[A-F0-9]{12}", cell["deviceID"]) is not None
            and cell["deviceID"] == device == cfg["simulator"], "EXACT_ADMITTED_DEVICE")
    require(isinstance(cell["deviceTypeIdentifier"], str)
            and cell["deviceTypeIdentifier"].startswith("com.apple.CoreSimulator.SimDeviceType." + cell["deviceFamily"]),
            "PINNED_DEVICE_TYPE_REQUIRED")
    require(re.fullmatch(r"[a-z][a-z0-9-]{0,79}", cell["shardID"]) is not None
            and cfg["phaseEvidence"]["test"] == cell["shardID"], "UNIQUE_SINGLE_SHARD_NAMESPACE")
    suffix = "Hebrew" if cell["language"] == "he" else "English"
    allowed = set(CONFIGURABLE) | {RECOVERY_CLASS + family + suffix for family in RECOVERY_FAMILIES}
    require(methods == cell["selectedTests"] and 0 < len(methods) == len(set(methods)) == cfg["testCount"]
            and set(methods).issubset(allowed), "ONLY_EXACT_REVIEWED_ORIGINAL_UI_METHODS")
    require(cfg["testCaseSeconds"] == 180 and cfg["testAggregateSeconds"] == 600
            and cfg["phaseWholeSeconds"]["test"] == 1200, "ORIGINAL_FINITE_TIME_LIMITS")
    require(cfg["phaseForecasts"]["test"]["incrementalDiskGiB"] == 2
            and cfg["phaseForecasts"]["test"]["RAMGiB"] == 4
            and cfg["clientRSSBackstopBytes"] == 2 * 1024**3, "ORIGINAL_CELL_RESOURCE_SCOPE")
    return cell


def xcodebuild_environment(base, cell):
    # The installed xcodebuild(1) Environment Variables section specifies this
    # prefix-stripping route. The raw BFT plist remains byte-for-byte original.
    require(not any(key.startswith("TEST_RUNNER_") for key in base), "NO_AMBIENT_TEST_RUNNER_OVERRIDES")
    require(not any(key in base for key in KEYS + ("CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS",)), "NO_AMBIENT_CELL_OR_DIAGNOSTIC_OVERRIDES")
    result = dict(base)
    result["TEST_RUNNER_CHERRI_UI_LANGUAGE"] = cell["language"]
    result["TEST_RUNNER_CHERRI_UI_APPEARANCE"] = cell["appearance"]
    require(set(result) - set(base) == {"TEST_RUNNER_" + key for key in KEYS}
            and all(result[key] == value for key, value in base.items()), "TWO_ENVIRONMENT_KEYS_ONLY")
    return result


def reject_plist_overrides(value):
    """Refuse precedence conflicts in any raw-plist environment dictionary."""
    if isinstance(value, dict):
        forbidden = set(KEYS) | {"TEST_RUNNER_" + key for key in KEYS} | {
            "CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS", "TEST_RUNNER_CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS"}
        require(not forbidden.intersection(value), "RAW_PLIST_CELL_OR_DIAGNOSTIC_CONFLICT")
        for child in value.values():
            reject_plist_overrides(child)
    elif isinstance(value, list):
        for child in value:
            reject_plist_overrides(child)


def observe_device(path, cell, save):
    raw = Path(path).read_bytes()
    observed = plistlib.loads(raw)
    kind = observed.get("deviceType")
    require(observed.get("UDID") == cell["deviceID"] and kind == cell["deviceTypeIdentifier"], "ACTUAL_DEVICE_ID_TYPE")
    family = next((name for name in ("iPhone", "iPad")
                   if isinstance(kind, str) and kind.startswith("com.apple.CoreSimulator.SimDeviceType." + name)), None)
    require(family == cell["deviceFamily"], "OBSERVED_DEVICE_FAMILY")
    pin = save("ui-cell-device.plist.original", raw)
    return {"deviceID": observed["UDID"], "deviceTypeIdentifier": kind, "deviceFamily": family,
            "deviceName": observed.get("name"), "runtime": observed.get("runtime"),
            "original": {"name": "ui-cell-device.plist.original", "sha256": pin["sha256"]}}


def appearance_observation(run, device, name):
    row, raw = run(name, ["/usr/bin/xcrun", "simctl", "ui", device, "appearance"], 5)
    actual = raw.decode("utf-8").strip().lower()
    require(actual in ("light", "dark"), "UNAMBIGUOUS_ACTUAL_SIMULATOR_APPEARANCE")
    return {"value": actual, "observedAt": row["finishedAt"],
            "stdout": {"name": name + ".stdout.original", "sha256": hashlib.sha256(raw).hexdigest()}}


def prepare_appearance(run, cell, evidence):
    evidence["appearanceBefore"] = appearance_observation(run, cell["deviceID"], "ui-cell-appearance-before")
    evidence["appearanceMutationAttempted"] = True
    run("ui-cell-appearance-set", ["/usr/bin/xcrun", "simctl", "ui", cell["deviceID"], "appearance", cell["appearance"]], 5)
    evidence["appearanceAtTestStart"] = appearance_observation(run, cell["deviceID"], "ui-cell-appearance-start")
    require(evidence["appearanceAtTestStart"]["value"] == cell["appearance"], "ACTUAL_APPEARANCE_AT_TEST_START")


def finish_appearance(run, cell, evidence):
    evidence["appearanceAtTestEnd"] = appearance_observation(run, cell["deviceID"], "ui-cell-appearance-end")
    require(evidence["appearanceAtTestEnd"]["value"] == cell["appearance"], "ACTUAL_APPEARANCE_AT_TEST_END")


def restore_appearance(run, cell, evidence):
    if not evidence.get("appearanceMutationAttempted"):
        return
    previous = evidence["appearanceBefore"]["value"]
    run("ui-cell-appearance-restore", ["/usr/bin/xcrun", "simctl", "ui", cell["deviceID"], "appearance", previous], 5)
    evidence["appearanceAfterRestore"] = appearance_observation(run, cell["deviceID"], "ui-cell-appearance-restored")
    evidence["appearanceRestored"] = evidence["appearanceAfterRestore"]["value"] == previous
    require(evidence["appearanceRestored"], "ORIGINAL_APPEARANCE_NOT_RESTORED")


def index_exports(evidence_root):
    """Hash existing original exports, without guessing their testcase schema."""
    root = Path(evidence_root).resolve()
    def reference(name):
        path = root / name
        if not path.is_file():
            return None
        require(path.resolve().is_relative_to(root), "EXPORT_WITHIN_OWNED_EVIDENCE")
        digest = hashlib.sha256()
        with path.open("rb") as stream:
            for block in iter(lambda: stream.read(1024 * 1024), b""):
                digest.update(block)
        return {"path": str(path), "sha256": digest.hexdigest(), "bytes": path.stat().st_size}
    return {"xcresultPath": str(root / "Tests.xcresult") if (root / "Tests.xcresult").is_dir() else None,
            "summary": reference("summary.stdout.original"), "tests": reference("tests.stdout.original"),
            "attachmentManifest": reference("attachments/manifest.json"),
            "caseBinding": None, "editorScreenshots": None,
            "finalControllerScreenIsNotAutomaticEditorProof": True}


def empty_evidence(cell):
    return {"schema": "cherri-native-ui-cell-observations/1", "requested": cell,
            "device": None, "appearanceBefore": None, "appearanceAtTestStart": None,
            "appearanceAtTestEnd": None, "appearanceAfterRestore": None,
            "appearanceMutationAttempted": False, "appearanceRestored": None,
            "xctestLanguageObservation": None, "environmentReceipt": None,
            "originalExports": None,
            "caseBoundEditorScreenshots": None, "rootVisualReview": None, "cellAcceptance": None,
            "remainingEvidence": "Bind the original xcresult export manifest to actual editor AX labels and PNGs; root must review. Requested labels are not observations."}
