"""Ordinary Shortcuts archive diagnostic; never grants native File acceptance.

The ten carrier actions are compared with the independently retained original
plist after UUID renaming only. The instrumented program has its own identity.
Public Type/Count observations do not expose WFGenericFileContentItem classes.
"""
import base64
import copy
import hashlib
import json
from pathlib import Path
import plistlib

from export_unicode_diagnostic import params, action_is, attachment, string_value

FIXTURE_ID = "qa-file-archive-zip-diagnostic-v2"
SAMPLE_ID = "qa-file-archive-zip-diagnostic"
SOURCE_SHA256 = "b43f42f85b8dda06ccffecabe28849bc5899992a01ed13d3d834a9fce51aa5c0"
ORIGINAL_BASE = "docs/language-v2/evidence/p15-debug-export-native-file-20261127/evidence/native-file-archive-zip/originals/"
ORIGINALS = {
    "fixtures/qa-file-archive-zip-v2.cherri": "73fb0b7b090d7a404e4c58124997d6fbd26699cca99aa03c281cb7aaf80ff6d0",
    "compiled/qa-file-archive-zip-v2.shortcut": "5b6b8f92736dc77ef865a26322592cfa436a224572cff2d962d2cacb24481168",
    "expected/json-original.utf8": "539a079afd9ef25a7e6c893494300f86f9f8db22c9dc4b58bbb433d4e492c365",
    "expected/expectations.original.json": "7637b8889c0440ce93e53c76824da5c5b22ba47bf09a0afcf756d7048b509bb5",
}
ORIGINAL_BYTES64 = "ewogICJ6IjogMS4wLCAiYSI6IDFlMCwKICAidGV4dCI6ICLXqda414HXnNeV1rnXnSDwn42SIiwKICAiZXNjYXBlZCI6ICJcdTA1RTlcbiIKfQo="
TEXT_WITNESS = "ARCHIVE_FILE_TEXT_WITNESS"
DICTIONARY_WITNESS = "ARCHIVE_FILE_DICTIONARY_WITNESS"
PREFIX = "CHERRI_QA_ARCHIVE_FILE_DIAG"
CORE_NAMES = ("original", "archive", "extracted", "extractedCount", "named",
              "namedCount", "namedType", "namedBytes64", "namedStem", "namedExtension")
ENCODINGS = (
    ("extractedType64", "extractedType"), ("namedType64", "namedType"),
    ("binaryType64", "binaryType"), ("textType64", "textType"),
    ("dictionaryType64", "dictionaryType"), ("name64", "fullName"),
    ("binaryBytes64", "binaryWitness"), ("textBytes64", "textWitness"),
    ("dictionaryValue64", "dictionaryValue"),
)


def b64(value):
    return base64.b64encode(value.encode("utf-8")).decode("ascii")


FIELDS = (
    ("EXTRACTED_COUNT", "extractedCount", "1"),
    ("NAMED_COUNT", "namedCount", "1"),
    ("EXTRACTED_TYPE64", "extractedType64", b64("File")),
    ("NAMED_TYPE64", "namedType64", b64("File")),
    ("NAMED_BYTES64", "namedBytesBounded", ORIGINAL_BYTES64),
    ("NAME64", "name64", b64("cherri-debug.json")),
    ("BINARY_TYPE64", "binaryType64", b64("File")),
    ("TEXT_TYPE64", "textType64", b64("Text")),
    ("DICTIONARY_TYPE64", "dictionaryType64", b64("Dictionary")),
    ("BINARY_COUNT", "binaryCount", "1"),
    ("TEXT_COUNT", "textCount", "1"),
    ("DICTIONARY_COUNT", "dictionaryCount", "1"),
    ("BINARY_BYTES64", "binaryBytes64", "AQ=="),
    ("TEXT_BYTES64", "textBytes64", b64(TEXT_WITNESS)),
    ("DICTIONARY_VALUE64", "dictionaryValue64", b64(DICTIONARY_WITNESS)),
)
# These independent targets are never replaced with values from a callback.
EXPECTED = PREFIX + "".join(":" + label + "=" + value for label, _, value in FIELDS)


