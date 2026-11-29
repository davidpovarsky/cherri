package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"howett.net/plist"
)

const p15ActionsAppProducer = "40100000-0000-4000-8000-000000000001"

// The descriptor is observed public Actions 4.0.1 metadata. The workflow,
// comment, UUID and output reference are synthetic transport probes. Neither
// importability nor an installation flag establishes installed runtime support.
func p15ActionsAppObservedRoot(t *testing.T) map[string]any {
	t.Helper()
	var raw, err = os.ReadFile("tests/language-v2/actions-app-4.0.1-location-observation.json")
	if err != nil {
		t.Fatal(err)
	}
	var observed struct {
		App        string         `json:"app"`
		Bundle     string         `json:"bundleIdentifier"`
		Identifier string         `json:"shortcutActionIdentifier"`
		Descriptor map[string]any `json:"appIntentDescriptor"`
		Parameters []any          `json:"parameters"`
	}
	if err := json.Unmarshal(raw, &observed); err != nil {
		t.Fatal(err)
	}
	var descriptor = map[string]any{
		"TeamIdentifier": "YG56YK5RN5", "BundleIdentifier": "com.sindresorhus.Actions",
		"Name": "Actions", "AppIntentIdentifier": "IsLocationServicesEnabledIntent",
		"ActionRequiresAppInstallation": true,
	}
	if observed.App != "Actions" || observed.Bundle != "com.sindresorhus.Actions" ||
		observed.Identifier != "com.sindresorhus.Actions.IsLocationServicesEnabledIntent" ||
		observed.Parameters == nil || len(observed.Parameters) != 0 ||
		!reflect.DeepEqual(descriptor, observed.Descriptor) {
		t.Fatal("the independently fixed observed Actions 4.0.1 descriptor changed")
	}
	var root = baseTestHeader()
	root["WFWorkflowActions"] = []any{
		p15AcceptanceAction("is.workflow.actions.comment", map[string]any{"WFCommentActionText": "Public Actions descriptor transport probe"}),
		p15AcceptanceAction(observed.Identifier, map[string]any{
			"AppIntentDescriptor": observed.Descriptor, "UUID": p15ActionsAppProducer, "CustomOutputName": "Synthetic output",
		}),
		p15AcceptanceAction("is.workflow.actions.getvariable", map[string]any{"WFVariable": p15AcceptanceRef(p15ActionsAppProducer, nil)}),
	}
	return root
}

func p15ActionsAppExactError(expected, actual map[string]any) error {
	// Both sides are independently decoded native trees. Do not normalize the
	// descriptor with the production raw-action converter before comparing it.
	if !reflect.DeepEqual(expected, actual) {
		return fmt.Errorf("Actions App exact native tree changed at %s", firstPlistDiffPath(expected, actual, ""))
	}
	if hasImportProvenanceKey(actual) {
		return fmt.Errorf("Actions App output leaked compiler provenance")
	}
	return nil
}

func p15ActionsAppClone(value any) any {
	switch value := value.(type) {
	case map[string]any:
		var result = make(map[string]any, len(value))
		for key, item := range value {
			result[key] = p15ActionsAppClone(item)
		}
		return result
	case []any:
		var result = make([]any, len(value))
		for index, item := range value {
			result[index] = p15ActionsAppClone(item)
		}
		return result
	case []byte:
		return append([]byte(nil), value...)
	default:
		return value
	}
}

