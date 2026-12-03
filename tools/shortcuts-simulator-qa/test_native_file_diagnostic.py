"""Synthetic negative controls; none of these fixtures is a native observation.

The public 83-byte oracle is exact. All process/action identities in these unit
fixtures are deliberately synthetic and cannot be supplied as case admission.
"""
import base64
import copy
import hashlib
import json
import plistlib
import os
import tempfile
from pathlib import Path
import unittest

import native_file_diagnostic_protocol as protocol
import native_file_diagnostic_inputs as inputs
import native_file_diagnostic_admission as admission
import native_file_diagnostic_signing as signing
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



class NativeFileExistingAMD64SigningControls(unittest.TestCase):
    """Synthetic decoded records only; no real signer or native proof is made.

    Signing guards use native_caller_input_owner.require, which raises ValueError.
    Match that contract and the exact code; trace/graph guards use FixtureRejected.
    """
    def fixture(self):
        ident={"st_dev":1,"st_ino":2,"st_mode":0o100775,"st_uid":1001,"st_gid":1000,
               "st_nlink":1,"st_size":signing.AMD64_BINARY_PIN["bytes"],"st_mtime_ns":3,"st_ctime_ns":4}
        binary=dict(signing.AMD64_BINARY_PIN,path=signing.AMD64_BINARY_PATH,identity=ident)
        fork={"source":signing.AMD64_SOURCE,"tree":signing.AMD64_TREE,"file":binary,
              "buildInfo":dict(signing.AMD64_INFO_PIN)}
        commands=[];groups=[]
        for i,name in enumerate(signing.AMD64_COMMAND_NAMES,100):
            commands.append({"name":name,"pid":i,"pgid":i,"sid":i,"status":"PASS","exitCode":0,
                "error":None,"cancelled":False,"timedOut":False,"wholeDeadlineExceeded":False,
                "cleanup":{"parentReaped":True,"after":{"state":"ABSENT"},"errors":[]},
                "stdout":{"complete":True},"stderr":{"complete":True}})
            groups.append({"name":name,"pgid":i,"observation":{"state":"ABSENT"}})
        build={"schema":"cherri-performance-same-go-two-builds/1",
            "status":"PASS_TWO_SAME_GO127_NATIVE_AMD64_BUILDS","failures":[],"sourceMutations":0,
            "binaries":{"fork":fork,"upstream":{"synthetic":True}},"commands":commands,"groups":groups}
        custody={"schema":"cherri-performance-two-builds-original-custody/1",
            "status":"PASS_ORIGINAL_TWO_BUILDS_CURRENT_SOURCE_CUSTODY","failures":[],
            "sourceAndGitUnchanged":True,"toolsUnchanged":True,"buildsRepeated":0,"actualBuilds":2,
            "actualMetadataCommands":2,"binaries":copy.deepcopy(build["binaries"]),"groups":copy.deepcopy(groups)}
        admitted={"signerSource":{"commitSha":signing.AMD64_SOURCE,"treeSha":signing.AMD64_TREE,
            "sourceReceiptSHA256":signing.AMD64_CUSTODY_PIN["sha256"]},
            "signerBinary":dict(signing.AMD64_BINARY_PIN),"signerBuildInfo":dict(signing.AMD64_INFO_PIN)}
        return build,custody,admitted

    def test_distinct_amd64_build_schema_preserves_actual_source_role(self):
        b,c,a=self.fixture()
        self.assertEqual(signing.validate_amd64_build_records(b,c,a),b["binaries"]["fork"]["file"])
        self.assertNotEqual(b["status"],"PASS_ORIGINAL_PAIR_RESTORED_AND_ACTUAL_CAPABILITIES")

    def test_wrong_amd64_signer_source_is_not_relabelled(self):
        b,c,a=self.fixture();a["signerSource"]["commitSha"]="0"*40
        with self.assertRaisesRegex(ValueError,r"\AACTUAL_AMD64_SIGNER_SOURCE\Z"):
            signing.validate_amd64_build_records(b,c,a)

    def test_amd64_build_custody_cannot_change_the_binary(self):
        b,c,a=self.fixture();c["binaries"]["fork"]["file"]["sha256"]="0"*64
        with self.assertRaisesRegex(ValueError,r"\AAMD64_BUILD_CUSTODY_BINARY_JOIN\Z"):
            signing.validate_amd64_build_records(b,c,a)

    def test_amd64_build_requires_every_original_process_and_closing_group(self):
        for field,value in (("exitCode",1),("timedOut",True),("wholeDeadlineExceeded",True)):
            b,c,a=self.fixture();b["commands"][0][field]=value
            with self.subTest(field=field),self.assertRaisesRegex(ValueError,r"\AAMD64_ORIGINAL_BUILD_PROCESS_CLOSURE\Z"):
                signing.validate_amd64_build_records(b,c,a)
        b,c,a=self.fixture();c["groups"][0]["observation"]["state"]="LIVE"
        with self.assertRaisesRegex(ValueError,r"\AAMD64_ORIGINAL_AND_CUSTODY_GROUP_CLOSURE\Z"):
            signing.validate_amd64_build_records(b,c,a)

    def test_amd64_identity_cannot_inherit_historical_signer_path_or_owner(self):
        b,c,a=self.fixture();binary=signing.validate_amd64_build_records(b,c,a);i=binary["identity"]
        actual={"path":binary["path"],"bytes":binary["bytes"],"sha256":binary["sha256"],"uid":1001,
            "gid":1000,"mode":0o775,"dev":i["st_dev"],"ino":i["st_ino"],"mtime_ns":3,"ctime_ns":4}
        signing.validate_amd64_runtime_identity(actual,binary)
        for field,value in (("path","/mnt/development/projects/agent-workspaces/cherri-remote/old/cherri"),
                            ("uid",1002),("mode",0o700),("ino",999)):
            with self.subTest(field=field),self.assertRaisesRegex(ValueError,r"\AACTUAL_AMD64_SIGNER_RUNTIME_IDENTITY\Z"):
                signing.validate_amd64_runtime_identity(dict(actual,**{field:value}),binary)

    def test_amd64_mode_must_equal_actual_0775_not_guessed_0755(self):
        b,c,a=self.fixture()
        binary=signing.validate_amd64_build_records(b,c,a)
        self.assertEqual(binary["identity"]["st_mode"],0o100775)
        changed=copy.deepcopy(b)
        changed["binaries"]["fork"]["file"]["identity"]["st_mode"]=0o100755
        changed_custody=copy.deepcopy(c)
        changed_custody["binaries"]=copy.deepcopy(changed["binaries"])
        with self.assertRaisesRegex(ValueError,r"\AACTUAL_AMD64_BINARY_PHYSICAL_KIND\Z"):
            signing.validate_amd64_build_records(changed,changed_custody,a)
        i=binary["identity"]
        actual={"path":binary["path"],"bytes":binary["bytes"],"sha256":binary["sha256"],
            "uid":1001,"gid":1000,"mode":0o755,"dev":i["st_dev"],"ino":i["st_ino"],
            "mtime_ns":i["st_mtime_ns"],"ctime_ns":i["st_ctime_ns"]}
        with self.assertRaisesRegex(ValueError,r"\AACTUAL_AMD64_SIGNER_RUNTIME_IDENTITY\Z"):
            signing.validate_amd64_runtime_identity(actual,binary)

    def actor_fixture(self):
        b,c,a=self.fixture()
        binary=signing.validate_amd64_build_records(b,c,a)
        result={"signerCompilerCommitSha":signing.AMD64_SOURCE,"compilerCommitSha":"a"*40,
            "signerBinary":dict(signing.AMD64_BINARY_PIN,path=signing.AMD64_BINARY_PATH,
                uid=1001,gid=1000,mode=0o775),
            "signingActorBefore":dict(signing.AMD64_SIGNING_ACTOR),
            "signingActorAfter":dict(signing.AMD64_SIGNING_ACTOR)}
        prepared={"unsigned":"/owned/public.unsigned.shortcut","signed":"/owned/public.shortcut",
            "source":"/owned/source.original.cherri","manifest":"/owned/provenance.original.json"}
        return result,prepared

    def test_amd64_signing_argv_uses_exact_existing_owner_actor(self):
        result,prepared=self.actor_fixture()
        argv=signing.expected_argv(result,prepared)
        self.assertEqual(argv[:5],["/usr/sbin/runuser","-u","d_povarsky","--",signing.AMD64_BINARY_PATH])
        self.assertEqual(argv[5:],["sign",prepared["unsigned"],"--output",prepared["signed"],
            "--signing-server",signing.SIGNING_SERVER,"--source-file",prepared["source"],
            "--compiler-sha",result["compilerCommitSha"],"--manifest-out",prepared["manifest"]])

    def test_amd64_actor_and_binary_identity_cannot_be_relabelled(self):
        for stage in ("signingActorBefore","signingActorAfter"):
            for field,value in (("name","chatgpt-agent"),("uid",1002),("gid",1003)):
                result,prepared=self.actor_fixture();result[stage][field]=value
                with self.subTest(stage=stage,field=field),self.assertRaisesRegex(ValueError,r"\AAMD64_EXISTING_ACTOR_BEFORE_AFTER\Z"):
                    signing.expected_argv(result,prepared)
        for field,value in (("path","/other/cherri"),("sha256","0"*64),("uid",1002),("gid",1002),("mode",0o755)):
            result,prepared=self.actor_fixture();result["signerBinary"][field]=value
            with self.subTest(field=field),self.assertRaisesRegex(ValueError,r"\AAMD64_ACTOR_EXACT_BINARY_AUTHORITY\Z"):
                signing.expected_argv(result,prepared)

    def test_historical_signer_argv_keeps_original_chatgpt_agent_actor(self):
        result,prepared=self.actor_fixture()
        result["signerCompilerCommitSha"]="9eed0d556c6b11c78100c99daf8e0a73bb864a26"
        del result["signingActorBefore"];del result["signingActorAfter"]
        self.assertEqual(signing.expected_argv(result,prepared)[:4],
            ["/usr/sbin/runuser","-u","chatgpt-agent","--"])

    def test_amd64_wrapper_rejects_altered_original_bytes_before_schema_join(self):
        authority={"schema":signing.AMD64_BUILD_SCHEMA,
            "scope":"EXISTING_K69AF_NATIVE_AMD64_BUILD_ORIGINALS_ONLY","nativeSigningObserved":False,
            "restoredPairAuthorityReused":False,"formalAcceptanceGranted":False,"originals":{
                "buildResult":dict(signing.AMD64_BUILD_PIN,base64=base64.b64encode(b"{}").decode()),
                "buildCustody":dict(signing.AMD64_CUSTODY_PIN,base64=base64.b64encode(b"{}").decode())}}
        with self.assertRaisesRegex(ValueError,r"\AAMD64_AUTHENTIC_ORIGINAL_BYTES\Z"):
            signing.decode_amd64_build_authority(authority,{},b"")


