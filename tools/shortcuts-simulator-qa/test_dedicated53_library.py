"""Causal synthetic SQLite controls for the two dedicated empty M02 targets.

No simulator database, native model, process, signer, build or UI is invoked.
"""
from __future__ import annotations
import copy
import datetime
import plistlib
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

import shortcut_library_identity as library


class DedicatedEmptyTargetControls(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.addCleanup(self.temp.cleanup)
        self.root=Path(self.temp.name);self.db=self.root/"synthetic.sqlite"
        self.block=patch("subprocess.Popen",side_effect=AssertionError("NO_NATIVE_OR_CHILD_CONTROL"))
        self.block.start();self.addCleanup(self.block.stop)
        with sqlite3.connect(self.db) as c:
            c.execute("CREATE TABLE ZSHORTCUT (Z_PK INTEGER, ZNAME TEXT, ZWORKFLOWID TEXT, "
                      "ZACTIONCOUNT INTEGER, ZACTIONS INTEGER, ZHIDDENFROMLIBRARYANDSYNC INTEGER, "
                      "ZTOMBSTONED INTEGER, ZCREATIONDATE REAL, ZMODIFICATIONDATE REAL)")
            c.execute("CREATE TABLE ZSHORTCUTACTIONS (Z_PK INTEGER, ZSHORTCUT INTEGER, ZDATA BLOB)")

    def packet(self, case="M02/exact_native/actions_0", actions=None):
        case_hash=library.sha(case.split("/",1)[1].encode())[:16]
        name="CherriD53_M02_"+case_hash+"_"+"1"*32
        doc={"WFWorkflowName":name,"WFWorkflowActions":[] if actions is None else actions}
        raw=plistlib.dumps(doc,fmt=plistlib.FMT_BINARY,sort_keys=True)
        policy={"schema":"cherri-native-empty-target-policy/1","caseId":case,"role":"target",
                "targetName":name,"unsignedSHA256":library.sha(raw),"packetSHA256":"2"*64}
        return raw,policy

    def expected(self,raw,policy):
        return {"schema":library.CONTEXT_SCHEMA,"runId":"synthetic","runNonce":"1"*32,
                "deviceUdid":"11111111-1111-1111-1111-111111111111",
                "phaseId":"import-target-"+"1"*32,"expectedName":policy["targetName"],
                "compilerCommitSha":"a"*40,"builtHarnessCommitSha":"b"*40,"controllerCommitSha":"c"*40,
                "unsignedSHA256":library.sha(raw),"signedSHA256":"d"*64}

    def insert(self,name,actions,cached=None,row=1):
        epoch=datetime.datetime(2001,1,1,tzinfo=datetime.timezone.utc)
        created=datetime.datetime(2026,12,1,0,0,3,tzinfo=datetime.timezone.utc)
        stamp=(created-epoch).total_seconds()
        with sqlite3.connect(self.db) as c:
            c.execute("INSERT INTO ZSHORTCUT VALUES (?,?,?,?,?,?,?,?,?)",
                (row,name,str(row).zfill(8)+"-1111-1111-1111-111111111111",
                 len(actions) if cached is None else cached,row,0,0,stamp,stamp))
            c.execute("INSERT INTO ZSHORTCUTACTIONS VALUES (?,?,?)",
                (row,row,plistlib.dumps(actions,fmt=plistlib.FMT_BINARY)))

    def observation(self,raw,policy,stage,include_policy=True):
        result=library.read_library(self.db,policy["targetName"],raw,
                                    save_blob=lambda row,blob:"actions-"+str(row)+".original.plist",
                                    empty_target=policy if include_policy else None)
        start,end=("00","01") if stage=="before" else ("05","06")
        result.update(schema=library.SCHEMA,status="OBSERVED",stage=stage,context=self.expected(raw,policy),
            readStartedUTC="2026-12-01T00:00:"+start+"+00:00",
            readCompletedUTC="2026-12-01T00:00:"+end+"+00:00",
            unsignedSHA256=library.sha(raw),signedSHA256="d"*64,actualPlatform="darwin",
            formalAcceptanceGranted=False,nativeInvocationCount=0)
        if include_policy:result["emptyTargetPolicy"]=dict(policy)
        return result

    def dispatch(self):
        return {"outcome":"EXITED","timedOut":False,"exitCode":0,"parentReaped":True,
                "startedUTC":"2026-12-01T00:00:02+00:00","completedUTC":"2026-12-01T00:00:04+00:00"}

    def test_both_original_empty_case_policies_admit_exact_empty_unsigned(self):
        for case in sorted(library.EMPTY_TARGET_CASES):
            with self.subTest(case=case):
                raw,policy=self.packet(case)
                actions,digest=library.action_input(raw,empty_target=policy)
                self.assertEqual(actions,[]);self.assertEqual(digest,library.sha(library.typed_tree([])))

    def test_default149_empty_unsigned_remains_rejected(self):
        raw,_=self.packet()
        with self.assertRaises(ValueError):library.action_input(raw)

    def test_nonempty_unsigned_cannot_borrow_empty_case_policy(self):
        raw,policy=self.packet(actions=[{"WFWorkflowActionIdentifier":"is.workflow.actions.nothing"}])
        with self.assertRaises(ValueError):library.action_input(raw,empty_target=policy)

    def test_empty_policy_rejects_other_cases_roles_extra_fields_and_bad_pins(self):
        raw,policy=self.packet()
        for updates in ({"caseId":"M02/main/return_empty_text"},{"role":"caller"},{"extra":True},
                        {"unsignedSHA256":"b"*64},{"packetSHA256":"x"*64}):
            with self.subTest(updates=updates),self.assertRaises(ValueError):
                library.action_input(raw,empty_target=dict(policy,**updates))

    def test_policy_fresh_name_is_bound_to_original_case_and_nonzero_token(self):
        _,policy=self.packet()
        for name in ("unscoped",policy["targetName"][:-32]+"0"*32,
                     policy["targetName"].replace(library.sha(b"exact_native/actions_0")[:16],"0"*16),
                     policy["targetName"]+"\0"):
            with self.subTest(name=name),self.assertRaises(ValueError):
                library.empty_target_policy(dict(policy,targetName=name))

    def test_raw_unsigned_title_must_equal_selected_fresh_name(self):
        raw,policy=self.packet()
        doc=plistlib.loads(raw);doc["WFWorkflowName"]="wrong"
        changed=plistlib.dumps(doc,fmt=plistlib.FMT_BINARY)
        policy=dict(policy,unsignedSHA256=library.sha(changed))
        with self.assertRaises(ValueError):library.action_input(changed,empty_target=policy)

    def test_real_sqlite_empty_read_is_query_only_and_byte_preserving(self):
        raw,policy=self.packet();self.insert(policy["targetName"],[])
        before=self.db.read_bytes()
        result=library.read_library(self.db,policy["targetName"],raw,empty_target=policy)
        self.assertEqual(self.db.read_bytes(),before)
        self.assertEqual(result["expectedActionCount"],0)
        self.assertEqual(result["records"][0]["cachedActionCount"],0)
        self.assertEqual(result["records"][0]["countValidation"],"CACHED_MATCHES_STORED")
        self.assertTrue(result["queryOnly"]);self.assertEqual(result["sourceSQLWrites"],0)

    def test_nonzero_cached_empty_count_is_rejected_without_model_exception(self):
        raw,policy=self.packet();self.insert(policy["targetName"],[],cached=1)
        with self.assertRaises(ValueError):
            library.read_library(self.db,policy["targetName"],raw,empty_target=policy,native_model=object())

    def test_nonempty_stored_graph_is_rejected_for_empty_unsigned(self):
        raw,policy=self.packet()
        self.insert(policy["targetName"],[{"WFWorkflowActionIdentifier":"is.workflow.actions.nothing"}])
        with self.assertRaises(ValueError):
            library.read_library(self.db,policy["targetName"],raw,empty_target=policy)

    def test_default_nonempty_read_still_requires_actual_nonempty_stored_graph(self):
        action={"WFWorkflowActionIdentifier":"is.workflow.actions.nothing"}
        raw,policy=self.packet(actions=[action]);self.insert(policy["targetName"],[action])
        result=library.read_library(self.db,policy["targetName"],raw)
        self.assertEqual(result["expectedActionCount"],1);self.assertTrue(result["records"][0]["actionsMatchUnsigned"])
        with sqlite3.connect(self.db) as c:c.execute("UPDATE ZSHORTCUTACTIONS SET ZDATA=?",(plistlib.dumps([]),))
        with self.assertRaises(ValueError):library.read_library(self.db,policy["targetName"],raw)

    def test_empty_import_receipt_keeps_policy_and_original_identity_timeline(self):
        raw,policy=self.packet();before=self.observation(raw,policy,"before")
        self.insert(policy["targetName"],[]);after=self.observation(raw,policy,"after")
        receipt=library.bind_new_record(before,after,self.expected(raw,policy),self.dispatch(),empty_target=policy)
        self.assertEqual(receipt["emptyTargetPolicy"],policy)
        self.assertEqual(receipt["nativeRecord"]["storedActionCount"],0)
        self.assertTrue(receipt["storedActionsMatchUnsigned"])
        self.assertFalse(receipt["runtimeExecuted"]);self.assertFalse(receipt["formalAcceptanceGranted"])

    def test_empty_import_requires_unique_new_record(self):
        raw,policy=self.packet();before=self.observation(raw,policy,"before")
        self.insert(policy["targetName"],[],row=1);self.insert(policy["targetName"],[],row=2)
        after=self.observation(raw,policy,"after")
        with self.assertRaises(ValueError):
            library.bind_new_record(before,after,self.expected(raw,policy),self.dispatch(),empty_target=policy)

    def test_preexisting_empty_target_is_not_import_admission(self):
        raw,policy=self.packet();self.insert(policy["targetName"],[])
        before=self.observation(raw,policy,"before")
        with self.assertRaises(ValueError):library.admit_absence(before,self.expected(raw,policy),empty_target=policy)

    def test_observation_policy_is_exact_and_cannot_be_omitted_or_rebound(self):
        raw,policy=self.packet();after=self.observation(raw,policy,"after")
        for change in ("missing","different"):
            value=copy.deepcopy(after)
            if change=="missing":value.pop("emptyTargetPolicy")
            else:value["emptyTargetPolicy"]["packetSHA256"]="3"*64
            with self.subTest(change=change),self.assertRaises(ValueError):
                library.validate_observation(value,self.expected(raw,policy),"after",empty_target=policy)

    def test_nonempty_observation_rejects_even_null_empty_policy(self):
        action={"WFWorkflowActionIdentifier":"is.workflow.actions.nothing"}
        raw,policy=self.packet(actions=[action]);self.insert(policy["targetName"],[action])
        observed=self.observation(raw,policy,"after",include_policy=False)
        library.validate_observation(observed,self.expected(raw,policy),"after")
        observed["emptyTargetPolicy"]=None
        with self.assertRaises(ValueError):library.validate_observation(observed,self.expected(raw,policy),"after")

    def test_empty_metadata_does_not_accept_boolean_count_or_model_proof(self):
        raw,policy=self.packet();self.insert(policy["targetName"],[])
        after=self.observation(raw,policy,"after")
        for field,value in (("expectedActionCount",False),("nativeActionModel",{}),("cachedActionCount",1)):
            changed=copy.deepcopy(after);changed["records"][0][field]=value
            with self.subTest(field=field),self.assertRaises(ValueError):
                library.validate_observation(changed,self.expected(raw,policy),"after",empty_target=policy)

    def test_wrong_expected_name_rejected_before_library_query(self):
        raw,policy=self.packet()
        with self.assertRaises(ValueError):library.read_library(self.db,"wrong",raw,empty_target=policy)

    def test_invalid_empty_policy_is_rejected_before_observation_output_creation(self):
        raw,policy=self.packet();out=self.root/"observation"
        with self.assertRaises(ValueError):
            library.observe("/nonexistent",self.expected(raw,policy),"before","/unsigned","/signed",out,
                            empty_target=dict(policy,role="caller"))
        self.assertFalse(out.exists())


if __name__=="__main__":
    unittest.main()
