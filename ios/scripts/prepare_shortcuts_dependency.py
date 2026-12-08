#!/usr/bin/env python3
"""Prepare the original SwiftShortcuts flow card with Cherri's audited extension."""
from __future__ import annotations

import argparse
import json
import re
import subprocess
from pathlib import Path

from prepare_editor_dependency import PatchError, apply_patch


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--checkouts", type=Path)
    parser.add_argument("--checkout", type=Path)
    parser.add_argument("--check-only", action="store_true")
    parser.add_argument("--receipt", type=Path)
    args = parser.parse_args()
    ios = Path(__file__).resolve().parents[1]
    manifest = json.loads((ios / "DependencyPatches/SwiftShortcuts/action-block.json").read_text())
    project = (ios / "project.yml").read_text()
    if not re.search(r"^\s+revision:\s*" + re.escape(manifest["revision"]) + r"\s*$", project, re.M):
        raise PatchError("Project no longer pins the audited SwiftShortcuts revision")
    checkout = args.checkout
    if checkout is None:
        checkouts = args.checkouts or ios / ".build/SourcePackages/checkouts"
        matches = [path for path in checkouts.iterdir()
                   if path.is_dir() and path.name.lower() == "swiftshortcuts"]
        if len(matches) != 1:
            raise PatchError("Resolve Swift packages first; exactly one pinned SwiftShortcuts checkout is required")
        checkout = matches[0]
    receipt = apply_patch(checkout, manifest, check_only=args.check_only,
                          allowed_prefix="Sources/SwiftShortcuts/")
    output = json.dumps(receipt, indent=2) + "\n"
    if args.receipt:
        args.receipt.parent.mkdir(parents=True, exist_ok=True)
        args.receipt.write_text(output, encoding="utf-8", newline="\n")
    print(output, end="")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (PatchError, OSError, subprocess.CalledProcessError) as error:
        raise SystemExit(f"SwiftShortcuts dependency verification failed: {error}")
