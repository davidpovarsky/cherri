package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// These are compiler/import tests and retained data-only Apple observations.
// No provider API, account, upload, folder mutation or action execution occurs.
func TestAppleBuiltinSharingCatalog(t *testing.T) {
	var fixture struct {
		Source struct {
			RuntimeExecuted bool
			Files           map[string]struct{ Path, SHA256 string }
		}
		Actions map[string]struct {
			NativeDefinition struct {
				ActionClass, FillingProvider string
				Parameters                   []struct {
					Key, Class string
					Items      []string
				}
			}
			ParameterEncodings []struct {
				Key, Class, SingleStateClass string
				VariableTypes                []string
			}
		}
	}
	raw, err := os.ReadFile("tests/apple-builtin-sharing-metadata-20261205.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source.RuntimeExecuted || len(fixture.Source.Files) != 3 {
		t.Fatal("incorrect metadata provenance")
	}
	for _, source := range fixture.Source.Files {
		data, err := os.ReadFile(source.Path)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != source.SHA256 {
			t.Fatalf("source metadata changed: %s", source.Path)
		}
	}
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, id, class, output string
		names, keys, types      []string
	}{
		{"createDropboxFolder", "is.workflow.actions.dropbox.createfolder", "WFCreateDropboxFolderAction", "",
			[]string{"path"}, []string{"WFFilePath"}, []string{"text"}},
		{"uploadToImgur", "is.workflow.actions.imgur.upload", "WFImgurUploadAction", "variable",
			[]string{"images", "anonymous", "directLink", "createAlbum", "albumLayout", "albumPrivacy", "title", "description"},
			[]string{"WFInput", "WFImgurAnonymous", "WFImgurDirectLink", "WFImgurAlbum", "WFImgurAlbumLayout", "WFImgurAlbumPrivacy", "WFImgurTitle", "WFImgurDescription"},
			[]string{"variable", "bool", "bool", "bool", "text", "text", "text", "text"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := catalog[tc.name]
			native, known := fixture.Actions[tc.id]
			typed, typedOK := schema.DefaultRegistry().LookupAction(tc.name)
			if !ok || !known || !typedOK || got.ShortcutIdentifier != tc.id || typed.AppleIdentifier != tc.id ||
				native.NativeDefinition.ActionClass != tc.class || native.NativeDefinition.FillingProvider != "WFBundledActionProvider" ||
				!got.Builtin || got.AppIntent != nil || typed.AppIntent != nil || got.OutputType != tc.output ||
				len(got.Parameters) != len(tc.keys) || len(typed.Parameters) != len(tc.keys) ||
				len(native.NativeDefinition.Parameters) != len(tc.keys) || len(native.ParameterEncodings) != len(tc.keys) {
				t.Fatal("canonical, typed or native action metadata diverged")
			}
			for i, key := range tc.keys {
				p, sp, np, state := got.Parameters[i], typed.Parameters[i], native.NativeDefinition.Parameters[i], native.ParameterEncodings[i]
				if p.Name != tc.names[i] || p.Key != key || p.Type != tc.types[i] || p.Optional != (i > 0) || p.Default != nil ||
					p.Literal || p.Reference || sp.Label != tc.names[i] || sp.WireKey != key || sp.RawType != tc.types[i] ||
					sp.Optional != (i > 0) || sp.DefaultValue != nil || sp.Reference || sp.Literal ||
					np.Key != key || state.Key != key || np.Class != state.Class ||
					!slices.Equal(p.EnumValues, np.Items) || !slices.Equal(sp.EnumValues, np.Items) ||
					!slices.Contains(state.VariableTypes, "ExtensionInput") {
					t.Fatalf("native parameter contract changed: %s %+v", key, p)
				}
			}
		})
	}
}

