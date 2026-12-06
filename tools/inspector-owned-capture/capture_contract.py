"""Evidence checks for one owned capture; no compiler or UI semantics live here."""
from datetime import datetime, timezone
import hashlib
import json
import math
from pathlib import Path
import re
import struct

BASE = "6506154c32dbca375016dfd22bee1fe3c1dd3c3d"
PREFIX = "tools/inspector-owned-capture/"
FIXTURE = "qa-scroll-editor-next-4343abda-v2"
IMPORT_TEST = "CherriSimulatorQAUITests/CherriDifferentialBatchUITests/testDifferentialImportsAndRuntimeConsent"
CAPTURE_TEST = "CherriSimulatorQAUITests/CherriSimulatorQAUITests/test02_ShortcutsImportLibraryAndActionEditorCoverage"
GIB = 1024 ** 3
RUN = re.compile(r"[A-Za-z0-9_-]{1,64}")
SHA = re.compile(r"[0-9a-f]{64}")
COMMIT = re.compile(r"[0-9a-f]{40}")


def require(value, code):
    if not value:
        raise ValueError(code)


def now():
    return datetime.now(timezone.utc).isoformat()


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def read_json(path, limit=16 * 1024 * 1024):
    path = Path(path)
    require(path.is_file() and not path.is_symlink(), "INPUT_NOT_REGULAR")
    require(path.stat().st_size <= limit, "INPUT_TOO_LARGE")
    raw = path.read_bytes()
    require(len(raw) <= limit, "INPUT_TOO_LARGE")
    def unique(pairs):
        result = {}
        for key, value in pairs:
            require(key not in result, "DUPLICATE_JSON_KEY")
            result[key] = value
        return result
    return json.loads(raw, object_pairs_hook=unique)


def pin(path):
    path = Path(path)
    require(path.is_file() and not path.is_symlink(), "PIN_NOT_REGULAR")
    raw = path.read_bytes()
    return {"path": str(path), "bytes": len(raw), "sha256": digest(raw)}


def verify_pin(value):
    require(type(value) is dict and isinstance(value.get("path"), str), "PIN_SHAPE")
    actual = pin(value["path"])
    require(actual == value, "INPUT_HASH_CHANGED")
    return Path(value["path"])


def original_json(path, value):
    path = Path(path)
    with path.open("x", encoding="utf-8") as stream:
        json.dump(value, stream, ensure_ascii=False, indent=2, sort_keys=True)
        stream.write("\n")


def safe_environment(environ, extra=None):
    # Only the child process changes. A caller's inherited runtime request must
    # never reach the unchanged receiver's optional native execution entry point.
    prefixes = ("CHERRI_", "TEST_RUNNER_CHERRI_", "SIMCTL_CHILD_CHERRI_")
    result = {key: value for key, value in environ.items()
              if not key.startswith(prefixes)}
    if extra:
        require(all(key.startswith("TEST_RUNNER_CHERRI_QA_") for key in extra),
                "UNEXPECTED_TEST_ENVIRONMENT")
        result.update(extra)
    result["PYTHONDONTWRITEBYTECODE"] = "1"
    return result


def import_dispatch_timeout(remaining_seconds):
    # The unchanged native DifferentialImportTiming consumer requires exactly
    # DeliveryBudget.differential == 60, including while URL delivery is pending.
    require(type(remaining_seconds) in (int, float) and math.isfinite(remaining_seconds)
            and remaining_seconds >= 60, "IMPORT_DISPATCH_BUDGET_INSUFFICIENT")
    return 60


def import_command(command_id, name=FIXTURE):
    require(isinstance(command_id, str) and RUN.fullmatch(command_id), "COMMAND_ID")
    require(name == FIXTURE, "FIXTURE_NAME")
    return {"id": command_id, "operation": "import", "shortcutName": name,
            "requiresAbsentLibraryRecord": True}


def finish_command(command_id):
    require(isinstance(command_id, str) and RUN.fullmatch(command_id), "COMMAND_ID")
    return {"id": command_id, "operation": "finish"}


def import_ack(ack, command):
    require(type(ack) is dict and ack.get("id") == command["id"]
            and ack.get("operation") == "import", "IMPORT_ACK_IDENTITY")
    require(ack.get("outcome") == "IMPORTED"
            and ack.get("libraryUniqueCurrentCellVerified") is True
            and ack.get("requiresAbsentLibraryRecord") is True
            and ack.get("replaceTapped") is False, "IMPORT_ACK_NOT_PROVEN")


def capture_environment(directory, nonce, source):
    require(RUN.fullmatch(nonce) and COMMIT.fullmatch(source), "CAPTURE_IDENTITY")
    return {
        "TEST_RUNNER_CHERRI_QA_SHARED_OUTPUT_DIR": str(directory),
        "TEST_RUNNER_CHERRI_QA_EXPECTED_SHORTCUT_NAME": FIXTURE,
        "TEST_RUNNER_CHERRI_QA_MAX_EDITOR_PAGES": "20",
        "TEST_RUNNER_CHERRI_QA_EXPECT_SIGNED_IMPORT": "false",
        "TEST_RUNNER_CHERRI_QA_EXPECT_RUNTIME_RUN": "false",
        "TEST_RUNNER_CHERRI_QA_DEFER_RUNTIME_TO_PHASE4B": "true",
        "TEST_RUNNER_CHERRI_QA_EXEC_RUN_NONCE": nonce,
        "TEST_RUNNER_CHERRI_QA_SOURCE_SHA": source,
    }


