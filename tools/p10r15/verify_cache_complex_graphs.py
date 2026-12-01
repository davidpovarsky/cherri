#!/usr/bin/env python3
"""Execute actual structural-cache graphs under explicit bounded action semantics.

The lifecycle/reference/control oracle is reused unchanged. This extension adds
canonical typed arrays/dictionaries and text/list actions, with adversarial native
category, single-item, Split and JSON-number formatting modes. It is not native
evidence and does not catch native parser/conversion failures into cache misses.
Expected typed values and archival nodes are authored independently below.
"""
from pathlib import Path
import argparse,base64,copy,functools,hashlib,json,math,re,sys
from verify_cache_graphs import Graph,NativeAbort,Date,number,text

NULL={"_cherri_value_cell_v1":"1","kind":"null","has_value":"1"}
NUMBER=r"-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?"
B64=r"(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?"


# Parameter envelopes are checked before semantic execution. Resolving a token
# string and a bare attachment to the same modeled value is not native wire
# qualification. The four scalar consumers below are bound to independently
# captured Apple state samples; Combine keeps its declared whole-list input.
@functools.lru_cache(maxsize=1)
def native_carrier_contract():
 root=Path(__file__).resolve().parents[2]
 paths={name:root/"docs/apple-runtime/macos-27"/name for name in ("parameter-encodings.json","encoding-table.json")}
 encodings=json.loads(paths["parameter-encodings.json"].read_bytes())["actionParameters"]
 states=json.loads(paths["encoding-table.json"].read_bytes())["stateClasses"]
 specs=[
  ("text.match","text","WFTextInputParameter","WFVariableStringParameterState"),
  ("text.replace","WFInput","WFTextInputParameter","WFVariableStringParameterState"),
  ("text.split","text","WFTextInputParameter","WFVariableStringParameterState"),
  ("number","WFNumberActionNumber","WFNumberFieldParameter","WFNumberStringSubstitutableState"),
 ]
 samples={}
 for action,key,field_class,state in specs:
  fields=[p for p in encodings["is.workflow.actions."+action] if p["key"]==key]
  assert len(fields)==1 and fields[0]["class"]==field_class and fields[0]["singleStateClass"]==state,("native parameter binding",action,key,fields)
  samples[(action,key)]=states[state]["variable:ActionOutput"]
 samples[("text.combine","text")]={"WFSerializationType":"WFTextTokenAttachment","Value":{"Type":"ActionOutput"}}
 return samples,{name:hashlib.sha256(path.read_bytes()).hexdigest() for name,path in paths.items()}

def native_carrier_refs(value):
 if isinstance(value,dict):
  return ([value] if value.get("Type")=="ActionOutput" else [])+[
   ref for child in value.values() for ref in native_carrier_refs(child)]
 if isinstance(value,list):return [ref for child in value for ref in native_carrier_refs(child)]
 return []

def validate_native_carriers(actions):
 samples,_=native_carrier_contract();prior={};counts={}
 for index,action in enumerate(actions):
  name=action["WFWorkflowActionIdentifier"].removeprefix("is.workflow.actions.")
  params=action.get("WFWorkflowActionParameters") or {}
  key="WFInput" if name=="text.replace" else "WFNumberActionNumber" if name=="number" else "text"
  sample=samples.get((name,key))
  if sample is not None:
   actual=params[key]
   if name!="number" or isinstance(actual,dict):
    refs=native_carrier_refs(actual)
    assert len(refs)==1,("native carrier reference count",index,name,key,len(refs))
    ref=refs[0];uuid=ref.get("OutputUUID")
    assert uuid in prior and prior[uuid],("native carrier producer",index,name,uuid)
    expected=copy.deepcopy(sample)
    identity={"Type":"ActionOutput","OutputUUID":uuid,"OutputName":prior[uuid]}
    if expected["WFSerializationType"]=="WFTextTokenString":
     expected["Value"]["attachmentsByRange"]["{0, 1}"]=identity
    else:
     assert expected["WFSerializationType"]=="WFTextTokenAttachment"
     expected["Value"]=identity
    assert actual==expected,("native parameter carrier",index,name,key,actual,expected)
    label=name+"."+key;counts[label]=counts.get(label,0)+1
  if params.get("UUID"):
   assert params["UUID"] not in prior,("duplicate producer UUID",index,params["UUID"])
   prior[params["UUID"]]=params.get("CustomOutputName")
 return counts

