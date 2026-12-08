package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Synthetic receipt controls exercise intake rejection. They do not publish a
// site, install a Skill, execute an Apple app, or establish production D03.
type documentationPreviewModel struct {
	pins     documentationPins
	consumer EvidenceRecord
	docBytes map[string][]byte
}

func newDocumentationPreviewModel(t *testing.T) *documentationPreviewModel {
	t.Helper()
	var model = newDocumentationIntakeModel(t)
	var data = model.docBytes
	var docs = os.Getenv("CHERRI_D03_DOCS_REPO")
	var source = resolveRepoRoot()
	data["docs-actions.md"] = bytes.Replace(data["docs-actions.md"], []byte("## show\n"), []byte("## Module: General\n\n### `show`\n"), 1)
	data[documentationPreviewArtifact] = []byte("---\ntitle: Shortcut Preview\npermalink: /fork-language/preview\n---\n\n# Shortcut Preview\n")
	documentationModelWrite(t, filepath.Join(docs, "fork-language/actions.md"), data["docs-actions.md"])
	documentationModelWrite(t, filepath.Join(docs, documentationPreviewSource), data[documentationPreviewArtifact])
	documentationModelGit(t, docs, "add", ".")
	documentationModelGit(t, docs, "commit", "-q", "-m", "Synthetic source-bound Preview contract")
	model.pins.DocsCommit = documentationModelGit(t, docs, "rev-parse", "HEAD")
	data["documentation-compatibility-manifest.json"] = documentationModelJSON(t, model.pins)
	documentationModelWrite(t, filepath.Join(source, "skills/cherri-shortcuts/compatibility-manifest.json"), data["documentation-compatibility-manifest.json"])
	documentationModelGit(t, source, "add", ".")
	documentationModelGit(t, source, "commit", "-q", "-m", "Synthetic Preview consumer tuple")
	var implementation = documentationModelGit(t, source, "rev-parse", "HEAD")
	for i, value := range model.consumer.Command {
		if value == model.consumer.ImplementationSHA {
			model.consumer.Command[i] = implementation
		}
	}
	model.consumer.ImplementationSHA = implementation
	data[documentationPreviewHTTPArtifact] = []byte("<h1>Shortcut Preview</h1><p>Synthetic public receipt body</p>")
	documentationMutateJSON(t, data, "published-search-data.json", func(value map[string]any) {
		value["action-overview"] = map[string]string{"doc": "Actions", "title": "Actions", "content": "show",
			"relUrl": "/fork-language/actions", "url": "/cherrilang.org/fork-language/actions"}
		value["preview-overview"] = map[string]string{"doc": "Shortcut Preview", "title": "Shortcut Preview", "content": "Local shortcut selection",
			"relUrl": "/fork-language/preview", "url": "/cherrilang.org/fork-language/preview"}
	})
	documentationMutateJSON(t, data, "documentation-site-build.json", func(value map[string]any) {
		var routes []string
		for _, route := range value["currentSearchRoutes"].([]any) {
			routes = append(routes, route.(string))
		}
		routes = append(routes, "/cherrilang.org/fork-language/preview")
		sort.Strings(routes)
		value["currentSearchRoutes"], value["docsCommit"] = routes, model.pins.DocsCommit
		value["sourceReferenceSha256"] = nativeEncodingDigest(data["docs-actions.md"])
		value["searchEntries"], value["actionSearchEntries"] = 4, 2
		value["actionHeadingCount"], value["actionSearchSectionCount"] = 1, 1
		value["actionPageSearchEntries"], value["actionAnchorBindingsVerified"] = 1, true
		value["searchIndexSha256"] = nativeEncodingDigest(data["published-search-data.json"])
		value["sourcePreviewPageSha256"] = nativeEncodingDigest(data[documentationPreviewArtifact])
		value["renderedPreviewPage"], value["renderedPreviewPageSha256"] = "fork-language/preview.html", nativeEncodingDigest(data[documentationPreviewHTTPArtifact])
		value["previewSearchEntries"], value["previewEntryPointBindingsVerified"] = 1, true
	})
	// Independent producer names and observed diagnostic prefixes; the original
	// nine controls remain untouched and precede all ten current identity controls.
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
		{"missing-preview-search-route", "Default search omits a current documentation route"},
		{"duplicate-preview-search-overview", "preview search index lost its canonical page identity"},
		{"unbound-preview-search-title", "preview search index lost its canonical page identity"},
		{"broken-preview-frame-target-with-text-retained", "rendered preview page has an unbound interactive frame"},
		{"missing-preview-fallback-with-text-retained", "rendered preview page has an unbound standalone entry"},
		{"missing-preview-navigation-entry", "rendered preview page is absent from current navigation"},
	}
	documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) {
		var controls = value["controls"].([]any)
		for _, row := range added {
			controls = append(controls, map[string]any{"name": row[0], "rejected": true, "diagnostic": row[1]})
		}
		value["controls"], value["passed"], value["docsCommit"] = controls, len(controls), model.pins.DocsCommit
	})
	documentationMutateJSON(t, data, "documentation-site-deployment.json", func(value map[string]any) { value["headSha"] = model.pins.DocsCommit })
	var report documentationConsumerReport
	if err := decodeDocumentationJSON(data["documentation-consumers.json"], &report); err != nil {
		t.Fatal(err)
	}
	report.ImplementationSHA, report.DocsCommit = implementation, model.pins.DocsCommit
	report.Before = make(map[string]string)
	report.After = make(map[string]string)
	for i := range report.SourceFiles {
		var item = &report.SourceFiles[i]
		item.SHA256 = nativeEncodingDigest(data[documentationSourceArtifacts[i]])
		report.Before["docs/"+item.Path] = item.SHA256
	}
	for i := range report.SkillFiles {
		var item = &report.SkillFiles[i]
		item.SHA256 = nativeEncodingDigest(data[documentationSkillArtifacts[i]])
		report.Before["skill/"+item.Path] = item.SHA256
	}
	report.PreviewSourceFile = &documentationSourceFile{Path: documentationPreviewSource, SHA256: nativeEncodingDigest(data[documentationPreviewArtifact])}
	report.Before["docs/"+documentationPreviewSource] = report.PreviewSourceFile.SHA256
	for key, value := range report.Before {
		report.After[key] = value
	}
	report.HTTPObservations = append(report.HTTPObservations, documentationHTTPObservation{
		Route: "fork-language/preview", URL: documentationSite + "fork-language/preview", Status: 200,
		Artifact: documentationPreviewHTTPArtifact, Headers: map[string]string{"Content-Type": "text/html"}})
	data["documentation-consumers.json"] = documentationModelJSON(t, report)
	documentationRebindPreviewObservations(t, data)
	// The original fixture's app/CI records are deliberately not carried forward
	// onto this different synthetic Docs/implementation tuple.
	return &documentationPreviewModel{pins: model.pins, consumer: model.consumer, docBytes: data}
}

