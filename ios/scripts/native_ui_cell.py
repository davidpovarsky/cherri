"""Validate one UI test selection and restore its simulator appearance."""
from contextlib import contextmanager
import hashlib
import plistlib
import re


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
    "testScriptParameterListAndReentryKeepPublishedDraftAndSingleUndo",
    "testFunctionBodyParameterCardPreservesDeclarationCallAndUndo",
    "testEditNestedListFromDictionaryCardPublishesExactSource",
    "testNativeUndoRedoRestoresVisualEditAndClearSourceUI",
    "testCollectionDraftAddRemoveRetainsUnicodeAndCancelLeavesSourceExact",
    "testNestedDictionaryAndListAddRemovePublishAtomicallyWithUndoRedo",
    "testNestedParameterPublishesExactCodeWhileKeyboardRemainsFocused",
)) + ("CherriUITests/NativeWorkspaceLayoutUITests/testPreparedDocumentModesResizeAndPreserveSource",) + tuple(
    "CherriUITests/NativeSelectionCatalogUITests/" + name for name in (
        "testSelectedHeadersMoveAtomicallyWithSharedUndoRedo",
        "testActualCatalogRowDragInsertsExactSharedSnippetAtFirstBoundary",
        "testStationaryEdgeDragReachesEndAndPreservesEveryOtherAction",
        "testActualGapDropsMoveAndInsertBeforeFocusWithExactUndoRedo",
    )
)
KEYS = ("CHERRI_UI_LANGUAGE", "CHERRI_UI_APPEARANCE")


def validate_lane(lane, device, observed, scheme, source):
    language, family = lane["language"], lane["family"]
    if language not in ("he", "en") or lane["appearance"] not in ("light", "dark"):
        raise ValueError("Unknown UI language or appearance")
    if (family not in ("iPad", "iPhone") or not re.fullmatch(r"[A-F0-9]{8}(?:-[A-F0-9]{4}){3}-[A-F0-9]{12}", device)
            or observed["udid"] != device or observed["state"] != "Booted"
            or not observed["deviceTypeIdentifier"].startswith("com.apple.CoreSimulator.SimDeviceType." + family)):
        raise ValueError("Unexpected simulator or device family")
    methods = lane["tests"]
    if not methods or len(methods) != len(set(methods)):
        raise ValueError("Expected distinct UI test methods")
    suffix = "Hebrew" if language == "he" else "English"
    allowed = set(CONFIGURABLE) | {RECOVERY_CLASS + name + suffix for name in RECOVERY_FAMILIES}
    for test in methods:
        if not re.fullmatch(r"\w+/\w+/test\w+", test):
            raise ValueError("Expected an exact UI test selector")
        target, suite, method = test.split("/")
        # Opt-in aliases use their own target names and the same Swift definitions.
        if target == "CherriUITests":
            if scheme != "Cherri" or test not in allowed:
                raise ValueError("Unreviewed UI test selector")
        elif target != scheme + "Tests" or not scheme.endswith("Acceptance"):
            raise ValueError("Wrong UI test target")
        if ("Hebrew" in method and language != "he") or ("English" in method and language != "en"):
            raise ValueError("Wrong UI test language")
        code = (source / (suite + ".swift")).read_text()
        if len(re.findall(r"(?m)^\s*func\s+" + method + r"\s*\(\s*\)", code)) != 1:
            raise ValueError("UI test selector must match one source method")


def runner_environment(base, lane, runfile):
    blocked = set(KEYS) | {"CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS"}
    if blocked.intersection(base) or any(key.startswith("TEST_RUNNER_") for key in base):
        raise ValueError("Ambient UI test override")

    def check(value):
        if isinstance(value, dict):
            if any(key.removeprefix("TEST_RUNNER_") in blocked for key in value):
                raise ValueError("Conflicting xctestrun override")
            for child in value.values():
                check(child)
        elif isinstance(value, list):
            for child in value:
                check(child)

    try:
        contents = plistlib.loads(runfile)
    except plistlib.InvalidFileException as error:
        raise ValueError("Invalid xctestrun file") from error
    if not isinstance(contents, dict):
        raise ValueError("Expected an xctestrun dictionary")
    check(contents)
    return dict(base, TEST_RUNNER_CHERRI_UI_LANGUAGE=lane["language"],
                TEST_RUNNER_CHERRI_UI_APPEARANCE=lane["appearance"])


def runfile_bytes(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError("Expected a regular test runfile")
    return path.read_bytes()


def bind_runfile(path, receipt):
    receipt["runfilePath"] = str(path)
    receipt["runfileSHA256"] = hashlib.sha256(runfile_bytes(path)).hexdigest()


def runfile_identity(path):
    info = path.lstat()
    return info.st_dev, info.st_ino, info.st_ctime_ns


@contextmanager
def test_environment(run, device, lane, base, runfile, receipt):
    def verified_runfile():
        raw = runfile_bytes(runfile)
        if str(runfile) != receipt["runfilePath"] or hashlib.sha256(raw).hexdigest() != receipt["runfileSHA256"]:
            raise ValueError("Test runfile changed since build")
        return raw

    env = runner_environment(base, lane, verified_runfile())
    command = ["xcrun", "simctl", "ui", device, "appearance"]

    def observe(stage, expected=None):
        value = run("appearance-" + stage, command, timeout=30).strip().lower()
        receipt["appearance-" + stage] = value
        if value not in ("light", "dark") or (expected and value != expected):
            raise ValueError("Unexpected simulator appearance at " + stage)
        return value

    previous = observe("before")
    try:
        run("appearance-set", [*command, lane["appearance"]], timeout=30)
        observe("start", lane["appearance"])
        # Restoring the original bytes can hide a replacement from both digest checks.
        identity = runfile_identity(runfile)
        verified_runfile()
        try:
            yield env
        finally:
            verified_runfile()
            if runfile_identity(runfile) != identity:
                raise ValueError("Test runfile changed during launch or execution")
        observe("end", lane["appearance"])
    finally:
        run("appearance-restore", [*command, previous], timeout=30)
        observe("restored", previous)
