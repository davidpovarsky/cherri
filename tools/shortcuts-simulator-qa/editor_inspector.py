#!/usr/bin/env python3
"""Conservative AX/native-plist comparison with optional local OCR supplements.

Observed cards come only from AX container geometry and hierarchy. The expected
sequence is decoded independently from the actual compiled plist. Unexposed
identity, hidden parameters and ambiguous page overlap never become a PASS.
"""

import argparse
import hashlib
import json
import math
from collections import Counter, defaultdict
from pathlib import Path
import plistlib

from editor_native_structure import expected_native_structure
from editor_identity_mapping import action_identity_mapping, comparison_observation_index


VERSION = "1.6"
STRUCTURAL_KEYS = {"UUID", "OutputUUID", "GroupingIdentifier", "WFControlFlowMode",
                   "CustomOutputName", "OutputName"}
CHROME_ROLES = {"NavigationBar", "Toolbar", "TabBar", "Keyboard", "SearchField"}
TEXT_VALUE_ROLES = {"TextView", "TextField"}


def digest(value):
    return hashlib.sha256(value.encode("utf-8")).hexdigest()


def frame(node):
    values = node.get("frame")
    keys = ("x", "y", "width", "height")
    if not isinstance(values, dict) or any(key not in values for key in keys):
        return None
    result = tuple(values[key] for key in keys)
    if any(type(value) not in (int, float) for value in result):
        return None
    # Match the collector's finite CGRect components and extents. Missing
    # coordinates and Python's numeric Bool must not manufacture AX geometry.
    try:
        if not all(math.isfinite(value) for value in (
                *result, result[0] + result[2], result[1] + result[3])):
            return None
    except OverflowError:
        return None
    return result


def contains(outer, inner):
    if not outer or not inner:
        return False
    x, y, w, h = outer
    ix, iy, iw, ih = inner
    return w > 0 and h > 0 and iw > 0 and ih > 0 and x <= ix + 1 and ix + iw <= x + w + 1 and y <= iy + 1 and iy + ih <= y + h + 1


def intersects(a, b):
    return bool(a and b and a[2] > 0 and a[3] > 0 and b[2] > 0 and b[3] > 0 and
                a[0] < b[0] + b[2] and b[0] < a[0] + a[2] and
                a[1] < b[1] + b[3] and b[1] < a[1] + a[3])


def readable(value):
    return isinstance(value, str) and bool(value.strip()) and not value.startswith("[REDACTED_")


def observation_tree(root, descendants, page):
    """Retain the observed AX hierarchy without borrowing native-plist data."""
    nodes = [root] + descendants
    identities = {node["nodeIndex"] for node in nodes}
    children = defaultdict(list)
    for node in descendants:
        children[node.get("parentIndex")].append(node)
    records = []
    for node in nodes:
        parent = node.get("parentIndex")
        record = {
            "nodeId": f"p{page}:n{node['nodeIndex']}",
            "parentNodeId": f"p{page}:n{parent}" if parent in identities else None,
            "childNodeIds": [f"p{page}:n{child['nodeIndex']}" for child in sorted(
                children[node["nodeIndex"]],
                key=lambda child: (child.get("siblingOrder", child["nodeIndex"]), child["nodeIndex"]))],
            "role": node.get("elementTypeName"),
            "visible": node.get("visible") is True,
            "geometryValid": node.get("geometryValid") is not False and frame(node) is not None,
            "frame": node.get("frame") if frame(node) is not None else None,
        }
        for key in ("label", "value"):
            if readable(node.get(key)):
                record[key] = node[key]
        if isinstance(node.get("enabled"), bool):
            record["enabled"] = node["enabled"]
        records.append(record)
    return {"rootNodeId": f"p{page}:n{root['nodeIndex']}", "nodes": records}


def visible_content_signature(tree):
    """Compare visible controls by relative AX path, not transient node IDs."""
    indexed = {node["nodeId"]: node for node in tree["nodes"]}
    pending, seen, content = [(tree["rootNodeId"], ())], set(), []
    while pending:
        node_id, path = pending.pop()
        if node_id in seen:
            continue
        seen.add(node_id)
        node = indexed[node_id]
        if node["visible"] and ("label" in node or "value" in node):
            content.append((path, node["role"], node.get("label"), node.get("value")))
        pending.extend((child, path + (index,)) for index, child in enumerate(node["childNodeIds"]))
    return sorted(content)


