#!/usr/bin/env python3
"""Update Cherri's shared action catalog from a built iTorah window-action host."""
import argparse
import json
import plistlib
from pathlib import Path

ACTIONS = {
    "GetAppWindowLocation": "AppWindowLocationResult",
    "GetAppWindowDetails": "AppWindowDetailsResult",
}


def load_host(app, label, prefix, source, lab, candidate_bundle=None):
    """Require the generated contract before accepting any bundle into the catalog."""
    with (app / "Info.plist").open("rb") as file:
        info = plistlib.load(file)
    bundle = candidate_bundle or info["CFBundleIdentifier"]
    metadata = json.loads((app / "Metadata.appintents" / "extract.actionsdata").read_text())
    records = []
    for name, entity in ACTIONS.items():
        action = metadata["actions"][name]
        output_type = action["outputType"]["entity"]["wrapper"]["typeName"]
        parameter, = action["parameters"]
        properties = {item["identifier"]: item for item in metadata["entities"][entity]["properties"]}
        format_type = properties["openAppWindowingFormat"]["valueType"]
        if (action["identifier"] != name or not action["isDiscoverable"] or output_type != entity
                or parameter["name"] != "windowID" or not parameter["isOptional"]
                or format_type != {"primitive": {"wrapper": {"typeIdentifier": 0}}}):
            raise ValueError(f"{bundle}/{name}: Unexpected action metadata")
        item = {
            "id": f"{prefix}.{name}",
            "name": prefix + name,
            "host": label,
            "bundle": bundle,
            "intent": name,
            "identifier": f"{bundle}.{name}",
            "source": source,
            "params": [{
                "name": parameter["name"], "key": parameter["name"], "type": "text",
                "swiftType": "String?", "optional": parameter["isOptional"],
            }],
            "output": "variable",
            "swiftType": output_type,
        }
        if lab:
            item["labOnly"] = True
        records.append(item)
    return records


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--catalog", type=Path, default=Path("internal/shortcuttemplates/catalog.json"))
    parser.add_argument("--app", type=Path, required=True)
    parser.add_argument("--label", required=True)
    parser.add_argument("--prefix", required=True)
    parser.add_argument("--source", required=True)
    parser.add_argument("--lab-only", action="store_true")
    parser.add_argument("--candidate-bundle", help="Source-backed host bundle using probe action metadata")
    args = parser.parse_args()
    records = load_host(args.app, args.label, args.prefix, args.source, args.lab_only, args.candidate_bundle)
    catalog = json.loads(args.catalog.read_text(encoding="utf-8"))
    replaced = {item["id"] for item in records}
    catalog = [item for item in catalog if item["id"] not in replaced]
    catalog.extend(records)
    args.catalog.write_text(json.dumps(catalog, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
