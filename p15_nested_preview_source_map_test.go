package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func nextNestedPreviewRequest(t *testing.T, source string, version any, mode string, document *mobileDocumentContext) mobileCompileResponse {
	t.Helper()
	var request = map[string]any{"source": source, "name": "NestedPreview", "mode": mode, "buildProfile": "debug", "signed": false}
	if version != nil {
		request["previewSourceMapVersion"] = version
	}
	if document != nil {
		request["document"] = document
	}
	var raw, err = json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	return compileDocumentForMobile(string(raw))
}

func nextNestedPreviewRequire(t *testing.T, response mobileCompileResponse, source string, version int) []ShortcutAction {
	t.Helper()
	if !response.OK || response.Mode != "v2" || response.SignedBase64 != "" || response.PreviewSourceMap == nil {
		t.Fatalf("original mobile compile failed: %+v", response)
	}
	var raw, err = base64.StdEncoding.DecodeString(response.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	var mapping = response.PreviewSourceMap
	if mapping.Version != version || mapping.SourceSHA256 != previewBytesSHA([]byte(source)) ||
		mapping.PlistSHA256 != previewBytesSHA(raw) || mapping.IntegritySHA256 != previewMapIntegrity(*mapping) {
		t.Fatalf("same-compile version/source/plist/integrity mismatch: %+v", mapping)
	}
	var root, decodeErr = decodeShortcutRawMap(raw)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	var wire, ok = root["WFWorkflowActions"].([]any)
	if !ok || len(wire) != mapping.ActionCount {
		t.Fatal("actual native action array does not match the map")
	}
	var actions = make([]ShortcutAction, len(wire))
	for index, item := range wire {
		var action = item.(map[string]any)
		var identifier, _ = action["WFWorkflowActionIdentifier"].(string)
		var parameters, _ = action["WFWorkflowActionParameters"].(map[string]any)
		actions[index] = ShortcutAction{WFWorkflowActionIdentifier: identifier, WFWorkflowActionParameters: parameters}
	}
	return actions
}

func nextNestedEditRequest(t *testing.T, source string, response mobileCompileResponse, index int, key, expression string, version any) map[string]any {
	t.Helper()
	var request = map[string]any{
		"source": source, "name": response.PreviewSourceMap.Name, "mode": response.Mode,
		"buildProfile": response.PreviewSourceMap.BuildProfile, "plistBase64": response.PlistBase64,
		"previewSourceMap": response.PreviewSourceMap, "actionIndex": index,
		"parameterKey": key, "newExpression": expression,
	}
	if version != nil {
		request["previewSourceMapVersion"] = version
	}
	if response.Document != nil {
		request["document"] = response.Document
	}
	return request
}

func nextNestedEdit(t *testing.T, request map[string]any) (bool, string, string) {
	t.Helper()
	var raw, err = json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var result = editPreviewSourceForMobile(string(raw))
	return result.OK, result.Source, result.Error
}

func TestNextNestedPreviewDirectControlCalls(t *testing.T) {
	var cases = []struct {
		name, source string
		waitCalls    []string
	}{
		{"if_else_unicode_crlf", "// שלום café 🍒\r\nif true {\r\n\twait(11)\r\n} else {\r\n\twait(12)\r\n}\r\nwait(13)", []string{"wait(11)", "wait(12)", "wait(13)"}},
		{"else_if", "if true { wait(11) } else if false { wait(12) } else { wait(13) }\nwait(14)\n", []string{"wait(11)", "wait(12)", "wait(13)", "wait(14)"}},
		{"menu_cases", "menu(\"Pick\") { case \"A\" { wait(11) } case \"B\" { wait(12) } }\nwait(13)\n", []string{"wait(11)", "wait(12)", "wait(13)"}},
		{"repeat_count", "repeat 2 { if true { wait(11) } else { wait(12) }\nwait(13) }\nwait(14)\n", []string{"wait(11)", "wait(12)", "wait(13)", "wait(14)"}},
		{"for_each", "for item in [\"a\",\"b\"] { wait(11)\ntext(item) }\nwait(12)\n", []string{"wait(11)", "wait(12)"}},
		{"if_value", "let chosen = if true { wait(11)\nyield \"a\" } else { wait(12)\nyield \"b\" }\ntext(chosen)\n", []string{"wait(11)", "wait(12)"}},
		{"repeat_value", "let values = repeat 2 { wait(11)\nyield \"a\" }\ncount(values)\n", []string{"wait(11)"}},
		{"menu_value", "let chosen = menu(\"Pick\") { case \"A\" { wait(11)\nyield \"a\" } case \"B\" { wait(12)\nyield \"b\" } }\ntext(chosen)\n", []string{"wait(11)", "wait(12)"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var preview = nextNestedPreviewRequest(t, test.source, 2, "v2", nil)
			var actions = nextNestedPreviewRequire(t, preview, test.source, 2)
			var entries []previewSourceEntry
			for _, entry := range preview.PreviewSourceMap.Entries {
				if entry.ActionIdentifier == "is.workflow.actions.delay" {
					entries = append(entries, entry)
				}
			}
			if len(entries) != len(test.waitCalls) {
				t.Fatalf("direct control calls mapped=%d want=%d", len(entries), len(test.waitCalls))
			}
			for ordinal, call := range test.waitCalls {
				var entry = entries[ordinal]
				if test.source[entry.CallStart:entry.CallEnd] != call || entry.ActionIndex >= len(actions) ||
					actions[entry.ActionIndex].WFWorkflowActionIdentifier != "is.workflow.actions.delay" {
					t.Fatalf("real action origin does not select exact authored call %q: %+v", call, entry)
				}
				if len(entry.Parameters) != 1 || entry.Parameters[0].WireKey != "WFDelayTime" {
					t.Fatalf("unexpected original parameter origin: %+v", entry)
				}
			}
			// Change the first mapped nested argument only, including its exact
			// UTF-8/CRLF surroundings, then compile the actual proposed source.
			var entry = entries[0]
			var argument = entry.Parameters[0]
			var request = nextNestedEditRequest(t, test.source, preview, entry.ActionIndex, argument.WireKey, "99", 2)
			var okay, updated, editError = nextNestedEdit(t, request)
			var expected = test.source[:argument.ArgumentStart] + "99" + test.source[argument.ArgumentEnd:]
			if !okay || updated != expected {
				t.Fatalf("exact nested source edit failed: %s\nwant=%q\ngot=%q", editError, expected, updated)
			}
			var rebuilt = nextNestedPreviewRequest(t, updated, 2, "v2", nil)
			var after = nextNestedPreviewRequire(t, rebuilt, updated, 2)
			if len(after) != len(actions) {
				t.Fatalf("scalar edit changed graph cardinality %d -> %d", len(actions), len(after))
			}
			for index := range actions {
				if actions[index].WFWorkflowActionIdentifier != after[index].WFWorkflowActionIdentifier {
					t.Fatalf("scalar edit changed native action at %d", index)
				}
				if actions[index].WFWorkflowActionIdentifier == "is.workflow.actions.delay" {
					var want = actions[index].WFWorkflowActionParameters["WFDelayTime"]
					if index == entry.ActionIndex {
						want = uint64(99)
					}
					if !reflect.DeepEqual(after[index].WFWorkflowActionParameters["WFDelayTime"], want) {
						t.Fatalf("wrong native parameter at %d: got=%#v want=%#v", index, after[index].WFWorkflowActionParameters["WFDelayTime"], want)
					}
				}
			}
			request["source"] = updated
			if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != updated {
				t.Fatal("old preview accepted a changed source")
			}
		})
	}
}

func TestNextNestedPreviewVersionIsolation(t *testing.T) {
	const source = "if true { wait(2) }\nwait(3)\n"
	var original = compileForMobileModeWithOptions(source, "StableNames", "v2", false, CompileOptions{DeriveUUIDs: true})
	var originalActions = nextNestedPreviewRequire(t, original, source, 1)
	if len(original.PreviewSourceMap.Entries) != 1 {
		t.Fatal("default v1 enrollment changed")
	}
	var options = CompileOptions{DeriveUUIDs: true}
	if err := json.Unmarshal([]byte("{\"PreviewSourceMapVersion\":2}"), &options); err != nil {
		t.Fatal(err)
	}
	var extended = compileForMobileModeWithOptions(source, "StableNames", "v2", false, options)
	nextNestedPreviewRequire(t, extended, source, 2)
	if original.PlistBase64 != extended.PlistBase64 {
		t.Fatal("source-map opt-in changed original deterministic native plist bytes")
	}
	if len(extended.PreviewSourceMap.Entries) != 2 {
		t.Fatal("v2 did not enroll the exact nested direct call")
	}
	var nested = -1
	for index, action := range originalActions {
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.delay" {
			nested = index
			break
		}
	}
	var request = nextNestedEditRequest(t, source, original, nested, "WFDelayTime", "9", nil)
	if okay, preserved, message := nextNestedEdit(t, request); okay || preserved != source || !strings.Contains(message, "read-only") {
		t.Fatal("default v1 nested-action refusal changed")
	}
	request = nextNestedEditRequest(t, source, extended, nested, "WFDelayTime", "9", nil)
	if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != source {
		t.Fatal("v2 map was accepted without explicit v2 edit opt-in")
	}
	request["previewSourceMapVersion"] = 2
	if okay, _, message := nextNestedEdit(t, request); !okay {
		t.Fatalf("explicit v2 edit failed: %s", message)
	}
}

