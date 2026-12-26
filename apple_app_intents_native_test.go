package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// These observations are original native descriptor and parameter-state output,
// not exported workflows or evidence of action execution. Synthetic workflow
// envelopes below exercise the existing Cherri importer without running actions.
type appleNativeParameterObservation struct {
	Key         string
	HelperClass string
	States      []struct {
		Input      any
		Serialized any
		StateClass string
	}
}
type appleNativeSourceParameter struct {
	Key             string
	Optional        bool
	EnumIdentifier  string
	EnumCases       []string
	DeclaredDefault json.RawMessage
}
type appleNativeSourceAction struct {
	OuterIdentifier      string
	AppIntentIdentifier  string
	Discoverable         bool
	RequiredCapabilities []any
	Parameters           []appleNativeSourceParameter
	Availability         map[string]struct {
		IntroducedVersion string
		ObsoletedVersion  string
	}
}
type appleNativeObservation struct {
	OuterIdentifier string
	DescriptorClass string
	Descriptor      map[string]any
	Parameters      []appleNativeParameterObservation
}
type appleNativeFixture struct {
	ObservationKind           string
	ActionExecution           string
	FullWorkflowSerialization string
	ProbeSHA256               string
	Source                    struct {
		BundleIdentifier string
		MetadataSHA256   string
		InfoPlistSHA256  string
		Actions          []appleNativeSourceAction
	}
	Native []appleNativeObservation
}
type appleNativeSpec struct {
	Name   string
	Source appleNativeSourceAction
	Native appleNativeObservation
}

var appleNativeNamesByOuter = map[string]string{
	"com.apple.iBooksX.BookReaderChangeThemeIntent":       "changeBookAppearance",
	"com.apple.iBooksX.BookReaderNavigatePagesIntent":     "turnBookPage",
	"com.apple.iBooksX.OpenDefaultCollectionIntent":       "openBooksCollection",
	"com.apple.iBooksX.OpenTabBarItemIntent":              "openBooksView",
	"com.apple.iBooksX.SearchBooksIntent":                 "searchBooks",
	"com.apple.calculator.LaunchCalculatorOpenIntent":     "openCalculator",
	"com.apple.mail.UndoSendMessageIntent":                "undoSendMail",
	"com.apple.Notes.ChangeFolderSettingLinkAction":       "changeNotesFolderView",
	"com.apple.Notes.ChangeSettingLinkAction":             "changeNotesSetting",
	"com.apple.Notes.CloseAppLocationLinkAction":          "closeNotesView",
	"com.apple.Notes.CreateFolderLinkAction":              "createNotesFolder",
	"com.apple.Notes.CreateTagLinkAction":                 "createNotesTag",
	"com.apple.Notes.EmphasisLinkAction":                  "emphasizeNotesSelection",
	"com.apple.Notes.OpenAppLocationLinkAction":           "openNotesView",
	"com.apple.Notes.OpenTopLevelFolderLinkAction":        "openNotesTopLevelFolder",
	"com.apple.Notes.SetParagraphStyleLinkAction":         "setNotesParagraphStyle",
	"com.apple.shortcuts.CreateFolderAction":              "createShortcutsFolder",
	"com.apple.shortcuts.CreateWorkflowAction":            "makeShortcut",
	"com.apple.VoiceMemos.ChangeRecordingPlaybackSetting": "changeVoiceMemoPlaybackSetting",
	"com.apple.VoiceMemos.CreateFolder":                   "createVoiceMemosFolder",
	"com.apple.VoiceMemos.SearchRecordings":               "searchVoiceMemos",
}

func readAppleNativeSpecs(t *testing.T) []appleNativeSpec {
	t.Helper()
	files, err := filepath.Glob("testdata/apple-app-intents-native/*-native.json")
	if err != nil || len(files) != 6 {
		t.Fatalf("native observation files: %v, %v", files, err)
	}
	return readAppleNativeFixtureSpecs(t, files, appleNativeNamesByOuter)
}

