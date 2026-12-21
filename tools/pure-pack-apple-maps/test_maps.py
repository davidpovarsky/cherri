#!/usr/bin/env python3
"""Bounded tests read retained original-Pure outputs; never invoke the compiler."""
from __future__ import annotations
import base64,copy,hashlib,importlib.util,json,os
from pathlib import Path
import plistlib,subprocess,sys,unittest
sys.dont_write_bytecode=True
HERE=Path(__file__).resolve().parent
def module(name,path):
 spec=importlib.util.spec_from_file_location(name,path);obj=importlib.util.module_from_spec(spec);spec.loader.exec_module(obj);return obj
guard=module("maps_guard_tests",HERE/"verify_maps.py")
encoder=module("maps_encoder_tests",HERE/"encode_maps_values.py")
def exact(test,actual,expected):
 test.assertIs(type(actual),type(expected))
 if type(actual) is dict:
  test.assertEqual(actual.keys(),expected.keys())
  for k in actual:exact(test,actual[k],expected[k])
 elif type(actual) is list:
  test.assertEqual(len(actual),len(expected))
  for x,y in zip(actual,expected):exact(test,x,y)
 else:test.assertEqual(actual,expected)
def descriptor(intent):
 return {"AppIntentIdentifier":intent,"BundleIdentifier":"com.apple.Maps","Name":"Maps","TeamIdentifier":"0000000000"}
def action(intent,params):
 return {"WFWorkflowActionIdentifier":intent,"WFWorkflowActionParameters":params}
