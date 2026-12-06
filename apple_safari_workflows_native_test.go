package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

type appleSafariTestField struct {
	Key       string
	Optional  bool
	ValueType map[string]any
}
type appleSafariTestSource struct {
	OuterIdentifier string
	Parameters      []appleSafariTestField
	Raw             struct {
		Identifier           string
		IsDiscoverable       bool
		VisibilityMetadata   struct{ IsDiscoverable, AssistantOnly bool }
		RequiredCapabilities []any
		OutputType           any
	}
}
type appleSafariTestEvidence struct {
	Native                     []appleMapsObservedAction
	SourceActions              []appleSafariTestSource
	NativeStateValidityQueried bool
}
type appleSafariTestSpec struct {
	name, intent string
}

var appleSafariTestSpecs = []appleSafariTestSpec{
	{"bookmarkSafariTab", "BookmarkTabIntent"},
	{"bookmarkSafariURL", "BookmarkURLIntent"},
	{"closeSafariTab", "CloseTab"},
	{"closeSafariView", "CloseView"},
	{"closeSafariWindows", "CloseWindowsIntent"},
	{"addSafariBookmark", "CreateNewBookmark"},
	{"createSafariTab", "CreateNewTab"},
	{"createSafariTabGroup", "CreateNewTabGroup"},
	{"createSafariWindow", "CreateNewWindow"},
	{"createSafariReadingListItem", "CreateReadingListItem"},
	{"deleteSafariBookmarks", "DeleteBookmarks"},
	{"deleteSafariTabGroups", "DeleteTabGroups"},
	{"findInSafariPage", "FindOnPage"},
	{"loadURLInSafariTab", "LoadURLInTab"},
	{"moveSafariTabsToGroup", "MoveTabsToTabGroup"},
	{"moveSafariTabsToWindow", "MoveTabsToWindowIntent"},
	{"openSafariBookmark", "OpenBookmark"},
	{"openSafariReadingListItem", "OpenReadingListItem"},
	{"openSafariTab", "OpenTab"},
	{"openSafariTabGroup", "OpenTabGroup"},
	{"openSafariView", "OpenView"},
	{"searchSafariWebsite", "QuickWebsiteSearchIntent"},
	{"searchSafariTabs", "SearchTabs"},
	{"showSafariWindow", "ShowWindowIntent"},
}

