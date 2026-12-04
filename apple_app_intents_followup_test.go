package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

var appleNativeFollowupNames = map[string]string{
	"com.apple.journal.CreateEntryAudioIntent":   "createJournalAudioEntry",
	"com.apple.shortcuts.GenerateShortcutAction": "generateShortcut",
	"com.apple.shortcuts.StopWorkflowAction":     "stopRunningShortcut",
}

func readAppleNativeFollowupSpecs(t *testing.T) []appleNativeSpec {
	t.Helper()
	files, err := filepath.Glob("testdata/apple-app-intents-native/batch02/*-native.json")
	if err != nil || len(files) != 2 {
		t.Fatalf("follow-up native observations: %v, %v", files, err)
	}
	return readAppleNativeFixtureSpecs(t, files, appleNativeFollowupNames)
}

func appleNativeFollowupPrefix(legacy, macOnly bool) string {
	if !macOnly {
		return ""
	}
	if legacy {
		return "#define mac true\n"
	}
	return "shortcut \"Native Mac action\" {\ntarget: \"macos\"\nminVersion: \"27.0\"\n}\n"
}

func TestAppleNativeAppIntentFollowupCatalog(t *testing.T) {
	loadTestStandardActions()
	schema.ResetDefaultRegistry()
	catalog := buildActionCatalog()
	data, err := os.ReadFile("docs/apple-runtime/macos-27/toolkit-apple-actions.json")
	if err != nil {
		t.Fatal(err)
	}
	var registry struct {
		Actions map[string]struct {
			Identifier          string
			AppIntentIdentifier string
			Classification      string
			Hidden              bool
			Configuration       bool
			OutputTypes         []string
			Parameters          []struct{ Key string }
		}
	}
	if err := json.Unmarshal(data, &registry); err != nil {
		t.Fatal(err)
	}
	for _, spec := range readAppleNativeFollowupSpecs(t) {
		t.Run(spec.Name, func(t *testing.T) {
			definition := actions[spec.Name]
			if definition == nil {
				t.Fatal("canonical action missing")
			}
			setCurrentAction(spec.Name, definition)
			if getFullActionIdentifier() != spec.Native.OuterIdentifier ||
				!reflect.DeepEqual(appIntentDescriptor(definition.appIntent)["AppIntentDescriptor"], spec.Native.Descriptor) {
				t.Fatal("canonical native identity/descriptor differs from observation")
			}
			original, found := registry.Actions[spec.Native.OuterIdentifier]
			if !found || original.Identifier != spec.Native.OuterIdentifier ||
				original.AppIntentIdentifier != spec.Source.AppIntentIdentifier ||
				original.Classification != "apple_link_runnable" || original.Hidden || original.Configuration {
				t.Fatal("action lacks independent public original registry identity")
			}
			if len(definition.parameters) != len(spec.Source.Parameters) ||
				len(definition.parameters) != len(original.Parameters) {
				t.Fatal("parameter count differs from original sources")
			}
			for i, p := range definition.parameters {
				observed := spec.Source.Parameters[i]
				if p.key != observed.Key || p.key != original.Parameters[i].Key ||
					p.optional != observed.Optional || p.defaultValue != nil || p.validType != String {
					t.Fatalf("parameter %s changed native key/optionality/type or invented a default", p.name)
				}
			}
			if spec.Name == "generateShortcut" &&
				(definition.outputType != Variable || !reflect.DeepEqual(original.OutputTypes, []string{"com.apple.shortcuts.WFWorkflowReference"})) {
				t.Fatal("generated shortcut lost its original entity output")
			}
			if spec.Name != "generateShortcut" && definition.outputType != "" {
				t.Fatal("invented an output for a native action without one")
			}
			count := 0
			for _, entry := range catalog {
				if entry.ShortcutIdentifier != spec.Native.OuterIdentifier {
					continue
				}
				count++
				if entry.Name != spec.Name || entry.AppIntent == nil ||
					entry.AppIntent.AppIntentIdentifier != spec.Source.AppIntentIdentifier {
					t.Fatal("canonical catalog contains an alias or missing descriptor")
				}
				if entry.MacOnly != (spec.Name == "stopRunningShortcut") {
					t.Fatal("conservative Mac-only boundary lost")
				}
			}
			if count != 1 {
				t.Fatalf("expected one canonical native identity, got %d", count)
			}
			generated, found := schema.DefaultRegistry().LookupAction(spec.Name)
			if !found || generated.AppleIdentifier != spec.Native.OuterIdentifier ||
				generated.MacOnly != definition.macOnly || !reflect.DeepEqual(generated.PlatformVersions, definition.platformVersions) {
				t.Fatal("original generated schema lost identity or platform facts")
			}
		})
	}
}

