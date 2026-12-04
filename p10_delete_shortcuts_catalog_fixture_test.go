package main

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

func p10DeleteShortcutsFixtureEntry(t *testing.T) catalogActionInfo {
	t.Helper()
	resetCompilerStateFully()
	schema.ResetDefaultRegistry()
	relativePath = ""
	resetParser()
	markBuiltins()
	defineRawAction()
	loadStandardActions()
	var found []catalogActionInfo
	for _, entry := range buildActionCatalog() {
		if entry.Name == "deleteShortcuts" {
			found = append(found, entry)
		}
	}
	if len(found) != 1 || found[0].ShortcutIdentifier != "com.apple.shortcuts.DeleteWorkflowAction" ||
		found[0].CompilerConstruct || len(found[0].Parameters) != 1 ||
		found[0].Parameters[0].Key != "entities" || found[0].Parameters[0].Optional {
		t.Fatal("catalog fixture requires the exact current deletion action and required wire key")
	}
	return found[0]
}

func p10AssertDeleteShortcutsFixtureOutput(t *testing.T, data []byte) {
	t.Helper()
	var workflow map[string]any
	if _, err := plist.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	if err := p15AssignmentReferenceGraphError(workflow); err != nil {
		t.Fatal(err)
	}
	producerUUID := ""
	producers, targets := 0, 0
	for _, raw := range workflow["WFWorkflowActions"].([]any) {
		action := debugParamMap(raw)
		params := debugParamMap(action["WFWorkflowActionParameters"])
		switch action["WFWorkflowActionIdentifier"] {
		case "is.workflow.actions.getmyworkflows":
			producers++
			producerUUID, _ = params["UUID"].(string)
		case "com.apple.shortcuts.DeleteWorkflowAction":
			targets++
			token := debugParamMap(params["entities"])
			value := debugParamMap(token["Value"])
			name, named := value["OutputName"].(string)
			if producerUUID == "" || len(token) != 2 || len(value) != 3 ||
				token["WFSerializationType"] != "WFTextTokenAttachment" ||
				value["Type"] != "ActionOutput" || value["OutputUUID"] != producerUUID ||
				!named || name == "" || params["UUID"] == producerUUID {
				t.Fatal("catalog fixture must link a plain attachment to the actual earlier getShortcuts output")
			}
		}
	}
	if producers != 1 || targets != 1 {
		t.Fatalf("expected one real shortcut producer and one deletion action, got %d and %d", producers, targets)
	}
}

func TestP10_DeleteShortcutsCatalogFixtureActionOutput(t *testing.T) {
	entry := p10DeleteShortcutsFixtureEntry(t)
	reg := schema.DefaultRegistry()
	categories := buildActionIncludeCategoryMap()
	for _, mode := range []string{"legacy", "v2"} {
		t.Run(mode, func(t *testing.T) {
			source := buildV2SourceForEntry(entry, reg)
			if mode == "legacy" {
				source = buildLegacySourceForEntry(entry, categories)
			}
			if !strings.Contains(source, "deleteShortcuts(getShortcuts())") {
				t.Fatal("catalog fixture lost its supported producer input")
			}
			response := compileForMobileMode(source, "Catalog deletion fixture", mode, false)
			if !response.OK || response.PlistBase64 == "" || response.SignedBase64 != "" {
				t.Fatalf("real unsigned catalog fixture did not compile: %s", response.Error)
			}
			data, err := base64.StdEncoding.DecodeString(response.PlistBase64)
			if err != nil {
				t.Fatal(err)
			}
			p10AssertDeleteShortcutsFixtureOutput(t, data)
			// A literal seed must still fail through the same compiler route.
			invalid := strings.Replace(source, "deleteShortcuts(getShortcuts())", "deleteShortcuts([\"item\"])", 1)
			rejected := compileForMobileMode(invalid, "Unsupported literal catalog seed", mode, false)
			if rejected.OK || rejected.Error == "" || rejected.PlistBase64 != "" || rejected.SignedBase64 != "" {
				t.Fatal("repairing the supported fixture must not admit the former literal-array seed")
			}
		})
	}
}

func TestP10_DeleteShortcutsParameterContractFixture(t *testing.T) {
	entry := p10DeleteShortcutsFixtureEntry(t)
	reg := schema.DefaultRegistry()
	categories := buildActionIncludeCategoryMap()
	result := verifyCatalogActionParameterContract(entry, reg, categories)
	if !result.ContractPassed || result.RequiredParams.Status != ParamCheckStatusPass ||
		result.MissingRequiredRejected.Status != ParamCheckStatusPass ||
		result.DynamicReference.Status != ParamCheckStatusPass ||
		result.DynamicReference.SubKind != "DYNAMIC_VARIABLE_ACCEPTED" ||
		result.OptionalParams.Status != ParamCheckStatusNotApplicable ||
		result.EnumValidation.Status != ParamCheckStatusNotApplicable ||
		result.PlatformGate.Status != ParamCheckStatusNotApplicable {
		t.Fatalf("all six original contract dimensions must be honestly resolved: %+v", result)
	}
	if !strings.Contains(result.DynamicReference.ExpectedBehavior, "accepts dynVar") ||
		strings.Contains(result.DynamicReference.ExpectedBehavior, "@dynVar") {
		t.Fatal("recorded evidence must name the supported immutable reference, not the rejected mutable spelling")
	}
	if !strings.Contains(result.DynamicReference.TestInput, "const dynVar = getShortcuts()") ||
		!strings.Contains(result.DynamicReference.TestInput, "deleteShortcuts(dynVar)") ||
		!strings.Contains(result.MissingRequiredRejected.TestInput, "deleteShortcuts()") {
		t.Fatal("parameter contract lost its supported immutable output or real omission control")
	}
	response := compileForMobileMode(result.DynamicReference.TestInput, "Deletion contract output", "legacy", false)
	if !response.OK || response.PlistBase64 == "" {
		t.Fatalf("the recorded dynamic fixture must actually compile: %s", response.Error)
	}
	data, err := base64.StdEncoding.DecodeString(response.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	p10AssertDeleteShortcutsFixtureOutput(t, data)

	t.Run("wrong_required_wire_key", func(t *testing.T) {
		mutated := entry
		mutated.Parameters = slices.Clone(entry.Parameters)
		mutated.Parameters[0].Key = "CORRUPTED_DELETE_ENTITIES_WIRE_KEY"
		failed := verifyCatalogActionParameterContract(mutated, reg, categories)
		if failed.RequiredParams.Status != ParamCheckStatusFail || failed.ContractPassed {
			t.Fatal("supported fixture must not bypass the required wire-key oracle")
		}
	})
	t.Run("mutable_output_seed_rejected", func(t *testing.T) {
		prefix := "#include 'actions/shortcuts'\n@dynVar = getShortcuts()\n"
		control := compileForMobileMode(prefix+"getVariable(@dynVar)\n", "Mutable producer control", "legacy", false)
		if !control.OK || control.PlistBase64 == "" {
			t.Fatalf("the producer must compile before testing its unsupported reference kind: %s", control.Error)
		}
		failed := compileForMobileMode(prefix+"deleteShortcuts(@dynVar)\n", "Unsupported mutable deletion seed", "legacy", false)
		if failed.OK || failed.PlistBase64 != "" || failed.SignedBase64 != "" ||
			!strings.Contains(failed.Error, "deleteShortcuts expects the output of a shortcut-producing action") {
			t.Fatal("the action-local mutable-reference rejection must remain causal")
		}
	})
}
