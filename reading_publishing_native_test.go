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

func TestAppleBuiltinReadingPublishingNamedAuthoring(t *testing.T) {
	cases := []struct{ name, source, identifier, inputKey, inputKind string }{
		{"getInstapaperBookmarks", "getInstapaperBookmarks()\n", "is.workflow.actions.instapaper.get", "", ""},
		{"addToInstapaper", "addToInstapaper(\"https://example.invalid/synthetic\")\n", "is.workflow.actions.instapaper.add", "", ""},
		{"postToTumblr", "postToTumblr(ShortcutInput)\n", "is.workflow.actions.tumblr.post", "WFInput", "attachment"},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				if _, err := compileHybridSource("getVariable(ShortcutInput)\n", legacy); err != nil {
					t.Fatalf("existing reference control failed: %v", err)
				}
				root, err := compileHybridSource(tc.source, legacy)
				if err != nil {
					t.Fatal(err)
				}
				expected := appleBuiltinCompileCase{callable: tc.name, identifier: tc.identifier, inputKey: tc.inputKey, inputKind: tc.inputKind}
				if tc.name == "addToInstapaper" {
					expected.explicit = map[string]any{"WFInputURL": "https://example.invalid/synthetic"}
				}
				if err = appleBuiltinGraphError(root, expected, legacy); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

type readingPublishingTestParameter struct {
	name, key, kind string
	optional        bool
}
type readingPublishingTestDefinition struct {
	name, identifier, class, category, subcategory string
	parameters                                     []readingPublishingTestParameter
}

var readingPublishingTestDefinitions = []readingPublishingTestDefinition{
	{"getInstapaperBookmarks", "is.workflow.actions.instapaper.get", "WFInstapaperGetAction", "web", "Instapaper", []readingPublishingTestParameter{{"folder", "WFInstapaperFolder", "text", true}, {"count", "WFBookmarkCount", "float", true}}},
	{"addToInstapaper", "is.workflow.actions.instapaper.add", "WFInstapaperAddAction", "web", "Instapaper", []readingPublishingTestParameter{{"url", "WFInputURL", "text", false}, {"folder", "WFInstapaperFolder", "text", true}}},
	{"postToTumblr", "is.workflow.actions.tumblr.post", "WFTumblrPostAction", "sharing", "Tumblr", []readingPublishingTestParameter{{"content", "WFInput", "variable", false}, {"composeInApp", "WFComposeInApp", "bool", true}, {"blog", "WFBlogName", "text", true}, {"postType", "WFPostType", "text", true}, {"state", "WFPostState", "text", true}, {"title", "WFPostTitle", "text", true}, {"source", "WFPostSource", "text", true}, {"caption", "WFPostCaption", "text", true}, {"tags", "WFPostTags", "text", true}, {"description", "WFPostDescription", "text", true}}},
}

func readingPublishingTestDefinitionByName(t *testing.T, name string) readingPublishingTestDefinition {
	t.Helper()
	for _, d := range readingPublishingTestDefinitions {
		if d.name == name {
			return d
		}
	}
	t.Fatal("unknown fixture definition", name)
	return readingPublishingTestDefinition{}
}
func readingPublishingTestCall(t *testing.T, legacy bool, name string, values map[string]string) string {
	t.Helper()
	d := readingPublishingTestDefinitionByName(t, name)
	args := []string{}
	last := -1
	for i, p := range d.parameters {
		if _, ok := values[p.name]; ok || !p.optional {
			last = i
		}
	}
	for i, p := range d.parameters {
		value, ok := values[p.name]
		if !ok && !p.optional {
			if name == "postToTumblr" {
				value = "ShortcutInput"
			} else {
				value = "\"https://example.invalid/synthetic\""
			}
			ok = true
		}
		if legacy {
			if i > last {
				break
			}
			if !ok {
				value = "nil"
			}
			args = append(args, value)
		} else if ok {
			if i == 0 {
				args = append(args, value)
			} else {
				args = append(args, p.name+": "+value)
			}
		}
	}
	return name + "(" + strings.Join(args, ", ") + ")"
}
func readingPublishingTestRequireNatural(t *testing.T, source string, legacy bool, d readingPublishingTestDefinition, expected map[string]any) {
	t.Helper()
	root, err := compileHybridSource(source+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	tc := appleBuiltinCompileCase{identifier: d.identifier, explicit: expected}
	if err = appleBuiltinGraphError(root, tc, legacy); err != nil {
		t.Fatal(err)
	}
	for _, o := range p15NativeImportRoundTrip(t, "reading-publishing-"+d.name, root, plist.XMLFormat, plist.BinaryFormat) {
		if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) == 0 || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, d.name+"(")) {
			t.Fatalf("supported native fields lost named verified import: %+v\n%s", o.plan, o.source)
		}
	}
}
func TestAppleBuiltinReadingPublishingDynamicPickers(t *testing.T) {
	for _, p := range []struct{ name, label, key string }{
		{"getInstapaperBookmarks", "folder", "WFInstapaperFolder"},
		{"addToInstapaper", "folder", "WFInstapaperFolder"},
		{"postToTumblr", "blog", "WFBlogName"},
		{"postToTumblr", "postType", "WFPostType"},
		{"postToTumblr", "state", "WFPostState"},
	} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s_%s/legacy_%t", p.name, p.label, legacy), func(t *testing.T) {
				d := readingPublishingTestDefinitionByName(t, p.name)
				expected := map[string]any{p.key: trelloTestAttachment("ExtensionInput")}
				if p.name == "addToInstapaper" {
					expected["WFInputURL"] = "https://example.invalid/synthetic"
				}
				if p.name == "postToTumblr" {
					expected["WFInput"] = trelloTestAttachment("ExtensionInput")
				}
				readingPublishingTestRequireNatural(t, readingPublishingTestCall(t, legacy, p.name, map[string]string{p.label: "ShortcutInput"}), legacy, d, expected)
			})
		}
	}
}
func TestAppleBuiltinReadingPublishingReferenceBoundary(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			mode := string(MobileCompileModeV2)
			if legacy {
				mode = string(MobileCompileModeLegacy)
			}
			good := compileForMobileMode("postToTumblr(ShortcutInput)\n", "Tumblr native reference control", mode, false)
			if !good.OK || good.PlistBase64 == "" {
				t.Fatal("positive control failed", good.Error)
			}
			bad := compileForMobileMode("postToTumblr(\"literal content\")\n", "Tumblr native reference rejection", mode, false)
			if bad.OK || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
				t.Fatal("literal escaped native reference boundary", bad)
			}
		})
	}
}