class NativeFileNamedImportControls(unittest.TestCase):
    """Real temporary-file controls, with no signer, simulator or native claim."""

    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="cherri-named-import-control-")
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name).resolve()
        self.original = self.root / "signed.original.shortcut"
        self.raw = b"Synthetic copy-control bytes; this is not a signed shortcut.\x00\xff"
        self.original.write_bytes(self.raw)
        self.pin = {"bytes": len(self.raw), "sha256": hashlib.sha256(self.raw).hexdigest()}

    def test_named_copy_preserves_exact_bytes_and_original_for_ascii_and_unicode(self):
        for name in ("qa-file-archive-zip-diagnostic-v2", "קיצור בדיקה 🍒", "Cafe\u0301", "report.v2"):
            with self.subTest(name=name), tempfile.TemporaryDirectory(dir=self.root) as folder:
                original = Path(folder) / "signed.original.shortcut"
                original.write_bytes(self.raw)
                before = inputs.identity(original)
                receipt = inputs.materialize_named_signed_import(original, name, self.pin)
                target = inputs.validate_named_signed_import(receipt)
                self.assertEqual(target.name, name + ".shortcut")
                self.assertEqual(target.stem, name)
                self.assertEqual(receipt["expectedName"], name)
                self.assertEqual(target.read_bytes(), self.raw)
                self.assertEqual(original.read_bytes(), self.raw)
                self.assertEqual(inputs.identity(original), before)
                self.assertNotEqual(receipt["original"]["identity"]["st_ino"],
                                    receipt["copy"]["identity"]["st_ino"])
                self.assertFalse(receipt["signingRepeated"])
                self.assertFalse(receipt["nativeAcceptanceGranted"])

    def test_unsafe_or_ambiguous_name_is_rejected_before_creating_an_import_directory(self):
        invalid = ("", ".", "..", "../escape", "a/b", "a\\b", "/absolute", "a:b",
                   "trailing.", " leading", "trailing ", "line\nfeed", "nul\0suffix",
                   "tab\tname", "delete\x7f", "next\x85line", "line\u2028separator",
                   "paragraph\u2029separator", "right\u202ename", "surrogate\ud800",
                   None, 7, True)
        for name in invalid:
            with self.subTest(name=repr(name)):
                with self.assertRaisesRegex(protocol.FixtureRejected, r"\ANAMED_SIGNED_IMPORT_NAME\Z"):
                    inputs.materialize_named_signed_import(self.original, name, self.pin)
                self.assertFalse((self.root / "named-import").exists())
        self.assertEqual(self.original.read_bytes(), self.raw)

    def test_filename_bound_counts_utf8_bytes_without_truncating_the_name(self):
        name = "א" * 123  # 246 UTF-8 bytes, plus the nine-byte extension.
        self.assertEqual(inputs.named_signed_import_filename(name), name + ".shortcut")
        with self.assertRaisesRegex(protocol.FixtureRejected, r"\ANAMED_SIGNED_IMPORT_FILENAME_BOUND\Z"):
            inputs.materialize_named_signed_import(self.original, name + "א", self.pin)
        self.assertFalse((self.root / "named-import").exists())

    def test_original_hash_mismatch_cannot_produce_a_named_import(self):
        altered = dict(self.pin, sha256="0" * 64)
        with self.assertRaisesRegex(protocol.FixtureRejected, r"\ANAMED_SIGNED_IMPORT_ORIGINAL_PIN\Z"):
            inputs.materialize_named_signed_import(self.original, "קיצור", altered)
        self.assertFalse((self.root / "named-import").exists())
        self.assertEqual(self.original.read_bytes(), self.raw)

    def test_existing_import_namespace_is_not_overwritten_or_reused(self):
        receipt = inputs.materialize_named_signed_import(self.original, "קיצור", self.pin)
        target = inputs.validate_named_signed_import(receipt)
        before = inputs.identity(target)
        with self.assertRaises(FileExistsError):
            inputs.materialize_named_signed_import(self.original, "קיצור אחר", self.pin)
        self.assertEqual(inputs.identity(target), before)
        self.assertEqual(target.read_bytes(), self.raw)
        self.assertEqual(sorted(p.name for p in target.parent.iterdir()), [target.name])

    def test_changed_copy_or_original_cannot_pass_closing_byte_identity_checks(self):
        for changed in ("original", "copy"):
            with self.subTest(changed=changed), tempfile.TemporaryDirectory(dir=self.root) as folder:
                original = Path(folder) / "signed.original.shortcut"
                original.write_bytes(self.raw)
                receipt = inputs.materialize_named_signed_import(original, "קיצור", self.pin)
                path = Path(receipt[changed]["path"])
                path.write_bytes(b"X" + self.raw[1:])
                with self.assertRaisesRegex(protocol.FixtureRejected, r"\ANAMED_SIGNED_IMPORT_CHANGED\Z"):
                    inputs.validate_named_signed_import(receipt)

    def test_symlink_or_hardlink_cannot_substitute_for_the_original_or_import_copy(self):
        for replacement in ("symlink-original", "hardlink-original", "symlink-copy"):
            with self.subTest(replacement=replacement), tempfile.TemporaryDirectory(dir=self.root) as folder:
                original = Path(folder) / "signed.original.shortcut"
                original.write_bytes(self.raw)
                if replacement == "symlink-copy":
                    receipt = inputs.materialize_named_signed_import(original, "קיצור", self.pin)
                    target = Path(receipt["copy"]["path"])
                    target.unlink()
                    target.symlink_to(original)
                    with self.assertRaisesRegex(protocol.FixtureRejected,
                                                r"\ADIAGNOSTIC_REGULAR_SINGLE_LINK_INPUT\Z"):
                        inputs.validate_named_signed_import(receipt)
                else:
                    target = Path(folder) / "substituted.shortcut"
                    if replacement == "symlink-original":
                        target.symlink_to(original)
                    else:
                        os.link(original, target)
                    with self.assertRaisesRegex(protocol.FixtureRejected,
                                                r"\ADIAGNOSTIC_REGULAR_SINGLE_LINK_INPUT\Z"):
                        inputs.materialize_named_signed_import(target, "קיצור", self.pin)
                    self.assertFalse((Path(folder) / "named-import").exists())

    def test_copy_receipt_cannot_relabel_the_expected_ui_name_or_move_the_path(self):
        receipt = inputs.materialize_named_signed_import(self.original, "קיצור", self.pin)
        changed_name = copy.deepcopy(receipt)
        changed_name["expectedName"] = "שם אחר"
        changed_path = copy.deepcopy(receipt)
        changed_path["copy"]["path"] = str(self.root / "other" / "קיצור.shortcut")
        for altered in (changed_name, changed_path):
            with self.subTest(altered=altered):
                with self.assertRaisesRegex(protocol.FixtureRejected,
                                            r"\ANAMED_SIGNED_IMPORT_EXACT_PATH\Z"):
                    inputs.validate_named_signed_import(altered)
        self.assertEqual(inputs.validate_named_signed_import(receipt).read_bytes(), self.raw)


if __name__ == "__main__":
    unittest.main()
