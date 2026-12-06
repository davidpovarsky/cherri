"""Reuse exact preparation evidence without relabeling it as a child execution.

This supports one direct child of a retained original run. Parent repositories,
receipts and products remain in place and are revalidated before each child
phase. It never adopts boot, import, capture or native acceptance.
"""
from pathlib import Path
import plistlib
import uuid

from capture_contract import (
    BASE, PREFIX, FIXTURE, COMMIT, pin, read_json, require, signing_provenance,
    verify_pin,
)

REUSED_PHASES = ("compile", "sign", "build", "device")
SCHEMA = "cherri-owned-capture-continuation/1"
QA = "tools/shortcuts-simulator-qa"
PROJECT = QA + "/XcodeProject"


def _inside(path, root):
    path, root = Path(path), Path(root)
    require(path.is_absolute() and ".." not in path.parts, "CONTINUATION_ABSOLUTE_PATH")
    for item in (path, *path.parents):
        require(not item.is_symlink(), "CONTINUATION_SYMLINK")
    try:
        return path.relative_to(root)
    except ValueError:
        raise ValueError("CONTINUATION_PATH_SCOPE")


def _same_bytes(left, right):
    return left["bytes"] == right["bytes"] and left["sha256"] == right["sha256"]


def _inputs(frozen):
    root = Path(frozen["repository"])
    result = {}
    for value in frozen["inputs"]:
        relative = str(_inside(verify_pin(value), root))
        require(relative not in result, "CONTINUATION_DUPLICATE_INPUT")
        result[relative] = value
    return result


def _accepted_receipt(value, phase, parent):
    require(value.get("schema") == "cherri-owned-capture-phase/1"
            and value.get("phase") == phase and value.get("status") == "COMPLETED",
            "CONTINUATION_PHASE_NOT_ACCEPTED")
    require(value.get("sourceCommit") == parent["sourceCommit"]
            and value.get("runId") == parent["runId"]
            and value.get("runNonce") == parent["runNonce"],
            "CONTINUATION_PHASE_IDENTITY")
    require(value.get("runtimeExecuted") is False
            and value.get("formalAcceptanceGranted") is False,
            "CONTINUATION_NATIVE_CREDIT_FORBIDDEN")