func appleSharingCases() []appleBuiltinCompileCase {
	img := "is.workflow.actions.imgur.upload"
	folder := "is.workflow.actions.dropbox.createfolder"
	attachment := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ExtensionInput"}}
	return []appleBuiltinCompileCase{
		{name: "folder_literal", callable: "createDropboxFolder", identifier: folder,
			legacy: `createDropboxFolder("/Synthetic/Cherri/")`, v2: `createDropboxFolder("/Synthetic/Cherri/")`,
			explicit: map[string]any{"WFFilePath": "/Synthetic/Cherri/"}},
		{name: "folder_dynamic", callable: "createDropboxFolder", identifier: folder,
			legacy: "createDropboxFolder(ShortcutInput)", v2: "createDropboxFolder(ShortcutInput)", inputKey: "WFFilePath", inputKind: "text"},
		{name: "imgur_omitted_options", callable: "uploadToImgur", identifier: img,
			legacy: "uploadToImgur(ShortcutInput)", v2: "uploadToImgur(ShortcutInput)", inputKey: "WFInput", inputKind: "attachment"},
		{name: "imgur_links", callable: "uploadToImgur", identifier: img,
			legacy:   `uploadToImgur(ShortcutInput, false, true, false, nil, nil, "Synthetic title", "Synthetic description")`,
			v2:       `uploadToImgur(ShortcutInput, anonymous: false, directLink: true, createAlbum: false, title: "Synthetic title", description: "Synthetic description")`,
			explicit: map[string]any{"WFImgurAnonymous": false, "WFImgurDirectLink": true, "WFImgurAlbum": false, "WFImgurTitle": "Synthetic title", "WFImgurDescription": "Synthetic description"}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "imgur_album", callable: "uploadToImgur", identifier: img,
			legacy:   `uploadToImgur(ShortcutInput, true, nil, true, "Grid", "Secret")`,
			v2:       `uploadToImgur(ShortcutInput, anonymous: true, createAlbum: true, albumLayout: "Grid", albumPrivacy: "Secret")`,
			explicit: map[string]any{"WFImgurAnonymous": true, "WFImgurAlbum": true, "WFImgurAlbumLayout": "Grid", "WFImgurAlbumPrivacy": "Secret"}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "imgur_dynamic_title", callable: "uploadToImgur", identifier: img,
			legacy: "uploadToImgur(ShortcutInput, nil, nil, nil, nil, nil, ShortcutInput)",
			v2:     "uploadToImgur(ShortcutInput, title: ShortcutInput)", explicit: map[string]any{"WFInput": attachment}, inputKey: "WFImgurTitle", inputKind: "text"},
		{name: "imgur_optional_nil", callable: "uploadToImgur", identifier: img,
			legacy: "uploadToImgur(ShortcutInput, nil, nil, nil, nil, nil, nil, nil)",
			v2:     "uploadToImgur(ShortcutInput, nil, nil, nil, nil, nil, nil, nil)", inputKey: "WFInput", inputKind: "attachment"},
		{name: "imgur_dynamic_flag", callable: "uploadToImgur", identifier: img,
			legacy: "uploadToImgur(ShortcutInput, ShortcutInput)", v2: "uploadToImgur(ShortcutInput, anonymous: ShortcutInput)",
			explicit: map[string]any{"WFInput": attachment}, inputKey: "WFImgurAnonymous", inputKind: "attachment"},
		{name: "imgur_inactive_album_options", callable: "uploadToImgur", identifier: img,
			legacy:   `uploadToImgur(ShortcutInput, nil, false, false, "Horizontal", "Public")`,
			v2:       `uploadToImgur(ShortcutInput, directLink: false, createAlbum: false, albumLayout: "Horizontal", albumPrivacy: "Public")`,
			explicit: map[string]any{"WFImgurDirectLink": false, "WFImgurAlbum": false, "WFImgurAlbumLayout": "Horizontal", "WFImgurAlbumPrivacy": "Public"}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "imgur_dynamic_layout", callable: "uploadToImgur", identifier: img,
			legacy:   "uploadToImgur(ShortcutInput, nil, nil, nil, ShortcutInput)",
			v2:       "uploadToImgur(ShortcutInput, albumLayout: ShortcutInput)",
			explicit: map[string]any{"WFInput": attachment}, inputKey: "WFImgurAlbumLayout", inputKind: "attachment"},
		{name: "imgur_dynamic_privacy", callable: "uploadToImgur", identifier: img,
			legacy:   "uploadToImgur(ShortcutInput, nil, nil, nil, nil, ShortcutInput)",
			v2:       "uploadToImgur(ShortcutInput, albumPrivacy: ShortcutInput)",
			explicit: map[string]any{"WFInput": attachment}, inputKey: "WFImgurAlbumPrivacy", inputKind: "attachment"},
	}
}

func TestAppleBuiltinSharingCompileAndRoundTrip(t *testing.T) {
	for _, tc := range appleSharingCases() {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2
				if legacy {
					source = tc.legacy
				}
				root, err := compileHybridSource(source+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err := appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				for _, observed := range p15NativeImportRoundTrip(t, "builtin-sharing-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if err := appleBuiltinGraphError(observed.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
					if observed.fidelity == "hybrid" {
						if observed.plan == nil || len(observed.plan.Decisions) == 0 ||
							observed.plan.Decisions[0].Classification != "NATURAL_VERIFIED" ||
							!strings.Contains(observed.source, tc.callable+"(") {
							t.Fatalf("supported action lost verified named import: %+v\n%s", observed.plan, observed.source)
						}
					}
				}
			})
		}
	}
}

