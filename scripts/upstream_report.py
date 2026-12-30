#!/usr/bin/env python3
"""Report upstream Cherri commits that are newer than our newest vendored version.

Read-only by design: it fetches one ref and writes a report. It never merges,
commits or pushes. See docs/FORK_DECISIONS.md for why.

The baseline is the upstream commit that compat/README.md records for the newest
compat/cherri-X.Y directory. The merge base is not usable: commit 072c4911 moved
it to c50f7fca although the root lacks most of that content, so
HEAD..upstream/main undercounts.
"""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import unicodedata

UPSTREAM = "electrikmilk/cherri"
UPSTREAM_REF = "refs/remotes/upstream/main"
TITLE = "Upstream Cherri has commits newer than the vendored version"
MAX_COMMITS = 50
MAX_FILES = 60
MAX_TEXT = 120


class ReportError(Exception):
    pass


def git(*args):
    # stderr is inherited so that git's own reason reaches the run log.
    done = subprocess.run(["git", *args], stdout=subprocess.PIPE)
    if done.returncode:
        raise ReportError(f"git {args[0]} failed with exit code {done.returncode}")
    return done.stdout.decode("utf-8", "replace")


def gh(path, *args, payload=None):
    # Always a full repos/OWNER/NAME path: in a fork, gh defaults to the parent.
    command = ["gh", "api", path, *args]
    data = None
    if payload is not None:
        command += ["--input", "-"]
        data = json.dumps(payload).encode()
    done = subprocess.run(command, input=data, stdout=subprocess.PIPE)
    if done.returncode:
        raise ReportError(f"gh api {path} failed with exit code {done.returncode}")
    return json.loads(done.stdout)


def read_baseline(root):
    """Return (version, commit) of the newest vendored official version."""
    versions = [
        match[1]
        for path in (root / "compat").glob("cherri-*")
        if path.is_dir() and (match := re.fullmatch(r"cherri-(\d+(?:\.\d+)*)", path.name))
    ]
    if not versions:
        raise ReportError("no vendored version found: compat/cherri-X.Y is missing")
    newest = max(versions, key=lambda v: tuple(map(int, v.split("."))))
    readme = root / "compat" / "README.md"
    text = readme.read_text(encoding="utf-8") if readme.is_file() else ""
    commits = set(re.findall(
        rf"compat/cherri-{re.escape(newest)}\s+is\s+{UPSTREAM}\s+([0-9a-f]{{40}})\b", text))
    if len(commits) != 1:
        raise ReportError(
            f"compat/README.md must record exactly one baseline for {newest}, found {len(commits)}. "
            f"Expected: 'compat/cherri-{newest} is {UPSTREAM} <40-digit commit>'")
    return newest, commits.pop()


def is_core(path):
    """True for files that decide what upstream compiles, not tests or docs."""
    if path.startswith("actions/"):
        return True
    if "/" in path or path.endswith("_test.go"):
        return False
    return path in ("go.mod", "go.sum") or path.endswith((".go", ".cherri", ".tsv"))


def inert(text):
    """Render untrusted upstream text as a code span that cannot notify anyone.

    GitHub ignores @mentions and #references in code spans. The zero-width spaces
    keep them broken even if the text is later copied out of the span.
    """
    text = "".join(" " if unicodedata.category(c)[0] == "C" or c in "\u2028\u2029" else c
                   for c in text)
    text = " ".join(text.replace("`", "'").split()) or "(empty)"
    if len(text) > MAX_TEXT:
        text = text[:MAX_TEXT - 3] + "..."
    return "`" + text.replace("@", "@\u200b").replace("#", "#\u200b") + "`"


def capped(lines, limit, more):
    extra = len(lines) - limit
    return lines[:limit] + ([f"- ... and {extra} more {more}"] if extra > 0 else [])


def latest_release(url):
    tags = re.findall(r"refs/tags/(v\d+\.\d+\.\d+)$",
                      git("ls-remote", "--tags", "--refs", url), re.MULTILINE)
    return max(tags, key=lambda t: tuple(map(int, t[1:].split("."))), default="none")


