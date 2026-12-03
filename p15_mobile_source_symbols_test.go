package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
)

// These are compiler/JSON metadata controls, not provider installation or native
// execution evidence. The declarations use the already supported external-action
// syntax of each actual frontend; no source-name regex supplies the result.
func p15SourceSymbolsSource(mode, actionName, functionName string) string {
	const descriptor = `{"AppIntentIdentifier":"IsOnlineIntent","BundleIdentifier":"com.sindresorhus.Actions","Name":"Actions","TeamIdentifier":"YG56YK5RN5"}`
	if mode == "legacy" {
		return "#define name SourceSymbolsLegacy\n" +
			"action 'com.sindresorhus.Actions.IsOnlineIntent' " + actionName + "(): variable {\"AppIntentDescriptor\":" + descriptor + "}\n" +
			"function " + functionName + "() { show(\"unused function\") }\n" +
			"// appActionsCommentOnly is not declared.\nshow(\"שלום 😀 appActionsLiteralOnly\")\n"
	}
	return "action 'com.sindresorhus.Actions.IsOnlineIntent' " + actionName +
		"(dictionary ?__actionsAppDescriptor: 'AppIntentDescriptor' = " + descriptor + "): variable\n" +
		"function " + functionName + "() -> Text { return \"unused function\" }\n" +
		"// appActionsCommentOnly is not declared.\nshow(\"שלום 😀 appActionsLiteralOnly\")\n"
}

func p15SourceSymbolsError(response mobileCompileResponse, source, mode string, expected ...string) error {
	if !response.OK {
		return fmt.Errorf("actual %s compilation failed: %s", mode, response.Error)
	}
	symbols := response.SourceSymbols
	digest := sha256.Sum256([]byte(source))
	if symbols == nil || symbols.Schema != "cherri.document-callables/v1" ||
		symbols.SourceSHA256 != hex.EncodeToString(digest[:]) || symbols.Mode != mode || response.Mode != mode {
		return fmt.Errorf("symbols do not belong to this exact source/frontend: %+v", symbols)
	}
	if symbols.CallableNames == nil || !sort.StringsAreSorted(symbols.CallableNames) {
		return fmt.Errorf("missing or unstable callable-name inventory")
	}
	names := make(map[string]bool, len(symbols.CallableNames))
	for _, name := range symbols.CallableNames {
		if name == "" || names[name] {
			return fmt.Errorf("empty or duplicate callable name: %q", name)
		}
		names[name] = true
	}
	for _, name := range expected {
		if !names[name] {
			return fmt.Errorf("actual authored callable missing: %q", name)
		}
	}
	if names["appActionsCommentOnly"] || names["appActionsLiteralOnly"] {
		return fmt.Errorf("text/comment content was invented as a declaration")
	}
	return nil
}

func TestP15MobileSourceSymbolsBothDialectsAndWire(t *testing.T) {
	for _, tc := range []struct{ requested, actual string }{
		{"v2", "v2"}, {"legacy", "legacy"}, {"auto", "v2"}, {"auto", "legacy"},
	} {
		t.Run(tc.requested+"_"+tc.actual, func(t *testing.T) {
			source := p15SourceSymbolsSource(tc.actual, "appActionsIsOnline", "appActionsAuthoredFunction")
			response := compileForMobileMode(source, "SourceSymbols", tc.requested, false)
			if err := p15SourceSymbolsError(response, source, tc.actual, "appActionsIsOnline", "appActionsAuthoredFunction", "show"); err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(response)
			if err != nil {
				t.Fatal(err)
			}
			var wire mobileCompileResponse
			if err := json.Unmarshal(raw, &wire); err != nil {
				t.Fatal(err)
			}
			if err := p15SourceSymbolsError(wire, source, tc.actual, "appActionsIsOnline", "appActionsAuthoredFunction"); err != nil {
				t.Fatal(err)
			}
			var object map[string]json.RawMessage
			if err := json.Unmarshal(raw, &object); err != nil {
				t.Fatal(err)
			}
			var symbols map[string]json.RawMessage
			if err := json.Unmarshal(object["sourceSymbols"], &symbols); err != nil {
				t.Fatal(err)
			}
			if len(symbols) != 4 || symbols["schema"] == nil || symbols["sourceSha256"] == nil || symbols["mode"] == nil || symbols["callableNames"] == nil {
				t.Fatalf("unexpected source-symbol wire contract: %s", object["sourceSymbols"])
			}
			plistBytes, err := base64.StdEncoding.DecodeString(response.PlistBase64)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(plistBytes, []byte("cherri.document-callables/v1")) || bytes.Contains(plistBytes, []byte("<key>sourceSymbols</key>")) {
				t.Fatal("editor metadata leaked into the native workflow")
			}
		})
	}
}

