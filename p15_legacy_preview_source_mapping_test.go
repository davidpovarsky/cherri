package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	args "github.com/electrikmilk/args-parser"
)

func legacyPreviewCompile(t *testing.T, content, mode string, profile BuildProfile, document *mobileDocumentContext) (mobileCompileResponse, []map[string]any) {
	t.Helper()
	response := compileForMobileDocumentWithOptions(content, "Legacy Preview", mode, false, CompileOptions{BuildProfile: profile}, document)
	if !response.OK || response.Mode != "legacy" || response.PreviewSourceMap == nil || response.SignedBase64 != "" {
		t.Fatalf("actual unsigned Legacy compile: %+v", response)
	}
	raw, err := base64.StdEncoding.DecodeString(response.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	workflow, err := decodeShortcutRawMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	actions, okay := workflow["WFWorkflowActions"].([]any)
	if !okay || len(actions) != response.PreviewSourceMap.ActionCount {
		t.Fatal("map lost actual complete native action count")
	}
	result := make([]map[string]any, len(actions))
	for index, action := range actions {
		result[index] = action.(map[string]any)
	}
	mapping := response.PreviewSourceMap
	if mapping.Mode != "legacy" || mapping.Name != response.Name || mapping.BuildProfile != string(profile) ||
		mapping.SourceSHA256 != previewBytesSHA([]byte(content)) || mapping.PlistSHA256 != previewBytesSHA(raw) ||
		mapping.IntegritySHA256 != previewMapIntegrity(*mapping) || !reflect.DeepEqual(mapping.Document, document) {
		t.Fatal("same-compile source/plist/mode/profile/document witness changed")
	}
	if legacyPreviewSource != nil {
		t.Fatal("request-local Legacy provenance escaped the compile")
	}
	return response, result
}

func legacyPreviewEdit(t *testing.T, content string, preview mobileCompileResponse, index int, key, expression string) (string, error) {
	t.Helper()
	request := rp41PreviewEditRequest(content, preview, index, key, expression)
	request.Document = preview.Document
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	response := editPreviewSourceForMobile(string(encoded))
	if !response.OK {
		return response.Source, &legacyPreviewTestError{response.Error}
	}
	return response.Source, nil
}

type legacyPreviewTestError struct{ text string }

func (err *legacyPreviewTestError) Error() string { return err.text }

func legacyPreviewActionIndices(actions []map[string]any, identifier string) []int {
	var result []int
	for index, action := range actions {
		if action["WFWorkflowActionIdentifier"] == identifier {
			result = append(result, index)
		}
	}
	return result
}

func TestP15LegacyPreviewOriginalUTF8AndRequest(t *testing.T) {
	for _, newline := range []string{"\n", "\r\n", "\r"} {
		for _, mode := range []string{"legacy", "auto"} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(mode+"/"+string(profile)+"/"+strings.ReplaceAll(strings.ReplaceAll(newline, "\r", "CR"), "\n", "LF"), func(t *testing.T) {
					content := strings.Join([]string{"// cherri: legacy", "// שלום 🍒 café", "const route = text(\"Before\") // unchanged", "show(route)", "// footer without newline"}, newline)
					preview, actions := legacyPreviewCompile(t, content, mode, profile, nil)
					indices := legacyPreviewActionIndices(actions, "is.workflow.actions.gettext")
					if len(indices) != 1 {
						t.Fatal("fixture lacks one original Text producer")
					}
					updated, err := legacyPreviewEdit(t, content, preview, indices[0], "WFTextActionText", "\"After\"")
					want := strings.Replace(content, "text(\"Before\")", "text(\"After\")", 1)
					if err != nil || updated != want {
						t.Fatalf("authored UTF-8 changed outside the true argument: %v\n%q", err, updated)
					}
					_, rebuilt := legacyPreviewCompile(t, updated, mode, profile, nil)
					if len(rebuilt) != len(actions) || rebuilt[indices[0]]["WFWorkflowActionParameters"].(map[string]any)["WFTextActionText"] != "After" {
						t.Fatal("full original request did not compile the intended edit")
					}
					found := false
					for _, entry := range preview.PreviewSourceMap.Entries {
						if entry.ActionIndex == indices[0] {
							found = content[entry.CallStart:entry.CallEnd] == "text(\"Before\")" && entry.CallStart == strings.Index(content, "text(")
						}
					}
					if !found {
						t.Fatal("map did not retain the original byte offsets")
					}
				})
			}
		}
	}
	for _, content := range []string{
		"// cherri: legacy\r\nwait(\r\n  2 \r\n) // keep\r\nwait(2)",
		"#define name \"Original Name\"\nwait(2) // first\nwait(2)",
	} {
		preview, actions := legacyPreviewCompile(t, content, "auto", BuildProfileDebug, nil)
		indices := legacyPreviewActionIndices(actions, "is.workflow.actions.delay")
		if len(indices) != 2 || len(preview.PreviewSourceMap.Entries) != 2 {
			t.Fatal("identical values lost distinct same-parse origins")
		}
		for ordinal, index := range indices {
			entry := preview.PreviewSourceMap.Entries[ordinal]
			if entry.ActionIndex != index || len(entry.Parameters) != 1 {
				t.Fatal("actual final parameter-map identity lost an ordinary call")
			}
			argument := entry.Parameters[0]
			if content[argument.ArgumentStart:argument.ArgumentEnd] != "2" {
				t.Fatal("parser span includes layout rather than its argument")
			}
			updated, err := legacyPreviewEdit(t, content, preview, index, "WFDelayTime", "9")
			want := content[:argument.ArgumentStart] + "9" + content[argument.ArgumentEnd:]
			if err != nil || updated != want {
				t.Fatalf("identical native values edited the wrong occurrence: %v", err)
			}
		}
	}
}