func documentationRebindPreviewObservations(t *testing.T, data map[string][]byte) {
	t.Helper()
	var report documentationConsumerReport
	if err := decodeDocumentationJSON(data["documentation-consumers.json"], &report); err != nil {
		t.Fatal(err)
	}
	report.SiteBuildSHA256 = nativeEncodingDigest(data["documentation-site-build.json"])
	report.SiteControlsSHA256 = nativeEncodingDigest(data["documentation-site-controls.json"])
	report.DeploymentSHA256 = nativeEncodingDigest(data["documentation-site-deployment.json"])
	for i := range report.HTTPObservations {
		var item = &report.HTTPObservations[i]
		item.Bytes, item.SHA256 = len(data[item.Artifact]), nativeEncodingDigest(data[item.Artifact])
	}
	data["documentation-consumers.json"] = documentationModelJSON(t, report)
}

func TestDocumentationPreviewConsumerContracts(t *testing.T) {
	var model = newDocumentationPreviewModel(t)
	var original = documentationCopyBytes(model.docBytes)
	var buildChange = func(change func(map[string]any)) func(map[string][]byte) {
		return func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-build.json", change)
		}
	}
	var cases = []struct {
		name    string
		change  func(map[string][]byte)
		wantErr string
	}{
		{name: "source-bound-seven-routes-and-all-twenty-five-controls"},
		{name: "current-preview-cannot-use-old-six-routes", wantErr: "current canonical site", change: buildChange(func(value map[string]any) {
			var routes []any
			for _, route := range value["currentSearchRoutes"].([]any) {
				if route != "/cherrilang.org/fork-language/preview" {
					routes = append(routes, route)
				}
			}
			value["currentSearchRoutes"] = routes
		})},
		{name: "old-guide-route-cannot-be-replaced", wantErr: "current canonical site", change: buildChange(func(value map[string]any) {
			value["currentSearchRoutes"].([]any)[3] = "/cherrilang.org/fork-language/preview"
		})},
		{name: "current-preview-cannot-omit-action-identity", wantErr: "cannot omit action identity", change: buildChange(func(value map[string]any) {
			for _, name := range []string{"actionHeadingCount", "actionSearchSectionCount", "actionPageSearchEntries", "actionAnchorBindingsVerified"} {
				delete(value, name)
			}
		})},
		{name: "string-preview-count", wantErr: "Preview build metadata", change: buildChange(func(value map[string]any) { value["previewSearchEntries"] = "1" })},
		{name: "boolean-preview-count", wantErr: "Preview build metadata", change: buildChange(func(value map[string]any) { value["previewSearchEntries"] = true })},
		{name: "exponent-is-not-literal-preview-count", wantErr: "Preview build metadata", change: buildChange(func(value map[string]any) { value["previewSearchEntries"] = json.Number("1e0") })},
		{name: "string-preview-binding", wantErr: "Preview build metadata", change: buildChange(func(value map[string]any) { value["previewEntryPointBindingsVerified"] = "true" })},
		{name: "old-nineteen-controls-are-insufficient-for-preview", wantErr: "site causal control receipt", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) { value["controls"], value["passed"] = value["controls"].([]any)[:19], 19 })
		}},
		{name: "omitted-preview-source-report", wantErr: "pinned canonical Git blob", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-consumers.json", func(value map[string]any) { delete(value, "previewSourceFile") })
		}},
		{name: "forged-preview-source-even-after-rehashing", wantErr: "pinned canonical Git blob", change: func(data map[string][]byte) {
			data[documentationPreviewArtifact] = append(data[documentationPreviewArtifact], []byte("forged source\n")...)
			var sha = nativeEncodingDigest(data[documentationPreviewArtifact])
			documentationMutateJSON(t, data, "documentation-site-build.json", func(value map[string]any) { value["sourcePreviewPageSha256"] = sha })
			documentationMutateJSON(t, data, "documentation-consumers.json", func(value map[string]any) {
				value["previewSourceFile"].(map[string]any)["sha256"] = sha
				value["before"].(map[string]any)["docs/"+documentationPreviewSource] = sha
				value["after"].(map[string]any)["docs/"+documentationPreviewSource] = sha
			})
		}},
		{name: "live-preview-body-differs-from-build", wantErr: "live Preview bytes differ", change: func(data map[string][]byte) { data[documentationPreviewHTTPArtifact] = []byte("different live bytes") }},
		{name: "omitted-live-preview-artifact", wantErr: "complete 41", change: func(data map[string][]byte) { delete(data, documentationPreviewHTTPArtifact) }},
		{name: "unrelated-control-diagnostic", wantErr: "observed diagnostic differs", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "documentation-site-controls.json", func(value map[string]any) {
				value["controls"].([]any)[24].(map[string]any)["diagnostic"] = "unrelated failure"
			})
		}},
		{name: "unbound-search-title-after-rehashing", wantErr: "Preview search identity", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "published-search-data.json", func(value map[string]any) { value["preview-overview"].(map[string]any)["title"] = "unbound title" })
			documentationMutateJSON(t, data, "documentation-site-build.json", func(value map[string]any) {
				value["searchIndexSha256"] = nativeEncodingDigest(data["published-search-data.json"])
			})
		}},
		{name: "duplicate-search-overview-after-rehashing", wantErr: "Preview search identity", change: func(data map[string][]byte) {
			documentationMutateJSON(t, data, "published-search-data.json", func(value map[string]any) { value["duplicate-preview"] = value["preview-overview"] })
			documentationMutateJSON(t, data, "documentation-site-build.json", func(value map[string]any) {
				value["searchIndexSha256"], value["searchEntries"] = nativeEncodingDigest(data["published-search-data.json"]), 5
			})
		}},
	}
	for _, field := range []string{"sourcePreviewPageSha256", "renderedPreviewPage", "renderedPreviewPageSha256", "previewSearchEntries", "previewEntryPointBindingsVerified"} {
		var field = field
		for _, null := range []bool{false, true} {
			var null = null
			var label = "missing-"
			if null {
				label = "null-"
			}
			cases = append(cases, struct {
				name    string
				change  func(map[string][]byte)
				wantErr string
			}{
				name: label + field, wantErr: "Preview build metadata", change: buildChange(func(value map[string]any) {
					if null {
						value[field] = nil
					} else {
						delete(value, field)
					}
				}),
			})
		}
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var data = documentationCopyBytes(original)
			if test.change != nil {
				test.change(data)
			}
			documentationRebindPreviewObservations(t, data)
			var identities = make(map[string]EvidenceArtifact)
			for name, raw := range data {
				identities[name] = EvidenceArtifact{SHA256: nativeEncodingDigest(raw)}
			}
			var err = validateDocumentationConsumers(model.consumer, data, identities, model.pins)
			if test.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				var report documentationConsumerReport
				if err := json.Unmarshal(data["documentation-consumers.json"], &report); err != nil {
					t.Fatal(err)
				}
				if len(data) != 41 || len(report.SourceFiles) != 5 || len(report.HTTPObservations) != 9 {
					t.Fatal("Preview replaced original consumer inputs")
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("expected %q rejection, got %v", test.wantErr, err)
			}
		})
	}
}