func readAppleNativeFixtureSpecs(t *testing.T, files []string, namesByOuter map[string]string) []appleNativeSpec {
	t.Helper()
	probe, err := os.ReadFile("tools/shortcut-runtime/probe_app_intent_metadata.py")
	if err != nil {
		t.Fatal(err)
	}
	probeDigest := sha256.Sum256(probe)
	var specs []appleNativeSpec
	seen := map[string]bool{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var fixture appleNativeFixture
		if err := json.Unmarshal(data, &fixture); err != nil {
			t.Fatal(err)
		}
		if fixture.ObservationKind != "native-descriptor-and-parameter-state-serialization" ||
			fixture.ActionExecution != "NOT_RUN" || fixture.FullWorkflowSerialization != "NOT_OBSERVED" {
			t.Fatalf("%s overstates the native evidence boundary", file)
		}
		if fixture.ProbeSHA256 != hex.EncodeToString(probeDigest[:]) {
			t.Fatalf("%s observation probe hash differs from retained source", file)
		}
		for _, digest := range []string{fixture.Source.MetadataSHA256, fixture.Source.InfoPlistSHA256} {
			decoded, err := hex.DecodeString(digest)
			if err != nil || len(decoded) != sha256.Size {
				t.Fatalf("%s invalid source digest %q", file, digest)
			}
		}
		sources := map[string]appleNativeSourceAction{}
		for _, action := range fixture.Source.Actions {
			sources[action.OuterIdentifier] = action
		}
		for _, native := range fixture.Native {
			name, known := namesByOuter[native.OuterIdentifier]
			source, sourced := sources[native.OuterIdentifier]
			if !known || !sourced || seen[native.OuterIdentifier] {
				t.Fatalf("unknown, unsourced or duplicate native observation %s", native.OuterIdentifier)
			}
			if !source.Discoverable || len(source.RequiredCapabilities) != 0 {
				t.Fatalf("unsupported action promoted: %s", native.OuterIdentifier)
			}
			if native.DescriptorClass != "INAppIntentDescriptor" ||
				native.Descriptor["BundleIdentifier"] != fixture.Source.BundleIdentifier ||
				native.Descriptor["AppIntentIdentifier"] != source.AppIntentIdentifier {
				t.Fatalf("original descriptor disagrees with installed metadata: %s", native.OuterIdentifier)
			}
			seen[native.OuterIdentifier] = true
			specs = append(specs, appleNativeSpec{Name: name, Source: source, Native: native})
		}
	}
	if len(specs) != len(namesByOuter) {
		t.Fatalf("native observations: got %d, want %d", len(specs), len(namesByOuter))
	}
	return specs
}

func TestAppleNativeAppIntentCatalog(t *testing.T) {
	loadTestStandardActions()
	catalog := buildActionCatalog()
	for _, spec := range readAppleNativeSpecs(t) {
		t.Run(spec.Name, func(t *testing.T) {
			definition := actions[spec.Name]
			if definition == nil {
				t.Fatal("canonical definition missing")
			}
			setCurrentAction(spec.Name, definition)
			if getFullActionIdentifier() != spec.Native.OuterIdentifier {
				t.Fatal("outer identifier differs from original registry")
			}
			descriptor := appIntentDescriptor(definition.appIntent)["AppIntentDescriptor"]
			if !reflect.DeepEqual(descriptor, spec.Native.Descriptor) {
				t.Fatalf("native descriptor:\ngot %#v\nwant %#v", descriptor, spec.Native.Descriptor)
			}
			declared := map[string]parameterDefinition{}
			for _, parameter := range definition.parameters {
				declared[parameter.key] = parameter
			}
			for _, source := range spec.Source.Parameters {
				parameter, found := declared[source.Key]
				if !found {
					t.Fatalf("native parameter %s missing", source.Key)
				}
				optional := source.Optional || len(source.DeclaredDefault) != 0
				if parameter.optional != optional {
					t.Fatalf("%s optional=%t, native optional/default requires %t", source.Key, parameter.optional, optional)
				}
				if len(source.EnumCases) > 0 {
					if !reflect.DeepEqual(enumerations[parameter.enum], source.EnumCases) {
						t.Fatalf("%s enum case identifiers differ from original metadata", source.Key)
					}
				}
			}
			count := 0
			for _, entry := range catalog {
				if entry.Name != spec.Name {
					continue
				}
				count++
				if entry.ShortcutIdentifier != spec.Native.OuterIdentifier || entry.AppIntent == nil {
					t.Fatal("canonical catalog lost the outer identifier or App Intent facet")
				}
				if entry.AppIntent.TeamIdentifier != spec.Native.Descriptor["TeamIdentifier"] ||
					entry.AppIntent.BundleIdentifier != spec.Native.Descriptor["BundleIdentifier"] ||
					entry.AppIntent.AppIntentIdentifier != spec.Native.Descriptor["AppIntentIdentifier"] ||
					entry.AppIntent.RequiresAppInstallation != nil {
					t.Fatal("catalog descriptor differs from native serialization")
				}
			}
			if count != 1 {
				t.Fatalf("catalog contains %d entries for %s", count, spec.Name)
			}
		})
	}
}

