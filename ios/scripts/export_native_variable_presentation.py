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

PIN = "692c5938261b72a18617f02165b6d878407a8cba"
INPUT_SHA256 = {'render.ts': '1ce81df44856438f706cd6e2b294230f52a940fda4d3e37456083711902a36b7', 'value.ts': '15437f781dec8c62ab3235e32277c04669aeb0593555f1c2a6dd0a37fdd7d630'}


def extract(value, render):
    coercions = re.search(r"export const contentItemTypes\s*=\s*(\{.*?\});", render, re.S)
    globals_decl = re.search(r"const globals\s*=\s*\[(.*?)\];", value, re.S)
    icons = re.search(r"function globalIcon\(.*?\)\s*\{(.*?)\n\}", value, re.S)
    label = re.search(r"switch \(type\)\s*\{(.*?)\n        \}\n        if \(globals\.includes\(type\)\)", value, re.S)
    if not all([coercions, globals_decl, icons, label]):
        raise ValueError("Unsupported preview variable metadata declarations")
    types = json.loads(re.sub(r",\s*}", "}", coercions.group(1)))
    global_names = re.findall(r"'([^']+)'", globals_decl.group(1))
    icon_map = dict(re.findall(r"case\s*'([^']+)':\s*return\s*'([^']+)';", icons.group(1)))
    labels = dict(re.findall(r"case\s*'([^']+)':\s*varName\s*=\s*['\"]([^'\"]+)['\"]", label.group(1)))
    if set(global_names) != set(icon_map) or len(types) < 15 or set(labels) != {"DeviceDetails", "ExtensionInput", "CurrentDate", "Ask"}:
        raise ValueError("Unexpected metadata coverage")
    # The current renderer selects ExtensionInput by type. Preserve the original
    # native ShortcutInput alias using that same shared label, not a second catalog.
    labels["ShortcutInput"] = labels["ExtensionInput"]
    return {"version": 1, "source": "davidpovarsky/preview-shortcut@" + PIN,
            "coercions": types, "globalIcons": icon_map, "globalLabels": labels}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("value", type=Path)
    parser.add_argument("render", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    value, render = args.value.read_bytes(), args.render.read_bytes()
    observed = {"value.ts": hashlib.sha256(value).hexdigest(),
                "render.ts": hashlib.sha256(render).hexdigest()}
    if observed != INPUT_SHA256:
        raise ValueError("PINNED_VARIABLE_PRESENTATION_INPUT_CHANGED")
    data = extract(value.decode("utf-8"), render.decode("utf-8"))
    data["inputSHA256"] = observed
    with args.output.open("x", encoding="utf-8") as stream:
        stream.write(json.dumps(data, sort_keys=True, indent=2) + "\n")


if __name__ == "__main__":
    main()