def require(condition, detail):
    if not condition:
        raise ValueError("FILE_ARCHIVE_ZIP_DIAGNOSTIC_CONTRACT: " + detail)


def originals(repo):
    result = {}
    for name, digest in ORIGINALS.items():
        raw = (Path(repo) / ORIGINAL_BASE / name).read_bytes()
        require(hashlib.sha256(raw).hexdigest() == digest, "original changed: " + name)
        result[name] = raw
    require(len(result["expected/json-original.utf8"]) == 83 and
            base64.b64encode(result["expected/json-original.utf8"]).decode("ascii") == ORIGINAL_BYTES64,
            "independent 83-byte oracle")
    return result


def verify_source(repo, fixture_id, source):
    if fixture_id != FIXTURE_ID:
        return None
    old = originals(repo)
    require(hashlib.sha256(source).hexdigest() == SOURCE_SHA256, "unreviewed instrumented source")
    expected = Path(repo) / "tools/shortcuts-simulator-qa/fixtures" / (FIXTURE_ID + ".cherri")
    require(expected.read_bytes() == source, "source differs from reviewed fixture")
    begin, end = b"// BEGIN PINNED ARCHIVE BODY\n", b"// END PINNED ARCHIVE BODY\n"
    require(source.count(begin) == source.count(end) == 1 and
            source.split(begin, 1)[1].split(end, 1)[0] == old["fixtures/qa-file-archive-zip-v2.cherri"],
            "original carrier body must remain byte-identical")
    return {"sourceSha256": SOURCE_SHA256, "originalSourceSha256": ORIGINALS["fixtures/qa-file-archive-zip-v2.cherri"],
            "originalBodyByteIdentical": True, "instrumentedProgramIsOriginal": False,
            "syntheticOnly": True, "internalContentClass": "NOT_OBSERVED",
            "appleRuntime": "NOT_RUN", "formalAcceptanceGranted": False}