func TestP15ActionsAppObservedDescriptorImportAndNegatives(t *testing.T) {
	var root = p15ActionsAppObservedRoot(t)
	var original = buildNativePlistBytes(t, root, plist.XMLFormat)
	var expected map[string]any
	if _, err := plist.Unmarshal(original, &expected); err != nil {
		t.Fatal(err)
	}
	var observations = p15NativeImportRoundTrip(t, "Actions-4.0.1-observed-descriptor", root, plist.XMLFormat, plist.BinaryFormat)
	if len(observations) != 8 {
		t.Fatalf("expected all eight format/fidelity/dialect imports, got %d", len(observations))
	}
	for _, observation := range observations {
		if err := p15ActionsAppExactError(expected, observation.compiled); err != nil {
			t.Fatalf("%s/%s: %v", observation.fidelity, observation.mode, err)
		}
		if observation.fidelity == "hybrid" {
			if observation.plan == nil || len(observation.plan.Decisions) != 3 {
				t.Fatal("hybrid import omitted the complete three-action plan")
			}
			var decision = observation.plan.Decisions[1]
			if decision.Classification != "EXACT_NATIVE_FALLBACK" || decision.ReasonCode != "THIRD_PARTY_NO_CANONICAL_DEF" {
				t.Fatalf("an unregistered provider was advertised as a named callable: %+v", decision)
			}
		}
	}

	// Every corruption starts from the same actual successful imported output.
	// The healthy full-tree oracle above must pass before any negative can count.
	var baseline = observations[0].compiled
	var faults = []string{
		"empty_descriptor", "missing_descriptor", "wrong_team", "wrong_bundle", "wrong_intent", "wrong_name",
		"installation_false", "installation_string", "installation_missing", "outer_identifier",
		"producer_uuid", "consumer_uuid", "neighbor_changed", "extra_action",
	}
	for _, fault := range faults {
		t.Run("reject_"+fault, func(t *testing.T) {
			var actual = p15ActionsAppClone(baseline).(map[string]any)
			var actions = actual["WFWorkflowActions"].([]any)
			var params = actions[1].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
			var descriptor = params["AppIntentDescriptor"].(map[string]any)
			switch fault {
			case "empty_descriptor":
				params["AppIntentDescriptor"] = ""
			case "missing_descriptor":
				delete(params, "AppIntentDescriptor")
			case "wrong_team":
				descriptor["TeamIdentifier"] = appleLegacyTeamIdentifier
			case "wrong_bundle":
				descriptor["BundleIdentifier"] = "com.example.wrong-provider"
			case "wrong_intent":
				descriptor["AppIntentIdentifier"] = "UnsupportedIntent"
			case "wrong_name":
				descriptor["Name"] = "Other provider"
			case "installation_false":
				descriptor["ActionRequiresAppInstallation"] = false
			case "installation_string":
				descriptor["ActionRequiresAppInstallation"] = "true"
			case "installation_missing":
				delete(descriptor, "ActionRequiresAppInstallation")
			case "outer_identifier":
				actions[1].(map[string]any)["WFWorkflowActionIdentifier"] = "com.example.wrong-provider.IsLocationServicesEnabledIntent"
			case "producer_uuid":
				params["UUID"] = "40100000-0000-4000-8000-000000000002"
			case "consumer_uuid":
				actions[2].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["WFVariable"].(map[string]any)["Value"].(map[string]any)["OutputUUID"] = "40100000-0000-4000-8000-000000000002"
			case "neighbor_changed":
				actions[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["WFCommentActionText"] = "changed"
			case "extra_action":
				actual["WFWorkflowActions"] = append(actions, p15ActionsAppClone(actions[1]))
			}
			if p15ActionsAppExactError(expected, actual) == nil {
				t.Fatalf("exact descriptor/native oracle accepted %s", fault)
			}
			if err := p15ActionsAppExactError(expected, baseline); err != nil {
				t.Fatalf("negative mutated the healthy original: %v", err)
			}
		})
	}
	if len(faults) != 14 {
		t.Fatal("fixed negative inventory changed")
	}
}

// This registry describes evidence, not a second action-definition catalog.
// Parameter metadata is retained verbatim but is not used to invent native
// parameter values, defaults, named calls, or an installed-provider gate.
func TestP15ActionsAppNineIntentEvidenceAndKnownDescriptors(t *testing.T) {
	var raw, err = os.ReadFile("docs/apple-runtime/p10r15/actions-app-4.0.1-nine-intent-registry.json")
	if err != nil {
		t.Fatal(err)
	}
	var registry struct {
		Schema string `json:"schema"`
		Task   string `json:"task"`
		Source struct {
			Version           string `json:"version"`
			SHA256            string `json:"sha256"`
			VersionFileSHA256 string `json:"versionFileSha256"`
			IntentCount       int    `json:"intentCount"`
			ParameterCount    int    `json:"parameterCount"`
		} `json:"source"`
		VersionScope struct {
			Match                          string `json:"match"`
			Version                        string `json:"version"`
			InstalledVersionVerified       bool   `json:"installedVersionVerified"`
			ConsumerEnforcementImplemented bool   `json:"consumerEnforcementImplemented"`
		} `json:"versionScope"`
		DescriptorFixture string `json:"descriptorFixture"`
		ImportContract    struct {
			Classification  string `json:"classification"`
			ReasonCode      string `json:"reasonCode"`
			NamedCallsAdded int    `json:"namedCallsAdded"`
		} `json:"importContract"`
		ExternalBridgeStatus string `json:"externalBridgeStatus"`
		RuntimeStatus        string `json:"runtimeStatus"`
		Entries              []struct {
			Identifier      string `json:"identifier"`
			Status          string `json:"status"`
			EvidenceVersion string `json:"evidenceVersion"`
			FixtureRow      *int   `json:"fixtureRow"`
			ParameterCount  *int   `json:"parameterCount"`
			NativeExecution string `json:"nativeExecution"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &registry); err != nil {
		t.Fatal(err)
	}
	if registry.Schema != "cherri.actions-app-evidence-registry/v1" || registry.Task != "1220372963578685" ||
		registry.Source.Version != "4.0.1" ||
		registry.Source.SHA256 != "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062" ||
		registry.Source.VersionFileSHA256 != "cd6321af37482f49efc326524a9fcd7fc86902a48da8d4bbd3dc718d290c3fea" ||
		registry.Source.IntentCount != 99 || registry.Source.ParameterCount != 301 {
		t.Fatal("Actions extraction provenance or denominator changed")
	}
	if registry.VersionScope.Match != "EXACT_EVIDENCE_VERSION" || registry.VersionScope.Version != "4.0.1" ||
		registry.VersionScope.InstalledVersionVerified || registry.VersionScope.ConsumerEnforcementImplemented ||
		registry.ImportContract.Classification != "EXACT_NATIVE_FALLBACK" ||
		registry.ImportContract.ReasonCode != "THIRD_PARTY_NO_CANONICAL_DEF" || registry.ImportContract.NamedCallsAdded != 0 ||
		registry.ExternalBridgeStatus != "BLOCKED_ORIGINAL_INTERFACE_NOT_RECOVERED" || registry.RuntimeStatus != "NOT_EXECUTED" {
		t.Fatal("descriptor evidence was promoted to an unimplemented consumer or runtime claim")
	}
	if registry.DescriptorFixture != "tests/language-v2/actions-app-4.0.1-known-descriptors.json" {
		t.Fatal("unexpected public descriptor fixture")
	}
	raw, err = os.ReadFile(registry.DescriptorFixture)
	if err != nil {
		t.Fatal(err)
	}
	var observed []struct {
		App        string         `json:"app"`
		Bundle     string         `json:"bundleIdentifier"`
		Identifier string         `json:"shortcutActionIdentifier"`
		Descriptor map[string]any `json:"appIntentDescriptor"`
		Parameters []struct {
			Name string `json:"name"`
		} `json:"parameters"`
	}
	if err := json.Unmarshal(raw, &observed); err != nil {
		t.Fatal(err)
	}
	var known = map[string][]string{
		"CreateColorImageIntent":          {"color", "width", "height", "opacity"},
		"IsLocationServicesEnabledIntent": {},
		"PickColorIntent":                 {"initialColor", "referenceImage"},
	}
	var expectedStatus = map[string]string{
		"CreateColorImageIntent":          "OBSERVED_DESCRIPTOR",
		"IsLocationServicesEnabledIntent": "OBSERVED_DESCRIPTOR",
		"PickColorIntent":                 "OBSERVED_DESCRIPTOR",
		"ColorIntent":                     "NEEDS_NATIVE_EVIDENCE",
		"IsConnectedToVPNIntent":          "NEEDS_NATIVE_EVIDENCE",
		"GetDeviceDetailsExtended":        "NEEDS_NATIVE_EVIDENCE",
		"IsLowPowerModeIntent":            "NEEDS_NATIVE_EVIDENCE",
		"IsOnlineIntent":                  "NEEDS_NATIVE_EVIDENCE",
		"SortListIntent":                  "NEEDS_NATIVE_EVIDENCE",
	}
	if len(observed) != len(known) || len(registry.Entries) != len(expectedStatus) {
		t.Fatal("the fixed three-known/six-unresolved scope changed")
	}
	var seen = make(map[string]bool)
	var usedRows = make(map[int]bool)
	for _, entry := range registry.Entries {
		var intent = ""
		for name := range expectedStatus {
			if entry.Identifier == "com.sindresorhus.Actions."+name {
				intent = name
				break
			}
		}
		if intent == "" || seen[intent] || entry.Status != expectedStatus[intent] ||
			entry.EvidenceVersion != "4.0.1" || entry.NativeExecution != "NOT_EXECUTED" {
			t.Fatalf("incorrect or duplicate evidence classification: %+v", entry)
		}
		seen[intent] = true
		if entry.Status == "NEEDS_NATIVE_EVIDENCE" {
			if entry.FixtureRow != nil || entry.ParameterCount != nil {
				t.Fatalf("unobserved intent gained fabricated schema: %+v", entry)
			}
			continue
		}
		if entry.FixtureRow == nil || *entry.FixtureRow < 0 || *entry.FixtureRow >= len(observed) || usedRows[*entry.FixtureRow] {
			t.Fatalf("known descriptor fixture mapping is incomplete: %+v", entry)
		}
		usedRows[*entry.FixtureRow] = true
		var row = observed[*entry.FixtureRow]
		var descriptor = map[string]any{
			"TeamIdentifier": "YG56YK5RN5", "BundleIdentifier": "com.sindresorhus.Actions",
			"Name": "Actions", "AppIntentIdentifier": intent, "ActionRequiresAppInstallation": true,
		}
		if row.App != "Actions" || row.Bundle != "com.sindresorhus.Actions" || row.Identifier != entry.Identifier ||
			!reflect.DeepEqual(descriptor, row.Descriptor) || row.Parameters == nil ||
			len(row.Parameters) != len(known[intent]) || entry.ParameterCount == nil || *entry.ParameterCount != len(row.Parameters) {
			t.Fatalf("independently fixed public descriptor changed: %s", entry.Identifier)
		}
		for index, parameter := range row.Parameters {
			if parameter.Name != known[intent][index] {
				t.Fatalf("public parameter inventory changed: %s/%d", entry.Identifier, index)
			}
		}

		t.Run(intent, func(t *testing.T) {
			// These are descriptor-only synthetic transport workflows. Required
			// CreateColorImage parameters are deliberately not fabricated, so
			// successful transport is not evidence of a runnable native action.
			var root = baseTestHeader()
			root["WFWorkflowActions"] = []any{
				p15AcceptanceAction("is.workflow.actions.comment", map[string]any{"WFCommentActionText": "Public Actions descriptor transport probe"}),
				p15AcceptanceAction(row.Identifier, map[string]any{
					"AppIntentDescriptor": row.Descriptor, "UUID": p15ActionsAppProducer, "CustomOutputName": "Synthetic output",
				}),
				p15AcceptanceAction("is.workflow.actions.getvariable", map[string]any{"WFVariable": p15AcceptanceRef(p15ActionsAppProducer, nil)}),
			}
			var expected map[string]any
			if _, err := plist.Unmarshal(buildNativePlistBytes(t, root, plist.XMLFormat), &expected); err != nil {
				t.Fatal(err)
			}
			var observations = p15NativeImportRoundTrip(t, "Actions-4.0.1-"+intent, root, plist.XMLFormat, plist.BinaryFormat)
			if len(observations) != 8 {
				t.Fatalf("expected all eight format/fidelity/dialect imports, got %d", len(observations))
			}
			for _, observation := range observations {
				if err := p15ActionsAppExactError(expected, observation.compiled); err != nil {
					t.Fatalf("%s/%s: %v", observation.fidelity, observation.mode, err)
				}
				if observation.fidelity == "hybrid" {
					if observation.plan == nil || len(observation.plan.Decisions) != 3 {
						t.Fatal("hybrid import omitted the complete three-action plan")
					}
					var decision = observation.plan.Decisions[1]
					if decision.Classification != "EXACT_NATIVE_FALLBACK" || decision.ReasonCode != "THIRD_PARTY_NO_CANONICAL_DEF" {
						t.Fatalf("unregistered third-party descriptor became a named callable: %+v", decision)
					}
				}
			}
		})
	}
}