def prepare_continuation(child, parent_run, checkpoint, *, load_parent, previous, git):
    parent_run = Path(parent_run)
    require(parent_run.is_absolute(), "CONTINUATION_ABSOLUTE_PATH")
    parent, parent_root = load_parent(parent_run)
    child_root = Path(child["repository"])
    require("continuation" not in parent, "CONTINUATION_CHAIN_UNSUPPORTED")
    require(parent["runRoot"] != child["runRoot"]
            and parent["repository"] != child["repository"]
            and parent["runId"] != child["runId"]
            and parent["runNonce"] != child["runNonce"],
            "CONTINUATION_CHILD_IDENTITY")
    require(parent.get("schema") == child.get("schema") == "cherri-owned-capture-frozen/1"
            and parent["host"] == child["host"]
            and parent["runtimeExecutionAllowed"] is child["runtimeExecutionAllowed"] is False,
            "CONTINUATION_HOST_RUNTIME")
    for key in ("task", "agentId", "baseCommit", "ownedPrefix", "host",
                "runtime", "deviceType", "deviceName"):
        require(parent["allocation"].get(key) == child["allocation"].get(key),
                "CONTINUATION_ALLOCATION_IDENTITY")
    require(parent["originalHarnessSourceCommit"] == child["originalHarnessSourceCommit"] == BASE
            and parent["compilerCommitSha"] == child["compilerCommitSha"],
            "CONTINUATION_PRODUCER_IDENTITY")
    require(COMMIT.fullmatch(parent["sourceCommit"])
            and COMMIT.fullmatch(child["sourceCommit"])
            and parent["sourceCommit"] != child["sourceCommit"]
            and child["controllerCommitSha"] == child["sourceCommit"],
            "CONTINUATION_SOURCE_IDENTITY")
    try:
        git(child_root, "merge-base", "--is-ancestor", parent["sourceCommit"], child["sourceCommit"])
    except Exception as error:
        raise ValueError("CONTINUATION_SOURCE_ANCESTRY") from error
    parent_inputs, child_inputs = _inputs(parent), _inputs(child)
    parent_qa = {key: value for key, value in parent_inputs.items() if key.startswith(QA + "/")}
    child_qa = {key: value for key, value in child_inputs.items() if key.startswith(QA + "/")}
    require(parent_qa and parent_qa.keys() == child_qa.keys()
            and all(_same_bytes(value, child_qa[key]) for key, value in parent_qa.items()),
            "CONTINUATION_HARNESS_SOURCE_CHANGED")
    fixture = PREFIX + FIXTURE + ".cherri"
    require(fixture in parent_inputs and fixture in child_inputs
            and _same_bytes(parent_inputs[fixture], child_inputs[fixture]),
            "CONTINUATION_FIXTURE_CHANGED")
    verify_pin(parent["compiler"])
    verify_pin(child["compiler"])
    require(_same_bytes(parent["compiler"], child["compiler"]), "CONTINUATION_COMPILER_CHANGED")

    checkpoint_path = verify_pin(checkpoint)
    checkpoint_value = read_json(checkpoint_path)
    require(checkpoint_value.get("schema") == "cherri-inspector-preparation-checkpoint/1"
            and checkpoint_value.get("sourceCommit") == parent["sourceCommit"]
            and checkpoint_value.get("runId") == parent["runId"]
            and checkpoint_value.get("host") == parent["host"]
            and checkpoint_value.get("task") == child["allocation"]["task"]
            and checkpoint_value.get("agent") == child["allocation"]["agentId"],
            "CONTINUATION_CHECKPOINT_IDENTITY")
    checkpoint_pins = {}
    for value in checkpoint_value["members"]:
        require(value["path"] not in checkpoint_pins, "CONTINUATION_DUPLICATE_CHECKPOINT_PIN")
        checkpoint_pins[value["path"]] = value
    parent_freeze_pin = pin(parent_run / "freeze.json")
    require(checkpoint_pins.get(parent_freeze_pin["path"]) == parent_freeze_pin,
            "CONTINUATION_PARENT_FREEZE_CHANGED")
    phases, receipts = {}, {}
    for name in REUSED_PHASES:
        path, value = previous(parent_run, name)
        _inside(path, parent_run)
        _accepted_receipt(value, name, parent)
        phases[name] = pin(path)
        require(checkpoint_pins.get(str(path)) == phases[name],
                "CONTINUATION_PARENT_RECEIPT_CHANGED")
        receipts[name] = value

    compiled = receipts["compile"]["result"]
    require(compiled["source"] == parent_inputs[fixture], "CONTINUATION_COMPILE_SOURCE")
    unsigned = verify_pin(compiled["unsigned"])
    _inside(unsigned, parent_run)
    actions = plistlib.loads(unsigned.read_bytes()).get("WFWorkflowActions")
    require(type(actions) is list and type(compiled["nativeActionCount"]) is int
            and len(actions) == compiled["nativeActionCount"] > 0
            and compiled["actionIdentifiers"] == [
                action.get("WFWorkflowActionIdentifier") for action in actions],
            "CONTINUATION_COMPILED_GRAPH")
    for output in compiled["actualOutputs"]:
        _inside(verify_pin(output), parent_run)
    require(compiled["unsigned"] in compiled["actualOutputs"], "CONTINUATION_COMPILE_OUTPUT")

    signed = receipts["sign"]["result"]
    require(signed["source"] == compiled["source"] and signed["unsigned"] == compiled["unsigned"],
            "CONTINUATION_SIGN_INPUT_CHANGED")
    signed_path = verify_pin(signed["signed"])
    _inside(signed_path, parent_run)
    signed_bytes = signed_path.read_bytes()
    require(len(signed_bytes) >= 16 and signed_bytes[:4] == b"AEA1"
            and any(signed_bytes[4:]), "CONTINUATION_AEA1_REQUIRED")
    provenance_path = verify_pin(signed["provenance"])
    _inside(provenance_path, parent_run)
    provenance = read_json(provenance_path)
    binding = signing_provenance(provenance, source=compiled["source"],
        unsigned=compiled["unsigned"], signed=signed["signed"],
        compiler=parent["compilerCommitSha"], action_count=compiled["nativeActionCount"])
    require(signed["provenanceFields"] == provenance and signed["binding"] == binding,
            "CONTINUATION_SIGN_PROVENANCE")

    built = receipts["build"]["result"]
    require(built["builtHarnessCommitSha"] == parent["builtHarnessCommitSha"] == parent["sourceCommit"],
            "CONTINUATION_BUILT_HARNESS_IDENTITY")
    stage = Path(phases["build"]["path"]).parent / "XcodeProject"
    copied_path = verify_pin(built["harnessSource"])
    _inside(copied_path, parent_run)
    copied = read_json(copied_path)
    require(type(copied) is list and copied, "CONTINUATION_HARNESS_COPY_MISSING")
    staged_names = set()
    for value in copied:
        relative = str(_inside(verify_pin(value), stage))
        require(relative not in staged_names, "CONTINUATION_DUPLICATE_HARNESS_COPY")
        staged_names.add(relative)
        key = PROJECT + "/" + relative
        require(key in child_qa and _same_bytes(value, child_qa[key]),
                "CONTINUATION_HARNESS_COPY_CHANGED")
    require(staged_names == {key[len(PROJECT) + 1:] for key in child_qa if key.startswith(PROJECT + "/")},
            "CONTINUATION_HARNESS_COPY_COVERAGE")
    products_root = parent_run / "DerivedData/Build/Products"
    _inside(verify_pin(built["xctestrun"]), products_root)
    require(type(built["products"]) is list and built["products"], "CONTINUATION_PRODUCTS_MISSING")
    product_paths = set()
    for value in built["products"]:
        path = verify_pin(value)
        _inside(path, products_root)
        require(str(path) not in product_paths, "CONTINUATION_DUPLICATE_PRODUCT")
        product_paths.add(str(path))
    actual_products = {str(path) for app in products_root.glob("*/*.app")
        for path in app.rglob("*") if path.is_file() and not path.is_symlink()}
    require(product_paths == actual_products, "CONTINUATION_PRODUCT_SET_CHANGED")

    device = receipts["device"]["result"]
    owner_path = verify_pin(device["ownerRecord"])
    _inside(owner_path, parent_run)
    owner = read_json(owner_path)
    require(owner.get("schema") == "cherri-owned-simulator-selection/1"
            and owner.get("sourceCommit") == parent["sourceCommit"]
            and owner.get("runId") == parent["runId"]
            and owner.get("udid") == device["udid"]
            and str(uuid.UUID(device["udid"])).upper() == device["udid"]
            and owner.get("deviceName") == child["allocation"]["deviceName"]
            and owner.get("deviceTypeIdentifier") == child["allocation"]["deviceType"]
            and owner.get("runtimeId") == child["allocation"]["runtime"],
            "CONTINUATION_DEVICE_OWNER_IDENTITY")
    return {"schema": SCHEMA, "parentFreeze": pin(parent_run / "freeze.json"),
            "parentCheckpoint": checkpoint,
            "parentRunRoot": str(parent_run), "parentSourceCommit": parent["sourceCommit"],
            "parentRunId": parent["runId"], "phases": phases,
            "builtHarnessCommitSha": built["builtHarnessCommitSha"],
            "deviceOwnerSourceCommit": owner["sourceCommit"],
            "deviceOwnerRunId": owner["runId"], "deviceUdid": owner["udid"],
            "reusedNativeAcceptance": False}


def validate_continuation(child, *, load_parent, previous, git):
    reference = child["continuation"]
    require(reference.get("schema") == SCHEMA
            and set(reference.get("phases", {})) == set(REUSED_PHASES),
            "CONTINUATION_REFERENCE_SHAPE")
    parent_path = verify_pin(reference["parentFreeze"])
    require(parent_path == Path(reference["parentRunRoot"]) / "freeze.json",
            "CONTINUATION_PARENT_FREEZE_PATH")
    expected = prepare_continuation(child, reference["parentRunRoot"], reference["parentCheckpoint"],
        load_parent=load_parent, previous=previous, git=git)
    require(reference == expected, "CONTINUATION_REFERENCE_CHANGED")
    require(child["builtHarnessCommitSha"] == expected["builtHarnessCommitSha"],
            "CONTINUATION_BUILT_HARNESS_IDENTITY")
    return reference