func TestAppleNativeAppIntentFollowupNativeStatesAndRoundTrip(t *testing.T) {
	for _, spec := range readAppleNativeFollowupSpecs(t) {
		t.Run(spec.Name, func(t *testing.T) {
			cases := appleNativeCases(t, []appleNativeSpec{spec}, true)
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
					prefix := appleNativeFollowupPrefix(legacy, spec.Name == "stopRunningShortcut")
					source := prefix + appleNativeSource(cases)
					compiled, err := compileBuildProfileFixture(t, source, legacy, BuildProfileRelease)
					if err != nil {
						t.Fatal(err)
					}
					assertAppleNativeCompiledActions(t, cases, compiled)
					if !legacy {
						return
					}
					// Keep the original compiler's authored workflow header, including the
					// macOS boundary. A generic synthetic header loses that source evidence.
					workflow, err := compileLegacySourceToRawMapInMemoryWithProfile(source, BuildProfileRelease)
					if err != nil {
						t.Fatal(err)
					}
					for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
						t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
							raw := buildNativePlistBytes(t, workflow, format)
							doc, err := DecodeNativeShortcutDocument(raw)
							if err != nil {
								t.Fatal(err)
							}
							plan, _, _, _, err := verifyCorpusDualHybridWithPreOverlay(doc, spec.Name+"-native-parameter-composition", true)
							if err != nil {
								t.Fatal(err)
							}
							for _, decision := range plan.Decisions {
								if decision.Classification != "NATURAL_VERIFIED" {
									t.Fatalf("new action did not retain verified named import: %+v", decision)
								}
							}
						})
					}
				})
			}
		})
	}
}

func TestAppleNativeAppIntentFollowupOmissionAndRejection(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			for _, tc := range []struct {
				source, identifier, omitted string
				macOnly                     bool
			}{
				{"generateShortcut(\"Cherri coverage\")\n", "com.apple.shortcuts.GenerateShortcutAction", "answer", false},
				{"stopRunningShortcut()\n", "com.apple.shortcuts.StopWorkflowAction", "runningContextIdentifier", true},
			} {
				compiled, err := compileBuildProfileFixture(t, appleNativeFollowupPrefix(legacy, tc.macOnly)+tc.source, legacy, BuildProfileRelease)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, action := range compiled {
					if action.WFWorkflowActionIdentifier == tc.identifier {
						found = true
						if _, present := action.WFWorkflowActionParameters[tc.omitted]; present {
							t.Fatalf("omission invented a native default for %s", tc.omitted)
						}
					}
				}
				if !found {
					t.Fatal("omission fixture did not emit its intended action")
				}
			}
			for i, call := range []string{
				"generateShortcut()\n", "generateShortcut(17)\n",
				"generateShortcut(\"prompt\", 17)\n", "createJournalAudioEntry(17)\n",
				"stopRunningShortcut(17)\n",
			} {
				t.Run(fmt.Sprintf("invalid=%d", i), func(t *testing.T) {
					if _, err := compileBuildProfileFixture(t, appleNativeFollowupPrefix(legacy, i == 4)+call, legacy, BuildProfileRelease); err == nil {
						t.Fatalf("invalid native parameter call accepted: %s", call)
					}
				})
			}
		})
	}
}

