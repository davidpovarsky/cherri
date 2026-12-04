"""Pure filter output and signing-preflight controls; no native runtime credit."""
import copy
import json
import os
from pathlib import Path
import plistlib
import re
import tempfile
import unittest
from unittest.mock import patch

import service


def action(parameters, identifier="is.workflow.actions.filter.photos"):
    return {"WFWorkflowActionIdentifier": identifier,
            "WFWorkflowActionParameters": parameters}


def shortcut(*actions):
    return plistlib.dumps({"WFWorkflowActions": list(actions)}, sort_keys=False)


class PureFilterGateTests(unittest.TestCase):
    def test_actual_original_simple_filters_keep_types_references_and_both_calls(self):
        root = Path(__file__).parent / "fixtures/pure-filter-simple"
        manifest = json.loads((root / "manifest.json").read_text())
        for key in ("source", "unsigned"):
            binding = manifest[key]
            data = (root / binding["path"]).read_bytes()
            self.assertEqual(service.digest(data), binding["sha256"])
            self.assertEqual(len(data), binding["bytes"])
        actual = (root / manifest["unsigned"]["path"]).read_bytes()
        self.assertEqual(service.unsigned_actions(actual), 3)
        actions = plistlib.loads(actual)["WFWorkflowActions"]
        self.assertEqual(len({a["WFWorkflowActionParameters"]["UUID"] for a in actions}), 3)
        producer = actions[0]["WFWorkflowActionParameters"]
        self.assertEqual(actions[0]["WFWorkflowActionIdentifier"], "is.workflow.actions.gettext")
        self.assertEqual(producer["CustomOutputName"], "input")
        for item, name in zip(actions[1:], ("first", "second"), strict=True):
            self.assertEqual(item["WFWorkflowActionIdentifier"], manifest["actionIdentifier"])
            parameters = item["WFWorkflowActionParameters"]
            expected = {"CustomOutputName": name, "UUID": parameters["UUID"],
                        "WFContentItemInputParameter": {"WFSerializationType": "WFTextTokenAttachment",
                            "Value": {"Type": "ActionOutput", "OutputName": "input", "OutputUUID": producer["UUID"]}},
                        "WFContentItemLimitEnabled": True, "WFContentItemLimitNumber": 5,
                        "WFContentItemSortProperty": "Name", "WFContentItemSortOrder": "A to Z"}
            self.assertEqual(json.dumps(parameters, sort_keys=True), json.dumps(expected, sort_keys=True))
            self.assertIs(type(parameters["WFContentItemLimitEnabled"]), bool)
            self.assertIs(type(parameters["WFContentItemLimitNumber"]), int)
        self.assertEqual(service.digest(actual), manifest["unsigned"]["sha256"])

    def test_actual_original_pure_success_does_not_preserve_native_table(self):
        root = Path(__file__).parent / "fixtures/pure-filter-static"
        manifest = json.loads((root / "manifest.json").read_text())
        for key in ("source", "unsigned"):
            binding = manifest[key]
            data = (root / binding["path"]).read_bytes()
            self.assertEqual(service.digest(data), binding["sha256"])
            self.assertEqual(len(data), binding["bytes"])
        actual = (root / manifest["unsigned"]["path"]).read_bytes()
        actions = plistlib.loads(actual)["WFWorkflowActions"]
        self.assertEqual(len(actions), 2)
        self.assertEqual(len({a["WFWorkflowActionParameters"]["UUID"] for a in actions}), 2)
        for item in actions:
            self.assertEqual(item["WFWorkflowActionIdentifier"], manifest["actionIdentifier"])
            parameters = {k: v for k, v in item["WFWorkflowActionParameters"].items()
                          if k not in ("UUID", "CustomOutputName")}
            self.assertNotEqual(json.dumps(parameters, sort_keys=True),
                                json.dumps(manifest["expectedParameters"], sort_keys=True))
            self.assertEqual(parameters["WFContentItemFilter"]["WFSerializationType"], "WFDictionaryFieldValue")
            self.assertIs(type(parameters["WFContentItemLimitNumber"]), float)
            self.assertIs(type(manifest["expectedParameters"]["WFContentItemLimitNumber"]), int)
        with self.assertRaisesRegex(service.ContractError, "PURE_FILTER_PREDICATE_UNSUPPORTED"):
            service.unsigned_actions(actual)

    def test_complex_values_are_explicitly_unsupported_including_native_looking_table(self):
        # These public synthetic shapes cover the observed normalization and
        # unsupported alternatives, not successful authoring/native acceptance.
        values = [
            {"WFSerializationType": "WFDictionaryFieldValue",
             "Value": {"WFDictionaryFieldValueItems": []}},
            {"WFSerializationType": "WFTextTokenAttachment",
             "Value": {"Type": "Variable", "VariableName": "predicate"}},
            {"WFSerializationType": "WFContentPredicateTableTemplate",
             "Value": {"WFActionParameterFilterPrefix": 1,
                       "WFActionParameterFilterTemplates": [],
                       "WFContentPredicateBoundedDate": False}},
            {"compound": "or", "predicates": [{"compound": "and", "predicates": []}]},
            [], "", False,
        ]
        for value in values:
            with self.subTest(value=value), self.assertRaisesRegex(
                    service.ContractError, "PURE_FILTER_PREDICATE_UNSUPPORTED.*action 0"):
                service.unsigned_actions(shortcut(action({"WFContentItemFilter": value})))

    def test_compound_only_and_or_cannot_bypass_gate(self):
        for value in ("0", "1", 0, 1):
            with self.subTest(value=value), self.assertRaisesRegex(
                    service.ContractError, "PURE_FILTER_PREDICATE_UNSUPPORTED"):
                service.unsigned_actions(shortcut(action({"WFCompoundType": value})))

    def test_limit_requires_explicit_boolean_enable_flag(self):
        for parameters in (
                {"WFContentItemLimitNumber": 5},
                {"WFContentItemLimitNumber": 5, "WFContentItemLimitEnabled": 1},
                {"WFContentItemLimitNumber": 5, "WFContentItemLimitEnabled": "true"},
                {"WFContentItemLimitEnabled": True},
                {"WFContentItemLimitEnabled": 0}):
            with self.subTest(parameters=parameters), self.assertRaisesRegex(
                    service.ContractError, "PURE_FILTER_LIMIT_UNSUPPORTED"):
                service.unsigned_actions(shortcut(action(parameters)))

    def test_limit_rejects_unobserved_types_and_nonpositive_values(self):
        for value in (True, False, -1, 0, 5.0, float("nan"), float("inf"), "5", [], {},
                      {"WFSerializationType": "WFTextTokenAttachment", "Value": {"Type": "Variable"}}):
            with self.subTest(value=value), self.assertRaisesRegex(
                    service.ContractError, "PURE_FILTER_LIMIT_UNSUPPORTED"):
                service.unsigned_actions(shortcut(action(
                    {"WFContentItemLimitEnabled": True, "WFContentItemLimitNumber": value})))

    def test_sort_rejects_dynamic_and_nonliteral_shapes(self):
        for key in ("WFContentItemSortProperty", "WFContentItemSortOrder"):
            for value in (True, 5, "", "  ", [], {},
                          {"WFSerializationType": "WFTextTokenString", "Value": {"string": "value"}}):
                with self.subTest(key=key, value=value), self.assertRaisesRegex(
                        service.ContractError, "PURE_FILTER_SORT_UNSUPPORTED"):
                    service.unsigned_actions(shortcut(action({key: value})))

    def test_omitted_filter_sort_and_explicit_limit_remain_unmodified(self):
        for parameters in (
                {}, {"WFContentItemSortProperty": "Name", "WFContentItemSortOrder": "A to Z"},
                {"WFContentItemLimitEnabled": True, "WFContentItemLimitNumber": 5},
                {"WFContentItemLimitEnabled": False, "WFContentItemLimitNumber": 5},
                {"WFContentItemLimitEnabled": False}):
            original = copy.deepcopy(parameters)
            data = shortcut(action(parameters), action(parameters))
            with self.subTest(parameters=parameters):
                self.assertEqual(service.unsigned_actions(data), 2)
                self.assertEqual(parameters, original)
                self.assertEqual(shortcut(action(parameters), action(parameters)), data)

    def test_all_filter_identifiers_are_checked_without_a_parallel_catalog(self):
        for suffix in ("photos", "files", "calendarevents", "images", "contacts", "reminders"):
            with self.subTest(suffix=suffix), self.assertRaisesRegex(
                    service.ContractError, "PURE_FILTER_PREDICATE_UNSUPPORTED.*action 1"):
                service.unsigned_actions(shortcut(action({}), action(
                    {"WFContentItemFilter": {}}, "is.workflow.actions.filter." + suffix)))

    def test_unrelated_provider_parameter_name_does_not_change(self):
        self.assertEqual(service.unsigned_actions(shortcut(action(
            {"WFContentItemFilter": "provider-owned data"}, "example.invalid.CustomIntent"))), 1)


class PureFilterPublicationTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        (self.root / "jobs/project").mkdir(parents=True)
        (self.root / "outputs").mkdir()
        self.source = self.root / "jobs/project/main.cherri"
        self.source.write_text('show("public control")\n')
        self.original = self.source.read_bytes()
        self.compiled = shortcut(action({}))
        self.calls = []
        self.mutate_source = False
        self.mutate_staged = False
        self.compiler_exit = 0
        self.signer = self.root / "synthetic-signer"
        self.signer.write_bytes(b"synthetic process control; never invoked")
        self.signer.chmod(0o700)
        self.signer_sha = service.digest(self.signer.read_bytes())
        self.provenance_mutation = None
        self.replace_retained_unsigned = False
        self.signed_inputs = []

    def execute(self, argv, stage, output, pass_fds=()):
        self.calls.append(argv)
        (output / "stdout.original.bin").write_bytes(b"public process control\n")
        (output / "stderr.original.bin").write_bytes(b"")
        if "--skip-sign" in argv:
            (stage / "control_unsigned.shortcut").write_bytes(self.compiled)
            if self.mutate_source:
                self.source.write_text("nothing()\n")
            if self.mutate_staged:
                Path(argv[1]).write_text("nothing()\n")
        else:
            self.assertEqual(argv[1], "sign")
            self.assertEqual(len(pass_fds), 3)
            unsigned = Path(argv[2]).read_bytes()
            source_path = next(x.removeprefix("--source-file=") for x in argv if x.startswith("--source-file="))
            source = Path(source_path).read_bytes()
            self.assertEqual(unsigned, self.compiled)
            self.assertEqual(source, self.original)
            self.assertEqual(service.digest(Path(argv[0]).read_bytes()), self.signer_sha)
            for fd in pass_fds:
                with self.assertRaises(PermissionError):
                    os.write(fd, b"changed")
            self.signed_inputs.append(unsigned)
            if self.replace_retained_unsigned:
                (output / "preflight/unsigned.shortcut").write_bytes(b"changed disk copy")
            destination = next(x.removeprefix("--output=") for x in argv if x.startswith("--output="))
            signed = b"AEA1synthetic-format-control"
            Path(destination).write_bytes(signed)
            provenance = {"schemaVersion": "1.4", "compilerCommitSha": service.UPSTREAM[0],
                          "sourceFile": Path(source_path).name, "sourceSha256": service.digest(source),
                          "unsignedFile": Path(argv[2]).name, "unsignedPlistSha256": service.digest(unsigned),
                          "unsignedByteSize": len(unsigned), "nativeActionCount": service.unsigned_actions(unsigned),
                          "signedFile": Path(destination).name, "signedArtifactSha256": service.digest(signed),
                          "signedByteSize": len(signed), "headerMagic": "AEA1"}
            if self.provenance_mutation:
                self.provenance_mutation(provenance)
            manifest = next(x.removeprefix("--manifest-out=") for x in argv if x.startswith("--manifest-out="))
            Path(manifest).write_text(json.dumps(provenance))
        return {"cancelled": False, "timedOut": False, "exitCode": self.compiler_exit}

    def run_operation(self, operation):
        with patch.object(service, "verify_installation", return_value={"fixture": "not a real installation"}), \
                patch.object(service, "execute", side_effect=self.execute):
            return service.compile_source(self.root, "a" * 64, operation, self.source,
                                          self.signer, self.signer_sha)

    def retained_report(self):
        reports = list((self.root / "outputs").glob("pure-request-*/result.original.json"))
        self.assertEqual(len(reports), 1)
        return json.loads(reports[0].read_text())

    def test_bad_filter_is_retained_as_failure_and_never_published(self):
        self.compiled = shortcut(action({"WFContentItemFilter": {
            "WFSerializationType": "WFDictionaryFieldValue", "Value": {}}}))
        with self.assertRaisesRegex(service.ContractError, "PURE_FILTER_PREDICATE_UNSUPPORTED"):
            self.run_operation("compile")
        report = self.retained_report()
        self.assertEqual(report["status"], "FAILED")
        self.assertNotIn("artifact", report)
        self.assertNotIn("filterParameterGate", report)
        self.assertFalse((Path(report["outputDirectory"]) / "unsigned.shortcut").exists())
        self.assertEqual((Path(report["requestDirectory"]) / "control_unsigned.shortcut").read_bytes(), self.compiled)
        self.assertEqual(self.source.read_bytes(), self.original)

    def test_bad_filter_never_invokes_signer(self):
        self.compiled = shortcut(action({"WFContentItemLimitNumber": 5}))
        with self.assertRaisesRegex(service.ContractError, "PURE_FILTER_LIMIT_UNSUPPORTED"):
            self.run_operation("sign")
        self.assertEqual(len(self.calls), 1)
        self.assertIn("--skip-sign", self.calls[0])
        self.assertNotIn("--hubsign", self.calls[0])
        report = self.retained_report()
        self.assertEqual(report["status"], "FAILED")
        self.assertIn("process", report["unsignedPreflight"])
        self.assertFalse((Path(report["outputDirectory"]) / "signed.shortcut").exists())
        self.assertNotIn("artifact", report["unsignedPreflight"])

    def test_supported_unsigned_output_is_published_byte_identically(self):
        self.compiled = shortcut(action({"WFContentItemSortProperty": "Name"}), action({}))
        report = self.run_operation("compile")
        self.assertEqual(report["actions"], 2)
        self.assertEqual(report["status"], "COMPILED_UNSIGNED_PLIST")
        self.assertEqual(report["filterParameterGate"], "PASS_BOUNDED_FILTER_SHAPES")
        self.assertEqual(Path(report["artifact"]["path"]).read_bytes(), self.compiled)
        self.assertEqual(self.source.read_bytes(), self.original)
        self.assertEqual(len(self.calls), 1)

    def test_sign_control_runs_after_preflight_without_claiming_signature_validation(self):
        report = self.run_operation("sign")
        self.assertEqual(len(self.calls), 2)
        self.assertIn("--skip-sign", self.calls[0])
        self.assertIn("--hubsign", self.calls[1])
        self.assertEqual(report["status"], "EXACT_FILE_SIGNER_AEA1_FORMAT_ONLY")
        self.assertFalse(report["cryptographicSignatureVerified"])
        self.assertFalse(report["nativeRuntimeCredit"])
        self.assertEqual(Path(report["unsignedPreflight"]["artifact"]["path"]).read_bytes(), self.compiled)
        self.assertEqual(report["unsignedPreflight"]["artifact"]["sha256"], service.digest(self.compiled))
        self.assertEqual(self.signed_inputs, [self.compiled])
        self.assertFalse(report["signer"]["isPureCompiler"])

    def test_replaced_disk_copy_cannot_change_signed_bytes_or_publish(self):
        self.replace_retained_unsigned = True
        with self.assertRaisesRegex(service.ContractError, "Unsigned preflight copy changed"):
            self.run_operation("sign")
        self.assertEqual(self.signed_inputs, [self.compiled])
        report = self.retained_report()
        self.assertEqual(report["status"], "FAILED")
        self.assertFalse((Path(report["outputDirectory"]) / "signed.shortcut").exists())

    def test_replaced_candidate_and_provenance_cannot_change_published_snapshots(self):
        read = service.regular_bytes
        replacements = []

        def replace_after_read(path, limit=64 * 1024 * 1024):
            data = read(path, limit)
            if Path(path).name == "provenance.original.json":
                (Path(path).parent / "signed.shortcut").write_bytes(b"AEA1unverified replacement")
                Path(path).write_bytes(b'{"unverified":"replacement"}')
                replacements.append(data)
            return data

        with patch.object(service, "regular_bytes", side_effect=replace_after_read):
            report = self.run_operation("sign")
        self.assertEqual(len(replacements), 1)
        published = Path(report["artifact"]["path"]).read_bytes()
        self.assertEqual(published, b"AEA1synthetic-format-control")
        self.assertEqual(service.digest(published), report["artifact"]["sha256"])
        retained = Path(report["signingProvenance"]["path"]).read_bytes()
        self.assertEqual(retained, replacements[0])
        self.assertEqual(service.digest(retained), report["signingProvenance"]["sha256"])
        self.assertEqual(len(self.signed_inputs), 1)

    def test_original_private_path_is_not_hidden_by_sealed_descriptor(self):
        renamed = self.source.parent / "01.plist-input.cherri"
        self.source.rename(renamed)
        self.source = renamed
        with self.assertRaisesRegex(service.ContractError, "PURE_SIGN_PRIVACY_PATH"):
            self.run_operation("sign")
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(self.signed_inputs, [])

    def test_original_private_path_beside_hebrew_is_not_hidden_by_unicode_boundary(self):
        renamed = self.source.parent / "שלום00.plist.cherri"
        self.source.rename(renamed)
        self.source = renamed
        with self.assertRaisesRegex(service.ContractError, "PURE_SIGN_PRIVACY_PATH"):
            self.run_operation("sign")
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(self.signed_inputs, [])

    def test_wrong_exact_input_provenance_never_publishes_signed_output(self):
        self.provenance_mutation = lambda value: value.update(unsignedPlistSha256="0" * 64)
        with self.assertRaisesRegex(service.ContractError, "PURE_SIGN_PROVENANCE_MISMATCH"):
            self.run_operation("sign")
        self.assertEqual(len(self.signed_inputs), 1)
        report = self.retained_report()
        self.assertFalse((Path(report["outputDirectory"]) / "signed.shortcut").exists())
        self.assertNotIn("artifact", report)

    def test_unpinned_signer_fails_before_any_signing(self):
        self.signer_sha = None
        with self.assertRaisesRegex(service.ContractError, "PURE_SIGNER_REQUIRED"):
            self.run_operation("sign")
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(self.signed_inputs, [])

    def test_replaced_signer_fails_before_any_signing(self):
        self.signer.write_bytes(b"replaced signer")
        with self.assertRaisesRegex(service.ContractError, "PURE_SIGNER_CHANGED"):
            self.run_operation("sign")
        self.assertEqual(len(self.calls), 1)

    def test_source_change_after_preflight_never_invokes_signer(self):
        self.mutate_source = True
        with self.assertRaisesRegex(service.ContractError, "Authored project changed"):
            self.run_operation("sign")
        self.assertEqual(len(self.calls), 1)

    def test_staged_source_change_after_preflight_never_invokes_signer(self):
        self.mutate_staged = True
        with self.assertRaisesRegex(service.ContractError, "Staged project changed"):
            self.run_operation("sign")
        self.assertEqual(len(self.calls), 1)

    def test_failed_unsigned_preflight_never_invokes_signer(self):
        self.compiler_exit = 1
        with self.assertRaisesRegex(service.ContractError, "Upstream compiler failed"):
            self.run_operation("sign")
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(self.retained_report()["status"], "FAILED")


