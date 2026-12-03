"""Synthetic negative controls; none of these fixtures is a native observation.

The public 83-byte oracle is exact. All process/action identities in these unit
fixtures are deliberately synthetic and cannot be supplied as case admission.
"""
import base64
import copy
import hashlib
import json
import plistlib
from pathlib import Path
import unittest

import native_file_diagnostic_protocol as protocol
import native_file_diagnostic_inputs as inputs
import native_file_diagnostic_admission as admission
import native_complete_cohort_replay as replay
import shortcut_library_identity as library

ORACLE = base64.b64decode("ewogICJ6IjogMS4wLCAiYSI6IDFlMCwKICAidGV4dCI6ICLXqda414HXnNeV1rnXnSDwn42SIiwKICAiZXNjYXBlZCI6ICJcdTA1RTlcbiIKfQo=")


def nil():
    return {"kind":"NIL", "present":False, "nativeClass":None}


def text(value):
    return {"kind":"NSSTRING", "present":True, "nativeClass":"__NSCFString", "value":value}


def number(value):
    return {"kind":"NSNUMBER", "present":True, "nativeClass":"__NSCFNumber",
            "cfTypeId":22, "cfBooleanTypeId":21, "value":value}


def mapping(entries=()):
    return {"kind":"NSDICTIONARY", "present":True, "nativeClass":"__NSDictionaryI",
            "cardinality":len(entries), "entries":list(entries)}


def collection(items):
    return {"kind":"WFCONTENTCOLLECTION", "present":True, "nativeClass":"WFContentCollection",
            "itemContainerClass":"__NSArrayI", "cardinality":len(items), "items":items}


def opaque_file(native_class="WFGenericFileContentItem"):
    descriptor={"kind":"WFOBJECTTYPE", "present":True, "nativeClass":"WFObjectType",
                "declaredClassName":text("WFFileRepresentation")}
    opaque={"kind":"UNOBSERVED", "present":True, "nativeClass":"WFFileRepresentation"}
    return {"kind":"WFCONTENTITEM", "present":True, "nativeClass":native_class,
            "representationSource":"stored-representationsByType",
            "representations":mapping([{"key":descriptor,"value":opaque}])}


def graph_fixture():
    actions=[{"WFWorkflowActionIdentifier":"is.workflow.actions.nothing"} for _ in range(105)]
    points={}
    for role,(index,identifier,name) in protocol.EXPECTED_ROLES.items():
        uuid=f"10000000-0000-4000-8000-{index:012d}"
        actions[index]={"WFWorkflowActionIdentifier":identifier,
                        "WFWorkflowActionParameters":{"CustomOutputName":name,"UUID":uuid}}
        points[role]={"index":index,"identifier":identifier,"parametersPresent":True,"uuidPresent":True,"uuid":uuid}
    actions[5]["WFWorkflowActionParameters"]["WFTextActionText"]=ORACLE.decode()
    for index,key,role in ((6,"WFInput","originalText"),(7,"WFArchive","archive"),
        (8,"Input","extractedCollection"),(9,"WFInput","extractedCollection"),
        (10,"Input","namedCollection"),(11,"WFInput","namedCollection"),
        (12,"WFInput","namedCollection"),(13,"WFInput","namedCollection"),
        (14,"WFInput","namedCollection"),(16,"WFInput","extractedCollection")):
        actions[index]["WFWorkflowActionParameters"][key]={"WFSerializationType":"WFTextTokenAttachment",
            "Value":{"Type":"ActionOutput","OutputName":protocol.EXPECTED_ROLES[role][2],
                     "OutputUUID":points[role]["uuid"]}}
    actions[6]["WFWorkflowActionParameters"]["WFArchiveFormat"]="zip"
    actions[9]["WFWorkflowActionParameters"].update(WFName="cherri-debug.json",WFDontIncludeFileExtension=False)
    return actions,points


