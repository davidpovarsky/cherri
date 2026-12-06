package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestAppleBuiltinWordPressNamedAuthoring(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			if _, err := compileHybridSource("getVariable(ShortcutInput)\n", legacy); err != nil {
				t.Fatalf("existing reference control failed: %v", err)
			}
			root, err := compileHybridSource("postToWordPress(ShortcutInput)\n", legacy)
			if err != nil {
				t.Fatal(err)
			}
			tc := appleBuiltinCompileCase{callable: "postToWordPress", identifier: "is.workflow.actions.wordpress.post", inputKey: "WFInput", inputKind: "attachment"}
			if err = appleBuiltinGraphError(root, tc, legacy); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func wordpressTestCall(legacy bool, label string, value string) string {
	labels := []string{"content", "title", "account", "blog", "postType", "format", "status", "categories", "tags", "advanced", "allowComments", "slug", "excerpt", "date", "template", "featuredImage", "showCustomFields", "customFields"}
	if label == "content" {
		return "postToWordPress(" + value + ")"
	}
	if !legacy {
		return "postToWordPress(ShortcutInput, " + label + ": " + value + ")"
	}
	parts := []string{"ShortcutInput"}
	for _, name := range labels[1:] {
		if name == label {
			parts = append(parts, value)
			break
		}
		parts = append(parts, "nil")
	}
	return "postToWordPress(" + strings.Join(parts, ", ") + ")"
}

func TestAppleBuiltinWordPressDynamicPickers(t *testing.T) {
	for _, p := range []struct{ label, key string }{{"postType", "Type"}, {"format", "Format"}, {"status", "Status"}, {"categories", "Categories"}, {"tags", "Tags"}, {"template", "Template"}} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", p.label, legacy), func(t *testing.T) {
				root, err := compileHybridSource(wordpressTestCall(legacy, p.label, "ShortcutInput")+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				tc := appleBuiltinCompileCase{identifier: "is.workflow.actions.wordpress.post", explicit: map[string]any{"WFInput": trelloTestAttachment("ExtensionInput"), p.key: trelloTestAttachment("ExtensionInput")}}
				if err = appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				for _, o := range p15NativeImportRoundTrip(t, "wordpress-"+p.label, root, plist.XMLFormat, plist.BinaryFormat) {
					if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) == 0 || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, "postToWordPress(")) {
						t.Fatalf("supported dynamic picker lost natural verified import: %+v\n%s", o.plan, o.source)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinWordPressReferenceBoundary(t *testing.T) {
	for _, label := range []string{"content", "featuredImage"} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", label, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				good := compileForMobileMode(wordpressTestCall(legacy, label, "ShortcutInput")+"\n", "WordPress native reference control", mode, false)
				if !good.OK || good.PlistBase64 == "" {
					t.Fatalf("positive control failed: %s", good.Error)
				}
				bad := compileForMobileMode(wordpressTestCall(legacy, label, "\"literal content\"")+"\n", "WordPress literal reference rejection", mode, false)
				if bad.OK || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatalf("literal escaped native reference boundary: OK=%t error=%s", bad.OK, bad.Error)
				}
			})
		}
	}
}

var wordpressTestParameters = []struct {
	name, key, kind string
	literal         bool
}{
	{"content", "WFInput", "variable", false}, {"title", "Title", "text", false},
	{"account", "WFAccount", "text", true}, {"blog", "Blog", "text", true},
	{"postType", "Type", "text", false}, {"format", "Format", "text", false},
	{"status", "Status", "text", false}, {"categories", "Categories", "text", false},
	{"tags", "Tags", "text", false}, {"advanced", "Advanced", "bool", true},
	{"allowComments", "AllowComments", "bool", false}, {"slug", "Slug", "text", false},
	{"excerpt", "Excerpt", "text", false}, {"date", "Date", "text", false},
	{"template", "Template", "text", false}, {"featuredImage", "ThumbnailImage", "variable", false},
	{"showCustomFields", "ShowCustomFields", "bool", true}, {"customFields", "CustomFields", "dictionary", true},
}

func wordpressTestCallValues(legacy bool, values map[string]string) string {
	content := "ShortcutInput"
	if value, ok := values["content"]; ok {
		content = value
	}
	parts := []string{content}
	if legacy {
		last := 0
		for i, p := range wordpressTestParameters {
			if _, ok := values[p.name]; ok {
				last = i
			}
		}
		for i := 1; i <= last; i++ {
			v, ok := values[wordpressTestParameters[i].name]
			if !ok {
				v = "nil"
			}
			parts = append(parts, v)
		}
	} else {
		for _, p := range wordpressTestParameters[1:] {
			if v, ok := values[p.name]; ok {
				parts = append(parts, p.name+": "+v)
			}
		}
	}
	return "postToWordPress(" + strings.Join(parts, ", ") + ")"
}