func TestAppleBuiltinSharingRejectsInvalidArguments(t *testing.T) {
	for _, tc := range []struct{ name, bad, control string }{
		{"folder_missing", "createDropboxFolder()", `createDropboxFolder("/Synthetic/")`},
		{"folder_nil", "createDropboxFolder(nil)", `createDropboxFolder("/Synthetic/")`},
		{"folder_list", `createDropboxFolder(["/Synthetic/"])`, `createDropboxFolder("/Synthetic/")`},
		{"images_missing", "uploadToImgur()", "uploadToImgur(ShortcutInput)"},
		{"images_nil", "uploadToImgur(nil)", "uploadToImgur(ShortcutInput)"},
		{"images_ask", "uploadToImgur(Ask)", "uploadToImgur(ShortcutInput)"},
		{"anonymous_text", `uploadToImgur(ShortcutInput, "false")`, "uploadToImgur(ShortcutInput, false)"},
		{"direct_link_text", `uploadToImgur(ShortcutInput, nil, "true")`, "uploadToImgur(ShortcutInput, nil, true)"},
		{"album_text", `uploadToImgur(ShortcutInput, nil, nil, "true")`, "uploadToImgur(ShortcutInput, nil, nil, true)"},
		{"layout_unknown", `uploadToImgur(ShortcutInput, nil, nil, true, "Tiles")`, `uploadToImgur(ShortcutInput, nil, nil, true, "Grid")`},
		{"privacy_unknown", `uploadToImgur(ShortcutInput, nil, nil, true, nil, "Private")`, `uploadToImgur(ShortcutInput, nil, nil, true, nil, "Secret")`},
		{"extra", "uploadToImgur(ShortcutInput,nil,nil,nil,nil,nil,nil,nil,true)", "uploadToImgur(ShortcutInput,nil,nil,nil,nil,nil,nil,nil)"},
	} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				control := compileForMobileMode(tc.control+"\n", "Sharing positive", mode, false)
				if !control.OK || control.PlistBase64 == "" {
					t.Fatalf("positive control failed: %s", control.Error)
				}
				bad := compileForMobileMode(tc.bad+"\n", "Sharing rejection", mode, false)
				if bad.OK || bad.Mode != mode || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatalf("invalid source escaped compiler boundary: ok=%v mode=%q err=%q plistBytes=%d signedBytes=%d", bad.OK, bad.Mode, bad.Error, len(bad.PlistBase64), len(bad.SignedBase64))
				}
			})
		}
	}
}

func TestAppleBuiltinSharingUnknownNativeFieldsStayLossless(t *testing.T) {
	for _, tc := range []struct {
		name, source, key string
		value             any
	}{
		{"unknown_privacy", "uploadToImgur(ShortcutInput)", "WFImgurAlbumPrivacy", "FuturePrivacy"},
		{"historical_enum_text", "uploadToImgur(ShortcutInput)", "WFImgurAlbumPrivacy", map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{"string": "\uFFFC", "attachmentsByRange": map[string]any{"{0, 1}": map[string]any{"Type": "ExtensionInput"}}}}},
		{"unknown_field", `createDropboxFolder("/Synthetic/")`, "FutureDropboxField", map[string]any{"typed": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(tc.source+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			action := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			action["WFWorkflowActionParameters"].(map[string]any)[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "builtin-sharing-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) != 1 || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("unknown native shape was silently reinterpreted")
				}
			}
		})
	}
}

func TestAppleBuiltinSharingOutputBinding(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := "let urls = uploadToImgur(ShortcutInput)\ngetVariable(urls)\n"
			if legacy {
				source = "const urls = uploadToImgur(ShortcutInput)\ngetVariable(urls)\n"
			}
			out, err := compileBuildProfileFixture(t, source, legacy, BuildProfileRelease)
			if err != nil {
				t.Fatal(err)
			}
			checkDebugFallthroughSequence(t, out, legacy, "imgur.upload", "getvariable")
			producer := out[0].WFWorkflowActionParameters["UUID"]
			token := debugParamMap(out[1].WFWorkflowActionParameters["WFVariable"])
			ref := debugParamMap(token["Value"])
			if producer == nil || token["WFSerializationType"] != "WFTextTokenAttachment" || ref["Type"] != "ActionOutput" || ref["OutputUUID"] != producer {
				t.Fatal("Imgur URL output lost its consumer identity")
			}
		})
	}
}

func TestAppleBuiltinSharingNativeParameterStates(t *testing.T) {
	var evidence struct {
		NativeSerialization struct {
			RuntimeExecuted bool
			Cases           []struct {
				Name, Identifier, Error string
				IsMissing               bool
				Submitted, Serialized   map[string]any
				Validity                map[string]bool
			}
		}
	}
	raw, err := os.ReadFile("tests/apple-builtin-sharing-metadata-20261205.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.NativeSerialization.RuntimeExecuted {
		t.Fatal("parameter-state evidence was promoted to execution")
	}
	observed := 0
	for _, c := range evidence.NativeSerialization.Cases {
		if c.Identifier != "is.workflow.actions.imgur.upload" {
			continue
		}
		t.Run(c.Name, func(t *testing.T) {
			observed++
			if c.IsMissing || c.Error != "" || len(c.Validity) != len(c.Submitted) {
				t.Fatalf("native state unavailable: %s", c.Error)
			}
			for key, valid := range c.Validity {
				if !valid {
					t.Fatalf("native parameter rejected: %s", key)
				}
			}
			if c.Name == "imgur_dynamic_privacy_text_codec" {
				want := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ExtensionInput"}}
				if !plistValuesStrictlyEqual(c.Serialized["WFImgurAlbumPrivacy"], want) {
					t.Fatal("native enum carrier is not an attachment")
				}
			} else if !plistValuesStrictlyEqual(c.Submitted, c.Serialized) {
				t.Fatal("native parameter state changed submitted values")
			}
		})
	}
	if observed != 8 {
		t.Fatalf("expected eight independent Imgur state cases, got %d", observed)
	}
}