def trace_fixture(actions, points):
    unsigned=plistlib.dumps({"WFWorkflowActions":actions})
    context={"executionProtocol":"ios-imported-workflow-engine/1","platform":"iOS",
        "signedImportExercised":True,"construction":"actual-signed-imported-stored-workflow",
        "macOSDiagnostic":False,"receiverSelfTest":False,
        "deviceRuntimeIdentifier":"com.apple.CoreSimulator.SimRuntime.iOS-27-2",
        "runNonce":"1"*32,"unsignedSHA256":hashlib.sha256(unsigned).hexdigest(),
        "storedGraphSHA256":"a"*64,"workflowUUID":"10000000-0000-4000-8000-999999999999"}
    rows=[]
    def row(kind,detail):
        rows.append({"schema":"cherri-native-complete-value-events/2","sequence":len(rows),
            "runNonce":context["runNonce"],"workflowUUID":context["workflowUUID"],
            "unsignedSHA256":context["unsignedSHA256"],"uptime":100.0+len(rows)/10,
            "frameId":"synthetic-root","kind":kind,"detail":detail})
    row("frame-start",{"parentFrameId":None,"parentInvocationId":None,
        "storedWorkflowUUID":context["workflowUUID"],"storedGraphSHA256":context["storedGraphSHA256"],"input":nil()})
    outputs={role:collection([opaque_file()]) for role in points}
    outputs.update(originalText=text(ORACLE.decode()),extractedCount=number(1),namedCount=number(1),
        namedBytes64=text(base64.b64encode(ORACLE).decode()),nameStem=text("cherri-debug"),
        nameExtension=text("json"),namedPublicType=text("Dictionary"),extractedPublicType=text("File"),
        textWitness=collection([text("synthetic text")]),dictionaryWitness=collection([mapping()]))
    for role,point in points.items():
        common={"invocationId":"synthetic-"+role,"index":point["index"],"identifier":point["identifier"],
                "actualUUID":point["uuid"],"actualClass":"SyntheticActionForUnitControl"}
        row("action-will-run",dict(common,input=nil(),processedParameters=mapping()))
        row("action-completed",dict(common,error=None,inputAtCompletion=nil(),output=outputs[role],controllerPendingInput=nil()))
    row("frame-finished",{"cancelled":False,"error":None,"output":text("synthetic final"),"actionOutputsAtFinish":mapping()})
    return context,rows


def encode_rows(rows):
    return b"".join(json.dumps(r,allow_nan=False,separators=(",",":")).encode()+b"\n" for r in rows)