func TestP15LegacyPreviewGeneratedOriginsStayReadOnly(t *testing.T) {
	rawLiteral, err := encodePlistValueToLiteral(map[string]any{"WFDelayTime": int64(2)})
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct{ name, content string }{
		{"copy", "copy repeated {\nwait(2)\n}\npaste repeated\npaste repeated\nwait(2)\n"},
		{"function", "function helper() {\nwait(2)\n}\nhelper()\nwait(2)\n"},
		{"conditional", "if true {\nwait(2)\n}\nwait(2)\n"},
		{"scoped", "measure(\"scope\") {\nwait(2)\n}\nwait(2)\n"},
		{"raw_lookalike", "rawAction(\"is.workflow.actions.delay\", rawPlist(" + formatCherriDoubleQuotedString(rawLiteral) + "))\nwait(2)\n"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			preview, actions := legacyPreviewCompile(t, fixture.content, "legacy", BuildProfileDebug, nil)
			indices := legacyPreviewActionIndices(actions, "is.workflow.actions.delay")
			if len(indices) < 2 {
				t.Fatal("fixture did not emit both generated and original calls")
			}
			last := strings.LastIndex(fixture.content, "wait(2)")
			want := fixture.content[:last] + "wait(9)" + fixture.content[last+len("wait(2)"):]
			updated, err := legacyPreviewEdit(t, fixture.content, preview, indices[len(indices)-1], "WFDelayTime", "9")
			if err != nil || updated != want {
				t.Fatalf("generated prefixes lost a later authored call: %v", err)
			}
			for _, index := range indices[:len(indices)-1] {
				updated, err := legacyPreviewEdit(t, fixture.content, preview, index, "WFDelayTime", "9")
				if err == nil || !strings.Contains(err.Error(), "read-only") || updated != fixture.content {
					t.Fatalf("generated/scoped/raw origin acquired guessed edit authority: %v", err)
				}
			}
		})
	}
	root, document := nativeDocumentFixture(t)
	if err := os.WriteFile(filepath.Join(root, "included.cherri"), []byte("wait(2)\ncopy repeated {\nwait(2)\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	const content = "#include 'included.cherri'\npaste repeated\nwait(2)\n"
	preview, actions := legacyPreviewCompile(t, content, "legacy", BuildProfileDebug, document)
	indices := legacyPreviewActionIndices(actions, "is.workflow.actions.delay")
	if len(indices) != 3 {
		t.Fatal("include/copy fixture did not emit all three original actions")
	}
	for ordinal, index := range indices {
		updated, err := legacyPreviewEdit(t, content, preview, index, "WFDelayTime", "9")
		if ordinal == 2 {
			if err != nil || updated != strings.Replace(content, "wait(2)", "wait(9)", 1) {
				t.Fatalf("include expansion lost actual entry-file origin: %v", err)
			}
		} else if err == nil || updated != content {
			t.Fatal("included or copied origin became editable in entry source")
		}
	}
}

func TestP15LegacyPreviewWriterAndFinalIndexBoundaries(t *testing.T) {
	for _, fixture := range []struct{ name, content, identifier, key string }{
		{"callback", "containsText(\"haystack needle\", \"needle\")\nwait(2)\n", "is.workflow.actions.text.match", "WFMatchTextPattern"},
		{"custom_builder", "makeVCard(\"Title\", \"Subtitle\")\nwait(2)\n", "is.workflow.actions.gettext", "WFTextActionText"},
		{"omitted", "alert(\"body\")\nwait(2)\n", "is.workflow.actions.alert", "WFAlertActionTitle"},
		{"variadic", "url(\"https://one.invalid\", \"https://two.invalid\")\nwait(2)\n", "is.workflow.actions.url", "WFURLActionURL"},
		{"nested", "text(text(\"nested\"))\nwait(2)\n", "is.workflow.actions.gettext", "WFTextActionText"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			preview, actions := legacyPreviewCompile(t, fixture.content, "legacy", BuildProfileDebug, nil)
			indices := legacyPreviewActionIndices(actions, fixture.identifier)
			if len(indices) == 0 {
				t.Fatal("read-only fixture produced no real target")
			}
			updated, err := legacyPreviewEdit(t, fixture.content, preview, indices[0], fixture.key, "\"changed\"")
			if err == nil || !strings.Contains(err.Error(), "read-only") || updated != fixture.content {
				t.Fatalf("unsupported writer gained an inferred inverse: %v", err)
			}
			waits := legacyPreviewActionIndices(actions, "is.workflow.actions.delay")
			updated, err = legacyPreviewEdit(t, fixture.content, preview, waits[len(waits)-1], "WFDelayTime", "9")
			if err != nil || updated != strings.Replace(fixture.content, "wait(2)", "wait(9)", 1) {
				t.Fatalf("read-only writer affected a healthy call: %v", err)
			}
		})
	}
	const content = "#include 'actions/crypto'\ndebugClearLogs()\nconst retained = base64Decode(\"AQ==\")\ndebugLog()\nwait(2)\ndebugShowLogs(true)\n"
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run("backfill/"+string(profile), func(t *testing.T) {
			preview, actions := legacyPreviewCompile(t, content, "legacy", profile, nil)
			waits := legacyPreviewActionIndices(actions, "is.workflow.actions.delay")
			dates := legacyPreviewActionIndices(actions, "is.workflow.actions.detect.date")
			if len(waits) != 1 || (profile == BuildProfileDebug && (len(dates) == 0 || dates[0] >= waits[0])) || (profile == BuildProfileRelease && len(dates) != 0) {
				t.Fatal("fixture did not exercise actual insertion before the Wait")
			}
			updated, err := legacyPreviewEdit(t, content, preview, waits[0], "WFDelayTime", "9")
			if err != nil || updated != strings.Replace(content, "wait(2)", "wait(9)", 1) {
				t.Fatalf("final native action index lost physical parameter identity: %v", err)
			}
		})
	}
}