class PureSealedSignerTests(unittest.TestCase):
    def test_signer_privacy_boundaries_match_go_ascii_word_definition(self):
        for path in ("שלום00.plist.cherri", "00.plistשלום", "dir/01.plist-input.cherri"):
            with self.subTest(path=path):
                self.assertIsNotNone(service.SIGNING_PRIVACY_DENY_REGEX.search(path))
        for path in ("public00.plist.cherri", "00.plistPublic", "public-fixture.cherri"):
            with self.subTest(path=path):
                self.assertIsNone(service.SIGNING_PRIVACY_DENY_REGEX.search(path))

    def test_original_signer_privacy_path_expression_has_not_drifted(self):
        source = (Path(__file__).resolve().parents[2] / "signing.go").read_text()
        original = re.search(r"var signingPrivacyDenyPattern = regexp.MustCompile\(`([^`]+)`\)", source)
        self.assertIsNotNone(original)
        self.assertEqual(service.SIGNING_PRIVACY_DENY_PATTERN, original.group(1))

    def test_actual_synthetic_process_receives_only_sealed_snapshots(self):
        signer = b"""#!/usr/bin/python3
import hashlib,json,os,sys
from pathlib import Path
inputs=[Path(name).read_bytes() for name in sys.argv[1:]]
blocked=[]
for name in sys.argv[1:]:
    try:
        with open(name,'wb') as stream: stream.write(b'changed')
    except PermissionError:
        blocked.append(True)
print(json.dumps({'hashes':[hashlib.sha256(data).hexdigest() for data in inputs], 'blocked':blocked}))
"""
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            unsigned = shortcut(action({}))
            source = b'show("public sealed control")\n'
            retained = root / "retained.shortcut"
            retained.write_bytes(unsigned)
            with service.sealed_signing_input(signer, "synthetic-signer", executable=True) as (signer_fd, signer_path), \
                    service.sealed_signing_input(unsigned, "unsigned") as (unsigned_fd, unsigned_path), \
                    service.sealed_signing_input(source, "source") as (source_fd, source_path):
                retained.write_bytes(b"replacement disk bytes")
                report = service.execute([signer_path, unsigned_path, source_path], root, root,
                                         timeout=5, pass_fds=(signer_fd, unsigned_fd, source_fd))
            self.assertEqual(report["exitCode"], 0)
            observed = json.loads((root / "stdout.original.bin").read_bytes())
            self.assertEqual(observed["hashes"], [service.digest(unsigned), service.digest(source)])
            self.assertEqual(observed["blocked"], [True, True])
            self.assertTrue(report["cleanup"]["groupGone"])


if __name__ == "__main__":
    unittest.main()
