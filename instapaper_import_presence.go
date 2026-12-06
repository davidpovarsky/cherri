package main

// The omitted parameter-container contract is intentionally limited to the
// native Instapaper bookmark lookup action. It restores source shape, never parameter values.
const instapaperPresenceIdentifier = "is.workflow.actions.instapaper.get"
const instapaperAbsentParametersKey = "InstapaperAbsentParameters"

// instapaperAbsentParametersCandidate admits only an originally absent, empty
// container whose identifier/semantic hash is unique in the original document.
// An explicit empty dictionary or a metadata-only duplicate is not this witness.
func instapaperAbsentParametersCandidate(recs []NativeActionRecord, index int) bool {
	if index < 0 || index >= len(recs) {
		return false
	}
	rec := recs[index]
	if rec.Identifier != instapaperPresenceIdentifier || rec.HadParametersKey || len(rec.Parameters) != 0 {
		return false
	}
	hash := deterministicSemanticActionHash(instapaperPresenceIdentifier, nil)
	matches := 0
	for _, other := range recs {
		if other.Identifier == instapaperPresenceIdentifier &&
			deterministicSemanticActionHash(other.Identifier, other.Parameters) == hash {
			matches++
		}
	}
	return matches == 1
}

// parseInstapaperAbsentParameters validates the complete narrow presence witness.
// A malformed requested witness skips the whole entry, including its old
// AbsentUUID flag: it must never fall through to index-only legacy recovery.
func parseInstapaperAbsentParameters(entry map[string]any, entries []any) (requested, valid bool) {
	raw, exists := entry[instapaperAbsentParametersKey]
	if entry["Identifier"] != instapaperPresenceIdentifier {
		// A new marker on another identifier is a malformed request, not an
		// invitation to legacy index-only metadata recovery.
		if exists {
			return true, false
		}
		return false, true
	}
	if !exists {
		// An unmarked duplicate must not revive generic AbsentUUID after the
		// marked entry fails its ambiguity check. Index can reject a collision,
		// but can never establish a restoration witness.
		hash, _ := entry["SemanticHash"].(string)
		index, hasIndex := provInt(entry["Index"])
		for _, rawOther := range entries {
			other, ok := rawOther.(map[string]any)
			if !ok || other["Identifier"] != instapaperPresenceIdentifier {
				continue
			}
			if _, marked := other[instapaperAbsentParametersKey]; !marked {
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
	if !ok || hash == "" || hash != deterministicSemanticActionHash(instapaperPresenceIdentifier, nil) {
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
		if ok && other["Identifier"] == instapaperPresenceIdentifier && other["SemanticHash"] == hash {
			matches++
		}
	}
	return true, matches == 1
}

// applyInstapaperAbsentParameters handles a validated presence entry before generic
// metadata restoration. Even if a user has added an unreferenced UUID, metadata
// or semantic input, the entire current action is left untouched. In particular,
// AbsentUUID must not first erase a new UUID and manufacture an empty container.
func applyInstapaperAbsentParameters(e *parsedProvEntry, act map[string]any, idents, hashes []string) bool {
	if !e.instapaperAbsentParameters {
		return false
	}
	if e.identifier != instapaperPresenceIdentifier || act["WFWorkflowActionIdentifier"] != e.identifier ||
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
