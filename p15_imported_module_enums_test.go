package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/service"
)

const nextModuleEnumDeclaration = "enum Mode { Red = \"wire-red\", Empty = \"\", Unicode = \"שלום 🍒\" }\n"
const nextModuleEnumFunction = "function echo(value:Mode = .Empty)->Text { return value }\n"
const nextModuleEnumAction = "action emit(value:Mode = .Empty)->Text {\nidentifier:\"is.workflow.actions.gettext\"\nbindings:{value:{key:\"WFTextActionText\",codec:\"text\"}}\n}\n"

func nextModuleEnumCompile(t *testing.T, path, source, label string) ([]byte, error) {
	t.Helper()
	raw, err := CompileSourceToPlist(path, source)
	if dir := os.Getenv("CHERRI_NEXT_ENUM_EVIDENCE"); dir != "" {
		name := strings.NewReplacer("/", "__", " ", "_").Replace(t.Name()) + "--" + label
		dest := filepath.Join(dir, name)
		if e := os.MkdirAll(dest, 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(dest, "source.cherri"), []byte(source), 0600); e != nil {
			t.Fatal(e)
		}
		if len(raw) != 0 {
			if e := os.WriteFile(filepath.Join(dest, "output.plist"), raw, 0600); e != nil {
				t.Fatal(e)
			}
		}
		for _, module := range []string{"lib.cherri", "inner.cherri", "other.cherri"} {
			if contents, readErr := os.ReadFile(filepath.Join(filepath.Dir(path), module)); readErr == nil {
				if writeErr := os.WriteFile(filepath.Join(dest, module), contents, 0600); writeErr != nil {
					t.Fatal(writeErr)
				}
			}
		}
		result := map[string]any{"bytes": len(raw), "error": ""}
		if err != nil {
			result["error"] = err.Error()
		}
		b, e := json.MarshalIndent(result, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dest, "result.json"), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	return raw, err
}

// Only actual action-owner UUIDs, typed ActionOutput references and actual
// control-group identities are renamed. No values, scalar types, fields,
// dictionary/list order, output names, omitted parameters or actions disappear.
func nextModuleEnumGraph(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	root, err := decodeShortcutRawMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	actions, ok := root["WFWorkflowActions"].([]any)
	if !ok {
		t.Fatal("actual compiler output has no native action array")
	}
	owners, groups := map[string]string{}, map[string]string{}
	for i, item := range actions {
		action, ok := item.(map[string]any)
		if !ok {
			t.Fatal("non-dictionary native action")
		}
		params, _ := action["WFWorkflowActionParameters"].(map[string]any)
		if id, ok := params["UUID"].(string); ok && id != "" {
			if _, duplicate := owners[id]; duplicate {
				t.Fatal("duplicate native producer UUID")
			}
			owners[id] = fmt.Sprintf("producer-%d", i)
		}
		if id, ok := params["GroupingIdentifier"].(string); ok && id != "" {
			if _, seen := groups[id]; !seen {
				groups[id] = fmt.Sprintf("group-%d", len(groups))
			}
		}
	}
	var refs func(any)
	refs = func(value any) {
		switch value := value.(type) {
		case map[string]any:
			if value["Type"] == "ActionOutput" {
				if id, ok := value["OutputUUID"].(string); ok {
					if mapped, found := owners[id]; found {
						value["OutputUUID"] = mapped
					}
				}
			}
			for _, child := range value {
				refs(child)
			}
		case []any:
			for _, child := range value {
				refs(child)
			}
		}
	}
	refs(root)
	for _, item := range actions {
		params, _ := item.(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
		if id, ok := params["UUID"].(string); ok && owners[id] != "" {
			params["UUID"] = owners[id]
		}
		if id, ok := params["GroupingIdentifier"].(string); ok && groups[id] != "" {
			params["GroupingIdentifier"] = groups[id]
		}
	}
	return root
}

func TestNEXTImportedEnumActualNativeGraphs(t *testing.T) {
	cases := []struct {
		name, main, control, dependency string
		extra                           map[string]string
	}{
		{"qualified", "text(lib.Mode.Red)\n", "text(\"wire-red\")\n", "", nil},
		{"empty_wire", "text(lib.Mode.Empty)\n", "text(\"\")\n", "", nil},
		{"unicode_wire", "text(lib.Mode.Unicode)\n", "text(\"שלום 🍒\")\n", "", nil},
		{"typed_binding", "let value:lib.Mode = .Red\ntext(value)\n", "let value:Text = \"wire-red\"\ntext(value)\n", "", nil},
		{"typed_assignment", "var value:lib.Mode = .Red\nvalue = .Empty\ntext(value)\n", "var value:Text = \"wire-red\"\nvalue = \"\"\ntext(value)\n", "", nil},
		{"function_context", "lib.echo(.Red)\n", "lib.echo(\"wire-red\")\n", nextModuleEnumFunction, nil},
		{"function_qualified", "lib.echo(lib.Mode.Red)\n", "lib.echo(\"wire-red\")\n", nextModuleEnumFunction, nil},
		{"function_named_empty", "lib.echo(value:.Empty)\n", "lib.echo(value:\"\")\n", nextModuleEnumFunction, nil},
		{"action_context", "lib.emit(.Red)\n", "lib.emit(\"wire-red\")\n", nextModuleEnumAction, nil},
		{"action_qualified", "lib.emit(lib.Mode.Unicode)\n", "lib.emit(\"שלום 🍒\")\n", nextModuleEnumAction, nil},
		{"same_module_aliases", "import \"./lib.cherri\" as second\nlib.echo(second.Mode.Red)\n", "import \"./lib.cherri\" as second\nlib.echo(\"wire-red\")\n", nextModuleEnumFunction, nil},
		{"caller_same_name", "enum Mode { Local = \"caller-only\" }\nlib.echo(.Red)\n", "enum Mode { Local = \"caller-only\" }\nlib.echo(\"wire-red\")\n", nextModuleEnumFunction, nil},
		{"uppercase_alias", "import \"./lib.cherri\" as Library\ntext(Library.Mode.Red)\n", "import \"./lib.cherri\" as Library\ntext(\"wire-red\")\n", "", nil},
		{"existing_type_alias", "type Choice = lib.Mode\nlet value:Choice = lib.Mode.Red\ntext(value)\n", "type Choice = Text\nlet value:Choice = \"wire-red\"\ntext(value)\n", "", nil},
		{"transitive_context", "lib.forward(.Red)\n", "lib.forward(\"wire-red\")\n", "import \"./inner.cherri\" as inner\nfunction forward(value:inner.Mode)->Text { return value }\n", map[string]string{"inner.cherri": nextModuleEnumDeclaration}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prefix := "import \"./lib.cherri\" as lib\n"
			files := map[string]string{"main.cherri": prefix + tc.main, "lib.cherri": nextModuleEnumDeclaration + tc.dependency}
			for name, value := range tc.extra {
				files[name] = value
			}
			path, original := p15ModuleProject(t, files)
			if tc.name == "transitive_context" {
				// The independent old-language control spells the same semantic
				// Text parameter directly; the candidate retains its imported enum.
				p15ModuleWrite(t, filepath.Join(filepath.Dir(path), "lib.cherri"), strings.Replace(files["lib.cherri"], "value:inner.Mode", "value:Text", 1))
			}
			control, err := nextModuleEnumCompile(t, path, prefix+tc.control, "literal-control")
			if tc.name == "transitive_context" {
				p15ModuleWrite(t, filepath.Join(filepath.Dir(path), "lib.cherri"), files["lib.cherri"])
			}
			if err != nil {
				t.Fatalf("existing literal control failed: %v", err)
			}
			actual, err := nextModuleEnumCompile(t, path, original, "enum-candidate")
			if err != nil {
				t.Fatalf("exported enum source failed: %v", err)
			}
			expected, observed := nextModuleEnumGraph(t, control), nextModuleEnumGraph(t, actual)
			if !plistValuesStrictlyEqual(expected, observed) {
				t.Fatalf("full native typed graph changed beyond enum literal resolution: %s", firstPlistDiffPath(expected, observed, ""))
			}
			for _, d := range p15CheckModuleService(t, path, original) {
				if d.Severity == analysis.SeverityError {
					t.Fatalf("actual service disagrees with compiler: %+v", d)
				}
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != original {
				t.Fatal("original authored file changed")
			}
		})
	}
}

func TestNEXTImportedEnumDiagnosticsAndIsolation(t *testing.T) {
	cases := []struct {
		name, main, dependency, expected string
		extra                            map[string]string
	}{
		{"unknown_member", "text(lib.Mode.Missing)\n", "", "lib.Mode.Missing", nil},
		{"unknown_enum_export", "text(lib.Absent.Red)\n", "", "lib.Absent.Red", nil},
		{"bare_enum_type", "text(lib.Mode)\n", "", "lib.Mode", nil},
		{"function_raw_domain", "lib.echo(\"wrong-wire\")\n", nextModuleEnumFunction, "\"wrong-wire\"", nil},
		{"function_context_missing", "lib.echo(.Missing)\n", nextModuleEnumFunction, ".Missing", nil},
		{"action_context_missing", "lib.emit(.Missing)\n", nextModuleEnumAction, ".Missing", nil},
		{"distinct_module_same_name_and_wire", "import \"./other.cherri\" as other\nlib.echo(other.Mode.Red)\n", nextModuleEnumFunction, "other.Mode.Red", map[string]string{"other.cherri": nextModuleEnumDeclaration}},
		{"unqualified_export_does_not_leak", "text(Mode.Red)\n", "", "Mode.Red", nil},
		{"local_declaration_is_not_import", "enum Mode { Red = \"wire-red\" }\nlib.echo(Mode.Red)\n", nextModuleEnumFunction, "Mode.Red", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"main.cherri": "import \"./lib.cherri\" as lib\n" + tc.main, "lib.cherri": nextModuleEnumDeclaration + tc.dependency}
			for name, value := range tc.extra {
				files[name] = value
			}
			path, source := p15ModuleProject(t, files)
			raw, err := nextModuleEnumCompile(t, path, source, "rejected")
			if err == nil || len(raw) != 0 || !strings.Contains(err.Error(), "["+analysis.CodeEnumMember+"]") {
				t.Fatalf("invalid module enum did not fail with enum diagnostic and zero bytes: err=%v bytes=%d", err, len(raw))
			}
			if strings.Contains(err.Error(), filepath.Join(filepath.Dir(path), "lib.cherri")) {
				t.Fatal("private absolute imported path leaked")
			}
			found := false
			for _, d := range p15CheckModuleService(t, path, source) {
				if d.Code == analysis.CodeEnumMember && d.Severity == analysis.SeverityError {
					lo, hi := d.Span.Start.ByteOffset, d.Span.End.ByteOffset
					if lo >= 0 && hi <= len(source) && source[lo:hi] == tc.expected {
						found = true
					}
				}
				if strings.Contains(d.Message, filepath.Dir(path)) {
					t.Fatal("private absolute path leaked through service")
				}
			}
			if !found {
				t.Fatalf("missing exact current-file enum diagnostic for %q", tc.expected)
			}
		})
	}
}

