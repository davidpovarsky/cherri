package main

import (
	"context"
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// These are file-only synthetic parser controls. The three names are the actual
// additive QA inputs; their fixture bodies are synthetic and never compiled.
// No provider, Python, Git, Xcode, signing, device or native test is invoked.
func completeNativeInventoryTestAdditionalSource(added int) map[string][]byte {
	names := []string{
		"UITests/FreshTriggerFixtureAdmissionUITests.swift",
		"UITests/FreshTriggerFixtureProfile.swift",
		"UITests/FreshTriggerFixtureProfileTests.swift",
	}
	switch added {
	case 0:
		names = nil
	case 3:
	case 4:
		names = append(names, "UITests/InventoryGrowthControl.swift")
	default:
		panic("synthetic inventory count must be 0, 3 or 4")
	}
	out := map[string][]byte{}
	for _, name := range names {
		out[completeNativeBuildProject+name] = []byte("// synthetic project inventory control: " + name + "\n")
	}
	return out
}

func TestCompleteNativeBuildCurrentProjectInventory(t *testing.T) {
	cases := []struct {
		name, fault, code string
		added             int
	}{
		{"historical_complete29", "positive", "", 0},
		{"current_complete32", "positive", "", 3},
		{"future_complete33", "positive", "", 4},
		{"current_stale29", "project_stale_count", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"current_wrong_count", "wrong_project_count", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"boolean_count", "project_boolean_count", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"fractional_count", "project_fractional_count", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"omitted_added_input", "project_missing_plan_input", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"unselected_added_input", "project_extra_plan_input", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"same_count_substitution", "project_replaced_plan_input", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"changed_project_pin", "project_changed_plan_pin", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"missing_project_spec", "project_manifest_missing", "BUILD_ALL29_PROJECT_INPUTS", 3},
		{"missing_compiled_input", "compiled_inputs_missing", "BUILD_COMPILED_INPUTS", 3},
		{"changed_copied_input", "copied_input_changed", "BUILD_COPIED_PROJECT_SOURCE", 3},
		{"changed_before_source", "source_before_changed_file", "SOURCE", 3},
		{"changed_after_source", "source_after_changed_file", "SOURCE", 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			extra := completeNativeInventoryTestAdditionalSource(c.added)
			f := completeNativeBuildTestFixtureNew(t, "full_project/"+c.fault, 0, extra)
			got, err := f.observe(context.Background())
			if c.code != "" {
				if err == nil || !strings.Contains(err.Error(), c.code) {
					t.Fatalf("incomplete or changed current project admitted: %s: %v", c.name, err)
				}
				return
			}
			if err != nil || got == nil {
				t.Fatal("complete source-derived inventory rejected", c.name, err)
			}
			expected := append([]string{}, completeNativeBuildTestProjectNames...)
			for name := range extra {
				expected = append(expected, name)
			}
			sort.Strings(expected)
			if len(expected) != 29+c.added {
				t.Fatal("independent synthetic path inventory changed")
			}
			count, okay := finalProvenanceNumber(got.Result, "projectInputCount")
			projects := finalProvenanceObject(got.Plan, "projectInputs")
			if !okay || count != int64(len(expected)) || len(projects) != len(expected) ||
				!finalProvenanceBool(got.Result, "testsExecuted", false) ||
				!finalProvenanceBool(got.Result, "nativeInvocation", false) {
				t.Fatal("full source count or truthful build-only scope lost")
			}
			for _, name := range expected {
				if !reflect.DeepEqual(projects[name], f.authority.Files[name]) {
					t.Fatal("project input differs from independent full authority", name)
				}
			}
			for _, value := range finalProvenanceArray(got.Result, "processes") {
				row := value.(map[string]any)
				label := finalProvenanceString(row, "label")
				if label != "managed-plan" && label != "xcodebuild" {
					continue
				}
				argv, valid := completeNativeStringArray(row["argv"])
				if !valid {
					t.Fatal("source-derived command argv is not a string array")
				}
				dependencies := []string{}
				for i := 0; i < len(argv); i++ {
					if argv[i] == "--dependency-file" {
						if i+1 >= len(argv) {
							t.Fatal("missing command dependency value")
						}
						i++
						dependencies = append(dependencies, argv[i])
					}
				}
				wanted := []string{}
				for _, name := range expected {
					wanted = append(wanted, path.Join(got.Root, "project-inputs", strings.TrimPrefix(name, completeNativeBuildProject)))
				}
				if !reflect.DeepEqual(dependencies, wanted) {
					t.Fatal("managed/build command omitted or reordered a full project input", label)
				}
			}
		})
	}
}