def extract_cards(nodes, coverage):
    """Return observed containers without consulting native count/order/values."""
    pages = defaultdict(list)
    issues = []
    canvas = frame({"frame": coverage.get("scrollContainerFrame") or {}})
    if not canvas or canvas[2] <= 0 or canvas[3] <= 0:
        return [], ["AX_CANVAS_NOT_IDENTIFIED"]
    for node in nodes:
        pages[node.get("sourceScreenIndex", 0)].append(node)
    by_page = []
    for page, page_nodes in sorted(pages.items()):
        indices = [n.get("nodeIndex") for n in page_nodes]
        # The native collector emits zero-based Int identities. Python's
        # bool/float aliases must not establish the same node or parent.
        if any(type(index) is not int or index < 0 for index in indices if index is not None):
            issues.append(f"AX_NODE_INDEX_INVALID_PAGE_{page}")
            continue
        if len(set(indices)) != len(indices) or None in indices:
            issues.append(f"DUPLICATE_OR_MISSING_NODE_INDEX_PAGE_{page}")
            continue
        parents = [n.get("parentIndex") for n in page_nodes]
        if any(type(parent) is not int or parent < 0 for parent in parents if parent is not None):
            issues.append(f"AX_PARENT_INDEX_INVALID_PAGE_{page}")
            continue
        # The collector enumerates siblings with Int indices. Validate explicit
        # values before both sorts; legacy missing fields keep their fallback.
        orders = [node["siblingOrder"] for node in page_nodes if "siblingOrder" in node]
        if any(type(order) is not int or order < 0 for order in orders):
            issues.append(f"AX_SIBLING_ORDER_INVALID_PAGE_{page}")
            continue
        indexed = {n["nodeIndex"]: n for n in page_nodes}
        children = defaultdict(list)
        for node in page_nodes:
            parent = node.get("parentIndex")
            if parent is not None and parent not in indexed:
                issues.append(f"ORPHAN_NODE_PAGE_{page}")
            children[parent].append(node["nodeIndex"])
        for siblings in children.values():
            siblings.sort(key=lambda idx: (indexed[idx].get("siblingOrder", idx), idx))

        def descendants(idx):
            result, seen, pending = [], {idx}, list(children[idx])
            while pending:
                current = pending.pop(0)
                if current in seen:
                    issues.append(f"CYCLIC_AX_TREE_PAGE_{page}")
                    break
                seen.add(current)
                result.append(indexed[current])
                pending.extend(children[current])
            return result

        def chrome_ancestor(node):
            seen = set()
            while node:
                idx = node["nodeIndex"]
                if idx in seen:
                    return True
                seen.add(idx)
                if node.get("elementTypeName") in CHROME_ROLES or node.get("identifier") == "all_shortcuts_library":
                    return True
                node = indexed.get(node.get("parentIndex"))
            return False

        def canvas_ancestor(node):
            seen = set()
            while node and node["nodeIndex"] not in seen:
                seen.add(node["nodeIndex"])
                if node.get("elementTypeName") in {"ScrollView", "CollectionView", "Table"}:
                    bounds = frame(node)
                    if bounds and all(abs(a - b) <= 1 for a, b in zip(bounds, canvas)):
                        return True
                node = indexed.get(node.get("parentIndex"))
            return False

        canvas_ids = {n["nodeIndex"] for n in page_nodes
                      if n.get("elementTypeName") in {"ScrollView", "CollectionView", "Table"}
                      and frame(n) and all(abs(a - b) <= 1 for a, b in zip(frame(n), canvas))}

        def single_other_chain(node):
            seen = set()
            while node and node["nodeIndex"] not in seen:
                seen.add(node["nodeIndex"])
                child_ids = children[node["nodeIndex"]]
                if len(child_ids) != 1 or indexed[child_ids[0]].get("elementTypeName") != "Other":
                    return node
                node = indexed[child_ids[0]]
            return None

        def canvas_group(node):
            # Actual iPadOS AX exposes action regions as unlabelled Other
            # siblings, not Cells. Recognize their header/body hierarchy only;
            # this is grouping evidence, never a native identifier or UUID.
            if node.get("elementTypeName") != "Other" or node.get("parentIndex") not in canvas_ids:
                return False
            branch = single_other_chain(node)
            if not branch:
                return False
            direct = [indexed[i] for i in children[branch["nodeIndex"]]]
            if not any(n.get("elementTypeName") == "Button" for n in direct):
                branch = single_other_chain(direct[0]) if direct and direct[0].get("elementTypeName") == "Other" else None
            if not branch or not contains(frame(node), frame(branch)):
                return False
            bounds, header = frame(node), frame(branch)
            if header[2] < bounds[2] * .45 or not 0 <= header[1] - bounds[1] <= max(2, bounds[2] * .05):
                return False
            direct_buttons = [indexed[i] for i in children[branch["nodeIndex"]]
                              if indexed[i].get("elementTypeName") == "Button"]
            title_nodes = [n for n in descendants(branch["nodeIndex"])
                           if n.get("elementTypeName") in {"StaticText", "TextView", "TextField"}]
            direct_button_ids = {n["nodeIndex"] for n in direct_buttons}
            # Number's title is an editable Button below the title Other chain;
            # it has no StaticText. Require that separate nested title branch,
            # not a title name taken from the expected native plan.
            nested_title_buttons = [n for n in descendants(branch["nodeIndex"])
                                    if n.get("elementTypeName") == "Button"
                                    and n["nodeIndex"] not in direct_button_ids
                                    and contains(header, frame(n))]
            return bool(direct_buttons and (title_nodes or nested_title_buttons or len(direct_buttons) >= 3))

        def nested_parameter_table(node):
            current, seen = indexed.get(node.get("parentIndex")), set()
            while current and current["nodeIndex"] not in seen:
                seen.add(current["nodeIndex"])
                if current["nodeIndex"] in canvas_ids:
                    return False
                if current.get("elementTypeName") == "Table":
                    return True
                current = indexed.get(current.get("parentIndex"))
            return False

        group_ids = {n["nodeIndex"] for n in page_nodes if canvas_group(n)}
        candidates = []
        for node in page_nodes:
            bounds = frame(node)
            role = node.get("elementTypeName")
            if node.get("visible") is not True or node.get("geometryValid") is False or chrome_ancestor(node) or not canvas_ancestor(node):
                continue
            if role != "Cell" and node.get("actionContainerHint") is not True and node["nodeIndex"] not in group_ids:
                continue
            if (role == "Cell" and nested_parameter_table(node)
                    and not (node.get("actionContainerHint") is True or node.get("nativeActionIdentifier") or node.get("nativeUUIDDigests"))):
                continue
            if not bounds or not intersects(canvas, bounds) or bounds[2] < canvas[2] * .45:
                continue
            if bounds[0] < canvas[0] - 1 or bounds[0] + bounds[2] > canvas[0] + canvas[2] + 1:
                continue
            nested = descendants(node["nodeIndex"])
            candidates.append((node, nested))
        cards = []
        for node, nested in candidates:
            # A nested parameter cell belongs to its outer action card. A
            # container wrapping multiple candidate cards is not itself a card.
            containing = [p for p, descendants_ in candidates if p is not node and node in descendants_]
            if containing:
                innermost_parent = min(containing, key=lambda p: frame(p)[2] * frame(p)[3])
                if innermost_parent.get("actionContainerHint") is True or innermost_parent["nodeIndex"] in group_ids:
                    continue
            inner_cards = [n for n, _ in candidates if n is not node and n in nested]
            if inner_cards and node.get("actionContainerHint") is not True and node["nodeIndex"] not in group_ids:
                continue
            visible = [n for n in [node] + nested if n.get("visible") and intersects(canvas, frame(n))]
            texts = []
            for n in visible:
                for key in ("label", "value"):
                    value = n.get(key)
                    if readable(value) and value not in texts:
                        texts.append(value)
            # Labels remain useful observations, but a card title or control
            # label cannot prove the current value of a native parameter.
            observed_value_controls = [n for n in nested if n.get("visible") is True
                                       and n.get("elementTypeName") in TEXT_VALUE_ROLES | {"SecureTextField"}]
            value_controls = [
                {"nodeId": f"p{page}:n{n['nodeIndex']}",
                 "role": n.get("elementTypeName"), "value": n["value"]}
                for n in observed_value_controls if n.get("elementTypeName") in TEXT_VALUE_ROLES
                and n.get("geometryValid") is not False
                and contains(frame(node), frame(n)) and contains(canvas, frame(n))
                and readable(n.get("value"))
            ]
            identities = sorted(set(node.get("nativeUUIDDigests", [])))
            native_ids = [node["nativeActionIdentifier"]] if node.get("nativeActionIdentifier") else []
            # Descendant hints never establish the card's identity, but a
            # contradictory explicit native kind prevents a positive binding.
            identity_conflicts = sorted({n["nativeActionIdentifier"] for n in visible
                                         if native_ids and n.get("nativeActionIdentifier")
                                         and n["nativeActionIdentifier"] not in native_ids})
            cards.append({
                "page": page, "nodeId": f"p{page}:n{node['nodeIndex']}",
                "containerRole": node.get("elementTypeName"), "frame": node.get("frame"),
                "containerEvidence": "AX_CANVAS_GROUP" if node["nodeIndex"] in group_ids else "AX_EXPLICIT_CONTAINER",
                "siblingOrder": node.get("siblingOrder"),
                "texts": texts, "nativeUUIDDigests": identities,
                "nativeIdentifiers": native_ids,
                "nativeIdentifierConflicts": identity_conflicts,
                "stableIdentifierDigest": node.get("identifierDigest"),
                "fullyVisible": contains(canvas, frame(node)),
                "observationConflicts": [],
                "observations": [{
                    "page": page, "nodeId": f"p{page}:n{node['nodeIndex']}",
                    "stableIdentifierDigest": node.get("identifierDigest"),
                    "frame": node.get("frame"), "texts": list(texts),
                    "fullyVisible": contains(canvas, frame(node)),
                    "axTree": observation_tree(node, nested, page),
                    "valueControls": value_controls,
                    "observedValueControlCount": len(observed_value_controls),
                }],
                "evidence": [{"kind": "AX", "page": page, "nodeId": f"p{page}:n{node['nodeIndex']}"}],
            })
        cards.sort(key=lambda c: (c["frame"]["y"], c["frame"]["x"], c["nodeId"]))
        groups = [card for card in cards if card["containerEvidence"] == "AX_CANVAS_GROUP"]
        orders = [card.get("siblingOrder") for card in groups]
        if any(not isinstance(order, int) for order in orders) or any(a >= b for a, b in zip(orders, orders[1:])):
            issues.append(f"AX_GROUP_ORDER_CONFLICT_PAGE_{page}")
        # Distinct same-page cards cannot prove a complete visual match while
        # their interiors overlap, regardless of how the AX container formed.
        for index, left in enumerate(cards):
            a = frame(left)
            for right in cards[index + 1:]:
                b = frame(right)
                if intersects(a, b) and min(a[1] + a[3], b[1] + b[3]) - max(a[1], b[1]) > 1:
                    kind = "GROUP" if all(card["containerEvidence"] == "AX_CANVAS_GROUP"
                                          for card in (left, right)) else "CARD"
                    issues.append(f"AX_{kind}_OVERLAP_PAGE_{page}")
                    left["observationConflicts"].append("GEOMETRY_OVERLAP")
                    right["observationConflicts"].append("GEOMETRY_OVERLAP")
        by_page.append(cards)

    observed = []
    for page_cards in by_page:
        page_positions = []
        page_uuid_counts = Counter(uuid for card in page_cards for uuid in card["nativeUUIDDigests"])
        for card in page_cards:
            stable = card.get("stableIdentifierDigest")
            same_page_count = sum(c.get("stableIdentifierDigest") == stable for c in page_cards)
            # Preserve every observed identifier alias. A later capture may
            # return to an earlier identifier, or reuse it for another action.
            prior = [c for c in observed if stable and any(
                capture["stableIdentifierDigest"] == stable for capture in c["observations"])]
            if not prior and stable and same_page_count == 1 and len(card["nativeUUIDDigests"]) == 1:
                uuid = card["nativeUUIDDigests"][0]
                uuid_candidates = [c for c in observed if uuid in c["nativeUUIDDigests"]]
                if page_uuid_counts[uuid] == 1 and len(uuid_candidates) == 1:
                    candidate = uuid_candidates[0]
                    # The existing collector records the UUID separately
                    # from the whole AX identifier. A changed identifier can
                    # continue that occurrence only while both remain unique.
                    # Missing identifiers or ambiguous identities never gain
                    # continuity from text, expected order or native counts.
                    if (candidate["nativeUUIDDigests"] == [uuid]
                            and candidate["nativeIdentifiers"] == card["nativeIdentifiers"]
                            and not candidate["nativeIdentifierConflicts"]
                            and not card["nativeIdentifierConflicts"]
                            and all(capture["stableIdentifierDigest"] for capture in candidate["observations"])):
                        prior = [candidate]
            if (stable and same_page_count == 1 and len(prior) == 1
                    and not any(capture["page"] == card["page"] for capture in prior[0]["observations"])):
                previous = prior[0]
                if not card["nativeUUIDDigests"] or previous["nativeUUIDDigests"] != card["nativeUUIDDigests"] or previous["nativeIdentifiers"] != card["nativeIdentifiers"]:
                    issues.append("REUSED_AX_IDENTIFIER_WITH_DIFFERENT_IDENTITY")
                    observed.append(card)
                    page_positions.append(len(observed) - 1)
                    continue
                page_positions.append(next(i for i, existing in enumerate(observed) if existing is previous))
                # A union of text from different complete captures can hide a
                # changed value and wrongly verify the earlier expected text.
                if card["fullyVisible"] and any(
                        capture["fullyVisible"] and visible_content_signature(capture["axTree"]) !=
                        visible_content_signature(card["observations"][0]["axTree"])
                        for capture in previous["observations"]):
                    issues.append("AX_CARD_CONTENT_CHANGED_BETWEEN_PAGES")
                    previous["observationConflicts"].append("CONTENT_CHANGED")
                previous["evidence"].extend(card["evidence"])
                previous["observations"].extend(card["observations"])
                previous["observationConflicts"].extend(card["observationConflicts"])
                previous["fullyVisible"] = previous["fullyVisible"] or card["fullyVisible"]
                previous["texts"] = list(dict.fromkeys(previous["texts"] + card["texts"]))
                previous["nativeIdentifierConflicts"] = sorted(set(
                    previous["nativeIdentifierConflicts"] + card["nativeIdentifierConflicts"]))
            else:
                if prior or (stable and same_page_count > 1):
                    issues.append("NONUNIQUE_AX_IDENTIFIER")
                observed.append(card)
                page_positions.append(len(observed) - 1)
        # Deduplication must not erase a contradictory order in a later page.
        # Retain first-observation order and reject inconsistent captures rather
        # than rearranging them to agree with the expected native sequence.
        if any(left >= right for left, right in zip(page_positions, page_positions[1:])):
            issues.append("AX_CARD_ORDER_CHANGED_BETWEEN_PAGES")
            for position in page_positions:
                observed[position]["observationConflicts"].append("ORDER_CHANGED")
    for card in observed:
        card["observationConflicts"] = sorted(set(card["observationConflicts"]))
    # Do not deduplicate equal labels: two equal adjacent actions are real
    # actions. Without stable identity, cross-page overlap is unresolved.
    if len(by_page) > 1 and any(not c.get("stableIdentifierDigest") for c in observed):
        issues.append("PAGE_OVERLAP_WITHOUT_STABLE_IDENTITY")
    return observed, sorted(set(issues))


