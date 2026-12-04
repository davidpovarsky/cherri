package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// These are synthetic receipt controls, not an actual Docs build or D03 pass.
func TestDocumentationSiteActionIdentityMetadata(t *testing.T) {
	var fields = []string{"actionHeadingCount", "actionSearchSectionCount", "actionPageSearchEntries", "actionAnchorBindingsVerified"}
	var cases = []struct {
		name        string
		change      func(map[string]any)
		wantCurrent bool
		wantError   bool
		duplicate   bool
	}{
		{name: "current-four-fields", wantCurrent: true},
		{name: "historical-fields-omitted", change: func(value map[string]any) {
			for _, field := range fields {
				delete(value, field)
			}
		}},
		{name: "all-current-fields-null", wantError: true, change: func(value map[string]any) {
			for _, field := range fields {
				value[field] = nil
			}
		}},
		{name: "heading-count-differs-from-rendered-signatures", wantError: true, change: func(value map[string]any) { value["actionHeadingCount"] = 4 }},
		{name: "heading-count-below-native-count", wantError: true, change: func(value map[string]any) { value["nativeActionCount"] = 6 }},
		{name: "zero-heading-count", wantError: true, change: func(value map[string]any) { value["actionHeadingCount"] = 0 }},
		{name: "negative-section-count", wantError: true, change: func(value map[string]any) { value["actionSearchSectionCount"] = -1 }},
		{name: "zero-section-count", wantError: true, change: func(value map[string]any) { value["actionSearchSectionCount"] = 0 }},
		{name: "missing-page-overview", wantError: true, change: func(value map[string]any) { value["actionPageSearchEntries"] = 0 }},
		{name: "duplicate-page-overview", wantError: true, change: func(value map[string]any) { value["actionPageSearchEntries"] = 2 }},
		{name: "sections-do-not-cover-action-search", wantError: true, change: func(value map[string]any) { value["actionSearchSectionCount"] = 2 }},
		{name: "action-search-exceeds-complete-search", wantError: true, change: func(value map[string]any) { value["searchEntries"] = 3 }},
		{name: "unverified-anchor-bindings", wantError: true, change: func(value map[string]any) { value["actionAnchorBindingsVerified"] = false }},
		{name: "string-count", wantError: true, change: func(value map[string]any) { value["actionHeadingCount"] = "5" }},
		{name: "fractional-count", wantError: true, change: func(value map[string]any) { value["actionHeadingCount"] = 5.5 }},
		{name: "exponent-count-is-not-literal-integer", wantError: true, change: func(value map[string]any) { value["actionHeadingCount"] = json.Number("5e0") }},
		{name: "integer-count-overflow", wantError: true, change: func(value map[string]any) { value["actionHeadingCount"] = json.Number("9223372036854775808") }},
		{name: "boolean-count", wantError: true, change: func(value map[string]any) { value["actionHeadingCount"] = true }},
		{name: "array-count", wantError: true, change: func(value map[string]any) { value["actionHeadingCount"] = []int{5} }},
		{name: "string-verified-flag", wantError: true, change: func(value map[string]any) { value["actionAnchorBindingsVerified"] = "true" }},
		{name: "unknown-field-still-rejected", wantError: true, change: func(value map[string]any) { value["unreviewedActionIdentity"] = true }},
		{name: "duplicate-field-still-rejected", wantError: true, duplicate: true},
	}
	for _, field := range fields {
		var field = field
		cases = append(cases, struct {
			name        string
			change      func(map[string]any)
			wantCurrent bool
			wantError   bool
			duplicate   bool
		}{name: "missing-" + field, wantError: true, change: func(value map[string]any) { delete(value, field) }})
		cases = append(cases, struct {
			name        string
			change      func(map[string]any)
			wantCurrent bool
			wantError   bool
			duplicate   bool
		}{name: "null-" + field, wantError: true, change: func(value map[string]any) { value[field] = nil }})
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var value = map[string]any{"formatVersion": 2, "nativeActionCount": 3, "renderedReferenceSignatures": 5,
				"searchEntries": 7, "actionSearchEntries": 4, "actionHeadingCount": 5,
				"actionSearchSectionCount": 3, "actionPageSearchEntries": 1, "actionAnchorBindingsVerified": true}
			if test.change != nil {
				test.change(value)
			}
			var raw = documentationModelJSON(t, value)
			if test.duplicate {
				raw = append(bytes.TrimSuffix(bytes.TrimSpace(raw), []byte("}")), []byte(`,"actionHeadingCount":5}`)...)
			}
			var build documentationSiteBuild
			var err = decodeDocumentationJSON(raw, &build)
			var counts *documentationActionIdentityCounts
			if err == nil {
				counts, err = documentationSiteActionIdentities(build)
			}
			if test.wantError {
				if err == nil {
					t.Fatal("invalid or incomplete action identity receipt was accepted")
				}
				return
			}
			if err != nil || (counts != nil) != test.wantCurrent {
				t.Fatalf("unexpected historical/current metadata outcome: counts=%+v err=%v", counts, err)
			}
			if counts != nil && *counts != (documentationActionIdentityCounts{Headings: 5, Sections: 3, Pages: 1}) {
				t.Fatalf("actual receipt counts were not retained: %+v", counts)
			}
		})
	}
}