func TestNextNestedPreviewExcludedContexts(t *testing.T) {
	var cases = []struct {
		name, source string
		modules      map[string]string
	}{
		{"function", "function helper() -> Void { if true { wait(2) } }\nhelper()\nwait(3)\n", nil},
		{"copy", "copy repeated { if true { wait(2) } }\npaste repeated\npaste repeated\nwait(3)\n", nil},
		{"raw", "native.action(\"is.workflow.actions.delay\", {\"WFDelayTime\":2})\nwait(3)\n", nil},
		{"import", "import \"./helper.cherri\" as helper\nhelper.execute()\nwait(3)\n", map[string]string{"./helper.cherri": "function execute() -> Void { if true { wait(2) } }\n"}},
		{"argument_nested", "text(text(\"nested\"))\nwait(3)\n", nil},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var options = CompileOptions{VirtualModules: test.modules}
			if err := json.Unmarshal([]byte("{\"PreviewSourceMapVersion\":2}"), &options); err != nil {
				t.Fatal(err)
			}
			var preview = compileForMobileModeWithOptions(test.source, "Boundary", "v2", false, options)
			var actions = nextNestedPreviewRequire(t, preview, test.source, 2)
			if len(preview.PreviewSourceMap.Entries) != 1 || test.source[preview.PreviewSourceMap.Entries[0].CallStart:preview.PreviewSourceMap.Entries[0].CallEnd] != "wait(3)" {
				t.Fatalf("expanded/generated context gained an origin: %+v", preview.PreviewSourceMap.Entries)
			}
			var mapped = preview.PreviewSourceMap.Entries[0].ActionIndex
			for index, action := range actions {
				if index == mapped {
					continue
				}
				var key = "WFDelayTime"
				if action.WFWorkflowActionIdentifier == "is.workflow.actions.gettext" {
					key = "WFTextActionText"
				}
				var request = nextNestedEditRequest(t, test.source, preview, index, key, "9", 2)
				if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != test.source {
					t.Fatalf("unmapped native action %d became editable", index)
				}
			}
		})
	}
}

