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

// The installed gallery supplies an original six-action workflow. Additional
// authoring cases below are synthetic compiler controls, not Notes execution.
const appleNotesFilterIdentifier = "is.workflow.actions.filter.notes"

type appleNotesFilterFixture struct {
	SchemaVersion int
	Source        struct {
		MacOS, Build, GalleryWorkflowSHA256, GalleryExportSHA256 string
		NativeReadReceiptSHA256, ToolkitRegistrySHA256           string
		GalleryWorkflowBytes, SourceActionIndex                  int
		NativeExecution, Signed, FullSixActionWorkflowCompared   bool
	}
	PreviousCatalog struct {
		Count                int
		SHA256, SourceCommit string
	}
	NativeAction json.RawMessage
	Toolkit      map[string]any
}

func appleNotesFilterMetadata(t *testing.T) appleNotesFilterFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-notes-filter-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleNotesFilterFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SchemaVersion != 1 || fixture.Source.MacOS != "27.0" || fixture.Source.Build != "26A428" ||
		fixture.Source.GalleryWorkflowSHA256 != "ed525039f105c89a7a9e2705a9d51d18edb74ac766c5d376bf40357f77f0ad76" ||
		fixture.Source.GalleryWorkflowBytes != 3216 || fixture.Source.SourceActionIndex != 1 ||
		fixture.Source.GalleryExportSHA256 != "8b2215656a512d87da2f10b9f8303c9ea9e862f2234d036bf5034b07815c1098" ||
		fixture.Source.NativeReadReceiptSHA256 != "6e1200e148c05cc1fbf5fa16bdfb66547a4c891fa31a7b2fc88c12bf676ce214" ||
		fixture.Source.ToolkitRegistrySHA256 != "79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f" ||
		!fixture.Source.FullSixActionWorkflowCompared || fixture.Source.NativeExecution || fixture.Source.Signed {
		t.Fatal("original Notes source provenance or its non-runtime boundary changed")
	}
	if fixture.PreviousCatalog.Count != 543 ||
		fixture.PreviousCatalog.SHA256 != "46888352cae8fbb4bad55ef4e47d00c03d403ce6f10c1f8923a4dcb781ebb129" ||
		fixture.PreviousCatalog.SourceCommit != "add4dc78a3e36ac70187e8e857dcb1ad8837f834" {
		t.Fatal("the qualified prior catalog binding changed")
	}
	return fixture
}

func appleNotesFilterOriginal(t *testing.T) (map[string]any, map[string]any) {
	t.Helper()
	var fixture = appleNotesFilterMetadata(t)
	raw, err := os.ReadFile(filepath.Join("docs", "apple-runtime", "macos-27", "gallery-workflows.json"))
	if err != nil {
		t.Fatal(err)
	}
	if p15CatalogDigest(raw) != fixture.Source.GalleryExportSHA256 {
		t.Fatal("the original public gallery bytes changed")
	}
	var gallery map[string]json.RawMessage
	if err := json.Unmarshal(raw, &gallery); err != nil {
		t.Fatal(err)
	}
	doc, err := DecodeNativeShortcutDocument(gallery["ActionItems.wflow"])
	if err != nil {
		t.Fatal(err)
	}
	// Use the original numeric-preserving decoder for the fixture as well.
	target, err := decodeShortcutRawMap(fixture.NativeAction)
	if err != nil {
		t.Fatal(err)
	}
	rows, ok := doc.RawRoot["WFWorkflowActions"].([]any)
	var identifiers = []string{
		"is.workflow.actions.ask", appleNotesFilterIdentifier, "is.workflow.actions.askllm",
		"is.workflow.actions.repeat.each", "is.workflow.actions.addnewreminder", "is.workflow.actions.repeat.each",
	}
	if !ok || len(rows) != len(identifiers) {
		t.Fatal("the complete original six-action workflow is missing")
	}
	for i, identifier := range identifiers {
		if debugParamMap(rows[i])["WFWorkflowActionIdentifier"] != identifier {
			t.Fatalf("original action order changed at %d", i)
		}
	}
	if !plistValuesStrictlyEqual(rows[fixture.Source.SourceActionIndex], target) {
		t.Fatal("the fixture is not the exact original Notes action")
	}
	return doc.RawRoot, p15Param(target)
}