func TestNEXTImportedEnumOverlayInvalidation(t *testing.T) {
	path, source := p15ModuleProject(t, map[string]string{
		"main.cherri": "import \"./lib.cherri\" as lib\nlib.echo(.Red)\n",
		"lib.cherri":  nextModuleEnumDeclaration + nextModuleEnumFunction,
	})
	uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
	depURI := (&url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(filepath.Dir(path), "lib.cherri"))}).String()
	svc := service.NewService(nil)
	svc.OpenDocument(uri, 1, source)
	check := func(wantError bool) {
		t.Helper()
		ds, _ := svc.Analyze(uri)
		got := false
		for _, d := range ds {
			if d.Severity == analysis.SeverityError {
				got = true
			}
		}
		if got != wantError {
			t.Fatalf("overlay enum domain error=%v want=%v: %+v", got, wantError, ds)
		}
	}
	check(false)
	svc.OpenDocument(depURI, 1, strings.Replace(nextModuleEnumDeclaration, "Red", "Changed", 1)+nextModuleEnumFunction)
	check(true)
	svc.CloseDocument(depURI)
	check(false)
	svc.OpenDocument(depURI, 2, nextModuleEnumDeclaration+nextModuleEnumFunction)
	check(false)
	svc.OpenDocument(depURI, 3, "enum Mode { Wrong = \"wrong\" }\nfunction echo(value:Mode)->Text{return value}\n")
	check(true)
	svc.CloseDocument(depURI)
	check(false)
}
