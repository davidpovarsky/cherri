package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

// The required identities come from the original definition map and compiler
// constructs. No historical count or second list of native actions is used.
func p10CanonicalActionCatalogIDs(t *testing.T) map[string]string {
	t.Helper()
	want := make(map[string]string)
	for name, definition := range actions {
		if isDebugStdlibMacro(name) {
			continue
		}
		if name == "" || definition == nil {
			t.Fatalf("invalid canonical action definition %q", name)
		}
		want[name] = catalogShortcutIdentifier(name, definition)
	}
	for _, entry := range compilerConstructCatalogEntries() {
		if _, duplicate := want[entry.Name]; duplicate || entry.Name == "" {
			t.Fatalf("duplicate or empty canonical construct %q", entry.Name)
		}
		want[entry.Name] = entry.ShortcutIdentifier
	}
	return want
}

// Project only the original facts carried by both public representations.
// Semantic type/codec enrichment remains owned by the original schema.
func p10SchemaCatalogFacts(action *schema.ActionSchema) catalogActionInfo {
	entry := catalogActionInfo{
		Name: action.CallableName, ShortcutIdentifier: action.AppleIdentifier,
		Title: action.Docs.Title, Description: action.Docs.Description,
		Category: action.Docs.Category, Subcategory: action.Docs.Subcategory,
		OutputType: action.RawOutputType, EmittedKeys: action.EmittedKeys,
		MacOnly: action.MacOnly, NonMacOnly: action.NonMacOnly,
		MinVersion: action.MinVersion, MaxVersion: action.MaxVersion,
		PlatformVersions: action.PlatformVersions, Builtin: action.Builtin,
		Custom: action.Custom, CompilerConstruct: action.CompilerConstruct,
		InsertionSnippet: action.Docs.InsertionSnippet,
		StaticParameters: action.StaticParameters,
	}
	if action.AppIntent != nil {
		a := action.AppIntent
		entry.AppIntent = &catalogAppIntent{
			Name: a.Name, BundleIdentifier: a.BundleIdentifier,
			AppIntentIdentifier: a.AppIntentIdentifier, TeamIdentifier: a.TeamIdentifier,
			RequiresAppInstallation: a.RequiresAppInstallation,
		}
	}
	for _, p := range action.Parameters {
		entry.Parameters = append(entry.Parameters, catalogParameter{
			Name: p.Label, Key: p.WireKey, Type: p.RawType, Optional: p.Optional,
			Infinite: p.Variadic, Reference: p.Reference, Literal: p.Literal,
			CompileTimeMetadata: p.CompileTimeMetadata,
			Enum:                p.EnumName, EnumValues: p.EnumValues, Default: p.DefaultValue,
		})
	}
	return entry
}

func p10CatalogConsumerIdentityError(want map[string]string, cli, mobile []catalogActionInfo, typed []*schema.ActionSchema) error {
	if len(want) == 0 {
		return fmt.Errorf("canonical action inventory is empty")
	}
	projected := make([]catalogActionInfo, 0, len(typed))
	for _, action := range typed {
		if action == nil {
			return fmt.Errorf("schema contains a nil action")
		}
		projected = append(projected, p10SchemaCatalogFacts(action))
	}
	for _, surface := range []struct {
		name string
		rows []catalogActionInfo
	}{{"CLI", cli}, {"mobile", mobile}, {"schema", projected}} {
		if len(surface.rows) != len(want) {
			return fmt.Errorf("%s count = %d, canonical definitions = %d", surface.name, len(surface.rows), len(want))
		}
		seen := make(map[string]bool)
		for _, entry := range surface.rows {
			if seen[entry.Name] {
				return fmt.Errorf("%s duplicate action %q", surface.name, entry.Name)
			}
			seen[entry.Name] = true
			identifier, found := want[entry.Name]
			if !found || entry.ShortcutIdentifier != identifier {
				return fmt.Errorf("%s identity mismatch for %q", surface.name, entry.Name)
			}
		}
	}
	cliByName := make(map[string]catalogActionInfo, len(cli))
	for _, entry := range cli {
		cliByName[entry.Name] = entry
	}
	// Preserve the original parity caller's complete parameter comparison here
	// as well, so consumer-drift controls exercise the same mobile contract.
	for _, entry := range mobile {
		if !reflect.DeepEqual(cliByName[entry.Name].Parameters, entry.Parameters) {
			return fmt.Errorf("mobile parameters differ for %s", entry.Name)
		}
	}
	for _, entry := range projected {
		expected, err := json.Marshal(cliByName[entry.Name])
		if err != nil {
			return fmt.Errorf("CLI facts for %s: %w", entry.Name, err)
		}
		actual, err := json.Marshal(entry)
		if err != nil {
			return fmt.Errorf("schema facts for %s: %w", entry.Name, err)
		}
		var expectedFacts, actualFacts any
		for _, item := range []struct {
			raw   []byte
			value *any
		}{{expected, &expectedFacts}, {actual, &actualFacts}} {
			decoder := json.NewDecoder(bytes.NewReader(item.raw))
			decoder.UseNumber()
			if err := decoder.Decode(item.value); err != nil {
				return fmt.Errorf("decode catalog facts for %s: %w", entry.Name, err)
			}
		}
		if !reflect.DeepEqual(expectedFacts, actualFacts) {
			return fmt.Errorf("schema source facts differ for %s\nCLI: %s\nschema: %s", entry.Name, expected, actual)
		}
	}
	return nil
}

