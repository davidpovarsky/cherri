"""Local terminal controls only: no Go, signing, subprocess or native execution.

Only the terminal functions, the original nested file saver and the original
467 WholeBudget class are compiled from their ASTs. The operational main,
monitor and process runner are never imported or called. Every PASS below is
an explicitly synthetic unit fixture and is not producer or native evidence.
"""
import ast
from contextlib import contextmanager, redirect_stdout
import datetime
import hashlib
import io
import json
import math
import os
from pathlib import Path, PurePosixPath
import signal
import stat
import tempfile
import threading
import types
import unittest
from unittest import mock


HERE=Path(__file__).resolve().parent
DRIVER=HERE/"live_signing_driver.py"
HELPER=HERE.parent/"distinct_functions"/"owned_source_process.py"


class LocalSignals:
    SIGINT=signal.SIGINT
    SIGTERM=signal.SIGTERM
    SIGALRM=signal.SIGALRM
    ITIMER_REAL=signal.ITIMER_REAL

    def __init__(self):
        self.handlers={s:signal.SIG_DFL for s in (self.SIGINT,self.SIGTERM,self.SIGALRM)}
        self.timer=(0.0,0.0)
        self.after_disarm=None

    def getsignal(self,signum):
        return self.handlers[signum]

    def signal(self,signum,handler):
        old=self.handlers[signum]
        self.handlers[signum]=handler
        return old

    def getitimer(self,_which):
        return self.timer

    def setitimer(self,_which,seconds):
        old=self.timer
        self.timer=(seconds,0.0)
        if seconds==0 and self.after_disarm is not None:
            self.after_disarm()
        return old


class HookedOutput(io.StringIO):
    def __init__(self,write_hook=None,flush_hook=None):
        super().__init__()
        self.write_hook=write_hook
        self.flush_hook=flush_hook

    def write(self,value):
        if self.write_hook is not None:
            self.write_hook()
        return super().write(value)

    def flush(self):
        if self.flush_hook is not None:
            self.flush_hook()
        return super().flush()