def json_text(value,compact_numbers=True,pretty=False):
 def normalize(v):
  if type(v) is float and v.is_integer() and compact_numbers:return int(v)
  if isinstance(v,list):return [normalize(x) for x in v]
  if isinstance(v,dict):return {k:normalize(x) for k,x in v.items()}
  return v
 return json.dumps(normalize(value),ensure_ascii=False,allow_nan=False,
                   indent=2 if pretty else None,separators=None if pretty else (",",":"))

class ComplexGraph(Graph):
 def __init__(self,actions,storage=None,clock=(1000,1010),scope="shortcut-A",empty_items=0,
              alias_bool=False,collapse_one=False,drop_split_empty=False,compact_numbers=True,pretty=False):
  super().__init__(actions,storage,clock,scope,empty_items)
  self.alias_bool=alias_bool;self.collapse_one=collapse_one
  self.drop_split_empty=drop_split_empty;self.compact_numbers=compact_numbers;self.pretty=pretty
  self.lookup_keys=[];self.native_conversions=[]
  self.repeat_depth=0
 def native_text(self,value):
  if isinstance(value,(dict,list)):return json_text(value,self.compact_numbers,self.pretty)
  return text(value)
 def sequence(self,value):
  if value is None:return []
  return value if isinstance(value,list) else [value]
 def collapse(self,value):
  if self.collapse_one and isinstance(value,list):
   return None if not value else value[0] if len(value)==1 else value
  return value
 def kind(self,value):
  from verify_cache_graphs import native_kind
  if type(value) is bool and self.alias_bool:return "Number"
  if isinstance(value,list):
   if len(value)==1:return self.kind(value[0])
   return [self.kind(x) for x in value]
  return native_kind(value)
 def rows(self,rows,native_list=False):
  result=[]
  assert isinstance(rows,list),("array rows missing",rows)
  for row in rows:
   assert set(row)=={"WFItemType","WFValue"},("array row keys",row)
   raw=self.resolve(row["WFValue"]);kind=row["WFItemType"]
   if native_list:
    # WFContentArrayParameter's Text-looking row retains an uncoerced object
    # attachment. Static dictionary array rows have actual typed field kinds.
    assert kind==0,("native List row kind",kind)
    if isinstance(raw,list):result.extend(raw)
    elif raw is not None:result.append(raw)
    continue
   if kind==0:raw=text(raw)
   elif kind==1:assert isinstance(raw,dict)
   elif kind==2:assert isinstance(raw,list)
   elif kind==3:raw=number(raw)
   elif kind==4:assert type(raw) is bool
   else:raise AssertionError(("unsupported array field",kind))
   result.append(raw)
  return result
 def resolve(self,value):
  if not isinstance(value,dict):return super().resolve(value)
  serial=value.get("WFSerializationType")
  if serial=="WFArrayParameterState":
   assert set(value)=={"WFSerializationType","Value"},"explicit empty array Value omitted"
   return self.rows(value["Value"])
  if serial=="WFDictionaryFieldValue":
   body=value["Value"];assert set(body)=={"WFDictionaryFieldValueItems"}
   result={}
   for row in body["WFDictionaryFieldValueItems"]:
    key=text(self.resolve(row["WFKey"]));assert key not in result,("duplicate emitted key",key)
    raw=self.resolve(row["WFValue"]);kind=row["WFItemType"]
    if kind==0:raw=text(raw)
    elif kind==1:assert isinstance(raw,dict)
    elif kind==2:assert isinstance(raw,list)
    elif kind==3:raw=number(raw)
    elif kind==4:assert type(raw) is bool
    else:raise AssertionError(("unsupported typed field",kind))
    result[key]=raw
   return result
  return super().resolve(value)
 def comparison(self,p):
  # Native Boolean input may coerce to Number in a numeric predicate. Never
  # use this convenience in the independent typed result comparison.
  if "WFNumberValue" in p:
   left=self.resolve(p["WFInput"]);right=self.resolve(p["WFNumberValue"])
   left=float(left) if type(left) is bool else number(left)
   right=float(right) if type(right) is bool else number(right)
   return {0:left<right,1:left<=right,2:left>right,3:left>=right,4:left==right,5:left!=right}[p["WFCondition"]]
  return super().comparison(p)
 def execute(self,start=0,end=None):
  if end is None:end=len(self.a)
  i=start
  while i<end:
   action=self.a[i];p=action.get("WFWorkflowActionParameters") or {}
   name=action["WFWorkflowActionIdentifier"].removeprefix("is.workflow.actions.")
   if p.get("WFControlFlowMode")==0:
    close=self.ends[i]
    if name in ("repeat.each","repeat.count"):
     self.steps+=1;assert self.steps<=20000
     if name=="repeat.each":values=self.sequence(self.resolve(p["WFInput"]))
     else:
      count=number(self.resolve(p["WFRepeatCount"]))
      assert count==int(count) and 0<=count<=1000
      values=list(range(1,int(count)+1))
     assert len(values)<=1000
     self.repeat_depth+=1
     suffix="" if self.repeat_depth==1 else " "+str(self.repeat_depth)
     keys=(("Repeat Item"+suffix,"Repeat Index"+suffix) if name=="repeat.each"
           else ("Repeat Index"+suffix,))
     old={key:(key in self.variables,self.variables.get(key)) for key in keys}
     try:
      for index,item in enumerate(values,1):
       if name=="repeat.each":self.variables[keys[0]]=item
       self.variables[keys[-1]]=index
       self.execute(i+1,close)
     finally:
      for key,(existed,value) in old.items():
       if existed:self.variables[key]=value
       else:self.variables.pop(key,None)
      self.repeat_depth-=1
     ending=self.a[close].get("WFWorkflowActionParameters") or {}
     if ending.get("UUID"):self.outputs[ending["UUID"]]=self.last
    else:super().execute(i,close+1)
    i=close+1;continue
   handled=True
   if name=="gettext":
    result=self.native_text(self.resolve(p["WFTextActionText"]))
    if result=="P15_CACHE_BODY_ONCE":self.effects+=1
   elif name=="getitemtype":result=self.kind(self.resolve(p["WFInput"]))
   elif name=="count":
    value=self.resolve(p["Input"])
    if p.get("WFCountType","Items")=="Characters":result=len(text(value))
    else:
     assert p.get("WFCountType","Items")=="Items"
     result=0 if value is None else len(value) if isinstance(value,list) else self.empty_items if value=="" else 1
   elif name=="list":result=self.collapse(self.rows(p["WFItems"],native_list=True))
   elif name=="text.split":
    assert p["WFTextSeparator"]=="Custom"
    subject=text(self.resolve(p["text"]));separator=text(self.resolve(p["WFTextCustomSeparator"]))
    assert separator in ("|",";",".")
    result=subject.split(separator)
    if self.drop_split_empty:result=[x for x in result if x!=""]
    result=self.collapse(result)
   elif name=="text.combine":
    assert p["WFTextSeparator"]=="Custom"
    separator=text(self.resolve(p["WFTextCustomSeparator"]))
    assert separator in ("|",";",".")
    result=separator.join(text(x) for x in self.sequence(self.resolve(p["text"])))
   elif name=="text.match":
    assert p["WFMatchTextCaseSensitive"] is True
    pattern=text(self.resolve(p["WFMatchTextPattern"]));subject=text(self.resolve(p["text"]))
    result=self.collapse([m.group(0) for m in re.finditer(pattern,subject)])
   elif name=="getitemfromlist":
    assert p["WFItemSpecifier"]=="Item At Index"
    values=self.sequence(self.resolve(p["WFInput"]));index=number(self.resolve(p["WFItemIndex"]))
    if index!=int(index) or not 1<=index<=len(values):raise NativeAbort("native index outside content")
    result=values[int(index)-1]
   elif name=="getvalueforkey":
    value=self.resolve(p["WFInput"]);assert isinstance(value,dict),("lookup non-dictionary",type(value))
    if p["WFGetDictionaryValueType"]=="All Keys":result=self.collapse(list(value))
    else:
     assert p["WFGetDictionaryValueType"]=="Value"
     key=text(self.resolve(p["WFDictionaryKey"]));self.lookup_keys.append(key)
     # Deliberately model the committed native dotted-path semantics.
     result=value
     for part in key.split("."):
      result=result.get(part,None) if isinstance(result,dict) else None
     result=self.collapse(result)
   elif name=="number":
    value=self.resolve(p["WFNumberActionNumber"]);self.native_conversions.append(value)
    result=number(value)
   else:handled=False
   if handled:
    self.steps+=1;assert self.steps<=20000,"unbounded structural model"
    self.last=result
    if p.get("UUID"):self.outputs[p["UUID"]]=result
   else:super().execute(i,i+1)
   if name=="output":return self.last
   i+=1
  return self.last