func TestP10_CatalogConsumerIdentityRejectsDrift(t *testing.T) {
	resetCompilerStateFully()
	schema.ResetDefaultRegistry()
	resetParser()
	markBuiltins()
	defineRawAction()
	loadStandardActions()

	want := p10CanonicalActionCatalogIDs(t)
	cli, mobile := buildActionCatalog(), currentMobileActionCatalog()
	typed := schema.DefaultRegistry().AllActions()
	if err := p10CatalogConsumerIdentityError(want, cli, mobile, typed); err != nil {
		t.Fatal(err)
	}
	if len(cli) < 2 || len(typed) < 2 {
		t.Fatal("canonical fixtures require at least two actions")
	}
	parameterIndex, intentIndex := -1, -1
	for i, action := range typed {
		if len(action.Parameters) > 0 && action.Parameters[0].WireKey != "" {
			parameterIndex = i
		}
		if action.AppIntent != nil {
			intentIndex = i
		}
	}
	if parameterIndex < 0 || intentIndex < 0 {
		t.Fatal("canonical parameter and App Intent examples are required")
	}
	tests := []struct {
		name   string
		mutate func(*[]catalogActionInfo, *[]catalogActionInfo, *[]*schema.ActionSchema)
	}{
		{"schema_foreign_name_same_count", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			copy := *(*s)[0]
			copy.CallableName += "_synthetic_unknown"
			(*s)[0] = &copy
		}},
		{"schema_wrong_identifier_same_count", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			copy := *(*s)[0]
			copy.AppleIdentifier = ""
			if (*s)[0].AppleIdentifier == "" {
				for _, entry := range *c {
					if entry.ShortcutIdentifier != "" {
						copy.AppleIdentifier = entry.ShortcutIdentifier
						break
					}
				}
			}
			(*s)[0] = &copy
		}},
		{"schema_duplicate_name_same_count", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			(*s)[1] = (*s)[0]
		}},
		{"mobile_duplicate_name_same_count", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			(*m)[1] = (*m)[0]
		}},
		{"cli_duplicate_name_same_count", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			(*c)[1] = (*c)[0]
		}},
		{"all_consumers_omit_canonical_action", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			name := (*c)[0].Name
			*c = slices.DeleteFunc(*c, func(a catalogActionInfo) bool { return a.Name == name })
			*m = slices.DeleteFunc(*m, func(a catalogActionInfo) bool { return a.Name == name })
			*s = slices.DeleteFunc(*s, func(a *schema.ActionSchema) bool { return a.CallableName == name })
		}},
		{"schema_missing_compile_time_metadata", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			for index, action := range *s {
				for parameterIndex, parameter := range action.Parameters {
					if parameter.CompileTimeMetadata {
						copy := *action
						copy.Parameters = slices.Clone(action.Parameters)
						copy.Parameters[parameterIndex].CompileTimeMetadata = false
						(*s)[index] = &copy
						return
					}
				}
			}
			t.Fatal("canonical compile-time metadata parameter is required")
		}},
		{"mobile_missing_compile_time_metadata", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			for index, action := range *m {
				for parameterIndex, parameter := range action.Parameters {
					if parameter.CompileTimeMetadata {
						action.Parameters = slices.Clone(action.Parameters)
						action.Parameters[parameterIndex].CompileTimeMetadata = false
						(*m)[index] = action
						return
					}
				}
			}
			t.Fatal("canonical compile-time metadata parameter is required")
		}},
		{"schema_parameter_key_drift", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			copy := *(*s)[parameterIndex]
			copy.Parameters = slices.Clone(copy.Parameters)
			copy.Parameters[0].WireKey = ""
			(*s)[parameterIndex] = &copy
		}},
		{"schema_missing_app_intent", func(c, m *[]catalogActionInfo, s *[]*schema.ActionSchema) {
			copy := *(*s)[intentIndex]
			copy.AppIntent = nil
			(*s)[intentIndex] = &copy
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c, m, s := slices.Clone(cli), slices.Clone(mobile), slices.Clone(typed)
			test.mutate(&c, &m, &s)
			if err := p10CatalogConsumerIdentityError(want, c, m, s); err == nil {
				t.Fatal("damaged consumer catalog was accepted")
			}
		})
	}
}

func TestP10_MobileCatalogPlatformVersionIsolation(t *testing.T) {
	resetCompilerStateFully()
	schema.ResetDefaultRegistry()
	resetParser()
	markBuiltins()
	defineRawAction()
	loadStandardActions()

	var source *schema.ActionSchema
	for _, action := range schema.DefaultRegistry().AllActions() {
		if len(action.PlatformVersions) > 0 {
			source = action
			break
		}
	}
	if source == nil {
		t.Fatal("canonical catalog must include observed platform version bounds")
	}
	want := maps.Clone(source.PlatformVersions)
	found := false
	for _, entry := range currentMobileActionCatalog() {
		if entry.Name != source.CallableName {
			continue
		}
		found = true
		if !reflect.DeepEqual(entry.PlatformVersions, want) {
			t.Fatalf("%s: mobile platform bounds differ from the canonical schema", entry.Name)
		}
		for platform := range entry.PlatformVersions {
			delete(entry.PlatformVersions, platform)
			break
		}
		if !reflect.DeepEqual(source.PlatformVersions, want) {
			t.Fatalf("%s: mutating returned mobile bounds changed the canonical schema", entry.Name)
		}
		break
	}
	if !found {
		t.Fatalf("canonical platform-bounded action %q is absent from mobile", source.CallableName)
	}
	for _, entry := range currentMobileActionCatalog() {
		if entry.Name == source.CallableName {
			if !reflect.DeepEqual(entry.PlatformVersions, want) {
				t.Fatalf("%s: a later mobile read retained the caller's mutation", entry.Name)
			}
			return
		}
	}
	t.Fatalf("canonical platform-bounded action %q disappeared on readback", source.CallableName)
}
