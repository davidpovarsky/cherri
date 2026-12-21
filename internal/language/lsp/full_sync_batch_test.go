package lsp

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// The server advertises Full synchronization. Each event replaces the entire
// document, and the notification's version belongs to the state after all
// ordered replacements. Exercise the actual fragmented JSON-RPC byte stream.
func TestLSPFullSyncBatchFinalDocument(t *testing.T) {
	const uri = "untitled:full-sync-batch"
	const initial = "let original=1\nlet result=original\n"
	const final = "/* 👩‍💻e\u0301 שלום */ let שם=\"שם\"\r\nlet result=שם\r\n"
	for _, tc := range []struct {
		name                       string
		changes                    []string
		version, expectedVersion   int
		expectedSource, symbol     string
		expectedDiagnosticVersions []int
	}{
		{"two_replacements", []string{"let incomplete =\n", final}, 9, 9, final, "שם", []int{7, 9}},
		{"three_replacements", []string{"let first=1\n", "let second=2\n", final}, 9, 9, final, "שם", []int{7, 9}},
		{"single_replacement", []string{final}, 9, 9, final, "שם", []int{7, 9}},
		{"empty_batch", []string{}, 9, 7, initial, "original", []int{7}},
		{"stale_batch", []string{"let older=3\n", final}, 6, 7, initial, "original", []int{7, 7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames := nextTypeRenameLSPExchange(t,
				nextTypeRenameLSPOpen(uri, 7, initial),
				fullSyncBatchChange(uri, tc.version, tc.changes...),
				p15Request("refs", "cherri/findReferences", finalReferenceLSPParams(
					uri, tc.expectedVersion, tc.expectedSource, strings.Index(tc.expectedSource, tc.symbol), true)))
			fullSyncBatchCapabilities(t, frames)
			publications := fullSyncBatchDiagnostics(t, frames, uri, tc.expectedDiagnosticVersions)
			for _, publication := range publications {
				if diagnostics := p15Array(t, publication["diagnostics"]); len(diagnostics) != 0 {
					t.Errorf("intermediate source escaped into diagnostics: %v", diagnostics)
				}
			}
			result := p15Object(t, p15Result(t, frames, "refs"))
			if result["coverage"] != "authorized-import-closure" {
				t.Fatalf("reference coverage changed: %v", result)
			}
			documents := p15Array(t, result["documents"])
			if len(documents) != 1 {
				t.Fatalf("expected one exact final snapshot: %v", documents)
			}
			document := p15Object(t, documents[0])
			if document["uri"] != uri || document["version"] != float64(tc.expectedVersion) ||
				document["text"] != tc.expectedSource ||
				document["sha256"] != fmt.Sprintf("%x", sha256.Sum256([]byte(tc.expectedSource))) {
				t.Errorf("final source/version/hash mismatch: %v", document)
			}
			locations := p15Array(t, result["locations"])
			expected := []int{strings.Index(tc.expectedSource, tc.symbol), strings.LastIndex(tc.expectedSource, tc.symbol)}
			if len(locations) != len(expected) {
				t.Fatalf("final declaration/use count: %v", locations)
			}
			for i, value := range locations {
				location := p15Object(t, value)
				span := p15Object(t, location["range"])
				start, startErr := p15E06ByteOffset(tc.expectedSource, span["start"])
				end, endErr := p15E06ByteOffset(tc.expectedSource, span["end"])
				if startErr != nil || endErr != nil || start != expected[i] || end != expected[i]+len(tc.symbol) ||
					location["uri"] != uri || location["declaration"] != (i == 0) {
					t.Errorf("final UTF-16 location mismatch: %v (%v, %v)", location, startErr, endErr)
				}
			}
		})
	}
}

func TestLSPFullSyncBatchEmptyFinalDocument(t *testing.T) {
	const uri = "untitled:full-sync-empty"
	const initial = "let value=1\nlet result=value\n"
	frames := nextTypeRenameLSPExchange(t,
		nextTypeRenameLSPOpen(uri, 7, initial),
		fullSyncBatchChange(uri, 9, initial, ""),
		p15Request("hover", "textDocument/hover", map[string]any{
			"textDocument": map[string]any{"uri": uri},
			"position":     map[string]any{"line": 0, "character": 5},
		}))
	fullSyncBatchDiagnostics(t, frames, uri, []int{7, 9})
	if result := p15Result(t, frames, "hover"); result != nil {
		t.Fatalf("cleared source still exposes the intermediate symbol: %v", result)
	}
}

func TestLSPFullSyncBatchFinalDiagnostics(t *testing.T) {
	const uri = "untitled:full-sync-diagnostics"
	frames := nextTypeRenameLSPExchange(t,
		nextTypeRenameLSPOpen(uri, 7, "let original=1\n"),
		fullSyncBatchChange(uri, 9, "let valid=1\n", "let value=1\nvalue=2\n"))
	publications := fullSyncBatchDiagnostics(t, frames, uri, []int{7, 9})
	diagnostics := p15Array(t, publications[1]["diagnostics"])
	if len(diagnostics) != 1 {
		t.Fatalf("expected the final immutable-assignment error: %v", diagnostics)
	}
	diagnostic := p15Object(t, diagnostics[0])
	if diagnostic["code"] != "E_ASSIGN_IMMUTABLE" {
		t.Fatalf("wrong final diagnostic: %v", diagnostic)
	}
	// The existing analyzer reports the whole assignment statement (value=2).
	p15AssertRange(t, diagnostic["range"], 1, 0, 1, 7)
}

func fullSyncBatchChange(uri string, version int, texts ...string) map[string]any {
	changes := make([]map[string]any, 0, len(texts))
	for _, text := range texts {
		changes = append(changes, map[string]any{"text": text})
	}
	return map[string]any{"jsonrpc": "2.0", "method": "textDocument/didChange", "params": map[string]any{
		"textDocument":   map[string]any{"uri": uri, "version": version},
		"contentChanges": changes,
	}}
}

func fullSyncBatchCapabilities(t *testing.T, frames []map[string]any) {
	t.Helper()
	capabilities := p15Object(t, p15Object(t, p15Result(t, frames, "init"))["capabilities"])
	if capabilities["textDocumentSync"] != float64(1) {
		t.Fatalf("fixture requires the advertised Full synchronization contract: %v", capabilities)
	}
}

func fullSyncBatchDiagnostics(t *testing.T, frames []map[string]any, uri string, versions []int) []map[string]any {
	t.Helper()
	var publications []map[string]any
	for _, frame := range frames {
		if frame["method"] == "textDocument/publishDiagnostics" {
			publications = append(publications, p15Object(t, frame["params"]))
		}
	}
	if len(publications) != len(versions) {
		t.Fatalf("expected one diagnostic publication per nonempty notification: %v", publications)
	}
	for i, publication := range publications {
		if publication["uri"] != uri || publication["version"] != float64(versions[i]) {
			t.Fatalf("diagnostics lost document/version identity: %v", publication)
		}
	}
	return publications
}
