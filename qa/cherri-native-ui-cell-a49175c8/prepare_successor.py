"""Prepare the exact 37020c43 UI-cell successor; never import or run its controller."""
from pathlib import Path
import ast
import difflib
import hashlib
import json

ROOT = Path(__file__).resolve().parent
ORIGINAL = ROOT.parent / "cherri-native-ui-cell-555c9cb6/candidate"
SOURCE = "37020c4315cf2284ba0efb4fd3abc65cd218910f"
PREVIOUS_SOURCE = "2eac59ff74d219ea8521c38f40ecbb01aa278bff"
ADDED_SELECTOR = "CherriUITests/NativeSourceParameterUITests/testScriptParameterListAndReentryKeepPublishedDraftAndSingleUndo"
PINS = {
    "native_ui_cell.py": "eb628156a63a395c7d5c2f1bf67fad2fbd8078e465b4b88c1e8e6b9515e32f13",
    "native24_ui_cell_555c9cb6.py": "3e8ac350d80b9da68e29fef92501cf785c71235d8dabc71d3ec9765bb6cce878",
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def original(name):
    raw = (ORIGINAL / name).read_bytes()
    assert sha(raw) == PINS[name], ("ORIGINAL_INPUT_PIN", name)
    return raw.decode("utf-8")


def replace_exact(text, old, new, count=1):
    assert text.count(old) == count, ("EXACT_REPLACEMENT_COUNT", old, count)
    return text.replace(old, new)


def functions(text):
    lines = text.splitlines(True)
    return {node.name: "".join(lines[node.lineno - 1:node.end_lineno])
            for node in ast.parse(text).body
            if isinstance(node, (ast.FunctionDef, ast.ClassDef))}


def write_once(name, text):
    path = ROOT / name
    raw = text.encode("utf-8")
    if path.exists():
        assert path.read_bytes() == raw, ("EXISTING_OUTPUT_DIFFERS", name)
    else:
        with path.open("xb") as stream:
            stream.write(raw)


before_helper = original("native_ui_cell.py")
helper = replace_exact(before_helper, f'SOURCE = "{PREVIOUS_SOURCE}"', f'SOURCE = "{SOURCE}"')
helper = replace_exact(helper, "FROZEN_QA_SOURCE_2EAC_REQUIRED", "FROZEN_QA_SOURCE_37020C43_REQUIRED")
anchor = '    "testNestedParameterPublishesExactCodeWhileKeyboardRemainsFocused",\n'
addition = '    "testScriptParameterListAndReentryKeepPublishedDraftAndSingleUndo",\n'
helper = replace_exact(helper, anchor, anchor + addition)
assert helper.replace(addition, "").replace(SOURCE, PREVIOUS_SOURCE).replace(
    "FROZEN_QA_SOURCE_37020C43_REQUIRED", "FROZEN_QA_SOURCE_2EAC_REQUIRED") == before_helper
ast.parse(helper)
helper_sha = sha(helper.encode("utf-8"))

before_controller = original("native24_ui_cell_555c9cb6.py")
controller = replace_exact(before_controller, "native-ui-cell-555c9cb6-config.json",
                           "native-ui-cell-a49175c8-config.json", 3)
controller = replace_exact(controller, "native_ui_cell.py", "native_ui_cell_a49175c8.py", 2)
controller = replace_exact(controller, PINS["native_ui_cell.py"], helper_sha)
assert controller.replace("native-ui-cell-a49175c8-config.json", "native-ui-cell-555c9cb6-config.json").replace(
    "native_ui_cell_a49175c8.py", "native_ui_cell.py").replace(
    helper_sha, PINS["native_ui_cell.py"]) == before_controller
ast.parse(controller)
assert functions(controller) == functions(before_controller)
unchanged_helper = [name for name, body in functions(before_helper).items()
                    if functions(helper)[name] == body]
assert set(functions(before_helper)) - set(unchanged_helper) == {"validate_scope"}

outputs = {
    "native_ui_cell_a49175c8.py": helper,
    "native24_ui_cell_a49175c8.py": controller,
}
for name, text in outputs.items():
    write_once(name, text)

patch = ""
for old_name, new_name, before, after in [
    ("candidate/native_ui_cell.py", "native_ui_cell_a49175c8.py", before_helper, helper),
    ("candidate/native24_ui_cell_555c9cb6.py", "native24_ui_cell_a49175c8.py", before_controller, controller),
]:
    patch += "".join(difflib.unified_diff(before.splitlines(True), after.splitlines(True),
        fromfile="a/qa/cherri-native-ui-cell-555c9cb6/" + old_name,
        tofile="b/qa/cherri-native-ui-cell-a49175c8/" + new_name))
write_once("source_delta.patch", patch)
review = {
    "status": "SOURCE_PREPARATION_NOT_NATIVE_ACCEPTANCE",
    "applicationSource": SOURCE, "previousApplicationSource": PREVIOUS_SOURCE,
    "originalInputsSHA256": PINS, "newConfigurableSelector": ADDED_SELECTOR,
    "originalSourceAndSelectorControlsReplayed": False,
    "helperChanges": ["exact frozen source", "source rejection diagnostic", "one configurable selector"],
    "controllerChanges": ["private config filename (3 references)", "private helper filename (2 references)", "exact helper SHA256"],
    "controllerFunctionsUnchanged": sorted(functions(controller)),
    "helperFunctionsUnchanged": sorted(unchanged_helper),
    "helperValidateScopeOnlyDiagnosticTextChanged": True,
    "originalFamiliesAndAllOtherHelperBytesPreserved": True,
    "originalControllerOtherBytesPreserved": True,
    "configurationPin": "REVIEW_REQUIRED_CELL_CONFIGURATION_SHA256",
    "runnableConfigurationProvided": False,
    "outputs": {name: {"bytes": len(text.encode("utf-8")), "sha256": sha(text.encode("utf-8"))}
                for name, text in outputs.items()},
    "nativeTestsExecuted": 0, "sourceAcceptance": None, "cellAcceptance": None,
    "environmentReceipt": None, "rootVisualReview": None,
}
write_once("SOURCE_REVIEW.json", json.dumps(review, indent=2) + "\n")
print(json.dumps(review))