class LiveSigningTerminalControls(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory(prefix="synthetic-live-signing-terminal-")
        self.addCleanup(self.temp.cleanup)
        self.output=Path(self.temp.name)
        self.clock=[100.0]
        self.signals=LocalSignals()
        driver_raw=DRIVER.read_bytes()
        tree=ast.parse(driver_raw,filename=str(DRIVER))
        names={"require","utc","sha","relative","read","terminal_expired",
            "terminal_guard","retain_terminal","terminal_closure","publish_terminal","terminal_exit"}
        nodes=[n for n in tree.body if isinstance(n,ast.FunctionDef) and n.name in names]
        self.assertEqual({n.name for n in nodes},names)
        nodes += [n for n in tree.body if isinstance(n,ast.Assign)
            and any(isinstance(t,ast.Name) and t.id=="PROFILE" for t in n.targets)]
        main=next(n for n in tree.body if isinstance(n,ast.FunctionDef) and n.name=="main")
        saver=next(n for n in ast.walk(main) if isinstance(n,ast.FunctionDef) and n.name=="save")
        nodes.append(saver)
        self.env={"__builtins__":__builtins__,"contextmanager":contextmanager,
            "datetime":datetime,"hashlib":hashlib,"json":json,"os":os,"Path":Path,
            "PurePosixPath":PurePosixPath,"stat":stat,
            "time":types.SimpleNamespace(monotonic=lambda:self.clock[0]),"output":self.output}
        exec(compile(ast.Module(body=nodes,type_ignores=[]),str(DRIVER),"exec"),self.env)
        helper_raw=HELPER.read_bytes()
        helper_sha=next(ast.literal_eval(n.value) for n in tree.body if isinstance(n,ast.Assign)
            and any(isinstance(t,ast.Name) and t.id=="HELPER_SHA" for t in n.targets))
        self.assertEqual(hashlib.sha256(helper_raw).hexdigest(),helper_sha)
        helper_tree=ast.parse(helper_raw,filename=str(HELPER))
        helper_nodes=[n for n in helper_tree.body if isinstance(n,ast.ClassDef)
            and n.name in ("OwnerAbort","WholeBudget")]
        self.assertEqual({n.name for n in helper_nodes},{"OwnerAbort","WholeBudget"})
        helper_env={"__builtins__":__builtins__,"contextmanager":contextmanager,"math":math,
            "os":os,"threading":threading,"signal":self.signals,"time":self.env["time"]}
        exec(compile(ast.Module(body=helper_nodes,type_ignores=[]),str(HELPER),"exec"),helper_env)
        self.OwnerAbort=helper_env["OwnerAbort"]
        self.budget=helper_env["WholeBudget"](1500,cleanup_seconds=8,final_reserve=120)
        self.state={"budget":self.budget,"result":{"schema":"synthetic-terminal-control/1",
            "status":"PASS","GoInvocations":0,"nativeExecuted":False},
            "output":self.output,"promoted":False,"retained":False}
        self.stdout=HookedOutput()

    def cancel(self,signum):
        # The genuine helper handler records the signal. No OS signal is sent.
        with self.budget.defer():
            self.budget._handler(signum,None)

    @contextmanager
    def closing(self):
        with self.env["terminal_closure"](self.state),self.budget:
            with self.budget.finalizing():
                with redirect_stdout(self.stdout):
                    yield

    def publish(self):
        self.env["publish_terminal"](self.state,self.env["save"])

    def exit_code(self):
        return self.env["terminal_exit"](self.state)

    def assert_unaccepted(self):
        self.assertEqual(self.exit_code(),1)
        self.assertEqual(self.state["result"]["status"],"FAILED")
        self.assertFalse((self.output/"result.original.json").exists())

    def test_success_keeps_original_descriptor_and_durable_result(self):
        actual_fsync=os.fsync
        with mock.patch.object(os,"fsync",wraps=actual_fsync) as fsync:
            with self.closing():
                self.publish()
        self.assertEqual(self.exit_code(),0)
        raw=(self.output/"result.original.json").read_bytes()
        self.assertEqual(json.loads(raw)["status"],"PASS")
        self.assertEqual(json.loads(self.stdout.getvalue()),{"path":"result.original.json",
            "bytes":len(raw),"sha256":hashlib.sha256(raw).hexdigest()})
        self.assertGreaterEqual(fsync.call_count,3)
        observation=json.loads((self.output/"terminal-retention.original.json").read_bytes())
        self.assertFalse(observation["acceptedResultClaim"])
        self.assertFalse((self.output/"result.provisional-unaccepted.original.json").exists())
        self.assertEqual(self.signals.timer,(0,0.0))
        self.assertTrue(all(h==signal.SIG_DFL for h in self.signals.handlers.values()))

    def test_original_producer_failure_stays_failure(self):
        self.state["result"]["status"]="FAILED"
        self.state["result"]["error"]={"type":"SyntheticProducerFailure"}
        with self.closing():
            self.publish()
        self.assertEqual(self.exit_code(),1)
        self.assertEqual(json.loads((self.output/"result.original.json").read_bytes())["status"],"FAILED")

    def test_cancellation_before_provisional_write_never_promotes(self):
        for signum in (signal.SIGINT,signal.SIGTERM):
            with self.subTest(signal=signum):
                self.setUp()
                with self.closing():
                    self.cancel(signum)
                    self.publish()
                self.assert_unaccepted()
                self.assertTrue((self.output/"result.provisional-unaccepted.original.json").is_file())

    def test_cancellation_after_first_snapshot_during_provisional_fsync(self):
        for signum in (signal.SIGINT,signal.SIGTERM):
            with self.subTest(signal=signum):
                self.setUp()
                original=os.fsync
                def sync(fd):
                    original(fd)
                    self.cancel(signum)
                with mock.patch.object(os,"fsync",side_effect=sync),self.closing():
                    self.publish()
                self.assert_unaccepted()

    def test_cancellation_after_retention_observation_never_promotes(self):
        for signum in (signal.SIGINT,signal.SIGTERM):
            with self.subTest(signal=signum):
                self.setUp()
                original=self.env["save"]
                def save(name,value):
                    pin=original(name,value)
                    if name=="terminal-retention.original.json":
                        self.cancel(signum)
                    return pin
                self.env["save"]=save
                with self.closing():
                    self.publish()
                self.assert_unaccepted()

    def test_cancellation_after_promotion_demotes_original(self):
        for signum in (signal.SIGINT,signal.SIGTERM):
            with self.subTest(signal=signum):
                self.setUp()
                original=Path.rename
                def rename(path,target):
                    moved=original(path,target)
                    if Path(target).name=="result.original.json":
                        self.cancel(signum)
                    return moved
                with mock.patch.object(Path,"rename",new=rename),self.closing():
                    self.publish()
                self.assert_unaccepted()
                self.assertTrue((self.output/"result.terminal-unaccepted.original.json").is_file())
                reported=json.loads(self.stdout.getvalue())["unacceptedResult"]
                retained=self.output/reported["path"]
                self.assertEqual(reported["path"],"result.terminal-unaccepted.original.json")
                self.assertEqual(reported["bytes"],retained.stat().st_size)
                self.assertEqual(reported["sha256"],hashlib.sha256(retained.read_bytes()).hexdigest())

    def test_cancellation_during_stdout_flush_demotes_original(self):
        for signum in (signal.SIGINT,signal.SIGTERM):
            with self.subTest(signal=signum):
                self.setUp()
                self.stdout=HookedOutput(flush_hook=lambda:self.cancel(signum))
                with self.closing():
                    self.publish()
                self.assert_unaccepted()

    def test_helper_context_exit_latch_is_observed_after_cleanup(self):
        for signum in (signal.SIGINT,signal.SIGTERM):
            with self.subTest(signal=signum):
                self.setUp()
                self.signals.after_disarm=lambda:self.cancel(signum)
                with self.closing():
                    self.publish()
                self.assert_unaccepted()
                self.assertTrue(all(h==signal.SIG_DFL for h in self.signals.handlers.values()))

    def test_final_exit_decision_rechecks_cancellation_after_context(self):
        for signum in (signal.SIGINT,signal.SIGTERM):
            with self.subTest(signal=signum):
                self.setUp()
                with self.closing():
                    self.publish()
                self.cancel(signum)
                self.assert_unaccepted()

    def test_helper_context_cleanup_exception_demotes_original(self):
        def fail():
            raise OSError("synthetic helper context cleanup failure")
        self.signals.after_disarm=fail
        with self.assertRaisesRegex(OSError,"synthetic helper context cleanup failure"):
            with self.closing():
                self.publish()
        self.assert_unaccepted()

    def test_helper_context_cleanup_delay_cannot_outlive_deadline(self):
        self.signals.after_disarm=lambda:self.clock.__setitem__(0,self.budget.deadline)
        with self.closing():
            self.publish()
        self.assert_unaccepted()

    def test_deadline_before_terminal_write_does_not_promote(self):
        with self.closing():
            self.clock[0]=self.budget.deadline
            self.publish()
        self.assert_unaccepted()

    def test_deadline_during_provisional_fsync_does_not_promote(self):
        original=os.fsync
        def sync(fd):
            original(fd)
            self.clock[0]=self.budget.deadline
        with mock.patch.object(os,"fsync",side_effect=sync),self.closing():
            self.publish()
        self.assert_unaccepted()

    def test_stdout_flush_delay_cannot_outlive_original_deadline(self):
        self.stdout=HookedOutput(flush_hook=lambda:self.clock.__setitem__(0,self.budget.deadline))
        with self.closing():
            self.publish()
        self.assert_unaccepted()

    def test_alarm_latched_during_promotion_demotes_original(self):
        original=Path.rename
        def rename(path,target):
            moved=original(path,target)
            if Path(target).name=="result.original.json":
                self.cancel(signal.SIGALRM)
            return moved
        with mock.patch.object(Path,"rename",new=rename),self.closing():
            self.publish()
        self.assertTrue(self.budget.alarm_fired)
        self.assert_unaccepted()

    def test_stdout_write_exception_demotes_already_promoted_original(self):
        def fail():
            raise BrokenPipeError("synthetic stdout failure")
        self.stdout=HookedOutput(write_hook=fail)
        with self.assertRaisesRegex(BrokenPipeError,"synthetic stdout failure"):
            with self.closing():
                self.publish()
        self.assert_unaccepted()

    def test_stdout_flush_exception_demotes_already_promoted_original(self):
        def fail():
            raise OSError("synthetic flush failure")
        self.stdout=HookedOutput(flush_hook=fail)
        with self.assertRaisesRegex(OSError,"synthetic flush failure"):
            with self.closing():
                self.publish()
        self.assert_unaccepted()

    def test_promotion_directory_fsync_exception_demotes_original(self):
        original=os.fsync
        failed=[False]
        def sync(fd):
            if stat.S_ISDIR(os.fstat(fd).st_mode) and not failed[0]:
                failed[0]=True
                raise OSError("synthetic directory fsync failure")
            return original(fd)
        with self.assertRaisesRegex(OSError,"synthetic directory fsync failure"):
            with mock.patch.object(os,"fsync",side_effect=sync),self.closing():
                self.publish()
        self.assert_unaccepted()

    def test_existing_accepted_original_is_never_overwritten_or_demoted(self):
        old=b"existing unrelated original\n"
        (self.output/"result.original.json").write_bytes(old)
        with self.assertRaisesRegex(RuntimeError,"LIVE_TERMINAL_NAMESPACE"):
            with self.closing():
                self.publish()
        self.assertEqual(self.exit_code(),1)
        self.assertEqual((self.output/"result.original.json").read_bytes(),old)

    def test_existing_demotion_path_is_never_overwritten(self):
        with self.closing():
            self.publish()
        old=b"existing unrelated late original\n"
        (self.output/"result.terminal-unaccepted.original.json").write_bytes(old)
        self.cancel(signal.SIGTERM)
        with self.assertRaisesRegex(RuntimeError,"LIVE_TERMINAL_DEMOTION_NAMESPACE"):
            self.exit_code()
        self.assertEqual((self.output/"result.terminal-unaccepted.original.json").read_bytes(),old)
        self.assertFalse(self.state["retained"])

    def test_replaced_accepted_inode_is_not_treated_as_our_original(self):
        with self.closing():
            self.publish()
        accepted=self.output/"result.original.json"
        raw=accepted.read_bytes()
        accepted.rename(self.output/"owned-original-preserved.json")
        accepted.write_bytes(raw)
        self.cancel(signal.SIGINT)
        with self.assertRaisesRegex(RuntimeError,"LIVE_TERMINAL_ORIGINAL_CHANGED"):
            self.exit_code()
        self.assertEqual(accepted.read_bytes(),raw)
        self.assertFalse(self.state["retained"])

    def test_live_alarm_interrupts_provisional_fsync(self):
        original=os.fsync
        fired=[False]
        def sync(fd):
            original(fd)
            if not fired[0] and stat.S_ISREG(os.fstat(fd).st_mode):
                fired[0]=True
                self.assertEqual(self.budget._deferred,0)
                # No defer fixture: the actual helper handler must throw here.
                self.budget._handler(signal.SIGALRM,None)
        with self.assertRaisesRegex(self.OwnerAbort,"WHOLE_OWNER_DEADLINE"):
            with mock.patch.object(os,"fsync",side_effect=sync),self.closing():
                self.publish()
        self.assertTrue(fired[0])
        self.assert_unaccepted()
        self.assertTrue((self.output/"result.provisional-unaccepted.original.json").is_file())

    def test_live_alarm_interrupts_promotion_directory_fsync(self):
        original=os.fsync
        fired=[False]
        def sync(fd):
            if not fired[0] and stat.S_ISDIR(os.fstat(fd).st_mode):
                fired[0]=True
                self.assertEqual(self.budget._deferred,0)
                self.budget._handler(signal.SIGALRM,None)
            return original(fd)
        with self.assertRaisesRegex(self.OwnerAbort,"WHOLE_OWNER_DEADLINE"):
            with mock.patch.object(os,"fsync",side_effect=sync),self.closing():
                self.publish()
        self.assertTrue(fired[0])
        self.assert_unaccepted()
        self.assertTrue((self.output/"result.terminal-unaccepted.original.json").is_file())

    def test_live_alarm_interrupts_demotion_read(self):
        original=self.env["read"]
        fired=[False]
        def read(path,maximum,budget=None):
            if not fired[0] and Path(path).name=="result.original.json":
                fired[0]=True
                self.assertEqual(self.budget._deferred,0)
                self.budget._handler(signal.SIGALRM,None)
            return original(path,maximum,budget)
        self.env["read"]=read
        self.stdout=HookedOutput(flush_hook=lambda:self.cancel(signal.SIGTERM))
        with self.assertRaisesRegex(self.OwnerAbort,"WHOLE_OWNER_DEADLINE"):
            with self.closing():
                self.publish()
        self.assertTrue(fired[0])
        self.assert_unaccepted()

    def test_live_alarm_interrupts_demotion_directory_fsync(self):
        original=os.fsync
        fired=[False]
        def sync(fd):
            if not fired[0] and stat.S_ISDIR(os.fstat(fd).st_mode) and (self.output/"result.terminal-unaccepted.original.json").exists():
                fired[0]=True
                self.assertEqual(self.budget._deferred,0)
                self.budget._handler(signal.SIGALRM,None)
            return original(fd)
        self.stdout=HookedOutput(flush_hook=lambda:self.cancel(signal.SIGINT))
        with self.assertRaisesRegex(self.OwnerAbort,"WHOLE_OWNER_DEADLINE"):
            with mock.patch.object(os,"fsync",side_effect=sync),self.closing():
                self.publish()
        self.assertTrue(fired[0])
        self.assert_unaccepted()

    def test_original_control_size_bound_still_precedes_promotion(self):
        self.state["result"]["oversizeSyntheticValue"]="x"*self.env["PROFILE"]["controlBytes"]
        with self.assertRaisesRegex(RuntimeError,"LIVE_CONTROL_BOUND"):
            with self.closing():
                self.publish()
        self.assert_unaccepted()
        self.assertFalse((self.output/"result.provisional-unaccepted.original.json").exists())

    def test_preflight_exception_without_output_is_not_masked(self):
        self.state["budget"]=None
        self.state["output"]=None
        with self.assertRaisesRegex(ValueError,"synthetic preflight refusal"):
            with self.env["terminal_closure"](self.state):
                raise ValueError("synthetic preflight refusal")
        self.assertEqual(self.exit_code(),1)
        self.assertEqual(list(self.output.iterdir()),[])


if __name__=="__main__":
    unittest.main()