# Authored semantic values, not values recovered from the production AST/codec.
EXPECTED={
 "list_text":("list<text>",["","שלום 🍒",'quote " braces {} \\ \ufffc']),
 "list_number":("list<number>",[0,-2.5,7]),
 "list_bool":("list<bool>",[False,True,False]),
 "empty_list":("list<number>",[]),
 "map_text":("map<text>",{"שלום":"","brace{}":'quote " \\ \ufffc',"space key":"two\nlines"}),
 "map_number":("map<number>",{"zero":0,"fraction":-2.5}),
 "map_bool":("map<bool>",{"false":False,"true":True}),
 "empty_map":("map<number>",{}),
 "map_map":("map<map<number>>",{"empty":{},"values":{"zero":0,"fraction":-2.5}}),
 "map_list":("map<list<bool>>",{"empty":[],"values":[False,True,False]}),
 "list_map_list":("list<map<list<number>>>",[{"empty":[]},{"values":[0,-2.5,7]}]),
 "list_one_number":("list<number>",[0]),
 "list_one_text":("list<text>",[""]),
 "list_one_bool":("list<bool>",[False]),
 "list_one_map":("list<map<number>>",[{}]),
 "map_path_key":("map<number>",{"a.b":7}),
 "map_empty_key":("map<number>",{"":7}),
 "map_cell_keys":("map<text>",{"_cherri_value_cell_v1":"1","kind":"null","has_value":"1"}),
 "null":("null",NULL),
}
def child(kind):return kind[kind.index("<")+1:-1]
def typed_equal(kind,actual,expected,native_bool=False):
 if kind.startswith("list<"):
  values=[] if actual is None else actual if isinstance(actual,list) else [actual]
  assert len(values)==len(expected),("list count",kind,values,expected)
  for a,e in zip(values,expected):typed_equal(child(kind),a,e,native_bool)
 elif kind.startswith("map<"):
  assert type(actual) is dict and set(actual)==set(expected),("map exact keys",actual,expected)
  for key in expected:typed_equal(child(kind),actual[key],expected[key],native_bool)
 elif kind=="text":assert type(actual) is str and actual==expected,("Text",actual,expected)
 elif kind=="number":assert type(actual) in (int,float) and math.isfinite(actual) and actual==expected,("Number",actual,expected)
 elif kind=="bool":
  if native_bool:assert type(actual) is bool,("reconstructed JSON Boolean",actual)
  assert type(expected) is bool
  assert type(actual) is bool and actual is expected or type(actual) in (int,float) and actual==int(expected),("source Bool",actual,expected)
 elif kind=="null":
  assert type(actual) is dict and set(actual)==set(NULL)
  for key,value in NULL.items():assert type(actual[key]) is str and actual[key]==value
 else:raise AssertionError(kind)
