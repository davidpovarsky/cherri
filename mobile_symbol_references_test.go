package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func finalMobileReferenceRequest(t *testing.T, uri string, version int, code string, offset int, include bool) string {
	t.Helper()
	var prefix = code[:offset]
	var line = strings.Count(prefix, "\n")
	var column = len(utf16.Encode([]rune(prefix[strings.LastIndex(prefix, "\n")+1:])))
	var value = map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": version},
		"position":     map[string]any{"line": line, "character": column},
		"context":      map[string]any{"includeDeclaration": include},
	}
	var encoded, err = json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestFINALReferencesMobileVersionedProducer(t *testing.T) {
	var uri = (&url.URL{Scheme: "file", Path: filepath.Join(t.TempDir(), "main.cherri")}).String()
	const code = "/* 👩‍💻e\u0301 שלום */ let שם=\"שם\"\r\nlet result=שם\r\n"
	var analyzed = analyzeVersionedForMobile(uri, 7, code)
	if !analyzed.Valid || analyzed.Version != 7 {
		t.Fatalf("original shared analysis rejected source: %+v", analyzed)
	}
	defer sharedMobileService().CloseDocument(uri)
	var request = finalMobileReferenceRequest(t, uri, 7, code, strings.Index(code, "שם"), true)
	var result = findReferencesForMobile(request)
	if !result.OK || result.Error != "" || len(result.Locations) != 2 || len(result.Documents) != 1 {
		t.Fatalf("native producer: %+v", result)
	}
	if result.TextDocument == nil || result.TextDocument.URI != uri || result.TextDocument.Version != 7 || result.Coverage != "authorized-import-closure" {
		t.Fatal("missing actual source identity")
	}
	var document = result.Documents[0]
	if document.Text != code || document.URI != uri || document.Version == nil || *document.Version != 7 ||
		document.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(code))) {
		t.Fatal("wrong original snapshot")
	}
	var wantColumn = len(utf16.Encode([]rune(code[:strings.Index(code, "שם")])))
	if result.Locations[0].Range.Start.Line != 0 || result.Locations[0].Range.Start.Character != wantColumn ||
		!result.Locations[0].Declaration || result.Locations[1].Declaration || result.Locations[1].Range.Start.Line != 1 {
		t.Fatal("bridge coordinates/declaration distinction wrong")
	}
	var updated = "// updated\n" + code
	analyzeVersionedForMobile(uri, 8, updated)
	if stale := findReferencesForMobile(request); stale.OK || stale.Error == "" || len(stale.Locations) != 0 {
		t.Fatal("stale native request accepted")
	}
	var current = findReferencesForMobile(finalMobileReferenceRequest(t, uri, 8, updated, strings.Index(updated, "שם"), false))
	if !current.OK || len(current.Locations) != 1 || current.Locations[0].Range.Start.Line != 2 {
		t.Fatalf("current native request stale: %+v", current)
	}
	if result.Documents[0].Text != code {
		t.Fatal("old returned snapshot was mutated")
	}
}

func TestFINALReferencesMobileAuthorizedOverlays(t *testing.T) {
	var directory = t.TempDir()
	var path = filepath.Join(directory, "lib.cherri")
	var uri = (&url.URL{Scheme: "file", Path: filepath.Join(directory, "main.cherri")}).String()
	var dependency = (&url.URL{Scheme: "file", Path: path}).String()
	const library = "function echo(value:Text)->Text{return value}\n"
	if err := os.WriteFile(path, []byte(library), 0600); err != nil {
		t.Fatal(err)
	}
	const code = "import \"./lib.cherri\" as kit\nlet result=kit.echo(\"x\")\n"
	analyzeVersionedForMobile(uri, 7, code)
	analyzeVersionedForMobile(dependency, 11, "// original overlay\n"+library)
	defer sharedMobileService().CloseDocument(uri)
	defer sharedMobileService().CloseDocument(dependency)
	var result = findReferencesForMobile(finalMobileReferenceRequest(t, uri, 7, code, strings.Index(code, "echo"), true))
	if !result.OK || len(result.Locations) != 2 || len(result.Documents) != 2 {
		t.Fatalf("original imported source refs: %+v", result)
	}
	var found bool
	for _, document := range result.Documents {
		if document.URI == dependency {
			found = true
			if document.Version == nil || *document.Version != 11 || document.Text != "// original overlay\n"+library {
				t.Fatal("overlay identity lost through mobile producer")
			}
		}
	}
	if !found {
		t.Fatal("missing authorized dependency snapshot")
	}
	sharedMobileService().CloseDocument(dependency)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if stale := findReferencesForMobile(finalMobileReferenceRequest(t, uri, 7, code, strings.Index(code, "echo"), true)); stale.OK || len(stale.Locations) != 0 {
		t.Fatal("mobile producer reused revoked dependency")
	}
}

