"""Expected control regions from a compiled plist; never observed UI evidence.

The four families and 0/1/2 markers follow the original shortcut generator and
the existing native_complete_cohorts CONTROL_ACTIONS contract. This does not
interpret action values, reconstruct source, or infer other actions' semantics.
"""


CONTROL_KINDS = {
    "is.workflow.actions.conditional": "conditional",
    "is.workflow.actions.choosefrommenu": "menu",
    "is.workflow.actions.repeat.count": "repeatCount",
    "is.workflow.actions.repeat.each": "repeatEach",
}


def expected_native_structure(actions):
    """Return an adjacency tree whose nodes retain every original action index.

    References keep the representation shallow even for deeply nested scripts.
    An invalid control sequence returns every action as an unresolved root;
    partial guesses about parents or branches are never published as a tree.
    Group keys on other action families remain opaque action data.
    """
    nodes, roots, stack, seen_groups, issues = [], [], [], set(), []
    max_depth = 0

    def issue(code, index):
        issues.append({"code": code, "sourceIndex": index})

    def attach(node, parent):
        node["parentSourceIndex"] = parent
        if parent is None:
            roots.append(node["sourceIndex"])
        else:
            nodes[parent]["childSourceIndices"].append(node["sourceIndex"])

    for index, action in enumerate(actions):
        node = {"sourceIndex": index, "role": "ACTION", "parentSourceIndex": None,
                "childSourceIndices": []}
        nodes.append(node)
        identifier = action.get("WFWorkflowActionIdentifier")
        if identifier not in CONTROL_KINDS:
            attach(node, stack[-1]["region"] if stack else None)
            continue

        parameters = action.get("WFWorkflowActionParameters", {})
        mode = parameters.get("WFControlFlowMode")
        group = parameters.get("GroupingIdentifier")
        if type(mode) is not int or mode not in (0, 1, 2):
            issue("NATIVE_CONTROL_MODE_INVALID", index)
            continue
        if not isinstance(group, str) or not group:
            issue("NATIVE_CONTROL_GROUP_INVALID", index)
            continue

        if mode == 0:
            if group in seen_groups:
                issue("NATIVE_CONTROL_GROUP_REUSED", index)
                continue
            attach(node, stack[-1]["region"] if stack else None)
            node.update(role="GROUP_START", controlKind=CONTROL_KINDS[identifier],
                        groupStartSourceIndex=index)
            seen_groups.add(group)
            stack.append({"group": group, "identifier": identifier, "start": index,
                          "region": index, "hasOtherwise": False})
            max_depth = max(max_depth, len(stack))
            continue

        if not stack:
            issue("NATIVE_CONTROL_ORPHAN_BOUNDARY", index)
            continue
        current = stack[-1]
        if group != current["group"]:
            issue("NATIVE_CONTROL_GROUP_MISMATCH", index)
            continue
        if identifier != current["identifier"]:
            issue("NATIVE_CONTROL_KIND_MISMATCH", index)
            continue
        if mode == 1:
            if CONTROL_KINDS[identifier] not in ("conditional", "menu"):
                issue("NATIVE_CONTROL_BRANCH_UNSUPPORTED", index)
                continue
            if current["hasOtherwise"] and CONTROL_KINDS[identifier] == "conditional":
                issue("NATIVE_CONTROL_OTHERWISE_REPEATED", index)
                continue
            attach(node, current["start"])
            node.update(role="GROUP_BRANCH", groupStartSourceIndex=current["start"])
            current["region"] = index
            current["hasOtherwise"] = True
        else:
            attach(node, current["start"])
            node.update(role="GROUP_END", groupStartSourceIndex=current["start"])
            nodes[current["start"]]["endSourceIndex"] = index
            stack.pop()

    for current in stack:
        issue("NATIVE_CONTROL_UNCLOSED", current["start"])
    if issues:
        nodes = [{"sourceIndex": index, "role": "UNRESOLVED",
                  "parentSourceIndex": None, "childSourceIndices": []}
                 for index in range(len(actions))]
        roots = list(range(len(actions)))

    return {
        "schemaVersion": "1.0",
        "basis": "COMPILED_PLIST",
        "uiEvidence": "NOT_OBSERVED",
        "status": "UNRESOLVED" if issues else "WELL_FORMED_SUPPORTED_GROUPS",
        "supportedControlIdentifiers": list(CONTROL_KINDS),
        "actionCount": len(actions),
        "groupCount": None if issues else len(seen_groups),
        "maxControlDepth": None if issues else max_depth,
        "rootSourceIndices": roots,
        "nodes": nodes,
        "issues": issues,
    }
