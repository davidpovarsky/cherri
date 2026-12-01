"""Synthetic source/ancestry controls: no Go, network, procfs, PID or signal use."""
from __future__ import annotations
import ast
import base64
import importlib.util
from pathlib import Path
import unittest
import os
import tempfile
import live_signing_driver as driver
from unittest.mock import patch

ROOT = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location("synthetic_live_monitor", ROOT/"live_signing_monitor.py")
monitor = importlib.util.module_from_spec(SPEC)
exec(compile((ROOT/"live_signing_monitor.py").read_bytes(),str(ROOT/"live_signing_monitor.py"),"exec"),monitor.__dict__)

def stat_row(pid=201,ppid=100,pgid=100,sid=100,ticks=1002,state="R"):
    values=["0"]*23
    values[0:4]=[state,str(ppid),str(pgid),str(sid)]
    values[19]=str(ticks)
    return (str(pid)+" (name with ) spaces) "+" ".join(values)+"\n").encode()

def executable(pid=201,name="cherri.test"):
    return {"path":"/tmp/go-build/b001/"+name,"device":2049,"inode":pid+1000,
            "bytes":1024,"mode":0o755,"mtimeNs":1764000000000000000}

def original(pid,ppid,ticks,argv,name="cherri.test"):
    return {"pid":pid,"statBefore":stat_row(pid,ppid,ticks=ticks).decode(),
            "statAfter":stat_row(pid,ppid,ticks=ticks,state="S").decode(),
            "cmdlineBase64":base64.b64encode(("\0".join(argv)+"\0").encode()).decode(),
            "executableBefore":executable(pid,name),"executableAfter":executable(pid,name)}

