package main

// The omitted parameter-container contract is intentionally limited to the
// native Trello lookup action. It restores source shape, never parameter values.
const trelloPresenceIdentifier = "is.workflow.actions.trello.get"
const trelloAbsentParametersKey = "TrelloAbsentParameters"

// trelloAbsentParametersCandidate admits only an originally absent, empty
// container whose identifier/semantic hash is unique in the original document.
// An explicit empty dictionary or a metadata-only duplicate is not this witness.
func trelloAbsentParametersCandidate(recs []NativeActionRecord, index int) bool {
	if index < 0 || index >= len(recs) {
		return false
	}
	rec := recs[index]
	if rec.Identifier != trelloPresenceIdentifier || rec.HadParametersKey || len(rec.Parameters) != 0 {
		return false
	}
	hash := deterministicSemanticActionHash(trelloPresenceIdentifier, nil)
	matches := 0
	for _, other := range recs {
		if other.Identifier == trelloPresenceIdentifier &&
			deterministicSemanticActionHash(other.Identifier, other.Parameters) == hash {
			matches++
		}
	}
	return matches == 1
}

// parseTrelloAbsentParameters validates the complete narrow presence witness.
// A malformed requested witness skips the whole entry, including its old
// AbsentUUID flag: it must never fall through to index-only legacy recovery.
func parseTrelloAbsentParameters(entry map[string]any, entries []any) (requested, valid bool) {
	if entry["Identifier"] != trelloPresenceIdentifier {
		return false, true
	}
	raw, exists := entry[trelloAbsentParametersKey]
	if !exists {
		// An unmarked duplicate must not revive generic AbsentUUID after the
		// marked entry fails its ambiguity check. Index can reject a collision,
		// but can never establish a restoration witness.
		hash, _ := entry["SemanticHash"].(string)
		index, hasIndex := provInt(entry["Index"])
		for _, rawOther := range entries {
			other, ok := rawOther.(map[string]any)
			if !ok || other["Identifier"] != trelloPresenceIdentifier {
				continue
			}
			if _, marked := other[trelloAbsentParametersKey]; !marked {
				continue
			}
			otherIndex, otherHasIndex := provInt(other["Index"])
			if hash == "" || other["SemanticHash"] == hash || (hasIndex && otherHasIndex && index == otherIndex) {
				return true, false
			}
		}
		return false, true
	}
	flag, ok := raw.(bool)
	if !ok || !flag {
		return true, false
	}
	hash, ok := entry["SemanticHash"].(string)
	if !ok || hash == "" || hash != deterministicSemanticActionHash(trelloPresenceIdentifier, nil) {
		return true, false
	}
	if rawMeta, exists := entry["Meta"]; exists {
		meta, ok := rawMeta.(map[string]any)
		if !ok || len(meta) != 0 {
			return true, false
		}
	}
	absentUUID, ok := entry["AbsentUUID"].(bool)
	if !ok || !absentUUID {
		return true, false
	}
	matches := 0
	for _, rawEntry := range entries {
		other, ok := rawEntry.(map[string]any)
		if ok && other["Identifier"] == trelloPresenceIdentifier && other["SemanticHash"] == hash {
			matches++
		}
	}
	return true, matches == 1
}

// applyTrelloAbsentParameters handles a validated presence entry before generic
// metadata restoration. Even if a user has added an unreferenced UUID, metadata
// or semantic input, the entire current action is left untouched. In particular,
// AbsentUUID must not first erase a new UUID and manufacture an empty container.
func applyTrelloAbsentParameters(e *parsedProvEntry, act map[string]any, idents, hashes []string) bool {
	if !e.trelloAbsentParameters {
		return false
	}
	if e.identifier != trelloPresenceIdentifier || act["WFWorkflowActionIdentifier"] != e.identifier ||
		e.semanticHash == "" || e.semanticHash != deterministicSemanticActionHash(e.identifier, nil) {
		return true
	}
	matches := 0
	for i, identifier := range idents {
		if identifier == e.identifier && i < len(hashes) && hashes[i] == e.semanticHash {
			matches++
		}
	}
	if matches != 1 {
		return true
	}
	if raw, present := act["WFWorkflowActionParameters"]; present {
		params, ok := raw.(map[string]any)
		if !ok || len(params) != 0 {
			return true
		}
	}
	delete(act, "WFWorkflowActionParameters")
	return true
}