func appleNotesFilterDescriptor(t *testing.T) map[string]any {
	t.Helper()
	var fixture = appleNotesFilterMetadata(t)
	action, err := decodeShortcutRawMap(fixture.NativeAction)
	if err != nil {
		t.Fatal(err)
	}
	descriptor, ok := p15Param(action)["AppIntentDescriptor"].(map[string]any)
	if !ok || len(descriptor) != 5 || descriptor["Name"] != "Notes" ||
		descriptor["BundleIdentifier"] != "com.apple.mobilenotes" ||
		descriptor["AppIntentIdentifier"] != "NoteEntity" ||
		descriptor["TeamIdentifier"] != "0000000000" || descriptor["ActionRequiresAppInstallation"] != true {
		t.Fatal("original Notes descriptor changed")
	}
	return descriptor
}

func TestAppleNotesFilterCatalog(t *testing.T) {
	var fixture = appleNotesFilterMetadata(t)
	raw, err := os.ReadFile(filepath.Join("docs", "apple-runtime", "macos-27", "toolkit-registry.json"))
	if err != nil {
		t.Fatal(err)
	}
	if p15CatalogDigest(raw) != fixture.Source.ToolkitRegistrySHA256 {
		t.Fatal("original ToolKit source bytes changed")
	}
	var toolkit struct{ Tools []map[string]any }
	if err := json.Unmarshal(raw, &toolkit); err != nil {
		t.Fatal(err)
	}
	var matched = 0
	for _, tool := range toolkit.Tools {
		if tool["identifier"] == appleNotesFilterIdentifier {
			matched++
			if !reflect.DeepEqual(tool, fixture.Toolkit) {
				t.Fatal("complete original ToolKit projection changed")
			}
		}
	}
	if matched != 1 || fixture.Toolkit["provider"] != "WFLinkActionProvider" ||
		fixture.Toolkit["classification"] != "apple_link_runnable" ||
		fixture.Toolkit["hidden"] != false || fixture.Toolkit["synthesized"] != false ||
		!reflect.DeepEqual(fixture.Toolkit["outputTypes"], []any{"com.apple.Notes.NoteEntity"}) {
		t.Fatal("original public registration or opaque entity output changed")
	}
	var registeredApp = debugParamMap(fixture.Toolkit["app"])
	if registeredApp["bundleIdentifier"] != "com.apple.Notes" || registeredApp["isApple"] != true {
		t.Fatal("registered app identity was confused with the emitted mobile descriptor")
	}
	entries, _ := p15CurrentCatalog(t)
	byName, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := byName["filterNotesNative"]
	if !ok || got.ShortcutIdentifier != appleNotesFilterIdentifier || got.OutputType != string(Variable) ||
		got.MacOnly || got.NonMacOnly || got.MinVersion != 0 || got.MaxVersion != 0 || len(got.PlatformVersions) != 0 ||
		!slices.Equal(got.EmittedKeys, []string{"UUID"}) || len(got.StaticParameters) != 0 {
		t.Fatal("canonical identity, opaque output, omission or observed availability boundary changed")
	}
	var aliases = 0
	for _, entry := range entries {
		if entry.ShortcutIdentifier == appleNotesFilterIdentifier {
			aliases++
		}
	}
	if aliases != 2 {
		t.Fatal("expected distinct upstream library and native predicate callables")
	}
	library, present := byName["filterNotes"]
	if !present || library.AppIntent != nil || library.OutputType != string(Arr) || len(library.Parameters) != 3 {
		t.Fatal("upstream library identity was replaced by the native extension")
	}
	var descriptor = appleNotesFilterDescriptor(t)
	if got.AppIntent == nil || got.AppIntent.Name != descriptor["Name"] ||
		got.AppIntent.BundleIdentifier != descriptor["BundleIdentifier"] ||
		got.AppIntent.AppIntentIdentifier != descriptor["AppIntentIdentifier"] ||
		got.AppIntent.TeamIdentifier != descriptor["TeamIdentifier"] ||
		got.AppIntent.RequiresAppInstallation == nil || !*got.AppIntent.RequiresAppInstallation {
		t.Fatal("the authoritative catalog changed the original descriptor")
	}
	var names = []string{"filter", "sortBy", "sortOrder", "limitEnabled", "limitNumber", "compoundType", "source"}
	var keys = []string{"WFContentItemFilter", "WFContentItemSortProperty", "WFContentItemSortOrder", "WFContentItemLimitEnabled", "WFContentItemLimitNumber", "WFCompoundType", "WFContentItemInputParameter"}
	var types = []string{string(Variable), string(String), string(String), string(Bool), string(Float), string(String), string(String)}
	var enumNames = []string{"", "appleNotesFilterSortProperty", "", "", "", "appleNotesFilterCompoundType", "appleNotesFilterSource"}
	var enumValues = [][]string{nil, {"Creation Date", "Folder", "Last Modified Date", "Name", "Random"}, nil, nil, nil, {"0", "1"}, {"Library"}}
	nativeParameters, ok := fixture.Toolkit["parameters"].([]any)
	typed, found := schema.DefaultRegistry().LookupAction("filterNotesNative")
	if !ok || len(nativeParameters) != 7 || len(got.Parameters) != 7 ||
		!found || typed.AppleIdentifier != got.ShortcutIdentifier || len(typed.Parameters) != 7 || typed.AppIntent == nil {
		t.Fatal("seven native parameters did not reach the existing typed registry")
	}
	for i, parameter := range got.Parameters {
		var native = debugParamMap(nativeParameters[i])
		var nativeType = debugParamMap(native["type"])
		if native["key"] != keys[i] || native["order"] != float64(i) ||
			parameter.Name != names[i] || parameter.Key != keys[i] || parameter.Type != types[i] ||
			!parameter.Optional || parameter.Default != nil || parameter.Infinite || parameter.Literal || parameter.Reference ||
			parameter.Enum != enumNames[i] || !slices.Equal(parameter.EnumValues, enumValues[i]) {
			t.Fatalf("native parameter %d changed or acquired an invented default: %+v", i, parameter)
		}
		if i == 4 && (native["kind"] != "number" || nativeType["primitive"] != "double") {
			t.Fatal("the native numeric metadata must remain Double")
		}
		if i == 5 {
			if !reflect.DeepEqual(nativeType["cases"], []any{
				map[string]any{"id": "0", "title": "Any"}, map[string]any{"id": "1", "title": "All"},
			}) {
				t.Fatal("Notes compound identifiers were inverted")
			}
		}
		var projected = typed.Parameters[i]
		if projected.Label != parameter.Name || projected.WireKey != parameter.Key || projected.RawType != parameter.Type ||
			!projected.Optional || projected.DefaultValue != nil || projected.Literal || projected.Reference ||
			projected.EnumName != parameter.Enum || !slices.Equal(projected.EnumValues, parameter.EnumValues) {
			t.Fatalf("typed registry parameter %d diverged from canonical metadata", i)
		}
	}
}

