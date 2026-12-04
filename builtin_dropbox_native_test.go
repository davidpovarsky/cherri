package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// These tests exercise Cherri and retained metadata. They do not contact
// Dropbox, show a picker, mutate a file, or execute any Apple action.
type appleDropboxFixture struct {
	Source struct {
		NativeJSONSHA256, ToolkitRegistrySHA256, ParameterEncodingsSHA256   string
		RuntimeExecuted, NewNativeActionSerializationObserved, MetadataOnly bool
	}
	Actions map[string]struct {
		NativeDefinition struct {
			ActionClass, FillingProvider string
			Parameters                   []struct {
				Key, Class   string
				DefaultValue any
				Items        []string
			}
			Output struct {
				Multiple bool
				Types    []string
			}
		}
		Toolkit []struct {
			Identifier, Classification, Provider string
			Hidden, Synthesized                  bool
			AppIntentIdentifier                  *string
			OutputTypes                          []string
		}
		ParameterEncodings []struct {
			Key, Class, SingleStateClass string
			Default                      any
			VariableTypes                []string
		}
	}
	OriginalShortcutObservation struct {
		SourceSHA256, ReceiptSHA256, Identifier                   string
		ManifestIndex, ActionIndex                                int
		ParameterKeys                                             []string
		ParameterShapes                                           map[string]map[string]string
		WhitelistedBooleanFlags                                   map[string]bool
		DescriptorPresent, PrivateValuesRetained, RuntimeExecuted bool
	}
}

func appleDropboxMetadata(t *testing.T) appleDropboxFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-builtin-dropbox-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleDropboxFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source.NativeJSONSHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" ||
		fixture.Source.ToolkitRegistrySHA256 != "79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f" ||
		fixture.Source.ParameterEncodingsSHA256 != "9b153807299ae503ed2f9f665ab17ffbe650a4f6defec9f81eb0deac5a9e7969" ||
		fixture.Source.RuntimeExecuted || fixture.Source.NewNativeActionSerializationObserved || !fixture.Source.MetadataOnly {
		t.Fatal("original metadata changed or was promoted to action execution")
	}
	o := fixture.OriginalShortcutObservation
	if o.SourceSHA256 != "3897b4331e8aad1d0c0a9ff771393fa7ad6727bd1516ded86b2e7e67737fc5c9" ||
		o.ReceiptSHA256 != "344a46308f7a4a3f81d820e35481aaf32359081c1747f8c0293ebc402534a38d" ||
		o.ManifestIndex != 21 || o.ActionIndex != 36 || o.Identifier != "is.workflow.actions.dropbox.open" ||
		o.DescriptorPresent || o.PrivateValuesRetained || o.RuntimeExecuted ||
		!slices.Equal(o.ParameterKeys, []string{"UUID", "WFFileErrorIfNotFound", "WFShowFilePicker"}) ||
		!reflect.DeepEqual(o.WhitelistedBooleanFlags, map[string]bool{"WFShowFilePicker": true, "WFFileErrorIfNotFound": false}) ||
		!reflect.DeepEqual(o.ParameterShapes, map[string]map[string]string{
			"UUID": {"type": "string"}, "WFShowFilePicker": {"type": "boolean"}, "WFFileErrorIfNotFound": {"type": "boolean"},
		}) {
		t.Fatal("original sanitized action observation changed")
	}
	return fixture
}

