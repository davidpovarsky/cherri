package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func p15DocsSection(t *testing.T, text, name string) string {
	t.Helper()
	header := "### `" + name + "`\n"
	if strings.Count(text, header) != 1 {
		t.Fatalf("expected one section for %s, found %d", name, strings.Count(text, header))
	}
	section := strings.SplitN(text, header, 2)[1]
	if next := strings.Index(section, "\n### "); next >= 0 {
		section = section[:next]
	}
	if next := strings.Index(section, "\n## "); next >= 0 {
		section = section[:next]
	}
	return section
}

func TestP15D01PrimaryParameterContract(t *testing.T) {
	reg := schema.DefaultRegistry()
	var base *schema.ActionSchema
	for _, action := range reg.AllActions() {
		if action.CallableName == "selectPhotos" {
			base = action
			break
		}
	}
	if base == nil {
		t.Fatal("missing selectPhotos control")
	}
	if got := buildSignature(base); got != "selectPhotos(selectMultiple?: Bool = false, types?: Text)" {
		t.Fatalf("optional primary and its typed default disappeared: %s", got)
	}
	copyAction := *base
	copyAction.CallableName = "example"
	copyAction.OutputTypeName = "Void"
	copyAction.Parameters = append(base.Parameters[:0:0], base.Parameters[:1]...)
	copyAction.Parameters[0].ID = "value"
	copyAction.Parameters[0].Label = "value"
	copyAction.PrimaryParameterID = "value"
	for _, tc := range []struct{ kind, value, signature string }{
		{"Number", "0", "example(value?: Number = 0)"},
		{"Number", "-2.5", "example(value?: Number = -2.5)"},
		{"Bool", "false", "example(value?: Bool = false)"},
		{"Text", "", "example(value?: Text = \"\")"},
		{"Text", "two words", "example(value?: Text = \"two words\")"},
	} {
		copyAction.Parameters[0].TypeName = tc.kind
		copyAction.Parameters[0].DefaultValue = schema.StringDefault(tc.value)
		if got := buildSignature(&copyAction); got != tc.signature {
			t.Errorf("%s default %q rendered as %q, want %q", tc.kind, tc.value, got, tc.signature)
		}
	}
	copyAction.Parameters[0].DefaultValue = nil
	if got := buildSignature(&copyAction); got != "example(value?: Text)" {
		t.Fatalf("absent default rendered as present: %s", got)
	}
}