def admit_capacity(receipt, *, phase, source, run_id, host, observed_now,
                   current_free_disk, current_available_memory):
    """Require a recent measured receipt, including foreign growth and headroom.

    This is resource admission, not authorization. The separately retained task
    and exact lease are required by the controller; idle PID lists grant nothing.
    """
    require(receipt.get("schema") == "cherri-owned-capture-capacity/1", "CAPACITY_SCHEMA")
    require(receipt.get("phase") == phase and receipt.get("sourceCommit") == source
            and receipt.get("runId") == run_id and receipt.get("host") == host,
            "CAPACITY_IDENTITY")
    observed = datetime.fromisoformat(receipt["observedUTC"])
    require(observed.tzinfo is not None, "CAPACITY_TIMEZONE")
    age = (observed_now - observed).total_seconds()
    require(0 <= age <= 300, "CAPACITY_STALE")
    require(receipt.get("exactLeaseConflict") is False, "CAPACITY_LEASE_CONFLICT")
    require(type(receipt.get("foreignProducers")) is list
            and type(receipt.get("unknownPIDs")) is list, "CAPACITY_FOREIGN_INVENTORY")
    fields = ("ownRemainingDiskBytes", "foreignGrowthReserveBytes", "diskFloorBytes",
              "ownPeakMemoryBytes", "foreignMemoryReserveBytes", "memoryMarginBytes")
    require(all(type(receipt.get(k)) is int and receipt[k] >= 0 for k in fields),
            "CAPACITY_BUDGET_SHAPE")
    require(receipt["diskFloorBytes"] >= 6 * GIB, "CAPACITY_DISK_FLOOR")
    require(receipt["foreignGrowthReserveBytes"] >= GIB
            and receipt["foreignMemoryReserveBytes"] >= GIB,
            "CAPACITY_FOREIGN_RESERVE")
    require(receipt["memoryMarginBytes"] >= GIB, "CAPACITY_MEMORY_MARGIN")
    require(type(current_free_disk) is int and type(current_available_memory) is int,
            "CAPACITY_MEASUREMENT")
    disk_need = sum(receipt[k] for k in fields[:3])
    memory_need = sum(receipt[k] for k in fields[3:])
    require(current_free_disk >= disk_need, "CAPACITY_DISK_INSUFFICIENT")
    require(current_available_memory >= memory_need, "CAPACITY_MEMORY_INSUFFICIENT")
    return {"admitted": True, "diskNeedBytes": disk_need,
            "memoryNeedBytes": memory_need, "observedAgeSeconds": age,
            "freeDiskBytes": current_free_disk,
            "availableMemoryBytes": current_available_memory}


def _finite_positive(value):
    return type(value) in (int, float) and math.isfinite(value) and value > 0


