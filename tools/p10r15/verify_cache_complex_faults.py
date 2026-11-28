#!/usr/bin/env python3
"""Causal mutations of retained actual cache graphs, using the independent oracle."""
from pathlib import Path
import copy,hashlib,json,sys
from verify_cache_complex_graphs import test_case,NativeAbort

MODE={"empty_items":1,"alias_bool":True,"collapse_one":True,"drop_split_empty":True,"compact_numbers":True,"pretty":True}
def params(action):return action.get("WFWorkflowActionParameters") or {}
def name(action):return action["WFWorkflowActionIdentifier"].removeprefix("is.workflow.actions.")
def refs(value):
 out=[]
 if isinstance(value,dict):
  if value.get("Type")=="ActionOutput":out.append(value["OutputUUID"])
  for child in value.values():out.extend(refs(child))
 elif isinstance(value,list):
  for child in value:out.extend(refs(child))
 return out
def literal(value):
 if isinstance(value,str):return value
 if isinstance(value,dict) and value.get("WFSerializationType")=="WFTextTokenString":
  state=value["Value"]
  if not state.get("attachmentsByRange"):return state["string"]
 return None
def body_start(actions):
 indices=[i for i,a in enumerate(actions) if name(a)=="gettext" and literal(params(a).get("WFTextActionText"))=="P15_CACHE_BODY_ONCE"]
 assert len(indices)==1
 return indices[0]
def rows(action):
 items=params(action).get("WFItems")
 if not isinstance(items,dict) or items.get("WFSerializationType")!="WFDictionaryFieldValue":return []
 return items["Value"]["WFDictionaryFieldValueItems"]
def capture_contract(record):
 a=record["actions"];first=params(a[0]);start=body_start(a)
 assert name(a[0])=="setvariable" and "WFInput" not in first,"Previous snapshot must be the first actual omitted-input action"
 assert first["WFVariableName"].endswith("_input")
 assert name(a[start-1])=="getvariable"
 variable=params(a[start-1])["WFVariable"]["Value"]
 assert variable=={"Type":"Variable","VariableName":first["WFVariableName"]},"restore is not original input"
 guard=params(a[start-2])
 assert name(a[start-2])=="conditional" and guard["WFControlFlowMode"]==0 and guard["WFCondition"]==4 and guard["WFNumberValue"]==0
def find_body_list(actions):
 start=body_start(actions)
 return next(a for a in actions[start+1:] if name(a)=="list")
def drop_list(actions):
 items=params(find_body_list(actions))["WFItems"];assert len(items)==3
 items.pop(1)
def reorder_list(actions):
 items=params(find_body_list(actions))["WFItems"];assert len(items)==3
 items[0],items[-1]=items[-1],items[0]
def drop_empty_array_state(actions):
 for a in actions[body_start(actions)+1:]:
  for row in rows(a):
   if literal(row["WFKey"])=="empty" and row["WFItemType"]==2:
    assert row["WFValue"]["Value"]==[]
    del row["WFValue"]["Value"];return
 raise AssertionError("empty array mutation site missing")
def bool_as_number(actions):
 for a in actions[body_start(actions)+1:]:
  for row in rows(a):
   if row["WFItemType"]==4:
    row["WFItemType"]=3;return
 raise AssertionError("Bool field missing")
def null_presence(actions):
 for a in actions[body_start(actions)+1:]:
  for row in rows(a):
   if literal(row["WFKey"])=="has_value":
    assert literal(row["WFValue"])=="1"
    row["WFValue"]["Value"]["string"]="0";return
 raise AssertionError("null source cell missing")
def native_header_number(actions):
 for a in actions:
  r=rows(a)
  if {literal(x["WFKey"]) for x in r}=={"version","typeTag","created","expires","ttl","namespace","value"}:
   row=next(x for x in r if literal(x["WFKey"])=="version")
   assert row["WFItemType"]==0;row["WFItemType"]=3;return
 raise AssertionError("structural envelope missing")
