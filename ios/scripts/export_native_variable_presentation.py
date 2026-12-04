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

PIN = "3c8e19cb2c331d0572394fcbd3a1b385dfaaf3a3"
INPUT_SHA256 = {'value.ts': '952c6b2a0414b7433ff3353f35e3bcab02c8d0ea3bc3ef77fca04d6b464e3cd3', 'render.ts': '277ed6b39be0556f32b09018dc55ab4c6ae902855c31eaed8a21135f8621f082'}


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