def b64(value):return base64.b64encode(value.encode("utf-8")).decode("ascii")
def deb64(value,prefix):
 assert type(value) is str and value and re.fullmatch(B64,value)
 raw=base64.b64decode(value,validate=True);decoded=raw.decode("utf-8")
 assert b64(decoded)==value and decoded.startswith(prefix)
 return decoded[len(prefix):]
def authored_node(kind,value,compact=True):
 if kind.startswith("list<"):
  records=[b64(authored_node(child(kind),x,compact)) for x in value]
  return "c2|"+kind+"|"+str(len(value))+"|c:"+";".join(records)
 if kind.startswith("map<"):
  records=[b64("k:"+key)+"."+b64(authored_node(child(kind),x,compact)) for key,x in value.items()]
  return "c2|"+kind+"|"+str(len(value))+"|c:"+";".join(records)
 if kind=="text":payload="s:"+b64("t:"+value)
 elif kind=="number":payload="n:"+json_text(float(value),compact)
 elif kind=="bool":payload="b:"+str(int(value))
 elif kind=="null":payload="null"
 else:raise AssertionError(kind)
 return "c2|"+kind+"|1|"+payload
def inspect_node(kind,node):
 assert type(node) is str
 fields=node.split("|");assert len(fields)==4,("four fields",fields)
 version,tag,count,payload=fields
 assert version=="c2" and tag==kind and re.fullmatch(r"0|[1-9][0-9]*",count),("node metadata",fields[:3])
 n=int(count)
 if kind.startswith(("list<","map<")):
  assert payload.startswith("c:")
  records=payload[2:].split(";") if n else []
  assert (n>0 or payload=="c:") and len(records)==n and all(records)
  if kind.startswith("list<"):
   return [inspect_node(child(kind),"c2|"+deb64(record,"c2|")) for record in records]
  result={}
  for record in records:
   pair=record.split(".");assert len(pair)==2
   key=deb64(pair[0],"k:");assert key and "." not in key and key not in result
   result[key]=inspect_node(child(kind),"c2|"+deb64(pair[1],"c2|"))
  return result
 assert n==1
 if kind=="text":assert payload.startswith("s:");return deb64(payload[2:],"t:")
 if kind=="number":
  assert payload.startswith("n:") and re.fullmatch(NUMBER,payload[2:])
  return number(payload[2:])
 if kind=="bool":assert payload in ("b:0","b:1");return payload=="b:1"
 if kind=="null":assert payload=="null";return copy.deepcopy(NULL)
 raise AssertionError(kind)