func TestP15D01AllGeneratedSignaturesAndCategories(t *testing.T) {
	reg := schema.DefaultRegistry()
	text := renderReference(reg)
	all := append(reg.AllActions()[:0:0], reg.AllActions()...)
	all = append(all, reg.CompilerMacros()...)
	wantMacros := []string{
		"cache", "debugAssert", "debugClearLogs", "debugExport", "debugExportTrace",
		"debugFinish", "debugLog", "debugLogPrevious", "debugShowLogs", "debugStartTimer",
		"debugStopTimer", "debugTrace", "debugTraceEvent", "measure", "paginate", "paginateSelect", "require",
	}
	var macroNames []string
	for _, macro := range reg.CompilerMacros() {
		macroNames = append(macroNames, macro.CallableName)
	}
	if len(reg.AllActions()) == 0 || strings.Join(macroNames, "\x00") != strings.Join(wantMacros, "\x00") {
		t.Fatalf("catalog/control inventory changed: %d native, macros=%v", len(reg.AllActions()), macroNames)
	}
	nativeNames := map[string]bool{}
	for _, action := range reg.AllActions() {
		if action == nil || action.CallableName == "" || nativeNames[action.CallableName] {
			t.Fatal("native reference inventory contains a nil, unnamed or repeated action")
		}
		nativeNames[action.CallableName] = true
	}
	for _, name := range macroNames {
		if nativeNames[name] {
			t.Fatalf("compiler macro %s is included in the native total", name)
		}
	}
	if strings.Count(text, fmt.Sprintf("**Total Actions:** %d  \n", len(nativeNames))) != 1 {
		t.Fatal("generated native total differs from exact native membership")
	}
	if strings.Count(text, "\n### `") != len(all) {
		t.Fatal("generated headings do not account for every native action and separate macro")
	}
	categories := map[string]int{}
	for _, action := range reg.AllActions() {
		category := action.Module
		if category == "" {
			category = action.Docs.Category
		}
		if category == "" {
			category = "general"
		}
		categories[category]++
	}
	for category, count := range categories {
		toc := fmt.Sprintf("- [%s](#module-%s) (%d actions)\n", strings.Title(category), strings.ToLower(category), count)
		if strings.Count(text, toc) != 1 || strings.Count(text, "## Module: "+strings.Title(category)+"\n") != 1 {
			t.Errorf("category/count mismatch for %s", category)
		}
	}
	for _, action := range all {
		section := p15DocsSection(t, text, action.CallableName)
		start := strings.Index(section, "```cherri\n")
		if start < 0 {
			t.Errorf("%s has no signature", action.CallableName)
			continue
		}
		signature := strings.SplitN(section[start+len("```cherri\n"):], "\n```", 2)[0]
		if !strings.HasPrefix(signature, action.CallableName+"(") {
			t.Errorf("%s signature identity mismatch: %s", action.CallableName, signature)
		}
		for _, parameter := range action.Parameters {
			re := regexp.MustCompile("(?:\\(|, )" + regexp.QuoteMeta(parameter.Label) + "(\\??): " + regexp.QuoteMeta(parameter.TypeName) + "(?:[ ,)=]|$)")
			matches := re.FindAllStringSubmatch(signature, -1)
			if len(matches) != 1 {
				t.Errorf("%s parameter %s/type %s missing or duplicated in %s", action.CallableName, parameter.Label, parameter.TypeName, signature)
				continue
			}
			if (matches[0][1] == "?") != parameter.Optional {
				t.Errorf("%s parameter %s optional=%t, signature=%s", action.CallableName, parameter.Label, parameter.Optional, signature)
			}
			if parameter.DefaultValue != nil {
				// Independently require that this parameter, including a primary,
				// carries a default before the following labelled parameter.
				reDefault := regexp.MustCompile(regexp.QuoteMeta(parameter.Label) + "\\??: " + regexp.QuoteMeta(parameter.TypeName) + " = ")
				if !reDefault.MatchString(signature) {
					t.Errorf("%s parameter %s loses schema default %q", action.CallableName, parameter.Label, *parameter.DefaultValue)
				}
			}
		}
		if action.OutputTypeName != "" && action.OutputTypeName != "Void" && action.OutputTypeName != "Unknown" {
			if !strings.HasSuffix(signature, " -> "+action.OutputTypeName) {
				t.Errorf("%s return type mismatch: %s", action.CallableName, signature)
			}
		}
	}
	// The checked-in reference must be the complete generator output, not just
	// a matching fingerprint header with stale individual signatures.
	path := filepath.Join("..", "..", "docs", "language-v2", "actions-reference.md")
	checked, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(checked) != text {
		t.Fatal("checked-in full reference differs from generated schema output")
	}
}

