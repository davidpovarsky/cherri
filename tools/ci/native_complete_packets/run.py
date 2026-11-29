"""139 complete named packets from seven authentic current canonical exports.
Original Go execution and independent native acceptance remain separate.
"""
from pathlib import Path
import base64
import hashlib
import importlib.util
import json
import os
import platform
import re
import secrets
import shutil
import stat
import sys
import traceback
import zlib

sys.dont_write_bytecode = True
SOURCE = "ab430222f5f66e43c51faa4b2a3a16da630e56ed"
TREE = "553f53414941a873701cb37671d9ea4d262a3e2e"
PARENT = "e099477cfa3911c73aa30f5e1a78337c47196390"
BRANCH = "probe/cherri-p10r15-native-packet139-ab43022-20261129"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
PREFIX = "tools/ci/native_complete_packets/"
DEPENDENCY_SHA = "4495f48bb760d136d982565476490b9d8616f1db85ced10368046d73bdd91460"
CANONICAL_BINDING_SHA = "9cad5f3052e2f2db4707fd78b1078b976a06c6dab445ea3094009c399b34c087"
CONTROLLER_FILES = json.loads("[\".github/workflows/p10r15-native-packet-139.yml\",\"tools/ci/native_complete_packets/run.py\",\"tools/ci/native_complete_packets/owned_source_process.py\",\"tools/ci/native_complete_packets/module_prerequisite.py\",\"tools/ci/native_complete_packets/dependency-binding.original.json\",\"tools/ci/native_complete_packets/canonical-input-binding.original.json\",\"tools/ci/native_complete_packets/canonical-originals/handoff.original.json\",\"tools/ci/native_complete_packets/canonical-originals/flow.go.jsonl.gz\",\"tools/ci/native_complete_packets/canonical-originals/flow.intake.original.json\",\"tools/ci/native_complete_packets/canonical-originals/loops.go.jsonl.gz\",\"tools/ci/native_complete_packets/canonical-originals/loops.intake.original.json\",\"tools/ci/native_complete_packets/canonical-originals/numeric.go.jsonl.gz\",\"tools/ci/native_complete_packets/canonical-originals/numeric.intake.original.json\",\"tools/ci/native_complete_packets/canonical-originals/typed.go.jsonl.gz\",\"tools/ci/native_complete_packets/canonical-originals/typed.intake.original.json\",\"tools/ci/native_complete_packets/canonical-originals/rp12.go.jsonl.gz\",\"tools/ci/native_complete_packets/canonical-originals/rp12.intake.original.json\",\"tools/ci/native_complete_packets/canonical-originals/signing.go.jsonl.gz\",\"tools/ci/native_complete_packets/canonical-originals/signing.intake.original.json\",\"tools/ci/native_complete_packets/canonical-originals/supplement.go.jsonl.gz\",\"tools/ci/native_complete_packets/canonical-originals/supplement.intake.original.json\"]")
PACKAGE = "github.com/electrikmilk/cherri"
EXPORT_PARENT = "TestP15NativeCompleteRuntimePackets"
EXPORT_COMMAND = tuple(json.loads("[\"go\",\"test\",\"-json\",\"-count=1\",\"-timeout=3m\",\"-run\",\"^(TestP15NativeCompleteRuntimePackets|TestP15NativeCompletePacketGraphGuards|TestP15NativeCompletePacketInputGuards|TestP15NativeCompletePacketSelfDescriptorGuards)$\",\".\"]"))
EXPORTER_PATH = "p15_native_complete_packet_test.go"
EXPORTER_SHA = "b560e3ce1b7b4ebb57b4ca0d14c94d62550dfe3df14d6c649233d8f02bc89a3a"
SOURCE_RECEIPT_SHA = "5e419f0a93f4e3f9d8d20872ea5f8dff478770b4fee6be08c6eb43ac73fc03be"
CANONICAL_CONTROLLER = "e634b723fb2bef2d92ce3313d100ae68a22d6ef3"
CANONICAL_RUN = 46309068604
CANONICAL_HANDOFF_SHA = "a3c49346e308c6f15f0531c39290bd211cddc90c1b52c35e0cf6e7c4c3b51071"
CANONICAL_GROUPS = tuple(json.loads("[\"flow\",\"loops\",\"numeric\",\"typed\",\"rp12\",\"signing\",\"supplement\"]"))
CANONICAL_INPUT_SCOPES = json.loads("[{\"group\":\"flow\",\"stream\":{\"bytes\":1580466,\"sha256\":\"f3b83d61a975b6bc539e000bda5171352de54c54c5fcbee7e37e845ee5f0dd10\"},\"intake\":{\"path\":\"canonical-originals/flow.intake.original.json\",\"bytes\":12383,\"sha256\":\"a3f2856c39118eaa50118dfc1de6787f729459915ceb679c8c4e44bcc8039cc5\"},\"acquisition\":{\"artifactId\":15329440878,\"artifactName\":\"cherri-native-canonical-flow-ab43022-46309068604-1\",\"attempt\":1,\"controllerCommitSha\":\"e634b723fb2bef2d92ce3313d100ae68a22d6ef3\",\"jobId\":141491067447,\"jobName\":\"canonical-flow\",\"repository\":\"davidpovarsky/cherri\",\"runId\":46309068604,\"workflowId\":434965859,\"workflowPath\":\".github/workflows/p10r15-native-canonical-122.yml\"}},{\"group\":\"loops\",\"stream\":{\"bytes\":228057,\"sha256\":\"939c7c48dd6c1e31ce63534cad195e9a77a7f34f5d4b14f25ac1a165de2df8a5\"},\"intake\":{\"path\":\"canonical-originals/loops.intake.original.json\",\"bytes\":11893,\"sha256\":\"0b6316ae005bba690543e43e42e9991d02c066dc40bd94d04d70d2869300ef54\"},\"acquisition\":{\"artifactId\":15328274394,\"artifactName\":\"cherri-native-canonical-loops-ab43022-46309068604-1\",\"attempt\":1,\"controllerCommitSha\":\"e634b723fb2bef2d92ce3313d100ae68a22d6ef3\",\"jobId\":141491067329,\"jobName\":\"canonical-loops\",\"repository\":\"davidpovarsky/cherri\",\"runId\":46309068604,\"workflowId\":434965859,\"workflowPath\":\".github/workflows/p10r15-native-canonical-122.yml\"}},{\"group\":\"numeric\",\"stream\":{\"bytes\":3174584,\"sha256\":\"1ef6091d31638977b644cc4cef822c62126efeae73ae7dab7c565bf6cd40d7ca\"},\"intake\":{\"path\":\"canonical-originals/numeric.intake.original.json\",\"bytes\":13555,\"sha256\":\"4044ab88cb579f3350cef5b8e26aadf75bd6f1232cb1893fea539d8d520dbfd0\"},\"acquisition\":{\"artifactId\":15329296561,\"artifactName\":\"cherri-native-canonical-numeric-ab43022-46309068604-1\",\"attempt\":1,\"controllerCommitSha\":\"e634b723fb2bef2d92ce3313d100ae68a22d6ef3\",\"jobId\":141491067042,\"jobName\":\"canonical-numeric\",\"repository\":\"davidpovarsky/cherri\",\"runId\":46309068604,\"workflowId\":434965859,\"workflowPath\":\".github/workflows/p10r15-native-canonical-122.yml\"}},{\"group\":\"typed\",\"stream\":{\"bytes\":4162639,\"sha256\":\"f97b54c8f7c5dc8e5b82ced0434f8f217394cae1957b823c627345dd1fb5f08e\"},\"intake\":{\"path\":\"canonical-originals/typed.intake.original.json\",\"bytes\":12014,\"sha256\":\"c9770022de6c1c946d4d225bf4f9deb0a2a3037ffe9c75697db266fe66a37dd1\"},\"acquisition\":{\"artifactId\":15329052266,\"artifactName\":\"cherri-native-canonical-typed-ab43022-46309068604-1\",\"attempt\":1,\"controllerCommitSha\":\"e634b723fb2bef2d92ce3313d100ae68a22d6ef3\",\"jobId\":141491067291,\"jobName\":\"canonical-typed\",\"repository\":\"davidpovarsky/cherri\",\"runId\":46309068604,\"workflowId\":434965859,\"workflowPath\":\".github/workflows/p10r15-native-canonical-122.yml\"}},{\"group\":\"rp12\",\"stream\":{\"bytes\":2695432,\"sha256\":\"d7b6a0b2ba01cf1c0853ad6d8826f930d9f9ae5d6d0252d4ef885e8fe1f12575\"},\"intake\":{\"path\":\"canonical-originals/rp12.intake.original.json\",\"bytes\":11373,\"sha256\":\"a2cf5e9af5a3a8ac6b7e3bfeed5291c47b8cdbd0d5038bb9d9fc1ff37995d0a4\"},\"acquisition\":{\"artifactId\":15328883216,\"artifactName\":\"cherri-native-canonical-rp12-ab43022-46309068604-1\",\"attempt\":1,\"controllerCommitSha\":\"e634b723fb2bef2d92ce3313d100ae68a22d6ef3\",\"jobId\":141491067303,\"jobName\":\"canonical-rp12\",\"repository\":\"davidpovarsky/cherri\",\"runId\":46309068604,\"workflowId\":434965859,\"workflowPath\":\".github/workflows/p10r15-native-canonical-122.yml\"}},{\"group\":\"signing\",\"stream\":{\"bytes\":62689,\"sha256\":\"a8828f53ae5415d61aee14fad31cb4d91ce792eda523f9e4ea6581f4d3a7b2db\"},\"intake\":{\"path\":\"canonical-originals/signing.intake.original.json\",\"bytes\":11839,\"sha256\":\"6432b0e8616a086e79f0171d64f1fae5f586940f90945475466cab838e773b5f\"},\"acquisition\":{\"artifactId\":15329207084,\"artifactName\":\"cherri-native-canonical-signing-ab43022-46309068604-1\",\"attempt\":1,\"controllerCommitSha\":\"e634b723fb2bef2d92ce3313d100ae68a22d6ef3\",\"jobId\":141491067265,\"jobName\":\"canonical-signing\",\"repository\":\"davidpovarsky/cherri\",\"runId\":46309068604,\"workflowId\":434965859,\"workflowPath\":\".github/workflows/p10r15-native-canonical-122.yml\"}},{\"group\":\"supplement\",\"stream\":{\"bytes\":2548977,\"sha256\":\"4c16e15719723a3ff9f30d9feb18d5bfc038f6048ae477b3f6686a9c6d2fbce2\"},\"intake\":{\"path\":\"canonical-originals/supplement.intake.original.json\",\"bytes\":14702,\"sha256\":\"d4127cd38c951ea3ff803caeeeed8f8de17873d77ace175e997c8d19fc549ab5\"},\"acquisition\":{\"artifactId\":15329655086,\"artifactName\":\"cherri-native-canonical-supplement-ab43022-46309068604-1\",\"attempt\":1,\"controllerCommitSha\":\"e634b723fb2bef2d92ce3313d100ae68a22d6ef3\",\"jobId\":141491067309,\"jobName\":\"canonical-supplement\",\"repository\":\"davidpovarsky/cherri\",\"runId\":46309068604,\"workflowId\":434965859,\"workflowPath\":\".github/workflows/p10r15-native-canonical-122.yml\"}}]")
SOURCE_MODULE_PINS = json.loads("{\"tools/shortcuts-simulator-qa/native_complete_supplement_fixtures.py\":\"e5ee0d85e5554c1a8f7aab666c7d072ec633da3e8dbe99a6f30efef1fee86a88\",\"tools/shortcuts-simulator-qa/native_explicit_signing_fixtures.py\":\"c0ff835e602934bfb0e806fa5024597177262b69cb135365add1240dbe2855d8\",\"tools/shortcuts-simulator-qa/native_flow_contract_fixtures.py\":\"f0933d47e9b35d87408fda557e7f000e5d47957fe5c711c64e7a6a96139b2ea9\",\"tools/shortcuts-simulator-qa/native_go_fixture_stream.py\":\"71b843d5272ff0bed52b2ad89674959c55e041d7b2c6b0e1ad72fe65071e02d2\",\"tools/shortcuts-simulator-qa/native_loop_contract_fixtures.py\":\"c0bb2d54a81eb527bce3ad166e6ebca284cbbd65151986a78fa7e4ef6772d455\",\"tools/shortcuts-simulator-qa/native_numeric_contract_fixtures.py\":\"1c4317df2b6935d924757915fa59462e193bbae776f674993fdb58b8a8828667\",\"tools/shortcuts-simulator-qa/native_rp12_original_fixtures.py\":\"cfd83698587a72caa571cd8d1eabd7428222c6f87230221cc1884ae977f70e93\",\"tools/shortcuts-simulator-qa/native_typed_default_fixtures.py\":\"07f9238bd115cf88ae991492aaaa1aa7c6d03209d66152a247e123287228ac0a\",\"tools/shortcuts-simulator-qa/native_complete_cohorts.py\":\"59d00b0f050a0dec2d5e5ebb4d830baa990d79f205644d3c5a661c2c060af686\",\"tools/shortcuts-simulator-qa/native_complete_cohort_observation.py\":\"bce4aa679fc9dedd0741df43598941dee04e1f604230487049d330139d563f5d\"}")


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def validate_go(raw, packages, required):
    events = [json.loads(line) for line in raw.decode("utf-8").splitlines() if line.strip()]
    require(events and all(type(e) is dict for e in events), "ORIGINAL_GO_EVENTS")
    require(not any(e.get("Action") in ("fail", "skip") for e in events), "FAILED_OR_SKIPPED_GO_EVENT")
    passed_packages = [e["Package"] for e in events if e.get("Action") == "pass" and not e.get("Test")]
    require(sorted(passed_packages) == sorted(packages), "EXACT_COMPLETE_PACKAGE_TERMINALS")
    passed = [(e["Package"], e["Test"]) for e in events if e.get("Action") == "pass" and e.get("Test")]
    require(len(passed) == len(set(passed)), "DUPLICATE_NAMED_TERMINAL")
    for package, name in required:
        require(passed.count((package, name)) == 1, "MISSING_REQUIRED_PARENT:"+name)
    return {"packages": passed_packages, "namedPasses": len(passed), "requiredParents": required,
            "failed": 0, "skipped": 0, "originalStreamSHA256": sha(raw)}


