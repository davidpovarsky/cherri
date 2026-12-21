package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const finalMobileIdentitySource = "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\n"

func finalMobileIdentityCompile(t *testing.T, source string, version int, policy any, document *mobileDocumentContext) mobileCompileResponse {
	t.Helper()
	var request = map[string]any{
		"source": source, "name": "MobileIdentity", "mode": "v2",
		"buildProfile": "debug", "signed": false, "previewSourceMapVersion": version,
	}
	if policy != nil {
		request["deriveUUIDs"] = policy
	}
	if document != nil {
		request["document"] = document
	}
	var data, err = json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	nextFunctionPreviewRecord(t, "request", request)
	var response = compileDocumentForMobile(string(data))
	nextFunctionPreviewRecord(t, "response", response)
	return response
}

func finalMobileIdentityRoot(t *testing.T, response mobileCompileResponse, source string, version int, uuidVersion uuid.Version) map[string]any {
	t.Helper()
	nextNestedPreviewRequire(t, response, source, version)
	var data, err = base64.StdEncoding.DecodeString(response.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	var root, decodeErr = decodeShortcutRawMap(data)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	var producers, _ = derivedUUIDGraph(t, root)
	if len(producers) == 0 {
		t.Fatal("mobile identity fixture has no producer identities")
	}
	for id := range producers {
		var parsed, err = uuid.Parse(id)
		if err != nil || parsed.Version() != uuidVersion {
			t.Fatalf("producer UUID %q has version %v; want %v (%v)", id, parsed.Version(), uuidVersion, err)
		}
	}
	return root
}

func TestFinalMobileDocumentDerivedUUIDsExactGraphs(t *testing.T) {
	for _, version := range []int{1, 2, 3} {
		t.Run(fmt.Sprintf("map%d", version), func(t *testing.T) {
			var document *mobileDocumentContext
			if version == 3 {
				document = &mobileDocumentContext{
					DocumentID: "12345678-1234-4234-8234-123456789abc",
					Revision:   7, AssetRevision: 4,
				}
			}
			var first = finalMobileIdentityCompile(t, finalMobileIdentitySource, version, true, document)
			var before = finalMobileIdentityRoot(t, first, finalMobileIdentitySource, version, 5)
			var repeated = finalMobileIdentityCompile(t, finalMobileIdentitySource, version, true, document)
			var repeatedRoot = finalMobileIdentityRoot(t, repeated, finalMobileIdentitySource, version, 5)
			if first.PlistBase64 != repeated.PlistBase64 || !reflect.DeepEqual(before, repeatedRoot) {
				t.Fatalf("opt-in did not preserve the complete typed root: %s", firstPlistDiffPath(before, repeatedRoot, ""))
			}
			if !reflect.DeepEqual(first.PreviewSourceMap, repeated.PreviewSourceMap) {
				t.Fatal("same document/source/plist changed its compiler-owned source map")
			}
			var target = "wait(9)"
			if version == 3 {
				target = "wait(11)"
			}
			var selected *previewSourceEntry
			for index := range first.PreviewSourceMap.Entries {
				var entry = &first.PreviewSourceMap.Entries[index]
				if finalMobileIdentitySource[entry.CallStart:entry.CallEnd] == target {
					if selected != nil {
						t.Fatal("ambiguous original parameter source")
					}
					selected = entry
				}
			}
			if selected == nil || len(selected.Parameters) != 1 || selected.Parameters[0].WireKey != "WFDelayTime" {
				t.Fatal("fixture has no unique original delay parameter")
			}
			if version == 3 && selected.Function == nil {
				t.Fatal("function parameter lost its original V3 owner")
			}
			var argument = selected.Parameters[0]
			var request = nextNestedEditRequest(t, finalMobileIdentitySource, first, selected.ActionIndex, argument.WireKey, "23", version)
			nextFunctionPreviewRecord(t, "edit-request", request)
			var okay, edited, message = nextNestedEdit(t, request)
			nextFunctionPreviewRecord(t, "edit-result", map[string]any{"ok": okay, "source": edited, "error": message})
			var expectedSource = finalMobileIdentitySource[:argument.ArgumentStart] + "23" + finalMobileIdentitySource[argument.ArgumentEnd:]
			if !okay || edited != expectedSource {
				t.Fatalf("original source-edit bridge rejected exact opt-in snapshot: %s", message)
			}
			var editedDocument *mobileDocumentContext
			if document != nil {
				var next = *document
				next.Revision++
				editedDocument = &next
			}
			var rebuilt = finalMobileIdentityCompile(t, edited, version, true, editedDocument)
			var after = finalMobileIdentityRoot(t, rebuilt, edited, version, 5)
			if !reflect.DeepEqual(rebuilt.Document, editedDocument) ||
				!reflect.DeepEqual(rebuilt.PreviewSourceMap.Document, editedDocument) {
				t.Fatal("identity opt-in altered the independent document snapshot")
			}
			var expected = deepClonePlistMap(before)
			var action = expected["WFWorkflowActions"].([]any)[selected.ActionIndex].(map[string]any)
			action["WFWorkflowActionParameters"].(map[string]any)[argument.WireKey] = uint64(23)
			if !reflect.DeepEqual(expected, after) {
				t.Fatalf("literal edit changed the complete typed root beyond its scalar: %s", firstPlistDiffPath(expected, after, ""))
			}
		})
	}
}

func TestFinalMobileDocumentDerivedUUIDsDefaultsStayRandom(t *testing.T) {
	for _, test := range []struct {
		name   string
		policy any
	}{{"omitted", nil}, {"explicit_false", false}} {
		t.Run(test.name, func(t *testing.T) {
			var derived = finalMobileIdentityCompile(t, finalMobileIdentitySource, 3, true, nil)
			finalMobileIdentityRoot(t, derived, finalMobileIdentitySource, 3, 5)
			var first = finalMobileIdentityCompile(t, finalMobileIdentitySource, 3, test.policy, nil)
			var firstRoot = finalMobileIdentityRoot(t, first, finalMobileIdentitySource, 3, 4)
			var second = finalMobileIdentityCompile(t, finalMobileIdentitySource, 3, test.policy, nil)
			var secondRoot = finalMobileIdentityRoot(t, second, finalMobileIdentitySource, 3, 4)
			if first.PlistBase64 == second.PlistBase64 || reflect.DeepEqual(firstRoot, secondRoot) {
				t.Fatal("omitted/false request inherited deterministic identity policy")
			}
			if first.PlistBase64 == derived.PlistBase64 || second.PlistBase64 == derived.PlistBase64 {
				t.Fatal("random request reused the previous opt-in artifact")
			}
		})
	}
}

func TestFinalMobileDocumentDerivedUUIDsRejectWrongTypes(t *testing.T) {
	for _, test := range []struct {
		name   string
		policy any
	}{{"string", "true"}, {"number", 1}, {"array", []any{}}, {"object", map[string]any{}}} {
		t.Run(test.name, func(t *testing.T) {
			var result = finalMobileIdentityCompile(t, finalMobileIdentitySource, 3, test.policy, nil)
			if result.OK || result.PlistBase64 != "" || result.PreviewSourceMap != nil ||
				!strings.HasPrefix(result.Error, "NATIVE_DOCUMENT_REQUEST_INVALID:") {
				t.Fatalf("non-boolean opt-in was not rejected before compilation: %+v", result)
			}
		})
	}
}
