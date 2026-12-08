package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
	"howett.net/plist"
)

// Literal-only catalog slots retain the original dynamic fixture as a refusal
// oracle before their qualified literal is passed to the unchanged import oracle.
func literalNaturalQuantityCatalogFixture(t *testing.T, entry catalogActionInfo, parameter catalogParameter, source, unit string) string {
	t.Helper()
	if !parameter.Literal || parameter.Type != "qty" {
		t.Fatal("literal quantity fixture requires the canonical literal-only quantity contract")
	}
	var dynamicConstructor = fmt.Sprintf("qty(quantityMagnitude, %q)", unit)
	if strings.Count(source, dynamicConstructor) != 1 {
		t.Fatal("original quantity fixture must contain exactly one dynamic constructor")
	}
	var migrated, diagnostics, err = migrate.MigrateSourceWithDiagnostics(source)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("original dynamic quantity fixture migration: %v %v", err, diagnostics)
	}
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("dynamic_refused/legacy=%t", legacy), func(t *testing.T) {
			var fixture, mode = migrated, string(MobileCompileModeV2)
			if legacy {
				fixture, mode = source, string(MobileCompileModeLegacy)
			}
			var rejected = compileForMobileMode(fixture, "Natural import literal boundary", mode, false)
			if rejected.OK || rejected.Error == "" || rejected.PlistBase64 != "" || rejected.SignedBase64 != "" ||
				!strings.Contains(strings.ToLower(rejected.Error), "literal") {
				t.Fatalf("literal-only %s.%s accepted the original dynamic fixture or emitted output: %#v", entry.Name, parameter.Name, rejected)
			}
		})
	}
	return strings.Replace(source, dynamicConstructor, fmt.Sprintf("qty(5, %q)", unit), 1)
}

func TestNaturalQuantityLiteralRuntimeReferenceFallback(t *testing.T) {
	// Recover the native magnitude carrier from the original qualified dynamic
	// timer compiler route; it is a runtime reference, not a fabricated string.
	var referenceGraph = compileHybridDialectStrict(t, "native_quantity_reference",
		"#include 'actions/calendar'\nstartTimer(qty(ShortcutInput.number, \"sec\"))\n", true)
	var _, referenceParameters = appleMapsTestAction(t, referenceGraph, "is.workflow.actions.timer.start")
	var referenceQuantity = referenceParameters["WFDuration"].(map[string]any)
	var magnitude = referenceQuantity["Value"].(map[string]any)["Magnitude"].(map[string]any)
	if magnitude["Type"] != "ExtensionInput" || magnitude["Value"] != nil || magnitude["WFSerializationType"] != nil {
		t.Fatalf("original timer did not emit the qualified bare runtime reference: %#v", magnitude)
	}

	var spec = appleBooksTestSpecs[0]
	var original = compileHybridDialectStrict(t, "books_literal_quantity",
		appleBooksTestCall(t, spec, "duration", "qty(5, \"min\")", false), true)
	var raw = clonePlistMapDeep(original)
	var index, parameters = appleMapsTestAction(t, raw, spec.identifier)
	var quantity = parameters["duration"].(map[string]any)
	var value = quantity["Value"].(map[string]any)
	if quantity["WFSerializationType"] != "WFQuantityFieldValue" || value["Magnitude"] != "5" || value["Unit"] != "min" || len(value) != 2 {
		t.Fatalf("qualified Books literal fixture changed: %#v", quantity)
	}
	value["Magnitude"] = clonePlistMapDeep(magnitude)

	for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
		t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
			var data, err = plist.Marshal(raw, format)
			if err != nil {
				t.Fatal(err)
			}
			var doc, decodeErr = DecodeNativeShortcutDocument(data)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			assertP12CFDualVerified(t, "books_runtime_magnitude", doc,
				map[int]string{index: "EXACT_NATIVE_FALLBACK"}, nil, nil, []string{spec.name + "("})
		})
	}
}
