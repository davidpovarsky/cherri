/*
 * Copyright (c) Cherri
 */

package main

import (
	"fmt"
	"strings"
	"testing"

	"howett.net/plist"
)

func naturalQuantityDocument(t *testing.T, label string, raw map[string]any) *NativeShortcutDocument {
	t.Helper()
	var data, err = plist.Marshal(raw, plist.XMLFormat)
	if err != nil {
		t.Fatalf("%s marshal: %v", label, err)
	}
	var doc, decodeErr = DecodeNativeShortcutDocument(data)
	if decodeErr != nil {
		t.Fatalf("%s decode: %v", label, decodeErr)
	}
	return doc
}

func naturalQuantityConsumerIndex(t *testing.T, doc *NativeShortcutDocument, identifier string) int {
	t.Helper()
	var found = -1
	for i, action := range doc.Actions {
		if action.Identifier == identifier {
			if found >= 0 {
				t.Fatalf("duplicate quantity consumer %s", identifier)
			}
			found = i
		}
	}
	if found < 0 {
		t.Fatalf("missing quantity consumer %s", identifier)
	}
	return found
}

// Every successful natural claim must pass both complete strict roundtrips
// and the semantic check captured before import provenance is applied.
func assertNaturalQuantityImport(t *testing.T, label string, doc *NativeShortcutDocument, identifier string) (*HybridImportPlan, string, string) {
	t.Helper()
	var index = naturalQuantityConsumerIndex(t, doc, identifier)
	return assertP12CFDualVerified(t, label, doc,
		map[int]string{index: "NATURAL_VERIFIED"},
		[]string{"qty("}, []string{"qty("}, nil)
}

func TestNaturalQuantityStaticImport(t *testing.T) {
	for _, magnitude := range []string{"0", "2", "2.25", "-1", "-0.25", "1000000000000000"} {
		t.Run(magnitude, func(t *testing.T) {
			var source = "#include 'actions/calendar'\nstartTimer(qty(" + magnitude + ", \"sec\"))\n"
			var raw = compileHybridDialectStrict(t, magnitude, source, true)
			var doc = naturalQuantityDocument(t, magnitude, raw)
			_, legacy, v2 := assertNaturalQuantityImport(t, magnitude, doc, "is.workflow.actions.timer.start")
			var want = "startTimer(qty(" + magnitude + ", \"sec\"))"
			if !strings.Contains(legacy, want) || !strings.Contains(v2, want) {
				t.Fatalf("missing editable quantity %q\nLegacy:\n%s\nV2:\n%s", want, legacy, v2)
			}
		})
	}
}

func TestNaturalQuantityDynamicImport(t *testing.T) {
	var cases = []struct{ name, setup, operand string }{
		{"arithmetic", "const seconds = 1 + 1", "seconds"},
		{"action_result", "const seconds = round(2.2)", "seconds"},
		{"mutable", "@seconds = 2", "@seconds"},
		{"shortcut_input", "", "ShortcutInput.number"},
		{"clipboard", "", "Clipboard.number"},
		{"device_property", "", "Device[\"Screen Width\"].number"},
		{"dictionary_key", "const data = {\"seconds\":2}", "data[\"seconds\"].number"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var source = "#include 'actions/calendar'\n#include 'actions/math'\n" + tc.setup +
				"\nstartTimer(qty(" + tc.operand + ", \"sec\"))\n"
			var raw = compileHybridDialectStrict(t, tc.name, source, true)
			var doc = naturalQuantityDocument(t, tc.name, raw)
			assertNaturalQuantityImport(t, tc.name, doc, "is.workflow.actions.timer.start")
		})
	}
}