type appleNativeCompileCase struct {
	Name       string
	Outer      string
	Descriptor map[string]any
	Arguments  []any
	Expected   map[string]any
}

func appleNativeCases(t *testing.T, specs []appleNativeSpec, allValues bool) []appleNativeCompileCase {
	t.Helper()
	loadTestStandardActions()
	var result []appleNativeCompileCase
	for _, spec := range specs {
		definition := actions[spec.Name]
		observations := map[string]appleNativeParameterObservation{}
		for _, p := range spec.Native.Parameters {
			observations[p.Key] = p
		}
		base := appleNativeCompileCase{Name: spec.Name, Outer: spec.Native.OuterIdentifier,
			Descriptor: spec.Native.Descriptor, Expected: map[string]any{}}
		for _, p := range definition.parameters {
			if observed, found := observations[p.key]; found {
				if len(observed.States) == 0 {
					t.Fatalf("%s/%s has no native state", spec.Name, p.key)
				}
				base.Arguments = append(base.Arguments, observed.States[0].Input)
				base.Expected[p.key] = observed.States[0].Serialized
			} else {
				// These optional UI booleans are independently recorded in
				// Apple's ToolKit registry and checked in the test below.
				if p.validType != Bool || !p.optional {
					t.Fatalf("%s unsourced parameter %s", spec.Name, p.key)
				}
				base.Arguments = append(base.Arguments, false)
				base.Expected[p.key] = false
			}
		}
		result = append(result, base)
		if !allValues {
			continue
		}
		for i, p := range definition.parameters {
			observed, found := observations[p.key]
			if !found {
				continue
			}
			for _, state := range observed.States[1:] {
				variant := base
				variant.Arguments = append([]any{}, base.Arguments...)
				variant.Arguments[i] = state.Input
				variant.Expected = map[string]any{}
				for key, value := range base.Expected {
					variant.Expected[key] = value
				}
				variant.Expected[p.key] = state.Serialized
				result = append(result, variant)
			}
		}
	}
	return result
}

func appleNativeSource(cases []appleNativeCompileCase) string {
	var source strings.Builder
	for _, item := range cases {
		values := make([]string, len(item.Arguments))
		for i, value := range item.Arguments {
			encoded, err := json.Marshal(value)
			if err != nil {
				panic(err)
			}
			values[i] = string(encoded)
		}
		fmt.Fprintf(&source, "%s(%s)\n", item.Name, strings.Join(values, ", "))
	}
	return source.String()
}

func appleNativeCompiledActions(t *testing.T, cases []appleNativeCompileCase, legacy bool) []ShortcutAction {
	t.Helper()
	resetCompilerStateFully()
	compiled, err := compileBuildProfileFixture(t, appleNativeSource(cases), legacy, BuildProfileRelease)
	if err != nil {
		t.Fatal(err)
	}
	return assertAppleNativeCompiledActions(t, cases, compiled)
}