func appleNotesFilterParameters(t *testing.T, root map[string]any) map[string]any {
	t.Helper()
	rows, ok := root["WFWorkflowActions"].([]any)
	if !ok {
		t.Fatal("workflow has no original native action list")
	}
	var params map[string]any
	for _, row := range rows {
		var action = debugParamMap(row)
		if action["WFWorkflowActionIdentifier"] == appleNotesFilterIdentifier {
			if params != nil {
				t.Fatal("duplicate Notes action")
			}
			params = p15Param(action)
		}
	}
	if params == nil {
		t.Fatal("missing Notes action")
	}
	uuid, ok := params["UUID"].(string)
	if !ok || uuid == "" {
		t.Fatal("the original action-instance UUID mechanism was lost")
	}
	if !plistValuesStrictlyEqual(params["AppIntentDescriptor"], appleNotesFilterDescriptor(t)) {
		t.Fatal("the compiled action changed the observed native descriptor")
	}
	return params
}

func appleNotesFilterExpectedTable(operator int64, value string) map[string]any {
	return map[string]any{
		"WFSerializationType": "WFContentPredicateTableTemplate",
		"Value": map[string]any{
			"WFActionParameterFilterPrefix": int64(1), "WFContentPredicateBoundedDate": false,
			"WFActionParameterFilterTemplates": []any{map[string]any{
				"Property": "Name", "Operator": operator, "Values": map[string]any{"String": value}, "Removable": true,
			}},
		},
	}
}