def build_report(version, baseline, head, release):
    span = f"{baseline}..{head}"
    commits = [line.split(" ", 2) for line in
               git("log", "--format=%H %cs %s", span).split("\n") if line]
    changed = [p for p in git("diff", "--name-only", "--no-renames", "-z",
                              baseline, head).split("\0") if p]
    core = [p for p in changed if is_core(p)]
    web = f"https://github.com/{UPSTREAM}"
    return "\n".join([
        f"**{len(commits)}** upstream commits are newer than the newest vendored version.",
        "",
        "| | |",
        "| --- | --- |",
        f"| Baseline | `compat/cherri-{version}` = [`{baseline[:12]}`]({web}/commit/{baseline}) |",
        f"| Upstream head | [`{head[:12]}`]({web}/commit/{head}) |",
        f"| Latest release tag | `{release}` |",
        f"| Changed files | {len(changed)}, of which {len(core)} compiler core |",
        "",
        f"[Compare]({web}/compare/{baseline}...{head})",
        "",
        "### Changed compiler core files",
        "",
        *(capped([f"- {inert(p)}" for p in core], MAX_FILES, "files") or ["None."]),
        "",
        "### Commits, newest first",
        "",
        *capped([f"- [`{sha[:10]}`]({web}/commit/{sha}) {date} {inert(title)}"
                 for sha, date, title in commits], MAX_COMMITS, "commits"),
        "",
        "Do not merge upstream into the root. Vendor a release under `compat/` or port "
        "selected fixes by hand; see `docs/FORK_DECISIONS.md`.",
        "",
    ])


def update_issue(repo, baseline, head, report):
    """Keep one tracking issue in repo and return a line describing the result."""
    if repo.lower() == UPSTREAM:
        raise ReportError("refusing to write issues to the upstream repository")
    if not gh(f"repos/{repo}")["has_issues"]:
        return f"Issues are disabled on `{repo}`, so this summary is the only report."
    # Only issues the workflow itself opened: anyone can copy the marker.
    pages = gh(f"repos/{repo}/issues?state=all&per_page=100&creator=github-actions%5Bbot%5D",
               "--paginate", "--slurp")
    marker = "<!-- cherri-upstream-report "
    ours = [issue for page in pages for issue in page
            if "pull_request" not in issue and (issue["body"] or "").startswith(marker)]
    stamp = f"{marker}{baseline}..{head} -->"
    fields = {"title": TITLE, "body": f"{stamp}\n{report}"}
    if not ours:
        number = gh(f"repos/{repo}/issues", "-X", "POST", payload=fields)["number"]
        return f"Opened tracking issue {number}."
    # An open one first, then the oldest.
    issue = min(ours, key=lambda i: (i["state"] != "open", i["number"]))
    number = issue["number"]
    if issue["body"].startswith(stamp):
        return f"Tracking issue {number} already covers this upstream head."
    # Upstream moved, so an issue closed for an earlier head is reopened.
    gh(f"repos/{repo}/issues/{number}", "-X", "PATCH", payload={**fields, "state": "open"})
    return f"Updated tracking issue {number}."


def write_summary(text):
    path = os.environ.get("GITHUB_STEP_SUMMARY")
    if path:
        with open(path, "a", encoding="utf-8") as summary:
            summary.write(text + "\n")
    else:
        print(text)


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--issue-repo", metavar="OWNER/NAME",
                        help="keep a tracking issue here; without it, only write the summary")
    parser.add_argument("--upstream-url", default=f"https://github.com/{UPSTREAM}.git")
    args = parser.parse_args()

    version, baseline = read_baseline(Path(git("rev-parse", "--show-toplevel").rstrip("\n")))
    git("fetch", "--no-tags", "--no-write-fetch-head", "--no-auto-maintenance",
        args.upstream_url, f"+refs/heads/main:{UPSTREAM_REF}")
    head = git("rev-parse", "--verify", f"{UPSTREAM_REF}^{{commit}}").strip()
    if subprocess.run(["git", "merge-base", "--is-ancestor", baseline, head]).returncode:
        raise ReportError(f"baseline {baseline} of {version} is not in upstream main; "
                          "check compat/README.md")
    count = int(git("rev-list", "--count", f"{baseline}..{head}"))
    if count == 0:
        message = f"Nothing new upstream since compat/cherri-{version} ({baseline[:12]})."
        print(message)
        write_summary(message)
        return
    # The log gets no upstream text, which could contain workflow commands.
    print(f"{count} upstream commits since compat/cherri-{version} ({baseline[:12]}).")
    report = build_report(version, baseline, head, latest_release(args.upstream_url))
    write_summary(f"## Upstream Cherri report\n\n{report}")
    if args.issue_repo:
        write_summary(update_issue(args.issue_repo, baseline, head, report))


if __name__ == "__main__":
    try:
        main()
    except ReportError as error:
        print(f"::error title=Upstream report::{error}")
        sys.exit(1)