class NativeFileDiagnosticControls(unittest.TestCase):
    def setUp(self):
        self.actions,self.points=graph_fixture()
        self.unsigned=plistlib.dumps({"WFWorkflowActions":self.actions})
        self.context,self.rows=trace_fixture(self.actions,self.points)

    def observe(self):
        return protocol.validate_raw_action_values(encode_rows(self.rows),context=self.context,
            action_points=self.points,actions=self.actions)

    def completion(self,role):
        return next(r["detail"] for r in self.rows if r["kind"]=="action-completed"
                    and r["detail"]["invocationId"]=="synthetic-"+role)

    def compile_fixture(self):
        # The source is the actual public registered fixture. Only this unit
        # control's compiler/process/custody metadata is synthetic.
        source=(Path(__file__).parent/"fixtures/qa-file-archive-zip-diagnostic-v2.cherri").read_bytes()
        pin=lambda data,path: {"path":path,"bytes":len(data),"sha256":hashlib.sha256(data).hexdigest()}
        source_path="/synthetic/qa-file-archive-zip-diagnostic-v2.cherri"
        binary={"path":"/synthetic/cherri","bytes":1,"sha256":"4"*64}
        packet={"compilerSource":{"commitSha":"1"*40,"treeSha":"2"*40,"sourceReceiptSHA256":"3"*64},
            "source":pin(source,"source.original.cherri"),"unsigned":pin(self.unsigned,"unsigned.original.plist")}
        before={"sha":"1"*40,"tree":"2"*40,"status":"","source":pin(source,source_path),"cli":binary}
        product=pin(self.unsigned,"/synthetic/qa-file-archive-zip-diagnostic-v2.shortcut")
        result={"schema_version":1,"exit_code":0,"timed_out":False,"parent_reaped":True,"group_absent":True,
            "source_stable":True,"pid":2345,"fresh_compiles":1,"new_builds":0,"tests":0,"native_executions":0,
            "source_edits":0,"historical_artifact_restored":False,"old_11_action_input_substituted":False,
            "source_before":before,"source_after":copy.deepcopy(before),"unsigned":product,"native_action_count":105,
            "argv":[binary["path"],"compile",source_path,"--skip-sign","-o",product["path"]],
            "files":[pin(source,source_path),pin(b"","/synthetic/stdout.original.txt"),pin(b"","/synthetic/stderr.original.txt")]}
        return result,{"compilerBinary":binary},packet,source

    def test_compiler_source_cannot_be_relabelled_as_controller_source(self):
        result,admission,packet,source=self.compile_fixture()
        packet["compilerSource"]["commitSha"]="5"*40
        with self.assertRaisesRegex(protocol.FixtureRejected,"DIAGNOSTIC_COMPILE_SOURCE_BEFORE_AFTER"):
            inputs.validate_compilation(result,admission,packet,source,self.unsigned,b"",b"")

    def test_compile_input_path_must_join_actual_source_bytes(self):
        result,admission,packet,source=self.compile_fixture()
        result["files"][0]["sha256"]="6"*64
        with self.assertRaisesRegex(protocol.FixtureRejected,"DIAGNOSTIC_COMPILE_ARGV_SOURCE_BYTES"):
            inputs.validate_compilation(result,admission,packet,source,self.unsigned,b"",b"")

    def test_unclosed_compiler_group_rejected(self):
        result,admission,packet,source=self.compile_fixture();result["group_absent"]=False
        with self.assertRaisesRegex(protocol.FixtureRejected,"DIAGNOSTIC_ACTUAL_COMPILE_CLOSURE"):
            inputs.validate_compilation(result,admission,packet,source,self.unsigned,b"",b"")

    def test_changed_compiler_binary_rejected(self):
        result,admission,packet,source=self.compile_fixture()
        result["source_after"]["cli"]["sha256"]="7"*64
        with self.assertRaises(protocol.FixtureRejected):
            inputs.validate_compilation(result,admission,packet,source,self.unsigned,b"",b"")

    def test_incomplete_compile_stream_rejected(self):
        result,admission,packet,source=self.compile_fixture()
        with self.assertRaisesRegex(protocol.FixtureRejected,"DIAGNOSTIC_COMPLETE_COMPILE_STREAM"):
            inputs.validate_compilation(result,admission,packet,source,self.unsigned,b"truncated",b"")

    def test_synthetic_raw_file_class_does_not_decode_or_grant_acceptance(self):
        value=protocol.project_outputs(self.observe(),ORACLE)
        self.assertTrue(value["nativeFileClassObserved"])
        self.assertFalse(value["storedFileRepresentationDecoded"])
        self.assertFalse(value["productionDebugExportFixed"])
        self.assertFalse(value["formalAcceptanceGranted"])

    def test_existing_strict_decoder_still_rejects_opaque_file(self):
        with self.assertRaises(protocol.FixtureRejected):
            protocol.observation.native_value(opaque_file())

    def test_public_file_label_cannot_promote_dictionary_class(self):
        self.completion("namedCollection")["output"]=collection([opaque_file("WFDictionaryContentItem")])
        self.completion("namedPublicType")["output"]=text("File")
        value=protocol.project_outputs(self.observe(),ORACLE)
        self.assertFalse(value["nativeFileClassObserved"])
        self.assertEqual(value["status"],"NOMINAL_FILE_CLASS_NOT_OBSERVED")

    def test_unknown_native_class_is_retained_without_file_promotion(self):
        self.completion("namedCollection")["output"]=collection([opaque_file("DifferentNativeContentItem")])
        value=protocol.project_outputs(self.observe(),ORACLE)
        self.assertEqual(value["producerClasses"]["namedCollection"]["itemClasses"],["DifferentNativeContentItem"])
        self.assertFalse(value["nativeFileClassObserved"])

    def test_first_item_of_two_files_is_not_complete_collection_proof(self):
        self.completion("namedCollection")["output"]=collection([opaque_file(),opaque_file()])
        with self.assertRaisesRegex(protocol.FixtureRejected,"FILE_NATIVE_COLLECTION_COUNT_JOIN"):
            protocol.project_outputs(self.observe(),ORACLE)

    def test_different_frame_cannot_supply_named_producer(self):
        value=self.observe();value["points"]["namedCollection"][0]["frameId"]="different"
        with self.assertRaisesRegex(protocol.FixtureRejected,"FILE_ORIGINAL_ROOT_PRODUCER"):
            protocol.project_outputs(value,ORACLE)

    def test_changed_exact_bytes_rejected(self):
        self.completion("namedBytes64")["output"]=text(base64.b64encode(ORACLE+b"\n").decode())
        with self.assertRaisesRegex(protocol.FixtureRejected,"FILE_EXACT83_BYTES"):
            protocol.project_outputs(self.observe(),ORACLE)

    def test_noncanonical_base64_rejected(self):
        self.completion("namedBytes64")["output"]=text(base64.b64encode(ORACLE).decode()+"\n")
        with self.assertRaises(protocol.FixtureRejected): protocol.project_outputs(self.observe(),ORACLE)

    def test_name_extension_cannot_be_dropped(self):
        self.completion("nameExtension")["output"]=text("")
        with self.assertRaisesRegex(protocol.FixtureRejected,"FILE_FULL_NAME"):
            protocol.project_outputs(self.observe(),ORACLE)

    def test_cardinality_witness_mismatch_rejected(self):
        self.completion("namedCount")["output"]=number(2)
        with self.assertRaisesRegex(protocol.FixtureRejected,"FILE_COMPLETE_COLLECTION_COUNT"):
            protocol.project_outputs(self.observe(),ORACLE)

    def test_boolean_cannot_be_count_one(self):
        self.completion("namedCount")["output"]={"kind":"CFBOOLEAN","present":True,"nativeClass":"__NSCFBoolean",
            "cfTypeId":21,"cfBooleanTypeId":21,"value":True}
        with self.assertRaises(protocol.FixtureRejected): protocol.project_outputs(self.observe(),ORACLE)

    def test_unknown_representation_cannot_gain_coerced_bytes(self):
        v=opaque_file();v["representations"]["entries"][0]["value"]["value"]="coerced"
        with self.assertRaises(protocol.FixtureRejected): protocol.bounded_raw_value(v)

    def test_collection_cardinality_must_match_all_items(self):
        v=collection([opaque_file()]);v["cardinality"]=2
        with self.assertRaises(protocol.FixtureRejected): protocol.bounded_raw_value(v)

    def test_representation_requires_original_stored_getter(self):
        v=opaque_file();v["representationSource"]="coercion"
        with self.assertRaises(protocol.FixtureRejected): protocol.bounded_raw_value(v)

    def test_depth_bound_is_preserved(self):
        v=nil()
        for _ in range(34): v=collection([v])
        with self.assertRaises(protocol.FixtureRejected): protocol.bounded_raw_value(v)

    def test_different_run_nonce_rejected(self):
        self.rows[2]["runNonce"]="2"*32
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_different_unsigned_artifact_rejected(self):
        self.rows[2]["unsignedSHA256"]="b"*64
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_different_stored_workflow_identity_rejected(self):
        self.rows[0]["detail"]["storedWorkflowUUID"]="20000000-0000-4000-8000-999999999999"
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_different_imported_graph_digest_rejected(self):
        self.rows[0]["detail"]["storedGraphSHA256"]="b"*64
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_callback_protocol_cannot_claim_stored_engine_class(self):
        self.context["executionProtocol"]="ios-shortcuts-x-callback/1"
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_receiver_self_test_cannot_claim_imported_native_run(self):
        self.context["receiverSelfTest"]=True
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_unsigned_import_cannot_be_admitted(self):
        self.context["signedImportExercised"]=False
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_replayed_sequence_rejected(self):
        self.rows[2]["sequence"]=self.rows[1]["sequence"]
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_action_uuid_mismatch_rejected(self):
        self.completion("namedCollection")["actualUUID"]="20000000-0000-4000-8000-999999999999"
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_action_identifier_mismatch_rejected(self):
        self.completion("namedCollection")["identifier"]="is.workflow.actions.gettext"
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_action_output_cannot_move_to_different_invocation(self):
        self.completion("namedCollection")["invocationId"]="synthetic-extractedCollection"
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_native_error_is_not_class_observation_success(self):
        self.completion("namedCollection")["error"]={"code":1}
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_missing_completion_rejected(self):
        self.rows.pop(-2)
        for i,row in enumerate(self.rows): row["sequence"]=i
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_cancelled_root_rejected(self):
        self.rows[-1]["detail"]["cancelled"]=True
        with self.assertRaises(protocol.FixtureRejected): self.observe()

    def test_named_class_requires_real_selected_invocation(self):
        value=self.observe();value["points"]["namedCollection"]=[]
        with self.assertRaises(protocol.FixtureRejected): protocol.project_outputs(value,ORACLE)

    def test_exact_registered_graph_contract(self):
        self.assertEqual(len(protocol.validate_graph(self.unsigned,ORACLE,self.points)),105)

    def test_first_item_aggrandizement_rejected(self):
        self.actions[9]["WFWorkflowActionParameters"]["WFInput"]["Value"]["Aggrandizements"]=[{"Type":"FirstItem"}]
        with self.assertRaises(protocol.FixtureRejected):
            protocol.validate_graph(plistlib.dumps({"WFWorkflowActions":self.actions}),ORACLE,self.points)

    def test_wrong_producer_edge_rejected(self):
        self.actions[9]["WFWorkflowActionParameters"]["WFInput"]["Value"]["OutputUUID"]=self.points["originalText"]["uuid"]
        with self.assertRaises(protocol.FixtureRejected):
            protocol.validate_graph(plistlib.dumps({"WFWorkflowActions":self.actions}),ORACLE,self.points)

    def test_changed_original_text_rejected(self):
        self.actions[5]["WFWorkflowActionParameters"]["WFTextActionText"]="{}"
        with self.assertRaises(protocol.FixtureRejected):
            protocol.validate_graph(plistlib.dumps({"WFWorkflowActions":self.actions}),ORACLE,self.points)

    def test_renamed_output_producer_rejected(self):
        self.actions[9]["WFWorkflowActionParameters"]["CustomOutputName"]="different"
        with self.assertRaises(protocol.FixtureRejected):
            protocol.validate_graph(plistlib.dumps({"WFWorkflowActions":self.actions}),ORACLE,self.points)

    def test_sixteen_action_substitute_rejected(self):
        with self.assertRaises(protocol.FixtureRejected):
            protocol.validate_graph(plistlib.dumps({"WFWorkflowActions":self.actions[:16]}),ORACLE,self.points)

    def test_original_whole_import_graph_mismatch_rejected(self):
        changed=copy.deepcopy(self.actions);changed[0]["WFWorkflowActionIdentifier"]="different"
        class Files:
            def read(_,pin,limit=None): return plistlib.dumps(changed)
        with self.assertRaisesRegex(protocol.FixtureRejected,"ORIGINAL_IMPORTED_WHOLE_ACTION_GRAPH"):
            replay._stored_library(Files(),{"storedActionsPlist":{}},self.unsigned,
                                   {"storedGraphSHA256":"a"*64},{"libraryRows":{}})

    def test_original_library_blob_change_rejected(self):
        _,digest=library.action_input(self.unsigned)
        class Files:
            def read(_,pin,limit=None):
                return {"stored":plistlib.dumps(self.actions),"before":b"a","after":b"b"}[pin]
        with self.assertRaisesRegex(protocol.FixtureRejected,"ORIGINAL_LIBRARY_BLOB_UNCHANGED"):
            replay._stored_library(Files(),{"storedActionsPlist":"stored","libraryBlobBefore":"before",
                "libraryBlobAfter":"after"},self.unsigned,{"storedGraphSHA256":digest},{"libraryRows":{}})


    def test_coordination_role_requires_one_safe_ascii_basename(self):
        for name in ("host_01", "restoration-proof", "a" * 128):
            self.assertEqual(admission.coordination_role_name(name), name)
        for name in (None, False, [], {}, "", ".", "..", "../escape", "safe/../escape",
                     "nested/role", "/absolute", "back\\slash", "safe\n", "bad\x00name", "שלום", "a" * 129):
            with self.subTest(role=repr(name)):
                with self.assertRaisesRegex(protocol.FixtureRejected, "COORDINATION_ORIGINAL_NAME"):
                    admission.coordination_role_name(name)


if __name__ == "__main__":
    unittest.main()