func TestP15MobileSourceSymbolsUseActualDocumentImports(t *testing.T) {
	for _, mode := range []string{"v2", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			entry := filepath.Join(root, "entry.cherri")
			var source, module string
			if mode == "legacy" {
				module = "action 'com.sindresorhus.Actions.IsOnlineIntent' appActionsIncluded(): variable {}\n"
				source = "#include 'library.cherri'\nshow(\"rooted Legacy source\")\n"
			} else {
				module = "function message() -> Text { return \"rooted V2 module\" }\n"
				source = "import \"library.cherri\" as lib\nfunction appActionsLocalFunction() -> Text { return lib.message() }\nshow(lib.message())\n"
			}
			if err := os.WriteFile(filepath.Join(root, "library.cherri"), []byte(module), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			document := mobileDocumentContext{
				URI:        (&url.URL{Scheme: "file", Path: entry}).String(),
				DocumentID: "c8bc794d-d5cd-49ab-a36b-5cd3db6ac028", Revision: 7, AssetRevision: 3,
			}
			request := mobileDocumentCompileRequest{Source: source, Name: "DocumentSourceSymbols", Mode: mode, Document: &document}
			raw, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			response := compileDocumentForMobile(string(raw))
			expected := "appActionsLocalFunction"
			if mode == "legacy" {
				expected = "appActionsIncluded"
			}
			if err := p15SourceSymbolsError(response, source, mode, expected); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(response.Document, &document) {
				t.Fatal("source symbols detached from their actual document context")
			}
			// Losing the source directory must not quietly turn an unresolvable
			// imported source into an authoritative empty-name inventory.
			request.Document = &mobileDocumentContext{DocumentID: document.DocumentID, Revision: 8}
			raw, err = json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			refused := compileDocumentForMobile(string(raw))
			if refused.OK || refused.SourceSymbols != nil {
				t.Fatal("a draft without file authority published imported source symbols")
			}
		})
	}
}

func TestP15MobileSourceSymbolsFailuresStayUnauthoritative(t *testing.T) {
	for _, tc := range []struct{ name, source, mode string }{
		{"v2_parse", "let broken = ;\n", "v2"},
		{"v2_legacy_syntax", "#define name LegacySource\nshow(\"valid only in Legacy\")\n", "v2"},
		{"legacy_parse", "unregisteredSourceSymbolsAction()\n", "legacy"},
		{"mode", "show(\"mode\")\n", "other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := compileForMobileMode(tc.source, "InvalidSourceSymbols", tc.mode, false)
			if response.OK || response.SourceSymbols != nil {
				t.Fatalf("failed source granted callable authority: %+v", response)
			}
			raw, err := json.Marshal(response)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(raw, []byte(`"sourceSymbols"`)) {
				t.Fatalf("failure wire contains authoritative symbols: %s", raw)
			}
		})
	}
	invalidDocument := &mobileDocumentContext{DocumentID: "not-a-uuid"}
	if response := compileForMobileDocumentWithOptions("show(\"x\")\n", "InvalidDocument", "v2", false, CompileOptions{}, invalidDocument); response.OK || response.SourceSymbols != nil {
		t.Fatal("invalid document context published source symbols")
	}
}

func TestP15MobileSourceSymbolsAreIsolatedAcrossRequests(t *testing.T) {
	firstSource := p15SourceSymbolsSource("legacy", "appActionsFirstRequest", "appActionsFirstFunction")
	first := compileForMobileMode(firstSource, "FirstSymbols", "legacy", false)
	if err := p15SourceSymbolsError(first, firstSource, "legacy", "appActionsFirstRequest", "appActionsFirstFunction"); err != nil {
		t.Fatal(err)
	}
	before, err := json.Marshal(first.SourceSymbols)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errors := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			mode := "v2"
			if index%2 != 0 {
				mode = "legacy"
			}
			action := fmt.Sprintf("appActionsRequest%d", index)
			function := fmt.Sprintf("appActionsFunction%d", index)
			source := p15SourceSymbolsSource(mode, action, function)
			response := compileForMobileMode(source, "IsolatedSourceSymbols", mode, false)
			if err := p15SourceSymbolsError(response, source, mode, action, function); err != nil {
				errors <- err
				return
			}
			for _, name := range response.SourceSymbols.CallableNames {
				if name == "appActionsFirstRequest" || name == "appActionsFirstFunction" ||
					(strings.HasPrefix(name, "appActionsRequest") && name != action) ||
					(strings.HasPrefix(name, "appActionsFunction") && name != function) {
					errors <- fmt.Errorf("%s request inherited unrelated name %s", mode, name)
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
	after, err := json.Marshal(first.SourceSymbols)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("later compilation mutated an earlier source-symbol snapshot")
	}
}

func TestP15MobileSourceSymbolsSinkDoesNotChangeNativeOutput(t *testing.T) {
	const source = "function appActionsUnused() -> Text { return \"preserved\" }\nshow(\"native output stays exact\")\n"
	options := CompileOptions{DeriveUUIDs: true}
	without, err := CompileSourceToPlistWithOptions("source-symbols.cherri", source, options)
	if err != nil {
		t.Fatal(err)
	}
	callables := []string{"stale_previous_request"}
	options.mobileCallableNames = &callables
	with, err := CompileSourceToPlistWithOptions("source-symbols.cherri", source, options)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(without, with) {
		t.Fatal("requesting editor callable metadata changed the exact native plist bytes")
	}
	if !sort.StringsAreSorted(callables) || !slices.Contains(callables, "appActionsUnused") || slices.Contains(callables, "stale_previous_request") {
		t.Fatalf("actual successful compiler sink differs: %v", callables)
	}
	if _, err := CompileSourceToPlistWithOptions("source-symbols.cherri", "let broken = ;\n", options); err == nil || callables != nil {
		t.Fatal("a failed compiler invocation retained earlier callable authority")
	}
}