func TestFINALReferencesMobileRefusals(t *testing.T) {
	var uri = (&url.URL{Scheme: "file", Path: filepath.Join(t.TempDir(), "main.cherri")}).String()
	const code = "/* 🍒 */ let value=1\n"
	analyzeVersionedForMobile(uri, 7, code)
	defer sharedMobileService().CloseDocument(uri)
	var request = finalMobileReferenceRequest(t, uri, 7, code, strings.Index(code, "value"), true)
	for _, test := range []struct{ name, request string }{
		{"malformed", "{"},
		{"null", "null"},
		{"array", "[]"},
		{"empty", "{}"},
		{"missing_version", strings.Replace(request, "\"version\":7", "\"unexpected\":7", 1)},
		{"stale", strings.Replace(request, "\"version\":7", "\"version\":6", 1)},
		{"wrong_type", strings.Replace(request, "\"version\":7", "\"version\":\"7\"", 1)},
		{"overflow", strings.Replace(request, "\"version\":7", "\"version\":2147483648", 1)},
		{"split_surrogate", fmt.Sprintf("{\"textDocument\":{\"uri\":%q,\"version\":7},\"position\":{\"line\":0,\"character\":4},\"context\":{\"includeDeclaration\":true}}", uri)},
		{"clamped_line", fmt.Sprintf("{\"textDocument\":{\"uri\":%q,\"version\":7},\"position\":{\"line\":99,\"character\":0},\"context\":{\"includeDeclaration\":true}}", uri)},
		{"clamped_column", fmt.Sprintf("{\"textDocument\":{\"uri\":%q,\"version\":7},\"position\":{\"line\":0,\"character\":999},\"context\":{\"includeDeclaration\":true}}", uri)},
		{"missing_include", strings.Replace(request, "\"includeDeclaration\":true", "\"unexpected\":true", 1)},
		{"unknown_source", strings.Replace(request, uri, uri+"-unopened", 1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			var response = findReferencesForMobile(test.request)
			if response.OK || response.Error == "" || response.TextDocument != nil || len(response.Documents) != 0 || len(response.Locations) != 0 {
				t.Fatalf("partial unsafe result: %+v", response)
			}
		})
	}
	var unused = "let value=1\n"
	analyzeVersionedForMobile(uri, 8, unused)
	var empty = findReferencesForMobile(finalMobileReferenceRequest(t, uri, 8, unused, 4, false))
	var encoded, err = json.Marshal(empty)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	if !empty.OK || len(empty.Locations) != 0 || wire["locations"] == nil || wire["documents"] == nil {
		t.Fatalf("empty success must retain collection shape: %s", encoded)
	}
}

func TestFINALReferencesMobileCloseDocumentScope(t *testing.T) {
	var directory = t.TempDir()
	var first = (&url.URL{Scheme: "file", Path: filepath.Join(directory, "first.cherri")}).String()
	var second = (&url.URL{Scheme: "file", Path: filepath.Join(directory, "second.cherri")}).String()
	const code = "let value=1\nlet result=value\n"
	analyzeVersionedForMobile(first, 7, code)
	analyzeVersionedForMobile(second, 7, code)
	defer closeEditorDocumentForMobile(first)
	defer closeEditorDocumentForMobile(second)
	var firstRequest = finalMobileReferenceRequest(t, first, 7, code, 4, true)
	var secondRequest = finalMobileReferenceRequest(t, second, 7, code, 4, true)
	closeEditorDocumentForMobile(first)
	if result := findReferencesForMobile(firstRequest); result.OK || len(result.Locations) != 0 {
		t.Fatal("closed native document retained source references")
	}
	closeEditorDocumentForMobile("")
	closeEditorDocumentForMobile(first)
	if result := findReferencesForMobile(secondRequest); !result.OK || len(result.Locations) != 2 || result.TextDocument.URI != second {
		t.Fatalf("closing one URI changed another window: %+v", result)
	}
}