func TestAppleBuiltinReadingPublishingCatalog(t *testing.T) {
	raw, err := os.ReadFile("tests/apple-builtin-reading-publishing-native-metadata-20261206.json")
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(raw)
	if hex.EncodeToString(h[:]) != "8fc4e108158d09fb6674d18e2405af85038fd38d53f79b74e222c3d90cbacc9f" {
		t.Fatal("original native metadata changed")
	}
	var fixture struct {
		RuntimeExecuted bool
		Provider        string
		Actions         map[string]struct {
			Class, Identifier string
			IsMissing         bool
			Parameters        []struct {
				Key, Class, StateClass string
				Default                any
				VariableTypes, Choices []string
			}
		}
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	if fixture.RuntimeExecuted || fixture.Provider != "WFBundledActionProvider" {
		t.Fatal("wrong native metadata source")
	}
	for _, d := range readingPublishingTestDefinitions {
		t.Run(d.name, func(t *testing.T) {
			native, found := fixture.Actions[d.identifier]
			got, ok := catalog[d.name]
			typed, typedOK := schema.DefaultRegistry().LookupAction(d.name)
			if !found || native.Identifier != d.identifier || native.IsMissing || native.Class != d.class || len(native.Parameters) != len(d.parameters) || !ok || !typedOK || got.ShortcutIdentifier != d.identifier || typed.AppleIdentifier != d.identifier || !got.Builtin || got.AppIntent != nil || typed.AppIntent != nil || got.Category != d.category || got.Subcategory != d.subcategory || got.OutputType != "variable" || len(got.Parameters) != len(d.parameters) || len(typed.Parameters) != len(d.parameters) {
				t.Fatal("catalog/schema/native identity mismatch")
			}
			for i, p := range d.parameters {
				t.Run(p.key, func(t *testing.T) {
					gp, sp := got.Parameters[i], typed.Parameters[i]
					if gp.Name != p.name || gp.Key != p.key || gp.Type != p.kind || gp.Optional != p.optional || gp.Default != nil || gp.Reference || gp.Literal || sp.Label != p.name || sp.WireKey != p.key || sp.RawType != p.kind || sp.Optional != p.optional || sp.DefaultValue != nil || sp.Literal {
						t.Fatalf("authored parameter contract changed: %+v / %+v", gp, sp)
					}
					npFound := false
					for _, np := range native.Parameters {
						if np.Key != p.key {
							continue
						}
						npFound = true
						if np.Class == "" || np.StateClass == "" || !slices.Contains(np.VariableTypes, "ActionOutput") {
							t.Fatal("missing observed native state/reference", np)
						}
						if p.key == "WFPostState" {
							expected := []string{"Post Now", "Add to Queue", "Save as Draft", "Post Privately"}
							if !slices.Equal(np.Choices, expected) || !slices.Equal(gp.EnumValues, expected) || !slices.Equal(sp.EnumValues, expected) {
								t.Fatal("native enum wire values changed")
							}
						} else if len(gp.EnumValues) != 0 || len(sp.EnumValues) != 0 {
							t.Fatal("invented dynamic provider choices")
						}
					}
					if !npFound {
						t.Fatal("invented native parameter")
					}
				})
			}
		})
	}
}
func TestAppleBuiltinReadingPublishingCompileAndRoundTrip(t *testing.T) {
	input := trelloTestAttachment("ExtensionInput")
	cases := []struct {
		name, callable string
		values         map[string]string
		expected       map[string]any
	}{
		{"get_minimal", "getInstapaperBookmarks", nil, map[string]any{}},
		{"get_explicit", "getInstapaperBookmarks", map[string]string{"folder": strconv.Quote("תיקייה 🧪"), "count": "5"}, map[string]any{"WFInstapaperFolder": "תיקייה 🧪", "WFBookmarkCount": int64(5)}},
		{"get_nil", "getInstapaperBookmarks", map[string]string{"folder": "nil", "count": "nil"}, map[string]any{}},
		{"get_zero", "getInstapaperBookmarks", map[string]string{"folder": `""`, "count": "0"}, map[string]any{"WFInstapaperFolder": "", "WFBookmarkCount": int64(0)}},
		{"get_negative", "getInstapaperBookmarks", map[string]string{"count": "-1"}, map[string]any{"WFBookmarkCount": int64(-1)}},
		{"get_fraction", "getInstapaperBookmarks", map[string]string{"count": "1.5"}, map[string]any{"WFBookmarkCount": float64(1.5)}},
		{"get_count_reference", "getInstapaperBookmarks", map[string]string{"count": "ShortcutInput"}, map[string]any{"WFBookmarkCount": input}},
		{"add_minimal", "addToInstapaper", nil, map[string]any{"WFInputURL": "https://example.invalid/synthetic"}},
		{"add_explicit", "addToInstapaper", map[string]string{"url": strconv.Quote("https://example.invalid/שלום?q=1"), "folder": strconv.Quote("synthetic-folder")}, map[string]any{"WFInputURL": "https://example.invalid/שלום?q=1", "WFInstapaperFolder": "synthetic-folder"}},
		{"add_nil_folder", "addToInstapaper", map[string]string{"folder": "nil"}, map[string]any{"WFInputURL": "https://example.invalid/synthetic"}},
		{"add_empty", "addToInstapaper", map[string]string{"url": `""`, "folder": `""`}, map[string]any{"WFInputURL": "", "WFInstapaperFolder": ""}},
		{"add_url_reference", "addToInstapaper", map[string]string{"url": "ShortcutInput"}, map[string]any{"WFInputURL": trelloTestText("ExtensionInput")}},
		{"tumblr_minimal", "postToTumblr", nil, map[string]any{"WFInput": input}},
		{"tumblr_all_10", "postToTumblr", map[string]string{"composeInApp": "false", "blog": strconv.Quote("synthetic-blog"), "postType": `"Link"`, "state": `"Save as Draft"`, "title": strconv.Quote("כותרת 🧪"), "source": `"quote source"`, "caption": `"media caption"`, "tags": `"synthetic,public"`, "description": strconv.Quote("line1\nשורה2")}, map[string]any{"WFInput": input, "WFComposeInApp": false, "WFBlogName": "synthetic-blog", "WFPostType": "Link", "WFPostState": "Save as Draft", "WFPostTitle": "כותרת 🧪", "WFPostSource": "quote source", "WFPostCaption": "media caption", "WFPostTags": "synthetic,public", "WFPostDescription": "line1\nשורה2"}},
		{"tumblr_empty_inactive_fields", "postToTumblr", map[string]string{"composeInApp": "false", "blog": `""`, "postType": `""`, "title": `""`, "source": `""`, "caption": `""`, "tags": `""`, "description": `""`}, map[string]any{"WFInput": input, "WFComposeInApp": false, "WFBlogName": "", "WFPostType": "", "WFPostTitle": "", "WFPostSource": "", "WFPostCaption": "", "WFPostTags": "", "WFPostDescription": ""}},
		{"tumblr_dynamic_text", "postToTumblr", map[string]string{"title": "ShortcutInput", "source": "Clipboard", "caption": "CurrentDate", "tags": "ShortcutInput", "description": "ShortcutInput"}, map[string]any{"WFInput": input, "WFPostTitle": trelloTestText("ExtensionInput"), "WFPostSource": trelloTestText("Clipboard"), "WFPostCaption": trelloTestText("CurrentDate"), "WFPostTags": trelloTestText("ExtensionInput"), "WFPostDescription": trelloTestText("ExtensionInput")}},
		{"tumblr_dynamic_compose", "postToTumblr", map[string]string{"composeInApp": "ShortcutInput"}, map[string]any{"WFInput": input, "WFComposeInApp": input}},
		{"tumblr_native_clipboard_content", "postToTumblr", map[string]string{"content": "Clipboard"}, map[string]any{"WFInput": trelloTestAttachment("Clipboard")}},
	}
	nilTumblr := map[string]string{}
	for _, p := range readingPublishingTestDefinitionByName(t, "postToTumblr").parameters {
		if p.optional {
			nilTumblr[p.name] = "nil"
		}
	}
	cases = append(cases, struct {
		name, callable string
		values         map[string]string
		expected       map[string]any
	}{"tumblr_all_optional_nil", "postToTumblr", nilTumblr, map[string]any{"WFInput": input}})
	for _, state := range []string{"Post Now", "Add to Queue", "Save as Draft", "Post Privately"} {
		cases = append(cases, struct {
			name, callable string
			values         map[string]string
			expected       map[string]any
		}{"tumblr_state_" + state, "postToTumblr", map[string]string{"state": strconv.Quote(state)}, map[string]any{"WFInput": input, "WFPostState": state}})
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				readingPublishingTestRequireNatural(t, readingPublishingTestCall(t, legacy, tc.callable, tc.values), legacy, readingPublishingTestDefinitionByName(t, tc.callable), tc.expected)
			})
		}
	}
}
func TestAppleBuiltinReadingPublishingInvalidArguments(t *testing.T) {
	cases := []struct{ name, callable, label, value string }{
		{"nil_url", "addToInstapaper", "url", "nil"},
		{"nil_content", "postToTumblr", "content", "nil"},
		{"ask_content", "postToTumblr", "content", "Ask"},
		{"list_content", "postToTumblr", "content", `["synthetic"]`},
		{"dictionary_content", "postToTumblr", "content", `{"id":"synthetic"}`},
		{"number_content", "postToTumblr", "content", "1"},
		{"unqualified_compose_true", "postToTumblr", "composeInApp", "true"},
		{"compose_number", "postToTumblr", "composeInApp", "1"},
		{"compose_text", "postToTumblr", "composeInApp", `"false"`},
		{"compose_date", "postToTumblr", "composeInApp", "CurrentDate"},
		{"count_text", "getInstapaperBookmarks", "count", `"5"`},
		{"count_bool", "getInstapaperBookmarks", "count", "true"},
		{"count_dictionary", "getInstapaperBookmarks", "count", `{"count":1}`},
		{"count_date", "getInstapaperBookmarks", "count", "CurrentDate"},
		{"invalid_state", "postToTumblr", "state", `"Definitely Not A State"`},
		{"state_case", "postToTumblr", "state", `"post now"`},
	}
	for _, p := range []struct{ callable, label string }{{"getInstapaperBookmarks", "folder"}, {"addToInstapaper", "folder"}, {"postToTumblr", "blog"}, {"postToTumblr", "postType"}, {"postToTumblr", "state"}} {
		cases = append(cases, struct{ name, callable, label, value string }{p.callable + "_" + p.label + "_date", p.callable, p.label, "CurrentDate"})
	}
	for _, legacy := range []bool{true, false} {
		mode := string(MobileCompileModeV2)
		if legacy {
			mode = string(MobileCompileModeLegacy)
		}
		control := compileForMobileMode("postToTumblr(ShortcutInput)\n", "reading/publishing positive control", mode, false)
		if !control.OK || control.PlistBase64 == "" {
			t.Fatal("positive control failed", control.Error)
		}
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				code := readingPublishingTestCall(t, legacy, tc.callable, map[string]string{tc.label: tc.value}) + "\n"
				bad := compileForMobileMode(code, "reading/publishing invalid input", mode, false)
				if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatalf("invalid input escaped boundary: %s %+v", code, bad)
				}
			})
		}
	}
}
func TestAppleBuiltinReadingPublishingOpaqueNativeShapesStayExact(t *testing.T) {
	cases := []struct {
		name, callable, key string
		value               any
	}{
		{"historic_folder_tokens", "getInstapaperBookmarks", "WFInstapaperFolder", trelloTestText("ExtensionInput")},
		{"saved_folder_object", "getInstapaperBookmarks", "WFInstapaperFolder", map[string]any{"id": "opaque-local-only", "future": []any{false, int64(0), ""}}},
		{"historic_add_folder_tokens", "addToInstapaper", "WFInstapaperFolder", trelloTestText("ExtensionInput")},
		{"unknown_read_field", "getInstapaperBookmarks", "FutureReadField", map[string]any{"flag": false, "list": []any{}}},
		{"saved_blog_object", "postToTumblr", "WFBlogName", map[string]any{"id": "opaque-local-only", "future": []any{}}},
		{"historic_type_tokens", "postToTumblr", "WFPostType", trelloTestText("ExtensionInput")},
		{"historic_state_tokens", "postToTumblr", "WFPostState", trelloTestText("ExtensionInput")},
		{"unqualified_platform_compose_true", "postToTumblr", "WFComposeInApp", true},
		{"integer_compose", "postToTumblr", "WFComposeInApp", int64(1)},
		{"invalid_state_wire", "postToTumblr", "WFPostState", "unknown-future-state"},
		{"literal_content", "postToTumblr", "WFInput", "saved literal content"},
		{"unknown_publish_field", "postToTumblr", "FuturePublishField", map[string]any{"empty": []any{}, "flag": false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(readingPublishingTestCall(t, true, tc.callable, nil)+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			a := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			p, ok := a["WFWorkflowActionParameters"].(map[string]any)
			if !ok {
				p = map[string]any{}
				a["WFWorkflowActionParameters"] = p
			}
			p[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "reading-publishing-opaque-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) != 1 || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatalf("unqualified native value reinterpreted: %+v", o.plan)
				}
			}
		})
	}
}
func TestAppleBuiltinReadingPublishingParameterPresence(t *testing.T) {
	for _, d := range readingPublishingTestDefinitions {
		for _, present := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/present_%t", d.name, present), func(t *testing.T) {
				root, err := compileHybridSource(readingPublishingTestCall(t, true, d.name, nil)+"\n", true)
				if err != nil {
					t.Fatal(err)
				}
				a := root["WFWorkflowActions"].([]any)[0].(map[string]any)
				if present {
					a["WFWorkflowActionParameters"] = map[string]any{}
				} else {
					delete(a, "WFWorkflowActionParameters")
				}
				for _, o := range p15NativeImportRoundTrip(t, "reading-publishing-presence-"+d.name, root, plist.XMLFormat, plist.BinaryFormat) {
					got := o.compiled["WFWorkflowActions"].([]any)[0].(map[string]any)
					p, exists := got["WFWorkflowActionParameters"]
					if exists != present || (exists && !plistValuesStrictlyEqual(p, map[string]any{})) {
						t.Fatal("whole parameter dictionary presence changed")
					}
					if o.fidelity == "hybrid" && d.name != "getInstapaperBookmarks" && (o.plan == nil || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
						t.Fatal("missing required value or absent dictionary fabricated")
					}
					if o.fidelity == "hybrid" && d.name == "getInstapaperBookmarks" && (o.plan == nil || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED") {
						t.Fatal("uniquely bound empty lookup lost named import")
					}
				}
			})
		}
	}
}
func TestAppleBuiltinReadingPublishingOpaqueLiteralSelections(t *testing.T) {
	for _, d := range readingPublishingTestDefinitions {
		key := "WFInstapaperFolder"
		if d.name == "postToTumblr" {
			key = "WFBlogName"
		}
		t.Run(d.name, func(t *testing.T) {
			root, err := compileHybridSource(readingPublishingTestCall(t, true, d.name, nil)+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			a := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			p, _ := a["WFWorkflowActionParameters"].(map[string]any)
			if p == nil {
				p = map[string]any{}
				a["WFWorkflowActionParameters"] = p
			}
			p[key] = "opaque {literal} selection"
			for _, o := range p15NativeImportRoundTrip(t, "reading-publishing-opaque-literal", root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED") {
					t.Fatal("opaque literal was not preserved by original RawString route", o.plan)
				}
			}
		})
	}
}
func TestAppleBuiltinReadingPublishingWorkflowReferences(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := `let folder=text("synthetic-folder")
let bookmarks=getInstapaperBookmarks(folder,count:2)
let saved=addToInstapaper(bookmarks,folder:folder)
let post=postToTumblr(saved,blog:folder,postType:"Link",state:"Save as Draft",title:bookmarks)
getVariable(post)
`
			if legacy {
				source = `const folder=text("synthetic-folder")
const bookmarks=getInstapaperBookmarks(folder,2)
const saved=addToInstapaper(bookmarks,folder)
const post=postToTumblr(saved,nil,folder,"Link","Save as Draft",bookmarks)
getVariable(post)
`
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			verify := func(root map[string]any) {
				rows := root["WFWorkflowActions"].([]any)
				ids := []string{"gettext", "instapaper.get", "instapaper.add", "tumblr.post", "getvariable"}
				if !legacy {
					ids = append(ids, "nothing")
				}
				if len(rows) != len(ids) {
					t.Fatal("synthetic or missing workflow action", len(rows))
				}
				params := make([]map[string]any, len(rows))
				for i, row := range rows {
					a := row.(map[string]any)
					if a["WFWorkflowActionIdentifier"] != "is.workflow.actions."+ids[i] {
						t.Fatal("wrong action", i, a)
					}
					params[i], _ = a["WFWorkflowActionParameters"].(map[string]any)
				}
				for _, edge := range []struct {
					consumer, producer int
					key                string
					text               bool
				}{{1, 0, "WFInstapaperFolder", false}, {2, 0, "WFInstapaperFolder", false}, {2, 1, "WFInputURL", true}, {3, 2, "WFInput", false}, {3, 0, "WFBlogName", false}, {3, 1, "WFPostTitle", true}, {4, 3, "WFVariable", false}} {
					carrier, ok := params[edge.consumer][edge.key].(map[string]any)
					if !ok {
						t.Fatal("missing typed carrier", edge)
					}
					value, ok := carrier["Value"].(map[string]any)
					if !ok {
						t.Fatal("missing carrier value", edge)
					}
					ref := value
					if edge.text {
						if carrier["WFSerializationType"] != "WFTextTokenString" || value["string"] != "\ufffc" {
							t.Fatal("text carrier changed", edge, carrier)
						}
						attachments, ok := value["attachmentsByRange"].(map[string]any)
						if !ok || len(attachments) != 1 {
							t.Fatal("exact text attachments missing", edge, carrier)
						}
						ref, ok = attachments["{0, 1}"].(map[string]any)
						if !ok {
							t.Fatal("text source span changed", edge, carrier)
						}
					} else if carrier["WFSerializationType"] != "WFTextTokenAttachment" {
						t.Fatal("attachment carrier changed", edge, carrier)
					}
					id, _ := params[edge.producer]["UUID"].(string)
					if id == "" || ref["Type"] != "ActionOutput" || ref["OutputUUID"] != id {
						t.Fatal("native producer edge changed", edge, ref)
					}
				}
				if _, exists := params[3]["WFComposeInApp"]; exists {
					t.Fatal("omitted compose flag injected")
				}
			}
			verify(root)
			for _, o := range p15NativeImportRoundTrip(t, "reading-publishing-workflow", root, plist.XMLFormat, plist.BinaryFormat) {
				verify(o.compiled)
				if o.fidelity == "hybrid" {
					for _, i := range []int{1, 2, 3} {
						if o.plan == nil || o.plan.Decisions[i].Classification != "NATURAL_VERIFIED" {
							t.Fatal("native referenced workflow lost named import", o.plan)
						}
					}
				}
			}
		})
	}
}