func TestDocumentationSiteActionIdentityConsumerControls(t *testing.T) {
	var model = newDocumentationIntakeModel(t)
	var base = documentationCopyBytes(model.docBytes)
	base["docs-actions.md"] = []byte("# Actions\n\n## Module: General\n\n### `show`\n\n### `wait`\n")
	base["published-actions.html"] = []byte(`<h1 id="actions">Actions</h1><h2 id="general">Module: General</h2><h3 id="show">show</h3><h3 id="wait">wait</h3>`)
	base["published-search-data.json"] = documentationModelJSON(t, map[string]any{
		"0": map[string]string{"doc": "Actions", "title": "Module: General", "content": "show wait",
			"url": "/cherrilang.org/fork-language/actions#general", "relUrl": "/fork-language/actions#general"},
		"1": map[string]string{"doc": "Actions", "title": "Actions", "content": "show wait",
			"url": "/cherrilang.org/fork-language/actions", "relUrl": "/fork-language/actions"},
		"2": map[string]string{"doc": "Triggers", "title": "notification", "content": "WFNotificationTrigger",
			"url": "/cherrilang.org/fork-language/triggers#notification", "relUrl": "/fork-language/triggers#notification"},
	})
	documentationMutateJSON(t, base, "documentation-site-build.json", func(value map[string]any) {
		value["nativeActionCount"], value["renderedReferenceSignatures"] = 2, 2
		value["searchEntries"], value["actionSearchEntries"] = 3, 2
		value["actionHeadingCount"], value["actionSearchSectionCount"] = 2, 1
		value["actionPageSearchEntries"], value["actionAnchorBindingsVerified"] = 1, true
	})
	// Names and diagnostics come from the original Python producer, independently
	// of the Go consumer's required-control array.
	var added = [][2]string{
		{"missing-action-heading-with-text-retained", "rendered action page lost canonical heading identities"},
		{"missing-action-anchor-with-text-retained", "rendered action page lost unique action anchors"},
		{"broken-action-heading-self-link", "rendered action page has an unbound action heading link"},
		{"broken-action-heading-accessible-label", "rendered action page has an unbound action heading link"},
		{"duplicate-action-anchor-with-text-retained", "rendered action page lost unique action anchors"},
		{"changed-action-heading-with-signature-retained", "rendered action page lost canonical heading identities"},
		{"broken-action-search-anchor-with-text-retained", "action search index lost canonical section anchors"},
		{"duplicate-action-search-module-with-text-retained", "action search index lost canonical section anchors"},
		{"unbound-action-search-page-title", "action search index lost canonical section anchors"},
		{"action-search-name-prefix-is-not-identity", "action search index lost action identity in its canonical section"},
	}
	documentationMutateJSON(t, base, "documentation-site-controls.json", func(value map[string]any) {
		var controls = value["controls"].([]any)
		for _, item := range added {
			controls = append(controls, map[string]any{"name": item[0], "rejected": true, "diagnostic": item[1]})
		}
		value["controls"], value["passed"] = controls, len(controls)
	})
	var validate = func(t *testing.T, data map[string][]byte) error {
		t.Helper()
		var sources = map[string]string{}
		for i, path := range documentationSourcePaths {
			sources[path] = nativeEncodingDigest(data[documentationSourceArtifacts[i]])
		}
		documentationMutateJSON(t, data, "documentation-site-build.json", func(value map[string]any) {
			value["sourceReferenceSha256"] = sources["fork-language/actions.md"]
			value["renderedActionPageSha256"] = nativeEncodingDigest(data["published-actions.html"])
			value["searchIndexSha256"] = nativeEncodingDigest(data["published-search-data.json"])
		})
		var report documentationConsumerReport
		if err := decodeDocumentationJSON(data["documentation-consumers.json"], &report); err != nil {
			t.Fatal(err)
		}
		report.SiteBuildSHA256 = nativeEncodingDigest(data["documentation-site-build.json"])
		report.SiteControlsSHA256 = nativeEncodingDigest(data["documentation-site-controls.json"])
		report.DeploymentSHA256 = nativeEncodingDigest(data["documentation-site-deployment.json"])
		for i := range report.HTTPObservations {
			var observation = &report.HTTPObservations[i]
			observation.Bytes = len(data[observation.Artifact])
			observation.SHA256 = nativeEncodingDigest(data[observation.Artifact])
		}
		var identities = map[string]EvidenceArtifact{}
		for name, raw := range data {
			identities[name] = EvidenceArtifact{SHA256: nativeEncodingDigest(raw)}
		}
		var pins documentationPins
		if err := decodeDocumentationJSON(data["documentation-compatibility-manifest.json"], &pins); err != nil {
			t.Fatal(err)
		}
		return validateDocumentationSite(report, data, identities, pins, sources)
	}
	for _, test := range []struct {
		name    string
		legacy  bool
		change  func(map[string][]byte)
		wantErr string
	}{
		{name: "historical-nine-controls", legacy: true},
		{name: "complete-current-nineteen-controls"},
		{name: "current-metadata-cannot-use-old-nine-controls", wantErr: "site causal control receipt is incomplete", change: func(data map[string][]byte) {
			data["documentation-site-controls.json"] = append([]byte{}, model.docBytes["documentation-site-controls.json"]...)
		}},
		{name: "current-controls-cannot-omit-current-fields", wantErr: "site causal control receipt is incomplete", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-build.json", func(value map[string]any) {
				for _, name := range []string{"actionHeadingCount", "actionSearchSectionCount", "actionPageSearchEntries", "actionAnchorBindingsVerified"} {
					delete(value, name)
				}
			})
		}},
		{name: "unverified-anchor-flag-reaches-real-site-consumer", wantErr: "action identity metadata", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-build.json", func(value map[string]any) { value["actionAnchorBindingsVerified"] = false })
		}},
		{name: "internally-consistent-heading-count-must-match-source", wantErr: "canonical action heading count", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-build.json", func(value map[string]any) {
				value["actionHeadingCount"], value["renderedReferenceSignatures"], value["nativeActionCount"] = 3, 3, 3
			})
		}},
		{name: "duplicate-source-heading-identity", wantErr: "canonical action heading identity", change: func(data map[string][]byte) {
			data["docs-actions.md"] = bytes.ReplaceAll(data["docs-actions.md"], []byte("### `wait`"), []byte("### `show`"))
		}},
		{name: "same-search-total-with-wrong-section-overview-split", wantErr: "action search section or overview count", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "published-search-data.json", func(value map[string]any) {
				var item = value["0"].(map[string]any)
				item["relUrl"], item["url"] = "/fork-language/actions", "/cherrilang.org/fork-language/actions"
			})
		}},
		{name: "missing-new-control", wantErr: "site causal control receipt is incomplete", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) {
				value["controls"], value["passed"] = value["controls"].([]any)[:18], 18
			})
		}},
		{name: "reordered-new-controls", wantErr: "site causal scenario", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) {
				var controls = value["controls"].([]any)
				controls[9], controls[10] = controls[10], controls[9]
			})
		}},
		{name: "duplicate-new-control", wantErr: "site causal scenario", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) {
				var controls = value["controls"].([]any)
				controls[18] = controls[17]
			})
		}},
		{name: "new-control-did-not-reject", wantErr: "site causal scenario", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) {
				value["controls"].([]any)[18].(map[string]any)["rejected"] = false
			})
		}},
		{name: "new-control-unrelated-diagnostic", wantErr: "site causal scenario", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) {
				value["controls"].([]any)[18].(map[string]any)["diagnostic"] = "an unrelated setup failure"
			})
		}},
		{name: "current-controls-skipped", wantErr: "site causal control receipt is incomplete", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) { value["skipped"] = 1 })
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var data = documentationCopyBytes(base)
			if test.legacy {
				data = documentationCopyBytes(model.docBytes)
			}
			if test.change != nil {
				test.change(data)
			}
			var err = validate(t, data)
			if test.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("expected causal rejection %q, got %v", test.wantErr, err)
			}
		})
	}
}
