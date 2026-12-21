from pathlib import Path
import ast
import difflib
import hashlib
import json

root = Path(__file__).resolve().parent
original = root / "original/native24_mac2_affected13_a6320985.py"
before = original.read_text()
assert hashlib.sha256(original.read_bytes()).hexdigest() == "135ec4444f1e5f7c1c3376a2b0b037e4f6c8af083d86f1ee7551d6982d58aab6"
helper = root / "candidate/native_ui_cell.py"
helper_sha = hashlib.sha256(helper.read_bytes()).hexdigest()
after = before

def replace(old, new, count=1):
    global after
    assert after.count(old) == count, (old[:90], after.count(old), count)
    after = after.replace(old, new)

replace("os.umask(0o077)", "sys.dont_write_bytecode=True\nos.umask(0o077)")
replace("native24-mac2-affected13-a6320985-config.json", "native-ui-cell-555c9cb6-config.json", 3)
replace("PHYSICAL_METRIC=None", "CELL=None;cell_adapter=None\nPHYSICAL_METRIC=None")
replace("def run(name,args,seconds=30,cwd=None,check=True,monitored=False):",
        "def run(name,args,seconds=30,cwd=None,check=True,monitored=False,environment=None):")
replace("row=owner.run_owned(args,cwd=str(cwd or BASE),env=ENV,output=EV,name=name,budget=BUDGET,",
        "row=owner.run_owned(args,cwd=str(cwd or BASE),env=ENV if environment is None else environment,output=EV,name=name,budget=BUDGET,")
replace(" value=plistlib.loads(original.read_bytes());flags=[]",
        " value=plistlib.loads(original.read_bytes());flags=[]\n cell_adapter.reject_plist_overrides(value)")
replace(" require(d['name']==CFG['simulatorName'] and d['state']==1,'OWNED_SIMULATOR_MUST_BE_SHUTDOWN')",
        " require(d['name']==CFG['simulatorName'] and d['state']==1,'OWNED_SIMULATOR_MUST_BE_SHUTDOWN')\n RECORD['uiCellEvidence']=cell_adapter.empty_evidence(CELL)\n RECORD['uiCellEvidence']['device']=cell_adapter.observe_device(device_plist,CELL,save)")
replace("  run('bootstatus',['/usr/bin/xcrun','simctl','bootstatus',DEVICE,'-b'],120)",
        "  run('bootstatus',['/usr/bin/xcrun','simctl','bootstatus',DEVICE,'-b'],120)\n  cell_adapter.prepare_appearance(run,CELL,RECORD['uiCellEvidence'])")
replace("  testrow,_=run('xcodebuild',command,CFG['testAggregateSeconds'],check=False,monitored=True)",
        "  RECORD['testRunnerEnvironmentRequest']={key:test_environment[key] for key in ('TEST_RUNNER_CHERRI_UI_LANGUAGE','TEST_RUNNER_CHERRI_UI_APPEARANCE')}\n  testrow,_=run('xcodebuild',command,CFG['testAggregateSeconds'],check=False,monitored=True,environment=test_environment)")
replace(" raw_runfile=runfile;runfile=verified_original_runfile(raw_runfile)",
        " raw_runfile=runfile;runfile=verified_original_runfile(raw_runfile)\n test_environment=cell_adapter.xcodebuild_environment(ENV,CELL)")
replace("  RECORD.update(testPID=testrow['pid'],testsStartedAt=testrow['startedAt'],testExit=testrow['exitCode'])",
        "  RECORD.update(testPID=testrow['pid'],testsStartedAt=testrow['startedAt'],testExit=testrow['exitCode'])\n  cell_adapter.finish_appearance(run,CELL,RECORD['uiCellEvidence'])")
replace("    try:\n     row,_=run('shutdown',['/usr/bin/xcrun','simctl','shutdown',DEVICE],45,check=False)",
        "    try:cell_adapter.restore_appearance(run,CELL,RECORD['uiCellEvidence'])\n    except BaseException as error:RECORD['cellAppearanceRestoreError']=str(error)\n    try:\n     row,_=run('shutdown',['/usr/bin/xcrun','simctl','shutdown',DEVICE],45,check=False)")
replace(" require(RECORD['ownedDeviceShutdown'] and RECORD.get('shutdownExit')==0,'OWNED_DEVICE_NOT_CLOSED')",
        " require(RECORD['ownedDeviceShutdown'] and RECORD.get('shutdownExit')==0,'OWNED_DEVICE_NOT_CLOSED')\n require(not RECORD.get('cellAppearanceRestoreError') and (not RECORD['uiCellEvidence']['appearanceMutationAttempted'] or RECORD['uiCellEvidence']['appearanceRestored'] is True),'OWNED_APPEARANCE_NOT_CLOSED')")
replace(" outcomes=RECORD['outcomes']", " RECORD['uiCellEvidence']['originalExports']=cell_adapter.index_exports(EV)\n outcomes=RECORD['outcomes']")
replace(" RECORD.update(status='PASS',formalD03WorkflowCredit=False,physicalDeviceCredit=False,collectionCaseReplayed=False)",
        " RECORD.update(status='PASS',formalD03WorkflowCredit=False,physicalDeviceCredit=False)\n RECORD['uiCellEvidence']['executedSelectors']=list(METHODS)")
