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