func appleSafariTestOriginal(t *testing.T) appleSafariTestEvidence {
	t.Helper()
	var evidence appleSafariTestEvidence
	raw := contentDeliveryPinned(t, "testdata/apple-safari-workflows-native/metadata.json", "e0a11dc764c96f2512b9c445bac760eaa887632aa906abbe5cfc1406602465fe")
	if err := json.Unmarshal(raw, &evidence); err != nil {
		t.Fatal(err)
	}
	if len(evidence.Native) != 24 || len(evidence.SourceActions) != 24 || evidence.NativeStateValidityQueried {
		t.Fatal("original bounded metadata scope changed")
	}
	return evidence
}
func appleSafariTestOriginalAction(t *testing.T, spec appleSafariTestSpec) (appleMapsObservedAction, appleSafariTestSource) {
	t.Helper()
	evidence := appleSafariTestOriginal(t)
	var native appleMapsObservedAction
	var source appleSafariTestSource
	for _, x := range evidence.Native {
		if x.OuterIdentifier == "com.apple.Safari."+spec.intent {
			native = x
		}
	}
	for _, x := range evidence.SourceActions {
		if x.OuterIdentifier == "com.apple.Safari."+spec.intent {
			source = x
		}
	}
	if native.OuterIdentifier == "" || source.OuterIdentifier == "" || native.DescriptorClass != "INAppIntentDescriptor" || native.Descriptor["AppIntentIdentifier"] != spec.intent || native.Descriptor["BundleIdentifier"] != "com.apple.Safari" {
		t.Fatal("missing original Safari identity", spec)
	}
	return native, source
}
func appleSafariTestProfile(t *testing.T, field appleSafariTestField) string {
	t.Helper()
	for key, profile := range map[string]string{"entity": "entity", "array": "array", "linkEnumeration": "view", "searchCriteria": "criteria"} {
		if _, ok := field.ValueType[key]; ok {
			return profile
		}
	}
	primitive, ok := field.ValueType["primitive"].(map[string]any)
	if !ok {
		t.Fatal("unobserved native value type", field)
		return ""
	}
	wrapper := primitive["wrapper"].(map[string]any)
	switch wrapper["typeIdentifier"] {
	case float64(0):
		return "text"
	case float64(1):
		return "bool"
	case float64(11):
		return "url"
	default:
		t.Fatal("unobserved primitive", field)
		return ""
	}
}
func appleSafariTestCall(t *testing.T, spec appleSafariTestSpec, legacy bool, values map[string]string) string {
	t.Helper()
	_, source := appleSafariTestOriginalAction(t, spec)
	last := -1
	for i, p := range source.Parameters {
		if _, ok := values[p.Key]; ok || !p.Optional {
			last = i
		}
	}
	var args []string
	for i, p := range source.Parameters {
		value, present := values[p.Key]
		if !present && !p.Optional {
			value = "ShortcutInput"
			switch appleSafariTestProfile(t, p) {
			case "text":
				value = strconv.Quote("Cherri coverage")
			case "view":
				value = strconv.Quote("bookmarks")
			case "bool":
				value = "false"
			}
			present = true
		}
		if legacy {
			if i > last {
				break
			}
			if !present {
				value = "nil"
			}
			args = append(args, value)
		} else if present {
			if i > 0 {
				value = p.Key + ": " + value
			}
			args = append(args, value)
		}
	}
	return spec.name + "(" + strings.Join(args, ", ") + ")"
}
func appleSafariTestExpected(t *testing.T, spec appleSafariTestSpec, overrides map[string]any) map[string]any {
	t.Helper()
	native, source := appleSafariTestOriginalAction(t, spec)
	want := map[string]any{"AppIntentDescriptor": native.Descriptor}
	for _, p := range source.Parameters {
		if p.Optional {
			continue
		}
		switch appleSafariTestProfile(t, p) {
		case "text":
			want[p.Key] = appleMapsOriginalLiteral(t, native, p.Key, "Cherri coverage")
		case "view":
			want[p.Key] = appleMapsOriginalLiteral(t, native, p.Key, "bookmarks")
		case "url", "criteria":
			want[p.Key] = trelloTestText("ExtensionInput")
		case "bool":
			want[p.Key] = false
		default:
			want[p.Key] = trelloTestAttachment("ExtensionInput")
		}
	}
	for key, value := range overrides {
		if value == nil {
			delete(want, key)
		} else {
			want[key] = value
		}
	}
	return want
}
func appleSafariTestCompile(t *testing.T, spec appleSafariTestSpec, legacy bool, values map[string]string, wire map[string]any) map[string]any {
	t.Helper()
	root, err := compileHybridSource(appleSafariTestCall(t, spec, legacy, values)+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.Safari." + spec.intent, explicit: appleSafariTestExpected(t, spec, wire)}, legacy); err != nil {
		t.Fatal(err)
	}
	return root
}
func appleSafariTestRoundTrip(t *testing.T, spec appleSafariTestSpec, root map[string]any, requireNatural bool) {
	t.Helper()
	for _, o := range p15NativeImportRoundTrip(t, "safari-"+spec.name, root, plist.XMLFormat, plist.BinaryFormat) {
		index, _ := appleMapsTestAction(t, o.compiled, "com.apple.Safari."+spec.intent)
		if requireNatural && o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, spec.name+"(")) {
			t.Fatalf("qualified Safari action lost natural strict import: %+v\n%s", o.plan, o.source)
		}
	}
}