def verify_graph(repo, fixture_id, actions):
    if fixture_id != FIXTURE_ID:
        return None
    old = originals(repo)
    original = plistlib.loads(old["compiled/qa-file-archive-zip-v2.shortcut"])["WFWorkflowActions"]
    require(len(original) == 11 and action_is(original[-1], "nothing"), "original terminal identity")
    require(isinstance(actions, list) and len(actions) == 105, "instrumented action inventory")
    named, by_uuid = {}, {}
    for index, action in enumerate(actions):
        p = params(action)
        uid, name = p.get("UUID"), p.get("CustomOutputName")
        if uid:
            require(isinstance(uid, str) and uid not in by_uuid, "duplicate producer UUID")
            by_uuid[uid] = (index, action)
        if name:
            named.setdefault(name, []).append((index, action))

    def get(name, kind=None):
        rows = named.get(name, [])
        require(len(rows) == 1, "missing or ambiguous producer " + name)
        index, action = rows[0]
        require(params(action).get("UUID") in by_uuid, "missing producer UUID " + name)
        if kind:
            require(action_is(action, kind), "wrong producer kind " + name)
        return index, action

    def ref(value, name, coercion=None):
        token = attachment(value)
        require(token.get("Type") == "ActionOutput" and
                token.get("OutputUUID") == params(get(name)[1])["UUID"], "wrong edge " + name)
        expected = [] if coercion is None else [{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": coercion}]
        require(token.get("Aggrandizements", []) == expected, "wrong coercion " + name)

    def linked(name, kind, source, key="WFInput"):
        _, action = get(name, kind)
        ref(params(action).get(key), source)
        return params(action)

    def producer(value):
        token = attachment(value)
        require(token.get("Type") == "ActionOutput" and not token.get("Aggrandizements") and
                token.get("OutputUUID") in by_uuid, "detached producer")
        return by_uuid[token["OutputUUID"]]

    def literal(value, text):
        _, action = producer(value)
        require(action_is(action, "gettext") and params(action).get("WFTextActionText") == text,
                "independent literal witness")

    def normalize(value, uuids):
        if isinstance(value, str):
            return "CORE_UUID:" + uuids[value] if value in uuids else value
        if isinstance(value, list):
            return [normalize(item, uuids) for item in value]
        if isinstance(value, dict):
            return {key: normalize(item, uuids) for key, item in value.items()}
        return value

    require(tuple(params(action).get("CustomOutputName") for action in original[:-1]) == CORE_NAMES,
            "original named inventory")
    positions = [get(name)[0] for name in CORE_NAMES]
    require(positions == list(range(5, 15)), "ten uninterrupted carrier actions")
    old_uuids = {params(action)["UUID"]: name for name, action in zip(CORE_NAMES, original)}
    new_uuids = {params(get(name)[1])["UUID"]: name for name in CORE_NAMES}
    require(normalize(original[:-1], old_uuids) == normalize(actions[5:15], new_uuids),
            "carrier differs beyond UUID renaming; complete collection and consumers required")
    require(params(get("original")[1])["WFTextActionText"].encode("utf-8") == old["expected/json-original.utf8"],
            "carrier input differs from independent bytes")

    # Preserve actual File, Text and Dictionary controls as separate producers.
    require(linked("extractedType", "getitemtype", "extracted") is not None, "extracted Type")
    binary = params(get("binaryWitness", "base64encode")[1])
    require(binary.get("WFEncodeMode") == "Decode", "binary witness decode")
    literal(binary.get("WFInput"), "AQ==")
    require(params(get("textWitness", "gettext")[1]).get("WFTextActionText") == TEXT_WITNESS,
            "independent Text witness")
    dictionary = params(get("dictionaryWitness", "dictionary")[1]).get("WFItems")
    require(dictionary == {"WFSerializationType": "WFDictionaryFieldValue", "Value": {"WFDictionaryFieldValueItems": [
        {"WFItemType": 0, "WFKey": {"WFSerializationType": "WFTextTokenString", "Value": {"string": "probe"}},
         "WFValue": {"WFSerializationType": "WFTextTokenString", "Value": {"string": DICTIONARY_WITNESS}}}]}},
        "independent Dictionary witness")
    for stem in ("binary", "text", "dictionary"):
        linked(stem + "Type", "getitemtype", stem + "Witness")
        require(linked(stem + "Count", "count", stem + "Witness", "Input").get("WFCountType") == "Items",
                "control count unit " + stem)
    require(linked("dictionaryValue", "getvalueforkey", "dictionaryWitness").get("WFDictionaryKey") == "probe",
            "actual Dictionary value")
    full = string_value(params(get("fullName", "gettext")[1]).get("WFTextActionText"))
    require(full.get("string") == "\ufffc.\ufffc" and set(full.get("attachmentsByRange", {})) == {"{0, 1}", "{2, 1}"},
            "actual full filename")
    for position, name in (("{0, 1}", "namedStem"), ("{2, 1}", "namedExtension")):
        ref({"WFSerializationType": "WFTextTokenAttachment", "Value": full["attachmentsByRange"][position]}, name)

    bounded = []
    for name, source in ENCODINGS:
        p = linked(name + "Raw", "base64encode", source)
        require(p.get("WFEncodeMode") == "Encode" and p.get("WFBase64LineBreakMode") == "None",
                "actual observed encoding " + name)
        bounded.append((name, name + "Raw"))
    bounded.append(("namedBytesBounded", "namedBytes64"))
    for name, raw in bounded:
        require(linked(name + "Length", "count", raw, "Input").get("WFCountType") == "Characters", "bound unit " + name)
        writes = [(index, action) for index, action in enumerate(actions)
                  if action_is(action, "setvariable") and params(action).get("WFVariableName") == name]
        require(len(writes) == 2, "bounded assignment inventory " + name)
        first, second = (index for index, _ in writes)
        require(second == first + 2, "bounded assignment order " + name)
        literal(params(actions[first]).get("WFInput"), "OVERSIZE")
        ref(params(actions[second]).get("WFInput"), raw)
        opening, closing = params(actions[first + 1]), params(actions[second + 1])
        require(action_is(actions[first + 1], "conditional") and action_is(actions[second + 1], "conditional") and
                opening.get("WFControlFlowMode") == 0 and closing.get("WFControlFlowMode") == 2 and
                opening.get("GroupingIdentifier") == closing.get("GroupingIdentifier") and
                opening.get("WFCondition") == 0 and opening.get("WFNumberValue") == 513,
                "512-character bound " + name)
        ref(opening.get("WFInput"), name + "Length", "WFNumberContentItem")

    value = string_value(params(get("finalSummary", "gettext")[1]).get("WFTextActionText"))
    expected_string, expected_attachments = PREFIX, {}
    bound_names = {name for name, _ in bounded}
    for label, name, _ in FIELDS:
        expected_string += ":" + label + "="
        expected_attachments["{%d, 1}" % len(expected_string)] = (
            {"Type": "Variable", "VariableName": name} if name in bound_names else
            {"Type": "ActionOutput", "OutputName": name, "OutputUUID": params(get(name)[1])["UUID"]})
        expected_string += "\ufffc"
    expected_string += "\n"
    expected_attachments["{%d, 1}" % len(expected_string)] = {
        "Type": "ActionOutput", "OutputName": "traceEnvelope", "OutputUUID": params(get("traceEnvelope", "gettext")[1])["UUID"]}
    expected_string += "\ufffc"
    require(value.get("string") == expected_string and value.get("attachmentsByRange") == expected_attachments,
            "all fifteen actual observations and trace must reach output")
    require(action_is(actions[-1], "output"), "terminal output")
    output = string_value(params(actions[-1]).get("WFOutput"))
    require(output.get("string") == "\ufffc" and set(output.get("attachmentsByRange", {})) == {"{0, 1}"}, "output attachment")
    ref({"WFSerializationType": "WFTextTokenAttachment", "Value": output["attachmentsByRange"]["{0, 1}"]}, "finalSummary")

    # The wrapper adds only local observation, trace and control-flow actions.
    allowed = {"appendvariable", "base64encode", "comment", "conditional", "count", "dictionary", "getitemname",
               "getitemtype", "gettext", "getvalueforkey", "makezip", "nothing", "output", "properties.files",
               "setitemname", "setvariable", "text.combine", "unzip"}
    require(all(action.get("WFWorkflowActionIdentifier") in {"is.workflow.actions." + name for name in allowed}
                for action in actions), "external, collection-collapsing or unreviewed action")
    require(sum(action_is(action, "makezip") for action in actions) == 1 and
            sum(action_is(action, "unzip") for action in actions) == 1 and
            sum(action_is(action, "setitemname") for action in actions) == 1, "carrier producer cardinality")
    clears = [(i, action) for i, action in enumerate(actions) if action_is(action, "nothing")]
    require(len(clears) == 1 and clears[0][0] == 1 and set(params(clears[0][1])) == {"UUID"} and
            action_is(actions[2], "setvariable") and params(actions[2]) == {"WFVariableName": "__cherri_debug_log"},
            "zero-input initializer")
    for index, anchor in ((0, "ANCHOR_CARD_01_TOP_HEADER"), (15, "ANCHOR_CARD_15_MID_CENTER"),
                          (103, "ANCHOR_CARD_28_BOTTOM_FOOTER")):
        require(action_is(actions[index], "comment") and params(actions[index]) == {"WFCommentActionText": anchor},
                "reviewed editor anchor")
    require(sum(action_is(action, "conditional") for action in actions) == 20 and
            sum(action_is(action, "setvariable") for action in actions) == 21 and
            sum(action_is(action, "appendvariable") for action in actions) == 2,
            "only declared bounded assignments and trace appenders")
    for index, stage, previous in ((3, "before", "setvariable"), (98, "after", "conditional")):
        require(action_is(actions[index], "gettext") and action_is(actions[index + 1], "appendvariable"),
                "trace producer and appender")
        trace = string_value(params(actions[index]).get("WFTextActionText"))
        trace_text = trace.get("string", "")
        require(trace_text.count("\ufffc") == 1, "actual trace timestamp")
        trace_data = json.loads(trace_text.replace("\ufffc", "CURRENT_DATE"))
        require(trace_data == {"schemaVersion": "1.4", "kind": "INLINE_DEBUG_ACTION", "stage": stage,
                              "label": "file-archive-zip", "stepSequence": index,
                              "actionIdentifier": "is.workflow.actions." + previous,
                              "timestampPrecision": "apple-currentdate", "valueType": "UNKNOWN_AT_TRACE_EVENT",
                              "timestamp": "CURRENT_DATE"} and
                trace.get("attachmentsByRange") == {"{%d, 1}" % trace_text.index("\ufffc"): {"Type": "CurrentDate"}},
                "source-bound before/after trace")
        token = attachment(params(actions[index + 1]).get("WFInput"))
        require(token == {"Type": "ActionOutput", "OutputName": "Text", "OutputUUID": params(actions[index])["UUID"]} and
                params(actions[index + 1]).get("WFVariableName") == "__cherri_qa_trace", "actual trace append")
    require(action_is(actions[100], "text.combine") and params(actions[100]).get("WFTextSeparator") == "New Lines" and
            attachment(params(actions[100]).get("text")) == {"Type": "Variable", "VariableName": "__cherri_qa_trace"},
            "actual collected trace")
    envelope = string_value(params(get("traceEnvelope", "gettext")[1]).get("WFTextActionText"))
    envelope_lines = envelope.get("string", "").split("\n")
    require(len(envelope_lines) == 3 and envelope_lines[1] == "\ufffc", "NDJSON envelope")
    for line, stage in ((envelope_lines[0], "collector_begin"), (envelope_lines[2], "collector_end")):
        require(json.loads(line) == {"schemaVersion": "1.4", "kind": "COLLECTOR_EVENT", "stage": stage,
                                    "runId": FIXTURE_ID, "traceTransport": "ndjson-stream",
                                    "collectorSentinel": "===CHERRI_QA_TRACE_NDJSON_V14==="}, "trace fixture identity")
    require(envelope.get("attachmentsByRange") == {"{%d, 1}" % (len(envelope_lines[0]) + 1):
            {"Type": "ActionOutput", "OutputName": "Combined Text", "OutputUUID": params(actions[100])["UUID"]}},
            "trace envelope must consume the actual combined events")

    def check_edges(value, consumer_index):
        if isinstance(value, dict):
            if value.get("Type") == "ActionOutput":
                require(value.get("OutputUUID") in by_uuid and by_uuid[value["OutputUUID"]][0] < consumer_index,
                        "every action-output reference must resolve to an earlier producer")
            for child in value.values():
                check_edges(child, consumer_index)
        elif isinstance(value, list):
            for child in value:
                check_edges(child, consumer_index)
    for index, action in enumerate(actions):
        check_edges(params(action), index)
    return {"status": "PASS_LOCAL_CAUSAL_GRAPH_ONLY", "instrumentedActionCount": len(actions),
            "originalActionCount": 11, "preservedCarrierActionCount": 10,
            "originalTerminalNothingReplacedByInstrumentedOutput": True,
            "coreActionMapping": [{"originalIndex": i, "originalUUID": params(original[i])["UUID"],
                                   "instrumentedIndex": positions[i], "instrumentedUUID": params(get(name)[1])["UUID"],
                                   "name": name} for i, name in enumerate(CORE_NAMES)],
            "wholeCollectionCounts": 2, "independentControls": 3, "actualObservationFields": len(FIELDS),
            "maximumCharactersPerEncodedObservation": 512, "internalContentClass": "NOT_OBSERVED",
            "appleRuntime": "NOT_RUN", "formalAcceptanceGranted": False}


def verify_causal_mutations(repo, fixture_id, actions):
    if fixture_id != FIXTURE_ID:
        return None
    verify_graph(repo, fixture_id, actions)

    def named(graph, name):
        return next(action for action in graph if params(action).get("CustomOutputName") == name)

    tests = []
    for name, source, key in (("named", "original", "WFInput"), ("extractedCount", "named", "Input"),
                              ("namedCount", "extracted", "Input"), ("namedType", "binaryWitness", "WFInput"),
                              ("namedBytes64", "original", "WFInput"), ("namedStem", "extracted", "WFInput"),
                              ("namedExtension", "extracted", "WFInput"), ("binaryType", "textWitness", "WFInput"),
                              ("dictionaryType", "named", "WFInput"), ("name64Raw", "textWitness", "WFInput")):
        def redirect(graph, n=name, s=source, k=key):
            attachment(params(named(graph, n))[k])["OutputUUID"] = params(named(graph, s))["UUID"]
        tests.append(("redirect-" + name, redirect))
    tests += [
        ("archive-format", lambda g: params(named(g, "archive")).update(WFArchiveFormat="tar")),
        ("carrier-implicit-input", lambda g: params(named(g, "named")).pop("WFInput")),
        ("collection-collapse", lambda g: named(g, "extracted").update(WFWorkflowActionIdentifier="is.workflow.actions.getitemfromlist")),
        ("extra-carrier", lambda g: g.insert(8, copy.deepcopy(named(g, "extracted")))),
        ("byte-literal-spelling", lambda g: params(named(g, "original")).update(WFTextActionText=params(named(g, "original"))["WFTextActionText"].replace("1e0", "1.0"))),
        ("count-unit", lambda g: params(named(g, "namedCount")).update(WFCountType="Characters")),
        ("name-extension", lambda g: params(named(g, "named")).update(WFName="cherri-debug.txt")),
        ("binary-encode", lambda g: params(named(g, "binaryWitness")).update(WFEncodeMode="Encode")),
        ("constant-summary", lambda g: params(named(g, "finalSummary")).update(WFTextActionText=EXPECTED)),
        ("constant-output", lambda g: params(g[-1]).update(WFOutput=EXPECTED)),
        ("unbounded-observation", lambda g: next(params(a) for a in g if action_is(a, "conditional") and params(a).get("WFControlFlowMode") == 0).update(WFNumberValue=100000)),
        ("duplicate-uuid", lambda g: params(named(g, "textWitness")).update(UUID=params(named(g, "binaryWitness"))["UUID"])),
        ("external-action", lambda g: g[0].update(WFWorkflowActionIdentifier="is.workflow.actions.geturl")),
        ("constant-trace", lambda g: params(named(g, "traceEnvelope")).update(WFTextActionText="")),
        ("wrong-trace-buffer", lambda g: attachment(params(g[100])["text"]).update(VariableName="unrelated")),
    ]
    rejected = []
    for label, mutate in tests:
        changed = copy.deepcopy(actions)
        mutate(changed)
        try:
            verify_graph(repo, fixture_id, changed)
        except ValueError:
            rejected.append(label)
        else:
            raise ValueError("FILE_ARCHIVE_ZIP_CAUSAL_MUTATION_SURVIVED: " + label)
    return {"status": "PASS_LOCAL_CAUSAL_MUTATIONS_ONLY", "rejected": rejected, "count": len(rejected),
            "appleRuntime": "NOT_RUN", "formalAcceptanceGranted": False}