func TestAppleBuiltinDropboxCatalog(t *testing.T) {
	fixture := appleDropboxMetadata(t)
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, identifier, class string
		names, keys, types      []string
	}{
		{"getDropboxFile", "is.workflow.actions.dropbox.open", "WFGetDropboxFileAction",
			[]string{"showDocumentPicker", "selectMultiple", "path", "initialPath", "errorIfNotFound"},
			[]string{"WFShowFilePicker", "SelectMultiple", "WFGetFilePath", "WFGetFileInitialDirectoryPath", "WFFileErrorIfNotFound"},
			[]string{"bool", "bool", "text", "text", "bool"}},
		{"appendToDropboxFile", "is.workflow.actions.dropbox.appendfile", "WFAppendDropboxFileAction",
			[]string{"path", "text", "mode", "newLine"},
			[]string{"WFFilePath", "WFInput", "WFAppendFileWriteMode", "WFAppendOnNewLine"},
			[]string{"text", "text", "text", "bool"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := catalog[tc.name]
			native, known := fixture.Actions[tc.identifier]
			if !ok || !known || got.ShortcutIdentifier != tc.identifier || native.NativeDefinition.ActionClass != tc.class ||
				native.NativeDefinition.FillingProvider != "WFBundledActionProvider" || len(got.Parameters) != len(tc.keys) ||
				len(native.NativeDefinition.Parameters) != len(tc.keys) || len(native.ParameterEncodings) != len(tc.keys) {
				t.Fatal("canonical/native action identity or parameter cardinality changed")
			}
			if !got.Builtin || got.OutputType != "variable" || got.AppIntent != nil || got.MacOnly || got.NonMacOnly ||
				got.MinVersion != 0 || got.MaxVersion != 0 || len(got.PlatformVersions) != 0 || len(got.StaticParameters) != 0 {
				t.Fatal("unobserved descriptor, availability, output type or synthetic parameters")
			}
			if len(native.Toolkit) != 1 || native.Toolkit[0].Identifier != tc.identifier ||
				native.Toolkit[0].Classification != "builtin_visible" || native.Toolkit[0].Provider != "WFBundledActionProvider" ||
				native.Toolkit[0].Hidden || native.Toolkit[0].Synthesized || native.Toolkit[0].AppIntentIdentifier != nil ||
				!slices.Equal(native.Toolkit[0].OutputTypes, []string{"file"}) ||
				!slices.Equal(native.NativeDefinition.Output.Types, []string{"public.data"}) ||
				native.NativeDefinition.Output.Multiple != (tc.name == "getDropboxFile") {
				t.Fatal("independent public registration or native file result changed")
			}
			typed, ok := schema.DefaultRegistry().LookupAction(tc.name)
			if !ok || typed.AppleIdentifier != tc.identifier || typed.AppIntent != nil || len(typed.Parameters) != len(tc.keys) ||
				typed.RawOutputType != "variable" {
				t.Fatal("derived typed consumer did not receive canonical identity/output metadata")
			}
			for i, key := range tc.keys {
				param := got.Parameters[i]
				optional := tc.name == "getDropboxFile" || i >= 2
				if param.Name != tc.names[i] || param.Key != key || param.Type != tc.types[i] ||
					param.Optional != optional || param.Default != nil || param.Literal || param.Reference {
					t.Fatalf("canonical parameter %s changed its wire/type/omission contract: %+v", key, param)
				}
				var expectedEnum []string
				foundDefinition, foundState := false, false
				for _, n := range native.NativeDefinition.Parameters {
					if n.Key != key {
						continue
					}
					foundDefinition = true
					expectedEnum = n.Items
					class := "WFTextInputParameter"
					if tc.types[i] == "bool" {
						class = "WFSwitchParameter"
					}
					if key == "WFAppendFileWriteMode" {
						class = "WFEnumerationParameter"
					}
					if n.Class != class {
						t.Fatalf("native parameter class for %s changed", key)
					}
				}
				for _, state := range native.ParameterEncodings {
					if state.Key != key {
						continue
					}
					foundState = true
					wantState := "WFVariableStringParameterState"
					if tc.types[i] == "bool" {
						wantState = "WFBooleanSubstitutableState"
					}
					if key == "WFAppendFileWriteMode" {
						wantState = "WFStringSubstitutableState"
					}
					if state.SingleStateClass != wantState || !slices.Contains(state.VariableTypes, "ExtensionInput") {
						t.Fatalf("native parameter-state contract for %s changed", key)
					}
				}
				if !foundDefinition || !foundState || !slices.Equal(param.EnumValues, expectedEnum) {
					t.Fatalf("native parameter %s or its ordered enum is missing", key)
				}
				wantEnum := ""
				if key == "WFAppendFileWriteMode" {
					wantEnum = "dropboxFileWriteMode"
				}
				sp := typed.Parameters[i]
				if param.Enum != wantEnum || sp.Label != tc.names[i] || sp.WireKey != key || sp.RawType != tc.types[i] ||
					sp.Optional != optional || sp.DefaultValue != nil || sp.EnumName != wantEnum ||
					!slices.Equal(sp.EnumValues, expectedEnum) || sp.Reference || sp.Literal {
					t.Fatalf("typed schema lost native parameter %s", key)
				}
			}
		})
	}
	// Preserve the two existing save callables and their distinct picker flags.
	for name, picker := range map[string]bool{"saveToDropbox": false, "saveToDropboxPrompt": true} {
		got, ok := catalog[name]
		if !ok || got.ShortcutIdentifier != "is.workflow.actions.dropbox.savefile" || got.StaticParameters["WFAskWhereToSave"] != picker {
			t.Fatalf("existing Dropbox save callable %s changed", name)
		}
	}
}