func TestAppleNativeAppIntentFollowupPlatformBoundary(t *testing.T) {
	for _, tc := range []struct {
		call, platform, version string
		valid                   bool
	}{
		{"createJournalAudioEntry()", "ios", "18.0", true},
		{"createJournalAudioEntry()", "ios", "17.0", false},
		{"createJournalAudioEntry()", "macos", "26.0", true},
		{"createJournalAudioEntry()", "macos", "25.0", false},
		{"stopRunningShortcut()", "macos", "27.0", true},
		{"stopRunningShortcut()", "ios", "27.0", false},
	} {
		t.Run(tc.call+"/"+tc.platform+"/"+tc.version, func(t *testing.T) {
			source := fmt.Sprintf("shortcut \"Native platform boundary\" {\ntarget: %q\nminVersion: %q\n}\n%s\n", tc.platform, tc.version, tc.call)
			_, err := compileBuildProfileFixture(t, source, false, BuildProfileRelease)
			if (err == nil) != tc.valid {
				t.Fatalf("native platform decision valid=%t: %v", tc.valid, err)
			}
		})
	}
	for _, mac := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy/mac=%t", mac), func(t *testing.T) {
			_, err := compileBuildProfileFixture(t, fmt.Sprintf("#define mac %t\nstopRunningShortcut()\n", mac), true, BuildProfileRelease)
			if (err == nil) != mac {
				t.Fatalf("legacy Mac-only boundary accepted=%t: %v", err == nil, err)
			}
		})
	}
}

func TestAppleNativeAppIntentFollowupIOSSourceBoundary(t *testing.T) {
	data, err := os.ReadFile("testdata/apple-app-intents-native/batch02/ios-shortcuts-metadata-summary.json")
	if err != nil {
		t.Fatal(err)
	}
	var observation struct {
		ObservationKind   string
		ActionExecution   string
		SimulatorLaunch   string
		Platform          struct{ Name, Version, Build string }
		Source            struct{ BundleIdentifier, MetadataSHA256, InfoPlistSHA256 string }
		ActionIdentifiers []string
	}
	if err := json.Unmarshal(data, &observation); err != nil {
		t.Fatal(err)
	}
	if observation.ObservationKind != "filesystem-app-intents-metadata-summary" ||
		observation.ActionExecution != "NOT_RUN" || observation.SimulatorLaunch != "NOT_PERFORMED" ||
		observation.Platform.Name != "iOS" || observation.Platform.Version != "27.0" ||
		observation.Platform.Build != "24A434" || observation.Source.BundleIdentifier != "com.apple.shortcuts" ||
		observation.Source.MetadataSHA256 != "930413f36e811d0345f4c451ec33085d9f1f849c5773907810a3dde807310889" ||
		observation.Source.InfoPlistSHA256 != "73611c44e93207f30681d8c0e217379a7104091035355fe1e9f3ae44fe9a192d" {
		t.Fatal("iOS source observation changed provenance or evidence boundary")
	}
	ids := map[string]bool{}
	for _, identifier := range observation.ActionIdentifiers {
		if ids[identifier] || identifier == "" {
			t.Fatal("ambiguous iOS source action identity")
		}
		ids[identifier] = true
	}
	if len(ids) != 14 || !ids["GenerateShortcutAction"] || ids["StopWorkflowAction"] {
		t.Fatal("bounded iOS bundle discrepancy changed")
	}
	loadTestStandardActions()
	if !actions["stopRunningShortcut"].macOnly || actions["generateShortcut"].macOnly {
		t.Fatal("conservative platform boundary disagrees with recorded source scope")
	}
}

func TestAppleNativeAppIntentFollowupGeneratedWorkflowReference(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			declaration := "let"
			if legacy {
				declaration = "const"
			}
			source := declaration + " result = generateShortcut(\"Cherri coverage\")\ngetVariable(result)\n"
			compiled, err := compileBuildProfileFixture(t, source, legacy, BuildProfileRelease)
			if err != nil {
				t.Fatal(err)
			}
			var producer any
			foundConsumer := false
			for _, action := range compiled {
				switch action.WFWorkflowActionIdentifier {
				case "com.apple.shortcuts.GenerateShortcutAction":
					producer = action.WFWorkflowActionParameters["UUID"]
				case "is.workflow.actions.getvariable":
					token := debugParamMap(action.WFWorkflowActionParameters["WFVariable"])
					reference := debugParamMap(token["Value"])
					if producer == nil || reference["Type"] != "ActionOutput" || reference["OutputUUID"] != producer {
						t.Fatalf("generated shortcut reference lost its original producer: %v", reference)
					}
					foundConsumer = true
				}
			}
			if !foundConsumer {
				t.Fatal("generated shortcut output was not consumable")
			}
		})
	}
}
