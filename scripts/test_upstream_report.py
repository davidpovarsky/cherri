#!/usr/bin/env python3
"""Offline tests: a local upstream repository and a fake gh that records calls."""
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import unittest

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import upstream_report

FORK = "davidpovarsky/cherri"
EVIL = "@octocat fixes #1 GH-2 `x` $(touch pwned) ${{ github.token }} <!-- | ::error::x \u202e"
FAKE_GH = """#!/usr/bin/env python3
import json, os, sys
path, args = sys.argv[2], sys.argv[3:]
state = json.load(open(os.environ["GH_STATE"]))
body = json.load(sys.stdin) if "--input" in args else None
method = args[args.index("-X") + 1] if "-X" in args else "GET"
state["calls"].append([method, path, body])
if method == "POST":
    out = {"number": 7}
elif method == "PATCH":
    out = {}
elif "/issues?" in path:
    out = [state["issues"]]
else:
    out = {"has_issues": state["has_issues"]}
json.dump(state, open(os.environ["GH_STATE"], "w"))
print(json.dumps(out))
"""


class UpstreamReportTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.temp = Path(temp.name)
        self.env = {
            "PATH": f"{self.temp / 'bin'}{os.pathsep}{os.environ['PATH']}",
            "HOME": str(self.temp),
            "GIT_CONFIG_NOSYSTEM": "1",
            "GH_STATE": str(self.temp / "gh.json"),
            "GITHUB_STEP_SUMMARY": str(self.temp / "summary.md"),
            **{f"GIT_{role}_{key}": value for role in ("AUTHOR", "COMMITTER")
               for key, value in (("NAME", "t"), ("EMAIL", "t@example.invalid"))},
        }
        (self.temp / "bin").mkdir()
        fake = self.temp / "bin" / "gh"
        fake.write_text(FAKE_GH)
        fake.chmod(0o755)
        self.set_gh()

        self.upstream = self.temp / "upstream"
        self.git(self.temp, "init", "-q", "-b", "main", str(self.upstream))
        self.old = self.commit("parser.go", "Release 2.4")
        self.new = self.commit("parser_test.go", "Release 3.0")
        self.git(self.upstream, "tag", "v3.0.0")
        self.git(self.upstream, "tag", "v10.0.0-beta")

        self.fork = self.temp / "fork"
        self.git(self.temp, "init", "-q", "-b", "main", str(self.fork))
        self.vendor({"2.4": self.old})

    def git(self, where, *args):
        return subprocess.run(["git", "-C", str(where), *args], env=self.env, check=True,
                              capture_output=True, text=True).stdout.strip()

    def commit(self, path, title):
        file = self.upstream / path
        file.parent.mkdir(exist_ok=True)
        file.write_text(title)
        self.git(self.upstream, "add", ".")
        self.git(self.upstream, "commit", "-q", "-m", title)
        return self.git(self.upstream, "rev-parse", "HEAD")

    def vendor(self, versions):
        for version in versions:
            (self.fork / "compat" / f"cherri-{version}").mkdir(parents=True, exist_ok=True)
            (self.fork / "compat" / f"cherri-{version}" / "go.mod").write_text("module cherri\n")
        (self.fork / "compat" / "README.md").write_text("".join(
            f"compat/cherri-{v} is electrikmilk/cherri {sha}\nwith its license.\n\n"
            for v, sha in versions.items() if sha))
        self.git(self.fork, "add", ".")
        self.git(self.fork, "commit", "-q", "-m", "Vendor")

    def set_gh(self, has_issues=True, issues=()):
        Path(self.env["GH_STATE"]).write_text(
            json.dumps({"has_issues": has_issues, "issues": list(issues), "calls": []}))

    def run_report(self, *args, url=None):
        summary = Path(self.env["GITHUB_STEP_SUMMARY"])
        summary.unlink(missing_ok=True)
        done = subprocess.run(
            [sys.executable, "-B", str(HERE / "upstream_report.py"), "--issue-repo", FORK,
             "--upstream-url", url or str(self.upstream), *args],
            cwd=self.fork, env=self.env, capture_output=True, text=True)
        calls = json.loads(Path(self.env["GH_STATE"]).read_text())["calls"]
        return done, summary.read_text() if summary.exists() else "", calls

    def writes(self, calls):
        return [call for call in calls if call[0] != "GET"]

    def test_reports_against_recorded_commit_and_opens_one_issue(self):
        self.commit("actions/web.cherri", "Add action")
        done, summary, calls = self.run_report()
        self.assertEqual(done.returncode, 0, done.stdout + done.stderr)
        self.assertIn("**2** upstream commits", summary)
        self.assertIn("`v3.0.0`", summary)
        self.assertIn("- `actions/web.cherri`", summary)
        self.assertNotIn("- `parser_test.go`", summary)
        [(method, path, body)] = self.writes(calls)
        self.assertEqual((method, path), ("POST", f"repos/{FORK}/issues"))
        self.assertIn("Release 3.0", body["body"])
        self.assertTrue(all(call[1].startswith(f"repos/{FORK}") for call in calls))

    def test_newest_version_wins_and_nothing_new_is_quiet(self):
        self.vendor({"2.4": self.old, "3.0": self.new})
        done, summary, calls = self.run_report()
        self.assertEqual(done.returncode, 0, done.stdout + done.stderr)
        self.assertEqual(summary.strip().count("\n"), 0)
        self.assertIn("Nothing new upstream since compat/cherri-3.0", summary)
        self.assertEqual(calls, [])

    def test_versions_compare_as_numbers(self):
        self.vendor({"9.0": self.old, "10.0": self.new})
        self.assertEqual(upstream_report.read_baseline(self.fork), ("10.0", self.new))

    def test_missing_baseline_fails(self):
        # The newest directory is unrecorded; falling back to 2.4 would mislead.
        self.vendor({"2.4": self.old, "3.0": None})
        done, summary, calls = self.run_report()
        self.assertEqual(done.returncode, 1)
        self.assertIn("::error", done.stdout)
        self.assertIn("3.0", done.stdout)
        self.assertEqual((summary, calls), ("", []))

    def test_baseline_outside_upstream_fails(self):
        self.vendor({"2.4": "1" * 40})
        done, _, calls = self.run_report()
        self.assertEqual(done.returncode, 1)
        self.assertIn("is not in upstream main", done.stdout)
        self.assertEqual(calls, [])

    def test_fetch_failure_fails(self):
        done, summary, calls = self.run_report(url=str(self.temp / "absent"))
        self.assertEqual(done.returncode, 1)
        self.assertIn("git fetch failed", done.stdout)
        self.assertEqual((summary, calls), ("", []))

    def test_untrusted_title_is_inert(self):
        self.commit("parser.go", EVIL)
        done, summary, calls = self.run_report()
        self.assertEqual(done.returncode, 0, done.stdout + done.stderr)
        self.assertNotIn("octocat", done.stdout)
        for text in (summary, self.writes(calls)[0][2]["body"]):
            [line] = [line for line in text.splitlines() if "octocat" in line]
            self.assertRegex(line, r"^- \[`\w{10}`\]\(\S+\) \S+ `[^`]+`$")
            self.assertNotRegex(line, r"@\w|#\d|\u202e")
        self.assertFalse((self.fork / "pwned").exists())

    def test_existing_issue_is_updated_and_never_duplicated(self):
        marker = "<!-- cherri-upstream-report "
        issues = [
            {"number": 2, "state": "open", "body": f"quoting {marker}"},
            {"number": 3, "state": "closed", "body": f"{marker}a..b -->\nold"},
            {"number": 4, "state": "open", "body": f"{marker}a..b -->\nold", "pull_request": {}},
            {"number": 5, "state": "open", "body": f"{marker}a..b -->\nold"},
            {"number": 6, "state": "open", "body": None},
        ]
        self.set_gh(issues=issues)
        _, summary, calls = self.run_report()
        [(method, path, body)] = self.writes(calls)
        self.assertEqual((method, path), ("PATCH", f"repos/{FORK}/issues/5"))
        self.assertEqual(body["state"], "open")
        self.assertIn("Updated tracking issue 5", summary)
        # The same head again changes nothing, even if the owner closed the issue.
        self.set_gh(issues=[{"number": 5, "state": "closed", "body": body["body"]}])
        done, _, calls = self.run_report()
        self.assertEqual(done.returncode, 0)
        self.assertEqual(self.writes(calls), [])

    def test_issues_disabled_leaves_summary_only(self):
        self.set_gh(has_issues=False)
        done, summary, calls = self.run_report()
        self.assertEqual(done.returncode, 0)
        self.assertIn("Issues are disabled", summary)
        self.assertEqual(self.writes(calls), [])

    def test_upstream_issues_are_refused(self):
        done, _, calls = self.run_report("--issue-repo", upstream_report.UPSTREAM)
        self.assertEqual(done.returncode, 1)
        self.assertEqual(calls, [])

    def test_only_the_upstream_ref_changes(self):
        def state():
            return (self.git(self.fork, "status", "--porcelain", "--ignored"),
                    self.git(self.fork, "rev-parse", "HEAD"),
                    (self.fork / ".git" / "config").read_text(),
                    self.git(self.fork, "for-each-ref"))
        before = state()
        self.run_report()
        after = state()
        self.assertEqual(before[:3], after[:3])
        added = set(after[3].splitlines()) - set(before[3].splitlines())
        self.assertEqual([line.split()[-1] for line in added], [upstream_report.UPSTREAM_REF])

    def test_this_repository_records_its_baseline(self):
        version, commit = upstream_report.read_baseline(HERE.parent)
        self.assertRegex(commit, r"^[0-9a-f]{40}$")

    def test_workflow_cannot_merge_or_push(self):
        # The old workflow merged upstream; see docs/FORK_DECISIONS.md.
        text = (HERE.parent / ".github/workflows/upstream-sync.yml").read_text()
        code = re.sub(r"(?m)^\s*#.*$", "", text)
        self.assertNotRegex(code, r"git (merge|push)|gh pr|contents: write|pull-requests:")


if __name__ == "__main__":
    unittest.main()