def scalar_namespace(actions):
 hits=0
 for a in actions:
  if name(a) in ("getstoredcontent","setstoredcontent"):
   params(a)["WFStoredContentKey"]="cherri.cache.v1.local.number.wrong";hits+=1
 assert hits==2
def scope_flip(actions):
 hits=0
 for a in actions:
  if name(a) in ("getstoredcontent","setstoredcontent"):
   params(a)["WFStoredContentGlobalValue"]=True;hits+=1
 assert hits==2
def eager_hit_polarity(actions):
 guard=params(actions[body_start(actions)-2])
 assert guard["WFCondition"]==4 and guard["WFNumberValue"]==0
 guard["WFCondition"]=5
def invented_previous(actions):
 assert name(actions[0])=="setvariable" and "WFInput" not in params(actions[0])
 params(actions[0])["WFInput"]="fabricated"
def duplicate_uuid(actions):
 selected=[a for a in actions if params(a).get("UUID")]
 assert len(selected)>1
 params(selected[1])["UUID"]=params(selected[0])["UUID"]
def wrong_result(actions):
 candidates=[a for a in actions if name(a)=="getvariable" and params(a).get("CustomOutputName")=="cached"]
 assert len(candidates)==1
 variable=params(candidates[0])["WFVariable"]["Value"]
 assert variable["Type"]=="Variable" and variable["VariableName"].endswith("_result")
 variable["VariableName"]+="__wrong"
def remove_text_base64_roundtrip(actions):
 decodes=[i for i,a in enumerate(actions) if name(a)=="base64encode" and params(a).get("WFEncodeMode")=="Decode"]
 assert len(decodes)>=2
 decode=decodes[-1]
 encoded=next(a for a in actions[decode+1:] if name(a)=="base64encode" and params(a).get("WFEncodeMode")=="Encode")
 encoded_id=params(encoded)["UUID"]
 digest=next(a for a in actions[decode+1:] if name(a)=="hash" and refs(params(a).get("WFInput"))==[encoded_id])
 digest_id=params(digest)["UUID"]
 for i,a in enumerate(actions[decode+1:],decode+1):
  p=params(a)
  if name(a)=="conditional" and p.get("WFControlFlowMode")==0 and digest_id in refs(p.get("WFConditionalActionString")):
   assert p["WFCondition"]==5 and name(actions[i+1])=="setvariable"
   assert params(actions[i+1])["WFVariableName"].endswith("_valid")
   actions[i+1]={"WFWorkflowActionIdentifier":"is.workflow.actions.nothing","WFWorkflowActionParameters":{}}
   return
 raise AssertionError("text roundtrip guard missing")
def remove_split_rejoin_guard(actions):
 candidates=[i for i,a in enumerate(actions) if name(a)=="text.combine" and params(a).get("WFTextCustomSeparator")=="|"]
 assert candidates
 joined_id=params(actions[candidates[0]])["UUID"]
 digest=next(a for a in actions[candidates[0]+1:] if name(a)=="hash" and refs(params(a).get("WFInput"))==[joined_id])
 digest_id=params(digest)["UUID"]
 for i,a in enumerate(actions[candidates[0]+1:],candidates[0]+1):
  p=params(a)
  if name(a)=="conditional" and p.get("WFControlFlowMode")==0 and digest_id in refs(p.get("WFConditionalActionString")):
   assert name(actions[i+1])=="setvariable" and params(actions[i+1])["WFVariableName"].endswith("_valid")
   actions[i+1]={"WFWorkflowActionIdentifier":"is.workflow.actions.nothing","WFWorkflowActionParameters":{}}
   return
 raise AssertionError("rejoin guard missing")
def number_json_as_text(actions):
 for a in actions[body_start(actions)+1:]:
  r=rows(a)
  if len(r)==1 and literal(r[0]["WFKey"])=="_cherri_cache_value" and r[0]["WFItemType"]==3:
   r[0]["WFItemType"]=0;return
 raise AssertionError("Number JSON fragment field missing")


