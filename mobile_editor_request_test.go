package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/electrikmilk/cherri/internal/language/protocol"
)

func finalMobileEditorJSON(t *testing.T, method, uri string, version int, source string, offset int, newName string) string {
	t.Helper()
	prefix := source[:offset]
	request := map[string]any{"method": method,
		"textDocument": map[string]any{"uri": uri, "version": version, "sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(source)))},
		"position":     map[string]any{"line": strings.Count(prefix, "\n"), "character": len(utf16.Encode([]rune(prefix[strings.LastIndex(prefix, "\n")+1:])))},
	}
	if method == "rename" || method == "renameTypeSymbol" || method == "renameModuleAlias" {
		request["newName"] = newName
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func finalMobileEditorRecord(t *testing.T, name string, value any) {
	t.Helper()
	root := os.Getenv("CHERRI_FINAL_EDITOR_CONTEXT_EVIDENCE")
	if root == "" {
		return
	}
	dir := filepath.Join(root, strings.ReplaceAll(t.Name(), "/", "__"))
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, name+".json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func finalMobileEditorRange(text, needle string) protocol.Range {
	start := strings.Index(text, needle)
	prefix := text[:start]
	line := strings.Count(prefix, "\n")
	column := len(utf16.Encode([]rune(prefix[strings.LastIndex(prefix, "\n")+1:])))
	return protocol.Range{Start: protocol.Position{Line: line, Character: column}, End: protocol.Position{Line: line, Character: column + len(utf16.Encode([]rune(needle)))}}
}

func TestFinalMobileEditorActualMethodResponses(t *testing.T) {
	dir := t.TempDir()
	const library = "// defining source 😀\nfunction echo(value:Text,count:Number=1)->Text{return value}\nfunction extra(value:Text)->Text{return value}\n"
	const name = "context-library-af233cf2.cherri"
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(library), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	target := (&url.URL{Scheme: "file", Path: path}).String()
	const source = "import \"./context-library-af233cf2.cherri\" as kit\n" +
		"type Caption=Text\nlet original:Caption=\"שלום 😀\"\n" +
		"let answer=kit.echo(original,count:2)\nlet copy=original\n// original kit Caption\n"
	analyzed := analyzeVersionedForMobile(uri, 17, source)
	if !analyzed.Valid || analyzed.Version != 17 {
		t.Fatalf("original source invalid: %+v", analyzed)
	}
	defer closeEditorDocumentForMobile(uri)
	cases := []struct{ method, needle, newName string }{
		{"completion", "echo", ""}, {"hover", "echo", ""}, {"definition", "echo", ""}, {"signatureHelp", "count:2", ""},
		{"rename", "original", "changed"}, {"renameTypeSymbol", "Caption", "DisplayName"},
		{"renameModuleAlias", "kit\n", "tools"}, {"renameCapability", "original", ""},
	}
	for _, tc := range cases {
		t.Run(tc.method, func(t *testing.T) {
			offset := strings.Index(source, tc.needle) + 1
			if tc.method == "signatureHelp" {
				offset = strings.Index(source, "count:2") + len("count:2")
			}
			if tc.method == "completion" {
				offset = strings.Index(source, "echo") + 2
			}
			request := finalMobileEditorJSON(t, tc.method, uri, 17, source, offset, tc.newName)
			response := editorRequestForMobile(request)
			finalMobileEditorRecord(t, "request", json.RawMessage(request))
			finalMobileEditorRecord(t, "response", response)
			finalMobileEditorRecord(t, "source", map[string]any{"entry": source, "dependency": library, "entryURI": uri, "dependencyURI": target})
			if !response.OK || response.Error != "" || response.Method != tc.method || response.TextDocument == nil ||
				response.TextDocument.URI != uri || response.TextDocument.Version != 17 ||
				response.TextDocument.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(source))) || len(response.Documents) != 2 {
				t.Fatalf("unbound response: %+v", response)
			}
			for _, doc := range response.Documents {
				want := source
				if doc.URI == target {
					want = library
					if doc.Version != nil {
						t.Fatal("disk dependency invented a version")
					}
				} else if doc.URI != uri {
					t.Fatal("foreign source snapshot")
				}
				if doc.Text != want || doc.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(want))) {
					t.Fatal("snapshot source/hash mismatch")
				}
			}
			switch tc.method {
			case "completion":
				if response.Completion == nil || response.Completion.URI != uri || response.Completion.Version != 17 || len(response.Completion.Items) != 2 {
					t.Fatalf("namespace completion: %+v", response.Completion)
				}
				for i, want := range []string{"echo", "extra"} {
					item := response.Completion.Items[i]
					if item.Label != want || item.TextEdit == nil || item.TextEdit.NewText != want {
						t.Fatalf("original completion edit: %+v", item)
					}
				}
			case "hover":
				if response.Hover == nil || !response.Hover.OK || response.Hover.Range == nil ||
					*response.Hover.Range != finalMobileEditorRange(source, "echo") || !strings.Contains(response.Hover.Contents, "kit.echo") {
					t.Fatal("original imported hover absent")
				}
				legacy := hoverForMobile(source, 4, strings.Index("let answer=kit.echo(original,count:2)", "echo")+2)
				finalMobileEditorRecord(t, "old-fixed-uri-baseline", legacy)
				if legacy.OK {
					t.Fatal("fixture did not expose old fixed-URI context loss")
				}
			case "definition":
				if response.Definition == nil || !response.Definition.OK || response.Definition.URI != target || response.Definition.Range == nil ||
					*response.Definition.Range != finalMobileEditorRange(library, "echo") {
					t.Fatalf("foreign URI/range lost: %+v", response.Definition)
				}
			case "signatureHelp":
				if response.SignatureHelp == nil || !response.SignatureHelp.OK || response.SignatureHelp.ActiveParameter != 1 ||
					response.SignatureHelp.Label != "function kit.echo(value: Text, count: Number) -> Text" {
					t.Fatalf("original imported signature: %+v", response.SignatureHelp)
				}
			case "rename", "renameTypeSymbol", "renameModuleAlias":
				if len(response.DocumentEdits) != 1 {
					t.Fatal("missing exact document edit")
				}
				edit := response.DocumentEdits[0]
				if edit.TextDocument != *response.TextDocument || len(edit.Edits) < 2 ||
					edit.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(edit.Source))) {
					t.Fatal("unbound edit")
				}
				var want string
				switch tc.method {
				case "rename":
					want = strings.ReplaceAll(source[:strings.Index(source, "// original")], "original", "changed") + source[strings.Index(source, "// original"):]
				case "renameTypeSymbol":
					want = strings.ReplaceAll(source[:strings.Index(source, "// original")], "Caption", "DisplayName") + source[strings.Index(source, "// original"):]
				case "renameModuleAlias":
					want = strings.ReplaceAll(source[:strings.Index(source, "// original")], "kit", "tools") + source[strings.Index(source, "// original"):]
				}
				if edit.Source != want {
					t.Fatalf("whole proposed source differs:\n%s\nwant:\n%s", edit.Source, want)
				}
			case "renameCapability":
				if response.Symbol == nil || response.Symbol.Kind != "variable" || response.Symbol.RenameMethod != "rename" || response.Symbol.Declaration == nil ||
					response.Symbol.Range != finalMobileEditorRange(source, "original") {
					t.Fatalf("capability not from original symbol: %+v", response.Symbol)
				}
			}
			still := findReferencesForMobile(finalMobileReferenceRequest(t, uri, 17, source, strings.Index(source, "original"), true))
			if !still.OK || still.TextDocument.Version != 17 || len(still.Documents) != 1 || still.Documents[0].Text != source {
				t.Fatal("editor request mutated shared document")
			}
		})
	}
}