func TestP15D01ScopedMacroDialectAndBodyContract(t *testing.T) {
	reg := schema.DefaultRegistry()
	text := renderReference(reg)
	for _, obsolete := range []string{
		"Legacy rejects this syntax", "V2 scoped value block",
		"unless a scoped block is required",
	} {
		if strings.Contains(text, obsolete) {
			t.Errorf("obsolete scoped-block claim remains in generated reference: %q", obsolete)
		}
	}
	contracts := []struct {
		name    string
		phrases []string
	}{
		{"measure", []string{
			"Legacy and V2 scoped block with no block parameters.",
			"Evaluate the body exactly once in Debug and Release.",
			"A value body returns its original typed value; a Void body has no result and cannot be bound or consumed.",
			"The signature below illustrates the value form.",
			"Debug records elapsed seconds; Release preserves body effects without timer actions.",
			"this is not a finally or cancellation guarantee.",
			"measure(label: text) { <#body#> } -> AnyContent",
		}},
		{"cache", []string{
			"Scoped block with no block parameters.",
			"Existing v1 scalar/Date and v2 structural archives retain their exact type/scope/TTL identities.",
			"V2 admits source-proven recursive Map<Text,T>/List<T>, Optional<T> and JsonNull with Text/Number/Bool/JsonNull leaves.",
			"Optional presence is independent from false, zero and empty values, including typed None;",
			"private cells are granted by source types, not marker-looking user Maps.",
			"Persistent type identity follows declared source contracts and captured aliases, independently of path-local presence narrowing.",
			"Native List cells and inline Dictionary arrays retain distinct recursive layouts and complete reconstruction checks.",
			"Legacy admits scalar/Date plus homogeneous immutable literal containers with fully inferred leaves,",
			"cannot manufacture Optional/native-cell provenance from coarse array/dictionary types.",
			"Legacy also consumes source-owned paginateSelect results through their authenticated typed carrier;",
			"coarse container types alone grant no selector layout.",
			"File, Date collection leaves, untyped None, unions, Record and unknown native values remain explicit boundaries.",
			"Path-free nonempty Unicode Map keys, captured input, once-only lazy body, ttl0 bypass, post-body expiry, privacy, rollback and policy misses are preserved.",
			"Unsupported runtime keys/leaves skip persistence and return the body value.",
			"Date retains exact epoch-offset reconstruction guards.",
			"Native parser/conversion/storage errors, atomic compare-and-set and native/iPad acceptance remain outside this source implementation.",
			") { <#body#> } -> AnyContent",
		}},
		{"paginate", []string{
			"An optional { page in ... } body receives the immutable native page Dictionary once per validated page",
			"preserves lexical captured writes and must be Void; either zero cap skips it.",
			"either zero cap emits no GET.",
			"Optional itemKey selects a required Dictionary field and itemType determines List<Dictionary>, List<Text>, List<Number> or List<Bool> with native singleton/type guards.",
			"Values keep their original native reference.",
			"Number and Boolean modes fail before any GET when native Boolean and Number witnesses are indistinguishable.",
			"Empty/absent values and standalone nested Lists are not declared lossless result shapes.",
			"Link parsing, HTTP status verification, retry and transport timeout remain separate contracts.",
			"Native runtime acceptance remains required.",
			") [{ input1: Map<Text, AnyContent> in <#body#> }] -> List<Map<Text, AnyContent>>",
		}},
		{"paginateSelect", []string{
			"Legacy and V2 scoped block with one immutable validated item parameter",
			"a required { item in ... yield value } selector.",
			"four traversal modes; either zero cap emits no GET and evaluates no selector.",
			"Each admitted item evaluates the selector exactly once and retains one logical result,",
			"including None, false, zero, empty Text and nested empty Lists.",
			"The result is List<T>, with T inferred from the authored selector;",
			"compiler-owned value cells preserve presence and recursive layout without changing logical element types.",
			"Authored nested loops retain their effects and parameter shadowing;",
			"a selector cannot return from its enclosing invocation or escape its parameter.",
			"ambiguous mixed layouts do not acquire a codec through an annotation.",
			"Arbitrary native, File and escaping-closure conversion require a separate contract.",
			"The optional Void page callback belongs to paginate and is unchanged.",
			"Link parsing, HTTP status verification, retry and transport timeout remain separate contracts.",
			"Native runtime acceptance remains required.",
			") { input1: Map<Text, AnyContent> in <#body#> } -> List<Unknown>",
		}},
	}
	paginate, found := reg.LookupAction("paginate")
	if !found || !paginate.CompilerConstruct || !paginate.ScopedBlock || !paginate.ScopedBlockOptional {
		t.Fatal("paginate must retain its optional compiler-owned page callback")
	}
	selector, found := reg.LookupAction("paginateSelect")
	if !found || !selector.CompilerConstruct || !selector.ScopedBlock || selector.ScopedBlockOptional ||
		selector.BlockSignature == nil || selector.BlockSignature.Invocation != "once-per-selected-item" ||
		selector.BlockSignature.Result != "typed-value" || len(selector.BlockSignature.Inputs) != 1 {
		t.Fatal("paginateSelect must retain its required typed item selector, distinct from the old Void page callback")
	}
	var scopedNames []string
	for _, action := range reg.CompilerMacros() {
		if action.ScopedBlock {
			scopedNames = append(scopedNames, action.CallableName)
		}
	}
	if strings.Join(scopedNames, ",") != "cache,measure,paginate,paginateSelect" {
		t.Fatalf("review dialect/body contracts for changed scoped-macro inventory: %v", scopedNames)
	}
	for _, contract := range contracts {
		t.Run(contract.name, func(t *testing.T) {
			section := p15DocsSection(t, text, contract.name)
			for _, phrase := range contract.phrases {
				if !strings.Contains(section, phrase) {
					t.Errorf("missing reviewed %s contract in generated section: %q", contract.name, phrase)
				}
			}
		})
	}
}