def retag_carrier(actions,action,key):
 for item in actions:
  p=params(item);value=p.get(key)
  if name(item)!=action or not isinstance(value,dict):continue
  if value.get("WFSerializationType")=="WFTextTokenString":
   state=value["Value"];assert state["string"]=="\ufffc"
   references=state["attachmentsByRange"];assert set(references)=={"{0, 1}"}
   p[key]={"WFSerializationType":"WFTextTokenAttachment","Value":references["{0, 1}"]}
  else:
   assert value["WFSerializationType"]=="WFTextTokenAttachment"
   p[key]={"WFSerializationType":"WFTextTokenString","Value":{"string":"\ufffc","attachmentsByRange":{"{0, 1}":value["Value"]}}}
  return
 raise AssertionError(("native carrier mutation site missing",action,key))
def match_bare_attachment(actions):retag_carrier(actions,"text.match","text")
def replace_bare_attachment(actions):retag_carrier(actions,"text.replace","WFInput")
def split_bare_attachment(actions):retag_carrier(actions,"text.split","text")
def number_token_string(actions):retag_carrier(actions,"number","WFNumberActionNumber")
def combine_token_string(actions):retag_carrier(actions,"text.combine","text")

FAULTS=[
 ("text_match_bare_attachment","list_number",match_bare_attachment),
 ("text_replace_bare_attachment","list_number",replace_bare_attachment),
 ("text_split_bare_attachment","list_number",split_bare_attachment),
 ("number_token_string","list_number",number_token_string),
 ("combine_token_string","list_number",combine_token_string),
 ("drop_list_item","list_number",drop_list),
 ("reorder_list_items","list_number",reorder_list),
 ("omit_nested_empty_array_value","map_list",drop_empty_array_state),
 ("Bool_field_as_Number","map_bool",bool_as_number),
 ("null_becomes_absence","null",null_presence),
 ("native_number_header","list_number",native_header_number),
 ("scalar_namespace","list_number",scalar_namespace),
 ("scope_flip","list_number",scope_flip),
 ("invert_miss","list_number",eager_hit_polarity),
 ("fabricate_Previous","list_number",invented_previous),
 ("duplicate_UUID","list_number",duplicate_uuid),
 ("wrong_result_consumer","list_number",wrong_result),
 ("remove_UTF8_Base64_roundtrip","list_text",remove_text_base64_roundtrip),
 ("remove_split_rejoin","list_number",remove_split_rejoin_guard),
 ("coerce_Number_fragment_to_Text","list_number",number_json_as_text),
]
def main(directory):
 records={};controls=[];results=[]
 for case in sorted({x[1] for x in FAULTS}):
  path=Path(directory)/("TestP15CacheComplexPersistentGraphs_"+case+"_debug.json")
  record=json.loads(path.read_text())
  capture_contract(record);checks=test_case(record,MODE)
  controls.append({"case":case,"graph_sha256":hashlib.sha256(path.read_bytes()).hexdigest(),"scenarios":len(checks)})
  records[case]=record
 for label,case,mutate in FAULTS:
  record=copy.deepcopy(records[case])
  before=json.dumps(record["actions"],sort_keys=True)
  try:
   mutate(record["actions"])
   assert json.dumps(record["actions"],sort_keys=True)!=before
  except Exception as error:
   results.append({"fault":label,"status":"MUTATION_SELECTION_FAILED","error":repr(error)});continue
  try:
   capture_contract(record);test_case(record,MODE)
   results.append({"fault":label,"status":"SURVIVED"})
  except (AssertionError,KeyError,NativeAbort) as error:
   results.append({"fault":label,"status":"REJECTED","reason":repr(error)})
 okay=all(x["status"]=="REJECTED" for x in results)
 print(json.dumps({"status":"PASS" if okay else "FAIL","scope":"Actual emitted graph causal controls; no native execution.","controls":controls,"mutations":results},indent=2,ensure_ascii=False))
 return 0 if okay else 1
if __name__=="__main__":sys.exit(main(sys.argv[1]))
