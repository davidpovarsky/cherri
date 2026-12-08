package main

import (
	"encoding/base64"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/lower"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func TestNextFunctionPreviewReturnAndControlBodies(t *testing.T) {
	var cases = []struct {
		name, source string
		calls        []string
	}{
		{"direct_return", "function helper() -> Text { return text(\"hello\") }\nlet result = helper()\ntext(result)\nwait(9)\n", []string{"text(\"hello\")"}},
		{"binding", "function helper() -> Text { let message = text(\"hello\")\nreturn message }\nlet result = helper()\ntext(result)\nwait(9)\n", []string{"text(\"hello\")"}},
		{"menu", "function helper() -> Void { menu(\"Pick\") { case \"A\" { wait(11) } case \"B\" { wait(12) } } }\nhelper()\nwait(9)\n", []string{"wait(11)", "wait(12)"}},
		{"repeat_for", "function helper() -> Void { repeat 2 { wait(11) }\nfor item in [\"a\", \"b\"] { wait(12)\ntext(item) } }\nhelper()\nwait(9)\n", []string{"wait(11)", "wait(12)"}},
		{"else_if", "function helper() -> Void { if true { wait(11) } else if false { wait(12) } else { wait(13) } }\nhelper()\nwait(9)\n", []string{"wait(11)", "wait(12)", "wait(13)"}},
		{"return_control", "function helper() -> Text { return if true { wait(11)\nyield \"a\" } else { wait(12)\nyield \"b\" } }\nlet result = helper()\ntext(result)\nwait(9)\n", []string{"wait(11)", "wait(12)"}},
		{"unicode_function_name", "function שלום() -> Void { wait(11) }\nשלום()\nwait(9)\n", []string{"wait(11)"}},
		{"two_functions", "function first() -> Void { wait(11) }\nfunction second() -> Void { wait(12)\nfirst() }\nsecond()\nfirst()\nwait(9)\n", []string{"wait(11)", "wait(12)"}},
		{"recursive", "function helper(n: Number) -> Void { wait(11)\nif n > 0 { helper(n - 1) } }\nhelper(2)\nwait(9)\n", []string{"wait(11)"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			nextFunctionPreviewRecord(t, "input", test.source)
			var old = nextFunctionPreviewCompile(t, test.source, 2)
			nextNestedPreviewRequire(t, old, test.source, 2)
			var current = nextFunctionPreviewCompile(t, test.source, 3)
			nextNestedPreviewRequire(t, current, test.source, 3)
			if old.PlistBase64 != current.PlistBase64 {
				t.Fatal("function provenance altered the original compiler graph")
			}
			var found = make(map[string]previewSourceEntry)
			var structuralResultCalls = 0
			var expectsStructuralResult = test.name == "direct_return" || test.name == "binding" || test.name == "return_control"
			for _, entry := range current.PreviewSourceMap.Entries {
				var call = test.source[entry.CallStart:entry.CallEnd]
				if call == "wait(9)" {
					if entry.Function != nil {
						t.Fatal("top-level origin inherited a function owner")
					}
					continue
				}
				// These three fixtures have one ordinary reference-valued call
				// outside the function. V3 now preserves its structural statement,
				// while no scalar inverse or function-body ownership is granted.
				if expectsStructuralResult && call == "text(result)" {
					if entry.Function != nil || len(entry.Parameters) != 0 || entry.Statement == nil ||
						entry.Statement.Start != entry.CallStart || entry.Statement.End != entry.CallEnd ||
						test.source[entry.Statement.Start:entry.Statement.End] != "text(result)" {
						t.Fatal("ordinary result reference lacks exact structural-only provenance")
					}
					var request = nextNestedEditRequest(t, test.source, current, entry.ActionIndex, "WFTextActionText", "\"changed\"", 3)
					if okay, preserved, message := nextNestedEdit(t, request); okay || preserved != test.source || !strings.Contains(message, "read-only") {
						t.Fatal("structural result reference acquired a scalar inverse")
					}
					structuralResultCalls++
					continue
				}
				if entry.Function == nil {
					t.Fatal("function body origin has no explicit owner")
				}
				if _, exists := found[call]; exists {
					t.Fatal("repeated invocation duplicated editable body origin")
				}
				found[call] = entry
			}
			if expectsStructuralResult && structuralResultCalls != 1 {
				t.Fatal("expected exactly one independently editable ordinary result statement")
			}
			if len(found) != len(test.calls) {
				t.Fatalf("body mappings=%d want=%d: %+v", len(found), len(test.calls), found)
			}
			for _, call := range test.calls {
				if _, okay := found[call]; !okay {
					t.Fatalf("missing exact authored call %q", call)
				}
			}
			var entry = found[test.calls[0]]
			var parameter = entry.Parameters[0]
			var expression = "23"
			var nativeValue any = uint64(23)
			if parameter.WireKey == "WFTextActionText" {
				expression = "\"שלום 🍒\""
				nativeValue = "שלום 🍒"
			}
			var request = nextNestedEditRequest(t, test.source, current, entry.ActionIndex, parameter.WireKey, expression, 3)
			var okay, updated, message = nextNestedEdit(t, request)
			if !okay || updated != test.source[:parameter.ArgumentStart]+expression+test.source[parameter.ArgumentEnd:] {
				t.Fatalf("exact function value edit failed: %s", message)
			}
			nextFunctionPreviewRecord(t, "edited-source", updated)
			var rebuilt = nextFunctionPreviewCompile(t, updated, 3)
			nextNestedPreviewRequire(t, rebuilt, updated, 3)
			var beforeBytes, _ = base64.StdEncoding.DecodeString(current.PlistBase64)
			var afterBytes, _ = base64.StdEncoding.DecodeString(rebuilt.PlistBase64)
			var before, _ = decodeShortcutRawMap(beforeBytes)
			var after, _ = decodeShortcutRawMap(afterBytes)
			before["WFWorkflowActions"].([]any)[entry.ActionIndex].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)[parameter.WireKey] = nativeValue
			if !reflect.DeepEqual(before, after) {
				t.Fatal("direct function value edit changed unrelated typed workflow data")
			}
		})
	}
}