func appleNotesFilterCheckParameters(t *testing.T, root map[string]any, expected map[string]any) {
	t.Helper()
	var params = appleNotesFilterParameters(t, root)
	var want = p15LiteralClone(t, expected).(map[string]any)
	want["UUID"] = params["UUID"]
	want["AppIntentDescriptor"] = appleNotesFilterDescriptor(t)
	if !plistValuesStrictlyEqual(params, want) {
		t.Fatalf("Notes parameter presence, value or plist kind changed at %s\nactual: %#v\nexpected: %#v", firstPlistDiffPath(want, params, ""), params, want)
	}
}

func appleNotesFilterRequireFallback(t *testing.T, observed p15NativeImportObservation) {
	t.Helper()
	if observed.fidelity != "hybrid" {
		return
	}
	if observed.plan == nil {
		t.Fatal("missing original hybrid import plan")
	}
	var found = 0
	for _, decision := range observed.plan.Decisions {
		if decision.AppleIdentifier == appleNotesFilterIdentifier {
			found++
			if decision.Classification != "EXACT_NATIVE_FALLBACK" {
				t.Fatalf("unrepresented predicate metadata was guessed as named authoring: %+v", decision)
			}
		}
	}
	if found != 1 {
		t.Fatalf("expected one preserved Notes import decision, got %d", found)
	}
}

