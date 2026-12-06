package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/protocol"
)

func finalMobileEnumMemberRequest(t *testing.T, uri string, version int, text, newName string) string {
	t.Helper()
	raw := finalMobileEditorJSON(t, "rename", uri, version, text, strings.LastIndex(text, "Ready")+1, newName)
	var request map[string]any
	if err := json.Unmarshal([]byte(raw), &request); err != nil {
		t.Fatal(err)
	}
	request["method"] = "renameEnumMember"
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestFinalMobileEnumMemberRenameOriginalJSON(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		name := "implicit"
		member := "Ready"
		first := "Available=\"Ready\""
		if explicit {
			name = "explicit"
			member = "Ready=\"wire-ready\""
			first = "Available"
		}
		t.Run(name, func(t *testing.T) {
			uri := "file:///enum-member-mobile-" + name + ".cherri"
			text := "// 😀 שלום\r\nenum Mode{" + member + ",Done=\"done\"}\r\nlet a:Mode=.Ready\r\n"
			expected := "// 😀 שלום\r\nenum Mode{Available=\"Ready\",Done=\"done\"}\r\nlet a:Mode=.Available\r\n"
			if explicit {
				expected = strings.Replace(expected, "Available=\"Ready\"", "Available=\"wire-ready\"", 1)
			}
			analyzed := analyzeVersionedForMobile(uri, 31, text)
			if !analyzed.Valid {
				t.Fatal("original fixture invalid", analyzed)
			}
			defer closeEditorDocumentForMobile(uri)
			capabilityRequest := finalMobileEditorJSON(t, "renameCapability", uri, 31, text, strings.LastIndex(text, "Ready")+1, "")
			capability := editorRequestForMobile(capabilityRequest)
			request := finalMobileEnumMemberRequest(t, uri, 31, text, "Available")
			response := editorRequestForMobile(request)
			finalMobileEditorRecord(t, "capability-request", json.RawMessage(capabilityRequest))
			finalMobileEditorRecord(t, "capability-response", capability)
			finalMobileEditorRecord(t, "rename-request", json.RawMessage(request))
			finalMobileEditorRecord(t, "rename-response", response)
			finalMobileEditorRecord(t, "source", map[string]any{"original": text, "expected": expected})
			if !capability.OK || capability.Symbol == nil || capability.Symbol.Kind != "enumMember" || capability.Symbol.RenameMethod != "renameEnumMember" || capability.Symbol.Declaration == nil {
				t.Fatal("explicit native capability missing", capability)
			}
			if !response.OK || len(response.DocumentEdits) != 1 || len(response.Documents) != 1 || response.TextDocument == nil {
				t.Fatal("real mobile proposal rejected", response)
			}
			edit := response.DocumentEdits[0]
			if edit.TextDocument != *response.TextDocument || edit.TextDocument.URI != uri || edit.TextDocument.Version != 31 ||
				edit.TextDocument.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(text))) || edit.Source != expected ||
				edit.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(expected))) || len(edit.Edits) != 2 ||
				edit.Edits[0].NewText != first || edit.Edits[1].NewText != "Available" {
				t.Fatal("unbound native source proposal", edit)
			}
			firstRange := finalMobileEditorRange(text, "Ready")
			secondRange := protocol.Range{Start: protocol.Position{Line: 2, Character: 12}, End: protocol.Position{Line: 2, Character: 17}}
			if edit.Edits[0].Range != firstRange || edit.Edits[1].Range != secondRange {
				t.Fatal("wrong original UTF-16 ranges", edit.Edits)
			}
			if response.Documents[0].Text != text {
				t.Fatal("original snapshot replaced by proposal")
			}
			still := findReferencesForMobile(finalMobileReferenceRequest(t, uri, 31, text, strings.LastIndex(text, "Ready")+1, true))
			if !still.OK || len(still.Locations) != 2 || len(still.Documents) != 1 || still.Documents[0].Text != text {
				t.Fatal("rename mutated the original shared service", still)
			}
		})
	}
}

func TestFinalMobileEnumMemberRenameLifecycleAndRequiredName(t *testing.T) {
	const uri = "file:///enum-member-mobile-lifecycle.cherri"
	const text = "enum Mode{Ready}\nlet a=Mode.Ready\n"
	if r := analyzeVersionedForMobile(uri, 4, text); !r.Valid {
		t.Fatal(r)
	}
	defer closeEditorDocumentForMobile(uri)
	request := finalMobileEnumMemberRequest(t, uri, 4, text, "Available")
	var missing map[string]any
	if err := json.Unmarshal([]byte(request), &missing); err != nil {
		t.Fatal(err)
	}
	delete(missing, "newName")
	encoded, err := json.Marshal(missing)
	if err != nil {
		t.Fatal(err)
	}
	withoutName := editorRequestForMobile(string(encoded))
	if withoutName.OK || withoutName.ErrorCode != "INVALID_EDITOR_REQUEST" {
		t.Fatal("new rename admitted without explicit name", withoutName)
	}
	if r := analyzeVersionedForMobile(uri, 4, strings.ReplaceAll(text, "Ready", "Done")); !r.Valid {
		t.Fatal(r)
	}
	stale := editorRequestForMobile(request)
	if stale.OK || len(stale.DocumentEdits) != 0 || stale.ErrorCode != "EDITOR_REQUEST_REJECTED" {
		t.Fatal("same-version source replacement accepted", stale)
	}
	closeEditorDocumentForMobile(uri)
	closed := editorRequestForMobile(request)
	if closed.OK || len(closed.DocumentEdits) != 0 {
		t.Fatal("closed source accepted", closed)
	}
	finalMobileEditorRecord(t, "refusals", map[string]any{"request": json.RawMessage(request), "missingName": withoutName, "sameVersionDifferentBytes": stale, "closed": closed})
}