func assertAppleNativeCompiledActions(t *testing.T, cases []appleNativeCompileCase, compiled []ShortcutAction) []ShortcutAction {
	t.Helper()
	wanted := map[string]bool{}
	for _, item := range cases {
		wanted[item.Outer] = true
	}
	var selected []ShortcutAction
	for _, action := range compiled {
		if wanted[action.WFWorkflowActionIdentifier] {
			selected = append(selected, action)
		}
	}
	if len(selected) != len(cases) {
		t.Fatalf("native action count %d, want %d", len(selected), len(cases))
	}
	seenUUIDs := map[string]bool{}
	for i, action := range selected {
		expected := cases[i]
		if action.WFWorkflowActionIdentifier != expected.Outer {
			t.Fatalf("action %d outer identifier changed", i)
		}
		params := action.WFWorkflowActionParameters
		if !reflect.DeepEqual(params["AppIntentDescriptor"], expected.Descriptor) {
			t.Fatalf("%s native descriptor differs: %#v", expected.Name, params["AppIntentDescriptor"])
		}
		for key, value := range expected.Expected {
			if !reflect.DeepEqual(params[key], value) {
				t.Fatalf("%s/%s native stored state differs: got %#v, want %#v", expected.Name, key, params[key], value)
			}
		}
		uuid, ok := params["UUID"].(string)
		if !ok || uuid == "" || seenUUIDs[uuid] {
			t.Fatalf("%s missing or duplicate compiler-generated action identity", expected.Name)
		}
		seenUUIDs[uuid] = true
	}
	return selected
}

func TestAppleNativeAppIntentCompilationAgainstNativeStates(t *testing.T) {
	cases := appleNativeCases(t, readAppleNativeSpecs(t), true)
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			appleNativeCompiledActions(t, cases, legacy)
		})
	}
}

func TestAppleNativeAppIntentImplicitParametersMatchToolKit(t *testing.T) {
	data, err := os.ReadFile("docs/apple-runtime/macos-27/toolkit-apple-actions.json")
	if err != nil {
		t.Fatal(err)
	}
	var registry struct {
		Actions map[string]struct {
			Identifier     string
			Classification string
			Hidden         bool
			Configuration  bool
			Parameters     []struct {
				Key  string
				Kind string
			}
		}
	}
	if err := json.Unmarshal(data, &registry); err != nil {
		t.Fatal(err)
	}
	byOuter := map[string]map[string]string{}
	eligible := map[string]bool{}
	for _, action := range registry.Actions {
		eligible[action.Identifier] = action.Classification == "apple_link_runnable" && !action.Hidden && !action.Configuration
		byOuter[action.Identifier] = map[string]string{}
		for _, p := range action.Parameters {
			byOuter[action.Identifier][p.Key] = p.Kind
		}
	}
	loadTestStandardActions()
	for _, spec := range readAppleNativeSpecs(t) {
		if !eligible[spec.Native.OuterIdentifier] {
			t.Fatalf("%s outer identifier is not independently registered as a visible runnable Apple Link action", spec.Name)
		}
		var got, want []string
		for _, p := range actions[spec.Name].parameters {
			got = append(got, p.key)
			if p.validType == Bool && byOuter[spec.Native.OuterIdentifier][p.key] != "bool" {
				t.Fatalf("%s/%s is not an observed native boolean", spec.Name, p.key)
			}
		}
		for key := range byOuter[spec.Native.OuterIdentifier] {
			want = append(want, key)
		}
		sort.Strings(got)
		sort.Strings(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s parameter keys differ from original ToolKit: got %v, want %v", spec.Name, got, want)
		}
	}
}

