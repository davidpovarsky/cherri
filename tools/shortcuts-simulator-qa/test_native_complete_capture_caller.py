"""Causal caller-only controls for the authenticated current capture helper."""
import errno,io,os,pwd,types,unittest
from unittest import mock
import native_complete_case_job as job
import native_complete_harness_build as harness
import native_complete_sentinel_launcher as launcher
import project_prerequisite_observation as capture
class CurrentCaptureCallerTests(unittest.TestCase):
 def test_all_declared_outer_caps_fit_unchanged_helper(self):
  self.assertEqual(capture.STREAM_LIMIT,2*1024**2)
  self.assertTrue(all(p["streamBytesPerChannel"]==capture.STREAM_LIMIT for p in job.PROFILES.values()))
  self.assertEqual(job.SOURCE_HELPER_SHA256,"65148ffb9d2df8fd83c2887d1e56060d96ff2e7a978b9718753b74ab6ffdc24e")
  self.assertEqual(harness.HELPERS["tools/shortcuts-simulator-qa/project_prerequisite_observation.py"],job.SOURCE_HELPER_SHA256)
 def test_prior_16mib_value_rejects_before_child(self):
  with mock.patch.object(capture.subprocess,"Popen",side_effect=AssertionError("NO_CHILD")) as launch:
   with self.assertRaisesRegex(capture.Rejected,"STREAM_LIMIT"):
    capture.capture(["forbidden"],1,output=io.BytesIO(),error_output=io.BytesIO(),hard_deadline=1,stream_limit=16*1024**2)
   launch.assert_not_called()
 def test_current_2mib_passes_stream_guard_with_no_child_for_expired_deadline(self):
  with mock.patch.object(capture.subprocess,"Popen",side_effect=AssertionError("NO_CHILD")) as launch:
   row,_=capture.capture(["forbidden"],0,output=io.BytesIO(),error_output=io.BytesIO(),hard_deadline=0,stream_limit=job.PROFILES["case"]["streamBytesPerChannel"])
   self.assertEqual(row["result"],"DEADLINE_EXHAUSTED");launch.assert_not_called()
 def account(self):
  return types.SimpleNamespace(pw_uid=501,pw_gid=20,pw_dir="/Users/m1")
 def test_actual_sudo_identity_drops_in_order_and_sets_real_home(self):
  state={"uid":0,"gid":0};calls=[]
  def groups(user,gid):calls.append(("initgroups",user,gid))
  def gid(value):calls.append(("setgid",value));state["gid"]=value
  def uid(value):calls.append(("setuid",value));state["uid"]=value
  with mock.patch.object(launcher.sys,"platform","darwin"),mock.patch.object(launcher.pwd,"getpwnam",return_value=self.account()),mock.patch.object(launcher.os,"getuid",side_effect=lambda:state["uid"]),mock.patch.object(launcher.os,"geteuid",side_effect=lambda:state["uid"]),mock.patch.object(launcher.os,"getgid",side_effect=lambda:state["gid"]),mock.patch.object(launcher.os,"getegid",side_effect=lambda:state["gid"]),mock.patch.object(launcher.os,"initgroups",side_effect=groups),mock.patch.object(launcher.os,"setgid",side_effect=gid),mock.patch.object(launcher.os,"setuid",side_effect=uid),mock.patch.dict(launcher.os.environ,{"HOME":"/var/root","USER":"root","LOGNAME":"root"}):
   launcher.drop_to_mac_owner()
   self.assertEqual(calls,[("initgroups","m1",20),("setgid",20),("setuid",501)])
   self.assertEqual(launcher.os.environ["HOME"],"/Users/m1")
   self.assertEqual(launcher.os.environ["USER"],"m1")
 def test_existing_501_never_attempts_privileged_drop(self):
  with mock.patch.object(launcher.sys,"platform","darwin"),mock.patch.object(launcher.pwd,"getpwnam",return_value=self.account()),mock.patch.object(launcher.os,"getuid",return_value=501),mock.patch.object(launcher.os,"geteuid",return_value=501),mock.patch.object(launcher.os,"getgid",return_value=20),mock.patch.object(launcher.os,"getegid",return_value=20),mock.patch.object(launcher.os,"initgroups",side_effect=AssertionError("NO_DROP")),mock.patch.object(launcher.os,"setuid",side_effect=AssertionError("NO_DROP")),mock.patch.dict(launcher.os.environ,clear=False):
   launcher.drop_to_mac_owner()
 def test_foreign_account_or_failed_drop_is_rejected(self):
  for identity in ((502,502),(0,501)):
   with mock.patch.object(launcher.sys,"platform","darwin"),mock.patch.object(launcher.pwd,"getpwnam",return_value=self.account()),mock.patch.object(launcher.os,"getuid",return_value=identity[0]),mock.patch.object(launcher.os,"geteuid",return_value=identity[1]),mock.patch.object(launcher.os,"initgroups",side_effect=AssertionError("NO_DROP")):
    with self.assertRaisesRegex(ValueError,"AUTHORIZED_LAUNCH_IDENTITY"):launcher.drop_to_mac_owner()
  with mock.patch.object(launcher.sys,"platform","darwin"),mock.patch.object(launcher.pwd,"getpwnam",return_value=self.account()),mock.patch.object(launcher.os,"getuid",return_value=0),mock.patch.object(launcher.os,"geteuid",return_value=0),mock.patch.object(launcher.os,"getgid",return_value=0),mock.patch.object(launcher.os,"getegid",return_value=0),mock.patch.object(launcher.os,"initgroups"),mock.patch.object(launcher.os,"setgid"),mock.patch.object(launcher.os,"setuid"):
   with self.assertRaisesRegex(ValueError,"ACTUAL_MAC_OWNER"):launcher.drop_to_mac_owner()
if __name__=="__main__":unittest.main()