func TestP15LegacyPreviewStaleAndCorruptWitnesses(t *testing.T) {
	_, document := nativeDocumentFixture(t)
	const content = "// cherri: legacy\r\n// שלום 🍒\r\nwait(2)\r\n"
	preview, actions := legacyPreviewCompile(t, content, "auto", BuildProfileDebug, document)
	index := legacyPreviewActionIndices(actions, "is.workflow.actions.delay")[0]
	for _, mutation := range []struct {
		name  string
		apply func(*previewSourceEditRequest)
	}{
		{"source", func(r *previewSourceEditRequest) { r.Source += "// changed" }},
		{"mode", func(r *previewSourceEditRequest) { r.Mode = "v2" }},
		{"profile", func(r *previewSourceEditRequest) { r.BuildProfile = "release" }},
		{"name", func(r *previewSourceEditRequest) { r.Name = "other" }},
		{"plist", func(r *previewSourceEditRequest) { r.PlistBase64 = base64.StdEncoding.EncodeToString([]byte("wrong")) }},
		{"missing", func(r *previewSourceEditRequest) { r.PreviewSourceMap = nil }},
		{"document", func(r *previewSourceEditRequest) { r.Document.DocumentID = "1c70c63b-1280-48c2-9ba1-fd56b0c2dfe2" }},
		{"revision", func(r *previewSourceEditRequest) { r.Document.Revision++ }},
		{"asset_revision", func(r *previewSourceEditRequest) { r.Document.AssetRevision++ }},
		{"integrity", func(r *previewSourceEditRequest) { r.PreviewSourceMap.Entries[0].Parameters[0].ArgumentStart++ }},
		{"negative_index", func(r *previewSourceEditRequest) { r.ActionIndex = -1 }},
		{"unknown_key", func(r *previewSourceEditRequest) { r.ParameterKey = "Unknown" }},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			request := rp41PreviewEditRequest(content, preview, index, "WFDelayTime", "9")
			request.Document = preview.Document
			raw, _ := json.Marshal(request)
			var changed previewSourceEditRequest
			if err := json.Unmarshal(raw, &changed); err != nil {
				t.Fatal(err)
			}
			mutation.apply(&changed)
			raw, _ = json.Marshal(changed)
			result := editPreviewSourceForMobile(string(raw))
			if result.OK || result.Source != changed.Source || result.Error == "" {
				t.Fatal("stale or corrupt witness changed the source")
			}
		})
	}
}