func wordpressOriginalDictionary(t *testing.T, name string) any {
	t.Helper()
	raw, err := os.ReadFile("tests/apple-builtin-wordpress-original-dictionaries-20261206.shortcut")
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(raw)
	if hex.EncodeToString(h[:]) != "39794135334fab513bb9f861d72c8a93fdbf2c74a9d0290de109f30d8ac86346" {
		t.Fatal("original producer fixture changed")
	}
	var root map[string]any
	if _, err = plist.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	for _, row := range root["WFWorkflowActions"].([]any) {
		a := row.(map[string]any)
		p, _ := a["WFWorkflowActionParameters"].(map[string]any)
		if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.dictionary" && p["CustomOutputName"] == name {
			return p["WFItems"]
		}
	}
	t.Fatalf("missing original dictionary %s", name)
	return nil
}

func TestAppleBuiltinWordPressCatalog(t *testing.T) {
	const metadataPath = "tests/apple-builtin-wordpress-original-metadata-20261206.json"
	raw, err := os.ReadFile(metadataPath)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(raw)
	if hex.EncodeToString(h[:]) != "b60fa140e4ea7e928a49c01dac67089ba90e695c7b374d5880244363115815a2" {
		t.Fatal("original metadata changed")
	}
	var fixture struct {
		RuntimeExecuted bool
		Provider        string
		Actions         map[string]struct {
			Class, Identifier string
			IsMissing         bool
			Parameters        []struct {
				Key, Class, StateClass string
				VariableTypes          []string
				Default                any
			}
		}
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	native := fixture.Actions["is.workflow.actions.wordpress.post"]
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := catalog["postToWordPress"]
	typed, typedOK := schema.DefaultRegistry().LookupAction("postToWordPress")
	if fixture.RuntimeExecuted || fixture.Provider != "WFBundledActionProvider" || native.IsMissing || native.Class != "WFWordPressPostAction" || len(native.Parameters) != 18 ||
		!ok || !typedOK || !got.Builtin || got.AppIntent != nil || typed.AppIntent != nil ||
		got.ShortcutIdentifier != "is.workflow.actions.wordpress.post" || typed.AppleIdentifier != got.ShortcutIdentifier ||
		got.Category != "sharing" || got.Subcategory != "WordPress" || got.OutputType != "variable" || len(got.Parameters) != 18 || len(typed.Parameters) != 18 {
		t.Fatal("catalog/schema/original native contract diverged")
	}
	for i, p := range wordpressTestParameters {
		t.Run(p.key, func(t *testing.T) {
			gp, sp := got.Parameters[i], typed.Parameters[i]
			if gp.Name != p.name || gp.Key != p.key || gp.Type != p.kind || gp.Optional != (i > 0) || gp.Default != nil || gp.Reference || gp.Literal != p.literal || len(gp.EnumValues) != 0 ||
				sp.Label != p.name || sp.WireKey != p.key || sp.RawType != p.kind || sp.Optional != gp.Optional || sp.Literal != gp.Literal || sp.DefaultValue != nil || len(sp.EnumValues) != 0 {
				t.Fatalf("parameter contract changed: %+v / %+v", gp, sp)
			}
			found := false
			for _, np := range native.Parameters {
				if np.Key != p.key {
					continue
				}
				found = true
				if np.Class == "" || np.StateClass == "" || np.Default != nil {
					t.Fatalf("unobserved parameter facts: %+v", np)
				}
				if p.key == "WFAccount" || p.key == "Blog" || p.key == "Advanced" || p.key == "ShowCustomFields" {
					if len(np.VariableTypes) != 0 {
						t.Fatal("literal picker reference contract changed")
					}
				} else if !slices.Contains(np.VariableTypes, "ActionOutput") {
					t.Fatal("native reference support not observed")
				}
			}
			if !found {
				t.Fatal("invented native key")
			}
		})
	}
}

func TestAppleBuiltinWordPressCompileAndRoundTrip(t *testing.T) {
	input := trelloTestAttachment("ExtensionInput")
	emptyDict := wordpressOriginalExplicitEmptyDictionary(t)
	fullValues := map[string]string{"title": strconv.Quote("כותרת 🧪"), "account": strconv.Quote("synthetic-account"), "blog": strconv.Quote("synthetic-blog"),
		"postType": strconv.Quote("opaque-post-type"), "format": strconv.Quote("opaque-format"), "status": strconv.Quote("opaque-status"),
		"categories": strconv.Quote("synthetic-category"), "tags": strconv.Quote("synthetic-tag"), "advanced": "true", "allowComments": "false",
		"slug": strconv.Quote("synthetic-slug"), "excerpt": strconv.Quote("תיאור"), "date": strconv.Quote("2026-12-06 10:30"),
		"template": strconv.Quote("opaque-template"), "featuredImage": "ShortcutInput", "showCustomFields": "true", "customFields": `{"alpha":"text","empty":""}`}
	fullExpected := map[string]any{"WFInput": input, "Title": "כותרת 🧪", "WFAccount": "synthetic-account", "Blog": "synthetic-blog", "Type": "opaque-post-type", "Format": "opaque-format",
		"Status": "opaque-status", "Categories": "synthetic-category", "Tags": "synthetic-tag", "Advanced": true, "AllowComments": false, "Slug": "synthetic-slug", "Excerpt": "תיאור",
		"Date": "2026-12-06 10:30", "Template": "opaque-template", "ThumbnailImage": input, "ShowCustomFields": true, "CustomFields": wordpressOriginalDictionary(t, "plain")}
	nilValues := map[string]string{}
	for _, p := range wordpressTestParameters[1:] {
		nilValues[p.name] = "nil"
	}
	emptyValues := map[string]string{}
	emptyExpected := map[string]any{"WFInput": input}
	for _, p := range wordpressTestParameters[1:] {
		switch p.kind {
		case "text":
			emptyValues[p.name] = `""`
			emptyExpected[p.key] = ""
		case "bool":
			emptyValues[p.name] = "false"
			emptyExpected[p.key] = false
		case "variable":
			emptyValues[p.name] = "ShortcutInput"
			emptyExpected[p.key] = input
		case "dictionary":
			emptyValues[p.name] = "{}"
			emptyExpected[p.key] = emptyDict
		}
	}
	cases := []struct {
		name     string
		values   map[string]string
		expected map[string]any
	}{
		{"minimal", nil, map[string]any{"WFInput": input}},
		{"all_18", fullValues, fullExpected},
		{"all_optional_nil", nilValues, map[string]any{"WFInput": input}},
		{"empty_text_false_empty_dictionary", emptyValues, emptyExpected},
		{"inactive_advanced_fields", map[string]string{"advanced": "false", "slug": `""`, "showCustomFields": "false", "customFields": `{"alpha":"text","empty":""}`}, map[string]any{"WFInput": input, "Advanced": false, "Slug": "", "ShowCustomFields": false, "CustomFields": wordpressOriginalDictionary(t, "plain")}},
		{"omitted_controls_with_fields", map[string]string{"customFields": `{"alpha":"text","empty":""}`, "excerpt": `""`}, map[string]any{"WFInput": input, "CustomFields": wordpressOriginalDictionary(t, "plain"), "Excerpt": ""}},
		{"dynamic_text_and_date", map[string]string{"title": "ShortcutInput", "slug": "Clipboard", "excerpt": "CurrentDate", "date": "CurrentDate"}, map[string]any{"WFInput": input, "Title": trelloTestText("ExtensionInput"), "Slug": trelloTestText("Clipboard"), "Excerpt": trelloTestText("CurrentDate"), "Date": trelloTestText("CurrentDate")}},
		{"dynamic_comments", map[string]string{"allowComments": "ShortcutInput"}, map[string]any{"WFInput": input, "AllowComments": input}},
		{"native_clipboard_content", map[string]string{"content": "Clipboard", "featuredImage": "Clipboard"}, map[string]any{"WFInput": trelloTestAttachment("Clipboard"), "ThumbnailImage": trelloTestAttachment("Clipboard")}},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				root, err := compileHybridSource(wordpressTestCallValues(legacy, tc.values)+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				expected := appleBuiltinCompileCase{identifier: "is.workflow.actions.wordpress.post", explicit: tc.expected}
				if err = appleBuiltinGraphError(root, expected, legacy); err != nil {
					t.Fatal(err)
				}
				for _, o := range p15NativeImportRoundTrip(t, "wordpress-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if err = appleBuiltinGraphError(o.compiled, expected, legacy); err != nil {
						t.Fatal(err)
					}
					if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) == 0 || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, "postToWordPress(")) {
						t.Fatalf("supported WordPress fields lost named verified import: %+v\n%s", o.plan, o.source)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinWordPressInvalidArguments(t *testing.T) {
	cases := []struct{ name, label, bad string }{
		{"nil_content", "content", "nil"}, {"ask_content", "content", "Ask"}, {"dictionary_content", "content", `{"id":"synthetic"}`}, {"list_content", "content", `["synthetic"]`},
		{"number_content", "content", "1"}, {"image_ask", "featuredImage", "Ask"}, {"image_dictionary", "featuredImage", `{"id":"synthetic"}`},
		{"account_reference", "account", "ShortcutInput"}, {"blog_reference", "blog", "ShortcutInput"},
		{"advanced_reference", "advanced", "ShortcutInput"}, {"advanced_number", "advanced", "1"}, {"advanced_text", "advanced", `"true"`},
		{"custom_toggle_reference", "showCustomFields", "ShortcutInput"}, {"custom_toggle_number", "showCustomFields", "0"},
		{"custom_dictionary_reference", "customFields", "ShortcutInput"}, {"custom_dictionary_number", "customFields", `{"count":1}`},
		{"custom_dictionary_bool", "customFields", `{"flag":false}`}, {"custom_dictionary_nested", "customFields", `{"nested":{"text":"value"}}`},
		{"custom_dictionary_list", "customFields", `{"list":["text"]}`}, {"custom_dictionary_null", "customFields", `{"null":null}`},
		{"comments_text", "allowComments", `"false"`}, {"comments_date", "allowComments", "CurrentDate"},
	}
	for _, p := range []string{"postType", "format", "status", "categories", "tags", "template"} {
		cases = append(cases, struct{ name, label, bad string }{p + "_current_date", p, "CurrentDate"})
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				good := compileForMobileMode("postToWordPress(ShortcutInput)\n", "WordPress positive control", mode, false)
				if !good.OK || good.PlistBase64 == "" {
					t.Fatalf("control failed: %s", good.Error)
				}
				bad := compileForMobileMode(wordpressTestCall(legacy, tc.label, tc.bad)+"\n", "WordPress invalid boundary", mode, false)
				if bad.OK || bad.Mode != mode || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatalf("invalid input escaped boundary: OK=%t mode=%s error=%s", bad.OK, bad.Mode, bad.Error)
				}
			})
		}
	}
}