def scalar_parameters(params):
    visible, hidden = [], []
    for key, value in params.items():
        if key == "UUID":
            # The card's instance identity is checked independently below.
            continue
        if key in STRUCTURAL_KEYS:
            # A matched action UUID does not establish its group, branch mode,
            # output reference or output name. The AX collector exposes no
            # independent field binding for these keys; keep that gap explicit.
            hidden.append({"key": key, "status": "AX_UNEXPOSED",
                           "reason": "structural/output field is not proven by action identity or visible text"})
            continue
        if isinstance(value, str) and value:
            visible.append({"key": key, "value": value, "nativeType": "string"})
        elif isinstance(value, dict) and value.get("WFSerializationType") == "WFTextTokenString":
            text_value = value.get("Value", {}).get("string")
            if text_value:
                visible.append({"key": key, "value": text_value, "nativeType": "WFTextTokenString"})
            hidden.append({"key": key, "status": "HIDDEN", "reason": "token attachment identity is not proven by visible text"})
        else:
            hidden.append({"key": key, "status": "AX_UNEXPOSED", "reason": "native type/value requires explicit UI evidence"})
    return visible, hidden


def capture_coverage_issues(nodes, coverage):
    """Check the existing collector's completion claim without inventing pages."""
    fields = ("axTreePersisted", "captureStatus", "totalPagesCaptured", "maxEditorPages")
    # Historic in-memory callers did not declare a collector schema or these
    # fields. Preserve that contract, but never ignore explicit partial claims.
    if "schemaVersion" not in coverage and not any(key in coverage for key in fields):
        return []
    issues = []
    if "schemaVersion" in coverage and coverage["schemaVersion"] != "1.5":
        issues.append("AX_CAPTURE_SCHEMA_UNSUPPORTED")
    if coverage.get("axTreePersisted") is not True:
        issues.append("AX_TREE_PERSISTENCE_UNVERIFIED")
    if coverage.get("captureStatus") != "EDITOR_CAPTURE_COMPLETE":
        issues.append("EDITOR_CAPTURE_INCOMPLETE")
    total = coverage.get("totalPagesCaptured")
    maximum = coverage.get("maxEditorPages")
    valid_total = type(total) is int and total > 0
    if not valid_total:
        issues.append("AX_CAPTURE_PAGE_COUNT_INVALID")
    if type(maximum) is not int or maximum <= 0 or (valid_total and total > maximum):
        issues.append("AX_CAPTURE_PAGE_LIMIT_INVALID")
    pages = [node.get("sourceScreenIndex") for node in nodes]
    if any(type(page) is not int or page < 1 for page in pages):
        issues.append("AX_CAPTURE_PAGE_INDEX_INVALID")
    elif valid_total:
        # Each captured page contributes many AX nodes. Check the unique page
        # set against 1...N, without allocating a range from untrusted totals.
        observed = set(pages)
        if len(observed) != total or min(observed, default=0) != 1 or max(observed, default=0) != total:
            issues.append("AX_CAPTURE_PAGE_INVENTORY_MISMATCH")
    bottom = coverage.get("bottomReachedEvidence")
    valid_bottom = bottom == "SINGLE_PAGE_NO_SCROLL_CONTAINER" and valid_total and total == 1
    # The collector appends the terminal page before recording this marker.
    # Bound the numeric formatting by the observed nodes, not an untrusted total.
    if isinstance(bottom, str) and valid_total and 1 < total <= len(nodes):
        marker, separator, payload = bottom.partition(":")
        signals = payload.split("+", 3)
        allowed_signals = {"IDENTICAL_VISIBLE_LABEL_FRAME_DIGEST",
                           "ZERO_LAST_CARD_Y_DELTA", "BOTTOM_ANCHOR_28_VISIBLE"}
        valid_bottom = (separator == ":" and marker == f"MULTI_SIGNAL_STALL_AT_PAGE_{total}"
                        and len(signals) == len(set(signals))
                        and set(signals).issubset(allowed_signals)
                        and (len(signals) >= 2 or "IDENTICAL_VISIBLE_LABEL_FRAME_DIGEST" in signals))
    if not valid_bottom:
        issues.append("EDITOR_BOTTOM_UNVERIFIED")
    return issues


