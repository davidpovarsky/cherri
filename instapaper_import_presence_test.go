package main

import (
	"strings"
	"testing"

	"howett.net/plist"
)

func instapaperPresenceTestRecord(params map[string]any, present bool) NativeActionRecord {
	return NativeActionRecord{Identifier: instapaperPresenceIdentifier, Parameters: params, HadParametersKey: present}
}

func TestAppleBuiltinReadingPublishingAbsentParametersWitness(t *testing.T) {
	absent := instapaperPresenceTestRecord(nil, false)
	for _, tc := range []struct {
		name  string
		recs  []NativeActionRecord
		index int
		want  bool
	}{
		{"unique_absent", []NativeActionRecord{absent}, 0, true},
		{"explicit_empty", []NativeActionRecord{instapaperPresenceTestRecord(map[string]any{}, true)}, 0, false},
		{"inconsistent_nonempty", []NativeActionRecord{instapaperPresenceTestRecord(map[string]any{"WFInstapaperFolder": "synthetic-folder"}, false)}, 0, false},
		{"inconsistent_uuid", []NativeActionRecord{instapaperPresenceTestRecord(map[string]any{"UUID": "new"}, false)}, 0, false},
		{"wrong_identifier", []NativeActionRecord{{Identifier: "is.workflow.actions.nothing"}}, 0, false},
		{"duplicate_absent", []NativeActionRecord{absent, absent}, 0, false},
		{"duplicate_explicit_empty", []NativeActionRecord{absent, instapaperPresenceTestRecord(map[string]any{}, true)}, 0, false},
		{"duplicate_metadata_only", []NativeActionRecord{absent, instapaperPresenceTestRecord(map[string]any{"UUID": "different"}, true)}, 0, false},
		{"distinct_semantic_lookup", []NativeActionRecord{absent, instapaperPresenceTestRecord(map[string]any{"WFInstapaperFolder": "synthetic-folder"}, true)}, 0, true},
		{"negative_index", []NativeActionRecord{absent}, -1, false},
		{"past_end", []NativeActionRecord{absent}, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := instapaperAbsentParametersCandidate(tc.recs, tc.index); got != tc.want {
				t.Fatalf("source witness = %t, want %t", got, tc.want)
			}
			prov := buildImportProvenance(tc.recs)
			entries := prov["Actions"].([]any)
			flagged := false
			for _, raw := range entries {
				entry := raw.(map[string]any)
				if index, _ := provInt(entry["Index"]); index == tc.index {
					flagged, _ = entry[instapaperAbsentParametersKey].(bool)
				}
			}
			if flagged != tc.want {
				t.Fatalf("serialized source witness = %t, want %t", flagged, tc.want)
			}
		})
	}
}