func TestNextFunctionPreviewExcludedEmission(t *testing.T) {
	var cases = []struct {
		name, source string
		modules      map[string]string
	}{
		{"copy", "copy repeated { wait(50) }\nfunction helper() -> Void { paste repeated\nwait(11) }\nhelper()\nwait(9)\n", nil},
		{"raw", "function helper() -> Void { native.action(\"is.workflow.actions.delay\", {\"WFDelayTime\":50})\nwait(11) }\nhelper()\nwait(9)\n", nil},
		{"callback", "function helper() -> Void { measure(\"scope\") { wait(50)\nyield 1 }\nwait(11) }\nhelper()\nwait(9)\n", nil},
		{"argument_nested", "function helper() -> Void { text(text(\"hidden\"))\nwait(11) }\nhelper()\nwait(9)\n", nil},
		{"default_call", "function helper(value: Text = text(\"default\")) -> Void { wait(11)\ntext(value) }\nhelper()\nhelper(value: \"given\")\nwait(9)\n", nil},
		{"import", "import \"./foreign.cherri\" as foreign\nfunction helper() -> Void { wait(11)\nforeign.execute() }\nhelper()\nwait(9)\n",
			map[string]string{"./foreign.cherri": "function execute() -> Void { wait(50) }\n"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			nextFunctionPreviewRecord(t, "input", map[string]any{"source": test.source, "modules": test.modules})
			var result = compileForMobileModeWithOptions(test.source, "FunctionExclusions", "v2", false,
				CompileOptions{DeriveUUIDs: true, PreviewSourceMapVersion: 3, VirtualModules: test.modules})
			nextFunctionPreviewRecord(t, "result", result)
			var actions = nextNestedPreviewRequire(t, result, test.source, 3)
			var mapped = make(map[int]bool)
			var calls []string
			for _, entry := range result.PreviewSourceMap.Entries {
				var call = test.source[entry.CallStart:entry.CallEnd]
				calls = append(calls, call)
				if call != "wait(11)" && call != "wait(9)" {
					t.Fatalf("excluded generation path acquired a source origin: %q", call)
				}
				if (call == "wait(11)") != (entry.Function != nil) {
					t.Fatal("wrong function ownership")
				}
				mapped[entry.ActionIndex] = true
			}
			if len(calls) != 2 {
				t.Fatalf("expected only direct body and top-level calls: %q", calls)
			}
			for index := range actions {
				if mapped[index] {
					continue
				}
				var request = nextNestedEditRequest(t, test.source, result, index, "WFDelayTime", "23", 3)
				if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != test.source {
					t.Fatalf("generated/unmapped action %d became editable", index)
				}
			}
		})
	}
}