def namespace(kind,global_value=False):
 return "cherri.cache.v2."+("global" if global_value else "local")+"."+hashlib.sha256(kind.encode()).hexdigest()+"."+hashlib.sha256(b"P15_COMPLEX_KEY").hexdigest()
def authored_envelope(kind,value,global_value=False,compact=True,created=1010,ttl=300):
 numeric=lambda x:json_text(float(x),compact)
 return {"version":"2","typeTag":kind,"created":numeric(created),"expires":numeric(created+ttl),"ttl":numeric(ttl),"namespace":namespace(kind,global_value),"value":authored_node(kind,value,compact)}

def cached_value(graph):
 values=[v for k,v in graph.variables.items() if k.endswith("_result") and k.startswith("__cherri_cache_")]
 assert len(values)==1,("one cache result",len(values))
 return values[0]
def test_case(record,mode):
 test=record["test"];global_value=test=="TestP15CacheComplexGlobalNamespace"
 name="map_number" if global_value else test.split("/")[1]
 kind,value=EXPECTED[name];actions=record["actions"]
 validate_native_carriers(actions)
 assert not record.get("error"),record.get("error")
 bypass=test.startswith("TestP15CacheComplexZeroTTLGraphs")
 unsafe=name in ("map_path_key","map_empty_key")
 key=namespace(kind,global_value);slot=("global" if global_value else "shortcut-A",key)
 results=[]
 def run(label,archive,now=1100,miss=False,scope="shortcut-A",abort=False,expect_write=None,expected=None):
  storage={} if archive is None else {slot:archive if isinstance(archive,str) else json_text(archive)}
  graph=ComplexGraph(actions,storage=storage,clock=(now,now+10),scope=scope,**mode)
  failed=False
  try:graph.execute()
  except NativeAbort:failed=True
  assert failed==abort,(test,label,"abort",failed,abort)
  if not abort:
   actual=cached_value(graph) if not bypass else graph.last
   if bypass and kind=="null":
    forwarded=[(a.get("WFWorkflowActionParameters") or {}).get("UUID") for a in graph.a if a["WFWorkflowActionIdentifier"]=="is.workflow.actions.getvariable" and (a.get("WFWorkflowActionParameters") or {}).get("CustomOutputName")=="cached"]
    assert len(forwarded)==1
    typed_equal("null",graph.outputs[forwarded[0]],NULL)
    assert graph.last==1
   else:typed_equal(kind,actual,value if expected is None else expected,native_bool=not miss and not bypass)
   if kind=="null":assert graph.last==1,"private null downstream List lost one item"
   expected_write=(0 if unsafe or bypass or not miss else 1) if expect_write is None else expect_write
   assert (graph.effects,graph.reads,graph.writes)==(int(miss or bypass),0 if bypass else 1,expected_write),(test,label,"lifecycle",graph.effects,graph.reads,graph.writes)
   if unsafe:assert not any(k in value for k in graph.lookup_keys),"unsafe key was looked up"
  results.append({"scenario":label,"body":graph.effects,"reads":graph.reads,"writes":graph.writes,"native_abort_modeled":failed})
  return graph
 if bypass:run("ttl0",None,miss=True);return results
 first=run("miss",None,miss=True)
 if unsafe:return results
 saved=first.storage[slot];envelope=json.loads(saved)
 assert set(envelope)=={"version","typeTag","created","expires","ttl","namespace","value"}
 assert all(type(x) is str for x in envelope.values()),"v2 envelope numeric field leaked native category"
 assert envelope["version"]=="2" and envelope["typeTag"]==kind and envelope["namespace"]==key
 for field,expected in [("created",1110),("expires",1410),("ttl",300)]:
  assert envelope[field]==json_text(float(expected),mode.get("compact_numbers",True)),("post-body clock/policy",field,envelope[field])
 typed_equal(kind,inspect_node(kind,envelope["value"]),value,native_bool=True)
 run("actual_miss_archive_hit",saved,now=1111)
 independent=authored_envelope(kind,value,global_value,mode.get("compact_numbers",True))
 run("independent_archive_hit",independent)
 if kind=="list<text>":
  alternate=[" \tשלום \r\n ",'"_cherri_cache_value":{}\\\ufffc',""]
  run("independent_whitespace_and_escapes",authored_envelope(kind,alternate,global_value,mode.get("compact_numbers",True)),expected=alternate)
 if kind=="map<text>":
  alternate={'"quoted"':" \tvalue\r\n ",r"slash\key":"\ufffc","עברית\u200f":'{"braces":"literal"}'}
  run("independent_exact_unicode_keys",authored_envelope(kind,alternate,global_value,mode.get("compact_numbers",True)),expected=alternate)
 run("exact_expiry",independent,now=1310,miss=True)
 run("clock_rollback",independent,now=1009,miss=True)
 run("other_scope",independent,scope="shortcut-B",miss=not global_value)
 for field,bad in [
  ("version","1"),("version",2),("typeTag","list<bool>" if kind!="list<bool>" else "list<number>"),
  ("namespace","foreign"),("ttl","301"),("created",True),("expires",False),("ttl",True),
  ("created",""),("created","true"),("created","01"),("created","NaN"),
 ]:
  altered=copy.deepcopy(independent);altered[field]=bad
  run("invalid_header_"+field+"_"+repr(bad),altered,miss=True)
 altered=copy.deepcopy(independent);altered["extra"]="field";run("extra_envelope_key",altered,miss=True)
 altered=copy.deepcopy(independent);del altered["value"];run("missing_envelope_key",altered,miss=True)
 for label,node in corrupt_nodes(kind,independent["value"]):
  altered=copy.deepcopy(independent);altered["value"]=node
  run(label,altered,miss=True)
 run("malformed_outer_json","{",abort=True)
 altered=copy.deepcopy(independent);altered["created"]="1e9999";run("native_numeric_range",altered,abort=True)
 return results