func TestAppleBuiltinWordPressOpaqueNativeShapesStayExact(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		value     any
	}{
		{"historical_post_type_token", "Type", trelloTestText("ExtensionInput")},
		{"saved_account_object", "WFAccount", map[string]any{"id": "synthetic-local-only", "future": []any{false, int64(0), ""}}},
		{"dynamic_account", "WFAccount", trelloTestAttachment("ExtensionInput")},
		{"dynamic_blog", "Blog", trelloTestAttachment("ExtensionInput")},
		{"integer_advanced", "Advanced", int64(1)}, {"integer_custom_toggle", "ShowCustomFields", int64(0)},
		{"dynamic_advanced", "Advanced", trelloTestAttachment("ExtensionInput")},
		{"whole_dictionary_reference", "CustomFields", trelloTestAttachment("ExtensionInput")},
		{"numeric_dictionary", "CustomFields", wordpressOriginalDictionary(t, "numeric")},
		{"missing_empty_dictionary_items", "CustomFields", wordpressOriginalEmptyParameter(t)},
		{"literal_content", "WFInput", "saved literal value"},
		{"literal_image", "ThumbnailImage", "saved image value"},
		{"unknown_parameter", "FutureWordPressField", map[string]any{"empty": []any{}, "flag": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource("postToWordPress(ShortcutInput)\n", true)
			if err != nil {
				t.Fatal(err)
			}
			root["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "wordpress-opaque-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) != 1 || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatalf("opaque/unqualified native data reinterpreted: %+v", o.plan)
				}
			}
		})
	}
}