def inspect_capture(directory, *, nonce, fixture=FIXTURE):
    """Validate retained capture artifacts, independently of XCTest exit status.

    A positive result is capture completeness only. Inspector remains the sole
    mapping/parameter comparator and can still return NEEDS_REVIEW.
    """
    directory = Path(directory)
    coverage_path = directory / "editor-action-coverage.json"
    tree_path = directory / "editor-tree.json"
    manifest_path = directory / "screenshots-manifest.json"
    coverage, tree, shots = map(read_json, (coverage_path, tree_path, manifest_path))
    require(type(coverage) is dict and coverage.get("runId") == nonce
            and coverage.get("expectedShortcutName") == fixture, "CAPTURE_RUN_IDENTITY")
    required = ("axTreePersisted", "shortcutLaunched", "shortcutForegroundVerified",
                "shortcutExistsInLibrary", "editorOpened", "editorIdentityVerified",
                "scrollContainerFound")
    require(all(coverage.get(key) is True for key in required), "CAPTURE_NOT_COMPLETE")
    require(coverage.get("runtimeTriggerDispatched") is False
            and coverage.get("runtimeCallbackObservedInUI") is False,
            "RUNTIME_OBSERVED_UNEXPECTEDLY")
    require(coverage.get("captureStatus") == "EDITOR_CAPTURE_COMPLETE",
            "CAPTURE_PARTIAL")
    require(type(tree) is list and 0 < len(tree) <= 250000, "AX_TREE_SHAPE")
    require(type(shots) is list and 2 <= len(shots) <= 20, "SCROLL_PAGES_MISSING")
    require(type(coverage.get("totalPagesCaptured")) is int
            and coverage["totalPagesCaptured"] == len(shots), "PAGE_COUNT")
    expected_pages = list(range(1, len(shots) + 1))
    require([row.get("pageIndex") for row in shots if type(row) is dict] == expected_pages
            and all(type(row.get("pageIndex")) is int for row in shots),
            "PAGE_IDENTITIES")
    require(all(type(node) is dict and type(node.get("sourceScreenIndex")) is int
                and node["sourceScreenIndex"] in expected_pages for node in tree),
            "AX_PAGE_IDENTITY")
    require(all(type(node.get("nodeIndex")) is int and node["nodeIndex"] >= 0
                for node in tree), "AX_NODE_IDENTITY")
    identities = [(node["sourceScreenIndex"], node["nodeIndex"]) for node in tree]
    require(len(identities) == len(set(identities)), "AX_NODE_DUPLICATE")
    require(all(type(node.get("visible")) is bool for node in tree), "AX_VISIBLE_TYPE")
    top, bottom = set(), set()
    image_pins, digests = [], set()
    for row in shots:
        page = row["pageIndex"]
        page_nodes = [n for n in tree if n["sourceScreenIndex"] == page]
        require(page_nodes, "AX_PAGE_EMPTY")
        require(type(row.get("visibleNodeCount")) is int
                and row["visibleNodeCount"] == sum(n["visible"] for n in page_nodes),
                "VISIBLE_NODE_COUNT")
        name = row.get("fileName")
        require(type(name) is str and Path(name).name == name
                and re.fullmatch(r"[A-Za-z0-9_.-]+\.png", name), "IMAGE_FILENAME")
        image = directory / name
        image_pin = pin(image)
        require(row.get("imageSha256") == image_pin["sha256"], "IMAGE_HASH")
        raw = image.read_bytes()
        require(len(raw) >= 24 and raw[:8] == b"\x89PNG\r\n\x1a\n"
                and raw[12:16] == b"IHDR", "IMAGE_PNG")
        width, height = struct.unpack(">II", raw[16:24])
        require(width > 0 and height > 0
                and _finite_positive(row.get("viewportWidth"))
                and _finite_positive(row.get("viewportHeight")), "VIEWPORT")
        sx, sy = width / row["viewportWidth"], height / row["viewportHeight"]
        require(0.5 <= sx <= 4 and abs(sx - sy) <= 0.02, "VIEWPORT_IMAGE_SCALE")
        frame_digest = row.get("visibleLabelFrameDigest")
        require(type(frame_digest) is str and SHA.fullmatch(frame_digest), "FRAME_DIGEST")
        digests.add(frame_digest)
        image_pins.append(image_pin)
        for node in page_nodes:
            if not node["visible"]:
                continue
            values = [v for v in (node.get("label"), node.get("value")) if type(v) is str]
            if any("ANCHOR_CARD_01" in value for value in values):
                top.add(page)
            if any("ANCHOR_CARD_28" in value for value in values):
                bottom.add(page)
    require(top and bottom and min(top) < max(bottom), "SCROLL_ANCHORS_NOT_OBSERVED")
    require(len(digests) > 1, "SCROLL_UNCHANGED")
    require(len({value["sha256"] for value in image_pins}) > 1, "SCROLL_IMAGES_UNCHANGED")
    return {"status": "OBSERVED_CAPTURE_COMPLETE", "runNonce": nonce,
            "fixture": fixture, "pages": len(shots), "actualAXNodes": len(tree),
            "topAnchorPages": sorted(top), "bottomAnchorPages": sorted(bottom),
            "inputs": [pin(coverage_path), pin(tree_path), pin(manifest_path)],
            "images": image_pins, "runtimeExecuted": False,
            "actionCountIsNotVisibleStringCount": True,
            "mappingAcceptance": "DEFERRED_TO_UNCHANGED_INSPECTOR",
            "formalAcceptanceGranted": False}


def signing_provenance(value, *, source, unsigned, signed, compiler, action_count):
    """Bind the original signer v1.4 result; never promote it to import proof."""
    require(type(value) is dict and value.get("schemaVersion") == "1.4", "SIGNING_SCHEMA")
    expected = {"compilerCommitSha": compiler, "shortcutName": FIXTURE,
        "sourceFile": Path(source["path"]).name, "sourceSha256": source["sha256"],
        "unsignedFile": Path(unsigned["path"]).name, "unsignedPlistSha256": unsigned["sha256"],
        "unsignedByteSize": unsigned["bytes"], "nativeActionCount": action_count,
        "signedFile": Path(signed["path"]).name, "signedArtifactSha256": signed["sha256"],
        "signedByteSize": signed["bytes"], "headerMagic": "AEA1",
        "signingMethod": "HUBSIGN_REMOTE_SERVICE"}
    require(type(action_count) is int and action_count > 0, "SIGNING_ACTION_COUNT")
    require(all(type(value.get(key)) is type(item) and value[key] == item
                for key, item in expected.items()), "SIGNING_ARTIFACT_BINDING")
    require(verify_pin(signed).read_bytes().startswith(b"AEA1"), "SIGNED_AEA1_REQUIRED")
    verify_pin(source)
    verify_pin(unsigned)
    return {"status": "EXACT_SIGNING_PROVENANCE_BOUND", "boundFields": sorted(expected),
            "nativeImportProven": False, "runtimeExecuted": False}