func TestCompleteNativeCaseCurrentProjectInventory(t *testing.T) {
	cases := []struct {
		name   string
		added  int
		code   string
		change func(map[string]any)
	}{
		{"current_complete32", 3, "", nil},
		{"future_complete33", 4, "", nil},
		{"stale29", 3, "CASE_BUILD_RESULT_ORIGINAL", func(v map[string]any) { v["projectInputCount"] = 29 }},
		{"overclaimed33", 3, "CASE_BUILD_RESULT_ORIGINAL", func(v map[string]any) { v["projectInputCount"] = 33 }},
		{"zero_count", 3, "CASE_BUILD_RESULT_ORIGINAL", func(v map[string]any) { v["projectInputCount"] = 0 }},
		{"boolean_count", 3, "CASE_BUILD_RESULT_ORIGINAL", func(v map[string]any) { v["projectInputCount"] = true }},
		{"fractional_count", 3, "CASE_BUILD_RESULT_ORIGINAL", func(v map[string]any) { v["projectInputCount"] = 32.5 }},
		{"missing_added_input", 3, "CASE_RETAINED_BUILD_BINDING", func(v map[string]any) {
			delete(finalProvenanceObject(v, "projectInputs"), completeNativeBuildProject+"UITests/FreshTriggerFixtureProfile.swift")
		}},
		{"same_count_substitution", 3, "CASE_RETAINED_BUILD_BINDING", func(v map[string]any) {
			inputs := finalProvenanceObject(v, "projectInputs")
			old := completeNativeBuildProject + "UITests/FreshTriggerFixtureProfile.swift"
			row := inputs[old]
			delete(inputs, old)
			inputs[completeNativeBuildProject+"UITests/Unselected.swift"] = row
		}},
	}
	for _, kind := range []string{"case", "dedicated53"} {
		for _, c := range cases {
			t.Run(fmt.Sprintf("%s/%s", kind, c.name), func(t *testing.T) {
				mutate := func(d *completeNativeCaseTestDraft) {
					if c.change != nil {
						value := d.Object(t, "runtime/build-binding.original.json")
						c.change(value)
						d.SetObject(t, "runtime/build-binding.original.json", value)
					}
				}
				f := completeNativeCaseTestFixtureNew(t, kind, "full_project/positive", c.added, mutate)
				got, err := f.observe(context.Background())
				if c.code != "" {
					if err == nil || !strings.Contains(err.Error(), c.code) {
						t.Fatal("changed build binding admitted", kind, c.name, err)
					}
					return
				}
				if err != nil || got == nil || got.Kind != kind {
					t.Fatal("exact current build/case chain rejected", kind, c.name, err)
				}
				count, okay := finalProvenanceNumber(f.build.Result, "projectInputCount")
				if !okay || count != int64(29+c.added) ||
					len(finalProvenanceObject(f.build.Plan, "projectInputs")) != 29+c.added ||
					!finalProvenanceBool(got.Result, "formalAcceptanceGranted", false) ||
					!finalProvenanceBool(got.Result, "semanticReplayExecuted", false) {
					t.Fatal("source-derived prior build count or non-acceptance scope lost")
				}
			})
		}
	}
}