func TestAppleSafariWorkflowsNamedAuthoring(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		for _, spec := range appleSafariTestSpecs {
			t.Run(fmt.Sprintf("%s/legacy_%t", spec.name, legacy), func(t *testing.T) {
				appleSafariTestCompile(t, spec, legacy, nil, nil)
			})
		}
	}
}
func TestAppleSafariWorkflowsCatalogMetadata(t *testing.T) {
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range appleSafariTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			native, source := appleSafariTestOriginalAction(t, spec)
			got, ok := catalog[spec.name]
			typed, typedOK := schema.DefaultRegistry().LookupAction(spec.name)
			if !ok || !typedOK || got.ShortcutIdentifier != "com.apple.Safari."+spec.intent || typed.AppleIdentifier != got.ShortcutIdentifier || got.AppIntent == nil || typed.AppIntent == nil || got.AppIntent.BundleIdentifier != "com.apple.Safari" || got.AppIntent.AppIntentIdentifier != spec.intent || got.AppIntent.Name != native.Descriptor["Name"] || got.AppIntent.TeamIdentifier != native.Descriptor["TeamIdentifier"] {
				t.Fatal("original native identity/catalog/schema mismatch", got)
			}
			if got.Category != "web" || got.Subcategory != "Safari" || len(got.Parameters) != len(source.Parameters) || len(typed.Parameters) != len(source.Parameters) || !source.Raw.IsDiscoverable || !source.Raw.VisibilityMetadata.IsDiscoverable || source.Raw.VisibilityMetadata.AssistantOnly || len(source.Raw.RequiredCapabilities) != 0 {
				t.Fatal("native eligibility/parameter count mismatch", got)
			}
			for i, p := range source.Parameters {
				g, sp := got.Parameters[i], typed.Parameters[i]
				if g.Name != p.Key || g.Key != p.Key || g.Optional != p.Optional || g.Default != nil || sp.WireKey != p.Key || sp.Optional != p.Optional {
					t.Fatal("original order/requiredness/omission changed", g, p, sp)
				}
				if appleSafariTestProfile(t, p) == "view" && (g.Enum != "appleSafariView" || !reflect.DeepEqual(g.EnumValues, []string{"bookmarks", "history", "readingList", "sharedWithYou", "sidebar", "startPage", "tabOverview", "localTabGroup", "privateTabGroup"}) || !reflect.DeepEqual(sp.AcceptedForms, []string{"literal", "attachment(output)", "attachment(variable)"})) {
					t.Fatal("observed view domain/carrier changed", g, sp)
				}
			}
			wantOutput := ""
			if source.Raw.OutputType != nil {
				wantOutput = "variable"
			}
			if got.OutputType != wantOutput {
				t.Fatal("native output contract changed", got.OutputType, source.Raw.OutputType)
			}
		})
	}
}
func TestAppleSafariWorkflowsViewCarrier(t *testing.T) {
	for _, spec := range appleSafariTestSpecs {
		if spec.intent != "OpenView" && spec.intent != "CloseView" {
			continue
		}
		native, _ := appleSafariTestOriginalAction(t, spec)
		for _, option := range []string{"bookmarks", "history", "readingList", "sharedWithYou", "sidebar", "startPage", "tabOverview", "localTabGroup", "privateTabGroup"} {
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, option, legacy), func(t *testing.T) {
					appleSafariTestCompile(t, spec, legacy, map[string]string{"target": strconv.Quote(option)}, map[string]any{"target": appleMapsOriginalLiteral(t, native, "target", option)})
				})
			}
		}
	}
}
func TestAppleSafariWorkflowsViewNaturalImport(t *testing.T) {
	for _, spec := range appleSafariTestSpecs {
		if spec.intent != "OpenView" && spec.intent != "CloseView" {
			continue
		}
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", spec.name, legacy), func(t *testing.T) {
				root := appleSafariTestCompile(t, spec, legacy, nil, nil)
				appleSafariTestRoundTrip(t, spec, root, true)
			})
		}
	}
}
func TestAppleSafariWorkflowsReferenceBoundary(t *testing.T) {
	for _, spec := range appleSafariTestSpecs {
		_, source := appleSafariTestOriginalAction(t, spec)
		for _, p := range source.Parameters {
			profile := appleSafariTestProfile(t, p)
			if profile != "array" && profile != "entity" {
				continue
			}
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s_%s/legacy_%t", spec.name, p.Key, legacy), func(t *testing.T) {
					mode := string(MobileCompileModeV2)
					if legacy {
						mode = string(MobileCompileModeLegacy)
					}
					good := compileForMobileMode(appleSafariTestCall(t, spec, legacy, nil)+"\n", "Safari original reference", mode, false)
					if !good.OK || good.PlistBase64 == "" {
						t.Fatal("qualified positive control failed", good.Error)
					}
					values := []string{strconv.Quote("not a native entity"), "123", "true", "{}", "[\"opaque\"]"}
					if profile != "array" {
						values = append(values, "[]")
					}
					for _, value := range values {
						source := appleSafariTestCall(t, spec, legacy, map[string]string{p.Key: value}) + "\n"
						bad := compileForMobileMode(source, "Safari reference boundary", mode, false)
						if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
							t.Fatalf("literal promoted into native reference: %s\n%+v", source, bad)
						}
					}
				})
			}
		}
	}
}