func TestAppleBuiltinReadingPublishingAbsentParametersRestoration(t *testing.T) {
	type fixture struct {
		prov   map[string]any
		entry  map[string]any
		action map[string]any
	}
	for _, tc := range []struct {
		name       string
		mutate     func(*fixture)
		wantAbsent bool
	}{
		{"empty_current", nil, true},
		{"already_absent", func(f *fixture) { delete(f.action, "WFWorkflowActionParameters") }, true},
		{"explicit_original_empty", func(f *fixture) {
			f.prov = buildImportProvenance([]NativeActionRecord{instapaperPresenceTestRecord(map[string]any{}, true)})
		}, false},
		{"new_item_type", func(f *fixture) {
			f.action["WFWorkflowActionParameters"] = map[string]any{"WFInstapaperFolder": "synthetic-folder"}
		}, false},
		{"new_empty_string", func(f *fixture) { f.action["WFWorkflowActionParameters"] = map[string]any{"FutureInstapaperField": ""} }, false},
		{"new_false", func(f *fixture) {
			f.action["WFWorkflowActionParameters"] = map[string]any{"FutureInstapaperField": false}
		}, false},
		{"new_empty_array", func(f *fixture) {
			f.action["WFWorkflowActionParameters"] = map[string]any{"FutureInstapaperField": []any{}}
		}, false},
		{"new_empty_dictionary", func(f *fixture) {
			f.action["WFWorkflowActionParameters"] = map[string]any{"FutureInstapaperField": map[string]any{}}
		}, false},
		{"new_unreferenced_uuid", func(f *fixture) {
			f.action["WFWorkflowActionParameters"] = map[string]any{"UUID": "new-unreferenced-uuid"}
		}, false},
		{"new_output_name", func(f *fixture) {
			f.action["WFWorkflowActionParameters"] = map[string]any{"CustomOutputName": "Edited"}
		}, false},
		{"new_grouping_metadata", func(f *fixture) {
			f.action["WFWorkflowActionParameters"] = map[string]any{"GroupingIdentifier": "new-group"}
		}, false},
		{"new_show_metadata", func(f *fixture) { f.action["WFWorkflowActionParameters"] = map[string]any{"ShowWhenRun": false} }, false},
		{"invalid_current_container", func(f *fixture) { f.action["WFWorkflowActionParameters"] = "opaque-invalid-container" }, false},
		{"missing_hash", func(f *fixture) { delete(f.entry, "SemanticHash") }, false},
		{"empty_hash", func(f *fixture) { f.entry["SemanticHash"] = "" }, false},
		{"stale_hash", func(f *fixture) {
			f.entry["SemanticHash"] = deterministicSemanticActionHash(instapaperPresenceIdentifier, map[string]any{"WFInstapaperFolder": "synthetic-folder"})
		}, false},
		{"invalid_hash_type", func(f *fixture) { f.entry["SemanticHash"] = int64(0) }, false},
		{"missing_identifier", func(f *fixture) { delete(f.entry, "Identifier") }, false},
		{"changed_current_identifier", func(f *fixture) { f.action["WFWorkflowActionIdentifier"] = "is.workflow.actions.nothing" }, false},
		{"wrong_source_identifier", func(f *fixture) {
			f.entry["Identifier"] = "is.workflow.actions.nothing"
			f.entry["SemanticHash"] = deterministicSemanticActionHash("is.workflow.actions.nothing", nil)
			f.action["WFWorkflowActionIdentifier"] = "is.workflow.actions.nothing"
		}, false},
		{"injected_metadata", func(f *fixture) { f.entry["Meta"] = map[string]any{"UUID": "stale"} }, false},
		{"invalid_metadata_type", func(f *fixture) { f.entry["Meta"] = "opaque" }, false},
		{"missing_absent_uuid", func(f *fixture) { delete(f.entry, "AbsentUUID") }, false},
		{"false_absent_uuid", func(f *fixture) { f.entry["AbsentUUID"] = false }, false},
		{"invalid_presence_flag", func(f *fixture) { f.entry[instapaperAbsentParametersKey] = "true" }, false},
		{"disabled_presence_flag", func(f *fixture) { f.entry[instapaperAbsentParametersKey] = false }, false},
		{"changed_count", func(f *fixture) { f.prov["Count"] = int64(2) }, false},
		{"duplicate_provenance", func(f *fixture) { f.prov["Actions"] = []any{f.entry, deepClonePlistMap(f.entry)} }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prov := buildImportProvenance([]NativeActionRecord{instapaperPresenceTestRecord(nil, false)})
			f := fixture{prov: prov, entry: prov["Actions"].([]any)[0].(map[string]any),
				action: map[string]any{"WFWorkflowActionIdentifier": instapaperPresenceIdentifier, "WFWorkflowActionParameters": map[string]any{}}}
			if tc.mutate != nil {
				tc.mutate(&f)
			}
			before := deepClonePlistMap(f.action)
			applyImportProvenanceToCompiledActions(f.prov, []any{f.action})
			_, present := f.action["WFWorkflowActionParameters"]
			if present == tc.wantAbsent {
				t.Fatalf("parameter-container presence = %t, want absent %t", present, tc.wantAbsent)
			}
			if tc.wantAbsent {
				delete(before, "WFWorkflowActionParameters")
			}
			if !plistValuesStrictlyEqual(before, f.action) {
				t.Fatalf("provenance changed another field at %s", firstPlistDiffPath(before, f.action, ""))
			}
		})
	}
}

