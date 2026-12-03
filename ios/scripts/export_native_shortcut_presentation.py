#!/usr/bin/env python3
"""Reproduce native icon assets from the shared manifest and pinned MIT font.

Requires fonttools. Input: preview-shortcut's generated presentation directory
and the original framework7-icons@5.0.5 npm tarball (not a manually maintained map).
"""
import argparse
import base64
import hashlib
import io
import json
import re
import shutil
import tarfile
from pathlib import Path

from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.ttLib import TTFont

INTEGRITY = "bvHMLyujV9TFuudehd3ORZ/EvNp19Ir3ckVzYAOf3MkLymHba/9oHLsgopCh0x5UsrYZUpkrE+fd7ggj5y4wRw=="
MANIFEST_SHA = "e5d7c9b0350feff5af8524fdd9f82f7be8e88f59cb566c62b3e885093410c1bf"

def write_json(path, data):
    path.write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8", newline="\n")

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--presentation", required=True, type=Path)
    parser.add_argument("--icon-package", required=True, type=Path)
    parser.add_argument("--resources", default=Path(__file__).resolve().parents[1] / "CherriApp/Resources", type=Path)
    args = parser.parse_args()
    package = args.icon_package.read_bytes()
    if base64.b64encode(hashlib.sha512(package).digest()).decode() != INTEGRITY:
        raise ValueError("Framework7 package integrity mismatch")
    with tarfile.open(fileobj=io.BytesIO(package), mode="r:gz") as tar:
        fontbytes = tar.extractfile("package/fonts/Framework7Icons-Regular.ttf").read()
        licensebytes = tar.extractfile("package/LICENSE").read()
    manifestbytes = (args.presentation / "presentation.json").read_bytes()
    receiptbytes = (args.presentation / "presentation-receipt.json").read_bytes()
    receipt = json.loads(receiptbytes)
    if hashlib.sha256(manifestbytes).hexdigest() != MANIFEST_SHA or receipt["sha256"] != MANIFEST_SHA:
        raise ValueError("Pinned presentation integrity mismatch")
    manifest = json.loads(manifestbytes)
    if manifest["version"] != 1 or len(manifest["actions"]) != receipt["actionDescriptors"]:
        raise ValueError("Presentation schema mismatch")
    dest = args.resources / "ShortcutPresentation"
    dest.mkdir(parents=True, exist_ok=True)
    (dest / "presentation.json").write_bytes(manifestbytes)
    (dest / "presentation-receipt.json").write_bytes(receiptbytes)
    (dest / "Framework7Icons-LICENSE.txt").write_bytes(licensebytes)
    font = TTFont(io.BytesIO(fontbytes))
    reverse = {g: chr(c) for c, g in font.getBestCmap().items()}
    ligatures = {}
    for lookup in font["GSUB"].table.LookupList.Lookup:
        for subtable in lookup.SubTable:
            for first, items in getattr(subtable, "ligatures", {}).items():
                for item in items:
                    try:
                        word = "".join(reverse[x] for x in [first] + item.Component)
                    except KeyError:
                        continue
                    ligatures[word] = item.LigGlyph
    glyphs = font.getGlyphSet()
    generated, missing = [], []
    icons = {v.get("icon", "") for v in list(manifest["actions"].values()) + [manifest["defaultHeader"]]}
    for icon in sorted(icons):
        if not icon:
            continue
        glyph = ligatures.get(icon)
        if not glyph or not re.fullmatch(r"[a-zA-Z0-9_.-]+", icon):
            missing.append(icon)
            continue
        pen, bounds = SVGPathPen(glyphs), BoundsPen(glyphs)
        glyphs[glyph].draw(pen)
        glyphs[glyph].draw(bounds)
        if not bounds.bounds:
            missing.append(icon)
            continue
        x0, y0, x1, y1 = bounds.bounds
        side = max(x1-x0, y1-y0)*1.12
        if side <= 0:
            missing.append(icon)
            continue
        cx, cy = (x0+x1)/2, (y0+y1)/2
        d = args.resources / "Assets.xcassets" / f"cherri-icon-{icon}.imageset"
        d.mkdir(parents=True, exist_ok=True)
        svg = f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{cx-side/2:.4f} {-cy-side/2:.4f} {side:.4f} {side:.4f}"><path fill="#000000" transform="scale(1,-1)" d="{pen.getCommands()}"/></svg>\n'
        (d / "icon.svg").write_text(svg, encoding="utf-8", newline="\n")
        write_json(d / "Contents.json", {"images":[{"filename":"icon.svg","idiom":"universal"}],"info":{"author":"xcode","version":1},"properties":{"preserves-vector-representation":True,"template-rendering-intent":"template"}})
        generated.append(icon)
    write_json(dest / "icons.json", {"source":"framework7-icons@5.0.5","fontSHA256":hashlib.sha256(fontbytes).hexdigest(),"generated":generated,"unresolved":missing})
    print(f"{len(manifest['actions'])} descriptors, {len(generated)} icons, unresolved: {missing}")

if __name__ == "__main__":
    main()