def rewrite_first_leaf(kind,node,fn):
 fields=node.split("|")
 if kind.startswith(("list<","map<")):
  if fields[2]=="0":return None
  records=fields[3][2:].split(";")
  for index,record in enumerate(records):
   pair=record.split(".") if kind.startswith("map<") else [record]
   original=base64.b64decode(pair[-1]).decode()
   replacement=rewrite_first_leaf(child(kind),original,fn)
   if replacement is not None:
    pair[-1]=b64(replacement);records[index]=".".join(pair)
    fields[3]="c:"+";".join(records);return "|".join(fields)
  return None
 return fn(kind,fields)

def leaf_corruptions(kind,node):
 variants=[
  ("number_boolean_token","number","n:true"),
  ("number_string_token","number",'n:"0"'),
  ("number_null_token","number","n:null"),
  ("number_empty_token","number","n:"),
  ("number_leading_zero","number","n:00"),
  ("bool_word","bool","b:false"),
  ("bool_two","bool","b:2"),
  ("text_invalid_utf8","text","s:"+base64.b64encode(b"t:\xff").decode()),
  ("text_noncanonical_pad_bits","text","s:dDp="),
  ("text_wrong_prefix","text","s:"+b64("k:wrong")),
 ]
 for label,leaf,payload in variants:
  def replace(actual,fields):
   if actual!=leaf:return None
   fields=fields[:];fields[3]=payload;return "|".join(fields)
  replaced=rewrite_first_leaf(kind,node,replace)
  if replaced is not None:yield label,replaced