func TestNextFunctionPreviewVersionAndDocumentBinding(t *testing.T) {
	const text = "function helper() -> Void { wait(11) }\nhelper()\nif true { wait(9) }\n"
	var document = &mobileDocumentContext{DocumentID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Revision: 7, AssetRevision: 4}
	var result = nextNestedPreviewRequest(t, text, 3, "v2", document)
	nextFunctionPreviewRecord(t, "document-response", result)
	nextNestedPreviewRequire(t, result, text, 3)
	var selected *previewSourceEntry
	for index := range result.PreviewSourceMap.Entries {
		if result.PreviewSourceMap.Entries[index].Function != nil {
			selected = &result.PreviewSourceMap.Entries[index]
		}
	}
	if selected == nil || !reflect.DeepEqual(result.Document, document) || !reflect.DeepEqual(result.PreviewSourceMap.Document, document) {
		t.Fatal("JSON document bridge did not bind the version3 source owner")
	}
	var healthy = nextNestedEditRequest(t, text, result, selected.ActionIndex, "WFDelayTime", "23", 3)
	if okay, _, message := nextNestedEdit(t, healthy); !okay {
		t.Fatalf("healthy version3 document edit failed: %s", message)
	}
	for _, version := range []any{nil, 0, 1, 2, 4, -1, "3", 1.5, true} {
		t.Run("edit_version_"+strings.ReplaceAll(strings.TrimSpace(toFunctionTestJSON(version)), "\"", ""), func(t *testing.T) {
			var request = nextNestedEditRequest(t, text, result, selected.ActionIndex, "WFDelayTime", "23", version)
			if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != text {
				t.Fatal("function map accepted missing/incompatible/malformed opt-in")
			}
		})
	}
	for _, mode := range []string{"", "auto", "legacy"} {
		t.Run("compile_mode_"+mode, func(t *testing.T) {
			var bad = nextNestedPreviewRequest(t, text, 3, mode, document)
			if bad.OK || bad.PlistBase64 != "" || bad.PreviewSourceMap != nil || !strings.Contains(bad.Error, "VERSION_INVALID") {
				t.Fatalf("version3 compiled outside explicitV2: %+v", bad)
			}
		})
	}
	var mutations = []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"revision", func(request map[string]any) { var d = *document; d.Revision++; request["document"] = &d }},
		{"asset_revision", func(request map[string]any) { var d = *document; d.AssetRevision++; request["document"] = &d }},
		{"document_id", func(request map[string]any) {
			var d = *document
			d.DocumentID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
			request["document"] = &d
		}},
		{"source", func(request map[string]any) { request["source"] = text + "// changed" }},
		{"plist", func(request map[string]any) {
			request["plistBase64"] = base64.StdEncoding.EncodeToString([]byte("wrong"))
		}},
		{"profile", func(request map[string]any) { request["buildProfile"] = "release" }},
		{"name", func(request map[string]any) { request["name"] = "Different" }},
	}
	for _, test := range mutations {
		t.Run(test.name, func(t *testing.T) {
			var request = nextNestedEditRequest(t, text, result, selected.ActionIndex, "WFDelayTime", "23", 3)
			test.mutate(request)
			if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != request["source"] {
				t.Fatal("stale/corrupt function preview changed source")
			}
		})
	}
}

func toFunctionTestJSON(value any) string {
	var encoded, _ = json.Marshal(value)
	return string(encoded)
}