func TestAppleNativeAppIntentDefaultsAndOmission(t *testing.T) {
	const source = "turnBookPage()\nchangeBookAppearance()\ncreateNotesFolder()\nopenCalculator()\nmakeShortcut()\n"
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			compiled, err := compileBuildProfileFixture(t, source, legacy, BuildProfileRelease)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]bool{}
			for _, action := range compiled {
				name := appleNativeNamesByOuter[action.WFWorkflowActionIdentifier]
				p := action.WFWorkflowActionParameters
				seen[name] = true
				var omitted string
				switch name {
				case "turnBookPage":
					omitted = "direction"
				case "changeBookAppearance":
					omitted = "changeOperation"
					if value, present := p["setting"]; present && value != "lightMode" {
						t.Fatalf("Books native theme default changed: %#v", value)
					}
				case "createNotesFolder":
					omitted = "name"
				case "makeShortcut":
					omitted = "name"
					if value, present := p["OpenWhenRun"]; present && value != true {
						t.Fatalf("makeShortcut existing open default changed: %#v", value)
					}
				case "openCalculator":
					if value, present := p["target"]; present && value != "app" {
						t.Fatalf("Calculator default changed: %#v", value)
					}
				}
				if omitted != "" {
					if _, present := p[omitted]; present {
						t.Fatalf("%s invented an omitted native parameter %s", name, omitted)
					}
				}
			}
			for _, name := range []string{"turnBookPage", "changeBookAppearance", "createNotesFolder", "openCalculator", "makeShortcut"} {
				if !seen[name] {
					t.Fatalf("omission case missing: %s", name)
				}
			}
		})
	}
}

func TestAppleNativeAppIntentRejectsUnsupportedArguments(t *testing.T) {
	sources := []string{
		"searchBooks(17)\n",
		"openBooksCollection(\"not-a-native-collection\")\n",
		"changeNotesSetting(\"explode\", \"localAccount\")\n",
		"createNotesTag(\"Cherri\", 17)\n",
		"openNotesView()\n",
		"openBooksView(text(\"home\"))\n",
		"openBooksCollection(text(\"libraryAll\"))\n",
	}
	for _, legacy := range []bool{true, false} {
		for i, source := range sources {
			t.Run(fmt.Sprintf("legacy=%t/case=%d", legacy, i), func(t *testing.T) {
				if _, err := compileBuildProfileFixture(t, source, legacy, BuildProfileRelease); err == nil {
					t.Fatalf("invalid App Intent call accepted: %s", source)
				}
			})
		}
	}
}

func TestAppleNativeAppIntentLosslessRoundTrip(t *testing.T) {
	cases := appleNativeCases(t, readAppleNativeSpecs(t), false)
	compiled := appleNativeCompiledActions(t, cases, true)
	var raw []any
	for _, action := range compiled {
		raw = append(raw, map[string]any{
			"WFWorkflowActionIdentifier": action.WFWorkflowActionIdentifier,
			"WFWorkflowActionParameters": action.WFWorkflowActionParameters,
		})
	}
	for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
		t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
			doc, _ := semBuildDocFromActions(t, raw, format)
			plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "native-app-intent-parameter-composition", true)
			if err != nil {
				t.Fatal(err)
			}
			for i, decision := range plan.Decisions {
				if decision.Classification != "NATURAL_VERIFIED" {
					t.Errorf("%s did not retain a verified named import: %+v", cases[i].Name, decision)
				}
			}
		})
	}
}

func TestAppleNativeAppIntentColdStart(t *testing.T) {
	// An earlier Legacy parse marks shared definitions and can hide missing
	// built-in flags in the canonical registry on the first v2 compilation.
	cmd := exec.Command(os.Args[0], "-test.run=^TestAppleNativeAppIntentPlatformAvailability$", "-test.v")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: TestAppleNativeAppIntentPlatformAvailability ") {
		t.Fatalf("cold platform availability: %v\n%s", err, out)
	}
}