func TestAppleNotesFilterAuthoringAndRoundTrip(t *testing.T) {
	var serialized = strings.Replace(p15SerializedFilter, `"WFCompoundType":"1",`, "", 1)
	var cases = []struct {
		name, legacy, v2 string
		expected         map[string]any
		serialized       bool
		roundTrip        bool
	}{
		{name: "omitted", legacy: "filterNotesNative()", v2: "filterNotesNative()", expected: map[string]any{}},
		{name: "all_nil", legacy: "filterNotesNative(nil,nil,nil,nil,nil,nil,nil)", v2: "filterNotesNative(nil,nil,nil,nil,nil,nil,nil)", expected: map[string]any{}},
		{name: "empty_dictionary", legacy: "filterNotesNative({})", v2: "filterNotesNative({})", expected: map[string]any{"WFContentItemFilter": map[string]any{"WFSerializationType": "WFContentPredicateTableTemplate", "Value": map[string]any{"WFActionParameterFilterPrefix": int64(1), "WFContentPredicateBoundedDate": false, "WFActionParameterFilterTemplates": []any{}}}}},
		{name: "empty_list", legacy: "filterNotesNative([])", v2: "filterNotesNative([])", expected: map[string]any{"WFContentItemFilter": map[string]any{"WFSerializationType": "WFContentPredicateTableTemplate", "Value": map[string]any{"WFActionParameterFilterPrefix": int64(1), "WFContentPredicateBoundedDate": false, "WFActionParameterFilterTemplates": []any{}}}}},
		{name: "flat_dictionary", legacy: `filterNotesNative({"Name":"{literal}"})`, v2: `filterNotesNative({"Name":"{literal}"})`, expected: map[string]any{"WFContentItemFilter": appleNotesFilterExpectedTable(4, "{literal}")}, roundTrip: true},
		{name: "flat_list", legacy: `filterNotesNative([{"property":"Name","operator":"contains","value":"plain"}])`, v2: `filterNotesNative([{"property":"Name","operator":"contains","value":"plain"}])`, expected: map[string]any{"WFContentItemFilter": appleNotesFilterExpectedTable(99, "plain")}},
		{name: "false_integer_limit", legacy: "filterNotesNative(nil,nil,nil,false,0)", v2: "filterNotesNative(limitEnabled: false,limitNumber: 0)", expected: map[string]any{"WFContentItemLimitEnabled": false, "WFContentItemLimitNumber": int64(0)}, roundTrip: true},
		{name: "true_real_limit", legacy: "filterNotesNative(nil,nil,nil,true,1.5)", v2: "filterNotesNative(limitEnabled: true,limitNumber: 1.5)", expected: map[string]any{"WFContentItemLimitEnabled": true, "WFContentItemLimitNumber": float64(1.5)}},
		{name: "number_without_enabled", legacy: "filterNotesNative(nil,nil,nil,nil,2)", v2: "filterNotesNative(limitNumber: 2)", expected: map[string]any{"WFContentItemLimitNumber": int64(2)}},
		{name: "real_zero_without_enabled", legacy: "filterNotesNative(nil,nil,nil,nil,0.0)", v2: "filterNotesNative(limitNumber: 0.0)", expected: map[string]any{"WFContentItemLimitNumber": float64(0)}},
		{name: "sort_order_source", legacy: `filterNotesNative(nil,"Name","Ascending",nil,nil,nil,"Library")`, v2: `filterNotesNative(sortBy: "Name",sortOrder: "Ascending",source: "Library")`, expected: map[string]any{"WFContentItemSortProperty": "Name", "WFContentItemSortOrder": "Ascending", "WFContentItemInputParameter": "Library"}},
		{name: "any", legacy: `filterNotesNative({"Name":"plain"},nil,nil,nil,nil,"0")`, v2: `filterNotesNative({"Name":"plain"},compoundType: "0")`, expected: map[string]any{"WFContentItemFilter": appleNotesFilterExpectedTable(4, "plain"), "WFCompoundType": "0"}},
		{name: "all", legacy: `filterNotesNative({"Name":"plain"},nil,nil,nil,nil,"1")`, v2: `filterNotesNative({"Name":"plain"},compoundType: "1")`, expected: map[string]any{"WFContentItemFilter": appleNotesFilterExpectedTable(4, "plain"), "WFCompoundType": "1"}},
		{name: "serialized_native_table", legacy: "filterNotesNative(" + serialized + ")", v2: "filterNotesNative(" + serialized + ")", serialized: true, roundTrip: true},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				var source = tc.v2
				if legacy {
					source = tc.legacy
				}
				root, err := compileHybridSource(source+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				var expected = tc.expected
				if tc.serialized {
					var table = p15ExpectedSerializedFilter()
					if legacy {
						// Preserve the original Legacy JSON real-number transport;
						// V2 retains the integer kinds through its semantic bridge.
						table = p15ExpectedLegacySerializedFilter()
					}
					delete(table, "WFCompoundType")
					expected = map[string]any{"WFContentItemFilter": table}
				}
				appleNotesFilterCheckParameters(t, root, expected)
				for _, row := range root["WFWorkflowActions"].([]any) {
					var identifier = debugParamMap(row)["WFWorkflowActionIdentifier"]
					if identifier == "is.workflow.actions.dictionary" || identifier == "is.workflow.actions.list" {
						t.Fatal("inline predicate metadata created an unintended runtime collection")
					}
				}
				if tc.roundTrip {
					for _, observed := range p15NativeImportRoundTrip(t, "notes-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
						appleNotesFilterCheckParameters(t, observed.compiled, expected)
						if _, hasFilter := expected["WFContentItemFilter"]; hasFilter {
							appleNotesFilterRequireFallback(t, observed)
						}
					}
				}
			})
		}
	}
}

func TestAppleNotesFilterLegacyMetadataBindings(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		operator    int64
	}{
		{"dictionary", `{"Name":"plain"}`, 4},
		{"constant_list_unsupported", `[{"property":"Name","operator":"contains","value":"plain"}]`, 99},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "constant_list_unsupported" {
				var bad = compileForMobileMode("const specification = "+tc.value+"\nfilterNotesNative(specification)\n", "Notes unsupported constant list", string(MobileCompileModeLegacy), false)
				if bad.OK || bad.Mode != string(MobileCompileModeLegacy) || bad.PlistBase64 != "" || bad.SignedBase64 != "" ||
					!strings.Contains(bad.Error, "Type array values cannot be constants") {
					t.Fatalf("constant list escaped the original Legacy parser boundary: %s", bad.Error)
				}
				return
			}
			root, err := compileHybridSource("const specification = "+tc.value+"\nfilterNotesNative(specification)\n", true)
			if err != nil {
				t.Fatal(err)
			}
			appleNotesFilterCheckParameters(t, root, map[string]any{"WFContentItemFilter": appleNotesFilterExpectedTable(tc.operator, "plain")})
		})
	}
}