func TestP15LegacyPreviewScalarReplacementBoundaries(t *testing.T) {
	for _, fixture := range []struct{ expression, want string }{
		{"\"After\"", "After"},
		{`"שלום 🍒 \n \t \"quoted\" \\"`, "שלום 🍒 \n \t \"quoted\" \\"},
		{"\"{literal}\"", "{literal}"},
		{"\"apostrophe's {literal}\"", "apostrophe's {literal}"},
		{"\"\\u0001\"", "\x01"},
	} {
		t.Run(fixture.expression, func(t *testing.T) {
			const content = "// cherri: legacy\ntext(\"Before\") // keep exact\n"
			preview, actions := legacyPreviewCompile(t, content, "auto", BuildProfileDebug, nil)
			index := legacyPreviewActionIndices(actions, "is.workflow.actions.gettext")[0]
			updated, err := legacyPreviewEdit(t, content, preview, index, "WFTextActionText", fixture.expression)
			if err != nil {
				t.Fatal(err)
			}
			_, rebuilt := legacyPreviewCompile(t, updated, "auto", BuildProfileDebug, nil)
			value := rebuilt[index]["WFWorkflowActionParameters"].(map[string]any)["WFTextActionText"]
			if value != fixture.want || !strings.HasPrefix(updated, "// cherri: legacy\ntext(") || !strings.HasSuffix(updated, ") // keep exact\n") {
				t.Fatalf("literal changed decoded value or surrounding source: %q != %q", value, fixture.want)
			}
		})
	}
	const content = "// cherri: legacy\nwait(2)\n"
	preview, actions := legacyPreviewCompile(t, content, "auto", BuildProfileDebug, nil)
	index := legacyPreviewActionIndices(actions, "is.workflow.actions.delay")[0]
	for _, expression := range []string{"", ";;;", "9)\nwait(99)", "9\n#define name \"Injected\"", "9, 10", "@variable", "text(\"side effect\")", "[1]", "{\"key\":1}", "9 // trailing comment", "1e400", "\"{literal}\\\\\"", "\"{literal}\\r\""} {
		t.Run("reject/"+expression, func(t *testing.T) {
			updated, err := legacyPreviewEdit(t, content, preview, index, "WFDelayTime", expression)
			if err == nil || updated != content {
				t.Fatalf("replacement injection/unsupported value accepted: %q", expression)
			}
		})
	}
	for _, expression := range []string{"-3", "2.5", "1e2"} {
		t.Run("number/"+expression, func(t *testing.T) {
			updated, err := legacyPreviewEdit(t, content, preview, index, "WFDelayTime", expression)
			if err != nil {
				t.Fatal(err)
			}
			legacyPreviewCompile(t, updated, "auto", BuildProfileDebug, nil)
		})
	}
}

