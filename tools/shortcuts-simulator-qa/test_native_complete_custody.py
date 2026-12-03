"""Causal custody controls; all case/process/native entry points are stubs."""
from __future__ import annotations
import contextlib
import io
import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import native_complete_cohort_owner as owner
import native_complete_cohort_bundle as bundle
import native_complete_case_job as job
import native_complete_sentinel_launcher as launcher


class CompleteCustodyControls(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(); self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name).resolve(strict=True)
        self.block_child = patch("subprocess.Popen", side_effect=AssertionError("NO_CHILD_CONTROL"))
        self.block_child.start(); self.addCleanup(self.block_child.stop)
        self.block_exec = patch("os.execv", side_effect=AssertionError("NO_EXEC_CONTROL"))
        self.block_exec.start(); self.addCleanup(self.block_exec.stop)

    def put(self, root, name, raw):
        return bundle.create(root, name, raw)

    def case_main(self, success=True, export=True):
        root = self.root / "case"; root.mkdir()
        result = {"status": bundle.OWNER_STATUS if success else "FAIL", "actualRuntimeDispatches": 1,
                  "runtimeObservationAuthenticated": success}
        result_raw = bundle.encoded(result)
        (root/"result.original.json").write_bytes(result_raw)
        export_raw = b'{ "synthetic": "exact original whitespace" }\n'
        if export: (root/"case-export.original.json").write_bytes(export_raw)
        plan_path = self.root/"plan.json"; plan_path.write_bytes(b"{}")
        fake = SimpleNamespace(root=root, run=lambda:result)
        output = io.StringIO()
        with patch.object(owner, "validate_plan", return_value={"caseKey":"synthetic"}), \
             patch.object(owner, "CompleteCaseObservation", return_value=fake), \
             patch("signal.setitimer"), patch("signal.getitimer", return_value=(0.,0.)), \
             patch("signal.signal"), contextlib.redirect_stdout(output):
            code = owner.main(["--plan", str(plan_path)])
        return code, json.loads(output.getvalue()), root, result_raw, export_raw

    def test_captured_case_stdout_pins_exact_closed_result_and_export(self):
        code, observed, root, result, exported = self.case_main()
        self.assertEqual(code, 0)
        self.assertEqual(observed["ownerResult"], dict(bundle.file_pin(root/"result.original.json"),
                                                      path=str(root/"result.original.json")))
        self.assertEqual(observed["caseExport"], {"path":str(root/"case-export.original.json"),
                                                 "bytes":len(exported), "sha256":bundle.sha(exported)})
        self.assertFalse(observed["formalAcceptanceGranted"])

    def test_missing_successful_export_cannot_emit_success_descriptor(self):
        with self.assertRaises(ValueError): self.case_main(export=False)

    def test_failed_case_does_not_claim_export_even_when_a_file_exists(self):
        code, observed, *_ = self.case_main(success=False)
        self.assertEqual(code, 1); self.assertIsNone(observed["caseExport"])

    def outer_selection(self, name, kind, context):
        root = self.root/name; root.mkdir()
        originals = {"requestOriginal": b"{}\n", "terminalOriginal": b"{}\n",
                     "invocationResult": bundle.encoded(dict(schema="cherri-native-complete-owned-invocation/1",
                                                             kind=kind, **context)),
                     "invocationPlan": bundle.encoded(dict(schema="cherri-native-complete-invocation-plan/1",
                                                           kind=kind, **context)),
                     "launcherSource": b"# synthetic authority not authenticated\n"}
        selected = {"root":str(root)}
        for key, raw in originals.items():
            selected[key] = self.put(root, key+".original", raw)
        selected["contentMembers"] = bundle.inventory(root)
        return selected

    def test_assembly_retains_full_export_and_only_adds_external_selection_pin(self):
        p = self.root/"prepared"; p.mkdir()
        c = self.root/"case"; c.mkdir()
        context = {"controllerCommitSha":"a"*40, "runId":"synthetic", "runNonce":"1"*32,
                   "workflowUUID":"22222222-2222-2222-2222-222222222222"}
        raw_owner = bundle.encoded({"schema":bundle.OWNER_SCHEMA, "status":bundle.OWNER_STATUS,
            "error":None, "finalizationErrors":[], "actualRuntimeDispatches":1, "formalAcceptanceGranted":False})
        input_owner = self.put(c, "result.original.json", raw_owner)
        owner_pin = bundle.pin(raw_owner, "shared/owner-result.original.json")
        exported = {"case":{}, "context":context, "dispatch":{}, "raw":{}, "libraryRows":{},
                    "ownerOriginals":{"ownerResult":owner_pin},
                    "retainedFiles":{owner_pin["path"]:{"input":input_owner,"output":owner_pin["path"]}}}
        raw_export = json.dumps(exported, sort_keys=False, indent=3).encode()+b"\n"
        self.put(c, "case-export.original.json", raw_export)
        source = {"synthetic":True}
        prepared = SimpleNamespace(root=p, variants={"case":{}}, source=source,
            manifest={"contentMembers":{}, "canonicalGoExports":{}, "packetGoExport":{}, "liveSigningGoExport":{}},
            unchanged=lambda:None)
        join = {"sourceCommitSha":context["controllerCommitSha"], "runId":context["runId"], "runNonce":context["runNonce"]}
        outer = {"build":self.outer_selection("build-outer","build",join),
                 "cases":{"case":self.outer_selection("case-outer","case",join)}}
        identity = {"runId":"synthetic","hostId":"synthetic","controllerCommitSha":"a"*40,"ownerSourceSHA256":"b"*64}
        out = self.root/"bundle"
        with patch.object(bundle, "validate_case_export", side_effect=lambda value,*_:value):
            actual = bundle.assemble(prepared, {"case":str(c)}, out, identity, outer)
        retained = actual["outerCustodySelectionCandidates"]["cases"]["case"]["caseExport"]
        self.assertEqual((out/retained["path"]).read_bytes(), raw_export)
        self.assertEqual(retained["bytes"], len(raw_export)); self.assertEqual(retained["sha256"], bundle.sha(raw_export))
        self.assertEqual(set(actual["caseBindingCandidates"]["case"]),
                         {"context","dispatch","raw","ownerOriginals","libraryRows","observation"})
        self.assertFalse(actual["outerProviderAuthenticationExecuted"])

    def selection(self, **updates):
        value = {"schema":launcher.SCHEMA, "kind":"case", "hostId":launcher.HOST, "linkId":launcher.LINK,
                 "providerTimeoutSeconds":1240, "sourceCommitSha":"a"*40, "runId":"synthetic", "runNonce":"1"*32,
                 "invocationPlanFile":{}, "outerSource":{}, "pythonExecutable":{}}
        value.update(updates)
        return json.dumps(value, ensure_ascii=True, allow_nan=False, sort_keys=True, separators=(",",":"))

    def test_launcher_selection_requires_exact_provider_route_and_whole_limit(self):
        self.assertEqual(launcher.selection(self.selection())["kind"], "case")
        for change in ({"hostId":"other"},{"linkId":"other"},{"providerTimeoutSeconds":1241},
                       {"providerTimeoutSeconds":True},{"runNonce":"0"*32}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                launcher.selection(self.selection(**change))

    def test_launcher_rejects_unbound_noncanonical_or_duplicate_selection(self):
        for raw in (None, self.selection()+"\n", self.selection()[:-1]+',"kind":"case"}'):
            with self.subTest(raw=raw), self.assertRaises(ValueError): launcher.selection(raw)

    def test_launcher_hashes_actual_regular_input_and_rejects_alteration(self):
        path=self.root/"source.py"; path.write_bytes(b"original")
        pin=dict(bundle.file_pin(path), path=str(path))
        self.assertEqual(launcher.pinned(pin, 1024, keep=True)[0], b"original")
        path.write_bytes(b"tampered")
        with self.assertRaises(ValueError): launcher.pinned(pin, 1024)
        path.write_bytes(b"original")
        alias=self.root/"alias.py"; alias.symlink_to(path)
        with self.assertRaises(ValueError): launcher.pinned(dict(pin,path=str(alias)), 1024)
        self.assertEqual(launcher.pinned(dict(pin,path=str(alias)),1024,keep=True,allow_symlink=True)[0],b"original")

    def test_outer_debits_actual_launcher_time_without_extending_profile(self):
        plan=self.root/"invocation.json"; plan.write_bytes(b'{"kind":"case"}')
        with patch.object(job.time,"monotonic",return_value=100.0), patch.object(job.time,"clock_gettime",return_value=100.0), patch("signal.setitimer"), \
             patch("signal.getitimer", return_value=(0.,0.)), patch("signal.signal"), \
             patch.object(job,"invoke",return_value=0) as invoked:
            self.assertEqual(job.main(["--plan",str(plan),"--launcher-started-monotonic","95.0"]),0)
            self.assertEqual(invoked.call_args.args[1],95.0)
        self.assertEqual(job.PROFILES["case"]["wholeSeconds"],1240)
        self.assertEqual(job.PROFILES["case"]["childSeconds"],1200)

    def test_outer_rejects_expired_future_or_nonfinite_launcher_epoch(self):
        plan=self.root/"invocation.json"; plan.write_bytes(b'{"kind":"case"}')
        for value in ("90", "100.1", "nan", "inf", "-inf"):
            with self.subTest(value=value), patch.object(job.time,"monotonic",return_value=100.0), patch.object(job.time,"clock_gettime",return_value=100.0), \
                 patch("signal.setitimer"), patch("signal.getitimer", return_value=(0.,0.)), \
                 patch("signal.signal"), patch.object(job,"invoke") as invoked, self.assertRaises(ValueError):
                job.main(["--plan",str(plan),"--launcher-started-monotonic="+value])
            invoked.assert_not_called()


if __name__ == "__main__":
    unittest.main()
