package main

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"
)

func TestP10NativeDecompilerFactoryAndEntityRoundTrip(t *testing.T) {
	cases := []struct{ name, source, natural string }{
		{"factory_without_inverse", "bookmarkSafariURL(\"https://example.com\")\n", "bookmarkSafariURL("},
		{"optional_factory_fields", "createSafariTabGroup(ShortcutInput, \"Cherri coverage\")\n", "createSafariTabGroup("},
		{"view_open", "openSafariView(\"bookmarks\")\n", "openSafariView("},
		{"view_close", "closeSafariView(\"privateTabGroup\")\n", "closeSafariView("},
		{"maps_transport", "startMapsNavigation(ShortcutInput, ShortcutInput, \"driving\")\n", "startMapsNavigation("},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { p10AssertNativeDecompilerRoundTrip(t, tc.source, tc.natural) })
	}
}

func TestP10NativeDecompilerSafariProducerGraph(t *testing.T) {
	source, err := os.ReadFile("tests/apple-safari-workflows-20261206/workflow-legacy.cherri")
	if err != nil {
		t.Fatal(err)
	}
	p10AssertNativeDecompilerRoundTrip(t, string(source), "")
}

func p10AssertNativeDecompilerRoundTrip(t *testing.T, source, natural string) {
	t.Helper()
	compiled := compileForMobileMode(source, "Native catalog round trip", "legacy", false)
	if !compiled.OK {
		t.Fatalf("original source rejected: %s", compiled.Error)
	}
	original, err := base64.StdEncoding.DecodeString(compiled.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	decompiled := decompileForMobile(original, "Native catalog round trip")
	if !decompiled.OK {
		t.Fatalf("decompile rejected: %s", decompiled.Error)
	}
	if natural != "" && (!strings.Contains(decompiled.Source, natural) || strings.Contains(decompiled.Source, "rawAction(")) {
		t.Fatalf("representable native parameters lost their original source form:\n%s", decompiled.Source)
	}
	recompiled := compileForMobileMode(decompiled.Source, "Native catalog round trip", "legacy", false)
	if !recompiled.OK {
		t.Fatalf("decompiled source rejected: %s\n%s", recompiled.Error, decompiled.Source)
	}
	final, err := base64.StdEncoding.DecodeString(recompiled.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	comparison, err := CompareShortcutPlistsFullWorkflowSemantic(original, final)
	if err != nil {
		t.Fatal(err)
	}
	if !comparison.Equal {
		t.Fatalf("whole workflow changed: %+v\n%s", comparison.Differences, decompiled.Source)
	}
}

func TestP10NativeMobileImportPreservesExactWorkflow(t *testing.T) {
	var cases = []struct{ name, source, mode, natural string }{
		{"create_legacy", "createJournalEntry(\"Journal fixture\")\n", "legacy", "createJournalEntry("},
		{"create_v2", "createJournalEntry(\"Journal fixture\")\n", "v2", "createJournalEntry("},
		{"search_legacy", "searchJournalEntries(\"Journal fixture\")\n", "legacy", "searchJournalEntries("},
		{"search_v2", "searchJournalEntries(\"Journal fixture\")\n", "v2", "searchJournalEntries("},
		{"metadata", "#define from sharesheet, search, quickactions\n#define quickactions finder, services\nshow(\"Metadata\")\n", "legacy", "#define quickactions finder, services"},
		{"wait_legacy", "wait(5)\n", "legacy", "wait("},
		{"wait_v2", "wait(5)\n", "v2", "wait("},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var compiled = compileForMobileMode(tc.source, "Release Journal", tc.mode, false)
			if !compiled.OK {
				t.Fatal(compiled.Error)
			}
			var original, err = base64.StdEncoding.DecodeString(compiled.PlistBase64)
			if err != nil {
				t.Fatal(err)
			}
			var decoded = decompileForMobilePreservingWorkflow(original, "Release Journal")
			if !decoded.OK {
				t.Fatal(decoded.Error)
			}
			if !strings.Contains(decoded.Source, tc.natural) {
				t.Fatalf("original editable source form lost: %s", decoded.Source)
			}
			var rebuilt = compileForMobileMode(decoded.Source, "Release Journal", "legacy", false)
			if !rebuilt.OK {
				t.Fatal(rebuilt.Error)
			}
			var final, decodeErr = base64.StdEncoding.DecodeString(rebuilt.PlistBase64)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			var before, beforeErr = decodeShortcutRawMap(original)
			var after, afterErr = decodeShortcutRawMap(final)
			if beforeErr != nil || afterErr != nil {
				t.Fatal(beforeErr, afterErr)
			}
			if !plistValuesStrictlyEqual(before, after) {
				t.Fatalf("native mobile import changed complete workflow: %s", decoded.Source)
			}
			if compiled.SignedBase64 != "" || rebuilt.SignedBase64 != "" {
				t.Fatal("native import verification unexpectedly signed")
			}
		})
	}
}