def inspect(document, nodes, coverage, fixture, run_id, source_sha, node_error=None):
    native = document.get("WFWorkflowActions", [])
    native_structure = expected_native_structure(native)
    identifier_counts = Counter(action.get("WFWorkflowActionIdentifier") for action in native)
    capture_issues = capture_coverage_issues(nodes, coverage)
    # Invalid page types cannot establish a page identity or be safely sorted.
    cards, issues = ([], []) if "AX_CAPTURE_PAGE_INDEX_INVALID" in capture_issues else extract_cards(nodes, coverage)
    issues.extend(capture_issues)
    issues.extend(f"{issue['code']}_AT_ACTION_{issue['sourceIndex']}"
                  for issue in native_structure["issues"])
    expected_uuids = [a.get("WFWorkflowActionParameters", {}).get("UUID") for a in native]
    expected_uuids = [str(value).lower() for value in expected_uuids if value]
    if len(set(expected_uuids)) != len(expected_uuids):
        issues.append("DUPLICATE_EXPECTED_NATIVE_UUID")
    if node_error:
        issues.append(node_error)
    if not nodes:
        issues.append("AX_TREE_MISSING_OR_EMPTY")
    if (coverage.get("editorOpened") is not True or coverage.get("editorIdentityVerified") is not True
            or coverage.get("expectedShortcutName") != fixture):
        issues.append("EDITOR_IDENTITY_NOT_VERIFIED")
    if coverage.get("runId") != run_id:
        issues.append("AX_RUN_ID_UNVERIFIED")
    bottom = coverage.get("bottomReachedEvidence", "")
    if not bottom or bottom == "MAX_PAGES_REACHED":
        issues.append("EDITOR_BOTTOM_UNVERIFIED")
    if len(native) != len(cards):
        issues.append("ACTION_COUNT_MISMATCH")

    identity_mapping = action_identity_mapping(native, cards)
    order_conflicts = set(identity_mapping["orderConflictingSourceIndices"])
    unbound_observations = set(identity_mapping["unboundObservedIndices"])
    if order_conflicts:
        issues.append("ACTION_IDENTITY_ORDER_MISMATCH")
    rows = []
    for index, action in enumerate(native):
        params = action.get("WFWorkflowActionParameters", {})
        uuid = params.get("UUID")
        values, hidden = scalar_parameters(params)
        binding = identity_mapping["bindings"][index]
        observed_index = comparison_observation_index(binding, unbound_observations, len(cards))
        card = cards[observed_index] if observed_index is not None else None
        row = {"sourceIndex": index, "nativeIdentifier": action.get("WFWorkflowActionIdentifier"),
               "nativeUUIDDigest": digest(uuid.lower()) if isinstance(uuid, str) else None,
               "groupingIdentifierDigest": digest(str(params["GroupingIdentifier"]).lower()) if params.get("GroupingIdentifier") else None,
               "controlFlowMode": params.get("WFControlFlowMode"), "visibleParameters": [],
               "hiddenOrUnobserved": hidden, "evidence": [], "status": "NOT_FOUND",
               "observedIndex": observed_index, "identityMapping": binding,
               "observationAssociation": "IDENTITY_BOUND" if binding["status"] == "BOUND" else
                   "UNBOUND_DIAGNOSTIC" if card is not None else "NONE"}
        if card:
            row["evidence"] = card["evidence"]
            row["observedTexts"] = card["texts"]
            uuid_seen = row["nativeUUIDDigest"] and row["nativeUUIDDigest"] in card["nativeUUIDDigests"]
            id_seen = row["nativeIdentifier"] in card["nativeIdentifiers"]
            identity_conflict = bool((card["nativeUUIDDigests"] and not uuid_seen) or (card["nativeIdentifiers"] and not id_seen))
            ambiguous_identity = (len(card["nativeUUIDDigests"]) > 1 or
                                  bool(card["nativeIdentifierConflicts"]))
            capture_conflict = bool(card["observationConflicts"])
            # An action identifier names a kind, not a particular occurrence.
            # Repeated actions require their own UUID; a card with several UUIDs
            # cannot establish which occurrence supplied its visible parameters.
            unique_id_seen = id_seen and identifier_counts[row["nativeIdentifier"]] == 1
            identity_bound = bool(binding["status"] == "BOUND" and (uuid_seen or unique_id_seen)
                                  and not identity_conflict and not ambiguous_identity)
            ambiguous_identity = ambiguous_identity or (binding["status"] == "AMBIGUOUS"
                and bool(card["nativeUUIDDigests"] or card["nativeIdentifiers"]
                         or card["nativeIdentifierConflicts"]))
            complete_captures = [capture for capture in card["observations"] if capture["fullyVisible"]]
            for parameter in values:
                # A partial earlier capture cannot supply a value missing from
                # a later complete one. Keep the text union only as observation
                # history, never as synthetic evidence for a complete card.
                seen = (all(parameter["value"] in capture["texts"] for capture in complete_captures)
                        if complete_captures else parameter["value"] in card["texts"])
                captures = complete_captures or card["observations"]
                value_seen = all(any(control["value"] == parameter["value"]
                                     for control in capture["valueControls"])
                                 for capture in captures)
                # Without a source-independent field-to-key mapping, two
                # parameters or two controls cannot establish an assignment.
                # Never infer that mapping from the expected plist's values.
                single_value_binding = bool(complete_captures) and len(values) == 1 and not hidden and all(
                    capture["observedValueControlCount"] == 1 and len(capture["valueControls"]) == 1
                    for capture in complete_captures)
                value_evidence = [
                    {"kind": "AX", "page": capture["page"], "nodeId": control["nodeId"],
                     "role": control["role"], "field": "value"}
                    for capture in captures for control in capture["valueControls"]
                    if control["value"] == parameter["value"]
                ] if value_seen else []
                # Preserve the existing capture-level evidence contract;
                # valueEvidence adds the exact control/field proof separately.
                capture_evidence = [evidence for evidence in card["evidence"]
                                    if any(capture["page"] == evidence["page"] and
                                           capture["nodeId"] == evidence["nodeId"] for capture in captures)]
                parameter_status = ("AMBIGUOUS" if capture_conflict else
                    "MATCH" if value_seen and single_value_binding and identity_bound else
                    "AX_UNEXPOSED" if seen or value_seen else "HIDDEN")
                row["visibleParameters"].append({**parameter, "status": parameter_status,
                    "observedTextPresent": seen, "observedValuePresent": value_seen,
                    "binding": "SINGLE_VISIBLE_VALUE_CONTROL" if single_value_binding else "UNPROVEN_PARAMETER_ASSIGNMENT",
                    "evidence": capture_evidence if value_seen else [], "valueEvidence": value_evidence})
            all_values_seen = all(p["status"] == "MATCH" for p in row["visibleParameters"])
            if identity_conflict or binding["status"] == "CONFLICT" or index in order_conflicts:
                row["status"] = "MISMATCH"
            elif ambiguous_identity or capture_conflict:
                row["status"] = "AMBIGUOUS"
            elif not identity_bound:
                row["status"] = "AX_UNEXPOSED"
            elif not card["fullyVisible"]:
                row["status"] = "HIDDEN"
            elif not all_values_seen or hidden:
                row["status"] = "NEEDS_REVIEW"
            else:
                row["status"] = "MATCH"
            row["nativeIdentityEvidence"] = (
                "UUID" if identity_bound and uuid_seen else "NATIVE_IDENTIFIER" if identity_bound
                else "AMBIGUOUS" if ambiguous_identity else "AX_UNEXPOSED"
            )
            row["observationConflicts"] = card["observationConflicts"]
        rows.append(row)
    counts = Counter(row["status"] for row in rows)
    issues = sorted(set(issues))
    complete = (bool(native) and not issues and counts["MATCH"] == len(native)
                and identity_mapping["boundCount"] == len(native) == len(cards))
    common = {"schemaVersion": VERSION, "fixtureId": fixture, "runId": run_id, "compilerSha": source_sha,
              "expectedNativeActionCount": len(native), "observedCardCount": len(cards),
              "observedCardCountScope": "PAGE_OBSERVATIONS_WITH_UNRESOLVED_IDENTITY" if any(
                  issue in issues for issue in ("PAGE_OVERLAP_WITHOUT_STABLE_IDENTITY",
                    "REUSED_AX_IDENTIFIER_WITH_DIFFERENT_IDENTITY", "NONUNIQUE_AX_IDENTIFIER")) else "AX_CONTAINERS",
              "status": "PASS" if complete else "NEEDS_REVIEW", "issues": issues,
              "proofTier": "AX_NATIVE_COMPARISON", "ocrUsed": False}
    comparison = {**common, "actions": rows, "expectedNativeStructure": native_structure,
        "identityMapping": identity_mapping,
        "summary": {"matched": counts["MATCH"],
        "unmatchedExpected": len(native) - counts["MATCH"], "statusCounts": dict(counts),
        "ambiguousObserved": len(cards) if issues else counts["AMBIGUOUS"],
        "falsePassCount": None, "falsePassNote": "Measured only by separate negative-control test execution"}}
    observed = {**common, "cards": cards,
                "legacyHeuristicLabelCount": len(coverage.get("detectedActionCards", [])),
                "legacyHeuristicIsCardCount": False}
    return observed, comparison