def load_canonical_inputs(controller, source, before, output, owned, dependency, budget, monitor):
    """Replay exact already-qualified streams; this does not execute their Go tests."""
    binding_path = controller/(PREFIX+"canonical-input-binding.original.json")
    binding_raw = binding_path.read_bytes()
    require(sha(binding_raw)==CANONICAL_BINDING_SHA, "EXACT_CANONICAL_INPUT_BINDING")
    binding = dependency.strict_json(binding_raw)
    require(type(binding) is dict and set(binding)=={"schema","source","tree","sourceReceiptSHA256",
            "canonicalController","canonicalRunId","handoff","families"} and
            binding["schema"]=="cherri-native-packet-canonical-input-binding/1" and
            binding["source"]==SOURCE and binding["tree"]==TREE and
            binding["sourceReceiptSHA256"]==SOURCE_RECEIPT_SHA and
            binding["canonicalController"]==CANONICAL_CONTROLLER and
            binding["canonicalRunId"]==CANONICAL_RUN, "CLOSED_CANONICAL_INPUT_CONTEXT")
    handoff_pin=binding["handoff"]
    require(type(handoff_pin) is dict and set(handoff_pin)=={"path","bytes","sha256"} and
            handoff_pin["path"]=="canonical-originals/handoff.original.json" and
            handoff_pin["sha256"]==CANONICAL_HANDOFF_SHA, "EXACT_CANONICAL_HANDOFF_PIN")
    handoff_raw=(controller/(PREFIX+handoff_pin["path"])).read_bytes()
    require(len(handoff_raw)==handoff_pin["bytes"] and sha(handoff_raw)==CANONICAL_HANDOFF_SHA,
            "ORIGINAL_SEVEN_INTAKE_HANDOFF_BYTES")
    handoff=dependency.strict_json(handoff_raw)
    require(handoff["status"]=="PASS_SEVEN_ORIGINAL_CANONICAL_INTAKES" and
            handoff["source"]=={"commitSha":SOURCE,"treeSha":TREE,
                               "sourceReceiptSHA256":SOURCE_RECEIPT_SHA} and
            handoff["controller"]==CANONICAL_CONTROLLER and handoff["runId"]==CANONICAL_RUN and
            handoff["attempt"]==1 and handoff["sourcePhysicalFiles"]==8231 and
            (handoff["totals"]["parents"],handoff["totals"]["namedIdentities"],
             handoff["totals"]["compiledPrograms"])==(53,2208,122),
            "AUTHENTIC_CURRENT_122_CANONICAL_INPUTS")
    require(type(binding["families"]) is list and len(binding["families"])==7 and
            [r["group"] for r in binding["families"]]==list(CANONICAL_GROUPS),
            "EXACT_SEVEN_CANONICAL_CARRIERS")
    streams={};consumed=[]
    for row,scope in zip(binding["families"],CANONICAL_INPUT_SCOPES):
        budget.check();monitor()
        require(type(row) is dict and set(row)=={"group","carrier","stream","intake","acquisition"} and
                {k:row[k] for k in scope}==scope, "EXACT_REVIEWED_FAMILY_INPUT_SCOPE")
        group=row["group"]
        entries=[f for f in handoff["families"] if f["family"]==group]
        require(len(entries)==1, "ONE_ORIGINAL_FAMILY_INTAKE")
        entry=entries[0];intake_pin=row["intake"]
        intake_raw=(controller/(PREFIX+intake_pin["path"])).read_bytes()
        require(len(intake_raw)==intake_pin["bytes"]==entry["intake"]["bytes"] and
                sha(intake_raw)==intake_pin["sha256"]==entry["intake"]["sha256"],
                "ORIGINAL_CURRENT_FAMILY_INTAKE_BYTES")
        intake=dependency.strict_json(intake_raw)
        require(intake["status"]=="PASS_ORIGINAL_CANONICAL_FAMILY" and intake["family"]==group and
                intake["source"]==SOURCE and intake["tree"]==TREE and
                intake["controller"]==CANONICAL_CONTROLLER and intake["runId"]==CANONICAL_RUN and
                intake["sourcePhysicalFiles"]==8231 and intake["allActualRunPass"] and
                intake["allGroupsReapedAndAbsent"] and intake["sourceAndControllerUnchanged"] and
                intake["failed"]==intake["skipped"]==0 and
                intake["originalGoStreamSHA256"]==row["stream"]["sha256"] and
                entry["acquisition"]==row["acquisition"], "ACTUAL_FAMILY_SOURCE_RUN_PROCESS_JOIN")
        carrier=row["carrier"]
        require(type(carrier) is dict and set(carrier)=={"path","bytes","sha256"} and
                carrier["path"]=="canonical-originals/"+group+".go.jsonl.gz" and
                type(carrier["bytes"]) is int and 0<carrier["bytes"]<=8*1024**2 and
                re.fullmatch("[0-9a-f]{64}",carrier["sha256"]) is not None,
                "CLOSED_COMPRESSED_ORIGINAL_CARRIER")
        path=controller/(PREFIX+carrier["path"])
        require(path.is_file() and not path.is_symlink(), "REGULAR_CANONICAL_CARRIER")
        compressed=path.read_bytes()
        require(len(compressed)==carrier["bytes"] and sha(compressed)==carrier["sha256"],
                "EXACT_COMPRESSED_ORIGINAL_BYTES")
        decoder=zlib.decompressobj(16+zlib.MAX_WBITS)
        raw=decoder.decompress(compressed,row["stream"]["bytes"]+1)
        require(decoder.eof and not decoder.unused_data and not decoder.unconsumed_tail and
                len(raw)==row["stream"]["bytes"] and sha(raw)==row["stream"]["sha256"],
                "EXACT_COMPLETE_ONE_GZIP_ORIGINAL_STREAM")
        streams[group]=(raw,row["stream"]["sha256"])
        consumed.append({"group":group,"carrier":carrier,"stream":row["stream"],
                         "intake":intake_pin,"acquisition":row["acquisition"]})
    require(sum(len(raw) for raw,digest in streams.values())==14452844,
            "EXACT_SEVEN_ORIGINAL_STREAM_BYTES")
    qa=source/"tools/shortcuts-simulator-qa"
    names={Path(path).stem:path for path in SOURCE_MODULE_PINS}
    require(len(names)==len(SOURCE_MODULE_PINS)==10 and not (set(names)&set(sys.modules)),
            "CLOSED_FRESH_PROJECT_MODULE_NAMESPACE")
    for path,digest in SOURCE_MODULE_PINS.items():
        require(before["files"][path]["sha256"]==digest and sha((source/path).read_bytes())==digest,
                "SOURCE_PINNED_CANONICAL_MODULE:"+path)
    prior_path=list(sys.path)
    try:
        sys.path.insert(0,str(qa))
        spec=importlib.util.spec_from_file_location("native_complete_cohorts",qa/"native_complete_cohorts.py")
        cohorts=importlib.util.module_from_spec(spec)
        sys.modules[spec.name]=cohorts
        spec.loader.exec_module(cohorts)
        exports=cohorts.collect_exports(streams)
    finally:
        sys.path[:]=prior_path
    loaded={}
    for name,module in list(sys.modules.items()):
        filename=getattr(module,"__file__",None)
        if filename is None:continue
        try:relative=Path(filename).resolve().relative_to(source).as_posix()
        except ValueError:continue
        loaded[name]=relative
    require(loaded==names and len(exports)==122 and
            tuple(cohorts.PACKET_COMMAND)==EXPORT_COMMAND, "EXACT_CLOSED_ORIGINAL_PARSER_IMPORTS")
    owned.original(output/"canonical-input-binding.original.json",binding_raw)
    owned.original(output/"canonical-input-consumption.original.json",
                   {"source":SOURCE,"tree":TREE,"canonicalController":CANONICAL_CONTROLLER,
                    "canonicalRunId":CANONICAL_RUN,"handoffSHA256":CANONICAL_HANDOFF_SHA,
                    "families":consumed,"modulePins":SOURCE_MODULE_PINS,
                    "canonicalPrograms":122,"canonicalGoTestsReexecuted":False,
                    "nativeExecuted":False,"formalAcceptanceGranted":False})
    monitor()
    return cohorts,exports