func TestFinalMobileEditorStrictJSONAndLifecycle(t *testing.T) {
	const source = "/* 😀 */ let value=\"x\"\nlet copy=value\n"
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(t.TempDir(), "current.cherri")}).String()
	analyzeVersionedForMobile(uri, 6, source)
	defer closeEditorDocumentForMobile(uri)
	good := finalMobileEditorJSON(t, "hover", uri, 6, source, strings.LastIndex(source, "value")+1, "")
	var base map[string]any
	if err := json.Unmarshal([]byte(good), &base); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{"malformed": "{", "null": "null", "trailing": good + " {}"}
	mutations := map[string]func(map[string]any){
		"missing_uri":             func(q map[string]any) { delete(q["textDocument"].(map[string]any), "uri") },
		"missing_hash":            func(q map[string]any) { delete(q["textDocument"].(map[string]any), "sha256") },
		"missing_version":         func(q map[string]any) { delete(q["textDocument"].(map[string]any), "version") },
		"float_version":           func(q map[string]any) { q["textDocument"].(map[string]any)["version"] = 6.5 },
		"overflow_version":        func(q map[string]any) { q["textDocument"].(map[string]any)["version"] = int64(1) << 40 },
		"wrong_position_type":     func(q map[string]any) { q["position"].(map[string]any)["line"] = "0" },
		"unknown_root_grant":      func(q map[string]any) { q["root"] = "/" },
		"unknown_overlay_grant":   func(q map[string]any) { q["overlays"] = map[string]any{"file:///foreign": "let secret=1"} },
		"unknown_method":          func(q map[string]any) { q["method"] = "openDocument" },
		"rename_missing_new_name": func(q map[string]any) { q["method"] = "rename" },
		"query_extra_new_name":    func(q map[string]any) { q["newName"] = "ignored" },
		"stale_version":           func(q map[string]any) { q["textDocument"].(map[string]any)["version"] = 5 },
		"split_surrogate":         func(q map[string]any) { q["position"] = map[string]any{"line": 0, "character": 4} },
	}
	for name, mutate := range mutations {
		var q map[string]any
		json.Unmarshal([]byte(good), &q)
		mutate(q)
		b, _ := json.Marshal(q)
		cases[name] = string(b)
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			r := editorRequestForMobile(request)
			finalMobileEditorRecord(t, "refusal", map[string]any{"request": request, "response": r})
			if r.OK || r.Error == "" || r.ErrorCode == "" || len(r.Documents) != 0 || len(r.DocumentEdits) != 0 || r.TextDocument != nil {
				t.Fatalf("invalid request leaked a result: %+v", r)
			}
		})
	}
	before := editorRequestForMobile(good)
	if !before.OK {
		t.Fatal(before)
	}
	replacement := strings.Replace(source, "\"x\"", "\"y\"", 1)
	analyzeVersionedForMobile(uri, 6, replacement)
	stale := editorRequestForMobile(good)
	if stale.OK || !strings.Contains(stale.Error, "hash") {
		t.Fatal("same-version stale text accepted")
	}
	fresh := finalMobileEditorJSON(t, "hover", uri, 6, replacement, strings.LastIndex(replacement, "value")+1, "")
	if !editorRequestForMobile(fresh).OK {
		t.Fatal("fresh same-version snapshot rejected")
	}
	if before.Documents[0].Text != source {
		t.Fatal("returned snapshot changed")
	}
	closeEditorDocumentForMobile(uri)
	if editorRequestForMobile(fresh).OK {
		t.Fatal("closed document accepted")
	}
	finalMobileEditorRecord(t, "lifecycle", map[string]any{"original": before, "stale": stale, "closed": editorRequestForMobile(fresh)})
}