func TestAppleNotesFilterDynamicV2(t *testing.T) {
	// Only the producer identity/name are mapped to an explicitly authored
	// text action. The original predicate token and all other fields are exact.
	var source = `let query = text("NOTES_SYNTHETIC_QUERY")
filterNotesNative({"WFSerializationType":"WFContentPredicateTableTemplate","Value":{"WFActionParameterFilterPrefix":1,"WFContentPredicateBoundedDate":false,"WFActionParameterFilterTemplates":[{"Operator":99,"Property":"Name","Removable":true,"Values":{"Unit":4,"String":f"{query}"}}]}})
`
	root, err := compileHybridSource(source, false)
	if err != nil {
		t.Fatal(err)
	}
	var rows = root["WFWorkflowActions"].([]any)
	if len(rows) < 2 || debugParamMap(rows[0])["WFWorkflowActionIdentifier"] != "is.workflow.actions.gettext" {
		t.Fatal("the actual dynamic producer is missing")
	}
	var producer = p15Param(debugParamMap(rows[0]))
	uuid, ok := producer["UUID"].(string)
	if !ok || uuid == "" || producer["WFTextActionText"] != "NOTES_SYNTHETIC_QUERY" {
		t.Fatal("the source-bound dynamic producer changed")
	}
	var params = appleNotesFilterParameters(t, root)
	var table = debugParamMap(params["WFContentItemFilter"])
	var tableValue = debugParamMap(table["Value"])
	var templates = tableValue["WFActionParameterFilterTemplates"].([]any)
	if len(templates) != 1 {
		t.Fatal("dynamic predicate count changed")
	}
	var values = debugParamMap(debugParamMap(templates[0])["Values"])
	var token = debugParamMap(values["String"])
	var tokenValue = debugParamMap(token["Value"])
	var ranges = debugParamMap(tokenValue["attachmentsByRange"])
	var reference = debugParamMap(ranges["{0, 1}"])
	name, hasName := reference["OutputName"].(string)
	if len(token) != 2 || token["WFSerializationType"] != "WFTextTokenString" ||
		len(tokenValue) != 2 || tokenValue["string"] != "\uFFFC" || len(ranges) != 1 ||
		len(reference) != 3 || reference["Type"] != "ActionOutput" || reference["OutputUUID"] != uuid ||
		!hasName || name == "" {
		t.Fatal("explicit interpolation lost the exact native token shape or producer binding")
	}
	_, originalParams := appleNotesFilterOriginal(t)
	var expectedTable = p15LiteralClone(t, originalParams["WFContentItemFilter"]).(map[string]any)
	var nativeRows = debugParamMap(expectedTable["Value"])["WFActionParameterFilterTemplates"].([]any)
	var nativeString = debugParamMap(debugParamMap(nativeRows[0])["Values"])["String"]
	var nativeReference = debugParamMap(debugParamMap(debugParamMap(nativeString)["Value"])["attachmentsByRange"])["{0, 1}"].(map[string]any)
	nativeReference["OutputUUID"], nativeReference["OutputName"] = uuid, name
	var expected = map[string]any{"WFContentItemFilter": expectedTable}
	appleNotesFilterCheckParameters(t, root, expected)
	for _, observed := range p15NativeImportRoundTrip(t, "notes-dynamic", root, plist.XMLFormat, plist.BinaryFormat) {
		appleNotesFilterRequireFallback(t, observed)
		appleNotesFilterCheckParameters(t, observed.compiled, expected)
	}
}

func TestAppleNotesFilterOriginalNativeGallery(t *testing.T) {
	root, _ := appleNotesFilterOriginal(t)
	for _, observed := range p15NativeImportRoundTrip(t, "notes-original-gallery", root, plist.XMLFormat, plist.BinaryFormat) {
		appleNotesFilterRequireFallback(t, observed)
		if len(observed.compiled["WFWorkflowActions"].([]any)) != 6 {
			t.Fatal("full original workflow, control pair or producer graph was reduced")
		}
	}
}