func TestNaturalQuantityCatalogImport(t *testing.T) {
	resetCompilerStateFully()
	defer resetParser()
	relativePath = ""
	markBuiltins()
	defineRawAction()
	loadStandardActions()
	var catalog = buildActionCatalog()
	var categories = buildActionIncludeCategoryMap()
	var tested = 0
	for _, entry := range catalog {
		for parameterIndex, parameter := range entry.Parameters {
			if parameter.Type != "qty" {
				continue
			}
			tested++
			t.Run(entry.Name+"/"+parameter.Name, func(t *testing.T) {
				var limit = parameterIndex
				for i, p := range entry.Parameters {
					if !p.Optional && i > limit {
						limit = i
					}
				}
				var arguments []string
				var unit = "sec"
				if len(parameter.EnumValues) > 0 {
					unit = parameter.EnumValues[0]
				}
				for i := 0; i <= limit; i++ {
					if i == parameterIndex {
						arguments = append(arguments, fmt.Sprintf("qty(quantityMagnitude, %q)", unit))
					} else {
						arguments = append(arguments, legacyNonDefaultArgForParam(entry.Name, entry.Parameters[i]))
					}
				}
				var source = "#define mac true\n"
				if category := categories[entry.Name]; category != "" {
					source += "#include 'actions/" + category + "'\n"
				}
				source += "const quantityMagnitude = 2 + 3\n" + entry.Name + "(" + strings.Join(arguments, ", ") + ")\n"
				if parameter.Literal {
					source = literalNaturalQuantityCatalogFixture(t, entry, parameter, source, unit)
				}
				var raw = compileHybridDialectStrict(t, entry.Name, source, true)
				var doc = naturalQuantityDocument(t, entry.Name, raw)
				assertNaturalQuantityImport(t, entry.Name, doc, entry.ShortcutIdentifier)
			})
		}
	}
	if tested < 4 {
		t.Fatalf("quantity catalog coverage unexpectedly shrank: %d", tested)
	}
	t.Logf("checked natural import of all %d catalog quantity parameters in both dialects", tested)
}

func TestNaturalQuantityOmittedDefaultImport(t *testing.T) {
	var source = "#include 'actions/music'\nseek(qty(2, \"sec\"))\n"
	var raw = compileHybridDialectStrict(t, "omitted_seek_default", source, true)
	var doc = naturalQuantityDocument(t, "omitted_seek_default", raw)
	var index = naturalQuantityConsumerIndex(t, doc, "is.workflow.actions.seek")
	if _, exists := doc.Actions[index].Parameters["WFSeekBehavior"]; exists {
		t.Fatal("fixture must omit the default behavior wire field")
	}
	assertNaturalQuantityImport(t, "omitted_seek_default", doc, "is.workflow.actions.seek")
}