func TestAppleSafariWorkflowsNaturalImport(t *testing.T) {
	for _, spec := range appleSafariTestSpecs {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", spec.name, legacy), func(t *testing.T) {
				root := appleSafariTestCompile(t, spec, legacy, nil, nil)
				appleSafariTestRoundTrip(t, spec, root, true)
			})
		}
	}
}
func TestAppleSafariWorkflowsAllReferenceKinds(t *testing.T) {
	for _, spec := range appleSafariTestSpecs {
		_, source := appleSafariTestOriginalAction(t, spec)
		if len(source.Parameters) == 0 {
			continue
		}
		for _, legacy := range []bool{true, false} {
			for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t", spec.name, kind, legacy), func(t *testing.T) {
					prelude, expression := "", "ShortcutInput"
					if kind == "ActionOutput" {
						prelude, expression = "let safariInput=getVariable(ShortcutInput)\n", "safariInput"
						if legacy {
							prelude = "const safariInput=getVariable(ShortcutInput)\n"
						}
					} else if kind == "Variable" {
						prelude, expression = "var safariInput=getVariable(ShortcutInput)\n", "safariInput"
						if legacy {
							prelude, expression = "@safariInput=getVariable(ShortcutInput)\n", "@safariInput"
						}
					}
					values := map[string]string{}
					for _, p := range source.Parameters {
						values[p.Key] = expression
					}
					root, err := compileHybridSource(prelude+appleSafariTestCall(t, spec, legacy, values)+"\n", legacy)
					if err != nil {
						t.Fatal(err)
					}
					verify := func(graph map[string]any) int {
						index, params := appleMapsTestAction(t, graph, "com.apple.Safari."+spec.intent)
						native, _ := appleSafariTestOriginalAction(t, spec)
						if !reflect.DeepEqual(params["AppIntentDescriptor"], native.Descriptor) {
							t.Fatal("native descriptor changed", params)
						}
						allowed := map[string]bool{"UUID": true, "AppIntentDescriptor": true}
						for _, p := range source.Parameters {
							allowed[p.Key] = true
							profile := appleSafariTestProfile(t, p)
							body := appleMapsTestReferenceBody(t, params[p.Key], profile == "text" || profile == "url" || profile == "criteria")
							if body["Type"] != kind {
								t.Fatal("native reference kind changed", p.Key, body)
							}
							if kind == "Variable" && body["VariableName"] != "safariInput" {
								t.Fatal("variable identity changed", body)
							}
							if kind == "ActionOutput" {
								found := false
								for _, row := range graph["WFWorkflowActions"].([]any)[:index] {
									action := row.(map[string]any)
									producer, _ := action["WFWorkflowActionParameters"].(map[string]any)
									if uuid, ok := body["OutputUUID"].(string); ok && uuid != "" && producer["UUID"] == uuid && action["WFWorkflowActionIdentifier"] == "is.workflow.actions.getvariable" {
										found = true
									}
								}
								if !found {
									t.Fatal("native reference has no actual earlier original producer", p.Key, body)
								}
							}
						}
						for key := range params {
							if !allowed[key] {
								t.Fatal("unexpected native parameter", key)
							}
						}
						return index
					}
					verify(root)
					// Every field/kind is checked in both compiler modes. One
					// native-input mode also receives the complete original
					// XML/binary x Legacy/V2 x hybrid/lossless import proof.
					if legacy {
						for _, o := range p15NativeImportRoundTrip(t, "safari-ref-"+spec.name+"-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
							index := verify(o.compiled)
							if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, spec.name+"(")) {
								t.Fatal("qualified reference graph lost natural import", o.plan)
							}
						}
					}
				})
			}
		}
	}
}
func TestAppleSafariWorkflowsEmptyArraysAndOptionalValues(t *testing.T) {
	for _, spec := range appleSafariTestSpecs {
		_, source := appleSafariTestOriginalAction(t, spec)
		for _, p := range source.Parameters {
			profile := appleSafariTestProfile(t, p)
			if profile == "array" {
				for _, legacy := range []bool{true, false} {
					t.Run(fmt.Sprintf("%s_%s/empty/legacy_%t", spec.name, p.Key, legacy), func(t *testing.T) {
						root := appleSafariTestCompile(t, spec, legacy, map[string]string{p.Key: "[]"}, map[string]any{p.Key: []any{}})
						appleSafariTestRoundTrip(t, spec, root, true)
					})
				}
			}
			if !p.Optional {
				continue
			}
			for _, legacy := range []bool{true, false} {
				for _, variant := range []string{"omitted", "nil"} {
					t.Run(fmt.Sprintf("%s_%s/%s/legacy_%t", spec.name, p.Key, variant, legacy), func(t *testing.T) {
						values := map[string]string{}
						if variant == "nil" {
							values[p.Key] = "nil"
						}
						root := appleSafariTestCompile(t, spec, legacy, values, nil)
						_, params := appleMapsTestAction(t, root, "com.apple.Safari."+spec.intent)
						if _, present := params[p.Key]; present {
							t.Fatal("native optional omission became a default or null")
						}
						appleSafariTestRoundTrip(t, spec, root, true)
					})
				}
			}
		}
	}
}
func TestAppleSafariWorkflowsInvalidArguments(t *testing.T) {
	for _, spec := range appleSafariTestSpecs {
		_, source := appleSafariTestOriginalAction(t, spec)
		for _, p := range source.Parameters {
			profile := appleSafariTestProfile(t, p)
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s_%s/legacy_%t", spec.name, p.Key, legacy), func(t *testing.T) {
					mode := string(MobileCompileModeV2)
					if legacy {
						mode = string(MobileCompileModeLegacy)
					}
					badValues := []string{"Ask", "Clipboard", "CurrentDate"}
					if !p.Optional {
						badValues = append(badValues, "nil")
					}
					switch profile {
					case "view":
						badValues = append(badValues, strconv.Quote("Bookmarks"), strconv.Quote("futureView"), "7", "true", "[]", "{}", strconv.Quote("{ShortcutInput}"))
					case "bool":
						badValues = append(badValues, "7", strconv.Quote("false"), "[]", "{}")
					case "text", "url", "criteria":
						badValues = append(badValues, "7", "true", "[]", "{}")
					}
					for _, value := range badValues {
						if !legacy && profile == "view" && value == strconv.Quote("{ShortcutInput}") {
							value = "f" + value
						}
						source := appleSafariTestCall(t, spec, legacy, map[string]string{p.Key: value}) + "\n"
						bad := compileForMobileMode(source, "Safari invalid argument", mode, false)
						if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
							t.Fatalf("unqualified argument escaped: %s\n%+v", source, bad)
						}
					}
				})
			}
		}
	}
}
func TestAppleSafariWorkflowsOpaqueViews(t *testing.T) {
	for _, spec := range appleSafariTestSpecs {
		if spec.intent != "OpenView" && spec.intent != "CloseView" {
			continue
		}
		for _, tc := range []struct {
			name  string
			value any
		}{
			{"extra", map[string]any{"identifier": "bookmarks", "value": "bookmarks", "future": true}},
			{"unequal", map[string]any{"identifier": "bookmarks", "value": "history"}},
			{"unknown", map[string]any{"identifier": "futureView", "value": "futureView"}},
			{"numeric", map[string]any{"identifier": 7, "value": 7}},
			{"missing_identifier", map[string]any{"value": "bookmarks"}},
			{"scalar", "bookmarks"},
			{"array", []any{"bookmarks"}},
			{"wrong_token_carrier", trelloTestText("ExtensionInput")},
		} {
			t.Run(spec.name+"/"+tc.name, func(t *testing.T) {
				root, err := compileHybridSource(appleSafariTestCall(t, spec, true, nil)+"\n", true)
				if err != nil {
					t.Fatal(err)
				}
				_, params := appleMapsTestAction(t, root, "com.apple.Safari."+spec.intent)
				params["target"] = tc.value
				for _, o := range p15NativeImportRoundTrip(t, "safari-opaque-view-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					index, _ := appleMapsTestAction(t, o.compiled, "com.apple.Safari."+spec.intent)
					if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification == "NATURAL_VERIFIED") {
						t.Fatal("unknown native view was normalized into named authoring", o.plan)
					}
				}
			})
		}
	}
}