func TestAppleNativeAppIntentPlatformAvailability(t *testing.T) {
	loadTestStandardActions()
	schema.ResetDefaultRegistry()
	catalog := buildActionCatalog()
	for _, spec := range readAppleNativeSpecs(t) {
		want := map[string]schema.PlatformVersionBounds{}
		for native, platform := range map[string]string{
			"LNPlatformNameIOS":      "ios",
			"LNPlatformNameMACOS":    "macos",
			"LNPlatformNameVISIONOS": "visionos",
		} {
			if bound, ok := spec.Source.Availability[native]; ok && bound.IntroducedVersion != "" && bound.IntroducedVersion != "*" {
				want[platform] = schema.PlatformVersionBounds{MinVersion: bound.IntroducedVersion}
			}
		}
		if len(want) == 0 {
			continue // Wildcard availability does not establish a numerical bound.
		}
		if !reflect.DeepEqual(actions[spec.Name].platformVersions, want) {
			t.Fatalf("%s platform facts differ from native metadata", spec.Name)
		}
		for _, entry := range catalog {
			if entry.Name == spec.Name && !reflect.DeepEqual(entry.PlatformVersions, want) {
				t.Fatalf("%s catalog lost native platform facts", spec.Name)
			}
		}
		generated, ok := schema.DefaultRegistry().LookupAction(spec.Name)
		if !ok || !reflect.DeepEqual(generated.PlatformVersions, want) {
			t.Fatalf("%s generated schema lost native platform facts", spec.Name)
		}
	}
	for _, tc := range []struct {
		call, platform, minimum string
		valid                   bool
	}{
		{`openNotesView("folderList")`, "macos", "13.0", true},
		{`openNotesView("folderList")`, "macos", "12.0", false},
		{`openNotesView("folderList")`, "ios", "16.0", true},
		{`openNotesView("folderList")`, "ios", "15.0", false},
		{`emphasizeNotesSelection("pink")`, "macos", "15.0", true},
		{`emphasizeNotesSelection("pink")`, "macos", "14.0", false},
		{`emphasizeNotesSelection("pink")`, "ios", "18.0", true},
		{`emphasizeNotesSelection("pink")`, "ios", "17.0", false},
	} {
		t.Run(fmt.Sprintf("%s/%s/%s", tc.call, tc.platform, tc.minimum), func(t *testing.T) {
			source := fmt.Sprintf("shortcut \"Native availability\" {\ntarget: %q\nminVersion: %q\n}\n%s\n", tc.platform, tc.minimum, tc.call)
			_, err := compileBuildProfileFixture(t, source, false, BuildProfileRelease)
			if (err == nil) != tc.valid {
				t.Fatalf("native availability decision valid=%t: %v", tc.valid, err)
			}
		})
	}
}

func TestAppleNativeAppIntentDynamicOptionsPreserveUnknownState(t *testing.T) {
	var selected []appleNativeCompileCase
	for _, c := range appleNativeCases(t, readAppleNativeSpecs(t), false) {
		if c.Name == "openBooksCollection" || c.Name == "openBooksView" {
			selected = append(selected, c)
		}
	}
	compiled := appleNativeCompiledActions(t, selected, true)
	for _, action := range compiled {
		for _, mutation := range []string{"unknown-key", "different-value", "unobserved-scalar", "unknown-option", "wrong-type", "array-value", "other-key"} {
			t.Run(action.WFWorkflowActionIdentifier+"/"+mutation, func(t *testing.T) {
				// These deliberately altered states are negative importer inputs,
				// not observations attributed to Apple.
				params := map[string]any{}
				for key, value := range action.WFWorkflowActionParameters {
					params[key] = value
				}
				target := map[string]any{}
				for key, value := range params["target"].(map[string]any) {
					target[key] = value
				}
				switch mutation {
				case "unknown-key":
					target["futureField"] = "retain verbatim"
				case "different-value":
					target["value"] = "not-the-identifier"
				case "unobserved-scalar":
					params["target"] = target["identifier"]
				case "wrong-type":
					target["identifier"] = 7
					target["value"] = 7
				case "array-value":
					target["value"] = []any{target["identifier"]}
				case "other-key":
					params["name"] = target
				case "unknown-option":
					target["identifier"] = "future-native-option"
					target["value"] = "future-native-option"
				}
				if mutation != "unobserved-scalar" {
					params["target"] = target
				}
				doc, _ := semBuildDocFromActions(t, []any{map[string]any{
					"WFWorkflowActionIdentifier": action.WFWorkflowActionIdentifier,
					"WFWorkflowActionParameters": params,
				}}, plist.XMLFormat)
				plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "negative-books-dynamic-option-"+mutation, true)
				if err != nil {
					t.Fatal(err)
				}
				if len(plan.Decisions) != 1 || plan.Decisions[0].Classification == "NATURAL_VERIFIED" {
					t.Fatal("unknown native parameter shape was silently normalized into a named action")
				}
			})
		}
	}
}