func TestP15D01CheckGateProducesAndRejectsFaults(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "language-docs.exe")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build real generator: %v\n%s", err, out)
	}
	target := filepath.Join(dir, "reference.md")
	if out, err := exec.Command(binary, target).CombinedOutput(); err != nil {
		t.Fatalf("generate actual reference: %v\n%s", err, out)
	}
	healthy, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(binary, "--check", target).CombinedOutput(); err != nil {
		t.Fatalf("healthy complete reference rejected: %v\n%s", err, out)
	}
	mutations := []struct{ name, old, new string }{
		{"optional_primary", "selectPhotos(selectMultiple?: Bool", "selectPhotos(selectMultiple: Bool"},
		{"typed_default", "selectPhotos(selectMultiple?: Bool = false", "selectPhotos(selectMultiple?: Bool = true"},
		{"callable_identity", "### `text`", "### `otherText`"},
		{"wire_key", "`WFSelectMultiplePhotos`", "`WrongWireKey`"},
		{"return_type", " -> Text\n```", " -> Number\n```"},
		{"macro_identity", "### `debugLog`", "### `wrongDebugLog`"},
		{"scoped_dialect", "Legacy and V2 scoped block", "V2-only scoped block"},
		{"scoped_void_result", "a Void body has no result and cannot be bound or consumed", "a Void body returns an invented value"},
		{"block_header", "{ input1: Map<Text, AnyContent> in <#body#> }", "{ <#body#> }"},
		{"block_input_type", "input1: Map<Text, AnyContent> in <#body#>", "input1: Text in <#body#>"},
		{"block_optionality", "[{ input1: Map<Text, AnyContent> in <#body#> }]", "{ input1: Map<Text, AnyContent> in <#body#> }"},
		{"selector_cardinality", "Each admitted item evaluates the selector exactly once and retains one logical result", "A selected item may disappear or run twice"},
		{"selector_dialect", "Legacy and V2 scoped block with one immutable validated item parameter", "V2-only item selector"},
		{"missing_category", "## Module: General", "## Absent: General"},
		{"extra_section", "## Compiler macros", "### `duplicate`\n\n## Compiler macros"},
	}
	for _, mutation := range mutations {
		t.Run(mutation.name, func(t *testing.T) {
			changed := strings.Replace(string(healthy), mutation.old, mutation.new, 1)
			if changed == string(healthy) {
				t.Fatal("mutation did not change the real reference")
			}
			if err := os.WriteFile(target, []byte(changed), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(binary, "--check", target).CombinedOutput()
			if err == nil || !strings.Contains(string(out), "differs from the complete assembled schema") {
				t.Fatalf("rendered drift was not rejected by real CLI: %v\n%s", err, out)
			}
			after, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != changed {
				t.Fatal("--check mutated the caller's reference")
			}
		})
	}
}