def corrupt_nodes(kind,node):
 yield from leaf_corruptions(kind,node)
 fields=node.split("|")
 for label,index,value in [("node_version",0,"c1"),("node_kind",1,"bool"),("empty_count",2,""),("bool_count",2,"true"),("negative_count",2,"-1"),("fraction_count",2,"1.0")]:
  if index==1 and value==kind:value="number"
  changed=fields[:];changed[index]=value;yield label,"|".join(changed)
 yield "extra_pipe",node.replace("|","||",1)
 yield "trailing_pipe",node+"|"
 if kind.startswith(("list<","map<")) and fields[2]!="0":
  body=fields[3][2:];records=body.split(";")
  yield "leading_record_separator","|".join(fields[:3]+["c:;"+body])
  yield "trailing_record_separator","|".join(fields[:3]+["c:"+body+";"])
  if len(records)>1:
   yield "empty_middle_record","|".join(fields[:3]+["c:"+";;".join(records)])
  altered=fields[:];altered[2]=str(int(fields[2])+1);yield "wrong_cardinality","|".join(altered)
  record=records[0];pair=record.split(".") if kind.startswith("map<") else [record]
  encoded=pair[-1];decoded=base64.b64decode(encoded).decode()
  wrong=decoded.split("|");wrong[1]="wrong"
  pair[-1]=b64("|".join(wrong));changed=records[:];changed[0]=".".join(pair)
  yield "nested_wrong_kind","|".join(fields[:3]+["c:"+";".join(changed)])
  pair[-1]="!!!!";changed[0]=".".join(pair)
  yield "nested_invalid_base64","|".join(fields[:3]+["c:"+";".join(changed)])
  if kind.startswith("map<"):
   pair=record.split(".");changed=records[:];changed[0]="..".join(pair)
   yield "empty_pair_component","|".join(fields[:3]+["c:"+";".join(changed)])
   pair[0]=b64("k:a.b");changed[0]=".".join(pair)
   yield "stored_path_key","|".join(fields[:3]+["c:"+";".join(changed)])
   changed=records+[records[0]];head=fields[:];head[2]=str(len(changed));head[3]="c:"+";".join(changed)
   yield "duplicate_map_key","|".join(head)
 elif kind.startswith(("list<","map<")):
  changed=fields[:];changed[3]="c:;";yield "empty_collection_payload","|".join(changed)
 elif kind=="null":
  changed=fields[:];changed[3]="none";yield "null_is_not_absence","|".join(changed)