func TestNaturalQuantityMissingRequiredInputFallback(t *testing.T) {
	var source = "#include 'actions/calendar'\nadjustDate(\"2026-01-01\", \"Add\", qty(2, \"days\"))\n"
	var original = compileHybridDialectStrict(t, "required_adjust_date_input", source, true)
	for _, key := range []string{"WFDate", "WFAdjustOperation"} {
		t.Run(key, func(t *testing.T) {
			var raw = clonePlistMapDeep(original)
			var actions = raw["WFWorkflowActions"].([]any)
			var parameters = actions[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
			if _, exists := parameters[key]; !exists {
				t.Fatalf("fixture must contain required field %s", key)
			}
			delete(parameters, key)
			var doc = naturalQuantityDocument(t, key, raw)
			assertP12CFDualVerified(t, key, doc,
				map[int]string{0: "EXACT_NATIVE_FALLBACK"}, nil, nil, []string{"adjustDate("})
		})
	}
}

// The current V2 route contract rejects ShortcutInput as a nonliteral argument.
// A quantity becoming representable must not promote the whole action when a
// different parameter cannot yet pass both compilers' semantic checks.
func TestNaturalQuantityUnsupportedRouteFallback(t *testing.T) {
	var source = "#include 'actions/music'\nseek(qty(2, \"sec\"), nil, ShortcutInput)\n"
	var raw = compileHybridDialectStrict(t, "unsupported_seek_route", source, true)
	var doc = naturalQuantityDocument(t, "unsupported_seek_route", raw)
	assertP12CFDualVerified(t, "unsupported_seek_route", doc,
		map[int]string{0: "EXACT_NATIVE_FALLBACK"}, nil, nil, []string{"seek(qty("})
}

func TestNaturalQuantityUnrepresentableWireFallback(t *testing.T) {
	var cases = []struct {
		name   string
		mutate func(map[string]any, map[string]any)
	}{
		{"integer_magnitude", func(q, v map[string]any) { v["Magnitude"] = int64(2) }},
		{"real_magnitude", func(q, v map[string]any) { v["Magnitude"] = float64(2.25) }},
		{"leading_zero", func(q, v map[string]any) { v["Magnitude"] = "02" }},
		{"trailing_zero", func(q, v map[string]any) { v["Magnitude"] = "2.0" }},
		{"plus_sign", func(q, v map[string]any) { v["Magnitude"] = "+2" }},
		{"whitespace", func(q, v map[string]any) { v["Magnitude"] = " 2" }},
		{"nan", func(q, v map[string]any) { v["Magnitude"] = "NaN" }},
		{"infinity", func(q, v map[string]any) { v["Magnitude"] = "+Inf" }},
		{"missing_magnitude", func(q, v map[string]any) { delete(v, "Magnitude") }},
		{"missing_unit", func(q, v map[string]any) { delete(v, "Unit") }},
		{"empty_unit", func(q, v map[string]any) { v["Unit"] = "" }},
		{"numeric_unit", func(q, v map[string]any) { v["Unit"] = int64(1) }},
		{"unknown_wrapper_field", func(q, v map[string]any) { q["FutureField"] = "preserve" }},
		{"unknown_value_field", func(q, v map[string]any) { v["FutureField"] = "preserve" }},
		{"wrapped_reference", func(q, v map[string]any) {
			v["Magnitude"] = map[string]any{
				"WFSerializationType": "WFTextTokenAttachment",
				"Value":               map[string]any{"Type": "ExtensionInput"},
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var value = map[string]any{"Magnitude": "2", "Unit": "sec"}
			var quantity = map[string]any{"WFSerializationType": "WFQuantityFieldValue", "Value": value}
			tc.mutate(quantity, value)
			var doc = p12BuildNativeDoc(t, tc.name, []any{
				map[string]any{
					"WFWorkflowActionIdentifier": "is.workflow.actions.timer.start",
					"WFWorkflowActionParameters": map[string]any{"WFDuration": quantity},
				},
			})
			assertP12CFDualVerified(t, tc.name, doc,
				map[int]string{0: "EXACT_NATIVE_FALLBACK"}, nil, nil, []string{"startTimer(qty("})
		})
	}
}

func TestNaturalQuantityEditIsolation(t *testing.T) {
	var source = "#include 'actions/calendar'\ncomment(\"untouched before\")\nstartTimer(qty(2, \"sec\"))\ncomment(\"untouched after\")\n"
	var raw = compileHybridDialectStrict(t, "edit_isolation", source, true)
	var doc = naturalQuantityDocument(t, "edit_isolation", raw)
	_, legacySource, v2Source := assertNaturalQuantityImport(t, "edit_isolation", doc, "is.workflow.actions.timer.start")
	var index = naturalQuantityConsumerIndex(t, doc, "is.workflow.actions.timer.start")
	var expected = clonePlistMapDeep(doc.RawRoot)
	var actions = expected["WFWorkflowActions"].([]any)
	var parameters = actions[index].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	var value = parameters["WFDuration"].(map[string]any)["Value"].(map[string]any)
	value["Magnitude"] = "7"
	value["Unit"] = "min"
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			var imported = v2Source
			if legacy {
				imported = legacySource
			}
			var old = "qty(2, \"sec\")"
			if strings.Count(imported, old) != 1 {
				t.Fatalf("expected exactly one editable quantity:\n%s", imported)
			}
			var edited = strings.Replace(imported, old, "qty(7, \"min\")", 1)
			var out = compileHybridDialectStrict(t, "quantity_edit", edited, legacy)
			if !plistValuesStrictlyEqual(expected, out) {
				t.Fatalf("quantity edit changed unrelated wire data at %s", firstSanitizedPlistDiffPath(expected, out, "root"))
			}
		})
	}
}