func TestDocumentationPreviewGitBoundary(t *testing.T) {
	var model = newDocumentationIntakeModel(t)
	var root = os.Getenv("CHERRI_D03_DOCS_REPO")
	if raw, err := documentationPinnedPreview(root, model.pins); err != nil || raw != nil {
		t.Fatalf("genuinely historical tree changed: raw=%q err=%v", raw, err)
	}
	var unavailable = model.pins
	unavailable.DocsCommit = strings.Repeat("0", 40)
	if _, err := documentationPinnedPreview(root, unavailable); err == nil || !strings.Contains(err.Error(), "cannot be inspected") {
		t.Fatalf("Git failure was treated as historical absence: %v", err)
	}
	if err := os.Symlink("guide.md", filepath.Join(root, documentationPreviewSource)); err != nil {
		t.Fatal(err)
	}
	documentationModelGit(t, root, "add", ".")
	documentationModelGit(t, root, "commit", "-q", "-m", "Synthetic linked Preview refusal")
	var linked = model.pins
	linked.DocsCommit = documentationModelGit(t, root, "rev-parse", "HEAD")
	if _, err := documentationPinnedPreview(root, linked); err == nil || !strings.Contains(err.Error(), "not one regular Git blob") {
		t.Fatalf("linked source was treated as a current Preview page: %v", err)
	}
}
