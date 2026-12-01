"""NEW native Actions artifact acquisition; no Go, retry or external relay."""
from pathlib import Path
import datetime,hashlib,json,os,stat,sys,time,urllib.request,urllib.error,urllib.parse
OUTPUT="cherri-pagination155-selector-continuation-ff4a5d8-20261201"
AUTHORITY_SHA="0c4cc03a185900bd95df5e10fa878acb4ca11ffa4f74b6142821fa28ee24266f"
def require(ok,code):
 if not ok:raise RuntimeError(code)
def sha(b):return hashlib.sha256(b).hexdigest()
def stamp():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def save(path,raw):
 fd=os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW,0o600)
 with os.fdopen(fd,"wb")as s:s.write(raw);s.flush();os.fsync(s.fileno())
 require(path.read_bytes()==raw,"SAVED_ORIGINAL_BYTES")
 return {"path":str(path),"bytes":len(raw),"sha256":sha(raw)}
def jb(v):return(json.dumps(v,sort_keys=True,indent=2)+"\n").encode()
class NoRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,req,fp,code,msg,headers,newurl):return None
def main():
 require(len(sys.argv)==2 and os.getuid()!=0 and os.environ.get("GITHUB_ACTIONS")=="true"and
         os.environ.get("GITHUB_REPOSITORY")=="davidpovarsky/cherri","EXACT_ACTIONS_ARTIFACT_ROUTE")
 q=Path(sys.argv[1]);base=Path(os.environ["RUNNER_TEMP"]).resolve(strict=True)/OUTPUT
 require(q==base/"original-acquisition"and q.parent.resolve(strict=True)==base and not q.exists(),"EXACT_CREATE_ONLY_ACQUISITION")
 raw=Path(__file__).with_name("reuse-authority.original.json").read_bytes()
 require(sha(raw)==AUTHORITY_SHA,"EXACT_REVIEWED_ARTIFACT_BINDING")
 bind=json.loads(raw)
 token=os.environ.pop("GH_TOKEN",None)
 require(type(token)is str and len(token)>0,"EPHEMERAL_ACTIONS_READ_TOKEN")
 q.mkdir(mode=0o700);started=time.monotonic()
 result={"schema":"cherri-native-actions-original-artifact-acquisition/1","status":"FAILED",
         "sourceRunId":bind["runId"],"artifactId":bind["artifactId"],"sourceController":bind["controller"],
         "consumerRunId":int(os.environ["GITHUB_RUN_ID"]),"consumerController":os.environ["GITHUB_SHA"],
         "tokenPersisted":False,"retryCount":0,"GoInvocations":0,"startedAt":stamp(),"requests":[]}
 try:
  api="https://api.github.com/repos/davidpovarsky/cherri/actions/artifacts/"+str(bind["artifactId"])
  headers={"Authorization":"Bearer "+token,"Accept":"application/vnd.github+json","X-GitHub-Api-Version":"2022-11-28","User-Agent":"cherri-original-artifact-custody"}
  opener=urllib.request.build_opener(NoRedirect)
  tick=time.monotonic()
  with opener.open(urllib.request.Request(api,headers=headers),timeout=30)as response:
   require(response.status==200,"PROVIDER_ARTIFACT_METADATA_HTTP200")
   body=response.read(1024*1024+1);require(len(body)<=1024*1024,"BOUNDED_METADATA")
  metadata=json.loads(body);metadata_pin=save(q/"artifact-metadata.original.json",body)
  require(metadata["id"]==bind["artifactId"]and metadata["name"]==bind["artifactName"]and
          metadata["size_in_bytes"]==bind["artifactBytes"]and not metadata["expired"]and
          metadata["digest"]=="sha256:"+bind["artifactSHA256"]and
          metadata["workflow_run"]["id"]==bind["runId"]and
          metadata["workflow_run"]["head_sha"]==bind["controller"],"EXACT_ORIGINAL_ARTIFACT_METADATA")
  result["metadata"]=metadata_pin;result["requests"].append({"role":"artifactMetadata","host":"api.github.com","httpStatus":200,"elapsedSeconds":time.monotonic()-tick})
  tick=time.monotonic();redirect=None
  try:
   with opener.open(urllib.request.Request(api+"/zip",headers=headers),timeout=30)as response:
    require(False,"EXPECTED_NATIVE_ARCHIVE_REDIRECT")
  except urllib.error.HTTPError as error:
   require(error.code in(302,303,307),"NATIVE_ARCHIVE_REDIRECT_STATUS")
   redirect=error.headers.get("Location");redirect_status=error.code;error.close()
  parsed=urllib.parse.urlsplit(redirect or "")
  require(parsed.scheme=="https"and parsed.username is None and parsed.password is None and parsed.port in(None,443)and
          parsed.hostname and any(parsed.hostname.endswith(s)for s in(".blob.core.windows.net",".githubusercontent.com",".actions.githubusercontent.com",".amazonaws.com")),
          "NATIVE_GITHUB_ARCHIVE_HTTPS_DESTINATION")
  result["requests"].append({"role":"archiveLocation","host":"api.github.com","httpStatus":redirect_status,"elapsedSeconds":time.monotonic()-tick})
  token=None;headers=None
  partial=q/"artifact.partial";fd=os.open(partial,os.O_WRONLY|os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW,0o600)
  digest=hashlib.sha256();size=0;tick=time.monotonic()
  # The signed Location is used only in memory, with no Authorization header.
  with os.fdopen(fd,"wb")as out,opener.open(urllib.request.Request(redirect),timeout=30)as response:
   require(response.status==200,"ARCHIVE_PAYLOAD_HTTP200")
   for chunk in iter(lambda:response.read(1024*1024),b""):
    size+=len(chunk);require(size<=bind["artifactBytes"]and time.monotonic()-started<180,"EXACT_COMPRESSED_SIZE_AND_OWNED180_LIMIT")
    digest.update(chunk);out.write(chunk)
   out.flush();os.fsync(out.fileno())
  require(size==bind["artifactBytes"]and digest.hexdigest()==bind["artifactSHA256"],"COMPLETE_ORIGINAL_ZIP_PIN")
  target=q/"artifact.original.zip";require(not target.exists(),"FRESH_ZIP_TARGET");os.rename(partial,target)
  d=os.open(q,os.O_RDONLY|os.O_DIRECTORY);os.fsync(d);os.close(d)
  result["requests"].append({"role":"archivePayload","host":parsed.hostname,"httpStatus":200,"elapsedSeconds":time.monotonic()-tick,"bytes":size,"sha256":digest.hexdigest(),"authorizationForwarded":False})
  result["archive"]={"path":str(target),"bytes":size,"sha256":digest.hexdigest()}
  result["status"]="PASS_EXACT_NATIVE_GITHUB_ORIGINAL_ARTIFACT_ONLY"
 except BaseException as error:
  # Do not serialize a signed URL, HTTP request headers, or token-bearing exceptions.
  result["error"]={"type":type(error).__name__,"stage":len(result["requests"]),
                   "code":str(error)if isinstance(error,RuntimeError)else"ACQUISITION_TRANSPORT_FAILED",
                   "httpStatus":getattr(error,"code",None)}
 finally:
  result.update(elapsedSeconds=time.monotonic()-started,finishedAt=stamp())
  pin=save(q/"result.original.json",jb(result))
  print(json.dumps({"path":pin["path"],"bytes":pin["bytes"],"sha256":pin["sha256"],"status":result["status"]}),flush=True)
 return 0 if result["status"].startswith("PASS_")else 1
if __name__=="__main__":raise SystemExit(main())