func TestFinalMobileEditorOriginalNamedLabelCapability(t *testing.T) {
	const source = "function echo(_value:Text)->Text{return _value}\nlet result=echo(value:\"שלום\")\n"
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(t.TempDir(), "labels.cherri")}).String()
	if got := analyzeVersionedForMobile(uri, 10, source); !got.Valid {
		t.Fatal(got)
	}
	defer closeEditorDocumentForMobile(uri)
	offset := strings.LastIndex(source, "value:") + 1
	capability := editorRequestForMobile(finalMobileEditorJSON(t, "renameCapability", uri, 10, source, offset, ""))
	if !capability.OK || capability.Symbol == nil || capability.Symbol.Kind != "parameter" || capability.Symbol.RenameMethod != "rename" ||
		capability.Symbol.Name != "value" || capability.Symbol.DeclaredName != "_value" {
		t.Fatalf("label/declaration identity lost: %+v", capability)
	}
	renamed := editorRequestForMobile(finalMobileEditorJSON(t, "rename", uri, 10, source, offset, "_input"))
	want := "function echo(_input:Text)->Text{return _input}\nlet result=echo(input:\"שלום\")\n"
	if !renamed.OK || len(renamed.DocumentEdits) != 1 || renamed.DocumentEdits[0].Source != want {
		t.Fatalf("named parameter source edit wrong: %+v", renamed)
	}
	if !reflect.DeepEqual(renamed.DocumentEdits[0].TextDocument, *capability.TextDocument) {
		t.Fatal("capability/edit versions differ")
	}
	finalMobileEditorRecord(t, "capability", capability)
	finalMobileEditorRecord(t, "rename", renamed)
}