func TestAppleNativeAppIntentBooksRejectAsk(t *testing.T) {
	for _, name := range []string{"openBooksCollection", "openBooksView"} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy=%t", name, legacy), func(t *testing.T) {
				_, err := compileBuildProfileFixture(t, name+"(Ask)\n", legacy, BuildProfileRelease)
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), "literal") {
					t.Fatalf("Ask should be rejected as a nonliteral Books option, without a serializer panic: %v", err)
				}
			})
		}
	}
}

func TestAppleNativeAppIntentDynamicOptionPredicateBoundary(t *testing.T) {
	loadTestStandardActions()
	for _, spec := range readAppleNativeSpecs(t) {
		if spec.Name != "openBooksCollection" && spec.Name != "openBooksView" {
			continue
		}
		value := spec.Native.Parameters[0].States[0].Serialized
		if !isAppleBooksDynamicTargetState(spec.Native.OuterIdentifier, "target", value) {
			t.Fatalf("%s original native option rejected", spec.Name)
		}
		for _, tc := range []struct {
			name, identifier, key string
			value                 any
		}{
			{"other-action", "com.apple.Notes.OpenAppLocationLinkAction", "target", value},
			{"other-key", spec.Native.OuterIdentifier, "name", value},
			{"wrong-type", spec.Native.OuterIdentifier, "target", map[string]any{"value": 7, "identifier": 7}},
			{"array-value", spec.Native.OuterIdentifier, "target", map[string]any{"value": []any{"home"}, "identifier": "home"}},
			{"extra-key", spec.Native.OuterIdentifier, "target", map[string]any{"value": "home", "identifier": "home", "future": true}},
			{"unknown-enum", spec.Native.OuterIdentifier, "target", map[string]any{"value": "future-native-option", "identifier": "future-native-option"}},
		} {
			t.Run(spec.Name+"/"+tc.name, func(t *testing.T) {
				if isAppleBooksDynamicTargetState(tc.identifier, tc.key, tc.value) {
					t.Fatal("Books native-option predicate broadened beyond observed shape and action scope")
				}
			})
		}
	}
}

func TestAppleNativeAppIntentDynamicOptionsDoNotReinterpretOtherActions(t *testing.T) {
	var selected []appleNativeCompileCase
	for _, c := range appleNativeCases(t, readAppleNativeSpecs(t), false) {
		if c.Name == "openNotesView" {
			selected = append(selected, c)
		}
	}
	compiled := appleNativeCompiledActions(t, selected, true)
	if len(compiled) != 1 {
		t.Fatal("missing original Notes comparison action")
	}
	params := compiled[0].WFWorkflowActionParameters
	// Notes has a real enum with the same wire key, but its original native
	// state is a scalar. A Books-style dictionary here must remain verbatim.
	value := params["target"]
	params["target"] = map[string]any{"value": value, "identifier": value}
	doc, _ := semBuildDocFromActions(t, []any{map[string]any{
		"WFWorkflowActionIdentifier": compiled[0].WFWorkflowActionIdentifier,
		"WFWorkflowActionParameters": params,
	}}, plist.XMLFormat)
	plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, "negative-unrelated-notes-target", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Decisions) != 1 || plan.Decisions[0].Classification == "NATURAL_VERIFIED" {
		t.Fatal("Books dynamic option decoding leaked into an unrelated native action")
	}
}