func appleDropboxCases() []appleBuiltinCompileCase {
	get := "is.workflow.actions.dropbox.open"
	appendID := "is.workflow.actions.dropbox.appendfile"
	return []appleBuiltinCompileCase{
		{name: "get_omitted", callable: "getDropboxFile", identifier: get,
			legacy: "getDropboxFile()", v2: "getDropboxFile()"},
		{name: "get_original_boolean_pair", callable: "getDropboxFile", identifier: get,
			legacy: "getDropboxFile(true, nil, nil, nil, false)", v2: "getDropboxFile(true, errorIfNotFound: false)",
			explicit: map[string]any{"WFShowFilePicker": true, "WFFileErrorIfNotFound": false}},
		{name: "get_multiple_initial_path", callable: "getDropboxFile", identifier: get,
			legacy: "getDropboxFile(true, true, nil, \"/Synthetic\")", v2: "getDropboxFile(true, selectMultiple: true, initialPath: \"/Synthetic\")",
			explicit: map[string]any{"WFShowFilePicker": true, "SelectMultiple": true, "WFGetFileInitialDirectoryPath": "/Synthetic"}},
		{name: "get_direct_path", callable: "getDropboxFile", identifier: get,
			legacy: "getDropboxFile(false, nil, \"/Public/coverage.txt\", nil, true)", v2: "getDropboxFile(false, path: \"/Public/coverage.txt\", errorIfNotFound: true)",
			explicit: map[string]any{"WFShowFilePicker": false, "WFGetFilePath": "/Public/coverage.txt", "WFFileErrorIfNotFound": true}},
		{name: "get_dynamic_path", callable: "getDropboxFile", identifier: get,
			legacy: "getDropboxFile(false, nil, ShortcutInput)", v2: "getDropboxFile(false, path: ShortcutInput)",
			explicit: map[string]any{"WFShowFilePicker": false}, inputKey: "WFGetFilePath", inputKind: "text"},
		{name: "append_omitted_options", callable: "appendToDropboxFile", identifier: appendID,
			legacy: "appendToDropboxFile(\"/Public/coverage.txt\", \"Line one\\nLine two\")", v2: "appendToDropboxFile(\"/Public/coverage.txt\", \"Line one\\nLine two\")",
			explicit: map[string]any{"WFFilePath": "/Public/coverage.txt", "WFInput": "Line one\nLine two"}},
		{name: "append_prepend_false", callable: "appendToDropboxFile", identifier: appendID,
			legacy: "appendToDropboxFile(\"/Public/coverage.txt\", \"Synthetic text\", \"Prepend\", false)", v2: "appendToDropboxFile(\"/Public/coverage.txt\", \"Synthetic text\", mode: \"Prepend\", newLine: false)",
			explicit: map[string]any{"WFFilePath": "/Public/coverage.txt", "WFInput": "Synthetic text", "WFAppendFileWriteMode": "Prepend", "WFAppendOnNewLine": false}},
		{name: "append_append_true", callable: "appendToDropboxFile", identifier: appendID,
			legacy: "appendToDropboxFile(\"/Public/coverage.txt\", \"Synthetic text\", \"Append\", true)", v2: "appendToDropboxFile(\"/Public/coverage.txt\", \"Synthetic text\", mode: \"Append\", newLine: true)",
			explicit: map[string]any{"WFFilePath": "/Public/coverage.txt", "WFInput": "Synthetic text", "WFAppendFileWriteMode": "Append", "WFAppendOnNewLine": true}},
		{name: "append_optional_hole", callable: "appendToDropboxFile", identifier: appendID,
			legacy: "appendToDropboxFile(\"/Public/coverage.txt\", \"Synthetic text\", nil, false)", v2: "appendToDropboxFile(\"/Public/coverage.txt\", \"Synthetic text\", mode: nil, newLine: false)",
			explicit: map[string]any{"WFFilePath": "/Public/coverage.txt", "WFInput": "Synthetic text", "WFAppendOnNewLine": false}},
		{name: "append_dynamic_text", callable: "appendToDropboxFile", identifier: appendID,
			legacy: "appendToDropboxFile(\"/Public/coverage.txt\", ShortcutInput)", v2: "appendToDropboxFile(\"/Public/coverage.txt\", ShortcutInput)",
			explicit: map[string]any{"WFFilePath": "/Public/coverage.txt"}, inputKey: "WFInput", inputKind: "text"},
	}
}