func TestAppleBuiltinReadingPublishingAbsentParametersReorderAndDuplicates(t *testing.T) {
	other := NativeActionRecord{Identifier: "com.example.synthetic.other", Parameters: map[string]any{"payload": "kept"}, HadParametersKey: true}
	recs := []NativeActionRecord{instapaperPresenceTestRecord(nil, false), other}
	for _, tc := range []struct {
		name                      string
		duplicate, referencedUUID bool
	}{
		{"unique_reordered", false, false},
		{"duplicate_current_identity", true, false},
		{"new_referenced_uuid", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prov := buildImportProvenance(recs)
			instapaper := map[string]any{"WFWorkflowActionIdentifier": instapaperPresenceIdentifier, "WFWorkflowActionParameters": map[string]any{}}
			second := map[string]any{"WFWorkflowActionIdentifier": other.Identifier, "WFWorkflowActionParameters": deepClonePlistMap(other.Parameters)}
			if tc.duplicate {
				second["WFWorkflowActionIdentifier"] = instapaperPresenceIdentifier
				second["WFWorkflowActionParameters"] = map[string]any{}
			}
			if tc.referencedUUID {
				instapaper["WFWorkflowActionParameters"] = map[string]any{"UUID": "new-live-uuid"}
				second["WFWorkflowActionParameters"] = map[string]any{"input": p15AcceptanceRef("new-live-uuid", nil)}
			}
			compiled := []any{second, instapaper}
			before := deepClonePlistValue(compiled)
			applyImportProvenanceToCompiledActions(prov, compiled)
			_, present := instapaper["WFWorkflowActionParameters"]
			if tc.duplicate || tc.referencedUUID {
				if !present || !plistValuesStrictlyEqual(before, compiled) {
					t.Fatal("ambiguous identity or a new live UUID was changed")
				}
			} else {
				if present || !plistValuesStrictlyEqual(second["WFWorkflowActionParameters"], other.Parameters) {
					t.Fatal("unique reordered source witness did not preserve exact shape")
				}
			}
		})
	}
}

func TestAppleBuiltinReadingPublishingAbsentParametersNativeImport(t *testing.T) {
	absent := func() map[string]any {
		return map[string]any{"WFWorkflowActionIdentifier": instapaperPresenceIdentifier}
	}
	explicit := func() map[string]any { return p15AcceptanceAction(instapaperPresenceIdentifier, map[string]any{}) }
	other := func(value string) map[string]any {
		return p15AcceptanceAction("com.example.synthetic.other", map[string]any{"payload": value})
	}
	for _, tc := range []struct {
		name    string
		actions []any
		index   int
		natural bool
	}{
		{"single_absent", []any{absent()}, 0, true},
		{"single_explicit_empty", []any{explicit()}, 0, true},
		{"unique_inside_workflow", []any{other("before"), absent(), other("after")}, 1, true},
		{"duplicate_absent", []any{absent(), absent()}, 0, false},
		{"duplicate_explicit_empty", []any{absent(), explicit()}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := baseTestHeader()
			root["WFWorkflowActions"] = tc.actions
			for _, o := range p15NativeImportRoundTrip(t, "instapaper-presence-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity != "hybrid" {
					continue
				}
				want := "EXACT_NATIVE_FALLBACK"
				if tc.natural {
					want = "NATURAL_VERIFIED"
				}
				if o.plan == nil || len(o.plan.Decisions) != len(tc.actions) || o.plan.Decisions[tc.index].Classification != want {
					t.Fatalf("presence candidate at %d did not retain classification %s", tc.index, want)
				}
				if tc.natural && !strings.Contains(o.source, "getInstapaperBookmarks(") {
					t.Fatal("named Instapaper lookup is missing from accepted natural import")
				}
			}
		})
	}
}