// legacyPreviewWithoutWitness exercises the original full-shortcut Legacy
// mobile pipeline without installing preview provenance. The hybrid-import
// raw-map helper intentionally omits default headers and is not this product.
func legacyPreviewWithoutWitness(t *testing.T, content string, profile BuildProfile) map[string]any {
	t.Helper()
	mobileCompileMu.Lock()
	defer mobileCompileMu.Unlock()
	compilerSessionMutex.Lock()
	defer compilerSessionMutex.Unlock()
	if legacyPreviewSource != nil || nativeLegacyDocument != nil {
		t.Fatal("unwitnessed baseline started with request-local provenance")
	}
	previousEmbedded, previousArgs := embeddedCompilerMode, args.Args
	embeddedCompilerMode = true
	args.Args = map[string]string{"no-ansi": ""}
	if value, okay := previousArgs["comments"]; okay {
		args.Args["comments"] = value
	}
	defer func() {
		recovered := recover()
		resetMobileLanguageState()
		resetMobileDecompileState()
		embeddedCompilerMode = previousEmbedded
		args.Args = previousArgs
		if recovered != nil {
			t.Fatalf("unwitnessed full Legacy compile: %s", embeddedErrorMessage(recovered))
		}
	}()
	resetMobileLanguageState()
	resetMobileDecompileState()
	filePath, relativePath, inputPath, outputPath = "", "", "", ""
	workflowName = normalizedMobileName("Legacy Preview")
	contents = content
	initParse()
	generateShortcutWithProfile(profile)
	if legacyPreviewSource != nil || importedWorkflowHeader != nil {
		t.Fatal("ordinary full-shortcut baseline acquired preview or imported-header authority")
	}
	raw, err := marshalPlistPreserving(shortcut, "\t")
	if err != nil {
		t.Fatal(err)
	}
	result, err := decodeShortcutRawMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	_, icon := result["WFWorkflowIcon"]
	_, client := result["WFWorkflowClientVersion"]
	_, minimum := result["WFWorkflowMinimumClientVersion"]
	if !icon || !client || !minimum {
		t.Fatal("ordinary baseline omitted actual full-shortcut default headers")
	}
	return result
}

func TestP15LegacyPreviewPreservesNativeOutputAndRecovery(t *testing.T) {
	const content = "wait(2)\nwait(3)\n"
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		ordinary := legacyPreviewWithoutWitness(t, content, profile)
		preview, _ := legacyPreviewCompile(t, content, "legacy", profile, nil)
		raw, _ := base64.StdEncoding.DecodeString(preview.PlistBase64)
		actual, err := decodeShortcutRawMap(raw)
		if err != nil || !reflect.DeepEqual(actual, ordinary) {
			t.Fatalf("preview provenance changed any native workflow field: %v", err)
		}
		if _, exists := actual["previewSourceMap"]; exists {
			t.Fatal("sidecar entered native plist")
		}
	}
	bad := compileForMobileMode("// cherri: legacy\nwait(\n", "Bad", "auto", false)
	if bad.OK || bad.PreviewSourceMap != nil || legacyPreviewSource != nil {
		t.Fatal("failed parser retained source authority")
	}
	t.Run("unregistered_transform", func(t *testing.T) {
		oldState, oldLines, oldChars := legacyPreviewSource, lines, chars
		defer func() { legacyPreviewSource, lines, chars = oldState, oldLines, oldChars }()
		legacyPreviewSource = newLegacyPreviewSource("entry.cherri", "wait(2)\n")
		lines, chars = []string{"wait(2)", ""}, []rune("wait(2)\n")
		legacyPreviewInitializeLines()
		if legacyPreviewSource.span(0, 7).IsZero() {
			t.Fatal("control has no original span")
		}
		legacyPreviewSource.candidates = []previewSourceCandidate{{identifier: "retained-control"}}
		lines[0] = "wait(9)"
		legacyPreviewResetLines()
		if !legacyPreviewSource.lost || len(legacyPreviewSource.candidates) != 0 || !legacyPreviewSource.span(0, 7).IsZero() {
			t.Fatal("unregistered parser transformation retained a stale witness")
		}
	})
	first, _ := legacyPreviewCompile(t, "// first\nwait(2)\n", "legacy", BuildProfileDebug, nil)
	second, _ := legacyPreviewCompile(t, "// another prefix שלום 🍒\nwait(2)\n", "legacy", BuildProfileDebug, nil)
	if first.PreviewSourceMap.Entries[0].CallStart == second.PreviewSourceMap.Entries[0].CallStart {
		t.Fatal("successive requests retained stale parser offsets")
	}
	legacyPreviewCompile(t, content, "legacy", BuildProfileDebug, nil)
	v2 := compileForMobileMode("wait(2)\n", "V2", "v2", false)
	if !v2.OK || v2.PreviewSourceMap == nil || v2.PreviewSourceMap.Mode != "v2" || len(v2.PreviewSourceMap.Entries) != 1 {
		t.Fatal("Legacy state changed the V2 path")
	}
}