func appleNotesFilterMode(legacy bool) string {
	if legacy {
		return string(MobileCompileModeLegacy)
	}
	return string(MobileCompileModeV2)
}

func TestAppleNotesFilterRejectsInvalidMetadata(t *testing.T) {
	var cases = []struct{ name, legacy, v2, detail string }{
		{"string_filter", `filterNotesNative("runtime")`, `filterNotesNative("runtime")`, "compile-time dictionary"},
		{"number_filter", "filterNotesNative(1)", "filterNotesNative(1)", "compile-time dictionary"},
		{"ask_filter", "filterNotesNative(Ask)", "filterNotesNative(Ask)", "runtime references and Ask"},
		{"embedded_compound", `filterNotesNative({"compound":"or","predicates":[]})`, `filterNotesNative({"compound":"or","predicates":[]})`, "separate compoundType"},
		{"embedded_wire_compound", `filterNotesNative({"WFSerializationType":"WFContentPredicateTableTemplate","WFCompoundType":"1","Value":{"WFActionParameterFilterTemplates":[]}})`, `filterNotesNative({"WFSerializationType":"WFContentPredicateTableTemplate","WFCompoundType":"1","Value":{"WFActionParameterFilterTemplates":[]}})`, "separate compoundType"},
		{"bad_predicate_list", `filterNotesNative({"predicates":"invalid"})`, `filterNotesNative({"predicates":"invalid"})`, "invalid predicates specification"},
		{"nested_predicate", `filterNotesNative({"predicates":[{"compound":"or","predicates":[]}]})`, `filterNotesNative({"predicates":[{"compound":"or","predicates":[]}]})`, "nested compound filters"},
		{"unknown_operator", `filterNotesNative({"predicates":[{"property":"Name","operator":"unobserved","value":"x"}]})`, `filterNotesNative({"predicates":[{"property":"Name","operator":"unobserved","value":"x"}]})`, "unrecognized filter operator"},
		{"missing_property", `filterNotesNative({"predicates":[{"operator":"equals","value":"x"}]})`, `filterNotesNative({"predicates":[{"operator":"equals","value":"x"}]})`, "missing required 'property'"},
		{"bad_serialized_value", `filterNotesNative({"WFSerializationType":"WFContentPredicateTableTemplate","Value":"invalid"})`, `filterNotesNative({"WFSerializationType":"WFContentPredicateTableTemplate","Value":"invalid"})`, "Value must be a map"},
		{"missing_templates", `filterNotesNative({"WFSerializationType":"WFContentPredicateTableTemplate","Value":{}})`, `filterNotesNative({"WFSerializationType":"WFContentPredicateTableTemplate","Value":{}})`, "missing WFActionParameterFilterTemplates"},
		{"bad_compound_case", `filterNotesNative(nil,nil,nil,nil,nil,"Any")`, `filterNotesNative(compoundType: "Any")`, "compoundType"},
		{"bad_sort_case", `filterNotesNative(nil,"Modification Date")`, `filterNotesNative(sortBy: "Modification Date")`, "sortBy"},
		{"bad_source_case", `filterNotesNative(nil,nil,nil,nil,nil,nil,"Notes")`, `filterNotesNative(source: "Notes")`, "source"},
		{"bad_limit_bool", `filterNotesNative(nil,nil,nil,"true")`, `filterNotesNative(limitEnabled: "true")`, "limitEnabled"},
	}
	for _, legacy := range []bool{true, false} {
		var mode = appleNotesFilterMode(legacy)
		var good = compileForMobileMode("filterNotesNative()\n", "Notes negative control", mode, false)
		if !good.OK || good.PlistBase64 == "" {
			t.Fatal(good.Error)
		}
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				var source = tc.v2
				if legacy {
					source = tc.legacy
				}
				var detail = tc.detail
				switch {
				case legacy && tc.name == "ask_filter":
					detail = "filterNotesNative filter requires literal or directly bound immutable predicate metadata; aliases and runtime values are unsupported"
				case !legacy && (tc.name == "string_filter" || tc.name == "number_filter"):
					detail = "filterNotesNative filter requires literal or directly bound immutable predicate metadata; runtime references and Ask are unsupported"
				case !legacy && tc.name == "bad_sort_case":
					detail = `semantic error [E_ENUM_MEMBER]: invalid enum value "Modification Date" for "appleNotesFilterSortProperty"`
				}
				var bad = compileForMobileMode(source+"\n", "Notes invalid metadata", mode, false)
				if bad.OK || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" ||
					!strings.Contains(strings.ToLower(bad.Error), strings.ToLower(detail)) {
					t.Fatalf("invalid input did not reach its intended Notes refusal: %s", bad.Error)
				}
			})
		}
	}
}