func TestAppleBuiltinReadingPublishingAbsentParametersCannotEraseNewUUIDWithInvalidWitness(t *testing.T) {
	for _, kind := range []string{"missing_hash", "stale_hash", "invalid_flag", "disabled_presence_flag", "duplicate_entry", "mixed_duplicate_entry", "mixed_legacy_entry", "injected_metadata"} {
		t.Run(kind, func(t *testing.T) {
			prov := buildImportProvenance([]NativeActionRecord{instapaperPresenceTestRecord(nil, false)})
			entry := prov["Actions"].([]any)[0].(map[string]any)
			switch kind {
			case "missing_hash":
				delete(entry, "SemanticHash")
			case "stale_hash":
				entry["SemanticHash"] = "stale"
			case "invalid_flag":
				entry[instapaperAbsentParametersKey] = "true"
			case "disabled_presence_flag":
				entry[instapaperAbsentParametersKey] = false
			case "mixed_duplicate_entry":
				duplicate := deepClonePlistMap(entry)
				delete(duplicate, instapaperAbsentParametersKey)
				prov["Actions"] = []any{entry, duplicate}
			case "duplicate_entry":
				prov["Actions"] = []any{entry, deepClonePlistMap(entry)}
			case "mixed_legacy_entry":
				duplicate := deepClonePlistMap(entry)
				delete(duplicate, instapaperAbsentParametersKey)
				delete(duplicate, "SemanticHash")
				prov["Actions"] = []any{entry, duplicate}
			case "injected_metadata":
				entry["Meta"] = map[string]any{"UUID": "stale"}
			}
			action := map[string]any{"WFWorkflowActionIdentifier": instapaperPresenceIdentifier,
				"WFWorkflowActionParameters": map[string]any{"UUID": "new-unreferenced-uuid"}}
			before := deepClonePlistMap(action)
			applyImportProvenanceToCompiledActions(prov, []any{action})
			if !plistValuesStrictlyEqual(before, action) {
				t.Fatal("an invalid source witness erased or replaced a newly added UUID")
			}
		})
	}
}

func TestAppleBuiltinReadingPublishingPresenceLeavesUnmarkedOtherMetadataContractsUnchanged(t *testing.T) {
	for _, legacyHash := range []bool{false, true} {
		name := "semantic_hash"
		if legacyHash {
			name = "legacy_index_recovery"
		}
		t.Run(name, func(t *testing.T) {
			params := map[string]any{"WFTextActionText": "kept", "UUID": "original-uuid"}
			prov := buildImportProvenance([]NativeActionRecord{{Identifier: "is.workflow.actions.gettext", Parameters: params, HadParametersKey: true}})
			entry := prov["Actions"].([]any)[0].(map[string]any)
			if legacyHash {
				delete(entry, "SemanticHash")
			}
			action := map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
				"WFWorkflowActionParameters": map[string]any{"WFTextActionText": "kept", "UUID": "replaced", "CustomOutputName": "edited"}}
			applyImportProvenanceToCompiledActions(prov, []any{action})
			if !plistValuesStrictlyEqual(action["WFWorkflowActionParameters"], params) {
				t.Fatal("Instapaper presence handling changed another action's established metadata restoration")
			}
		})
	}
}

func TestAppleBuiltinReadingPublishingPresenceRejectsMarkerOnAnotherIdentifier(t *testing.T) {
	for _, identifier := range []string{"is.workflow.actions.nothing", "is.workflow.actions.gettext", trelloPresenceIdentifier} {
		t.Run(identifier, func(t *testing.T) {
			prov := buildImportProvenance([]NativeActionRecord{instapaperPresenceTestRecord(nil, false)})
			entry := prov["Actions"].([]any)[0].(map[string]any)
			entry["Identifier"] = identifier
			entry["SemanticHash"] = deterministicSemanticActionHash(identifier, nil)
			action := map[string]any{"WFWorkflowActionIdentifier": identifier, "WFWorkflowActionParameters": map[string]any{"UUID": "new-unreferenced-uuid"}}
			before := deepClonePlistMap(action)
			applyImportProvenanceToCompiledActions(prov, []any{action})
			if !plistValuesStrictlyEqual(before, action) {
				t.Fatal("a marker on another identifier changed the authored action")
			}
		})
	}
}