func TestAppleBuiltinWordPressAbsentAndEmptyParameters(t *testing.T) {
	for _, present := range []bool{false, true} {
		t.Run(fmt.Sprintf("present_%t", present), func(t *testing.T) {
			root, err := compileHybridSource("postToWordPress(ShortcutInput)\n", true)
			if err != nil {
				t.Fatal(err)
			}
			row := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			if present {
				row["WFWorkflowActionParameters"] = map[string]any{}
			} else {
				delete(row, "WFWorkflowActionParameters")
			}
			for _, o := range p15NativeImportRoundTrip(t, "wordpress-presence", root, plist.XMLFormat, plist.BinaryFormat) {
				got := o.compiled["WFWorkflowActions"].([]any)[0].(map[string]any)
				params, exists := got["WFWorkflowActionParameters"]
				if exists != present || (exists && !plistValuesStrictlyEqual(params, map[string]any{})) {
					t.Fatal("whole dictionary presence changed")
				}
				if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("required native input was fabricated")
				}
			}
		})
	}
}

func TestAppleBuiltinWordPressWorkflowReferences(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := `let content = text("Synthetic post content")
let option = text("opaque-picker-value")
let image = getVariable(ShortcutInput)
let post = postToWordPress(content, title: "Synthetic title", postType: option, format: option, status: option, categories: option, tags: option, template: option, featuredImage: image)
getVariable(post)
`
			if legacy {
				source = `const content = text("Synthetic post content")
const option = text("opaque-picker-value")
const image = getVariable(ShortcutInput)
const post = postToWordPress(content, "Synthetic title", nil, nil, option, option, option, option, option, nil, nil, nil, nil, nil, option, image)
getVariable(post)
`
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			verify := func(value map[string]any) {
				rows := value["WFWorkflowActions"].([]any)
				want := []string{"gettext", "gettext", "getvariable", "wordpress.post", "getvariable"}
				if !legacy {
					want = append(want, "nothing")
				}
				if len(rows) != len(want) {
					t.Fatalf("unexpected workflow actions: %d", len(rows))
				}
				params := make([]map[string]any, len(rows))
				for i, row := range rows {
					a := row.(map[string]any)
					if a["WFWorkflowActionIdentifier"] != "is.workflow.actions."+want[i] {
						t.Fatalf("wrong action at %d", i)
					}
					params[i], _ = a["WFWorkflowActionParameters"].(map[string]any)
				}
				for _, edge := range []struct {
					consumer, producer int
					key                string
				}{{3, 0, "WFInput"}, {3, 1, "Type"}, {3, 1, "Format"}, {3, 1, "Status"}, {3, 1, "Categories"}, {3, 1, "Tags"}, {3, 1, "Template"}, {3, 2, "ThumbnailImage"}, {4, 3, "WFVariable"}} {
					attachment, _ := params[edge.consumer][edge.key].(map[string]any)
					ref, _ := attachment["Value"].(map[string]any)
					uuid, _ := params[edge.producer]["UUID"].(string)
					if uuid == "" || attachment["WFSerializationType"] != "WFTextTokenAttachment" || ref["Type"] != "ActionOutput" || ref["OutputUUID"] != uuid {
						t.Fatalf("wrong reference edge %d.%s -> %d", edge.consumer, edge.key, edge.producer)
					}
				}
				for _, key := range []string{"WFAccount", "Blog", "Advanced", "ShowCustomFields", "CustomFields"} {
					if _, exists := params[3][key]; exists {
						t.Fatalf("omitted field injected: %s", key)
					}
				}
			}
			verify(root)
			for _, o := range p15NativeImportRoundTrip(t, "wordpress-workflow", root, plist.XMLFormat, plist.BinaryFormat) {
				verify(o.compiled)
				if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[3].Classification != "NATURAL_VERIFIED") {
					t.Fatal("referenced post lost natural import")
				}
			}
		})
	}
}