func TestAppleBuiltinDropboxCompileAndRoundTrip(t *testing.T) {
	for _, tc := range appleDropboxCases() {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2
				if legacy {
					source = tc.legacy
				}
				root, err := compileHybridSource(source+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err := appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				action := root["WFWorkflowActions"].([]any)[0].(map[string]any)
				_, paramsPresent := action["WFWorkflowActionParameters"]
				absentShape := tc.name == "get_omitted" && !legacy
				if absentShape && paramsPresent {
					t.Fatal("V2 omitted action gained a parameter dictionary")
				}
				for _, o := range p15NativeImportRoundTrip(t, "builtin-dropbox-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if err := appleBuiltinGraphError(o.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
					if o.fidelity != "hybrid" {
						continue
					}
					if o.plan == nil || len(o.plan.Decisions) == 0 {
						t.Fatal("missing import decision")
					}
					d := o.plan.Decisions[0]
					if d.ActionIndex != 0 || d.AppleIdentifier != tc.identifier {
						t.Fatal("import decision identity changed")
					}
					if absentShape {
						a := o.compiled["WFWorkflowActions"].([]any)[0].(map[string]any)
						if _, present := a["WFWorkflowActionParameters"]; present || d.Classification != "EXACT_NATIVE_FALLBACK" {
							t.Fatal("original absent-parameter shape must remain exact native fallback")
						}
					} else if d.Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, tc.callable+"(") {
						t.Fatalf("supported Dropbox shape lost named import: %+v\n%s", d, o.source)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinDropboxOptionalNilAndOutputBindings(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("all_optional_nil/legacy_%t", legacy), func(t *testing.T) {
			source := "getDropboxFile(nil, nil, nil, nil, nil)\n"
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			if err := appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "is.workflow.actions.dropbox.open"}, legacy); err != nil {
				t.Fatal(err)
			}
		})
		for _, tc := range []struct{ name, source, identifier string }{
			{"get", "getDropboxFile()", "dropbox.open"},
			{"append", "appendToDropboxFile(\"/Public/coverage.txt\", \"Synthetic text\", nil, nil)", "dropbox.appendfile"},
		} {
			t.Run(fmt.Sprintf("%s_output/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := "let result = " + tc.source + "\ngetVariable(result)\n"
				if legacy {
					source = "const result = " + tc.source + "\ngetVariable(result)\n"
				}
				out, err := compileBuildProfileFixture(t, source, legacy, BuildProfileRelease)
				if err != nil {
					t.Fatal(err)
				}
				checkDebugFallthroughSequence(t, out, legacy, tc.identifier, "getvariable")
				producer := out[0].WFWorkflowActionParameters["UUID"]
				if producer == nil || producer == "" {
					t.Fatal("original compiler did not generate output identity")
				}
				token := debugParamMap(out[1].WFWorkflowActionParameters["WFVariable"])
				ref := debugParamMap(token["Value"])
				if token["WFSerializationType"] != "WFTextTokenAttachment" || ref["Type"] != "ActionOutput" || ref["OutputUUID"] != producer {
					t.Fatal("native file output was disconnected from its consumer")
				}
				if _, exists := out[0].WFWorkflowActionParameters["WFAppendFileWriteMode"]; exists {
					t.Fatal("nil mode was emitted")
				}
				if _, exists := out[0].WFWorkflowActionParameters["WFAppendOnNewLine"]; exists {
					t.Fatal("nil newLine was emitted")
				}
			})
		}
	}
}