def main():
    parser = argparse.ArgumentParser()
    for name in ("plist", "tree", "coverage", "fixture", "run-id", "source-sha", "out-dir"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--ocr-json", action="append", default=[], help="Private local OCR observation file; repeat per page")
    parser.add_argument("--screenshots-manifest", help="Capture-time image hashes and viewport sizes; required with OCR")
    args = parser.parse_args()
    document = plistlib.loads(Path(args.plist).read_bytes())
    coverage = json.loads(Path(args.coverage).read_text(encoding="utf-8")) if Path(args.coverage).exists() else {}
    node_error = None
    try:
        nodes = json.loads(Path(args.tree).read_text(encoding="utf-8"))
        if not isinstance(nodes, list):
            raise ValueError("tree must be a list")
    except (OSError, ValueError):
        nodes, node_error = [], "AX_TREE_UNREADABLE"
    observed, comparison = inspect(document, nodes, coverage, args.fixture, args.run_id, args.source_sha, node_error)
    if args.ocr_json:
        from editor_ocr import OCRError, supplement
        try:
            if not args.screenshots_manifest:
                raise OCRError("SCREENSHOT_MANIFEST_REQUIRED")
            ocr_documents = [json.loads(Path(p).read_text(encoding="utf-8")) for p in args.ocr_json]
            screenshot_manifest = json.loads(Path(args.screenshots_manifest).read_text(encoding="utf-8"))
            observed, comparison = supplement(observed, comparison, ocr_documents, screenshot_manifest)
        except (OCRError, OSError, ValueError, TypeError, KeyError):
            for result in (observed, comparison):
                result["status"] = "NEEDS_REVIEW"
                result["issues"] = sorted(set(result["issues"] + ["OCR_SUPPLEMENT_REJECTED"]))
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    for filename, data in (("editor-actions.json", observed), ("editor-comparison.json", comparison)):
        (out / filename).write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    lines = ["# Editor Inspector", "", f"Status: `{comparison['status']}`", "",
             f"Expected native actions: {comparison['expectedNativeActionCount']}; observed AX containers: {comparison['observedCardCount']}.",
             "", "This compares independent compiled plist data with AX observations. Hidden values and missing identity remain unverified.",
             "Historical detectedActionCards counts distinct UI strings, including toolbar controls and parameters; it is not a native action count.", "",
             f"Bound occurrence identities: {comparison['identityMapping']['boundCount']}. Identity alone does not verify parameter values or UI nesting.", "",
             "| Native index | AX index | Association | Identifier | Status |", "|---|---|---|---|---|"]
    lines.extend(f"| {r['sourceIndex']} | {r['observedIndex'] if r['observedIndex'] is not None else '—'} | {r['observationAssociation']} | {r['nativeIdentifier']} | {r['status']} |" for r in comparison["actions"])
    lines.extend(["", f"Unbound AX observation indices: {comparison['identityMapping']['unboundObservedIndices']}.",
                  f"Order-conflicting native indices: {comparison['identityMapping']['orderConflictingSourceIndices']}."])
    if comparison.get("ocrUsed"):
        lines.extend(["", "## Optional local OCR", "",
                      f"Displayed-text observations: {comparison['ocrSupplement']['observationCount']}. No AX status was promoted.",
                      "OCR cannot prove native identity, hidden parameters, object types or exact plist equivalence. Raw OCR stays local."])
    lines.extend(["", "## Limitations", ""] + ["- " + i for i in comparison["issues"]])
    (out / "editor-report.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(json.dumps({"status": comparison["status"], "expected": len(comparison["actions"]), "observed": len(observed["cards"]), "issues": comparison["issues"]}))
    return 0 if comparison["status"] == "PASS" else 2


if __name__ == "__main__":
    raise SystemExit(main())