old_scope = "  require(CFG['testCount']==24 and METHODS==CFG['pending24Selectors'] and DEVICE=='89E3FC74-0D11-455A-A337-A85E6BC16DA5' and CFG['phaseForecasts']['test']['incrementalDiskGiB']==2 and CFG['phaseForecasts']['test']['RAMGiB']==4,'EXACT_PENDING24_UNCHANGED_RESOURCE_SCOPE')\n"
replace(old_scope, "")
old_pin = "  require(digest(CONTROL/'native-ui-cell-555c9cb6-config.json')=='718a06db249805fe15bae5e307adb9f16caabb12fc813bf3636e6ac92b12eb23','EXACT_REVIEWED_CANDIDATE_CONFIGURATION')"
new_pin = "  require(digest(CONTROL/'native-ui-cell-555c9cb6-config.json')=='REVIEW_REQUIRED_CELL_CONFIGURATION_SHA256','EXACT_REVIEWED_CANDIDATE_CONFIGURATION')\n"
new_pin += f"  require(digest(CONTROL/'native_ui_cell.py')=='{helper_sha}','EXACT_REVIEWED_UI_CELL_HELPER')\n"
new_pin += "  cell_spec=importlib.util.spec_from_file_location('cherri_native_ui_cell',CONTROL/'native_ui_cell.py')\n  cell_adapter=importlib.util.module_from_spec(cell_spec);cell_spec.loader.exec_module(cell_adapter)\n  CELL=cell_adapter.validate_scope(CFG,METHODS,DEVICE)"
replace(old_pin, new_pin)
replace("  peer=json.loads((CONTROL/('peer-native24-mac2-affected13-a6320985-'+PHASE+'.json')).read_text())",
        "  peer=json.loads((CONTROL/('peer-'+CELL['shardID']+'.json')).read_text())\n  require(peer.get('uiCell')==CELL and peer.get('buildReceiptSHA256')==CFG['qualifiedBuildReceiptSHA256'] and peer.get('rawBFTXctestrunSHA256')==CFG['originalRunfileSHA256'],'EXACT_SINGLE_CELL_AND_BFT_PEER_ADMISSION')\n  require(peer.get('manualUIAndDeviceReviewSafe') is True and peer.get('uiCoordinationReference'),'CURRENT_COORDINATED_UI_ADMISSION_REQUIRED')")

ast.parse(after)
ast.parse(helper.read_text())
out = root / "candidate/native24_ui_cell_555c9cb6.py"
out.write_text(after)
patch = ''.join(difflib.unified_diff(before.splitlines(True), after.splitlines(True),
    fromfile="a/native24_mac2_affected13_a6320985.py", tofile="b/native24_ui_cell_555c9cb6.py"))
(root / "candidate/native24-cell-hooks.patch").write_text(patch)

def functions(text):
    lines = text.splitlines(True)
    return {node.name: ''.join(lines[node.lineno-1:node.end_lineno]) for node in ast.parse(text).body
            if isinstance(node, (ast.FunctionDef, ast.ClassDef))}
old_functions, new_functions = functions(before), functions(after)
changed = [name for name in old_functions if old_functions[name] != new_functions[name]]
assert changed == ['run', 'verified_original_runfile', 'native'], changed
for exact in (
    "with owner.WholeBudget(CFG['phaseWholeSeconds'][PHASE],cleanup_seconds=8,final_reserve=110 if PHASE=='test' else 20)",
    "raw_runfile=runfile;runfile=verified_original_runfile(raw_runfile)",
    "RECORD['xctestrunUnchanged']=digest(raw_runfile)==buildrec['xctestrunSHA256']==CFG['originalRunfileSHA256'] and runfile==raw_runfile",
    "xctestrunOriginalSHA256=digest(raw_runfile),xctestrunModified=False,newDiagnosticCopyUsed=False,rebuild=False,",
):
    assert exact in before and exact in after, exact
result = {"status":"STATIC_SOURCE_REVIEW_NOT_EXECUTED", "nativeExecuted":False,
          "originalSHA256":hashlib.sha256(original.read_bytes()).hexdigest(),
          "helperSHA256":helper_sha, "candidateSHA256":hashlib.sha256(out.read_bytes()).hexdigest(),
          "helperBytes":helper.stat().st_size, "candidateBytes":out.stat().st_size,
          "unchangedOriginalFunctions": [name for name in old_functions if name not in changed],
          "changedOriginalFunctions":changed,
          "rawRunfileGuardUnchanged":True, "originalWholeBudgetAndReserveUnchanged":True,
          "nativeAcceptance":None, "pendingConfigurationPin":"REVIEW_REQUIRED_CELL_CONFIGURATION_SHA256",
          "reasonNotDispatchable":"Fresh final-source BFT/config/device/peer receipts and reviewed config hash are not yet available."}
(root / "candidate/STATIC_REVIEW.json").write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result))
