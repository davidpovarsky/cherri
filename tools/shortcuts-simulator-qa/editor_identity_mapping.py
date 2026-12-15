"""One-to-one occurrence bindings from independently exposed AX identities.

Native and observed sequence positions, text and geometry are never identity
oracles. Missing captures and unrelated extra cards must not shift valid later
bindings. A binding proves identity only; visibility, values, capture provenance
and sequence order still have their own acceptance requirements.
"""
from collections import Counter, defaultdict
import hashlib


def action_identity_mapping(actions, cards):
    expected = []
    expected_uuids = defaultdict(list)
    expected_kinds = defaultdict(list)
    observed_uuids = defaultdict(list)
    observed_kinds = defaultdict(list)
    for index, action in enumerate(actions):
        params = action.get("WFWorkflowActionParameters", {})
        uuid = params.get("UUID")
        uuid_hash = hashlib.sha256(uuid.lower().encode("utf-8")).hexdigest() if isinstance(uuid, str) and uuid else None
        kind = action.get("WFWorkflowActionIdentifier")
        kind = kind if isinstance(kind, str) and kind else None
        expected.append((uuid_hash, kind, uuid not in (None, "") and not isinstance(uuid, str)))
        if uuid_hash:
            expected_uuids[uuid_hash].append(index)
        if kind:
            expected_kinds[kind].append(index)
    for index, card in enumerate(cards):
        for uuid in set(card["nativeUUIDDigests"]):
            observed_uuids[uuid].append(index)
        # Contradictory descendants cannot establish a binding, but their
        # identity claims must also prevent a false "globally unique" fallback.
        for kind in set(card["nativeIdentifiers"] + card["nativeIdentifierConflicts"]):
            observed_kinds[kind].append(index)

    bindings = []
    for index, (uuid, kind, invalid_uuid) in enumerate(expected):
        binding = {"sourceIndex": index, "observedIndex": None, "basis": "NONE",
                   "status": "UNEXPOSED", "candidateObservedIndices": [],
                   "reason": "no unique independent occurrence identity"}
        bindings.append(binding)
        if invalid_uuid:
            binding.update(status="CONFLICT", reason="native UUID is not a string")
            continue
        if uuid and len(expected_uuids[uuid]) != 1:
            # Do not materialize an all-to-all candidate matrix for a repeated
            # malformed UUID. No member can establish a distinct occurrence.
            binding.update(status="AMBIGUOUS", reason="native UUID is duplicated")
            continue
        candidates = observed_uuids.get(uuid, []) if uuid else []
        if candidates:
            binding["candidateObservedIndices"] = list(candidates)
            if len(candidates) != 1:
                binding.update(status="AMBIGUOUS", reason="observed UUID is duplicated")
                continue
            selected = candidates[0]
            card = cards[selected]
            if len(card["nativeUUIDDigests"]) != 1 or card["nativeIdentifierConflicts"]:
                binding.update(status="AMBIGUOUS", reason="observed card has conflicting identities")
                continue
            if card["nativeIdentifiers"] and card["nativeIdentifiers"] != [kind]:
                binding.update(status="CONFLICT", reason="observed UUID and action kind disagree")
                continue
            binding.update(observedIndex=selected, basis="UUID", status="BOUND", reason=None)
            continue
        if not kind or len(expected_kinds[kind]) != 1:
            continue
        candidates = observed_kinds.get(kind, [])
        binding["candidateObservedIndices"] = list(candidates)
        if len(candidates) != 1:
            if candidates:
                binding.update(status="AMBIGUOUS", reason="observed action kind is not unique")
            continue
        selected = candidates[0]
        card = cards[selected]
        if card["nativeIdentifierConflicts"] or len(card["nativeIdentifiers"]) != 1:
            binding.update(status="AMBIGUOUS", reason="observed card has conflicting action kinds")
        elif card["nativeUUIDDigests"]:
            binding.update(status="CONFLICT", reason="observed UUID has no matching native UUID")
        else:
            binding.update(observedIndex=selected, basis="UNIQUE_NATIVE_IDENTIFIER", status="BOUND", reason=None)

    assigned = Counter(binding["observedIndex"] for binding in bindings if binding["status"] == "BOUND")
    for binding in bindings:
        if binding["status"] == "BOUND" and assigned[binding["observedIndex"]] != 1:
            binding.update(observedIndex=None, basis="NONE", status="AMBIGUOUS",
                           reason="observation is claimed by multiple native occurrences")

    ordered = [binding for binding in bindings if binding["status"] == "BOUND"]
    conflicts = set()
    largest = -1
    for binding in ordered:
        if binding["observedIndex"] < largest:
            conflicts.add(binding["sourceIndex"])
        largest = max(largest, binding["observedIndex"])
    smallest = len(cards)
    for binding in reversed(ordered):
        if binding["observedIndex"] > smallest:
            conflicts.add(binding["sourceIndex"])
        smallest = min(smallest, binding["observedIndex"])

    inverse = {binding["observedIndex"]: binding for binding in ordered}
    observations = [{"observedIndex": index, "sourceIndex": inverse[index]["sourceIndex"] if index in inverse else None,
                     "basis": inverse[index]["basis"] if index in inverse else "NONE",
                     "evidence": [dict(item) for item in card["evidence"]]}
                    for index, card in enumerate(cards)]
    return {"schemaVersion": "1.0", "basis": "EXPOSED_AX_NATIVE_IDENTITY",
            "scope": "IDENTITY_ONLY_NOT_VALUE_OR_CAPTURE_ACCEPTANCE",
            "sourceCount": len(actions), "observedCount": len(cards),
            "boundCount": len(ordered), "bindings": bindings, "observations": observations,
            "unboundSourceIndices": [binding["sourceIndex"] for binding in bindings if binding["status"] != "BOUND"],
            "unboundObservedIndices": [index for index in range(len(cards)) if index not in inverse],
            "orderConflictingSourceIndices": sorted(conflicts)}


def comparison_observation_index(binding, unbound_observations, observation_count):
    """Choose an explicitly unbound diagnostic candidate without stealing proof.

    Existing consumers can still inspect unknown positional observations. Such
    rows carry basis NONE and cannot gain MATCH from that diagnostic position.
    """
    if binding["status"] == "BOUND":
        return binding["observedIndex"]
    candidates = [index for index in binding["candidateObservedIndices"] if index in unbound_observations]
    if len(candidates) == 1:
        return candidates[0]
    position = binding["sourceIndex"]
    if position < observation_count and position in unbound_observations:
        return position
    return None