def main():
    require(len(sys.argv) == 1 and platform.system() == "Linux" and platform.machine() in ("aarch64", "arm64"),
            "FIXED_NATIVE_LINUX_ARM64_ROUTE")
    environ = dict(os.environ)
    event = json.loads(Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    require(environ["GITHUB_REPOSITORY"] == "davidpovarsky/cherri" and
            environ["GITHUB_EVENT_NAME"] == "create" and event.get("ref_type") == "branch" and
            event.get("ref") == BRANCH and environ["GITHUB_REF"] == "refs/heads/"+BRANCH and
            environ["GITHUB_RUN_ATTEMPT"] == "1", "FIRST_EXACT_CREATE_EVENT")
    controller_sha = environ["GITHUB_SHA"]
    require(re.fullmatch("[0-9a-f]{40}", controller_sha) is not None, "CONTROLLER_SHA")
    workspace = Path(environ["GITHUB_WORKSPACE"]).resolve(strict=True)
    controller, source = workspace/"controller", workspace/"source"
    for directory in (controller, source):
        require(directory.resolve(strict=True) == directory and (directory/".git").is_dir() and
                not (directory/".git/objects/info/alternates").exists() and
                not (directory/".git/info/grafts").exists(), "ORDINARY_SEPARATE_SOURCE")
    helper = controller/(PREFIX+"owned_source_process.py")
    require(sha(helper.read_bytes()) == HELPER_SHA, "UNCHANGED_QUALIFIED_PROCESS_OWNER")
    spec = importlib.util.spec_from_file_location("distinct_function_owned_process", helper)
    owned = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(owned)
    dependency_path = controller/(PREFIX+"module_prerequisite.py")
    require(sha(dependency_path.read_bytes()) == DEPENDENCY_SHA, "EXACT_SHARED_PREREQUISITE_ROLE")
    dependency_spec = importlib.util.spec_from_file_location("native_supplement_module_prerequisite", dependency_path)
    dependency = importlib.util.module_from_spec(dependency_spec)
    dependency_spec.loader.exec_module(dependency)
    dependency_handoff = None
    output = Path(environ["RUNNER_TEMP"]).resolve(strict=True)/"cherri-native-packet139-ab43022"
    output.mkdir(mode=0o700)
    commands = output/"commands"
    commands.mkdir(mode=0o700)
    temporary = output.parent/"cherri-native-packet139-ab43022-tmp"
    temporary.mkdir(mode=0o700)
    env = {key: environ[key] for key in ("PATH", "HOME", "LANG", "LC_ALL", "LC_CTYPE", "TZ", "GOCACHE", "GOMODCACHE") if key in environ}
    env.update(PYTHONDONTWRITEBYTECODE="1", GOMAXPROCS="2", GOFLAGS="-p=2 -mod=readonly",
               GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOTELEMETRY="off",
               GIT_NO_REPLACE_OBJECTS="1", GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0",
               TMPDIR=str(temporary), GOTMPDIR=str(temporary), CGO_ENABLED="1", GOPROXY="off", GOSUMDB="off")
    processes = []
    minimum = {"disk": shutil.disk_usage(output).free, "memory": 1 << 62}
    result = {"schema":"cherri-native-complete-packet-export-qualification/1", "status":"FAILED",
              "source":SOURCE, "tree":TREE, "sourceParent":PARENT, "controller":controller_sha,
              "runId":int(environ["GITHUB_RUN_ID"]), "attempt":1, "event":"create", "branch":BRANCH,
              "host":{"system":platform.system(), "machine":platform.machine(), "release":platform.release(),
                      "python":platform.python_version()}, "runner":"ubuntu-24.04-arm",
              "wholeOwnerSeconds":1200, "goTestInternalSeconds":180,
              "compilationInclusiveChildSeconds":600, "processes":processes, "goTests":[],
              "formalAcceptanceGranted":False, "rawNativeTypesObserved":False,
              "full179Executed":False, "nativeAppleExecuted":False, "providerInvoked":False,
              "privateCorpusPresent":False, "releasePromoted":False, "startedAt":owned.utc()}
    owned.original(output/"github-event.original.json", Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    with owned.WholeBudget(1200, cleanup_seconds=8, final_reserve=35) as budget:
        def monitor():
            mem = {k:int(v.strip().split()[0])*1024 for k,v in
                   (line.split(":",1) for line in Path("/proc/meminfo").read_text().splitlines())}
            observed = {"disk":shutil.disk_usage(output).free,"memory":mem["MemAvailable"]}
            for key in minimum:
                minimum[key] = min(minimum[key],observed[key])
            require(observed["disk"] >= 2*1024**3 and observed["memory"] >= 1024**3, "HOSTED_LIVE_CAPACITY")
        def run(name, argv, seconds=20, finalizing=False, override=None):
            actual_name = "%03d-%s"%(len(processes)+1,name)
            row = owned.run_owned(argv, cwd=source, env={**env, **(override or {})},
                                  output=commands, name=actual_name, budget=budget,
                                  seconds=seconds, monitor=monitor,
                                  post_reserve=2 if finalizing else None)
            processes.append(row)
            owned.require_success(row)
            require(row["cleanup"]["parentReaped"] and row["cleanup"]["after"]["state"] == "ABSENT",
                    "OWNED_GROUP_REAPED_AND_ABSENT")
            return (commands/(actual_name+".stdout.original")).read_bytes()
        def git(directory,name,*args,finalizing=False):
            return run(name,["git","--no-replace-objects","-C",str(directory),*args],20,finalizing)
        def stable(path):
            before=path.lstat()
            require(stat.S_ISREG(before.st_mode) and before.st_size <= 128*1024**2, "REGULAR_BOUNDED_INPUT")
            digest=hashlib.sha256()
            blob=hashlib.sha1(("blob %d\0"%before.st_size).encode())
            with path.open("rb") as stream:
                for chunk in iter(lambda:stream.read(1024**2),b""):
                    budget.check()
                    digest.update(chunk);blob.update(chunk)
            after=path.lstat()
            require(all(getattr(before,k)==getattr(after,k) for k in
                        ("st_dev","st_ino","st_mode","st_uid","st_gid","st_size","st_mtime_ns","st_ctime_ns")),
                    "FILE_CHANGED_DURING_READ")
            return {"bytes":before.st_size,"sha256":digest.hexdigest(),"blob":blob.hexdigest(),
                    "mode":stat.S_IMODE(before.st_mode)}
        def snapshot(directory,head,tree=None,selected=None,finalizing=False):
            require(not git(directory,"replace","replace","-l",finalizing=finalizing), "NO_REPLACE_REFS")
            actual=git(directory,"identity","rev-parse","HEAD","HEAD^{tree}",finalizing=finalizing).decode().splitlines()
            require(actual[0]==head and (tree is None or actual[1]==tree), "EXACT_SOURCE_IDENTITY")
            require(not git(directory,"status","status","--porcelain=v1","--untracked-files=all",finalizing=finalizing),
                    "CLEAN_SOURCE")
            entries=git(directory,"tree","ls-tree","-rz","--full-tree","HEAD",
                        *(["--",*selected] if selected else []),finalizing=finalizing)
            files={}
            for entry in entries.split(b"\0"):
                if not entry:continue
                metadata,path=entry.split(b"\t",1);mode,kind,blob=metadata.decode().split()
                path=path.decode()
                require(mode in ("100644","100755") and kind=="blob" and
                        not path.startswith("/") and all(part not in ("",".","..",".git") for part in path.split("/"))
                        and path not in files,"CLOSED_TRACKED_PATH")
                observed=stable(directory/path)
                require(observed["blob"]==blob and (observed["mode"]&0o111)==(int(mode,8)&0o111),
                        "PHYSICAL_SOURCE_MATCHES_GIT")
                files[path]=observed
            require(files and (selected is None or set(files)==set(selected)),"COMPLETE_INPUT_INVENTORY")
            return {"source":actual[0],"tree":actual[1],"files":files}
        before=controller_before=None
        try:
            monitor()
            before=snapshot(source,SOURCE,TREE)
            require(len(before["files"])==8231,"EXPECTED_SOURCE_FILE_COUNT")
            controller_before=snapshot(controller,controller_sha,selected=CONTROLLER_FILES)
            require(git(source,"source-parent","rev-parse","HEAD^").decode().strip()==PARENT,"SOURCE_PARENT")
            owned.original(output/"source-before.original.json",before)
            owned.original(output/"controller-before.original.json",controller_before)
            for path in CONTROLLER_FILES:
                target=output/"controller-originals"/path
                target.parent.mkdir(parents=True,exist_ok=True)
                owned.original(target,(controller/path).read_bytes())
            dependency_handoff = dependency.verify_handoff(before, controller_before, budget, monitor)
            env.update(dependency_handoff["environment"])
            require(env["GOPROXY"]=="off" and env["GOSUMDB"]=="off", "OFFLINE_VERIFIED_MODULE_CACHE")
            owned.original(output/"dependency-handoff.original.json", dependency_handoff)
            version=run("go-version",["go","version"]).decode().strip()
            require(version=="go version go1.24.13 linux/arm64","PINNED_GO_TOOLCHAIN")
            result["goVersion"]=version
            result["goEnvironment"]=json.loads(run("go-environment",["go","env","-json","GOOS","GOARCH","CGO_ENABLED","GOVERSION","GOFLAGS","GOTOOLCHAIN","GOMOD","GOCACHE","GOMODCACHE"]))
            require(before["files"][EXPORTER_PATH]["sha256"]==EXPORTER_SHA,
                    "EXACT_CURRENT_PACKET_EXPORTER")
            cohorts,exports=load_canonical_inputs(controller,source,before,output,owned,
                                                  dependency,budget,monitor)
            packet_token=secrets.token_hex(16)
            require(re.fullmatch("[0-9a-f]{32}",packet_token) is not None and packet_token!="0"*32,
                    "FRESH_PACKET_TOKEN")
            input_raw=cohorts.packet_inputs(exports,compiler_commit=SOURCE,compiler_tree=TREE,
                                            packet_token=packet_token)
            input_path=output/"packet-inputs.original.json"
            input_pin=owned.original(input_path,input_raw)
            variants=tuple(v for v in cohorts.execution_variants(exports) if v["requirement"]!="BRG26")
            require(len(variants)==139 and len({v["key"] for v in variants})==139,
                    "ALL_139_NONSIGNING_EXECUTION_VARIANTS")
            required_events=frozenset((cohorts.PACKET_PARENT,
                *(cohorts.PACKET_PARENT+"/"+v["key"] for v in variants),
                cohorts.PACKET_GRAPH_PARENT,cohorts.PACKET_INPUT_PARENT,
                *(cohorts.PACKET_GRAPH_PARENT+"/"+v for v in cohorts.PACKET_GRAPH_FAULTS),
                cohorts.PACKET_SELF_PARENT,
                *(cohorts.PACKET_SELF_PARENT+"/"+v for v in cohorts.PACKET_SELF_FAULTS)))
            require(len(required_events)==157, "ACTUAL_PACKET_157_EVENT_INVENTORY")
            override={"CHERRI_NATIVE_COMPLETE_PACKET_INPUTS":str(input_path),
                      "CHERRI_NATIVE_COMPLETE_PACKET_INPUT_SHA256":sha(input_raw),
                      "CHERRI_NATIVE_COMPLETE_COMPILER_SHA":SOURCE,
                      "CHERRI_NATIVE_COMPLETE_COMPILER_TREE":TREE}
            context={"schema":"cherri-native-complete-packet-export-context/1",
                     "source":SOURCE,"tree":TREE,"controller":controller_sha,
                     "runId":result["runId"],"attempt":1,"packetToken":packet_token,
                     "argv":list(EXPORT_COMMAND),"environmentOverride":override,
                     "requiredNamedEvents":sorted(required_events),"packetInput":input_pin,
                     "canonicalFixtureIntakeSHA256":CANONICAL_HANDOFF_SHA,
                     "canonicalPrograms":122,"nonSigningVariants":139,
                     "canonicalFixtureJoinExecutedHere":True,"canonicalGoTestsReexecuted":False,
                     "nativeAppleExecuted":False,"liveSigningExecuted":False,
                     "formalAcceptanceGranted":False}
            result["packetContext"]=owned.original(output/"packet-context.original.json",context)
            actual=run("original-complete-named-packet-export",list(EXPORT_COMMAND),600,
                       override=override)
            process=processes[-1]
            require(process["stdout"]["complete"] and process["stderr"]["complete"] and
                    process["stdout"]["sha256"]==sha(actual), "COMPLETE_ORIGINAL_EXPORT_STREAMS")
            summary=validate_go(actual,[PACKAGE],[(PACKAGE,name) for name in sorted(required_events)])
            require(summary["namedPasses"]==157, "EXACT_157_PACKET_TEST_EVENTS")
            summary["requiredNamedEvents"]=sorted(required_events)
            result["goTests"].append(summary)
            packets=cohorts.collect_packets(actual,sha(actual),exports,compiler_commit=SOURCE,
                                            compiler_tree=TREE,packet_token=packet_token)
            require(len(packets)==139 and set(packets)=={v["key"] for v in variants},
                    "ALL_139_COMPLETE_GRAPH_BOUND_PACKET_EXPORTS")
            require(input_path.read_bytes()==input_raw, "ORIGINAL_PACKET_INPUT_BYTES_UNCHANGED")
            packet_raw=(json.dumps(packets,sort_keys=True,indent=2)+"\n").encode()
            result["compiledPackets"]=owned.original(output/"compiled-packets.derived.json",packet_raw)
            result["exportSourcePins"]={**SOURCE_MODULE_PINS,EXPORTER_PATH:EXPORTER_SHA}
            result["canonicalFixtureJoinExecutedHere"]=True
            result["canonicalGoTestsReexecuted"]=False
            result["packetValidationPending"]=False
            result["packetCount"]=139
            result["canonicalProgramCount"]=122
            result["liveSigningExecuted"]=False
            result["status"]="PASS_139_PACKET_EXPORTS_157_EVENTS"
        except BaseException as error:
            result["error"]={"type":type(error).__name__,"message":str(error),"traceback":traceback.format_exc()}
        finally:
            try:
                with budget.finalizing():
                    after=snapshot(source,SOURCE,TREE,finalizing=True)
                    owned.original(output/"source-after.original.json",after)
                    controller_after=snapshot(controller,controller_sha,selected=CONTROLLER_FILES,finalizing=True)
                    owned.original(output/"controller-after.original.json",controller_after)
                    require(before==after and controller_before==controller_after,"SOURCE_OR_CONTROLLER_CHANGED")
                    require(sha(helper.read_bytes())==HELPER_SHA,"HELPER_CHANGED")
                    result["sourceUnchanged"]=True
            except BaseException as error:
                result["closingError"]={"type":type(error).__name__,"message":str(error)}
                result["status"]="FAILED"
            if dependency_handoff is not None:
                try:
                    with budget.finalizing():
                        result["dependencyCacheAfter"] = dependency.verify_cache_unchanged(dependency_handoff, budget, monitor)
                except BaseException as error:
                    result["dependencyCacheClosingError"] = {"type":type(error).__name__,"message":str(error)}
                    result["status"] = "FAILED"
            else:
                result["dependencyCacheAfter"] = {"status":"NOT_ADMITTED"}
            result["minimumCapacity"]=minimum
            result["finishedAt"]=owned.utc()
            receipt=owned.original(output/"result.original.json",result)
            print(json.dumps({"path":str(output/"result.original.json"),"sha256":receipt["sha256"],
                              "status":result["status"],"source":SOURCE,
                              "goTests":result["goTests"],"error":result.get("error"),
                              "closingError":result.get("closingError")}))
    return 0 if result["status"]=="PASS_139_PACKET_EXPORTS_157_EVENTS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