class MapsOriginalOutputTests(unittest.TestCase):
 @classmethod
 def setUpClass(cls):
  cls.root=Path(os.environ["CHERRI_PURE_MAPS_CASE_SET"]).resolve()
  cls.index=json.loads((cls.root/"index.original.json").read_bytes())
  cls.cases={}
  cls.artifacts={}
  for row in cls.index["cases"]:
   if row["name"] in cls.cases:raise AssertionError("Repeated selected case identity")
   cls.cases[row["name"]]=row
   if row["exitCode"]==0:
    p=cls.root/row["unsignedRelativePath"]
    if cls.root not in p.resolve().parents or p.is_symlink():raise AssertionError("Artifact custody escaped case set")
    raw=p.read_bytes()
    if hashlib.sha256(raw).hexdigest()!=row["unsignedSHA256"]:raise AssertionError("Original artifact changed")
    cls.artifacts[row["name"]]=raw
  cls.manifest=json.loads((HERE/"fixtures/cases.json").read_bytes())
 def graph(self,name="expressible-navigation-chain"):
  return plistlib.loads(self.artifacts[name])
 def params(self,g,i):return g["WFWorkflowActions"][i]["WFWorkflowActionParameters"]
 def rejected(self,g,code):
  with self.assertRaisesRegex(guard.WireError,"^"+code):guard.verify(g)
 def ident(self,g,name):
  rows=[(i,a["WFWorkflowActionParameters"]) for i,a in enumerate(g["WFWorkflowActions"]) if a["WFWorkflowActionParameters"].get("CustomOutputName")==name]
  self.assertEqual(len(rows),1);return rows[0]
 def ref(self,g,name):
  _,p=self.ident(g,name);return {"WFSerializationType":"WFTextTokenAttachment","Value":{"Type":"ActionOutput","OutputUUID":p["UUID"],"OutputName":name}}
 def expected_action(self,g,intent,name,values):
  _,p=self.ident(g,name)
  return action("com.apple.Maps."+intent,{"AppIntentDescriptor":descriptor(intent),"UUID":p["UUID"],"CustomOutputName":name,**values})
 def seed_action(self,g,name,value):
  _,p=self.ident(g,name);return action("is.workflow.actions.gettext",{"UUID":p["UUID"],"CustomOutputName":name,"WFTextActionText":value})
 def test_original_case_identity_and_expected_compiler_outcomes(self):
  requested={**self.manifest["baseline"],**self.manifest["expressibility"],**self.manifest["candidate"]}
  self.assertEqual(set(self.cases),set(requested))
  for name,code in requested.items():
   with self.subTest(name=name):
    row=self.cases[name];self.assertEqual(row["exitCode"],code);self.assertFalse(row["timedOut"])
    self.assertEqual(name in self.artifacts,code==0)
 def test_exact_three_native_ids_nine_fields_and_four_authoring_declarations(self):
  self.assertEqual(set(guard.PROFILES),{"com.apple.Maps."+x for x in ("MapsShowPlacesInAppIntent","StartNavigationIntent","UpdateNavigationIntent")})
  self.assertEqual(sum(len(v["fields"]) for v in guard.PROFILES.values()),9)
  declarations=[line for line in (HERE/"Maps.cherri").read_text().splitlines() if line.startswith("action ")]
  self.assertEqual(len(declarations),4)
  self.assertEqual(sum("'com.apple.Maps.StartNavigationIntent'" in x for x in declarations),2)
 def test_encoder_reproduces_exact_original_reference_dictionaries(self):
  actual=[line for line in (HERE/"Maps.cherri").read_text().splitlines() if line.startswith("#ref ")]
  self.assertEqual(actual,encoder.observed_lines());self.assertEqual(len(actual),8)
  for line in actual:
   value=json.loads(base64.b64decode(line.split()[2],validate=True));self.assertIs(type(value),dict)
 def test_all_five_literal_transport_complete_original_actions(self):
  g=self.graph("transport-options");seed=self.ref(g,"places")
  expected=[self.seed_action(g,"places","synthetic Maps entity collection")]
  for option in ("driving","walking","transit","cycling","any"):
   expected.append(self.expected_action(g,"StartNavigationIntent",option+"Session",
      {"origin":seed,"destinations":seed,"transportationType":{"identifier":option,"value":option}}))
  exact(self,g["WFWorkflowActions"],expected)
  r=guard.verify(g);self.assertEqual(r["checkedActionCount"],5);self.assertEqual(len(r["referenceEdges"]),10)
 def test_dynamic_references_unicode_and_all_nine_complete_fields(self):
  g=self.graph("dynamic-all-fields");places=self.ref(g,"places");language=self.ref(g,"language")["Value"]
  expected=[self.seed_action(g,"places","synthetic Maps entity collection"),self.seed_action(g,"language","עברית"),self.seed_action(g,"transportation","walking"),
   self.expected_action(g,"StartNavigationIntent","dynamicSession",{"origin":places,"destinations":places,"transportationType":self.ref(g,"transportation"),"preferences":places}),
   self.expected_action(g,"UpdateNavigationIntent","dynamicUpdated",{"navigation":self.ref(g,"dynamicSession"),"waypoints":places}),
   self.expected_action(g,"MapsShowPlacesInAppIntent","shownDynamicAnchor",{"places":places,"attributes":places,"languageId":{"WFSerializationType":"WFTextTokenString","Value":{"string":"🧭 שלום \ufffc","attachmentsByRange":{"{8, 1}":language}}}})]
  exact(self,g["WFWorkflowActions"],expected)
  r=guard.verify(g);self.assertEqual(sum(len(x) for x in r["checkedFieldsByIdentifier"].values()),9);self.assertEqual(len(r["referenceEdges"]),9)
 def test_optional_nil_omission_and_repeated_occurrence_identity(self):
  g=self.graph("optional-and-repeated");places=self.ref(g,"places")
  expected=[self.seed_action(g,"places","synthetic Maps entity collection")]
  for name in ("firstSession","secondSession"):
   expected.append(self.expected_action(g,"StartNavigationIntent",name,{"origin":places,"destinations":places,"transportationType":{"identifier":"driving","value":"driving"}}))
  expected.append(self.expected_action(g,"UpdateNavigationIntent","repeatedUpdated",{"navigation":self.ref(g,"secondSession"),"waypoints":places}))
  for name in ("firstShownAnchor","secondShownAnchor"):
   expected.append(self.expected_action(g,"MapsShowPlacesInAppIntent",name,{"places":places,"attributes":places,"languageId":""}))
  exact(self,g["WFWorkflowActions"],expected)
  r=guard.verify(g);self.assertEqual(r["uniqueProducerUUIDs"],6);self.assertEqual(r["voidIdentityAnchorCount"],2);self.assertEqual(len(r["referenceEdges"]),10)
 def test_every_actual_wire_negative_refuses_its_frozen_boundary(self):
  for name,code in self.manifest["wireExpected"].items():
   if code not in ("PASS","COMPILER_REJECT"):
    with self.subTest(name=name):self.rejected(self.graph(name),code)
 def test_missing_api_is_original_compiler_diagnostic_not_admission(self):
  row=self.cases["original-missing-api"];self.assertEqual(row["exitCode"],1)
  self.assertIn("pureStartMapsNavigation",row["stdout"]+row["stderr"])
  transport=self.cases["reject-transport-string"]
  self.assertEqual(transport["exitCode"],1)
  diagnostic=transport["stdout"]+transport["stderr"]
  self.assertIn('Invalid value "walking" (text)',diagnostic)
  self.assertIn("argument 'transportationType' (variable)",diagnostic)
  self.assertNotIn("reject-transport-string",self.artifacts)
 def test_all_descriptor_strings_are_independent_exact_native_contract(self):
  for key in ("AppIntentIdentifier","BundleIdentifier","Name","TeamIdentifier"):
   with self.subTest(key=key):
    g=self.graph();self.params(g,1)["AppIntentDescriptor"][key]+="_changed";self.rejected(g,"E_MAPS_DESCRIPTOR")
 def test_descriptor_extra_keys_and_dictionary_wrappers_refused(self):
  for value in ({**descriptor("StartNavigationIntent"),"unknown":True},{"Value":descriptor("StartNavigationIntent"),"WFSerializationType":"WFDictionaryFieldValue"}):
   g=self.graph();self.params(g,1)["AppIntentDescriptor"]=value;self.rejected(g,"E_MAPS_DESCRIPTOR")
 def test_unknown_native_id_refused(self):
  g=self.graph();g["WFWorkflowActions"][1]["WFWorkflowActionIdentifier"]="com.apple.Maps.UnobservedIntent";self.rejected(g,"E_MAPS_IDENTIFIER")
 def test_extra_parameter_is_not_silently_discarded(self):
  g=self.graph();self.params(g,1)["OpenWhenRun"]=True;self.rejected(g,"E_MAPS_KEYS")
 def test_required_fields_cannot_disappear(self):
  for i,key in ((1,"origin"),(1,"destinations"),(1,"transportationType"),(2,"navigation"),(2,"waypoints"),(3,"places"),(3,"attributes"),(3,"languageId")):
   with self.subTest(index=i,key=key):
    g=self.graph();del self.params(g,i)[key];self.rejected(g,"E_MAPS_REQUIRED:"+key)
 def test_literal_empty_and_nonempty_arrays_never_gain_native_credit(self):
  for value in ([],["location"],{"WFSerializationType":"WFArrayParameterState","Value":[]}):
   g=self.graph();self.params(g,1)["destinations"]=value;self.rejected(g,"E_MAPS_REFERENCE_ONLY:destinations")
 def test_entity_literal_dictionary_never_becomes_native_entity(self):
  g=self.graph();self.params(g,1)["origin"]={"name":"invented place"};self.rejected(g,"E_MAPS_REFERENCE_ONLY:origin")
 def test_transport_literal_field_types_and_option_agreement_are_exact(self):
  for value in ({"identifier":True,"value":True},{"identifier":"driving","value":"walking"},{"identifier":"flying","value":"flying"}):
   g=self.graph();self.params(g,1)["transportationType"]=value;self.rejected(g,"E_MAPS_TRANSPORT")
 def test_transport_text_token_and_bare_string_are_not_attachments(self):
  for value in ("walking",{"WFSerializationType":"WFTextTokenString","Value":{"string":"\ufffc","attachmentsByRange":{}}}):
   g=self.graph();self.params(g,1)["transportationType"]=value;self.rejected(g,"E_INPUT_ATTACHMENT")
 def test_reference_uuid_must_belong_to_an_earlier_actual_producer(self):
  g=self.graph();self.params(g,1)["origin"]["Value"]["OutputUUID"]=self.params(g,2)["UUID"];self.rejected(g,"E_REFERENCE_ORDER")
 def test_reference_output_name_must_match_uuid_owner(self):
  g=self.graph();self.params(g,1)["origin"]["Value"]["OutputName"]="wrongName";self.rejected(g,"E_REFERENCE_NAME")
 def test_global_and_mutable_variable_refs_are_not_named_action_outputs(self):
  for value in ({"Type":"Variable","VariableName":"places"},{"Type":"ExtensionInput"},{"Type":"CurrentLocation"}):
   g=self.graph();self.params(g,1)["origin"]["Value"]=value;self.rejected(g,"E_REFERENCE")
 def test_duplicate_uuid_is_rejected_across_unrelated_action_records(self):
  g=self.graph();extra=copy.deepcopy(g["WFWorkflowActions"][0]);extra["WFWorkflowActionIdentifier"]="vendor.synthetic";g["WFWorkflowActions"].append(extra);self.rejected(g,"E_DUPLICATE_UUID")
 def test_ambiguous_producer_names_are_not_resolved_by_guessing(self):
  g=self.graph();self.params(g,2)["CustomOutputName"]="mapsSeed";self.rejected(g,"E_MAPS_NAME_AMBIGUOUS")
 def test_missing_and_malformed_per_occurrence_uuid_are_rejected(self):
  g=self.graph();del self.params(g,1)["UUID"];self.rejected(g,"E_MAPS_UUID")
  g=self.graph();self.params(g,1)["UUID"]="fake";self.rejected(g,"E_UUID")
 def test_native_void_signature_stays_empty(self):
  s=(HERE/"Maps.cherri").read_text().split("action 'com.apple.Maps.MapsShowPlacesInAppIntent'",1)[1].split("action '",1)[0]
  self.assertTrue(s.strip().endswith(")"));self.assertNotIn("):",s);self.assertEqual(guard.PROFILES["com.apple.Maps.MapsShowPlacesInAppIntent"]["outputType"],"")
 def test_void_anchor_uuid_is_rejected_inside_foreign_nested_parameter(self):
  g=self.graph();uid=self.params(g,3)["UUID"]
  g["WFWorkflowActions"].append(action("vendor.synthetic",{"opaque":{"inside":[{"OutputUUID":uid}]}}));self.rejected(g,"E_VOID_REFERENCE")
 def test_void_anchor_name_is_rejected_even_without_uuid(self):
  for value in ({"Type":"ActionOutput","OutputName":"shownPlacesAnchor"},{"Type":"Variable","VariableName":"shownPlacesAnchor"}):
   g=self.graph();g["WFWorkflowActions"].append(action("vendor.synthetic",{"opaque":[value]}));self.rejected(g,"E_VOID_REFERENCE")
 def test_utf16_reference_range_cannot_move_into_a_surrogate_pair(self):
  g=self.graph("dynamic-all-fields");_,p=self.ident(g,"shownDynamicAnchor");a=p["languageId"]["Value"]["attachmentsByRange"]
  a["{1, 1}"]=a.pop("{8, 1}");self.rejected(g,"E_TITLE_RANGE")
 def test_text_token_reference_name_and_uuid_are_checked(self):
  g=self.graph("dynamic-all-fields");_,p=self.ident(g,"shownDynamicAnchor");p["languageId"]["Value"]["attachmentsByRange"]["{8, 1}"]["OutputName"]="wrong";self.rejected(g,"E_REFERENCE_NAME")
 def test_verification_does_not_mutate_input_or_claim_runtime(self):
  g=self.graph("dynamic-all-fields");snapshot=copy.deepcopy(g);r=guard.verify(g);exact(self,g,snapshot)
  for key in ("nativeRuntimeCredit","entityTypeValidityVerified","otherActionParametersVerified","literalArraysSupported","assemblyAdoption"):self.assertIs(r[key],False)
 def test_cycle_and_depth_bounds_are_fail_closed(self):
  g=self.graph();g["cycle"]=g;self.rejected(g,"E_VALUE_CYCLE")
  g=self.graph();cursor=g
  for _ in range(guard.MAX_DEPTH+1):cursor["nested"]={};cursor=cursor["nested"]
  self.rejected(g,"E_VALUE_BOUND")
 def test_action_count_and_node_count_bounds_are_fail_closed(self):
  g=self.graph();g["WFWorkflowActions"]=[action("vendor.synthetic",{}) for _ in range(guard.MAX_ACTIONS+1)];self.rejected(g,"E_ACTION_BOUND")
  g=self.graph();g["tooMany"]=[None]*(guard.MAX_NODES+1);self.rejected(g,"E_VALUE_BOUND")
 def test_invalid_plist_and_oversized_raw_input_refuse(self):
  with self.assertRaisesRegex(guard.WireError,"^E_PLIST"):guard.verify_bytes(b"not a plist")
  with self.assertRaisesRegex(guard.WireError,"^E_INPUT_SIZE"):guard.verify_bytes(b"x"*(16*1024*1024+1))
 def test_cli_reads_original_positive_bytes(self):
  p=self.root/self.cases["dynamic-all-fields"]["unsignedRelativePath"]
  before=p.read_bytes();q=subprocess.run([sys.executable,"-B",str(HERE/"verify_maps.py"),str(p)],capture_output=True,timeout=10)
  self.assertEqual(q.returncode,0,q.stderr);v=json.loads(q.stdout);self.assertTrue(v["ok"]);self.assertFalse(v["nativeRuntimeCredit"]);self.assertEqual(p.read_bytes(),before)
 def test_cli_returns_nonzero_for_original_unsupported_array_bytes(self):
  p=self.root/self.cases["unsupported-static-empty-array"]["unsignedRelativePath"]
  before=p.read_bytes();q=subprocess.run([sys.executable,"-B",str(HERE/"verify_maps.py"),str(p)],capture_output=True,timeout=10)
  self.assertEqual(q.returncode,1,q.stdout);v=json.loads(q.stderr);self.assertFalse(v["ok"]);self.assertIn("E_MAPS_REFERENCE_ONLY:places",v["error"]);self.assertEqual(p.read_bytes(),before)
if __name__=="__main__":unittest.main(verbosity=2)
