#!/usr/bin/env python3
"""Author an original Cherri #ref for WordPress flat text CustomFields.

This emits source only. Original Cherri remains the sole shortcut compiler.
The emitted source must be compiled and verify_wordpress.py must accept its
original unsigned output. No account or provider operation is performed.
"""
from __future__ import annotations
import argparse
import base64
import json
from pathlib import Path
import re
import sys

MAX_BYTES = 1024 * 1024
MAX_FIELDS = 1024
EMPTY_NAME = "pureWordPressEmptyCustomFields"


def text_fields(fields):
    if type(fields) is not dict or len(fields) > MAX_FIELDS:
        raise ValueError("Expected a flat object with at most 1024 text fields")
    for key, value in fields.items():
        if type(key) is not str or type(value) is not str:
            raise ValueError("CustomFields keys and values must be literal text")
    def text(value):
        return {"WFSerializationType": "WFTextTokenString", "Value": {"string": value}}
    return {"WFSerializationType": "WFDictionaryFieldValue",
            "Value": {"WFDictionaryFieldValueItems": [
                {"WFItemType": 0, "WFKey": text(key), "WFValue": text(value)}
                for key, value in fields.items()
            ]}}


def encode_reference(name, fields):
    if type(name) is not str or not re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]{0,95}", name):
        raise ValueError("Reference name must be an ASCII identifier of at most 96 characters")
    if name == EMPTY_NAME:
        raise ValueError("The module already declares " + EMPTY_NAME)
    payload = json.dumps(text_fields(fields), ensure_ascii=False, separators=(",", ":")).encode("utf-8")
    if len(payload) > MAX_BYTES:
        raise ValueError("Encoded native fields exceed the 1 MiB source limit")
    return "#ref " + name + " " + base64.b64encode(payload).decode("ascii") + "\n"


def parse_fields(data):
    if type(data) is not bytes or len(data) > MAX_BYTES:
        raise ValueError("Input must be at most 1 MiB of UTF-8 JSON")
    def pairs(items):
        result = {}
        for key, value in items:
            if key in result:
                raise ValueError("Duplicate JSON field key")
            result[key] = value
        return result
    fields = json.loads(data.decode("utf-8"), object_pairs_hook=pairs)
    text_fields(fields)
    return fields


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("json", type=Path, help="An ordinary UTF-8 JSON object of literal text")
    parser.add_argument("--name", default="pureWordPressCustomFields")
    args = parser.parse_args()
    try:
        if args.json.is_symlink() or not args.json.is_file():
            raise ValueError("An ordinary JSON source file is required")
        with args.json.open("rb") as stream:
            fields = parse_fields(stream.read(MAX_BYTES + 1))
        sys.stdout.write(encode_reference(args.name, fields))
        return 0
    except (ValueError, OSError, UnicodeError) as error:
        print("Cannot author WordPress fields: " + str(error), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