func TestAppleNotesFilterRejectsRuntimeReferences(t *testing.T) {
	var cases = []struct {
		name, prefix, argument string
		legacy                 bool
	}{
		{"legacy_mutable", "@specification = {\"Name\":\"plain\"}\n", "@specification", true},
		{"legacy_alias", "const specification = {\"Name\":\"plain\"}\nconst alias = specification\n", "alias", true},
		{"legacy_coerced", "const specification = {\"Name\":\"plain\"}\n", "specification.text", true},
		{"v2_let_runtime", "let specification = {\"Name\":\"plain\"}\n", "specification", false},
		{"v2_var_runtime", "var specification = {\"Name\":\"plain\"}\n", "specification", false},
		{"v2_alias_runtime", "let specification = {\"Name\":\"plain\"}\nlet alias = specification\n", "alias", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mode = appleNotesFilterMode(tc.legacy)
			var good = compileForMobileMode(tc.prefix+"text(\"producer control\")\n", "Notes reference control", mode, false)
			if !good.OK || good.PlistBase64 == "" {
				t.Fatalf("the producer control must parse and compile before testing refusal: %s", good.Error)
			}
			var bad = compileForMobileMode(tc.prefix+"filterNotesNative("+tc.argument+")\n", "Notes unsupported reference", mode, false)
			if bad.OK || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" ||
				!strings.Contains(strings.ToLower(bad.Error), "filter") {
				t.Fatalf("unsupported metadata reference escaped the action/type boundary: %s", bad.Error)
			}
		})
	}
}

func TestAppleNotesFilterOracleRejectsCorruption(t *testing.T) {
	original, _ := appleNotesFilterOriginal(t)
	if err := p15NativePreservationError(original, p15LiteralClone(t, original).(map[string]any)); err != nil {
		t.Fatal("strict oracle rejected an unchanged original workflow: " + err.Error())
	}
	for _, fault := range []string{
		"missing_descriptor", "wrong_bundle", "implicit_compound", "implicit_enabled",
		"operator_real", "wrong_producer", "missing_uuid", "control_mode",
	} {
		t.Run(fault, func(t *testing.T) {
			var changed = p15LiteralClone(t, original).(map[string]any)
			var rows = changed["WFWorkflowActions"].([]any)
			var params = p15Param(debugParamMap(rows[1]))
			var filter = debugParamMap(params["WFContentItemFilter"])
			var templates = debugParamMap(filter["Value"])["WFActionParameterFilterTemplates"].([]any)
			var predicate = debugParamMap(templates[0])
			switch fault {
			case "missing_descriptor":
				delete(params, "AppIntentDescriptor")
			case "wrong_bundle":
				debugParamMap(params["AppIntentDescriptor"])["BundleIdentifier"] = "com.apple.Notes"
			case "implicit_compound":
				params["WFCompoundType"] = "0"
			case "implicit_enabled":
				params["WFContentItemLimitEnabled"] = true
			case "operator_real":
				predicate["Operator"] = float64(99)
			case "wrong_producer":
				var token = debugParamMap(debugParamMap(predicate["Values"])["String"])
				var reference = debugParamMap(debugParamMap(token["Value"])["attachmentsByRange"])["{0, 1}"].(map[string]any)
				reference["OutputUUID"] = p15Param(debugParamMap(rows[2]))["UUID"]
			case "missing_uuid":
				delete(params, "UUID")
			case "control_mode":
				p15Param(debugParamMap(rows[3]))["WFControlFlowMode"] = int64(2)
			}
			if err := p15NativePreservationError(original, changed); err == nil {
				t.Fatal("strict whole-workflow oracle accepted " + fault)
			}
		})
	}
}