func wordpressOriginalEmptyParameter(t *testing.T) any {
	t.Helper()
	raw, err := os.ReadFile("tests/apple-builtin-wordpress-original-empty-parameter-20261206.shortcut")
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(raw)
	if hex.EncodeToString(h[:]) != "fe7dc9e0bbbc60a522a9214c3c978cf43aa157105a3f8704fdeb46d2f118afc6" {
		t.Fatal("original empty parameter fixture changed")
	}
	var root map[string]any
	if _, err = plist.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	for _, row := range root["WFWorkflowActions"].([]any) {
		a := row.(map[string]any)
		if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.downloadurl" {
			return a["WFWorkflowActionParameters"].(map[string]any)["WFHTTPHeaders"]
		}
	}
	t.Fatal("missing original empty dictionary parameter")
	return nil
}

func wordpressOriginalExplicitEmptyDictionary(t *testing.T) any {
	t.Helper()
	raw, err := os.ReadFile("tests/apple-builtin-wordpress-original-empty-dictionary-20261206.shortcut")
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(raw)
	if hex.EncodeToString(h[:]) != "9793df62aa2130216e07680a615b575e301af862ea67f196cc6dc64e67af70bb" {
		t.Fatal("original explicit empty dictionary fixture changed")
	}
	var root map[string]any
	if _, err = plist.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	for _, row := range root["WFWorkflowActions"].([]any) {
		a := row.(map[string]any)
		if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.dictionary" {
			return a["WFWorkflowActionParameters"].(map[string]any)["WFItems"]
		}
	}
	t.Fatal("missing original explicit empty dictionary")
	return nil
}
