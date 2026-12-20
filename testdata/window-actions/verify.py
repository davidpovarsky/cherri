"""Check the unsigned workflow produced by the current Cherri compiler."""
import json
import plistlib
import sys
from pathlib import Path

with Path(sys.argv[1]).open("rb") as f:
    workflow = plistlib.load(f)
with (Path(__file__).parent / "Metadata.appintents" / "extract.actionsdata").open() as f:
    metadata = json.load(f)

app_actions = {}
opened_app = None
named_getters = {}
for action in workflow["WFWorkflowActions"]:
    identifier = action["WFWorkflowActionIdentifier"]
    parameters = action.get("WFWorkflowActionParameters", {})
    if "AppIntentDescriptor" in parameters:
        descriptor = parameters["AppIntentDescriptor"]
        bundle = descriptor["BundleIdentifier"]
        native_name = descriptor["AppIntentIdentifier"]
        assert native_name in metadata["actions"], descriptor
        assert identifier == f"{bundle}.{native_name}", (identifier, descriptor)
        app_actions[(bundle, native_name)] = parameters
    if identifier == "is.workflow.actions.showresult":
        for candidate in parameters.values():
            value = candidate.get("Value", {}) if isinstance(candidate, dict) else {}
            if isinstance(value, dict) and value.get("Aggrandizements"):
                named_getters[value["Aggrandizements"][0]["PropertyName"]] = value["OutputUUID"]
            for token in value.get("attachmentsByRange", {}).values() if isinstance(value, dict) else []:
                if token.get("Aggrandizements"):
                    named_getters[token["Aggrandizements"][0]["PropertyName"]] = token["OutputUUID"]
    if identifier == "is.workflow.actions.openapp":
        assert opened_app is None
        opened_app = parameters

bundles = {
    "com.davidpovarsky.chavrusatext", "com.itorah.vreader", "com.vreader.app",
    "com.shahidy.iikb", "com.itorah.chavrusachat", "com.davidpovarsky.NotebookHebrew",
    "io.anytype.app.NA6HPWARQ2", "com.itorah.hanlinminiapps",
}
assert set(app_actions) == {(b, a) for b in bundles for a in metadata["actions"]}, app_actions
asufa = app_actions["com.itorah.vreader", "GetAppWindowLocation"]
binding = opened_app["WFWindowingFormat"]
assert binding["WFSerializationType"] == "WFTextTokenAttachment", binding
assert binding["Value"]["Type"] == "ActionOutput", binding
assert binding["Value"]["OutputUUID"] == asufa["UUID"], binding
property_ref, = binding["Value"]["Aggrandizements"]
assert property_ref["Type"] == "WFPropertyVariableAggrandizement", binding
native_property = next(p for p in metadata["entities"]["AppWindowLocationResult"]["properties"]
                       if p["identifier"] == "openAppWindowingFormat")
assert property_ref["PropertyName"] == native_property["identifier"], binding
assert native_property["valueType"] == {"primitive": {"wrapper": {"typeIdentifier": 0}}}
location_properties = {p["identifier"]: p for p in metadata["entities"]["AppWindowLocationResult"]["properties"]}
details_properties = {p["identifier"]: p for p in metadata["entities"]["AppWindowDetailsResult"]["properties"]}
assert location_properties["position"]["valueType"] == {"linkEnumeration": {"wrapper": {"identifier": "WindowPosition"}}}
assert details_properties["width"]["valueType"] == {"primitive": {"wrapper": {"typeIdentifier": 7}}}
assert named_getters["position"] == asufa["UUID"], named_getters
assert named_getters["width"] == app_actions["com.itorah.vreader", "GetAppWindowDetails"]["UUID"], named_getters
print("Verified 16 app actions, two named typed getters, and Open App text attachment UUID")