class MonitorControls(unittest.TestCase):
    def test_stat_uses_last_closing_parenthesis(self):
        self.assertEqual(monitor.parse_stat(stat_row()),{"pid":201,"state":"R",
            "ppid":100,"pgid":100,"sid":100,"startTicks":1002})

    def test_stat_rejects_missing_start_identity(self):
        with self.assertRaises(RuntimeError):
            monitor.parse_stat(b"201 (x) R 100 100 100")

    def test_stat_rejects_zero_parent(self):
        with self.assertRaises(RuntimeError):
            monitor.parse_stat(stat_row(ppid=0))

    def test_selector_accepts_actual_go124_injected_flags(self):
        argv=["/tmp/go-build/b001/cherri.test","-test.paniconexit0","-test.v=test2json",
              "-test.count=1","-test.timeout=18m0s","-test.run="+monitor.SELECTOR]
        self.assertTrue(monitor.selected_test(original(201,100,1002,argv),argv))

    def test_selector_excludes_go_test2json_wrapper(self):
        argv=["go","tool","test2json","-test.run="+monitor.SELECTOR]
        self.assertFalse(monitor.selected_test(original(201,100,1002,argv,"go"),argv))

    def test_selector_rejects_later_overriding_flag(self):
        argv=["cherri.test","-test.run="+monitor.SELECTOR,"-test.run=Other"]
        self.assertFalse(monitor.selected_test(original(201,100,1002,argv),argv))

    def test_selector_rejects_repeated_original_flag(self):
        argv=["cherri.test","-test.run="+monitor.SELECTOR,"-test.run="+monitor.SELECTOR]
        self.assertFalse(monitor.selected_test(original(201,100,1002,argv),argv))

    def test_snapshot_rejects_pid_reuse_between_reads(self):
        sequence=[stat_row(),b"cherri.test\0",b"cherri.test\0",stat_row(ticks=1003)]
        with patch.object(monitor,"small",side_effect=sequence),patch.object(monitor,"exe_identity",return_value=executable()):
            with self.assertRaisesRegex(RuntimeError,"PID_REUSE_OR_EXEC_RACE"):
                monitor.snapshot(201)

    def test_snapshot_rejects_executable_replacement(self):
        first=executable();second=dict(first,inode=9999)
        with patch.object(monitor,"small",side_effect=[stat_row(),b"cherri.test\0",b"cherri.test\0",stat_row()]),\
             patch.object(monitor,"exe_identity",side_effect=[first,second]):
            with self.assertRaisesRegex(RuntimeError,"PID_REUSE_OR_EXEC_RACE"):
                monitor.snapshot(201)

    def test_snapshot_rejects_zombie(self):
        with patch.object(monitor,"small",side_effect=[stat_row(state="Z"),b"cherri.test\0",b"cherri.test\0",stat_row(state="Z")]),\
             patch.object(monitor,"exe_identity",return_value=executable()):
            with self.assertRaisesRegex(RuntimeError,"PID_REUSE_OR_EXEC_RACE"):
                monitor.snapshot(201)

    def test_snapshot_retains_raw_originals(self):
        argv=b"cherri.test\0-test.run="+monitor.SELECTOR.encode()+b"\0"
        with patch.object(monitor,"small",side_effect=[stat_row(),argv,argv,stat_row(state="S")]),\
             patch.object(monitor,"exe_identity",return_value=executable()):
            row,identity,args=monitor.snapshot(201)
        self.assertEqual(row["statBefore"],stat_row().decode())
        self.assertEqual(base64.b64decode(row["cmdlineBase64"]),argv)
        self.assertEqual(identity["startTicks"],1002)
        self.assertEqual(args[-1],"-test.run="+monitor.SELECTOR)

    def fixture(self):
        obj=object.__new__(monitor.LiveSigningMonitor)
        obj.expected_argv=["/opt/go/bin/go","test","-json","-count=1","-timeout=18m","-run",monitor.SELECTOR,"."]
        obj.driver={"journal":{"pid":100}}
        obj.driver_identity=(100,90,100,100,1000)
        obj.test_pid=201;obj.test_fd=12;obj.samples=[{},{}]
        root=original(100,90,1000,obj.expected_argv,"go")
        root["executableBefore"]["path"]=root["executableAfter"]["path"]="/opt/go/bin/go"
        child=original(201,100,1002,["cherri.test","-test.run="+monitor.SELECTOR])
        return obj,root,child

    def test_complete_parent_chain_reaches_actual_driver(self):
        obj,root,child=self.fixture()
        def snap(pid):
            row=root if pid==100 else child
            return row,monitor.parse_stat(row["statAfter"].encode()),obj.expected_argv if pid==100 else ["cherri.test","-test.run="+monitor.SELECTOR]
        with patch.object(monitor,"snapshot",side_effect=snap):
            chain,identities=obj._chain(201)
        self.assertEqual([n["pid"] for n in chain],[100,201])
        self.assertEqual(identities[0],obj.driver_identity)

    def test_parent_chain_rejects_self_cycle(self):
        obj,root,child=self.fixture()
        child["statAfter"]=stat_row(ppid=201).decode()
        with patch.object(monitor,"snapshot",return_value=(child,monitor.parse_stat(child["statAfter"].encode()),["cherri.test","-test.run="+monitor.SELECTOR])):
            with self.assertRaisesRegex(RuntimeError,"PARENT_CHAIN_BOUND"):
                obj._chain(201)

    def test_parent_chain_rejects_different_session(self):
        obj,root,child=self.fixture()
        with patch.object(monitor,"snapshot",return_value=(child,monitor.parse_stat(stat_row(sid=999)),["cherri.test","-test.run="+monitor.SELECTOR])):
            with self.assertRaisesRegex(RuntimeError,"PARENT_GROUP"):
                obj._chain(201)

    def test_pidfd_requires_real_selected_identity(self):
        obj,_,_=self.fixture()
        class Poll:
            def register(self,*_): pass
            def poll(self,*_): return []
        with patch.object(monitor.select,"poll",return_value=Poll()),patch.object(monitor,"small",return_value=b"Pid:\t202\n"):
            with self.assertRaisesRegex(RuntimeError,"PIDFD_IDENTITY"):
                obj._pidfd()

    def test_pidfd_accepts_real_exit_and_reaped_identity(self):
        obj,_,_=self.fixture()
        class Poll:
            def register(self,*_): pass
            def poll(self,*_): return [(12,17)]
        with patch.object(monitor.select,"poll",return_value=Poll()),patch.object(monitor,"small",return_value=b"Pid:\t-1\nNSpid:\t-1\n"):
            self.assertEqual(obj._pidfd()["events"],17)

    def test_pidfd_unknown_error_is_not_exit(self):
        obj,_,_=self.fixture()
        class Poll:
            def register(self,*_): pass
            def poll(self,*_): return [(12,8)]
        with patch.object(monitor.select,"poll",return_value=Poll()):
            with self.assertRaisesRegex(RuntimeError,"PIDFD_UNKNOWN"):
                obj._pidfd()

    def test_exit_requires_two_prior_live_samples(self):
        obj,_,_=self.fixture();obj.samples=[{}]
        with self.assertRaisesRegex(RuntimeError,"TWO_LIVE_SNAPSHOTS_REQUIRED"):
            obj._observe_exit({"events":1,"fdinfo":"Pid:\t-1\n"})

    def test_driver_source_has_one_exact_owned_callback_call(self):
        tree=ast.parse((ROOT/"live_signing_driver.py").read_bytes())
        calls=[n for n in ast.walk(tree) if isinstance(n,ast.Call)
               and isinstance(n.func,ast.Attribute) and n.func.attr=="run_owned"]
        self.assertEqual(len(calls),1)
        args={n.arg:ast.unparse(n.value) for n in calls[0].keywords}
        self.assertEqual(args["seconds"],"1200")
        self.assertEqual(args["monitor"],"monitor")
        self.assertEqual(args["journal"],"monitor.journal")

    def test_module_executes_verified_bytes(self):
        tree=ast.parse((ROOT/"live_signing_driver.py").read_bytes())
        fn=next(n for n in tree.body if isinstance(n,ast.FunctionDef) and n.name=="module")
        calls=[n for n in ast.walk(fn) if isinstance(n,ast.Call) and isinstance(n.func,ast.Name) and n.func.id=="compile"]
        self.assertEqual(len(calls),1)
        self.assertEqual(ast.unparse(calls[0].args[0]),"raw")
        self.assertNotIn("exec_module",ast.unparse(fn))


