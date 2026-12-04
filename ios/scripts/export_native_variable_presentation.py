#!/usr/bin/env python3
"""Generate the native variable label/icon metadata from the pinned preview source.

No separately maintained action, global-variable, or content-type catalog.
Input files are the original preview-shortcut src/value.ts and src/render.ts.
The extractor fails closed if the upstream declarations change shape.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re

PIN = "42ee7656e0cc07b00a097ff4d17d90c8eb8b6efd"


def extract(value, render):
    coercions = re.search(r"export const contentItemTypes\s*=\s*(\{.*?\});", render, re.S)
    globals_decl = re.search(r"const globals\s*=\s*\[(.*?)\];", value, re.S)
    icons = re.search(r"function globalIcon\(.*?\)\s*\{(.*?)\n\}", value, re.S)
    label = re.search(r"switch \(varName\)\s*\{(.*?)\n\s*\}", value, re.S)
    if not all([coercions, globals_decl, icons, label]):
        raise ValueError("Unsupported preview variable metadata declarations")
    types = json.loads(re.sub(r",\s*}", "}", coercions.group(1)))
    global_names = re.findall(r"'([^']+)'", globals_decl.group(1))
    icon_map = dict(re.findall(r"case\s*'([^']+)':\s*return\s*'([^']+)';", icons.group(1)))
    labels = dict(re.findall(r"case\s*'([^']+)':\s*varName\s*=\s*['\"]([^'\"]+)['\"]", label.group(1)))
    if set(global_names) != set(icon_map) or len(types) < 15 or len(labels) < 4:
        raise ValueError("Unexpected metadata coverage")
    # renderInlineRef derives ExtensionInput's label from this original alias.
    if "ShortcutInput" in labels:
        labels["ExtensionInput"] = labels["ShortcutInput"]
    return {"version": 1, "source": "davidpovarsky/preview-shortcut@" + PIN,
            "coercions": types, "globalIcons": icon_map, "globalLabels": labels}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("value", type=Path)
    parser.add_argument("render", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    value, render = args.value.read_bytes(), args.render.read_bytes()
    data = extract(value.decode("utf-8"), render.decode("utf-8"))
    data["inputSHA256"] = {"value.ts": hashlib.sha256(value).hexdigest(),
                           "render.ts": hashlib.sha256(render).hexdigest()}
    args.output.write_text(json.dumps(data, sort_keys=True, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