func TestAppleBuiltinDropboxRejectsInvalidArguments(t *testing.T) {
	cases := []struct{ name, bad, control, diagnostic string }{
		{"picker_string", "getDropboxFile(\"true\")", "getDropboxFile(true)", ""},
		{"multiple_string", "getDropboxFile(true, \"false\")", "getDropboxFile(true, false)", ""},
		{"path_list", "getDropboxFile(false, nil, [\"file.txt\"])", "getDropboxFile(false, nil, \"file.txt\")", ""},
		{"initial_path_list", "getDropboxFile(true, nil, nil, [\"folder\"])", "getDropboxFile(true, nil, nil, \"folder\")", ""},
		{"error_string", "getDropboxFile(false, nil, \"file.txt\", nil, \"false\")", "getDropboxFile(false, nil, \"file.txt\", nil, false)", ""},
		{"picker_extra", "getDropboxFile(true, nil, nil, nil, nil, false)", "getDropboxFile(true, nil, nil, nil, nil)", ""},
		{"append_missing", "appendToDropboxFile(\"file.txt\")", "appendToDropboxFile(\"file.txt\", \"text\")", ""},
		{"append_nil_path", "appendToDropboxFile(nil, \"text\")", "appendToDropboxFile(\"file.txt\", \"text\")", "argument 'path' is required and cannot be nil"},
		{"append_nil_text", "appendToDropboxFile(\"file.txt\", nil)", "appendToDropboxFile(\"file.txt\", \"text\")", "argument 'text' is required and cannot be nil"},
		{"append_path_list", "appendToDropboxFile([\"file.txt\"], \"text\")", "appendToDropboxFile(\"file.txt\", \"text\")", ""},
		{"append_text_list", "appendToDropboxFile(\"file.txt\", [\"text\"])", "appendToDropboxFile(\"file.txt\", \"text\")", ""},
		{"append_mode_unknown", "appendToDropboxFile(\"file.txt\", \"text\", \"Replace\")", "appendToDropboxFile(\"file.txt\", \"text\", \"Append\")", ""},
		{"append_mode_bool", "appendToDropboxFile(\"file.txt\", \"text\", true)", "appendToDropboxFile(\"file.txt\", \"text\", \"Append\")", ""},
		{"append_newline_string", "appendToDropboxFile(\"file.txt\", \"text\", nil, \"true\")", "appendToDropboxFile(\"file.txt\", \"text\", nil, true)", ""},
		{"append_extra", "appendToDropboxFile(\"file.txt\", \"text\", nil, nil, true)", "appendToDropboxFile(\"file.txt\", \"text\", nil, nil)", ""},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				control := compileForMobileMode(tc.control+"\n", "Dropbox causal positive", mode, false)
				if !control.OK || control.PlistBase64 == "" {
					t.Fatalf("positive control failed: %s", control.Error)
				}
				bad := compileForMobileMode(tc.bad+"\n", "Dropbox rejection", mode, false)
				if bad.OK || bad.Mode != mode || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" ||
					(tc.diagnostic != "" && !strings.Contains(bad.Error, tc.diagnostic)) {
					t.Fatalf("causal invalid input escaped the original embedded boundary: ok=%v mode=%q err=%q plistBytes=%d signedBytes=%d", bad.OK, bad.Mode, bad.Error, len(bad.PlistBase64), len(bad.SignedBase64))
				}
			})
		}
	}
}

func TestAppleBuiltinDropboxUnknownNativeFieldsStayLossless(t *testing.T) {
	for _, tc := range []struct {
		name, source, identifier, key string
		value                         any
	}{
		{"unknown_mode", "appendToDropboxFile(\"file.txt\", \"text\", \"Append\")", "is.workflow.actions.dropbox.appendfile", "WFAppendFileWriteMode", "UnverifiedDropboxMode"},
		{"unknown_open_field", "getDropboxFile(true)", "is.workflow.actions.dropbox.open", "UnverifiedDropboxField", map[string]any{"synthetic": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(tc.source+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			action := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			params := action["WFWorkflowActionParameters"].(map[string]any)
			params[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "builtin-dropbox-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity != "hybrid" {
					continue
				}
				if o.plan == nil || len(o.plan.Decisions) != 1 {
					t.Fatal("unknown native variant lost its decision")
				}
				d := o.plan.Decisions[0]
				if d.ActionIndex != 0 || d.AppleIdentifier != tc.identifier || d.Classification != "EXACT_NATIVE_FALLBACK" {
					t.Fatalf("unsupported native variant was reinterpreted: %+v", d)
				}
			}
		})
	}
}