def capture_case(record,mode):
 assert not record.get("error"),record.get("error")
 validate_native_carriers(record["actions"])
 zero="/ttl=0/" in record["test"]
 scenarios=[("ttl0",(1000,),3,2,0)] if zero else [
  ("second_hit",(1000,1010,1020),2,1,1),
  ("second_exact_expiry",(1000,1010,1310,1320),3,2,2),
  ("second_rollback",(1000,1010,1009,1019),3,2,2)]
 results=[]
 for label,clock,counter,bodies,writes in scenarios:
  graph=ComplexGraph(record["actions"],clock=clock,**mode);graph.execute()
  assert type(graph.last) in (int,float) and graph.last==counter,(label,"captured writes/shadowing",graph.last)
  assert (graph.effects,graph.reads,graph.writes)==(bodies,0 if zero else 2,writes),(label,"lifecycle",graph.effects,graph.reads,graph.writes)
  if not zero:
   archive=json.loads(next(iter(graph.storage.values())))
   typed_equal("map<list<bool>>",inspect_node("map<list<bool>>",archive["value"]),{"empty":[],"values":[False,True]},native_bool=True)
  results.append({"scenario":label,"body":graph.effects,"reads":graph.reads,"writes":graph.writes})
 return results

def main():
 parser=argparse.ArgumentParser();parser.add_argument("directory");parser.add_argument("--mode",choices=["all","compact","decimal"],default="all")
 args=parser.parse_args()
 modes=[
  {"empty_items":0,"alias_bool":False,"collapse_one":False,"drop_split_empty":False,"compact_numbers":True,"pretty":False},
  {"empty_items":1,"alias_bool":True,"collapse_one":True,"drop_split_empty":True,"compact_numbers":True,"pretty":True},
  {"empty_items":1,"alias_bool":True,"collapse_one":True,"drop_split_empty":True,"compact_numbers":False,"pretty":False},
 ]
 if args.mode=="compact":modes=modes[:2]
 if args.mode=="decimal":modes=modes[2:]
 checked=[];failures=[]
 for path in sorted(Path(args.directory).glob("*.json")):
  record=json.loads(path.read_text())
  if not record.get("test","").startswith(("TestP15CacheComplexPersistentGraphs/","TestP15CacheComplexZeroTTLGraphs/","TestP15CacheComplexGlobalNamespace","TestP15CacheComplexCapturedWrites/")):continue
  for mode in modes:
   try:
    cases=capture_case(record,mode) if record["test"].startswith("TestP15CacheComplexCapturedWrites/") else test_case(record,mode)
    checked.append({"test":record["test"],"graph_sha256":hashlib.sha256(path.read_bytes()).hexdigest(),"mode":mode,"cases":cases})
   except (AssertionError,NativeAbort,KeyError,ValueError,TypeError) as error:
    failures.append({"test":record["test"],"mode":mode,"error":repr(error)})
 result={"status":"PASS" if not failures and checked else "FAIL","scope":"Independent actual emitted graph model; native parser/conversion aborts are retained; no native acceptance.","graphs":len({x["test"] for x in checked+failures}),"model_runs":len(checked),"scenarios":sum(len(x["cases"]) for x in checked),"native_carrier_metadata_sha256":native_carrier_contract()[1],"modes":modes,"checks":checked,"failures":failures}
 print(json.dumps(result,ensure_ascii=False,indent=2))
 return 0 if result["status"]=="PASS" else 1
if __name__=="__main__":sys.exit(main())
