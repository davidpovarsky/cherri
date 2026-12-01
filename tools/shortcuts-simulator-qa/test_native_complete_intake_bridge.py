"""Synthetic file-only controls for the thin native intake bridge.

These tests exercise adapter joins and reuse the existing synthetic library
fixture. Stubbed producer/replay orchestration is labelled as such; no stub,
fixture, or output is native evidence. No original parser, library validator,
semantic replay, or test body is replaced in production.
"""
from __future__ import annotations

import base64
import copy
import json
from pathlib import Path
import plistlib
import tempfile
from types import SimpleNamespace
import unittest
from unittest import mock

import native_complete_intake_bridge as bridge
import test_shortcut_library_identity as library_controls

SOURCE = {"commitSha": "a"*40, "treeSha": "b"*40, "sourceReceiptSHA256": "c"*64}
TOKEN = "1"*32
NONCE = "2"*32


class IntakeBridgeControls(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="cherri-intake-bridge-controls-")
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name).resolve()
        self.bundle = self.root/"bundle"; self.bundle.mkdir()
        self.source = self.root/"source"; self.source.mkdir()
        self.members = {}
        self.block = mock.patch("subprocess.Popen", side_effect=AssertionError("NO_CHILD_OR_NATIVE_CONTROL"))
        self.block.start(); self.addCleanup(self.block.stop)

    def put(self, name, value):
        raw = value if type(value) is bytes else bridge.encoded(value)
        path = self.bundle/name; path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(raw)
        pin = {"path": name, "bytes": len(raw), "sha256": bridge.sha(raw)}
        self.members[name] = {"bytes": len(raw), "sha256": pin["sha256"]}
        return pin

    def files(self):
        return bridge.replay149.BundleFiles(self.bundle, self.members)

    def reject(self, code, call, *args, **kwargs):
        with self.assertRaises(Exception) as caught:
            call(*args, **kwargs)
        self.assertIn(code, str(caught.exception))

    def document(self, name="bridge-fixture", actions=None):
        return plistlib.dumps({"WFWorkflowName": name, "WFWorkflowActions":
            [{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}] if actions is None else actions},
            fmt=plistlib.FMT_BINARY, sort_keys=True)

    def minimal_request(self, kind="case"):
        source = dict(SOURCE)
        receipt = self.put("source-inventory.original.json", b'{"synthetic":"inventory bytes only"}\n')
        source["sourceReceiptSHA256"] = receipt["sha256"]
        manifest = {"schema": bridge.replay149.BUNDLE_SCHEMA if kind == "case" else bridge.replay53.BUNDLE_SCHEMA,
                    "source": source, "executionProtocol": "ios-imported-workflow-engine/1" if kind == "case"
                        else bridge.observation53.PROTOCOL,
                    "acquisition": {}, "packetGoExport": {}, "cases": {},
                    "contentMembers": copy.deepcopy(self.members)}
        if kind == "case":
            manifest.update(canonicalGoExports={}, liveSigningGoExport={})
        manifest_pin = self.put("bundle-manifest.original.json", manifest)
        request = {"schema": bridge.SCHEMA, "kind": kind, "bundleRoot": str(self.bundle),
                   "sourceRoot": str(self.source), "members": copy.deepcopy(self.members),
                   "bundleManifest": manifest_pin, "source": source, "sourceReceipt": receipt,
                   "executionProtocol": manifest["executionProtocol"], "packetToken": TOKEN,
                   "producerBindings": {}, "liveSigning": None, "caseOriginals": {}}
        return request

    def ordinary(self, mode="no-injected-input", input_raw=None, group="flow"):
        name = "bridge-ordinary"; raw = self.document(name)
        requirement = "BRG11" if group == "loops" else "BRG08"
        record = {"requirement": requirement, "caseId": "fixture"}
        if group == "loops": record["expectedDisplays"] = ["first", "second"]
        export = bridge.cohorts.Export(group, record, b'{"canonical":"exact bytes"}\n', "e"*64, "Synthetic/fixture")
        contract = {"mode": mode}
        if mode == "original-dictionary":
            value = {"marker": False, "number": 0, "empty": ""}
            canonical = bridge.cohorts.canonical(value)
            contract.update(dictionary=value, dictionaryJSONBase64=base64.b64encode(canonical).decode(),
                            dictionaryJSONSHA256=bridge.sha(canonical))
            if input_raw is None: input_raw = canonical
        variant = {"key": requirement+"/fixture/original", "requirement": requirement, "caseId": "fixture",
                   "variantId": "original", "dialect": "v2", "buildProfile": "debug",
                   "menuSelections": [], "inputContract": contract}
        packet_raw = b'{"packet":"exact packet original"}\n'
        item = {"workflowName": name, "unsignedBase64": base64.b64encode(raw).decode(),
                "unsignedBytes": len(raw), "unsignedSHA256": bridge.sha(raw)}
        selection = {"runNonce": NONCE, "packet": self.put("packet.original.json", packet_raw),
                     "canonicalExport": self.put("canonical.original.json", export.original_json),
                     "canonicalUnsigned": None, "canonicalSource": None,
                     "workflows": {"": {"unsigned": self.put("unsigned.original.shortcut", raw),
                                       "originalSigned": None}},
                     "input": None if input_raw is None else self.put("input.original", input_raw)}
        return selection, export, variant, {variant["key"]: item}, {
            bridge.cohorts.PACKET_PARENT+"/"+variant["key"]: packet_raw}

    def ordinary_row(self, data):
        selection, export, variant, packets, originals = data
        return bridge.row149(self.files(), selection, export, variant, packets, originals,
                             {}, {}, SOURCE, {"path":"source","bytes":1,"sha256":"c"*64}, TOKEN,
                             "ios-imported-workflow-engine/1")

    def dedicated(self, key="FN04/without_functions", role_counts=None):
        requirement, case_id = key.split("/", 1)
        counts = role_counts if role_counts is not None else (
            {"target": 0 if key in bridge.packets53.EMPTY_TARGETS else 1, "caller": 1}
            if requirement == "M02" else {"target": 1})
        workflows, selected = {}, {}
        for role, count in counts.items():
            name = "synthetic-"+role
            if role == "target" and key in bridge.packets53.EMPTY_TARGETS:
                name = "CherriD53_M02_"+bridge.sha(case_id.encode())[:16]+"_"+TOKEN
            raw = self.document(name, [{"WFWorkflowActionIdentifier":"is.workflow.actions.nothing"}]*count)
            workflows[role] = {"raw": raw, "document": plistlib.loads(raw),
                               "packet": {"name":name, "unsignedSha256":bridge.sha(raw)}}
            selected[role] = {"unsigned":self.put(role+".shortcut",raw),"originalSigned":None}
        canonical = self.document("canonical", [])
        packet = {"fixtureId":key,"requirement":requirement,"caseId":case_id,
                  "target":workflows["target"]["packet"]}
        checked = {"packet":packet,"originalJSON":bridge.encoded(packet),
                   "canonicalUnsigned":canonical,"canonicalSource":b"original source\n",
                   "workflows":workflows,"rootRole":"caller" if requirement=="M02" else "target"}
        selection = {"runNonce":NONCE,"packet":self.put("d53-packet.original.json",checked["originalJSON"]),
                     "canonicalExport":None,
                     "canonicalUnsigned":self.put("canonical.shortcut",canonical),
                     "canonicalSource":self.put("canonical.txt",checked["canonicalSource"]),
                     "workflows":selected,
                     "input":self.put("caller-input.original",("CHERRI-CALLER-"+NONCE).encode())
                         if requirement=="FN04" else None}
        return checked, selection

    def dedicated_row(self, data):
        checked, selection = data
        return bridge.row53(self.files(), selection, checked, SOURCE,
                            {"path":"source","bytes":1,"sha256":"c"*64}, TOKEN)

    def library_fixture(self, mutation=None):
        original = library_controls.ShortcutLibraryIdentityTests(methodName="runTest")
        original.setUp(); self.addCleanup(original.doCleanups)
        name = original.expected["expectedName"]
        original.unsigned = self.document(name, original.actions)
        original.signed = b"AEA1"+b"synthetic-not-a-native-signature"
        original.expected.update(runNonce=NONCE,phaseId="import-"+NONCE,
            unsignedSHA256=bridge.sha(original.unsigned),signedSHA256=bridge.sha(original.signed))
        before, after, dispatch = original.pair()
        closing = original.observation("after",start="2026-11-26T00:00:09+00:00",
                                        end="2026-11-26T00:00:10+00:00")
        runtime = {"startedAt":"2026-11-26T00:00:06+00:00","finishedAt":"2026-11-26T00:00:08+00:00"}
        receipt = bridge.library.bind_new_record(before,after,original.expected,dispatch)
        rows = bridge.current_library_rows(after,closing,original.expected,runtime)
        state = {"context":copy.deepcopy(original.expected), "beforeImport":before, "afterImport":after,
                 "importDispatch":dispatch,"importReceipt":receipt,"closing":closing,
                 "expectedRows":copy.deepcopy(rows),"closingAlias":None}
        if mutation: mutation(state)
        pins = {field:self.put("library/"+field+".original.json",state[field]) for field in bridge.LIBRARY_KEYS}
        close_pin = pins["closing"] if state["closingAlias"] is None else self.put("closing-copy.original.json",state["closingAlias"])
        context = {key:original.expected[key] for key in ("runId","runNonce","deviceUdid",
                   "compilerCommitSha","builtHarnessCommitSha","controllerCommitSha")}
        context["name"] = name
        binding = {"context":context,"dispatch":runtime,
                   "raw":{"unsignedArtifact":self.put("library/unsigned.shortcut",original.unsigned),
                          "signedArtifact":self.put("library/signed.shortcut",original.signed)},
                   "ownerOriginals":{"importReceipt":pins["importReceipt"],"libraryClosing":close_pin},
                   "libraryRows":state["expectedRows"]}
        return binding, {"":pins}

    def test_selected_original_alias_is_retained_and_full_bytes_compared(self):
        p=self.put("alias/original",b"same bytes")
        alias,raw=bridge.selected(self.files(),p,b"same bytes")
        self.assertEqual((alias,raw),(p,b"same bytes"))
        self.reject("BRIDGE_ORIGINAL_BYTES",bridge.selected,self.files(),p,b"other bytes")

    def test_changed_original_is_rejected_at_fresh_closure(self):
        p=self.put("original",b"first"); files=self.files(); files.read(p)
        (self.bundle/"original").write_bytes(b"other")
        with self.assertRaises(Exception):bridge.close_files(self.bundle,self.members,files)

    def test_self_claimed_source_receipt_hash_does_not_replace_selected_pin(self):
        req=self.minimal_request()
        req["source"]["sourceReceiptSHA256"]="0"*64
        manifest=bridge._json((self.bundle/req["bundleManifest"]["path"]).read_bytes())
        manifest["source"]=copy.deepcopy(req["source"])
        req["bundleManifest"]=self.put("bundle-manifest.original.json",manifest)
        req["members"]=copy.deepcopy(self.members)
        self.reject("BRIDGE_EXTERNAL_SOURCE_RECEIPT",bridge.base,req,"materials")

    def test_extra_prepared_manifest_field_is_not_accepted(self):
        req=self.minimal_request(); req["preparedManifest"]={"status":"PASS"}
        self.reject("BRIDGE_REQUEST_FIELDS",bridge.base,req,"materials")

    def test_complete_inventory_omission_is_rejected(self):
        req=self.minimal_request(); extra=self.put("retained-extra.original",b"extra")
        req["members"]=copy.deepcopy(self.members)
        self.reject("BRIDGE_COMPLETE_CONTENT_INVENTORY",bridge.base,req,"materials")

    def test_member_size_boolean_is_not_an_integer_pin(self):
        req=self.minimal_request();req["members"][req["sourceReceipt"]["path"]]["bytes"]=True
        with self.assertRaises(Exception):bridge.base(req,"materials")

    def test_ordinary_role_and_root_role_are_exact_empty_strings(self):
        result=self.ordinary_row(self.ordinary())
        self.assertEqual(set(result["Workflows"]),{""});self.assertEqual(result["RootRole"],"")
        self.assertFalse(result["LiveSigning"]);self.assertEqual(result["Case"]["requirement"],"BRG08")
        self.assertIn("resultUTF8",result["RequiredRawKeys"])

    def test_ordinary_target_alias_is_rejected(self):
        data=self.ordinary();data[0]["workflows"]["target"]=data[0]["workflows"].pop("")
        self.reject("BRIDGE_149_EMPTY_ROLE",self.ordinary_row,data)

    def test_canonical_export_cannot_be_replaced_by_case_summary(self):
        data=self.ordinary();data[0]["canonicalExport"]=self.put("summary.json",b'{"status":"PASS"}')
        self.reject("BRIDGE_ORIGINAL_BYTES",self.ordinary_row,data)

    def test_packet_full_bytes_cannot_be_replaced_by_a_different_valid_json(self):
        data=self.ordinary();data[0]["packet"]=self.put("different-packet.json",b'{"packet":"different"}')
        self.reject("BRIDGE_ORIGINAL_BYTES",self.ordinary_row,data)

    def test_unsigned_action_change_is_rejected_before_count_derivation(self):
        data=self.ordinary();data[0]["workflows"][""]["unsigned"]=self.put("changed.shortcut",self.document(actions=[]))
        self.reject("BRIDGE_ORIGINAL_BYTES",self.ordinary_row,data)

    def test_ordinary_signature_cannot_be_self_declared_as_original_live_entry(self):
        data=self.ordinary();data[0]["workflows"][""]["originalSigned"]=self.put("signed",b"AEA1"+b"x"*20)
        self.reject("BRIDGE_NO_INVENTED_ORIGINAL_SIGNATURE",self.ordinary_row,data)

    def test_original_dictionary_bytes_preserve_false_zero_and_empty(self):
        result=self.ordinary_row(self.ordinary(mode="original-dictionary"))
        self.assertEqual(result["InputMode"],"dictionary-json")
        self.assertEqual(bridge._json(self.files().read(result["Input"])),{"marker":False,"number":0,"empty":""})

    def test_reserialized_original_dictionary_is_rejected_even_with_equal_json(self):
        data=self.ordinary(mode="original-dictionary",input_raw=b'{ "number":0,"empty":"","marker":false }')
        self.reject("BRIDGE_ORIGINAL_INPUT_MATRIX",self.ordinary_row,data)

    def test_recorded_nonempty_caller_dictionary_is_genuine_original_input(self):
        data=self.ordinary(mode="recorded-nonempty-caller-dictionary",input_raw=b'{"caller":"retained"}')
        result=self.ordinary_row(data)
        self.assertEqual(result["Input"],data[0]["input"])
        self.assertEqual(result["InputMode"],"dictionary-json")
        empty=self.ordinary(mode="recorded-nonempty-caller-dictionary",input_raw=b'{}')
        self.reject("BRIDGE_RECORDED_NONEMPTY_INPUT",self.ordinary_row,empty)

    def test_recorded_image_requires_original_png_bytes(self):
        data=self.ordinary(mode="recorded-original-image-input",input_raw=b"\x89PNG\r\n\x1a\nfixture")
        self.assertEqual(self.ordinary_row(data)["InputMode"],"png-image")
        data=self.ordinary(mode="recorded-original-image-input",input_raw=b"not PNG")
        self.reject("BRIDGE_RECORDED_IMAGE_INPUT",self.ordinary_row,data)

    def test_no_input_case_rejects_any_selected_seed(self):
        data=self.ordinary(input_raw=b'{}')
        self.reject("BRIDGE_NO_INJECTED_INPUT",self.ordinary_row,data)

    def test_original_loop_displays_are_derived_from_export(self):
        result=self.ordinary_row(self.ordinary(group="loops"))
        self.assertEqual(result["ExpectedDisplays"],["first","second"])
        self.assertIn("uiEvents",result["RequiredRawKeys"])

    def test_dedicated_fn04_uses_exact_nonce_utf8_and_plain_clipboard_contract(self):
        result=self.dedicated_row(self.dedicated())
        self.assertEqual(result["InputMode"],"utf8-text")
        self.assertEqual(self.files().read(result["Input"]),("CHERRI-CALLER-"+NONCE).encode())
        self.assertNotIn("clipboard",result["RequiredRawKeys"])
        self.assertEqual(result["RootRole"],"target")

    def test_dedicated_fn04_wrong_nonce_seed_is_rejected(self):
        data=self.dedicated();data[1]["input"]=self.put("wrong-seed",b"CHERRI-CALLER-"+b"3"*32)
        self.reject("BRIDGE_ORIGINAL_BYTES",self.dedicated_row,data)

    def test_dedicated_fn04_nested_contract_retains_clipboard(self):
        # This row-level adapter control supplies a parser-shaped synthetic
        # nested case; unchanged parse_packets owns the real fixed case set.
        data=self.dedicated("FN04/synthetic_nested")
        self.assertIn("clipboard",self.dedicated_row(data)["RequiredRawKeys"])

    def test_m02_target_and_caller_remain_separate_with_original_showresult(self):
        result=self.dedicated_row(self.dedicated("M02/main/return_false"))
        self.assertEqual(set(result["Workflows"]),{"target","caller"})
        self.assertEqual(result["RootRole"],"caller");self.assertEqual(result["InputMode"],"none")
        self.assertEqual(result["ExpectedDisplays"],["M02_NOISE"]);self.assertIn("uiEvents",result["RequiredRawKeys"])

    def test_only_two_canonical_empty_targets_are_permitted(self):
        for key in sorted(bridge.packets53.EMPTY_TARGETS):
            with self.subTest(key=key):
                result=self.dedicated_row(self.dedicated(key))
                self.assertEqual(result["Workflows"]["target"]["ActionCount"],0)
                self.assertEqual(result["Workflows"]["caller"]["ActionCount"],1)
        self.reject("BRIDGE_D53_ORIGINAL_EMPTY_TARGET_ONLY",self.dedicated_row,
                    self.dedicated("M02/main/return_zero",{"target":0,"caller":1}))

    def test_dedicated_registry_total_action_limit_includes_caller(self):
        self.reject("BRIDGE_D53_TOTAL_ENGINE_ACTIONS",self.dedicated_row,
                    self.dedicated("M02/main/return_zero",{"target":2048,"caller":1}))

    def test_dedicated_nonempty_canonical_cannot_gain_empty_target(self):
        data=self.dedicated("T01/synthetic")
        data[1]["workflows"]["caller"]={"unsigned":self.put("unexpected",b"x"),"originalSigned":None}
        self.reject("BRIDGE_D53_EXACT_ROLES",self.dedicated_row,data)

    def test_original_53_180_bound_does_not_accept_600_qualification(self):
        self.put("packet-stream.original.jsonl", b"synthetic orchestration stream only\n")
        with mock.patch.object(bridge.replay149,"_producer") as called:
            self.reject("BRIDGE_D53_ORIGINAL_180_SECONDS",bridge.packet_rows53,
                        self.files(),{},{"commandSeconds":600},SOURCE,TOKEN)
            called.assert_not_called()

    def test_packet_parser_receives_exact_complete_stream_and_token(self):
        raw=b"synthetic orchestration stream only\n"
        self.put("packet-stream.original.jsonl", raw)
        rows=[{"packet":{"fixtureId":k}} for k in bridge.packets53.CASE_BY_KEY]
        binding={"commandSeconds":180};record={"original":"selected"}
        with mock.patch.object(bridge.replay149,"_producer",return_value=raw) as producer, \
             mock.patch.object(bridge.packets53,"parse_packets",return_value=rows) as parser:
            got=bridge.packet_rows53(self.files(),{"packetGoExport":record},binding,SOURCE,TOKEN)
            self.assertEqual(set(got),set(bridge.packets53.CASE_BY_KEY))
            self.assertEqual(producer.call_args.args[1:],(record,binding,SOURCE,bridge.packets53.COMMAND))
            parser.assert_called_once_with(raw,expected_sha256=bridge.sha(raw),packet_token=TOKEN)

    def test_pure_library_reconstruction_matches_original_receipt_and_rows(self):
        binding,selections=self.library_fixture()
        result=bridge.library_case(self.files(),"case","synthetic",binding,selections)
        self.assertEqual(set(result),{""})
        self.assertEqual(result[""]["originals"],selections[""])
        self.assertEqual(result[""]["rowsSHA256"],bridge.sha(bridge.observation.canonical(binding["libraryRows"])))

    def test_self_claimed_library_rows_are_rejected(self):
        def change(s):s["expectedRows"]["after"]["rowId"]=77
        binding,selections=self.library_fixture(change)
        self.reject("BRIDGE_RECONSTRUCTED_LIBRARY_ROWS",bridge.library_case,
                    self.files(),"case","synthetic",binding,selections)

    def test_false_import_summary_cannot_replace_actual_pure_receipt(self):
        def change(s):s["importReceipt"]["beforeExactNameAbsent"]=False
        binding,selections=self.library_fixture(change)
        self.reject("BRIDGE_IMPORTED_RECEIPT_REPLAY",bridge.library_case,
                    self.files(),"case","synthetic",binding,selections)

    def test_preexisting_library_record_rejects_even_successful_import_dispatch(self):
        def change(s):
            s["beforeImport"]["records"]=copy.deepcopy(s["afterImport"]["records"])
            s["beforeImport"]["matchingRecordCount"]=s["beforeImport"]["activeRecordCount"]=1
        binding,selections=self.library_fixture(change)
        self.reject("PREEXISTING_LIBRARY_RECORD",bridge.library_case,
                    self.files(),"case","synthetic",binding,selections)

    def test_library_modification_outside_original_runtime_window_rejects(self):
        def change(s):s["closing"]["records"][0]["modifiedUTC"]="2026-11-26T00:00:05.5+00:00"
        binding,selections=self.library_fixture(change)
        self.reject("LIBRARY_MODIFIED_OUTSIDE_RUN",bridge.library_case,
                    self.files(),"case","synthetic",binding,selections)

    def test_closing_observation_before_runtime_finish_rejects(self):
        def change(s):
            s["closing"]["readStartedUTC"]="2026-11-26T00:00:07+00:00"
        binding,selections=self.library_fixture(change)
        self.reject("LIBRARY_RUN_INTERVAL",bridge.library_case,
                    self.files(),"case","synthetic",binding,selections)

    def test_context_phase_cannot_bind_a_different_import(self):
        def change(s):s["context"]["phaseId"]="import-"+("3"*32)
        binding,selections=self.library_fixture(change)
        self.reject("BRIDGE_LIBRARY_EXPECTED_CONTEXT",bridge.library_case,
                    self.files(),"case","synthetic",binding,selections)

    def test_library_full_graph_digest_is_checked_before_summary_comparison(self):
        def change(s):s["closing"]["expectedActionsTypedSHA256"]="0"*64
        binding,selections=self.library_fixture(change)
        self.reject("BRIDGE_LIBRARY_FULL_UNSIGNED_GRAPH",bridge.library_case,
                    self.files(),"case","synthetic",binding,selections)

    def test_selected_closing_copy_cannot_substitute_different_bytes(self):
        def change(s):
            s["closingAlias"]=copy.deepcopy(s["closing"])
            s["closingAlias"]["additionalUnselectedClaim"]="different original"
        binding,selections=self.library_fixture(change)
        self.reject("BRIDGE_CLOSING_OBSERVATION_ALIAS",bridge.library_case,
                    self.files(),"case","synthetic",binding,selections)

    def test_output_is_create_only_and_outside_original_roots(self):
        req=self.minimal_request();request_path=self.root/"request.json";request_path.write_bytes(b"{}")
        output=self.root/"derived.json"
        descriptor=bridge.create_output(str(output),{"synthetic":True},request_path,req)
        self.assertEqual(descriptor["sha256"],bridge.sha(output.read_bytes()))
        self.reject("BRIDGE_CREATE_ONLY_OUTPUT",bridge.create_output,str(output),{},request_path,req)
        self.reject("BRIDGE_OUTPUT_OUTSIDE_PROTECTED_INPUTS",bridge.create_output,
                    str(self.bundle/"derived.json"),{},request_path,req)

    def test_request_strict_json_and_original_identity_are_preserved(self):
        path=self.root/"request.json";path.write_bytes(b'{"key":1,"key":2}\n')
        with self.assertRaises(Exception):bridge.bounded_request(str(path))
        path.write_bytes(b'{"key":1}\n')
        got,raw,value=bridge.bounded_request(str(path))
        self.assertEqual((got,raw,value),(path,b'{"key":1}\n',{"key":1}))

    def test_request_symlink_is_not_an_original(self):
        path=self.root/"real.json";path.write_bytes(b'{}\n')
        alias=self.root/"alias.json";alias.symlink_to(path)
        self.reject("BRIDGE_REQUEST_PATH",bridge.bounded_request,str(alias))

    def test_no_actual_native_or_acceptance_operation_is_in_adapter_profile(self):
        self.assertEqual((bridge.PROFILE["children"],bridge.PROFILE["network"],bridge.PROFILE["nativeCalls"]),(0,0,0))
        self.assertEqual((bridge.PROFILE["wholeSeconds"],bridge.PROFILE["finalReceiptReserveSeconds"]),(180,30))


    def test_live_signing_materials_keep_actual_original_signed_bytes(self):
        data=self.ordinary(group="signing")
        selection,export,variant,packets,originals=data
        export.record["requirement"]="BRG26";export.record["caseId"]="v2"
        variant.update(key="BRG26/v2/bytes.json",requirement="BRG26",caseId="v2",variantId="bytes.json")
        raw=self.document("BRG26 current")
        signed=b"AEA1"+b"synthetic signed container bytes"
        live={"v2/bytes.json":{"currentName":"BRG26 current",
              "currentUnsigned":{"base64":base64.b64encode(raw).decode(),"bytes":len(raw),"sha256":bridge.sha(raw)},
              "signedArtifact":{"base64":base64.b64encode(signed).decode(),"bytes":len(signed),"sha256":bridge.sha(signed)}}}
        packet_raw=b'{"original":"live entry record"}\n'
        selection["packet"]=self.put("actual-live-record.json",packet_raw)
        selection["workflows"][""]={"unsigned":self.put("actual-live-unsigned.shortcut",raw),
                                    "originalSigned":self.put("actual-live-signed.shortcut",signed)}
        result=bridge.row149(self.files(),selection,export,variant,{}, {},live,
            {bridge.signing.PARENT+"/v2/bytes.json":packet_raw},SOURCE,
            {"path":"source","bytes":1,"sha256":"c"*64},TOKEN,"ios-imported-workflow-engine/1")
        self.assertTrue(result["LiveSigning"])
        self.assertEqual(self.files().read(result["Workflows"][""]["OriginalSigned"]),signed)
        self.assertEqual(result["Packet"],selection["packet"])

    def test_all_seven_parsers_and_exact_live_source_root_are_delegated(self):
        groups={group for group,_,_ in bridge.cohorts.GROUPS}
        records={group:{"group":group} for group in groups}
        bindings={"canonical":{g:{"selection":g} for g in groups},"packet":{"selection":"packet"}}
        manifest={"canonicalGoExports":records,"packetGoExport":{"group":"packet"},"liveSigningGoExport":{"group":"live"}}
        live={"producer":{"selection":"live"},"attemptNonce":TOKEN,"testProcessId":4001,
              "testProcessOriginals":[self.put("descendant.original",b"synthetic ancestry original")]}
        variants=tuple({"key":"case-"+str(i)} for i in range(149))
        def producer(_files,record,_binding,_source,_argv):return ("stream-"+record["group"]).encode()
        with mock.patch.object(bridge.cohorts,"protocol",side_effect=lambda g:(SimpleNamespace(EXPORT_COMMAND=("go",g)),None)) as protocol, \
             mock.patch.object(bridge.replay149,"_producer",side_effect=producer) as produced, \
             mock.patch.object(bridge.cohorts,"collect_exports",return_value=()) as canonical, \
             mock.patch.object(bridge.cohorts,"execution_variants",return_value=variants), \
             mock.patch.object(bridge.cohorts,"collect_packets",return_value={str(i):{} for i in range(139)}) as packets, \
             mock.patch.object(bridge.replay149,"_marker_originals",return_value={}), \
             mock.patch.object(bridge.replay149,"_live_command") as command, \
             mock.patch.object(bridge.signing,"collect_live_signing",return_value={str(i):{} for i in range(10)}) as signed:
            bridge.producers149(self.files(),manifest,bindings,live,SOURCE,TOKEN,self.source)
            self.assertEqual({call.args[0] for call in protocol.call_args_list},groups)
            self.assertEqual(produced.call_count,9)
            streams=canonical.call_args.args[0]
            self.assertEqual(set(streams),groups)
            self.assertTrue(all(streams[g]==(("stream-"+g).encode(),bridge.sha(("stream-"+g).encode())) for g in groups))
            self.assertEqual(packets.call_args.kwargs,{"compiler_commit":SOURCE["commitSha"],
                "compiler_tree":SOURCE["treeSha"],"packet_token":TOKEN})
            self.assertEqual(signed.call_args.kwargs,{"root":self.source,"compiler_commit":SOURCE["commitSha"],
                "attempt_nonce":TOKEN,"test_process_pid":4001})
            command.assert_called_once_with(live)

    def replay_double(self,kind):
        # Only orchestration is stubbed. Real library predicates are exercised
        # by the separate original-shaped controls above.
        keys=list(bridge.packets53.CASE_BY_KEY) if kind=="dedicated53" else ["case-"+str(i) for i in range(149)]
        expected={"source":SOURCE,"bundleManifestPath":"manifest","acquisition":{"members":{}},
                  "caseBindings":{key:{} for key in keys},"packetProducerBinding":{"commandSeconds":180},"packetToken":TOKEN}
        request={"kind":kind,"source":SOURCE,"sourceReceipt":{"path":"source","bytes":1,"sha256":"c"*64},
                 "bundleManifest":{"path":"manifest"},"members":{},"expected":expected,
                 "libraryBindings":{key:{"":{}} for key in keys}}
        base=(self.bundle,self.source,mock.Mock(),{},SOURCE,request["sourceReceipt"])
        return request,base,keys

    def test_immutable_149_replay_receives_unchanged_expected_after_all_library_joins(self):
        request,base,keys=self.replay_double("case");order=[]
        expected_result={"formalAcceptance":False,"synthetic":"immutable replay stub"}
        with mock.patch.object(bridge,"base",return_value=base), \
             mock.patch.object(bridge.replay149,"_acquisition"), \
             mock.patch.object(bridge,"close_files"), \
             mock.patch.object(bridge.replay149,"BundleFiles"), \
             mock.patch.object(bridge,"library_case",side_effect=lambda *a:(order.append("library") or {})), \
             mock.patch.object(bridge.replay149,"replay_complete_cohort",
                 side_effect=lambda *a:(order.append("replay") or expected_result)) as replayed, \
             mock.patch.object(bridge.replay53,"replay_dedicated53_bundle") as other:
            result=bridge.replay(request)
            self.assertEqual(order,["library"]*149+["replay"])
            self.assertIs(replayed.call_args.args[-1],request["expected"])
            self.assertIs(result["result"],expected_result)
            self.assertFalse(result["nativeExecution"]);self.assertFalse(result["formalAcceptance"])
            other.assert_not_called()

    def test_immutable_dedicated_replay_stays_separate(self):
        request,base,keys=self.replay_double("dedicated53")
        checked={key:{"packet":{"fixtureId":key}} for key in keys}
        with mock.patch.object(bridge,"base",return_value=base), \
             mock.patch.object(bridge.replay149,"_acquisition"), \
             mock.patch.object(bridge,"close_files"), \
             mock.patch.object(bridge.replay149,"BundleFiles"), \
             mock.patch.object(bridge,"packet_rows53",return_value=checked), \
             mock.patch.object(bridge,"library_case",return_value={}) as library, \
             mock.patch.object(bridge.replay53,"replay_dedicated53_bundle",return_value={"synthetic":True}) as replayed, \
             mock.patch.object(bridge.replay149,"replay_complete_cohort") as other:
            bridge.replay(request)
            self.assertEqual(library.call_count,53)
            self.assertIs(replayed.call_args.args[-1],request["expected"])
            other.assert_not_called()

    def test_failed_library_join_prevents_immutable_replay(self):
        request,base,_=self.replay_double("case")
        with mock.patch.object(bridge,"base",return_value=base), \
             mock.patch.object(bridge.replay149,"_acquisition"), \
             mock.patch.object(bridge,"library_case",side_effect=ValueError("CAUSAL_LIBRARY_FAILURE")), \
             mock.patch.object(bridge.replay149,"replay_complete_cohort") as replayed:
            self.reject("CAUSAL_LIBRARY_FAILURE",bridge.replay,request)
            replayed.assert_not_called()


if __name__ == "__main__":
    unittest.main()