func TestNextNestedPreviewRejectsInvalidVersions(t *testing.T) {
	for _, version := range []any{-1, 4, 1.5, "2", true} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			var result = nextNestedPreviewRequest(t, "wait(2)\n", version, "v2", nil)
			if result.OK || result.PlistBase64 != "" || result.PreviewSourceMap != nil || result.Error == "" {
				t.Fatalf("invalid preview map version admitted: %+v", result)
			}
		})
	}
	for _, mode := range []string{"legacy", "auto", ""} {
		t.Run("version2_requires_explicit_"+mode, func(t *testing.T) {
			var result = nextNestedPreviewRequest(t, "wait(2)\n", 2, mode, nil)
			if result.OK || result.PlistBase64 != "" || result.PreviewSourceMap != nil || result.Error == "" {
				t.Fatalf("v2 map used outside explicit V2: %+v", result)
			}
		})
	}
	for _, version := range []any{nil, 0, 1} {
		t.Run("default_"+fmt.Sprint(version), func(t *testing.T) {
			const source = "if true { wait(2) }\nwait(3)\n"
			var preview = nextNestedPreviewRequest(t, source, version, "v2", nil)
			nextNestedPreviewRequire(t, preview, source, 1)
			if len(preview.PreviewSourceMap.Entries) != 1 {
				t.Fatal("explicit/default v1 behavior changed")
			}
		})
	}
}

func TestNextNestedPreviewDocumentAndForgedOrigins(t *testing.T) {
	const source = "function hidden() -> Void { wait(1) }\nhidden()\nif true { wait(2) }\nwait(3)\n"
	var document = &mobileDocumentContext{DocumentID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Revision: 7, AssetRevision: 4}
	var preview = nextNestedPreviewRequest(t, source, 2, "v2", document)
	var actions = nextNestedPreviewRequire(t, preview, source, 2)
	if !reflect.DeepEqual(preview.Document, document) || !reflect.DeepEqual(preview.PreviewSourceMap.Document, document) {
		t.Fatal("v2 map lost the original document binding")
	}
	var nested = preview.PreviewSourceMap.Entries[0]
	var request = nextNestedEditRequest(t, source, preview, nested.ActionIndex, "WFDelayTime", "9", 2)
	if okay, _, message := nextNestedEdit(t, request); !okay {
		t.Fatalf("same-document nested edit failed: %s", message)
	}
	var stale = *document
	stale.Revision++
	request["document"] = &stale
	if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != source {
		t.Fatal("different document revision was accepted")
	}
	request["document"] = document
	var mapBytes, _ = json.Marshal(preview.PreviewSourceMap)
	var forged previewSourceMap
	if err := json.Unmarshal(mapBytes, &forged); err != nil {
		t.Fatal(err)
	}
	var hiddenStart = strings.Index(source, "wait(1)")
	forged.Entries[0].CallStart = hiddenStart
	forged.Entries[0].CallEnd = hiddenStart + len("wait(1)")
	forged.Entries[0].Parameters[0].ArgumentStart = hiddenStart + len("wait(")
	forged.Entries[0].Parameters[0].ArgumentEnd = hiddenStart + len("wait(1")
	forged.IntegritySHA256 = previewMapIntegrity(forged)
	request["previewSourceMap"] = &forged
	if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != source {
		t.Fatal("forged same-document function body origin bypassed v2 eligibility")
	}
	request["previewSourceMap"] = preview.PreviewSourceMap
	for index, action := range actions {
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.number" {
			request["actionIndex"] = index
			request["parameterKey"] = "WFNumberActionNumber"
			if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != source {
				t.Fatal("generated condition producer became editable")
			}
		}
	}
}