func TestNextFunctionPreviewForgedOwnersAndRepeatedEmission(t *testing.T) {
	const text = "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\n"
	var result = nextFunctionPreviewCompile(t, text, 3)
	nextNestedPreviewRequire(t, result, text, 3)
	var body = -1
	var top = -1
	for index, entry := range result.PreviewSourceMap.Entries {
		if entry.Function != nil {
			body = index
		} else {
			top = index
		}
	}
	if body < 0 || top < 0 {
		t.Fatal("fixture did not retain body and top-level origins")
	}
	var mutations = []struct {
		name   string
		mutate func(*previewSourceMap)
	}{
		{"missing_owner", func(m *previewSourceMap) { m.Entries[body].Function = nil }},
		{"wrong_name", func(m *previewSourceMap) { m.Entries[body].Function.Name = "other" }},
		{"wrong_start", func(m *previewSourceMap) { m.Entries[body].Function.DeclarationStart++ }},
		{"wrong_end", func(m *previewSourceMap) { m.Entries[body].Function.DeclarationEnd-- }},
		{"out_of_bounds", func(m *previewSourceMap) { m.Entries[body].Function.DeclarationEnd = len(text) + 1 }},
		{"top_level_with_owner", func(m *previewSourceMap) { var owner = *m.Entries[body].Function; m.Entries[top].Function = &owner }},
		{"repeated_call_origin", func(m *previewSourceMap) {
			var topIndex = m.Entries[top].ActionIndex
			m.Entries[top] = m.Entries[body]
			m.Entries[top].ActionIndex = topIndex
		}},
	}
	for _, test := range mutations {
		t.Run(test.name, func(t *testing.T) {
			var encoded, _ = json.Marshal(result.PreviewSourceMap)
			var mapping previewSourceMap
			if err := json.Unmarshal(encoded, &mapping); err != nil {
				t.Fatal(err)
			}
			test.mutate(&mapping)
			mapping.IntegritySHA256 = previewMapIntegrity(mapping)
			var request = nextNestedEditRequest(t, text, result, result.PreviewSourceMap.Entries[body].ActionIndex, "WFDelayTime", "23", 3)
			request["previewSourceMap"] = &mapping
			if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != text {
				t.Fatal("rehashed forged owner or ambiguous origin bypassed the original AST boundary")
			}
		})
	}
	t.Run("compiler_repeated_emission", func(t *testing.T) {
		var parser = syntax.NewParser(source.NewFile("FunctionOrigins.cherri", "FunctionOrigins.cherri", 1, text))
		var program = parser.ParseProgram()
		if len(parser.Errors()) != 0 {
			t.Fatal(parser.Errors())
		}
		var captured = lower.CaptureFunctionVisualSourceOrigins(program)
		var lowering = &lower.Lowerer{}
		var owners = lowering.EnableFunctionVisualSourceOrigins(program, captured)
		var function = program.Declarations[0].(*syntax.FunctionDecl)
		var call = function.Body.Statements[0].(*syntax.ExprStmt).Expr.(*syntax.CallExpr)
		var candidate = previewSourceCandidate{callSpan: call.Span}
		var mapping = *result.PreviewSourceMap
		mapping.Entries = append([]previewSourceEntry(nil), result.PreviewSourceMap.Entries[body])
		var guarded = finalizeFunctionPreviewSourceMap(mapping, []previewSourceCandidate{candidate, candidate}, owners)
		if len(guarded.Entries) != 0 {
			t.Fatal("multiple native emission candidates retained an editable function origin")
		}
		var unique = finalizeFunctionPreviewSourceMap(mapping, []previewSourceCandidate{candidate}, owners)
		if len(unique.Entries) != 1 || unique.Entries[0].Function == nil {
			t.Fatal("single actual declaration/call lost its copied owner")
		}
	})
}

func TestNextFunctionPreviewOldVersionBytesAndMetadata(t *testing.T) {
	const text = "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\n"
	var versions = make(map[int]mobileCompileResponse)
	for _, version := range []int{0, 1, 2, 3} {
		var result = nextFunctionPreviewCompile(t, text, version)
		var expectedVersion = version
		if expectedVersion == 0 {
			expectedVersion = 1
		}
		nextNestedPreviewRequire(t, result, text, expectedVersion)
		versions[version] = result
	}
	for _, version := range []int{0, 1, 2} {
		var result = versions[version]
		if result.PlistBase64 != versions[3].PlistBase64 || len(result.PreviewSourceMap.Entries) != 1 {
			t.Fatal("version3 extension changed original plist or old function-body exclusion")
		}
		var encoded, _ = json.Marshal(result.PreviewSourceMap)
		if strings.Contains(string(encoded), "\"function\"") {
			t.Fatal("old map JSON gained the optional function field")
		}
		var mapping = *result.PreviewSourceMap
		mapping.Entries = append([]previewSourceEntry(nil), mapping.Entries...)
		mapping.Entries[0].Function = &previewSourceFunctionOwner{Name: "helper", DeclarationStart: 0, DeclarationEnd: strings.Index(text, "\nhelper()")}
		mapping.IntegritySHA256 = previewMapIntegrity(mapping)
		var request = nextNestedEditRequest(t, text, result, mapping.Entries[0].ActionIndex, "WFDelayTime", "23", version)
		request["previewSourceMap"] = &mapping
		if okay, preserved, _ := nextNestedEdit(t, request); okay || preserved != text {
			t.Fatal("old-version map accepted new function metadata")
		}
	}
	var omitted, _ = json.Marshal(versions[0].PreviewSourceMap)
	var explicit, _ = json.Marshal(versions[1].PreviewSourceMap)
	if string(omitted) != string(explicit) {
		t.Fatal("default and explicit v1 serialized map bytes diverged")
	}
}