class SourceMembershipControls(unittest.TestCase):
    class Budget:
        def check(self): pass

    def paths(self,root):
        (root/"source.go").write_text("synthetic source\n")
        return {"source.go"}

    def test_exact_nested_source_and_ordinary_root_git(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary);(root/"nested").mkdir()
            (root/"nested/source.go").write_text("source")
            (root/".git").mkdir();(root/".git/config").write_text("synthetic metadata")
            driver.physical_paths(root,{"nested/source.go"},self.Budget())

    def test_extra_ignored_go_source_rejects(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary);names=self.paths(root);(root/"ignored.go").write_text("package main")
            with self.assertRaisesRegex(RuntimeError,"LIVE_SOURCE_FILE_SET"):
                driver.physical_paths(root,names,self.Budget())

    def test_extra_empty_directory_rejects(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary);names=self.paths(root);(root/"unlisted").mkdir()
            with self.assertRaisesRegex(RuntimeError,"LIVE_SOURCE_DIRECTORY_SET"):
                driver.physical_paths(root,names,self.Budget())

    def test_nested_git_is_not_root_metadata(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary);(root/"nested").mkdir();(root/"nested/source.go").write_text("source")
            (root/"nested/.git").mkdir()
            with self.assertRaisesRegex(RuntimeError,"LIVE_SOURCE_DIRECTORY_SET"):
                driver.physical_paths(root,{"nested/source.go"},self.Budget())

    def test_symlink_directory_rejects(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary);(root/"real").mkdir();(root/"real/source.go").write_text("source")
            (root/"alias").symlink_to(root/"real",target_is_directory=True)
            with self.assertRaisesRegex(RuntimeError,"LIVE_SOURCE_SYMLINK"):
                driver.physical_paths(root,{"real/source.go"},self.Budget())

    def test_nonregular_entry_rejects(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary);names=self.paths(root);os.mkfifo(root/"extra")
            with self.assertRaisesRegex(RuntimeError,"LIVE_NONREGULAR_SOURCE_ENTRY"):
                driver.physical_paths(root,names,self.Budget())

    def test_root_git_file_or_symlink_rejects(self):
        for symlink in (False,True):
            with self.subTest(symlink=symlink),tempfile.TemporaryDirectory() as temporary:
                root=Path(temporary);names=self.paths(root)
                if symlink:(root/".git").symlink_to(root/"source.go")
                else:(root/".git").write_text("gitdir: outside")
                with self.assertRaisesRegex(RuntimeError,"LIVE_ORDINARY_ROOT_GIT_METADATA"):
                    driver.physical_paths(root,names,self.Budget())

    def test_missing_selected_source_rejects(self):
        with tempfile.TemporaryDirectory() as temporary:
            with self.assertRaisesRegex(RuntimeError,"LIVE_SOURCE_FILE_SET"):
                driver.physical_paths(Path(temporary),{"missing.go"},self.Budget())

    def test_original_snapshot_enumerates_before_and_after_hashing(self):
        tree=ast.parse((ROOT/"live_signing_driver.py").read_bytes())
        fn=next(n for n in ast.walk(tree) if isinstance(n,ast.FunctionDef) and n.name=="snapshot_source")
        calls=[n for n in fn.body if isinstance(n,ast.Expr)
            and isinstance(n.value,ast.Call) and isinstance(n.value.func,ast.Name)
            and n.value.func.id=="physical_paths"]
        self.assertEqual(len(calls),2)
        loop=next(n for n in fn.body if isinstance(n,ast.For))
        self.assertLess(calls[0].lineno,loop.lineno)
        self.assertGreater(calls[1].lineno,loop.end_lineno)

    def test_inherited_external_go_workspace_is_disabled(self):
        with patch.dict(os.environ,{"GOWORK":"/outside/go.work"}):
            env=driver.child_environment("c"*32,{"commitSha":"a"*40},Path("/tmp/synthetic"))
        self.assertEqual(env["GOWORK"],"off")

    def test_default_workspace_discovery_is_disabled(self):
        with patch.dict(os.environ,{},clear=True):
            env=driver.child_environment("c"*32,{"commitSha":"a"*40},Path("/tmp/synthetic"))
        self.assertEqual(env["GOWORK"],"off")

    def test_original_live_signing_context_and_resource_flags_preserved(self):
        env=driver.child_environment("c"*32,{"commitSha":"a"*40},Path("/tmp/synthetic"))
        expected={"CHERRI_NATIVE_COMPLETE_SIGNING":"1",
            "CHERRI_NATIVE_COMPLETE_SIGNING_NONCE":"c"*32,
            "CHERRI_NATIVE_COMPLETE_SIGNING_SOURCE":"a"*40,
            "GOTOOLCHAIN":"local","GOENV":"off","GOFLAGS":"-p=1","GOMAXPROCS":"2",
            "TMPDIR":"/tmp/synthetic/tmp","PYTHONDONTWRITEBYTECODE":"1"}
        self.assertEqual({k:env[k] for k in expected},expected)

if __name__=="__main__":
    unittest.main()
